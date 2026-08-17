# Builds the Windows portable release. Requires yt-dlp.exe/ffmpeg.exe/ffprobe.exe
# to already be present in binaries/windows-amd64 - see binaries/README.md for
# where to get them. This script never downloads binaries itself.
$ErrorActionPreference = "Stop"

$RootDir = Split-Path -Parent $PSScriptRoot
$AppName = "JemDownloader"
$BinSrc = Join-Path $RootDir "binaries\windows-amd64"

foreach ($name in @("yt-dlp.exe", "ffmpeg.exe", "ffprobe.exe")) {
    $path = Join-Path $BinSrc $name
    if (-not (Test-Path $path)) {
        Write-Error "Missing $path. See binaries/README.md for how to obtain the windows-amd64 helper binaries."
        exit 1
    }
}

Write-Host "==> Building $AppName for windows/amd64"
Set-Location $RootDir
wails build -platform windows/amd64 -clean

$BuiltExe = Join-Path $RootDir "build\bin\$AppName.exe"
$DistDir = Join-Path $RootDir "dist\JemDownloader-Windows-amd64"

if (Test-Path $DistDir) {
    Remove-Item -Recurse -Force $DistDir
}
New-Item -ItemType Directory -Force -Path $DistDir | Out-Null
New-Item -ItemType Directory -Force -Path (Join-Path $DistDir "bin") | Out-Null
New-Item -ItemType Directory -Force -Path (Join-Path $DistDir "data") | Out-Null

Write-Host "==> Assembling portable folder at $DistDir"
Copy-Item $BuiltExe (Join-Path $DistDir "$AppName.exe")
Copy-Item (Join-Path $BinSrc "*") (Join-Path $DistDir "bin")

$ZipPath = Join-Path $RootDir "dist\JemDownloader-Windows-amd64.zip"
if (Test-Path $ZipPath) {
    Remove-Item -Force $ZipPath
}
Compress-Archive -Path $DistDir -DestinationPath $ZipPath

Write-Host "==> Done: $ZipPath"
Write-Host "Note: this build is unsigned. See README.md for Windows signing notes before distributing it."
