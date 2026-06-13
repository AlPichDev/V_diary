import os
import json
import logging
import tempfile
import subprocess
import re
from contextlib import asynccontextmanager

from faster_whisper import WhisperModel
import pika
from fastapi import FastAPI, HTTPException
from minio import Minio
from minio.error import S3Error

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)

# Global variables
whisper_model = None
minio_client = None
rabbitmq_connection = None
rabbitmq_channel = None

@asynccontextmanager
async def lifespan(app: FastAPI):
    """Startup and shutdown events"""
    global whisper_model, minio_client, rabbitmq_connection, rabbitmq_channel
    
    # Startup
    logger.info("Starting transcription service...")
    
    model_name = os.getenv("WHISPER_MODEL", "medium")
    compute_type = os.getenv("WHISPER_COMPUTE_TYPE", "float32")
    logger.info(f"Loading Whisper model: {model_name} (compute_type={compute_type})")
    whisper_model = WhisperModel(model_name, device="cpu", compute_type=compute_type)
    logger.info("Whisper model loaded successfully")
    
    # Initialize MinIO client
    minio_endpoint = os.getenv("MINIO_ENDPOINT", "localhost:9000")
    minio_access_key = os.getenv("MINIO_ACCESS_KEY", "minioadmin")
    minio_secret_key = os.getenv("MINIO_SECRET_KEY", "minioadmin")
    minio_use_ssl = os.getenv("MINIO_USE_SSL", "false").lower() == "true"
    
    minio_client = Minio(
        minio_endpoint,
        access_key=minio_access_key,
        secret_key=minio_secret_key,
        secure=minio_use_ssl
    )
    logger.info("MinIO client initialized")
    
    # Connect to RabbitMQ
    rabbitmq_host = os.getenv("RABBITMQ_HOST", "localhost")
    rabbitmq_port = int(os.getenv("RABBITMQ_PORT", "5672"))
    rabbitmq_user = os.getenv("RABBITMQ_USER", "guest")
    rabbitmq_pass = os.getenv("RABBITMQ_PASS", "guest")
    
    credentials = pika.PlainCredentials(rabbitmq_user, rabbitmq_pass)
    parameters = pika.ConnectionParameters(
        host=rabbitmq_host,
        port=rabbitmq_port,
        credentials=credentials
    )
    
    rabbitmq_connection = pika.BlockingConnection(parameters)
    rabbitmq_channel = rabbitmq_connection.channel()
    rabbitmq_channel.queue_declare(queue='transcription_queue', durable=True)
    logger.info("RabbitMQ connection established")
    
    # Start consuming messages
    rabbitmq_channel.basic_consume(
        queue='transcription_queue',
        on_message_callback=process_transcription_task,
        auto_ack=False
    )
    
    import threading
    def consume():
        logger.info("Starting to consume transcription tasks...")
        rabbitmq_channel.start_consuming()
    
    consumer_thread = threading.Thread(target=consume, daemon=True)
    consumer_thread.start()
    
    yield
    
    # Shutdown
    logger.info("Shutting down transcription service...")
    if rabbitmq_connection and not rabbitmq_connection.is_closed:
        rabbitmq_connection.close()

app = FastAPI(
    title="Transcription Service",
    description="Audio transcription service using OpenAI Whisper",
    version="1.0.0",
    lifespan=lifespan
)

def process_transcription_task(ch, method, properties, body):
    """Process a transcription task from the queue"""
    try:
        entry_id = None
        user_id = None
        # Decode if bytes
        if isinstance(body, bytes):
            body = body.decode('utf-8')
        
        logger.info(f"Received message body type: {type(body)}, content: {body[:200] if len(str(body)) > 200 else body}")
        
        # Try to decode from base64 first (RabbitMQ might encode it)
        import base64
        try:
            decoded = base64.b64decode(body).decode('utf-8')
            logger.info(f"Decoded from base64: {decoded}")
            message = json.loads(decoded)
        except Exception as e:
            # If base64 decode fails, try direct JSON parse
            logger.info(f"Base64 decode failed, trying direct JSON parse: {e}")
            message = json.loads(body)
        
        logger.info(f"Parsed message type: {type(message)}, content: {message}")
        
        entry_id = message['entry_id']
        user_id = message['user_id']
        audio_file_id = message['audio_file_id']
        
        logger.info(f"Processing transcription for entry: {entry_id}")
        
        # Download audio file from MinIO
        bucket_name = os.getenv("MINIO_BUCKET", "voice-diary-audio")
        object_name = f"{user_id}/{audio_file_id}"
        
        with tempfile.NamedTemporaryFile(suffix=".webm", delete=False) as temp_file:
            temp_path = temp_file.name
            normalized_path = None
            
            try:
                minio_client.fget_object(bucket_name, object_name, temp_path)
                logger.info(f"Downloaded audio file: {object_name}")

                # Normalize audio before ASR: 16kHz mono + dynamic normalization.
                normalized_path = normalize_audio_for_asr(temp_path)
                asr_input_path = normalized_path if normalized_path else temp_path

                beam_size = int(os.getenv("WHISPER_BEAM_SIZE", "8"))
                best_of = int(os.getenv("WHISPER_BEST_OF", "8"))
                temperature = parse_temperature(os.getenv("WHISPER_TEMPERATURE", "0,0.2,0.4"))
                initial_prompt = os.getenv(
                    "WHISPER_INITIAL_PROMPT",
                    (
                        "Это личный голосовой дневник на русском языке. "
                        "В тексте встречаются разговорные слова, сленг, сокращения и междометия. "
                        "Сохраняй естественную живую речь и смысл без литературной правки. "
                        "Фразы типа 'дубль один', 'дубль два', 'дубль три' распознавай именно как слова, а не как числа или версии."
                    ),
                )
                condition_on_previous_text = os.getenv(
                    "WHISPER_CONDITION_ON_PREVIOUS_TEXT", "false"
                ).lower() == "true"
                
                def run_transcription(vad_enabled: bool):
                    seg_iter, info = whisper_model.transcribe(
                        asr_input_path,
                        task="transcribe",
                        language="ru",
                        beam_size=beam_size,
                        best_of=best_of,
                        temperature=temperature,
                        initial_prompt=initial_prompt,
                        vad_filter=vad_enabled,
                        vad_parameters=dict(
                            min_silence_duration_ms=int(os.getenv("WHISPER_VAD_MIN_SILENCE_MS", "200")),
                            speech_pad_ms=int(os.getenv("WHISPER_VAD_SPEECH_PAD_MS", "350")),
                        ) if vad_enabled else None,
                        condition_on_previous_text=condition_on_previous_text,
                        compression_ratio_threshold=float(os.getenv("WHISPER_COMPRESSION_RATIO_THRESHOLD", "2.2")),
                        log_prob_threshold=float(os.getenv("WHISPER_LOGPROB_THRESHOLD", "-0.8")),
                        no_speech_threshold=float(os.getenv("WHISPER_NO_SPEECH_THRESHOLD", "0.5")),
                        word_timestamps=True,
                    )

                    segments_local = []
                    transcription_parts_local = []
                    for segment in seg_iter:
                        text = segment.text.strip()
                        if not text:
                            continue
                        transcription_parts_local.append(text)
                        segments_local.append({
                            "start_time_ms": int(segment.start * 1000),
                            "end_time_ms": int(segment.end * 1000),
                            "text": text,
                        })

                    return " ".join(transcription_parts_local).strip(), segments_local, info.language

                transcription, segments, language = run_transcription(vad_enabled=True)
                if not transcription:
                    logger.warning(
                        f"Empty transcription with VAD for entry {entry_id}; retrying without VAD"
                    )
                    transcription, segments, language = run_transcription(vad_enabled=False)

                if not transcription:
                    # Keep full pipeline moving even for nearly-silent/very noisy audio.
                    transcription = os.getenv(
                        "WHISPER_EMPTY_FALLBACK_TEXT",
                        "Не удалось уверенно распознать речь в записи. Повторите запись, пожалуйста.",
                    )
                    segments = [{
                        "start_time_ms": 0,
                        "end_time_ms": 0,
                        "text": transcription,
                    }]
                    language = "ru"
                    logger.warning(
                        f"Using fallback transcription for entry {entry_id} after empty ASR result"
                    )

                transcription = normalize_take_markers(transcription)
                
                logger.info(f"Transcription completed for entry: {entry_id}")
                
                # Update diary entry via gRPC (simplified - in production use proper gRPC client)
                # For now, we'll send a notification via RabbitMQ
                update_message = {
                    "entry_id": entry_id,
                    "user_id": user_id,
                    "transcription": transcription,
                    "segments": segments,
                    "language": language
                }
                
                # Send to diary service update queue
                rabbitmq_channel.queue_declare(queue='transcription_completed', durable=True)
                rabbitmq_channel.basic_publish(
                    exchange='',
                    routing_key='transcription_completed',
                    body=json.dumps(update_message),
                    properties=pika.BasicProperties(delivery_mode=2)
                )
                
                logger.info(f"Sent transcription update for entry: {entry_id}")
                ch.basic_ack(delivery_tag=method.delivery_tag)
                
            finally:
                # Clean up temporary file
                if os.path.exists(temp_path):
                    os.unlink(temp_path)
                if normalized_path and os.path.exists(normalized_path):
                    os.unlink(normalized_path)
        
    except Exception as e:
        logger.error(f"Error processing transcription task: {e}", exc_info=True)
        # Retry forever until transcription succeeds.
        ch.basic_nack(delivery_tag=method.delivery_tag, requeue=True)

def parse_temperature(raw: str):
    try:
        values = [float(item.strip()) for item in raw.split(",") if item.strip()]
        if not values:
            return 0.0
        return values if len(values) > 1 else values[0]
    except Exception:
        return 0.0

def normalize_audio_for_asr(input_path: str):
    output_path = f"{input_path}.normalized.wav"
    ffmpeg_cmd = [
        "ffmpeg",
        "-y",
        "-i",
        input_path,
        "-ac",
        "1",
        "-ar",
        "16000",
        "-af",
        "highpass=f=120,lowpass=f=7600,dynaudnorm",
        output_path,
    ]
    try:
        subprocess.run(ffmpeg_cmd, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        logger.info("Audio normalized for ASR")
        return output_path
    except Exception as err:
        logger.warning(f"Audio normalization failed, using original file: {err}")
        if os.path.exists(output_path):
            os.unlink(output_path)
        return None

def normalize_take_markers(text: str):
    normalized = text.strip()
    # Typical misrecognition for "дубль 1/2/3": "2.1 2.2 2.3"
    replacements = {
        r"\b2[.,]\s*1\b": "дубль один",
        r"\b2[.,]\s*2\b": "дубль два",
        r"\b2[.,]\s*3\b": "дубль три",
    }
    for pattern, repl in replacements.items():
        normalized = re.sub(pattern, repl, normalized, flags=re.IGNORECASE)
    normalized = re.sub(r"\bдубль\s+1\b", "дубль один", normalized, flags=re.IGNORECASE)
    normalized = re.sub(r"\bдубль\s+2\b", "дубль два", normalized, flags=re.IGNORECASE)
    normalized = re.sub(r"\bдубль\s+3\b", "дубль три", normalized, flags=re.IGNORECASE)
    return normalized

@app.get("/health")
async def health_check():
    """Health check endpoint"""
    return {
        "status": "healthy",
        "model": os.getenv("WHISPER_MODEL", "base"),
        "minio": "connected" if minio_client else "disconnected",
        "rabbitmq": "connected" if rabbitmq_connection and not rabbitmq_connection.is_closed else "disconnected"
    }

@app.post("/transcribe")
async def transcribe_audio(entry_id: str, user_id: str, audio_file_id: str):
    """Manually trigger transcription (for testing)"""
    try:
        message = {
            "entry_id": entry_id,
            "user_id": user_id,
            "audio_file_id": audio_file_id
        }
        
        rabbitmq_channel.basic_publish(
            exchange='',
            routing_key='transcription_queue',
            body=json.dumps(message),
            properties=pika.BasicProperties(delivery_mode=2)
        )
        
        return {"message": "Transcription task queued", "entry_id": entry_id}
    
    except Exception as e:
        logger.error(f"Error queuing transcription: {e}", exc_info=True)
        raise HTTPException(status_code=500, detail=str(e))

if __name__ == "__main__":
    import uvicorn
    port = int(os.getenv("PORT", "8000"))
    uvicorn.run(app, host="0.0.0.0", port=port)
