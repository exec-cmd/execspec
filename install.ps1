$ErrorActionPreference = 'Stop'

$Repo = 'exec-cmd/execspec'
$Asset = 'xspec-windows-amd64.exe'
$Version = if ($env:XSPEC_VERSION) { $env:XSPEC_VERSION } else { 'latest' }
$InstallDir = if ($env:XSPEC_INSTALL_DIR) { $env:XSPEC_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'xspec' }

if ($Version -eq 'latest') {
    $Url = "https://github.com/$Repo/releases/latest/download/$Asset"
} else {
    $Url = "https://github.com/$Repo/releases/download/$Version/$Asset"
}

New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
$Dest = Join-Path $InstallDir 'xspec.exe'

Write-Host "Downloading $Url..."
Invoke-WebRequest -Uri $Url -OutFile $Dest -UseBasicParsing

$UserPath = [Environment]::GetEnvironmentVariable('Path', 'User')
$PathEntries = if ($UserPath) { $UserPath -split ';' | Where-Object { $_ -ne '' } } else { @() }
if ($PathEntries -notcontains $InstallDir) {
    $NewPath = ($PathEntries + $InstallDir) -join ';'
    [Environment]::SetEnvironmentVariable('Path', $NewPath, 'User')
    Write-Host "Added $InstallDir to your User PATH."
}

Write-Host "Installed xspec to $Dest"

if ([Environment]::UserInteractive -and -not [Console]::IsInputRedirected) {
    $ans = Read-Host 'Install the execspec agent skill globally now? [y/N]'
    if ($ans -match '^(y|yes)$') {
        & $Dest install global --force
        Write-Host 'Restart your terminal if xspec is not yet on PATH.'
        exit 0
    }
    Write-Host 'You can install the skill later with: xspec install global'
} else {
    Write-Host 'Next: run ''xspec install global'' to install the agent skill.'
}
Write-Host 'Restart your terminal if xspec is not yet on PATH.'
