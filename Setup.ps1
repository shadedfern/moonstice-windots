$ErrorActionPreference = 'Stop'
$cpu = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
if ($cpu -notin 'AMD64','ARM64') { throw 'Windows x64 or ARM64 required.' }
$exe = Join-Path $PSScriptRoot ("bin\setup-" + $cpu.ToLowerInvariant() + ".exe")
if (!(Test-Path -LiteralPath $exe -PathType Leaf)) {
    if (!(Get-Command go.exe -CommandType Application -ErrorAction SilentlyContinue)) {
        throw 'Extract the release ZIP, or install Go 1.25+ to build from source.'
    }
    $null = New-Item -ItemType Directory -Force -Path (Join-Path $PSScriptRoot 'bin')
    Push-Location (Join-Path $PSScriptRoot 'installer')
    try {
        & go.exe build -trimpath -o $exe .
        if ($LASTEXITCODE -ne 0) { throw 'Build failed.' }
    } finally { Pop-Location }
}
& $exe @args
exit $LASTEXITCODE
