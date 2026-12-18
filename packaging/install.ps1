# Download the standalone executable and verify it before running setup.
$ErrorActionPreference = 'Stop'
$arch = switch ([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()) {
  'Arm64' { 'arm64' }
  'X64' { 'amd64' }
  default { throw 'Unsupported Windows architecture' }
}
$base = 'https://github.com/context-dot-dev/context-dev-cli/releases'
if ($env:CONTEXT_DEV_VERSION) {
  if ($env:CONTEXT_DEV_VERSION -notmatch '^v\d+\.\d+\.\d+(-rc\.\d+)?$') { throw 'Invalid release tag' }
  $base += "/download/$env:CONTEXT_DEV_VERSION"
} else {
  $base += '/latest/download'
}
$name = "context-dev-windows-$arch.exe"
$dir = Join-Path ([System.IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
New-Item -Path $dir -ItemType Directory | Out-Null
try {
  $exe = Join-Path $dir $name
  Invoke-WebRequest -UseBasicParsing -Uri "$base/$name" -OutFile $exe
  $manifest = Invoke-RestMethod -Uri "$base/checksums.txt"
  $pattern = '(?m)^([a-f0-9]{64})  ' + [regex]::Escape($name) + '\r?$'
  if ($manifest -notmatch $pattern -or (Get-FileHash $exe -Algorithm SHA256).Hash -ne $Matches[1]) {
    throw 'Checksum mismatch. Nothing installed.'
  }
  & $exe init @args
  if ($LASTEXITCODE -ne 0) { throw "Setup exited with $LASTEXITCODE" }
} finally {
  Remove-Item -LiteralPath $dir -Recurse -Force
}
