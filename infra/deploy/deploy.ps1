# Builds the backend for Linux and deploys it to the VM.
#
# Usage (PowerShell, from anywhere in the repository):
#   ./infra/deploy/deploy.ps1
#   ./infra/deploy/deploy.ps1 -Server whoknows   # an alias from ~/.ssh/config
#
# Requires Go, and setup_server.sh to have been run on the VM once.

param(
    [string]$Server = "azureuser@4.165.103.251"
)

$ErrorActionPreference = "Stop"

# Native commands (go, scp, ssh) do not throw on failure, so check each one.
function Invoke-Checked([string]$Description, [scriptblock]$Command) {
    & $Command
    if ($LASTEXITCODE -ne 0) { throw "$Description failed (exit code $LASTEXITCODE)" }
}

$repo = Resolve-Path "$PSScriptRoot/../.."
$bin = Join-Path $repo "backend/bin"

# Cross-compile a static Linux binary. The SQLite driver is pure Go, so no
# C compiler is needed (CGO_ENABLED=0). Templates and static files are
# embedded, so the binary is all the server needs.
Push-Location (Join-Path $repo "backend")
$env:GOOS = "linux"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
try {
    Invoke-Checked "Build server" { go build -trimpath -o "$bin/whoknows" ./cmd/server }
    Invoke-Checked "Build seed" { go build -trimpath -o "$bin/whoknows-seed" ./cmd/seed }
} finally {
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
    Pop-Location
}

Write-Host "Uploading to $Server ..."
Invoke-Checked "Upload" { scp "$bin/whoknows" "$bin/whoknows-seed" "${Server}:/tmp/" }

# Replace the binaries and restart the service in one SSH session.
$remote = "sudo install -m 755 /tmp/whoknows /tmp/whoknows-seed /opt/whoknows/ " +
          "&& rm /tmp/whoknows /tmp/whoknows-seed " +
          "&& sudo systemctl restart whoknows " +
          "&& sleep 1 && systemctl is-active whoknows"
Invoke-Checked "Restart" { ssh $Server $remote }

Write-Host "Deployed. Check: curl http://4.165.103.251/health"
