[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [ValidateNotNullOrEmpty()]
    [string]$BuildRoot,

    [ValidateRange(1, 1024)]
    [int]$MinimumFreeGiB = 8
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path -LiteralPath (Join-Path (Get-Location) "go.mod"))) {
    throw "Run this script from the go-svg repository root (the directory containing go.mod)."
}

$BuildRoot = [System.IO.Path]::GetFullPath($BuildRoot)
$tempRoot = Join-Path $BuildRoot "tmp"
$cacheRoot = Join-Path $BuildRoot "cache"

# GOTMPDIR must be on the volume that actually has free space. Reject UNC and
# unresolved roots before creating any directories.
$volumeRoot = [System.IO.Path]::GetPathRoot($BuildRoot)
if ([string]::IsNullOrWhiteSpace($volumeRoot) -or $volumeRoot -notmatch '^[A-Za-z]:\\
$driveInfo = [System.IO.DriveInfo]::new($volumeRoot)
if (-not $driveInfo.IsReady) {
    throw "Build volume $volumeRoot is not ready."
}

$freeGiB = $driveInfo.AvailableFreeSpace / 1GB
Write-Host ("Build volume {0} available space: {1:N2} GiB" -f $volumeRoot, $freeGiB)
Write-Host "Minimum required free space: $MinimumFreeGiB GiB"
if ($freeGiB -lt $MinimumFreeGiB) {
    throw "Insufficient free space on $volumeRoot. Choose another BuildRoot or free disk space; no files were deleted."
}

New-Item -ItemType Directory -Force -Path $tempRoot, $cacheRoot | Out-Null

# Verify the selected volume is writable before starting an expensive build.
$probePath = Join-Path $tempRoot ("write-probe-" + [guid]::NewGuid().ToString("N") + ".tmp")
try {
    [System.IO.File]::WriteAllText($probePath, "go-svg build temp probe")
}
finally {
    if (Test-Path -LiteralPath $probePath) {
        Remove-Item -LiteralPath $probePath -Force
    }
}

$env:GOTMPDIR = $tempRoot
$env:GOCACHE = $cacheRoot

Write-Host "GOTMPDIR = $env:GOTMPDIR"
Write-Host "GOCACHE  = $env:GOCACHE"
Write-Host "Go environment:"
go env GOTMPDIR GOCACHE
if ($LASTEXITCODE -ne 0) {
    throw "Unable to query the Go build environment."
}

# -p 1 lowers peak concurrent temporary storage. It does not compensate for
# a volume that runs out of space during a large compile or link operation.
go test -p 1 ./... -count=1 -v -timeout 10m
$testExitCode = $LASTEXITCODE

if ($testExitCode -ne 0) {
    Write-Host "go test failed with exit code $testExitCode" -ForegroundColor Red
    exit $testExitCode
}

Write-Host "All package tests completed successfully."
) {
    throw "BuildRoot must be on a local drive (for example D:\go-svg-build); received: $BuildRoot"
}

$driveInfo = [System.IO.DriveInfo]::new($volumeRoot)
if (-not $driveInfo.IsReady) {
    throw "Build volume $volumeRoot is not ready."
}

$freeGiB = $driveInfo.AvailableFreeSpace / 1GB
Write-Host ("Build volume {0} available space: {1:N2} GiB" -f $volumeRoot, $freeGiB)
Write-Host "Minimum required free space: $MinimumFreeGiB GiB"
if ($freeGiB -lt $MinimumFreeGiB) {
    throw "Insufficient free space on $volumeRoot. Choose another BuildRoot or free disk space; no files were deleted."
}

# Verify the selected volume is writable before starting an expensive build.
$probePath = Join-Path $tempRoot ("write-probe-" + [guid]::NewGuid().ToString("N") + ".tmp")
try {
    [System.IO.File]::WriteAllText($probePath, "go-svg build temp probe")
}
finally {
    if (Test-Path -LiteralPath $probePath) {
        Remove-Item -LiteralPath $probePath -Force
    }
}

$env:GOTMPDIR = $tempRoot
$env:GOCACHE = $cacheRoot

Write-Host "GOTMPDIR = $env:GOTMPDIR"
Write-Host "GOCACHE  = $env:GOCACHE"
Write-Host "Go environment:"
go env GOTMPDIR GOCACHE
if ($LASTEXITCODE -ne 0) {
    throw "Unable to query the Go build environment."
}

# -p 1 lowers peak concurrent temporary storage. It does not compensate for
# a volume that runs out of space during a large compile or link operation.
go test -p 1 ./... -count=1 -v -timeout 10m
$testExitCode = $LASTEXITCODE

if ($testExitCode -ne 0) {
    Write-Host "go test failed with exit code $testExitCode" -ForegroundColor Red
    exit $testExitCode
}

Write-Host "All package tests completed successfully."
