Param(
    [string]$OutputDir = "dist",
    [string]$Version = ""
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

function Write-Info($Message) {
    Write-Host "[INFO] $Message" -ForegroundColor Green
}

function Write-Error($Message) {
    Write-Host "[ERROR] $Message" -ForegroundColor Red
}

$repoRoot = Split-Path -Parent $PSScriptRoot
Set-Location $repoRoot

$go = Get-Command go -ErrorAction SilentlyContinue
if (-not $go) {
    throw "Go toolchain not found in PATH."
}

$outputFullPath = Join-Path $repoRoot $OutputDir
if (-not (Test-Path $outputFullPath)) {
    New-Item -ItemType Directory -Path $outputFullPath | Out-Null
}

$targets = @(
    @{ GOOS = "windows"; GOARCH = "amd64"; Extension = ".exe" },
    @{ GOOS = "linux";   GOARCH = "amd64"; Extension = "" },
    @{ GOOS = "darwin";  GOARCH = "amd64"; Extension = "" },
    @{ GOOS = "darwin";  GOARCH = "arm64"; Extension = "" }
)

$binaryName = "docker-service"
if ($Version) {
    $binaryName = "$binaryName-$Version"
}

foreach ($target in $targets) {
    $env:GOOS = $target.GOOS
    $env:GOARCH = $target.GOARCH
    $env:CGO_ENABLED = "0"

    $packageName = "docker-service_{0}_{1}" -f $target.GOOS, $target.GOARCH
    if ($Version) {
        $packageName = "{0}_v{1}" -f $packageName, $Version
    }

    $packageDir = Join-Path $outputFullPath $packageName
    if (Test-Path $packageDir) {
        Remove-Item -Recurse -Force $packageDir
    }
    New-Item -ItemType Directory -Path $packageDir | Out-Null

    $binaryFile = "{0}{1}" -f $binaryName, $target.Extension
    $binaryPath = Join-Path $packageDir $binaryFile

    Write-Info ("Building {0}/{1} -> {2}" -f $target.GOOS, $target.GOARCH, $binaryFile)
    
    $buildCmd = "go build -ldflags='-s -w' -o `"$binaryPath`" ./cmd/docker-service"
    Invoke-Expression $buildCmd
    
    if (-not (Test-Path $binaryPath)) {
        Write-Error ("Build failed for {0}/{1}" -f $target.GOOS, $target.GOARCH)
        continue
    }

    # Copy example config file
    $configSource = Join-Path $repoRoot "docker-service-config.json"
    if (Test-Path $configSource) {
        Copy-Item -Path $configSource -Destination (Join-Path $packageDir "docker-service-config.json.example")
        Write-Info ("Copied example config file")
    }

    # Copy README
    $readmeSource = Join-Path $repoRoot "README.md"
    if (Test-Path $readmeSource) {
        Copy-Item -Path $readmeSource -Destination (Join-Path $packageDir "README.md")
        Write-Info ("Copied README")
    }

    # Create archive
    $archiveExtension = if ($target.GOOS -eq "windows") { ".zip" } else { ".tar.gz" }
    $archivePath = Join-Path $outputFullPath ("{0}{1}" -f $packageName, $archiveExtension)
    if (Test-Path $archivePath) {
        Remove-Item -Force $archivePath
    }

    Write-Info ("Packaging {0}" -f $archivePath)
    
    if ($target.GOOS -eq "windows") {
        Compress-Archive -Path (Join-Path $packageDir "*") -DestinationPath $archivePath
    } else {
        # Use tar for Linux/macOS (tar is available on Windows 10+)
        Push-Location $packageDir
        try {
            tar -czf $archivePath *
            if ($LASTEXITCODE -ne 0) {
                Write-Error ("Failed to create tar archive for {0}/{1}" -f $target.GOOS, $target.GOARCH)
                Pop-Location
                continue
            }
        } finally {
            Pop-Location
        }
    }

    Remove-Item -Recurse -Force $packageDir

    Remove-Item Env:GOOS -ErrorAction SilentlyContinue
    Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
    Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue
}

Write-Info ("Release artifacts available in: $outputFullPath")
Write-Info ("")
Write-Info ("Generated files:")
Get-ChildItem -Path $outputFullPath | Where-Object { $_.Extension -eq ".zip" -or $_.Extension -eq ".gz" } | ForEach-Object {
    $size = [math]::Round($_.Length / 1MB, 2)
    Write-Info ("  - $($_.Name) ($size MB)")
}

