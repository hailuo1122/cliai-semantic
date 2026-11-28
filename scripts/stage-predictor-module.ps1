param(
  [Parameter(Mandatory = $true)]
  [string]$DestinationRoot,

  [Parameter(Mandatory = $true)]
  [string]$ModuleVersion,

  [string]$Configuration = "Release"
)

$ErrorActionPreference = "Stop"

$repoRoot = Split-Path -Parent $PSScriptRoot
$predictorProject = Join-Path $repoRoot "predictor\CliaiPredictor\CliaiPredictor.csproj"
$predictorOutput = Join-Path $repoRoot "predictor\CliaiPredictor\bin\$Configuration\net8.0"
$moduleOutput = Join-Path $DestinationRoot "modules\CliaiPredictor\$ModuleVersion"
$scriptOutput = Join-Path $DestinationRoot "scripts"

dotnet build $predictorProject -c $Configuration | Out-Host
if ($LASTEXITCODE -ne 0) {
  throw "Failed to build CliaiPredictor."
}

New-Item -ItemType Directory -Path $moduleOutput -Force | Out-Null
New-Item -ItemType Directory -Path $scriptOutput -Force | Out-Null

$normalizedModuleVersion = $ModuleVersion.Trim().TrimStart("v")
$manifestVersion = $normalizedModuleVersion -replace '-.*$', ''
$parsedVersion = $null
if (-not [Version]::TryParse($manifestVersion, [ref]$parsedVersion)) {
  $manifestVersion = "0.0.1"
}

foreach ($fileName in @("CliaiPredictor.dll", "CliaiPredictor.deps.json", "CliaiPredictor.psd1")) {
  $source = Join-Path $predictorOutput $fileName
  if (-not (Test-Path $source)) {
    throw "Missing predictor output file: $source"
  }

  $target = Join-Path $moduleOutput $fileName
  Copy-Item -Path $source -Destination $target -Force
  if ($fileName -eq "CliaiPredictor.psd1") {
    $manifestContent = Get-Content -Path $target -Raw
    $updatedManifest = [Regex]::Replace($manifestContent, "ModuleVersion\s*=\s*'[^']*'", "ModuleVersion = '$manifestVersion'")
    Set-Content -Path $target -Value $updatedManifest -Encoding utf8
  }
}

Copy-Item -Path (Join-Path $repoRoot "scripts\install-powershell.ps1") -Destination (Join-Path $scriptOutput "install-powershell.ps1") -Force

Write-Host "Staged predictor module to $moduleOutput"
