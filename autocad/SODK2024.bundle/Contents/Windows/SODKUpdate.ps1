param(
    [switch]$StartupCheck,
    [switch]$Force
)
$ErrorActionPreference = 'Stop'
$owner = 'dvp1217'
$repository = 'SODK'
$api = "https://api.github.com/repos/$owner/$repository/releases/latest"
$cachePath = 'HKCU:\Software\SODK2024'
$cacheName = 'LastUpdateCheckUtc'
$releaseUrl = "https://github.com/$owner/$repository/releases/latest"
$tempDir = $null

function Show-Notice([string]$text, [string]$title, [System.Windows.Forms.MessageBoxButtons]$buttons = [System.Windows.Forms.MessageBoxButtons]::OK) {
    Add-Type -AssemblyName System.Windows.Forms
    [System.Windows.Forms.MessageBox]::Show($text, $title, $buttons, [System.Windows.Forms.MessageBoxIcon]::Information)
}

try {
    if (-not $Force) {
        try {
            $last = (Get-ItemProperty -Path $cachePath -Name $cacheName -ErrorAction Stop).$cacheName
            if ($last) {
                $lastDate = [DateTime]::Parse($last).ToUniversalTime()
                if (([DateTime]::UtcNow - $lastDate).TotalHours -lt 24) { exit 0 }
            }
        } catch { }
    }
    New-Item -Path $cachePath -Force | Out-Null
    Set-ItemProperty -Path $cachePath -Name $cacheName -Value ([DateTime]::UtcNow.ToString('o'))

    $versionFile = Join-Path $PSScriptRoot 'SODK.version'
    $installedText = if (Test-Path $versionFile) { (Get-Content $versionFile -Raw).Trim() } else { '1.0.2' }
    $installed = [version]($installedText.TrimStart('v', 'V'))
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
    $headers = @{ 'User-Agent' = 'SODK-AutoCAD2024-Updater/1.0'; 'Accept' = 'application/vnd.github+json'; 'X-GitHub-Api-Version' = '2022-11-28' }
    $release = Invoke-RestMethod -Uri $api -Headers $headers -TimeoutSec 20
    if ($release.draft -or $release.prerelease -or -not $release.tag_name) { exit 0 }
    $tag = [string]$release.tag_name
    $latest = [version]($tag.TrimStart('v', 'V'))
    if ($latest -le $installed) {
        if ($Force) { Show-Notice "Установлена актуальная версия SODK Pilot $installed." 'SODK Pilot' | Out-Null }
        exit 0
    }

    $installerName = "SODK2024-Setup-$tag.exe"
    $assets = @{}
    foreach ($asset in $release.assets) { $assets[[string]$asset.name] = [string]$asset.browser_download_url }
    if (-not $assets.ContainsKey($installerName) -or -not $assets.ContainsKey('SHA256SUMS.txt')) {
        throw "В GitHub Release $tag не найден установщик или SHA256SUMS.txt."
    }
    foreach ($name in @($installerName, 'SHA256SUMS.txt')) {
        $uri = [Uri]$assets[$name]
        if ($uri.Scheme -ne 'https' -or $uri.Host -ne 'github.com') { throw 'Ссылка на релиз не принадлежит github.com.' }
    }
    $answer = Show-Notice "Доступно обновление SODK Pilot $tag (установлена $installed). Установить его сейчас? После обновления перезапустите AutoCAD." 'Обновление SODK Pilot' ([System.Windows.Forms.MessageBoxButtons]::YesNo)
    if ($answer -ne [System.Windows.Forms.DialogResult]::Yes) { exit 0 }

    $tempDir = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tempDir | Out-Null
    $installerPath = Join-Path $tempDir $installerName
    $checksumPath = Join-Path $tempDir 'SHA256SUMS.txt'
    Invoke-WebRequest -Uri $assets[$installerName] -Headers @{ 'User-Agent' = 'SODK-AutoCAD2024-Updater/1.0' } -OutFile $installerPath -TimeoutSec 120 -UseBasicParsing
    Invoke-WebRequest -Uri $assets['SHA256SUMS.txt'] -Headers @{ 'User-Agent' = 'SODK-AutoCAD2024-Updater/1.0' } -OutFile $checksumPath -TimeoutSec 30 -UseBasicParsing
    $checksumLine = Get-Content $checksumPath | Where-Object { $_ -match ('^([A-Fa-f0-9]{64})\s+\*?' + [regex]::Escape($installerName) + '$') } | Select-Object -First 1
    if (-not $checksumLine) { throw 'В манифесте релиза нет SHA-256 установщика.' }
    $expected = ($checksumLine -split '\s+')[0].ToLowerInvariant()
    $actual = (Get-FileHash -Path $installerPath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $expected) { throw 'SHA-256 установщика не совпадает; установка отменена.' }

    $process = Start-Process -FilePath $installerPath -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP-' -Wait -PassThru
    if ($process.ExitCode -ne 0) { throw "Установщик завершился с кодом $($process.ExitCode)." }
    Show-Notice "Обновление до $tag установлено. Закройте и повторно откройте AutoCAD 2024, чтобы загрузить новую версию модуля." 'SODK Pilot' | Out-Null
}
catch {
    if ($Force) {
        try { Show-Notice ("Не удалось обновить SODK Pilot: " + $_.Exception.Message + "`n`nРелизы: " + $releaseUrl) 'SODK Pilot' | Out-Null } catch { }
    }
}
finally {
    if ($tempDir -and (Test-Path $tempDir)) {
        try { Remove-Item -Path $tempDir -Recurse -Force -ErrorAction SilentlyContinue } catch { }
    }
}
