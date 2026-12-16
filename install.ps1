# Installs upkeep for the current user, or updates it to the latest release.
#
#   irm https://raw.githubusercontent.com/benfo/upkeep/main/install.ps1 | iex
#
# Set these first to change what it does:
#   $env:UPKEEP_VERSION         a release to install, such as v0.5.0, instead of the latest
#   $env:UPKEEP_INSTALL_DIR     the folder to install into, instead of %LOCALAPPDATA%\Programs\upkeep
#   $env:UPKEEP_NO_MODIFY_PATH  set to 1 to leave PATH alone

& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue' # the progress bar makes Windows PowerShell downloads many times slower
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    # PROCESSOR_ARCHITEW6432 holds the machine's own architecture when PowerShell itself runs emulated.
    $machine = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    $arch = switch ($machine) {
        'AMD64' { 'amd64' }
        'ARM64' { 'arm64' }
        default { throw "upkeep has no build for $machine Windows." }
    }

    $release = if ($env:UPKEEP_VERSION) { "download/v$($env:UPKEEP_VERSION.TrimStart('v'))" } else { 'latest/download' }
    $base = "https://github.com/benfo/upkeep/releases/$release"
    $archive = "upkeep_windows_$arch.zip"
    $dir = if ($env:UPKEEP_INSTALL_DIR) { $env:UPKEEP_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\upkeep' }

    $work = Join-Path ([IO.Path]::GetTempPath()) "upkeep-install-$([Guid]::NewGuid().ToString('N'))"
    New-Item -ItemType Directory -Path $work | Out-Null
    try {
        Write-Host "Downloading $archive"
        Invoke-WebRequest "$base/$archive" -OutFile (Join-Path $work $archive) -UseBasicParsing
        Invoke-WebRequest "$base/checksums.txt" -OutFile (Join-Path $work 'checksums.txt') -UseBasicParsing

        $line = Get-Content (Join-Path $work 'checksums.txt') | Where-Object { $_ -match "\s\*?$([regex]::Escape($archive))$" } | Select-Object -First 1
        if (-not $line) { throw "checksums.txt of the release doesn't list $archive." }
        $want = ($line -split '\s+')[0]
        # .NET does the hashing and unzipping: the cmdlets for them live in modules that some shells fail to load.
        $sha = [Security.Cryptography.SHA256]::Create()
        $stream = [IO.File]::OpenRead((Join-Path $work $archive))
        try { $got = -join ($sha.ComputeHash($stream) | ForEach-Object { $_.ToString('x2') }) }
        finally { $stream.Dispose(); $sha.Dispose() }
        if ($got -ne $want) { throw "$archive doesn't match its checksum, so it wasn't installed. Expected $want, got $got." }

        Add-Type -AssemblyName System.IO.Compression.FileSystem
        [IO.Compression.ZipFile]::ExtractToDirectory((Join-Path $work $archive), (Join-Path $work 'out'))

        New-Item -ItemType Directory -Path $dir -Force | Out-Null
        $exe = Join-Path $dir 'up.exe'
        $old = "$exe.old"
        # Windows won't overwrite a running program but will rename it, so a running upkeep is moved aside.
        Remove-Item $old -Force -ErrorAction SilentlyContinue
        if (Test-Path $exe) { Move-Item $exe $old -Force }
        Move-Item (Join-Path $work 'out\up.exe') $exe
        Remove-Item $old -Force -ErrorAction SilentlyContinue
    }
    finally {
        Remove-Item $work -Recurse -Force -ErrorAction SilentlyContinue
    }

    $same = { param($a, $b) $a.TrimEnd('\') -ieq $b.TrimEnd('\') }
    if ($env:UPKEEP_NO_MODIFY_PATH -ne '1') {
        $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
        $entries = @($userPath -split ';' | Where-Object { $_ })
        if (-not ($entries | Where-Object { & $same $_ $dir })) {
            [Environment]::SetEnvironmentVariable('Path', (($entries + $dir) -join ';'), 'User')
            Write-Host "Added $dir to your PATH."
        }
        if (-not ($env:Path -split ';' | Where-Object { $_ -and (& $same $_ $dir) })) { $env:Path = "$($env:Path.TrimEnd(';'));$dir" }
    }

    Write-Host "Installed $(& $exe --version) to $exe"
    $first = Get-Command up -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($first -and -not (& $same (Split-Path $first.Source) $dir)) {
        Write-Host "Another up comes first on your PATH and will run instead: $($first.Source)"
    }
}
