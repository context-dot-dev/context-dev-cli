# Download the standalone executable and verify it before running setup.
& {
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

  # Draw a bar only in a real console. Redirected output and CI logs stay quiet.
  $console = $Host.Name -eq 'ConsoleHost' -and -not [Console]::IsOutputRedirected
  $columns = try { [Console]::WindowWidth } catch { 0 }
  $bar = $console -and -not $env:NO_COLOR -and $env:TERM -ne 'dumb' -and $columns -ge 76
  if ($console -and -not $bar) { Write-Host 'Downloading Context.dev...' }

  function Clear-Bar {
    if ($bar) { Write-Host -NoNewline ("`r" + ' ' * 75 + "`r") }
  }
  function Show-Bar([long]$done, [long]$total) {
    if (-not $bar) { return }
    if ($done -gt 0 -and $total -le 0) {
      # The server sent no usable size.
      Write-Host -NoNewline ("`r  Downloading Context.dev  {0:n1} MB".PadRight(75) -f ($done / 1e6))
      return
    }
    $share = if ($total -gt 0) { [Math]::Min(1.0, $done / $total) } else { 0.0 }
    $fill = [int][Math]::Floor(24 * $share)
    $size = if ($total -gt 0) { '{0:n1} of {1:n1} MB' -f ($done / 1e6), ($total / 1e6) } else { '' }
    Write-Host -NoNewline "`r  Downloading Context.dev  "
    Write-Host -NoNewline -ForegroundColor Blue ([string][char]0x2588 * $fill)
    Write-Host -NoNewline -ForegroundColor DarkGray ([string][char]0x2591 * (24 - $fill))
    Write-Host -NoNewline ('  {0,3}%  {1,-15}' -f [Math]::Floor(100 * $share), $size)
  }
  # PowerShell cannot act on Ctrl-C inside a blocked network call, so return to it often.
  # Give up when nothing arrives for a minute, so an unattended install cannot hang.
  $patience = 60
  function Wait-Task($task, [scriptblock]$waiting = {}) {
    $idle = [System.Diagnostics.Stopwatch]::StartNew()
    while (-not $task.Wait(100)) {
      if ($idle.Elapsed.TotalSeconds -ge $patience) { throw "No data arrived for $patience seconds." }
      & $waiting
    }
    $task.Result
  }
  # Stream the file. Invoke-WebRequest's own progress display slows Windows PowerShell 5.1 down.
  function Save-Asset([string]$file, [bool]$follow) {
    $request = $response = $target = $null
    try {
      $request = [System.Net.WebRequest]::Create("$base/$file")
      $request.UserAgent = 'context-dev-installer'
      $response = Wait-Task $request.GetResponseAsync()
      if ($response.ResponseUri.Scheme -ne 'https') { throw 'The server redirected to an unsafe address.' }
      $total = $response.ContentLength
      $source = $response.GetResponseStream()
      $target = [System.IO.File]::Create((Join-Path $dir $file))
      $buffer = New-Object byte[] 65536
      $clock = [System.Diagnostics.Stopwatch]::StartNew()
      [long]$done = 0
      $show = { if ($follow) { Show-Bar $done $total } }
      while (($read = Wait-Task $source.ReadAsync($buffer, 0, $buffer.Length) $show) -gt 0) {
        $target.Write($buffer, 0, $read)
        $done += $read
        if ($clock.ElapsedMilliseconds -ge 100) {
          & $show
          $clock.Restart()
        }
      }
      if ($total -ge 0 -and $done -ne $total) { throw 'The connection closed early.' }
      & $show
    } catch {
      throw "Download failed. Nothing installed. $($_.Exception.GetBaseException().Message)"
    } finally {
      # Closing an unfinished response can wait for the rest of it. Abort first.
      if ($request) { $request.Abort() }
      if ($response) { $response.Close() }
      if ($target) { $target.Dispose() }
    }
  }
  function Get-Expected([string]$file) {
    $found = [regex]::Match($manifest, '(?m)^([a-f0-9]{64})  ' + [regex]::Escape($file) + '\r?$')
    if ($found.Success) { $found.Groups[1].Value }
  }
  function Assert-Asset([string]$file) {
    # Windows PowerShell started from PowerShell 7 cannot always load Get-FileHash.
    $sha = [System.Security.Cryptography.SHA256]::Create()
    $source = [System.IO.File]::OpenRead((Join-Path $dir $file))
    try {
      $actual = [BitConverter]::ToString($sha.ComputeHash($source)).Replace('-', '')
    } finally {
      $source.Dispose()
      $sha.Dispose()
    }
    $expected = Get-Expected $file
    if (-not $expected -or $actual -ne $expected) { throw 'Checksum mismatch. Nothing installed.' }
  }

  $name = "context-dev-windows-$arch.exe"
  $dir = Join-Path ([System.IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
  New-Item -Path $dir -ItemType Directory | Out-Null
  try {
    $exe = Join-Path $dir $name
    $cancelled = $true
    try {
      Show-Bar 0 0
      Save-Asset 'checksums.txt' $false
      $manifest = [System.IO.File]::ReadAllText((Join-Path $dir 'checksums.txt'))
      # Older releases have no compressed file.
      $asset = if (Get-Expected "$name.gz") { "$name.gz" } else { $name }
      Save-Asset $asset $true
      Assert-Asset $asset
      if ($asset -ne $name) {
        $packed = New-Object System.IO.Compression.GZipStream ([System.IO.File]::OpenRead((Join-Path $dir $asset))), ([System.IO.Compression.CompressionMode]::Decompress)
        try {
          $target = [System.IO.File]::Create($exe)
          try { $packed.CopyTo($target) } finally { $target.Dispose() }
        } finally {
          $packed.Dispose()
        }
        Assert-Asset $name
      }
      $cancelled = $false
    } catch {
      $cancelled = $false
      throw
    } finally {
      Clear-Bar
      if ($cancelled -and $console) { Write-Host 'Cancelled. Nothing installed.' }
    }
    if ($bar) {
      Write-Host -NoNewline -ForegroundColor Green ('  ' + [char]0x2713)
      Write-Host (' Downloaded and verified ({0:n1} MB)' -f ((Get-Item -LiteralPath (Join-Path $dir $asset)).Length / 1e6))
    }
    & $exe init @args
    if ($LASTEXITCODE -ne 0) { throw "Setup exited with $LASTEXITCODE" }
  } finally {
    Remove-Item -LiteralPath $dir -Recurse -Force
  }
} @args
