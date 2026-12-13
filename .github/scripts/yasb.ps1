$ErrorActionPreference = 'Stop'
$root = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
& ./yasb/Install.ps1 -ConfigDirectory $root
$config = Join-Path $root 'config.yaml'
$scriptPath = Join-Path $root 'battery-status.ps1'
if (!(Get-Content $config -Raw).Contains($scriptPath.Replace("'", "''"))) { throw 'Wrong script path.' }
Set-Content -Path $config -Value 'user content'
& ./yasb/Install.ps1 -ConfigDirectory $root
$backups = @(Get-ChildItem -LiteralPath $root -Directory -Filter 'moonstice-backup-*')
if ($backups.Count -ne 1) { throw 'Expected one backup.' }
if ((Get-Content (Join-Path $backups[0].FullName 'config.yaml') -Raw).Trim() -ne 'user content') {
    throw 'Original config not preserved.'
}
