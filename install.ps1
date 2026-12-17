<#
.SYNOPSIS
  Installs the MainPath CLI as mainpath.exe on Windows. ap.exe in the same folder stays as a fallback.

  PowerShell already uses mp as an alias for Move-ItemProperty, so the command is mainpath.

.DESCRIPTION
  Reads the release manifest from https://github.com/MainPath-AI/mainpath-cli/releases/latest/download/ap-cli-version.json,
  downloads mainpath.exe for Windows, puts it into %LOCALAPPDATA%\ap-cli and adds that folder
  to the user PATH.

  Run in PowerShell:

    irm https://raw.githubusercontent.com/MainPath-AI/mainpath-cli/main/install.ps1 | iex

  With options:

    & ([scriptblock]::Create((irm https://raw.githubusercontent.com/MainPath-AI/mainpath-cli/main/install.ps1))) -InstallDir "C:\Tools\ap" -Version 0.46.0

.PARAMETER InstallDir
  Target folder (default: %LOCALAPPDATA%\ap-cli, or $env:AP_INSTALL_DIR).

.PARAMETER Version
  Release label such as 0.46.0 (default: latest, or $env:AP_VERSION).

.PARAMETER NoModifyPath
  Do not add the install folder to the user PATH.
#>
[CmdletBinding()]
param(
  [string]$InstallDir = $(if ($env:AP_INSTALL_DIR) { $env:AP_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'ap-cli' }),
  [string]$Version = $env:AP_VERSION,
  [switch]$NoModifyPath
)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$releasesUrl = 'https://github.com/MainPath-AI/mainpath-cli/releases'
$manifestUrl = if ($env:AP_MANIFEST_URL) { $env:AP_MANIFEST_URL } else { "$releasesUrl/latest/download/ap-cli-version.json" }

function Fail([string]$Message) {
  throw "mainpath installer: $Message"
}

if ($PSVersionTable.PSVersion.Major -lt 5) {
  Fail 'PowerShell 5.1 or newer is required.'
}

# TLS 1.2 for Windows PowerShell 5.1
try { [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12 } catch {}

$arch = if ([Environment]::Is64BitOperatingSystem) { 'amd64' } else { $null }
if (-not $arch) { Fail 'mainpath requires 64-bit Windows.' }
$platformKey = "windows_$arch"

$requestedVersion = $Version -replace '^v', ''
if ($requestedVersion -and -not $env:AP_MANIFEST_URL) {
  if ($requestedVersion -notmatch '^([0-9]+\.[0-9]+\.[0-9]+)(-[0-9]+)?$') {
    Fail 'use a release version such as 0.46.0'
  }
  $manifestUrl = "$releasesUrl/download/v$($Matches[1])/ap-cli-version.json"
}

Write-Host 'Fetching release information...'
try {
  $response = Invoke-WebRequest -Uri $manifestUrl -UseBasicParsing
  $manifestJson = $response.Content
  if ($manifestJson -is [byte[]]) { $manifestJson = [Text.Encoding]::UTF8.GetString($manifestJson) }
  $manifest = $manifestJson | ConvertFrom-Json
} catch {
  Fail "could not download $manifestUrl ($($_.Exception.Message))"
}

$latestLabel = if ($manifest.version_label) { [string]$manifest.version_label } else { [string]$manifest.version }
$downloadUrl = [string]$manifest.downloads.$platformKey
if (-not $downloadUrl) { Fail "no download for $platformKey in the release manifest" }

$label = $latestLabel
if ($requestedVersion -and $requestedVersion -ne $latestLabel -and $requestedVersion -ne $manifest.version) {
  if ($downloadUrl.Contains("/ap-cli/$latestLabel/")) {
    $downloadUrl = $downloadUrl.Replace("/ap-cli/$latestLabel/", "/ap-cli/$requestedVersion/")
    $label = $requestedVersion
  } else {
    Fail "release $Version is not available from this manifest"
  }
}

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
$target = Join-Path $InstallDir 'mainpath.exe'
$fallback = Join-Path $InstallDir 'ap.exe'
$tmp = Join-Path $InstallDir ("mainpath-download-" + [IO.Path]::GetRandomFileName() + '.exe')

Write-Host "Downloading MainPath $label for windows/$arch..."
try {
  Invoke-WebRequest -Uri $downloadUrl -OutFile $tmp -UseBasicParsing
  if (-not (Test-Path $tmp) -or (Get-Item $tmp).Length -eq 0) {
    Fail "downloaded file is empty: $downloadUrl"
  }
  $installed = & $tmp --version 2>$null
  if ($LASTEXITCODE -ne 0 -or -not $installed) { Fail 'the downloaded binary does not run' }
  Move-Item -Force -LiteralPath $tmp -Destination $target
  Copy-Item -Force -LiteralPath $target -Destination $fallback
} finally {
  if (Test-Path $tmp) { Remove-Item -Force -LiteralPath $tmp }
}

Write-Host "Installed $installed to $target"
Write-Host "In PowerShell the command is mainpath. mp is already an alias there. ap.exe in the same folder still works."

if (-not $NoModifyPath) {
  $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
  $parts = @()
  if ($userPath) { $parts = $userPath -split ';' | Where-Object { $_ } }
  if (-not ($parts | Where-Object { $_.TrimEnd('\') -ieq $InstallDir.TrimEnd('\') })) {
    [Environment]::SetEnvironmentVariable('Path', (($parts + $InstallDir) -join ';'), 'User')
    Write-Host "Added $InstallDir to your user PATH. Open a new terminal and run 'mainpath'."
  }
  if (-not (($env:Path -split ';') | Where-Object { $_.TrimEnd('\') -ieq $InstallDir.TrimEnd('\') })) {
    $env:Path = "$InstallDir;$env:Path"
  }
}

Write-Host ''
Write-Host 'Installing MainPath agent skills...'
try {
  & $target agent install | Out-Null
  if ($LASTEXITCODE -ne 0) { throw "agent setup returned $LASTEXITCODE" }
} catch {
  Write-Host "Note: run 'mainpath agent install' after opening a new terminal."
}

Write-Host ''
Write-Host 'Next: sign in with'
Write-Host '  mainpath login'
