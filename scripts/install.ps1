# Installs shellpaper on Windows and turns it on for new terminals.
#
#   irm https://github.com/ekcolson/shellpaper/releases/latest/download/install.ps1 | iex
#
# It downloads the latest release for this machine, checks its sha256, puts
# shellpaper.exe in %LOCALAPPDATA%\Programs\shellpaper and runs
# "shellpaper enable". Flags for enable can be given in SHELLPAPER_ARGS,
# e.g.  $env:SHELLPAPER_ARGS = '-scene tomb -opacity 0.3'
#
# Turn it off:  shellpaper disable     (stays installed; enable brings it back)
# Remove it:    shellpaper uninstall

$ErrorActionPreference = 'Stop'

function Say($text) { Write-Host $text }
function Fail($text) { Write-Error "shellpaper: $text"; exit 1 }

$base = if ($env:SHELLPAPER_BASE_URL) { $env:SHELLPAPER_BASE_URL } else { 'https://github.com/ekcolson/shellpaper/releases' }
$bindir = if ($env:SHELLPAPER_BIN) { $env:SHELLPAPER_BIN } else { Join-Path $env:LOCALAPPDATA 'Programs\shellpaper' }

switch ($env:PROCESSOR_ARCHITECTURE) {
    'AMD64' { $arch = 'amd64' }
    'ARM64' { $arch = 'arm64' }
    default { Fail "unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)" }
}

$file = "shellpaper_windows_$arch.zip"
$tmp = Join-Path ([IO.Path]::GetTempPath()) ("shellpaper-" + [Guid]::NewGuid())
New-Item -ItemType Directory -Path $tmp | Out-Null
try {
    Say "Downloading $file"
    try {
        Invoke-WebRequest -UseBasicParsing -Uri "$base/latest/download/$file" -OutFile (Join-Path $tmp $file)
        Invoke-WebRequest -UseBasicParsing -Uri "$base/latest/download/checksums.txt" -OutFile (Join-Path $tmp 'checksums.txt')
    } catch {
        Fail "could not download from $base/latest/download/ ($($_.Exception.Message))"
    }

    $want = $null
    foreach ($line in Get-Content (Join-Path $tmp 'checksums.txt')) {
        $parts = $line -split '\s+'
        if ($parts.Count -ge 2 -and $parts[1] -eq $file) { $want = $parts[0].ToLower() }
    }
    if (-not $want) { Fail "no checksum for $file; nothing installed" }
    $got = (Get-FileHash -Algorithm SHA256 (Join-Path $tmp $file)).Hash.ToLower()
    if ($got -ne $want) { Fail "checksum mismatch for $file; nothing installed" }

    Expand-Archive -Path (Join-Path $tmp $file) -DestinationPath (Join-Path $tmp 'x')
    $src = Get-ChildItem -Path (Join-Path $tmp 'x') -Recurse -Filter 'shellpaper.exe' | Select-Object -First 1
    if (-not $src) { Fail "no shellpaper.exe in $file" }

    New-Item -ItemType Directory -Force -Path $bindir | Out-Null
    $bin = Join-Path $bindir 'shellpaper.exe'
    # A running exe can't be overwritten, but it can be renamed: move the
    # old one aside so upgrading works from a terminal shellpaper runs in.
    $old = "$bin.old"
    Remove-Item -Force $old -ErrorAction SilentlyContinue
    if (Test-Path -LiteralPath $bin) { Rename-Item -LiteralPath $bin -NewName 'shellpaper.exe.old' }
    Copy-Item -Force $src.FullName $bin
    Say "Installed $bin $(& $bin version)"
} finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}

# Read and write the user PATH raw, so %VARIABLE% entries stay unexpanded and
# the registry value keeps its kind; an account may have no user PATH yet.
$envKey = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey('Environment')
try {
    $raw = $envKey.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
    if ($null -eq $raw) { $raw = '' }
    $kind = [Microsoft.Win32.RegistryValueKind]::ExpandString
    if ($envKey.GetValueNames() -contains 'Path') { $kind = $envKey.GetValueKind('Path') }
    if (-not (($raw -split ';') -contains $bindir)) {
        $new = if ($raw) { $raw.TrimEnd(';') + ';' + $bindir } else { $bindir }
        $envKey.SetValue('Path', $new, $kind)
        $env:Path = $env:Path.TrimEnd(';') + ';' + $bindir
        Say "Added $bindir to your user PATH."
    }
} finally {
    $envKey.Close()
}

$enableArgs = @()
if ($env:SHELLPAPER_ARGS) { $enableArgs = $env:SHELLPAPER_ARGS -split '\s+' | Where-Object { $_ } }
& $bin enable @enableArgs
