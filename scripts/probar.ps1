<#
.SYNOPSIS
  Abre la aplicación con datos de ejemplo, solo en este ordenador.
.DESCRIPTION
  La primera vez crea los datos en la carpeta datos-demo y guarda el acceso en datos-demo\ACCESO.txt.
  Para empezar de cero, cierra la aplicación y borra la carpeta datos-demo.
#>
$ErrorActionPreference = 'Stop'
$raiz = Split-Path $PSScriptRoot
$exe = Join-Path $raiz 'protectora.exe'
$datos = Join-Path $raiz 'datos-demo'
$acceso = Join-Path $datos 'ACCESO.txt'
$url = 'http://localhost:8081'
$Host.UI.RawUI.WindowTitle = 'Protectora (datos de ejemplo)'

try {
    # Si ya está abierta, basta con mostrarla.
    if (Get-NetTCPConnection -State Listen -LocalPort 8081 -ErrorAction SilentlyContinue) {
        Start-Process $url
        return
    }
    if (-not (Test-Path $exe)) { & (Join-Path $PSScriptRoot 'compilar.ps1') }
    if (-not (Test-Path $datos)) {
        $salida = (& $exe -datos $datos demo) -join "`n"
        if ($LASTEXITCODE -ne 0 -or $salida -notmatch ': (\w+)\s*$') { throw 'No se han podido crear los datos de ejemplo.' }
        Set-Content $acceso -Encoding UTF8 -Value "Dirección: $url", 'Usuarios: admin y cuidador', "Contraseña de ambos: $($Matches[1])"
    }
    if (Test-Path $acceso) { Get-Content $acceso -Encoding UTF8 | Write-Host }
    Write-Host "`nDeja esta ventana abierta mientras usas la aplicación. Ciérrala para detenerla.`n"
    # Abre el navegador en cuanto el servidor responde.
    Start-Job -ArgumentList $url {
        param($url)
        for ($i = 0; $i -lt 40; $i++) {
            try { Invoke-WebRequest "$url/entrar" -UseBasicParsing | Out-Null; Start-Process $url; return } catch { Start-Sleep -Milliseconds 250 }
        }
    } | Out-Null
    & $exe -solo-local -puerto 8081 -datos $datos
    if ($LASTEXITCODE -ne 0) { throw 'La aplicación se ha detenido con un error. Lee el mensaje anterior.' }
} catch {
    Write-Host $_ -ForegroundColor Red
    Read-Host 'Pulsa Intro para cerrar'
}
