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

Write-Host "==> Building $AppName portable exe for windows/amd64"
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

$ZipPath = Join-Path $RootDir "dist\JemDownloader-Windows-amd64-Portable.zip"
if (Test-Path $ZipPath) {
    Remove-Item -Force $ZipPath
}
Compress-Archive -Path $DistDir -DestinationPath $ZipPath

Write-Host "==> Done: $ZipPath"

Write-Host "==> Building installer (Setup.exe) via NSIS"
# Per-user install (installs to %LOCALAPPDATA%, no admin required): the
# default "machine" scope installs to Program Files, which needs admin
# rights to write to and has caused yt-dlp/ffmpeg to fail without them.
wails build -platform windows/amd64 -nsis -installscope user

$BuiltInstaller = Join-Path $RootDir "build\bin\$AppName-Windows-amd64-Setup.exe"
$InstallerDist = Join-Path $RootDir "dist\$AppName-Windows-amd64-Setup.exe"
Copy-Item $BuiltInstaller $InstallerDist -Force

Write-Host "==> Done: $InstallerDist"
Write-Host "Note: these builds are unsigned. See README.md for Windows signing notes before distributing them."
