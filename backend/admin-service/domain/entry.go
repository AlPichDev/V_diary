package domain

import "time"

type Entry struct {
	ID              string
	UserID          string
	Title           string
	AudioFileID     string
	DurationSeconds int32
	Transcription   string
	Segments        []Segment
	Sentiment       string
	Emotions        []string
	Keywords        []string
	Status          string
	CreatedAt       time.Time
}

type Segment struct {
	StartTimeMs int32
	EndTimeMs   int32
	Text        string
}

type EntryFilters struct {
	UserID    string
	DateFrom  int64
	DateTo    int64
	Emotion   string
	Sentiment string
	Status    string
}
