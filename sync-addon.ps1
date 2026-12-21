# Syncs Go source files into go2rtc_nvr/src for Home Assistant Add-on builds
$ErrorActionPreference = "Stop"
$root = $PSScriptRoot
$dst = Join-Path $root "go2rtc_nvr\src"
if (Test-Path $dst) { Remove-Item -Recurse -Force $dst }
New-Item -ItemType Directory -Path $dst | Out-Null
Copy-Item (Join-Path $root "go.mod") $dst
Copy-Item (Join-Path $root "go.sum") $dst
Copy-Item (Join-Path $root "main.go") $dst
Copy-Item -Recurse (Join-Path $root "internal") (Join-Path $dst "internal")
Write-Host "HA Add-on sources synced to: $dst"
