param(
    [string]$Version = $env:ENVMAN_VERSION,
    [string]$InstallDir = (Join-Path $env:LOCALAPPDATA "envman")
)

$ErrorActionPreference = "Stop"
$Repo = "jturlington/envman"

# Detect architecture
$Arch = switch ([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLower()) {
    "x64"   { "amd64" }
    "arm64" { "arm64" }
    default { throw "Unsupported architecture: $_" }
}

# Resolve version (supports pre-releases if no stable release exists yet)
if (-not $Version) {
    $releases = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases?per_page=1" -Headers @{ "User-Agent" = "envman-installer" }
    if (-not $releases -or -not $releases[0].tag_name) {
        throw "Could not determine latest release version for $Repo"
    }
    $Version = $releases[0].tag_name
}

$Asset = "envman_${Version}_windows_${Arch}.exe"
$BaseUrl = "https://github.com/$Repo/releases/download/$Version"
$TmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("envman-install-" + [System.Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $TmpDir | Out-Null

try {
    $AssetPath = Join-Path $TmpDir $Asset
    $ChecksumsPath = Join-Path $TmpDir "checksums.txt"

    Write-Host "Downloading $Asset..."
    Invoke-WebRequest -Uri "$BaseUrl/$Asset" -OutFile $AssetPath -UseBasicParsing
    Invoke-WebRequest -Uri "$BaseUrl/checksums.txt" -OutFile $ChecksumsPath -UseBasicParsing

    # Verify SHA-256 checksum
    $expectedLine = Get-Content $ChecksumsPath | Where-Object { $_ -match "\s+$([regex]::Escape($Asset))$" } | Select-Object -First 1
    if (-not $expectedLine) {
        throw "Checksum for $Asset not found in checksums.txt"
    }
    $expectedHash = ($expectedLine -split '\s+')[0].ToLower()
    $actualHash = (Get-FileHash -Path $AssetPath -Algorithm SHA256).Hash.ToLower()
    if ($expectedHash -ne $actualHash) {
        throw "Checksum mismatch (expected $expectedHash, got $actualHash)"
    }

    if (-not (Test-Path $InstallDir)) {
        New-Item -ItemType Directory -Path $InstallDir | Out-Null
    }

    $DestPath = Join-Path $InstallDir "envman.exe"
    Move-Item -Path $AssetPath -Destination $DestPath -Force

    # Add InstallDir to User PATH if not already present
    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $pathEntries = ($userPath -split ';') | Where-Object { $_ -ne "" }
    if ($pathEntries -notcontains $InstallDir) {
        $newPath = ($pathEntries + $InstallDir) -join ';'
        [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
        $env:Path = "$env:Path;$InstallDir"
        Write-Host "Added $InstallDir to your user PATH."
    }

    Write-Host "Installed envman $Version to $DestPath"
} finally {
    Remove-Item -Recurse -Force $TmpDir -ErrorAction SilentlyContinue
}
