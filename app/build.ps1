<#
Builds the Linux binary for the VM into app/dist/oca.
Usage (from app/):  powershell -ExecutionPolicy Bypass -File build.ps1
Go must be on PATH (this PC: %LOCALAPPDATA%\Programs\go\bin).
#>
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$go = Join-Path $env:LOCALAPPDATA 'Programs\go\bin'
if (Test-Path $go) { $env:Path = "$go;$env:Path" }
go vet ./...
$env:GOOS = 'linux'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
New-Item -ItemType Directory -Force dist | Out-Null
go build -trimpath -ldflags '-s -w' -o dist/oca ./cmd/oca
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
Get-Item dist/oca | Select-Object Name, Length, LastWriteTime
