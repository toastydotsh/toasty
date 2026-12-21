# Prove an installed or upgraded toasty keeps reading an existing signed-in
# configuration without contacting a live API.
function New-ConfigProbe([string]$Directory) {
    New-Item -ItemType Directory -Path $Directory -Force | Out-Null
    $env:TOASTY_CONFIG_DIR = Join-Path $Directory 'config'
    $env:TOASTY_API_URL = 'http://127.0.0.1:1'
    & toasty logout | Out-Null
    if ($LASTEXITCODE) { throw 'Cannot initialize probe config' }
    '{"session_token":"fixture-only-session"}' | Set-Content "$env:TOASTY_CONFIG_DIR\config.json" -Encoding ascii
    Test-ConfigProbe $Directory
}

function Test-ConfigProbe([string]$Directory) {
    $env:TOASTY_CONFIG_DIR = Join-Path $Directory 'config'
    $env:TOASTY_API_URL = 'http://127.0.0.1:1'
    & toasty machine list | Out-Null
    if ($LASTEXITCODE) { throw 'Installed toasty cannot read its configuration' }
    $config = Get-Content "$env:TOASTY_CONFIG_DIR\config.json" -Raw
    if ($config -notmatch 'fixture-only-session') { throw 'Install or upgrade lost the signed-in configuration' }
}
