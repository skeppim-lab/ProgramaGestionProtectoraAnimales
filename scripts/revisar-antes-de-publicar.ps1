<#
.SYNOPSIS
  Busca datos personales y archivos peligrosos antes de subir el proyecto a GitHub.
.DESCRIPTION
  Revisa exactamente los archivos que Git publicaría. No envía ni modifica nada.
  Termina con error si encuentra algo que no debe salir de este ordenador.
#>
$ErrorActionPreference = 'Stop'
$raiz = Split-Path $PSScriptRoot
$problemas = New-Object Collections.Generic.List[string]
if (-not (Get-Command git -ErrorAction SilentlyContinue)) { throw 'Falta Git: https://git-scm.com/download/win' }

# Git decide qué se publicaría. Si aún no hay repositorio se usa uno temporal, fuera del proyecto.
$temporal = $null
$previa = [Console]::OutputEncoding
[Console]::OutputEncoding = [Text.Encoding]::UTF8
Push-Location $raiz
try {
    if (Test-Path (Join-Path $raiz '.git')) {
        $archivos = @(& git -c core.quotepath=off ls-files -co --exclude-standard)
    } else {
        $temporal = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid())
        & git init --quiet --bare $temporal
        $archivos = @(& git -c core.quotepath=off "--git-dir=$temporal" "--work-tree=$raiz" ls-files -o --exclude-standard)
    }
    if ($LASTEXITCODE -ne 0 -or -not $archivos) { throw 'Git no ha podido listar los archivos.' }
    $correo = [string](& git config user.email)
    $nombre = [string](& git config user.name)

    # Lo que identifica a esta persona y a este ordenador. Los archivos se leen byte a byte, así que
    # los nombres con acentos se buscan tal como quedan en UTF-8.
    $latin = [Text.Encoding]::GetEncoding(28591)
    function ConvertTo-Patron($t) { [regex]::Escape($latin.GetString([Text.Encoding]::UTF8.GetBytes($t))) }
    $buscar = [ordered]@{
        'tu usuario de Windows'    = '(?<![A-Za-z0-9])' + (ConvertTo-Patron $env:USERNAME) + '(?![A-Za-z0-9])'
        'el nombre de este equipo' = '(?<![A-Za-z0-9])' + (ConvertTo-Patron $env:COMPUTERNAME) + '(?![A-Za-z0-9])'
        'una ruta personal'        = '[A-Za-z]:[\\/]+Users[\\/]+(?!Public|TU-USUARIO)[^\\/\s"''<>]+'
        'una clave privada'        = '-----BEGIN [A-Z ]*PRIVATE KEY-----'
        'una clave de acceso'      = '(gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,}|AKIA[0-9A-Z]{16}|sk-[A-Za-z0-9_-]{20,}|xox[abprs]-[A-Za-z0-9-]{10,})'
        'un correo personal'       = '[A-Za-z0-9._%+-]+@(gmail|hotmail|outlook|yahoo|icloud|proton|protonmail|live)\.[a-z]{2,}'
    }
    if ($correo) { $buscar['tu correo de Git'] = (ConvertTo-Patron $correo) }
    # Con el correo oculto de GitHub, el nombre de Git es el de la cuenta pública.
    if ($nombre -and $correo -notmatch '@users\.noreply\.github\.com$') { $buscar['tu nombre de Git'] = '(?<![A-Za-z0-9])' + (ConvertTo-Patron $nombre) + '(?![A-Za-z0-9])' }

    foreach ($a in $archivos) {
        $ruta = Join-Path $raiz $a
        if (-not (Test-Path -LiteralPath $ruta -PathType Leaf)) { continue }
        if ($a -match '\.(db|db-wal|db-shm|zip|exe|log|pem|key|pfx|p12|docx|xlsx|pdf|env)$' -or $a -match '(^|/)(datos|copias)[^/]*/' -or $a -match 'configuracion\.psd1$') {
            $problemas.Add("${a}: este tipo de archivo no debe publicarse")
        }
        $texto = $latin.GetString([IO.File]::ReadAllBytes($ruta))
        foreach ($k in $buscar.Keys) {
            # No se muestra el dato encontrado: este resultado podría acabar en una captura.
            if ([regex]::IsMatch($texto, $buscar[$k], 'IgnoreCase')) { $problemas.Add("${a}: contiene $k") }
        }
    }
} finally {
    Pop-Location
    [Console]::OutputEncoding = $previa
    if ($temporal -and (Test-Path $temporal)) { Remove-Item $temporal -Recurse -Force }
}

Write-Host "Archivos que se publicarían: $($archivos.Count)"
if ($correo -and $correo -notmatch '@users\.noreply\.github\.com$') {
    Write-Warning 'Tu correo de Git quedaría visible en cada cambio que publiques. Cómo evitarlo: docs\PUBLICAR.md, apartado 1.'
}
if ($problemas.Count) {
    Write-Host "`nNO LO PUBLIQUES TODAVÍA. Hay que revisar:" -ForegroundColor Red
    $problemas | ForEach-Object { Write-Host " - $_" -ForegroundColor Red }
    exit 1
}
Write-Host 'No se han encontrado datos personales, claves ni archivos peligrosos.' -ForegroundColor Green
