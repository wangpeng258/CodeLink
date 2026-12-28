[CmdletBinding()]
param([Parameter(Mandatory)][string] $Tag, [string] $Directory = 'dist')
$ErrorActionPreference = 'Stop'
if ($Tag -cnotmatch '^v[0-9]+\.[0-9]+\.[0-9]+$') { throw 'Expected a vMAJOR.MINOR.PATCH tag' }
$null = New-Item -ItemType Directory -Force -Path 'release'
$sums = foreach ($arch in 'amd64','arm64') {
    $name = "CodeLink-$Tag-windows-$arch.exe"
    $file = Join-Path 'release' $name
    Copy-Item -LiteralPath (Join-Path $Directory "CodeLink-windows-$arch.exe") -Destination $file
    $hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $file).Hash.ToLowerInvariant()
    "$hash  $name"
}
$sums | Set-Content -LiteralPath 'release/SHA256SUMS.txt' -Encoding ascii
