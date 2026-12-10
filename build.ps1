param([string]$Version='3.1.10')
$ErrorActionPreference='Stop'
if($Version -notmatch '^\d+\.\d+\.\d+$'){throw 'Invalid version'}
Set-Location $PSScriptRoot
go test ./cmd/app
if($LASTEXITCODE){exit $LASTEXITCODE}
$env:GOOS='windows';$env:GOARCH='amd64';$env:CGO_ENABLED='0'
$appFlags="-s -w -H windowsgui -X main.version=$Version"
if($env:TWITCH_CLIENT_ID){if($env:TWITCH_CLIENT_ID -notmatch '^[A-Za-z0-9]+$'){throw 'Invalid public Twitch app identifier'};$appFlags += " -X main.embeddedTwitchClientID=$env:TWITCH_CLIENT_ID"}
go build -trimpath -ldflags $appFlags -o cmd/setup/payload.exe ./cmd/app
if($LASTEXITCODE){exit $LASTEXITCODE}
go test ./cmd/setup
if($LASTEXITCODE){exit $LASTEXITCODE}
go build -trimpath -ldflags "-s -w -H windowsgui -X main.version=$Version" -o MusicStream-Setup.exe ./cmd/setup
if($LASTEXITCODE){exit $LASTEXITCODE}
