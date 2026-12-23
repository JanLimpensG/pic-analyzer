<#
.SYNOPSIS
Builds Pic Analyzer and places an official ExifTool distribution beside it.
.PARAMETER ExifToolDirectory
Directory containing exiftool.exe (or exiftool(-k).exe) and exiftool_files.
.PARAMETER LicenseFile
Path to the applicable ExifTool distribution license notice.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [string] $ExifToolDirectory,

    [Parameter(Mandatory = $true)]
    [string] $LicenseFile
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$source = (Resolve-Path -LiteralPath $ExifToolDirectory).Path
$license = (Resolve-Path -LiteralPath $LicenseFile).Path
$executable = Join-Path $source 'exiftool.exe'
if (-not (Test-Path -LiteralPath $executable -PathType Leaf)) {
    $executable = Join-Path $source 'exiftool(-k).exe'
}
$companion = Join-Path $source 'exiftool_files'
if (-not (Test-Path -LiteralPath $executable -PathType Leaf) -or
    -not (Test-Path -LiteralPath $companion -PathType Container) -or
    -not (Test-Path -LiteralPath $license -PathType Leaf)) {
    throw 'The ExifTool executable, companion directory, and license file are required.'
}

$output = Join-Path $root 'build\bin'
$targets = @(
    (Join-Path $output 'exiftool.exe'),
    (Join-Path $output 'exiftool_files'),
    (Join-Path $output 'ExifTool-LICENSE.txt')
)
foreach ($target in $targets) {
    if (Test-Path -LiteralPath $target) {
        throw "Refusing to overwrite an existing packaging target: $target"
    }
}

Push-Location $root
try {
    & wails build
    if ($LASTEXITCODE -ne 0) {
        throw "Wails build failed with exit code $LASTEXITCODE."
    }
    Copy-Item -LiteralPath $executable -Destination $targets[0]
    Copy-Item -LiteralPath $companion -Destination $targets[1] -Recurse
    Copy-Item -LiteralPath $license -Destination $targets[2]
    Write-Output "Application and ExifTool packaged in $output"
}
finally {
    Pop-Location
}
