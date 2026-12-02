# Build on Windows (PowerShell). Needs Go 1.26.6+.
param([string]$Version = "1.1.1")
New-Item -ItemType Directory -Force dist | Out-Null
$env:GOOS = "windows"; $env:GOARCH = "amd64"
go build -trimpath -ldflags "-s -w -H=windowsgui -X main.version=$Version" -o dist/pulse.exe .
Copy-Item LICENSE, NOTICE.md, README.md dist/
Compress-Archive -Force -Path dist/pulse.exe, dist/LICENSE, dist/NOTICE.md, dist/README.md -DestinationPath "dist/Pulse-$Version-windows-amd64.zip"
Write-Host "built dist/Pulse-$Version-windows-amd64.zip"
