@echo off
rem Instala la aplicacion en el ordenador servidor. Windows pedira permiso de administrador.
set "GUION=%~dp0scripts\instalar.ps1"
if not exist "%GUION%" (
  echo Primero descomprime el archivo ZIP: clic derecho, "Extraer todo".
  pause
  exit /b 1
)
powershell -NoProfile -Command "Start-Process powershell -Verb RunAs -ArgumentList ('-NoProfile -NoExit -ExecutionPolicy Bypass -File {0}{1}{0}' -f [char]34, $env:GUION)"
