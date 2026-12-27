# Install a published Windows Dovctor binary without Go or administrator access.
[CmdletBinding()]
param(
    [string]$Version = $(if ($env:DOVCTOR_VERSION) { $env:DOVCTOR_VERSION } else { 'latest' }),
    [string]$InstallDir = $(if ($env:DOVCTOR_INSTALL_DIR) { $env:DOVCTOR_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\Dovctor' })
)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$repository = 'https://github.com/A-PerfectStranger/dovctor'
$temporary = $null
$staged = $null

function Assert-Version([string]$Value) {
    if ($Value -cnotmatch '\Av[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?\z') {
        throw 'Version must be a tag such as v0.1.0 or v0.2.0-rc.1.'
    }
}

function Get-ReleaseFile([string]$Url, [string]$Destination) {
    for ($attempt = 1; $attempt -le 3; $attempt++) {
        try {
            Invoke-WebRequest -UseBasicParsing -Uri $Url -OutFile $Destination -TimeoutSec 180 -ErrorAction Stop
            return
        } catch {
            if ($attempt -eq 3) { throw "Could not download $Url. Check that the release exists and your connection is working. $($_.Exception.Message)" }
        }
    }
}

try {
    if ($env:OS -ne 'Windows_NT') { throw 'Use install.sh on Linux or macOS.' }
    if ($Version -ne 'latest') { Assert-Version $Version }
    if ([string]::IsNullOrWhiteSpace($InstallDir)) { throw 'InstallDir must not be empty.' }

    # Use OS architecture so 32-bit PowerShell can select a native 64-bit binary.
    $machine = [Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITEW6432')
    if (-not $machine) { $machine = [Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITECTURE') }
    switch ($machine) {
        'AMD64' { $architecture = 'amd64' }
        'ARM64' { $architecture = 'arm64' }
        default { throw "Unsupported architecture: $machine. Only AMD64 and ARM64 are available." }
    }

    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    $temporary = Join-Path ([IO.Path]::GetTempPath()) ('dovctor-' + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $temporary | Out-Null
    if ($Version -eq 'latest') {
        $versionPath = Join-Path $temporary 'version.txt'
        Get-ReleaseFile "$repository/releases/latest/download/version.txt" $versionPath
        $Version = (Get-Content -LiteralPath $versionPath -Raw).Trim()
        Assert-Version $Version
    }

    $asset = "doc-windows-$architecture.exe"
    $binary = Join-Path $temporary $asset
    $checksums = Join-Path $temporary 'checksums.txt'
    $base = "$repository/releases/download/$Version"
    Write-Host "Downloading Dovctor $Version for windows/$architecture..."
    Get-ReleaseFile "$base/$asset" $binary
    Get-ReleaseFile "$base/checksums.txt" $checksums
    $entries = @(Get-Content -LiteralPath $checksums | Where-Object { ($_ -split '\s+').Count -eq 2 -and ($_ -split '\s+')[1] -ceq $asset })
    if ($entries.Count -ne 1) { throw 'Missing or duplicate binary checksum.' }
    $expected = ($entries[0] -split '\s+')[0]
    if ($expected -notmatch '^[0-9a-fA-F]{64}$') { throw 'Invalid SHA-256 checksum.' }
    if ((Get-FileHash -LiteralPath $binary -Algorithm SHA256).Hash -ine $expected) {
        throw 'Checksum mismatch. The existing installation was left unchanged.'
    }

    $InstallDir = [IO.Path]::GetFullPath($InstallDir)
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    $target = Join-Path $InstallDir 'doc.exe'
    if (Test-Path -LiteralPath $target) {
        $existing = Get-Item -LiteralPath $target -Force
        if ($existing.PSIsContainer -or ($existing.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
            throw "Refusing to replace a directory or symlink: $target"
        }
    }
    $staged = Join-Path $InstallDir ('.doc-' + [Guid]::NewGuid().ToString('N') + '.tmp')
    Copy-Item -LiteralPath $binary -Destination $staged
    if (Test-Path -LiteralPath $target) {
        # PowerShell converts $null to an empty string for this .NET overload.
        [IO.File]::Replace($staged, $target, [NullString]::Value)
    } else {
        [IO.File]::Move($staged, $target)
    }
    $staged = $null
    Write-Host "Installed Dovctor $Version at $target"
    Write-Host "Add this directory to your user PATH, then open a new terminal and run doc scan: $InstallDir"
} finally {
    if ($staged -and (Test-Path -LiteralPath $staged)) { Remove-Item -LiteralPath $staged -Force }
    if ($temporary -and (Test-Path -LiteralPath $temporary)) { Remove-Item -LiteralPath $temporary -Recurse -Force }
}
