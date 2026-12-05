# EnvLock uninstaller for Windows (PowerShell)
# Usage: irm https://envlock.itskdhere.com/uninstall | iex

$ErrorActionPreference = "Stop"

$ArpKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\EnvLock'
$Dir = "$Home\.envlock\bin"
if (Test-Path $ArpKey) { $Dir = (Get-ItemProperty $ArpKey).InstallLocation }
if ($env:ENVLOCK_INSTALL_DIR) { $Dir = $env:ENVLOCK_INSTALL_DIR }

if (-not (Test-Path (Join-Path $Dir "envlock.exe")) -and -not (Test-Path $ArpKey)) {
    $Found = (Get-Command envlock.exe -ErrorAction SilentlyContinue).Source
    if ($Found -match '\\WinGet\\') {
        Write-Error "Error: EnvLock at $Found was installed with WinGet. Remove it with: winget uninstall itskdhere.EnvLock"
        return
    }
    Write-Error 'Error: EnvLock not found. Set $env:ENVLOCK_INSTALL_DIR to the folder it is installed in.'
    return
}

Write-Host "Uninstalling EnvLock from $Dir..." -ForegroundColor Cyan
"envlock.exe", "el.exe", "envlock-uninstall.ps1" | ForEach-Object { Join-Path $Dir $_ } | Where-Object { Test-Path $_ } | Remove-Item -Force

# A folder that still holds other files may be shared, so it stays on PATH.
if ((Test-Path $Dir) -and -not (Get-ChildItem $Dir -Force)) { Remove-Item $Dir -Force }
if (-not (Test-Path $Dir)) {
    $UserPath = (Get-Item -Path 'HKCU:\Environment').GetValue('Path', '', 'DoNotExpandEnvironmentNames')
    $Kept = $UserPath -split ';' | Where-Object { $_ -and [Environment]::ExpandEnvironmentVariables($_).TrimEnd('\') -ine $Dir.TrimEnd('\') }
    Set-ItemProperty -Path 'HKCU:\Environment' -Name Path -Value ($Kept -join ';') -Type ExpandString
    [Environment]::SetEnvironmentVariable('ENVLOCK_PATH_REFRESH', $null, 'User')
}

Remove-Item $ArpKey -Recurse -Force -ErrorAction SilentlyContinue
Write-Host "EnvLock uninstalled. Keys in $env:APPDATA\envlock were kept." -ForegroundColor Green
