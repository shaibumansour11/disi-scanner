# DisiScanner installer for Windows (PowerShell).
#   irm https://disiscanner.example.com/install.ps1 | iex
#
# Downloads the latest prebuilt binary from GitHub releases and installs it to
# %LOCALAPPDATA%\DisiScanner\bin, adding that to your user PATH.
$ErrorActionPreference = "Stop"

$repo = "YOUR-ORG/disiscanner"

function Say($m) { Write-Host "==> $m" -ForegroundColor Cyan }
function Die($m) { Write-Host "error: $m" -ForegroundColor Red; exit 1 }

if ($repo -like "YOUR-ORG/*") { Die "set `$repo in this script to your release repository" }

# --- detect architecture ----------------------------------------------------
$arch = switch ($env:PROCESSOR_ARCHITECTURE) {
  "AMD64" { "amd64" }
  "ARM64" { "arm64" }
  default { Die "unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)" }
}
$asset = "disiscanner_windows_$arch.zip"

if ($env:DISISCANNER_VERSION) {
  $url = "https://github.com/$repo/releases/download/$($env:DISISCANNER_VERSION)/$asset"
} else {
  $url = "https://github.com/$repo/releases/latest/download/$asset"
}

# --- download & extract -----------------------------------------------------
$tmp = Join-Path $env:TEMP ("disiscanner-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $tmp -Force | Out-Null
try {
  Say "Downloading $asset"
  $zip = Join-Path $tmp $asset
  Invoke-WebRequest -Uri $url -OutFile $zip -UseBasicParsing
  Expand-Archive -Path $zip -DestinationPath $tmp -Force

  $dir = Join-Path $env:LOCALAPPDATA "DisiScanner\bin"
  New-Item -ItemType Directory -Path $dir -Force | Out-Null
  Copy-Item -Path (Join-Path $tmp "disiscanner.exe") -Destination (Join-Path $dir "disiscanner.exe") -Force
  Say "Installed disiscanner.exe to $dir"

  # --- add to the FRONT of user PATH ----------------------------------------
  # Prepend, so this install wins over any older disiscanner (e.g. one from
  # `go install` in %USERPROFILE%\go\bin) that would otherwise shadow it.
  $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
  $clean = ($userPath -split ';' | Where-Object { $_ -and $_ -ne $dir }) -join ';'
  [Environment]::SetEnvironmentVariable("Path", "$dir;$clean", "User")
  Say "Added $dir to the front of your user PATH (restart your terminal to pick it up)"
  $env:Path = "$dir;$env:Path"

  & (Join-Path $dir "disiscanner.exe") version

  # Warn about an older disiscanner that may shadow this one in existing terminals.
  $gobin = Join-Path $env:USERPROFILE "go\bin\disiscanner.exe"
  if (Test-Path $gobin) {
    Write-Host "note: another disiscanner exists at $gobin" -ForegroundColor Yellow
    Write-Host "      open a NEW terminal so this install wins, or remove the old one." -ForegroundColor Yellow
  }
  Say "Done. Open a new terminal, then:  disiscanner scan --target http://localhost:3000"
}
finally {
  Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}
