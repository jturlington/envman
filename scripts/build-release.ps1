param(
    [string]$Version = "dev"
)

$ErrorActionPreference = "Stop"

$distDir = "dist"
if (Test-Path $distDir) {
    Remove-Item -Recurse -Force $distDir
}
New-Item -ItemType Directory -Path $distDir | Out-Null

$targets = @(
    @{ GOOS = "linux";   GOARCH = "amd64"; Ext = "" },
    @{ GOOS = "linux";   GOARCH = "arm64"; Ext = "" },
    @{ GOOS = "darwin";  GOARCH = "amd64"; Ext = "" },
    @{ GOOS = "darwin";  GOARCH = "arm64"; Ext = "" },
    @{ GOOS = "windows"; GOARCH = "amd64"; Ext = ".exe" },
    @{ GOOS = "windows"; GOARCH = "arm64"; Ext = ".exe" }
)

$env:CGO_ENABLED = "0"
$checksums = @()

foreach ($t in $targets) {
    $env:GOOS = $t.GOOS
    $env:GOARCH = $t.GOARCH
    $fileName = "envman_${Version}_$($t.GOOS)_$($t.GOARCH)$($t.Ext)"
    $outPath = Join-Path $distDir $fileName

    Write-Host "Building $outPath..."
    go build -trimpath -ldflags="-s -w -X main.version=$Version" -o $outPath ./cmd/envman
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    $hash = (Get-FileHash -Path $outPath -Algorithm SHA256).Hash.ToLower()
    $checksums += "$hash  $fileName"
}

$checksums | Set-Content -Path (Join-Path $distDir "checksums.txt") -Encoding ascii
Write-Host "Done! Artifacts written to $distDir/"
