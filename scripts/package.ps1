[CmdletBinding()]
param([string] $Tag, [string] $Directory = 'dist')
$ErrorActionPreference = 'Stop'
$manifest = [xml](Get-Content -LiteralPath "$PSScriptRoot/../resources/manifest.xml" -Raw)
if ([string]::IsNullOrEmpty($Tag)) {
    $Tag = 'v' + ($manifest.assembly.assemblyIdentity.version -replace '\.0$', '')
}
if ($Tag -cnotmatch '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$') {
    throw 'Expected a vMAJOR.MINOR.PATCH tag'
}
$version = $Tag.Substring(1)
if ($manifest.assembly.assemblyIdentity.version -ne "$version.0" -or
    !(Select-String -LiteralPath "$PSScriptRoot/../internal/app/update.go" -Pattern ('^\s*Version\s*=\s*"' + [regex]::Escape($version) + '"\s*$') -Quiet)) {
    throw 'Release tag must match CodeLink and its embedded manifest version.'
}
$null = New-Item -ItemType Directory -Force -Path 'release'
$sums = foreach ($arch in 'amd64','arm64') {
    $name = "CodeLink-$Tag-windows-$arch.exe"
    $file = Join-Path 'release' $name
    Copy-Item -LiteralPath (Join-Path $Directory "CodeLink-windows-$arch.exe") -Destination $file
    $hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $file).Hash.ToLowerInvariant()
    "$hash  $name"
}
$sums | Set-Content -LiteralPath 'release/SHA256SUMS.txt' -Encoding ascii
Write-Output $Tag
