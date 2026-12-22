[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [ValidateNotNullOrEmpty()]
    [string]$BuildRoot
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path -LiteralPath (Join-Path (Get-Location) "go.mod"))) {
    throw "Run this script from the go-svg repository root (the directory containing go.mod)."
}

$BuildRoot = [System.IO.Path]::GetFullPath($BuildRoot)
$tempRoot = Join-Path $BuildRoot "tmp"
$cacheRoot = Join-Path $BuildRoot "cache"

New-Item -ItemType Directory -Force -Path $tempRoot, $cacheRoot | Out-Null

$driveName = (Split-Path -Qualifier $BuildRoot).TrimEnd(":")
$drive = Get-PSDrive -Name $driveName -PSProvider FileSystem
Write-Host ("Build volume {0}: free space: {1:N2} GiB" -f $driveName, ($drive.Free / 1GB))
Write-Host "GOTMPDIR = $tempRoot"
Write-Host "GOCACHE  = $cacheRoot"

# Go uses GOTMPDIR for transient compiler/linker workspaces and GOCACHE
# for reusable build artifacts. -p 1 limits concurrent package builds.
$env:GOTMPDIR = $tempRoot
$env:GOCACHE = $cacheRoot

go test -p 1 ./... -count=1 -v -timeout 10m
$testExitCode = $LASTEXITCODE

if ($testExitCode -ne 0) {
    Write-Error "go test failed with exit code $testExitCode"
    exit $testExitCode
}

Write-Host "All package tests completed successfully."
