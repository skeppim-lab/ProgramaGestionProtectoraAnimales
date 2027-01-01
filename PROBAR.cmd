@echo off
rem Abre la aplicacion con datos inventados, solo en este ordenador.
if not exist "%~dp0scripts\probar.ps1" (
  echo Primero descomprime el archivo ZIP: clic derecho, "Extraer todo".
  pause
  exit /b 1
)
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0scripts\probar.ps1"
