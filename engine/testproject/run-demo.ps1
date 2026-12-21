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
$env:PYTHONIOENCODING = 'utf-8'
$projectDataPath = Join-Path $projectDir 'fixtures\project-data.template.json'

if ($EnginePath) {
    if (-not (Test-Path $EnginePath)) { throw "Не найден исполняемый файл: $EnginePath" }
    $engineOutput = @(& $EnginePath -in $requestPath -out $jsonPath -csv $csvPath -html $htmlPath -project $projectDataPath 2>&1)
    $engineExitCode = $LASTEXITCODE
} else {
    Push-Location $engineDir
    try {
        $engineOutput = @(go run ./cmd/sodk-engine -in $requestPath -out $jsonPath -csv $csvPath -html $htmlPath -project $projectDataPath 2>&1)
        $engineExitCode = $LASTEXITCODE
    } finally {
        Pop-Location
    }
}
$engineOutput | ForEach-Object { Write-Host $_ }
if ($engineExitCode -ne 0) {
    $detail = ($engineOutput -join " | ") -replace '[\\r\\n]+', ' '
    Write-Host "::error title=Ошибка расчётного модуля::$detail"
    throw "Ошибка расчётного модуля, код завершения $engineExitCode"
}

$verificationOutput = @(python $verifierPath $jsonPath $csvPath $htmlPath 2>&1)
$verificationExitCode = $LASTEXITCODE
$verificationOutput | ForEach-Object { Write-Host $_ }
if ($verificationExitCode -ne 0) {
    $detail = ($verificationOutput -join " | ") -replace '[\\r\\n]+', ' '
    Write-Host "::error title=Проверка тестового проекта::$detail"
    throw "Проверка тестового проекта завершилась ошибкой, код $verificationExitCode"
}
Write-Host "Файлы результатов: $OutputDirectory"
