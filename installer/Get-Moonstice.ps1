# Download the latest public Windows bundle without elevation.
$ErrorActionPreference = 'Stop'
$part = 'apps'
$forward = @($args)
if ($args.Count -gt 0) {
    $part = $args[0]
    if ($part -notin 'apps','desktop') { throw 'Expected apps or desktop.' }
    $forward = @($args | Select-Object -Skip 1)
}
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
if ((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ne $asset[0].digest.Substring(7)) {
    throw 'Archive checksum mismatch.'
}
$bundle = Join-Path $directory 'bundle'
Expand-Archive -LiteralPath $file -DestinationPath $bundle
& (Join-Path $bundle 'Setup.ps1') @forward
exit $LASTEXITCODE
