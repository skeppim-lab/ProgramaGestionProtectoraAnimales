<#
.SYNOPSIS
  Crea protectora.exe a partir del código. Solo hace falta si has descargado el código y no el programa.
.DESCRIPTION
  El programa se compila sin las rutas ni el nombre de usuario de este ordenador.
#>
$ErrorActionPreference = 'Stop'
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    throw 'Falta Go, un programa gratuito. Descárgalo de https://go.dev/dl/, instálalo, cierra esta ventana y vuelve a probar.'
}
Push-Location (Split-Path $PSScriptRoot)
try {
    Write-Host 'Creando protectora.exe. La primera vez tarda unos minutos y necesita Internet...'
    & go build -trimpath -ldflags '-s -w' -o protectora.exe .
    if ($LASTEXITCODE -ne 0) { throw 'No se ha podido crear el programa. Si está abierto, ciérralo y vuelve a probar.' }
    Write-Host 'Hecho: protectora.exe'
} finally { Pop-Location }
