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
$htmlPath = Join-Path $OutputDirectory 'draft-dossier.html'
$projectDataPath = Join-Path $projectDir 'fixtures\project-data.template.json'

if ($EnginePath) {
    if (-not (Test-Path $EnginePath)) { throw "Не найден исполняемый файл: $EnginePath" }
    & $EnginePath -in $requestPath -out $jsonPath -csv $csvPath -html $htmlPath -project $projectDataPath
} else {
    Push-Location $engineDir
    try {
        go run ./cmd/sodk-engine -in $requestPath -out $jsonPath -csv $csvPath -html $htmlPath -project $projectDataPath
    } finally {
        Pop-Location
    }
}
if ($LASTEXITCODE -ne 0) { throw "Ошибка расчётного модуля, код завершения $LASTEXITCODE" }

python $verifierPath $jsonPath $csvPath $htmlPath
if ($LASTEXITCODE -ne 0) { throw "Проверка тестового проекта завершилась ошибкой, код $LASTEXITCODE" }
Write-Host "Файлы результатов: $OutputDirectory"
