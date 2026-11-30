param(
    [string]$ConfigDirectory = (Join-Path $env:USERPROFILE '.config\yasb')
)

$ErrorActionPreference = 'Stop'
$destination = [IO.Path]::GetFullPath($ConfigDirectory)
$files = 'config.yaml', 'styles.css', 'battery-status.ps1'
if ($destination.TrimEnd('\', '/') -ieq $PSScriptRoot.TrimEnd('\', '/')) {
    throw 'Choose a YASB configuration directory outside the source folder.'
}
foreach ($file in $files) {
    if (!(Test-Path -LiteralPath (Join-Path $PSScriptRoot $file) -PathType Leaf)) {
        throw "Missing source file: $file"
    }
    $target = Join-Path $destination $file
    if (Test-Path -LiteralPath $target -PathType Container) {
        throw "The target is a directory: $target"
    }
}
$template = [IO.File]::ReadAllText((Join-Path $PSScriptRoot 'config.yaml'))
$marker = '__MOONSTICE_BATTERY_SCRIPT__'
if (!$template.Contains($marker)) { throw 'The battery script placeholder is missing.' }
$batteryPath = (Join-Path $destination 'battery-status.ps1').Replace("'", "''")

New-Item -ItemType Directory -Path $destination -Force | Out-Null
$existing = @($files | Where-Object { Test-Path -LiteralPath (Join-Path $destination $_) })
if ($existing.Count) {
    $stamp = Get-Date -Format 'yyyyMMdd-HHmmss-fff'
    $backup = Join-Path $destination "moonstice-backup-$stamp"
    New-Item -ItemType Directory -Path $backup | Out-Null
    foreach ($file in $existing) {
        Copy-Item -LiteralPath (Join-Path $destination $file) -Destination $backup
    }
    Write-Output "Backup: $backup"
}

foreach ($file in 'battery-status.ps1', 'styles.css') {
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot $file) -Destination (Join-Path $destination $file) -Force
}
[IO.File]::WriteAllText((Join-Path $destination 'config.yaml'), $template.Replace($marker, $batteryPath))
Write-Output "Moonstice YASB configuration: $destination"
