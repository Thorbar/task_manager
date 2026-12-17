#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
if [[ ! -f .env ]]; then
  echo "Copia .env.example a .env y configura las credenciales antes de iniciar."
  exit 1
fi
docker compose up --build -d --wait
echo "Task Manager: http://localhost:5173"
echo "API: http://localhost:8080/health"
