# EnvLock 1-line installer for Windows (PowerShell)
# Usage: irm https://envlock.itskdhere.com/install | iex
# Fallback: irm https://github.com/itskdhere/envlock/releases/latest/download/install.ps1 | iex

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

$Repo = "itskdhere/envlock"
$InstallDir = if ($env:ENVLOCK_INSTALL_DIR) { $env:ENVLOCK_INSTALL_DIR } else { "$Home\.envlock\bin" }

$Found = @(Get-Command envlock.exe -All -CommandType Application -ErrorAction SilentlyContinue)
foreach ($Existing in $Found) {
    $Owner = $null
    if ($Existing.Source -match '\\WinGet\\') {
        $Owner = "WinGet"; $Update = "winget upgrade itskdhere.envlock"
    } elseif ((& $Existing.Source version) -match '\(dev\)') {
        $Owner = "go install"; $Update = "go install github.com/itskdhere/envlock@latest"
    }
    if ($Owner) {
        Write-Error "Error: EnvLock at $($Existing.Source) was installed with $Owner. Update it with: $Update`nTo use this installer instead, remove that copy first."
        return
    }
}

$Verb, $Done = if ($Found) { "Updating", "updated" } else { "Installing", "installed" }
Write-Host "$Verb EnvLock on Windows..." -ForegroundColor Cyan

# 1. Determine Architecture
# A 32-bit PowerShell reports x86 here and the real architecture in PROCESSOR_ARCHITEW6432.
$NativeArch = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
switch ($NativeArch) {
    "AMD64" { $Arch = "amd64" }
    "ARM64" { $Arch = "arm64" }
    default {
        Write-Error "Unsupported architecture: $NativeArch. EnvLock supports Windows AMD64 and ARM64."
        return
    }
}

Write-Host "Detected platform: windows/$Arch"

# 2. Determine latest version
if ($env:ENVLOCK_VERSION) {
    $Tag = $env:ENVLOCK_VERSION
} else {
    Write-Host "Fetching latest release from GitHub..."
    $Tag = $null

    # Try release redirect first to avoid GitHub API rate limits
    try {
        $Req = [System.Net.HttpWebRequest]::Create("https://github.com/$Repo/releases/latest")
        $Req.AllowAutoRedirect = $false
        $Req.UserAgent = "EnvLock-Installer"
        $Resp = $Req.GetResponse()
        $Location = $Resp.GetResponseHeader("Location")
        $Resp.Close()
        if ($Location) {
            $Tag = $Location.Substring($Location.LastIndexOf('/') + 1).Trim()
        }
    } catch {
        # Redirect did not resolve, fallback to REST API
    }

    if (-not $Tag) {
        try {
            $Release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -UseBasicParsing -Headers @{ "User-Agent" = "EnvLock-Installer" }
            if ($Release -and $Release.tag_name) {
                $Tag = $Release.tag_name.Trim()
            }
        } catch {
            # REST API did not resolve
        }
    }

    if (-not $Tag) {
        Write-Error 'Error: Could not determine the latest release. Set $env:ENVLOCK_VERSION (e.g. v0.11.0) to install a specific one.'
        return
    }
}

$CleanVer = $Tag -replace '^[vV]', ''
$FileName = "envlock_${CleanVer}_windows_${Arch}.zip"
$DownloadUrl = "https://github.com/$Repo/releases/download/$Tag/$FileName"
$ChecksumUrl = "https://github.com/$Repo/releases/download/$Tag/checksums.txt"

Write-Host "Downloading EnvLock $Tag from $DownloadUrl..."

# 3. Download and extract to temporary directory
$TempZip = Join-Path ([System.IO.Path]::GetTempPath()) $FileName
$TempChecksum = Join-Path ([System.IO.Path]::GetTempPath()) "checksums_$([System.Guid]::NewGuid().ToString('N')).txt"
$TempExtract = Join-Path ([System.IO.Path]::GetTempPath()) "envlock_install_$([System.Guid]::NewGuid().ToString('N'))"

$HasCurl = [bool](Get-Command curl.exe -ErrorAction SilentlyContinue)
$IsInteractive = [Environment]::UserInteractive -and (-not [Console]::IsOutputRedirected)

try {
    try {
        if ($HasCurl) {
            $CurlArgs = if ($IsInteractive) { @("-#", "-fLo", $TempZip, $DownloadUrl) } else { @("-sSL", "-f", "-o", $TempZip, $DownloadUrl) }
            & curl.exe @CurlArgs
            if ($LASTEXITCODE -ne 0) {
                Write-Error "Error: Failed to download release asset from $DownloadUrl"
                return
            }
        } else {
            Invoke-WebRequest -Uri $DownloadUrl -OutFile $TempZip -UseBasicParsing
        }
    } catch {
        Write-Error "Error: Failed to download release asset from $DownloadUrl"
        return
    }

    # Verify SHA-256 Checksum
    Write-Host "Verifying SHA-256 checksum..."
    $ExpectedHash = $null
    try {
        if ($HasCurl) {
            & curl.exe -sSL -f -o $TempChecksum $ChecksumUrl
        } else {
            Invoke-WebRequest -Uri $ChecksumUrl -OutFile $TempChecksum -UseBasicParsing
        }
        if (Test-Path $TempChecksum) {
            $Lines = Get-Content $TempChecksum
            foreach ($line in $Lines) {
                if ($line -match "\s+$([regex]::Escape($FileName))$") {
                    $ExpectedHash = ($line -split '\s+')[0].Trim().ToLower()
                    break
                }
            }
        }
    } catch {
        # Handled below: a missing checksum stops the install.
    }

    if (-not $ExpectedHash) {
        Write-Error "Error: No checksum for $FileName in $ChecksumUrl"
        return
    }
    $ActualHash = (Get-FileHash -Path $TempZip -Algorithm SHA256).Hash.ToLower()
    if ($ExpectedHash -ne $ActualHash) {
        Write-Error "Error: Checksum verification failed for $FileName!`n  Expected: $ExpectedHash`n  Actual:   $ActualHash"
        return
    }
    Write-Host "Checksum verified successfully ($($ActualHash.Substring(0, 16))...)" -ForegroundColor Green

    Expand-Archive -Path $TempZip -DestinationPath $TempExtract -Force

    # 4. Install binaries (envlock.exe & el.exe)
    if (-not (Test-Path $InstallDir)) {
        New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    }

    Write-Host "Installing to $InstallDir..."
    $EnvlockExe = Join-Path $InstallDir "envlock.exe"
    $ElExe = Join-Path $InstallDir "el.exe"

    Copy-Item (Join-Path $TempExtract "envlock.exe") $EnvlockExe -Force

    # Create link for el.exe -> envlock.exe (HardLink on NTFS; fallback to copy if unsupported)
    if (Test-Path $ElExe) {
        Remove-Item -Path $ElExe -Force -ErrorAction SilentlyContinue
    }

    $LinkType = "copy"
    try {
        New-Item -ItemType HardLink -Path $ElExe -Target $EnvlockExe -Force -ErrorAction Stop | Out-Null
        $LinkType = "hardlink to envlock.exe"
    } catch {
        Copy-Item (Join-Path $TempExtract "el.exe") $ElExe -Force
    }

    Write-Host "`nSuccessfully $Done EnvLock in: $InstallDir" -ForegroundColor Green
    Write-Host "  • envlock -> $EnvlockExe" -ForegroundColor Green
    Write-Host "  • el      -> $LinkType" -ForegroundColor Green
    Write-Host ""

    # 5. Add to User PATH if not present
    # Use the raw registry value so entries like %USERPROFILE%\bin stay unexpanded.
    $UserPath = (Get-Item -Path 'HKCU:\Environment').GetValue('Path', '', 'DoNotExpandEnvironmentNames')
    $Paths = if ($UserPath) { $UserPath -split ';' } else { @() }
    $NormalizedInstallDir = $InstallDir.TrimEnd('\')
    $AlreadyInPath = $Paths | Where-Object { [Environment]::ExpandEnvironmentVariables($_).TrimEnd('\') -ieq $NormalizedInstallDir }

    if (-not $AlreadyInPath) {
        $NewPath = (($Paths + $InstallDir) -join ';').Trim(';')
        Set-ItemProperty -Path 'HKCU:\Environment' -Name Path -Value $NewPath -Type ExpandString
        # The registry write alone doesn't notify open programs; this .NET call broadcasts WM_SETTINGCHANGE.
        [Environment]::SetEnvironmentVariable('ENVLOCK_PATH_REFRESH', $null, 'User')
        $env:Path = "$env:Path;$InstallDir"
        Write-Host "Notice: Added $InstallDir to your User PATH!" -ForegroundColor Yellow
        Write-Host "You can now run 'envlock' or 'el' from any terminal." -ForegroundColor Yellow
        Write-Host ""
    }

    $UninstallScript = Join-Path $InstallDir "envlock-uninstall.ps1"
    Set-Content -Path $UninstallScript -Encoding UTF8 -Value @'
$ErrorActionPreference = "Stop"
$Dir = $PSScriptRoot

Get-Item (Join-Path $Dir "envlock.exe"), (Join-Path $Dir "el.exe"), $PSCommandPath -ErrorAction SilentlyContinue | Remove-Item -Force

# A folder that still holds other files may be shared, so it stays on PATH.
if (-not (Get-ChildItem $Dir -Force)) {
    Remove-Item $Dir -Force
    $UserPath = (Get-Item -Path 'HKCU:\Environment').GetValue('Path', '', 'DoNotExpandEnvironmentNames')
    $Kept = $UserPath -split ';' | Where-Object { $_ -and [Environment]::ExpandEnvironmentVariables($_).TrimEnd('\') -ine $Dir.TrimEnd('\') }
    Set-ItemProperty -Path 'HKCU:\Environment' -Name Path -Value ($Kept -join ';') -Type ExpandString
    [Environment]::SetEnvironmentVariable('ENVLOCK_PATH_REFRESH', $null, 'User')
}

Remove-Item 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\EnvLock' -Recurse -Force -ErrorAction SilentlyContinue
Write-Host "EnvLock uninstalled. Keys in $env:APPDATA\envlock were kept."
'@

    $ArpKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\EnvLock'
    New-Item -Path $ArpKey -Force | Out-Null
    Set-ItemProperty -Path $ArpKey -Name DisplayName -Value "EnvLock"
    Set-ItemProperty -Path $ArpKey -Name DisplayVersion -Value $CleanVer
    Set-ItemProperty -Path $ArpKey -Name Publisher -Value "itskdhere"
    Set-ItemProperty -Path $ArpKey -Name DisplayIcon -Value $EnvlockExe
    Set-ItemProperty -Path $ArpKey -Name Comments -Value "Zero-cloud, tamper-evident encryption for .env files"
    Set-ItemProperty -Path $ArpKey -Name HelpLink -Value "https://envlock.itskdhere.com/docs"
    Set-ItemProperty -Path $ArpKey -Name URLInfoAbout -Value "https://envlock.itskdhere.com"
    Set-ItemProperty -Path $ArpKey -Name URLUpdateInfo -Value "https://envlock.itskdhere.com/update"
    Set-ItemProperty -Path $ArpKey -Name Readme -Value "https://github.com/$Repo#readme"
    Set-ItemProperty -Path $ArpKey -Name InstallSource -Value "https://github.com/$Repo/releases/tag/$Tag"
    Set-ItemProperty -Path $ArpKey -Name InstallDate -Value (Get-Date -Format yyyyMMdd)
    # A hardlinked el.exe takes no extra space.
    $Size = (Get-Item $EnvlockExe).Length
    if ($LinkType -eq "copy") { $Size += (Get-Item $ElExe).Length }
    Set-ItemProperty -Path $ArpKey -Name EstimatedSize -Value ([int][math]::Ceiling($Size / 1KB)) -Type DWord
    Set-ItemProperty -Path $ArpKey -Name InstallLocation -Value $InstallDir
    Set-ItemProperty -Path $ArpKey -Name UninstallString -Value "powershell.exe -NoProfile -ExecutionPolicy Bypass -File `"$UninstallScript`""
    Set-ItemProperty -Path $ArpKey -Name NoModify -Value 1 -Type DWord
    Set-ItemProperty -Path $ArpKey -Name NoRepair -Value 1 -Type DWord

    & $EnvlockExe --version
} finally {
    Remove-Item $TempZip -ErrorAction SilentlyContinue
    Remove-Item $TempExtract -Recurse -Force -ErrorAction SilentlyContinue
    if ($TempChecksum) { Remove-Item $TempChecksum -ErrorAction SilentlyContinue }
}
