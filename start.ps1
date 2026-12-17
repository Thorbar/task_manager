$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
if (-not (Test-Path .env)) {
  Write-Error 'Copia .env.example a .env y configura las credenciales antes de iniciar.'
  exit 1
}
docker compose up --build -d --wait
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Write-Host 'Task Manager: http://localhost:5173'
Write-Host 'API: http://localhost:8080/health'
