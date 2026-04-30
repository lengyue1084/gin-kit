param(
    [int]$Port = 9002
)

$ErrorActionPreference = 'SilentlyContinue'

$conns = Get-NetTCPConnection -LocalPort $Port -State Listen
if (-not $conns) {
    Write-Host "No process listening on port $Port"
    exit 0
}

$processIds = $conns | Select-Object -ExpandProperty OwningProcess -Unique
foreach ($processId in $processIds) {
    $proc = Get-Process -Id $processId -ErrorAction SilentlyContinue
    $name = if ($proc) { $proc.ProcessName } else { '<unknown>' }
    Write-Host "Killing PID $processId ($name) on port $Port"
    Stop-Process -Id $processId -Force
}
