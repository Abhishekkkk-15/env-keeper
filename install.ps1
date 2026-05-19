# PowerShell script to install env-keeper on Windows
$ErrorActionPreference = 'Stop'

$Repo = "Abhishekkkk-15/env-keeper"
$InstallDir = Join-Path $HOME ".env-keeper\bin"
$BinaryPath = Join-Path $InstallDir "env-keeper.exe"

# 1. Ensure directory exists
if (-not (Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
}

# 2. Get latest release version
Write-Host "Checking for the latest version of env-keeper..."
$Uri = "https://api.github.com/repos/$Repo/releases/latest"
try {
    # Force TLS 1.2
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
    $ReleaseInfo = Invoke-RestMethod -Uri $Uri -UseBasicParsing
    $Version = $ReleaseInfo.tag_name
} catch {
    Write-Error "Failed to fetch latest release version: $_"
    exit 1
}

Write-Host "Latest version found: $Version"

# 3. Form download URL
# Windows is typically x64 AMD64
$BinaryName = "env-keeper-${Version}-windows-amd64.exe"
$DownloadUrl = "https://github.com/$Repo/releases/download/${Version}/${BinaryName}"

Write-Host "Downloading env-keeper from $DownloadUrl..."
$TempPath = Join-Path $env:TEMP "env-keeper-temp.exe"
try {
    Invoke-WebRequest -Uri $DownloadUrl -OutFile $TempPath -UseBasicParsing
} catch {
    Write-Error "Failed to download binary: $_"
    exit 1
}

# Move file to installation path
Move-Item -Path $TempPath -Destination $BinaryPath -Force

# 4. Add to user PATH if not already present
Write-Host "Configuring system PATH environment variable..."
$UserPath = [Environment]::GetEnvironmentVariable("PATH", "User")
if ($UserPath -notlike "*$InstallDir*") {
    $NewPath = $UserPath
    if (-not $NewPath.EndsWith(";")) {
        $NewPath += ";"
    }
    $NewPath += "$InstallDir"
    [Environment]::SetEnvironmentVariable("PATH", $NewPath, "User")
    
    # Update current session path
    $env:PATH += ";$InstallDir"
    
    Write-Host "Added $InstallDir to user PATH environment variable."
    Write-Warning "Please restart your terminal session (or reload your shell environment) for the PATH changes to take effect."
} else {
    Write-Host "env-keeper bin directory is already in your PATH."
}

Write-Host "env-keeper successfully installed!"
& env-keeper --help
