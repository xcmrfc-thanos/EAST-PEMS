$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

$repoRoot = Split-Path -Parent $PSScriptRoot
$uiDir = Join-Path $repoRoot 'east-pems-ui'
$apiDir = Join-Path $repoRoot 'east-pems-api'
$releaseRoot = $PSScriptRoot

function Copy-RuntimeAssets {
    param(
        [Parameter(Mandatory = $true)][string]$TargetDir
    )

    $webDist = Join-Path $TargetDir 'web\dist'
    if (Test-Path $webDist) {
        Remove-Item $webDist -Recurse -Force
    }
    New-Item -ItemType Directory -Force -Path $webDist | Out-Null
    Copy-Item -Path (Join-Path $uiDir 'dist\*') -Destination $webDist -Recurse -Force

    $configDir = Join-Path $TargetDir 'config'
    $dataDir = Join-Path $TargetDir 'data'
    New-Item -ItemType Directory -Force -Path $configDir | Out-Null
    New-Item -ItemType Directory -Force -Path $dataDir | Out-Null

    Copy-Item (Join-Path $apiDir 'config\settings.sqlite.yml') (Join-Path $configDir 'settings.sqlite.yml') -Force
    Copy-Item (Join-Path $apiDir 'east-pems-db-fresh.db') (Join-Path $dataDir 'main.db') -Force

    $configPath = Join-Path $configDir 'settings.sqlite.yml'
    $configText = [IO.File]::ReadAllText($configPath, [System.Text.UTF8Encoding]::new($false))
    $configText = $configText -replace 'source:\s*east-pems-db(-fresh)?\.db', 'source: data/main.db'
    [IO.File]::WriteAllText($configPath, $configText, [System.Text.UTF8Encoding]::new($false))

    $filesDir = Join-Path $dataDir 'files'
    if (!(Test-Path $filesDir)) {
        New-Item -ItemType Directory -Force -Path $filesDir | Out-Null
    }
}

Write-Host 'Building frontend...'
Push-Location $uiDir
npm run build
Pop-Location

Write-Host 'Building Windows amd64...'
$winDir = Join-Path $releaseRoot 'win64'
New-Item -ItemType Directory -Force -Path $winDir | Out-Null
Remove-Item (Join-Path $winDir 'go-admin.exe') -ErrorAction SilentlyContinue
Push-Location $apiDir
$env:GOPROXY = 'https://goproxy.cn,direct'
$env:GOSUMDB = 'off'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -tags sqlite3 -ldflags='-w -s' -o (Join-Path $winDir 'east-pems.exe') .
Pop-Location
Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
Copy-RuntimeAssets -TargetDir $winDir
Copy-Item (Join-Path $PSScriptRoot 'start.bat') (Join-Path $winDir 'start.bat') -Force
Copy-Item (Join-Path $PSScriptRoot 'backup.bat') (Join-Path $winDir 'backup.bat') -Force

Write-Host 'Building Linux amd64...'
$linuxDir = Join-Path $releaseRoot 'linux64'
New-Item -ItemType Directory -Force -Path $linuxDir | Out-Null
Remove-Item (Join-Path $linuxDir 'go-admin') -ErrorAction SilentlyContinue
Push-Location $apiDir
$env:GOPROXY = 'https://goproxy.cn,direct'
$env:GOSUMDB = 'off'
$env:GOOS = 'linux'
$env:GOARCH = 'amd64'
go build -tags sqlite3 -ldflags='-w -s' -o (Join-Path $linuxDir 'east-pems') .
Pop-Location
Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
Copy-RuntimeAssets -TargetDir $linuxDir
Copy-Item (Join-Path $PSScriptRoot 'start.sh') (Join-Path $linuxDir 'start.sh') -Force
Copy-Item (Join-Path $PSScriptRoot 'backup.sh') (Join-Path $linuxDir 'backup.sh') -Force

Write-Host 'Package completed:'
Write-Host "  Windows: $winDir"
Write-Host "  Linux:   $linuxDir"
