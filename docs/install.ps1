# Instalador do Ferrolho (CLI + app) para Windows. / Ferrolho (CLI + app) installer for Windows.
#   irm https://lvdamaceno.github.io/ferrolho/install.ps1 | iex
#   & ([scriptblock]::Create((irm https://lvdamaceno.github.io/ferrolho/install.ps1))) -Version v0.8.1
# Baixa o pacote da release, confere o SHA-256, instala em %LOCALAPPDATA%\Ferrolho e põe a pasta cli no PATH do usuário.
# Downloads the release package, verifies SHA-256, installs to %LOCALAPPDATA%\Ferrolho and adds its cli folder to the user PATH.
param([string]$Version = "", [string]$Prefix = "$env:LOCALAPPDATA\Ferrolho")
$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"
$repo = "lvdamaceno/ferrolho"

$arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
$asset = "ferrolho-windows-$arch.zip"

if (-not $Version) {
  $resp = Invoke-WebRequest -Uri "https://github.com/$repo/releases/latest" -MaximumRedirection 0 -SkipHttpErrorCheck -ErrorAction SilentlyContinue
  $loc = $resp.Headers.Location
  if (-not $loc) { throw "Nao consegui descobrir a ultima versao / could not find the latest version" }
  $Version = ([string]$loc).Split("/")[-1]
}
if ($Version -notmatch '^v\d+\.\d+\.\d+$') { throw "Versao invalida / invalid version: $Version (use vX.Y.Z)" }
$base = "https://github.com/$repo/releases/download/$Version"

$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("ferrolho-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $tmp | Out-Null
try {
  Write-Host "Baixando / Downloading $asset ($Version)..."
  Invoke-WebRequest -Uri "$base/$asset" -OutFile (Join-Path $tmp $asset)
  Invoke-WebRequest -Uri "$base/SHA256SUMS.txt" -OutFile (Join-Path $tmp "SHA256SUMS.txt")
  $line = Get-Content (Join-Path $tmp "SHA256SUMS.txt") | Where-Object { $_ -match "\s\*?$([regex]::Escape($asset))$" } | Select-Object -First 1
  if (-not $line) { throw "$asset nao consta no SHA256SUMS.txt / is not listed in SHA256SUMS.txt" }
  $want = ($line -split "\s+")[0].ToLower()
  $got = (Get-FileHash (Join-Path $tmp $asset) -Algorithm SHA256).Hash.ToLower()
  if ($want -ne $got) { throw "SHA-256 nao confere / mismatch (esperado/expected $want, recebido/got $got). Nada foi instalado / Nothing was installed." }
  Write-Host "SHA-256 conferido / verified."

  New-Item -ItemType Directory -Force -Path $Prefix | Out-Null
  Expand-Archive -Path (Join-Path $tmp $asset) -DestinationPath $Prefix -Force
} finally {
  Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}

$cli = Join-Path $Prefix "cli"
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (($userPath -split ";") -notcontains $cli) {
  [Environment]::SetEnvironmentVariable("Path", ($userPath.TrimEnd(";") + ";" + $cli), "User")
  Write-Host "Adicionado ao PATH do usuario / Added to the user PATH: $cli (abra um novo terminal / open a new terminal)"
}
Write-Host "Instalado em / Installed at $Prefix"
Write-Host "Abra a interface no navegador com / Open the web interface with:  ferrolho ui"
