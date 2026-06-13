@echo off
setlocal
cd /d "%~dp0"
docker compose up -d
ssh -o StrictHostKeyChecking=no -o ServerAliveInterval=30 -R 80:localhost:80 nokey@localhost.run
