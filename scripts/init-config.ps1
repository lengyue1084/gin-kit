# Copy configs/config.yaml.example -> configs/config.yaml (overwrites destination).
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$src = Join-Path $root 'configs\config.yaml.example'
$dst = Join-Path $root 'configs\config.yaml'
if (-not (Test-Path -LiteralPath $src)) {
    Write-Error "Missing: $src"
}
Copy-Item -LiteralPath $src -Destination $dst -Force
Write-Host "Wrote $dst"
