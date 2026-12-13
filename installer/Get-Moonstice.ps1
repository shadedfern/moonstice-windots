# Download the latest public Windows bundle without elevation.
$ErrorActionPreference = 'Stop'
$part = 'apps'
if ($args.Count -eq 0) {
    $choice = Read-Host 'Bundle [apps/desktop] (apps)'
    if ($choice) { $part = $choice }
}
$forward = @($args)
if ($args.Count -gt 0) {
    $part = $args[0]
    $forward = @($args | Select-Object -Skip 1)
}
if ($part -notin 'apps','desktop') { throw 'Expected apps or desktop.' }
$part = $part.ToLowerInvariant()
$cpu = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
if ($cpu -notin 'AMD64','ARM64') { throw 'Windows x64 or ARM64 required.' }
$release = Invoke-RestMethod 'https://api.github.com/repos/shadedfern/moonstice-windots/releases/latest'
$name = "moonstice-$part.zip"
$asset = @($release.assets | Where-Object { $_.name -eq $name })
if ($asset.Count -ne 1 -or $asset[0].digest -notmatch '^sha256:[a-f0-9]{64}$') {
    throw 'Missing release archive or SHA-256 digest.'
}
if ($release.tag_name -notmatch '^[a-zA-Z0-9._-]+$') { throw 'Invalid release tag.' }
$directory = Join-Path ([IO.Path]::GetTempPath()) ("Moonstice-" + [guid]::NewGuid())
$null = New-Item -ItemType Directory -Path $directory
Write-Host "Download directory: $directory"
$file = Join-Path $directory $name
$url = "https://github.com/shadedfern/moonstice-windots/releases/download/$($release.tag_name)/$name"
Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile $file
# Use the same .NET APIs in Windows PowerShell 5.1 and PowerShell 7.
$sha = [Security.Cryptography.SHA256]::Create()
try {
    $stream = [IO.File]::OpenRead($file)
    try { $hash = [BitConverter]::ToString($sha.ComputeHash($stream)).Replace('-', '') }
    finally { $stream.Dispose() }
} finally { $sha.Dispose() }
if ($hash -ne $asset[0].digest.Substring(7)) {
    throw 'Archive checksum mismatch.'
}
$bundle = Join-Path $directory 'bundle'
Add-Type -AssemblyName System.IO.Compression.FileSystem
[IO.Compression.ZipFile]::ExtractToDirectory($file, $bundle)
$exe = Join-Path $bundle ("bin/setup-" + $cpu.ToLowerInvariant() + ".exe")
& $exe @forward
if ($LASTEXITCODE -ne 0) { throw "Setup exited with code $LASTEXITCODE" }
