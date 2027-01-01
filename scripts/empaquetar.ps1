<#
.SYNOPSIS
  Prepara dist\Protectora-windows.zip, el archivo que se publica en «Releases» para quien no programa.
.DESCRIPTION
  Incluye el programa, los scripts, la documentación y las licencias de las bibliotecas usadas.
  Nunca incluye datos, copias ni la configuración de este ordenador.
#>
$ErrorActionPreference = 'Stop'
& (Join-Path $PSScriptRoot 'compilar.ps1')
$raiz = Split-Path $PSScriptRoot
$dist = Join-Path $raiz 'dist'
$dir = Join-Path $dist 'Protectora'
if (Test-Path $dir) { Remove-Item $dir -Recurse }
New-Item -ItemType Directory -Force "$dir\scripts", "$dir\docs" | Out-Null
Push-Location $raiz
try {
    Copy-Item protectora.exe, PROBAR.cmd, INSTALAR.cmd, README.md, CHANGELOG.md, SECURITY.md $dir
    if (Test-Path LICENSE) { Copy-Item LICENSE $dir }
    Copy-Item scripts\instalar.ps1, scripts\restaurar.ps1, scripts\probar.ps1, scripts\configuracion.ejemplo.psd1 "$dir\scripts"
    Copy-Item docs\* "$dir\docs" -Recurse

    # Las licencias libres obligan a acompañar el programa con sus textos.
    $modulos = & go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}|{{.Dir}}{{end}}{{end}}' . | Sort-Object -Unique
    if ($LASTEXITCODE -ne 0) { throw 'No se ha podido leer la lista de bibliotecas.' }
    $texto = @("Go`n`n" + (Get-Content (Join-Path (& go env GOROOT) 'LICENSE') -Raw))
    foreach ($m in $modulos) {
        $nombre, $ruta = $m -split '\|', 2
        $licencia = Get-ChildItem $ruta -File | Where-Object Name -Match '^(LICEN[SC]E|COPYING|NOTICE)' | Sort-Object Name
        if (-not $licencia) { throw "No se encuentra la licencia de $nombre" }
        $texto += "$nombre`n`n" + (($licencia | ForEach-Object { Get-Content $_.FullName -Raw }) -join "`n")
    }
    Set-Content "$dir\LICENCIAS-DE-TERCEROS.txt" ($texto -join "`n`n================================================================`n`n") -Encoding UTF8
} finally { Pop-Location }
$zip = Join-Path $dist 'Protectora-windows.zip'
Compress-Archive $dir $zip -Force
$suma = (Get-FileHash $zip -Algorithm SHA256).Hash.ToLower()
Set-Content "$zip.sha256" "$suma  Protectora-windows.zip" -Encoding ASCII
Write-Host "Listo: $zip`nSHA-256: $suma"
