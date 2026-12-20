. "$PSScriptRoot\env.ps1"
function Invoke-ListokGo {
    & go @args
    if ($LASTEXITCODE -ne 0) { throw "Go failed: $args" }
}
gofmt -w cmd internal packaging
Invoke-ListokGo test ./...
Invoke-ListokGo vet ./...
Invoke-ListokGo build -o Listok.exe ./cmd/listok
Invoke-ListokGo build -ldflags '-H=windowsgui -s -w' -o Listok-Desktop.exe ./cmd/desktop
$previous = $env:GOOS,$env:GOARCH,$env:CGO_ENABLED
try {
    $env:GOOS='darwin'
    $env:CGO_ENABLED='0'
    foreach ($arch in 'arm64','amd64') {
        $env:GOARCH=$arch
        Invoke-ListokGo build -trimpath -ldflags '-s -w' -o ".build/mac-$arch" ./cmd/desktop
    }
} finally {
    $env:GOOS,$env:GOARCH,$env:CGO_ENABLED=$previous
}
Invoke-ListokGo run ./packaging
Compress-Archive -Force -Path Listok.exe,Listok-Desktop.exe,LAN.cmd,cmd,internal,packaging,go.mod,go.sum,AGENTS.md,README.md,env.ps1,release.ps1,.gitignore,Notices.txt -DestinationPath Listok-Windows.zip
