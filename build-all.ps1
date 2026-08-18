$ErrorActionPreference = "Stop"

$ROOT = $PSScriptRoot

Write-Host "==> Building frontend..."
Set-Location (Join-Path $ROOT "frontend")
npm install
npm run build

Write-Host "==> Copying dist into backend embed..."
$DIST_DIR = Join-Path $ROOT "backend\internal\api\dist"
if (-not (Test-Path $DIST_DIR)) { New-Item -ItemType Directory -Force -Path $DIST_DIR | Out-Null }
Get-ChildItem $DIST_DIR -Exclude ".gitkeep" | Remove-Item -Recurse -Force
Copy-Item -Recurse (Join-Path $ROOT "frontend\dist\*") $DIST_DIR

Write-Host "==> Cross-compiling binaries..."
Set-Location (Join-Path $ROOT "backend")
$env:CGO_ENABLED = "0"
$OUT = Join-Path $ROOT "dist-bin"
New-Item -ItemType Directory -Force -Path $OUT | Out-Null

$targets = @(
    @{ GOOS = "windows"; GOARCH = "amd64"; Name = "mochikorov-windows-amd64.exe" },
    @{ GOOS = "windows"; GOARCH = "arm64"; Name = "mochikorov-windows-arm64.exe" },
    @{ GOOS = "linux";   GOARCH = "amd64"; Name = "mochikorov-linux-amd64" },
    @{ GOOS = "linux";   GOARCH = "arm64"; Name = "mochikorov-linux-arm64" },
    @{ GOOS = "darwin";  GOARCH = "amd64"; Name = "mochikorov-darwin-amd64" },
    @{ GOOS = "darwin";  GOARCH = "arm64"; Name = "mochikorov-darwin-arm64" }
)

foreach ($t in $targets) {
    $env:GOOS = $t.GOOS
    $env:GOARCH = $t.GOARCH
    $outPath = Join-Path $OUT $t.Name
    Write-Host ("    {0} {1} -> {2}" -f $t.GOOS, $t.GOARCH, $t.Name)
    go build -trimpath -ldflags "-s -w" -o $outPath ./cmd/mochikorov
}

Remove-Item Env:GOOS, Env:GOARCH -ErrorAction SilentlyContinue
Set-Location $ROOT
Write-Host "==> Done. Binaries in $OUT"