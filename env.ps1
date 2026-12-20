$ErrorActionPreference='Stop'
Set-Location -LiteralPath $PSScriptRoot
$env:PATH="$PSScriptRoot\.build\go\bin;$env:PATH"
$env:GOCACHE="$PSScriptRoot\.build\cache"
$env:GOPATH="$PSScriptRoot\.build\gopath"
$env:TEMP=$env:TMP=$env:GOTMPDIR="$PSScriptRoot\.build\tmp"
$env:GOENV='off'
$env:GOTOOLCHAIN='local'
$env:GOFLAGS='-buildvcs=false'
New-Item -ItemType Directory -Force $env:TEMP,$env:GOCACHE | Out-Null
