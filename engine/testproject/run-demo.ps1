param(
    [string]$EnginePath = "",
    [string]$OutputDirectory = ""
)

$ErrorActionPreference = 'Stop'
$projectDir = $PSScriptRoot
$engineDir = Split-Path -Parent $projectDir
$requestPath = Join-Path $projectDir 'fixtures\demo-request.json'
$verifierPath = Join-Path $projectDir 'verify_demo.py'

if (-not $OutputDirectory) {
    $OutputDirectory = Join-Path $env:TEMP "sodk-testproject-$PID"
}
New-Item -ItemType Directory -Path $OutputDirectory -Force | Out-Null
$jsonPath = Join-Path $OutputDirectory 'result.json'
$csvPath = Join-Path $OutputDirectory 'schedule.csv'

if ($EnginePath) {
    if (-not (Test-Path $EnginePath)) { throw "Engine not found: $EnginePath" }
    & $EnginePath -in $requestPath -out $jsonPath -csv $csvPath
} else {
    Push-Location $engineDir
    try {
        go run ./cmd/sodk-engine -in $requestPath -out $jsonPath -csv $csvPath
    } finally {
        Pop-Location
    }
}
if ($LASTEXITCODE -ne 0) { throw "SODK engine failed with exit code $LASTEXITCODE" }

python $verifierPath $jsonPath $csvPath
if ($LASTEXITCODE -ne 0) { throw "Sample-project verification failed with exit code $LASTEXITCODE" }
Write-Host "Test outputs: $OutputDirectory"
