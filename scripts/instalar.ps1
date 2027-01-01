#Requires -RunAsAdministrator
<#
.SYNOPSIS
  Instala o actualiza la aplicación en el ordenador servidor y la arranca con Windows.
.DESCRIPTION
  Copia el programa a Archivos de programa, guarda los datos en ProgramData, abre el puerto solo
  para la red privada y crea la tarea programada "Protectora".
  Volver a ejecutarlo actualiza el programa y conserva los datos.
  Los valores se leen de scripts\configuracion.psd1, si existe (copia configuracion.ejemplo.psd1);
  lo que se indique al ejecutar el comando tiene preferencia.
.PARAMETER Puerto
  Puerto de la aplicación.
.PARAMETER Https
  Sirve la aplicación cifrada, con un certificado propio.
.PARAMETER Usuario
  Cuenta de Windows con la que se ejecuta. Solo hace falta si las copias van a una carpeta
  compartida de otro equipo. Sin indicarla se usa la cuenta limitada "Servicio local".
.PARAMETER Desinstalar
  Quita la tarea, la regla del cortafuegos y el programa. Nunca borra los datos ni las copias.
#>
[CmdletBinding()]
param(
    [ValidateRange(1024, 65535)][int]$Puerto = 8080,
    [switch]$Https,
    [string]$Usuario,
    [switch]$Desinstalar
)
$ErrorActionPreference = 'Stop'
$archivoConfig = Join-Path $PSScriptRoot 'configuracion.psd1'
if (Test-Path $archivoConfig) {
    $config = Import-PowerShellDataFile $archivoConfig
    if (-not $PSBoundParameters.ContainsKey('Puerto') -and $config.Puerto) { $Puerto = $config.Puerto }
    if (-not $PSBoundParameters.ContainsKey('Https')) { $Https = [bool]$config.Https }
    if (-not $PSBoundParameters.ContainsKey('Usuario')) { $Usuario = [string]$config.Usuario }
}
if ($Usuario -like '*NOMBRE-DEL-SERVIDOR*' -or $Usuario -like '*USUARIO-PARA-COPIAS*') {
    throw 'En scripts\configuracion.psd1 sigue el texto de ejemplo en «Usuario». Escribe la cuenta real o déjalo vacío.'
}
$nombre = 'Protectora'
$programa = Join-Path $env:ProgramFiles $nombre
$base = Join-Path $env:ProgramData $nombre
$datos = Join-Path $base 'datos'
$exe = Join-Path $programa 'protectora.exe'

# Detiene la aplicación si ya estaba instalada.
if (Get-ScheduledTask -TaskName $nombre -ErrorAction SilentlyContinue) {
    Disable-ScheduledTask -TaskName $nombre | Out-Null
    Stop-ScheduledTask -TaskName $nombre
    for ($i = 0; $i -lt 20 -and (Get-Process protectora -ErrorAction SilentlyContinue | Where-Object Path -eq $exe); $i++) {
        Start-Sleep -Milliseconds 500
    }
}

if ($Desinstalar) {
    Unregister-ScheduledTask -TaskName $nombre -Confirm:$false -ErrorAction SilentlyContinue
    Remove-NetFirewallRule -Name $nombre -ErrorAction SilentlyContinue
    if (Test-Path $exe) { Remove-Item $exe }
    Write-Host "Aplicación desinstalada. Los datos y las copias siguen en $base"
    return
}

$origen = Join-Path $PSScriptRoot '..\protectora.exe'
if (-not (Test-Path $origen)) { & (Join-Path $PSScriptRoot 'compilar.ps1') }
New-Item -ItemType Directory -Force $programa, $base | Out-Null
Copy-Item $origen $exe -Force

# Cuenta que ejecuta la aplicación. Se parte del SID porque el nombre cambia con el idioma de Windows.
if ($Usuario) {
    $credencial = Get-Credential -UserName $Usuario -Message 'Contraseña de Windows de la cuenta que ejecutará la aplicación'
    $sid = ([Security.Principal.NTAccount]$credencial.UserName).Translate([Security.Principal.SecurityIdentifier]).Value
} else {
    $sid = 'S-1-5-19'
    $cuenta = ([Security.Principal.SecurityIdentifier]$sid).Translate([Security.Principal.NTAccount]).Value
}

# Solo los administradores, el sistema y esa cuenta pueden leer los datos.
& icacls.exe $base /inheritance:r /grant:r '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-18:(OI)(CI)F' "*${sid}:(OI)(CI)M" | Out-Null
if ($LASTEXITCODE -ne 0) { throw 'No se han podido proteger los permisos de la carpeta de datos.' }

# El puerto se abre en redes privadas y solo para equipos de la misma red.
Remove-NetFirewallRule -Name $nombre -ErrorAction SilentlyContinue
New-NetFirewallRule -Name $nombre -DisplayName 'Protectora (red local)' -Direction Inbound -Action Allow `
    -Protocol TCP -LocalPort $Puerto -Program $exe -Profile Private -RemoteAddress LocalSubnet | Out-Null

# Arranca con Windows; además, cada 5 minutos se vuelve a lanzar si se hubiera detenido.
$argumentos = "-puerto $Puerto -datos `"$datos`""
if ($Https) { $argumentos += ' -https' }
$tarea = @{
    TaskName    = $nombre
    Description = 'Gestión de la protectora: servidor de la red local'
    Action      = New-ScheduledTaskAction -Execute $exe -Argument $argumentos -WorkingDirectory $programa
    Trigger     = @(
        (New-ScheduledTaskTrigger -AtStartup),
        (New-ScheduledTaskTrigger -Once -At (Get-Date) -RepetitionInterval (New-TimeSpan -Minutes 5))
    )
    Settings    = New-ScheduledTaskSettingsSet -MultipleInstances IgnoreNew -ExecutionTimeLimit ([TimeSpan]::Zero) `
        -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable
    Force       = $true
}
if ($Usuario) {
    Register-ScheduledTask @tarea -User $credencial.UserName -Password $credencial.GetNetworkCredential().Password | Out-Null
} else {
    Register-ScheduledTask @tarea -Principal (New-ScheduledTaskPrincipal -UserId $cuenta -LogonType ServiceAccount) | Out-Null
}
Start-ScheduledTask -TaskName $nombre

$lista = $false
for ($i = 0; $i -lt 30 -and -not $lista; $i++) {
    Start-Sleep -Milliseconds 500
    $lista = [bool](Get-NetTCPConnection -State Listen -LocalPort $Puerto -ErrorAction SilentlyContinue)
}
if (-not $lista) { throw "La aplicación no ha arrancado. Revisa $datos\servidor.log y la tarea '$nombre' en el Programador de tareas." }

$esquema = if ($Https) { 'https' } else { 'http' }
Write-Host ''
Write-Host "Aplicación en marcha en este ordenador: ${esquema}://localhost:$Puerto"
Write-Host "Desde los demás equipos de la red:      ${esquema}://$($env:COMPUTERNAME):$Puerto"
Write-Host "Datos en $datos"
if (Get-NetConnectionProfile -ErrorAction SilentlyContinue | Where-Object NetworkCategory -eq 'Public') {
    Write-Warning 'La red de este equipo está marcada como pública y los demás no podrán entrar. Cámbiala a privada en Configuración > Red e Internet.'
}
