param(
    [ValidateSet('amd64', 'arm64')]
    [string] $Arch = 'amd64'
)

$ErrorActionPreference = 'Stop'
Push-Location (Split-Path -Parent $PSScriptRoot)
$previousOS = $env:GOOS
$previousArch = $env:GOARCH
$previousCGO = $env:CGO_ENABLED
try {
    $env:GOOS = 'windows'
    $env:GOARCH = $Arch
    $env:CGO_ENABLED = '0'
    $output = "dist/DayZ-Inject0r-Manager-windows-$Arch.exe"
    New-Item -ItemType Directory -Force -Path 'dist' | Out-Null
    go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o $output .
    if ($LASTEXITCODE -ne 0) { throw 'Go build failed.' }
    Get-FileHash -Algorithm SHA256 $output
} finally {
    $env:GOOS = $previousOS
    $env:GOARCH = $previousArch
    $env:CGO_ENABLED = $previousCGO
    Pop-Location
}
