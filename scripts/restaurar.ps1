#Requires -RunAsAdministrator
<#
.SYNOPSIS
  Recupera una copia de seguridad en el servidor instalado con instalar.ps1.
.DESCRIPTION
  Para la aplicación, comprueba la copia, la restaura y vuelve a arrancar.
  Los datos que había se conservan en otra carpeta; si la copia no es válida, no se cambia nada.
.PARAMETER Copia
  Ruta del archivo protectora-AAAAMMDD-HHMMSS.zip.
#>
[CmdletBinding()]
param([Parameter(Mandatory)][string]$Copia)
$ErrorActionPreference = 'Stop'
$nombre = 'Protectora'
$exe = Join-Path $env:ProgramFiles "$nombre\protectora.exe"
$datos = Join-Path $env:ProgramData "$nombre\datos"
$Copia = (Resolve-Path -LiteralPath $Copia).ProviderPath

# Se desactiva la tarea para que no vuelva a arrancar sola durante la restauración.
Disable-ScheduledTask -TaskName $nombre | Out-Null
try {
    Stop-ScheduledTask -TaskName $nombre
    for ($i = 0; $i -lt 20 -and (Get-Process protectora -ErrorAction SilentlyContinue | Where-Object Path -eq $exe); $i++) {
        Start-Sleep -Milliseconds 500
    }
    & $exe -datos $datos restaurar $Copia
    if ($LASTEXITCODE -ne 0) { throw 'No se ha podido restaurar. Lee el mensaje anterior.' }
} finally {
    Enable-ScheduledTask -TaskName $nombre | Out-Null
    Start-ScheduledTask -TaskName $nombre
}
Write-Host 'Aplicación en marcha con los datos de la copia.'
