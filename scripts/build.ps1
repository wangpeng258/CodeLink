[CmdletBinding()]
param(
    [ValidateSet('amd64', 'arm64', 'all')][string] $Arch = 'all',
    [string] $Output = 'dist',
    [switch] $Verify
)
$ErrorActionPreference = 'Stop'
$original = @($env:GOOS, $env:GOARCH, $env:CGO_ENABLED)
$testEnv = @($env:CODELINK_TEST_EXE, $env:CODELINK_TEST_ARCH)
function Invoke-CodeLinkGo {
    & go @args
    if ($LASTEXITCODE -ne 0) { throw "Go failed with exit code $LASTEXITCODE" }
}
Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    $env:GOARCH = $null
    $env:GOOS = $null
    $env:CGO_ENABLED = '0'
    if ($Verify) {
        Invoke-CodeLinkGo mod tidy -diff
        Invoke-CodeLinkGo mod verify
        Invoke-CodeLinkGo vet ./...
        Invoke-CodeLinkGo test -count=1 ./...
    }
    Invoke-CodeLinkGo run ./tools/resources
    $null = New-Item -ItemType Directory -Force -Path $Output
    $targets = if ($Arch -eq 'all') { 'amd64', 'arm64' } else { $Arch }
    $env:GOOS = 'windows'
    foreach ($target in $targets) {
        $env:GOARCH = $target
        $file = Join-Path $Output "CodeLink-windows-$target.exe"
        Invoke-CodeLinkGo build -trimpath '-buildvcs=false' '-ldflags=-s -w -H=windowsgui' -o $file ./cmd/codelink
        $bytes = [IO.File]::ReadAllBytes((Resolve-Path $file).Path)
        $pe = [BitConverter]::ToInt32($bytes, 60)
        $machine = if ($target -eq 'amd64') { 0x8664 } else { 0xaa64 }
        if ([BitConverter]::ToUInt16($bytes, $pe + 4) -ne $machine -or
            [BitConverter]::ToUInt16($bytes, $pe + 92) -ne 2 -or
            [BitConverter]::ToUInt32($bytes, $pe + 152) -eq 0) {
            throw "Invalid machine, subsystem or resources for $file"
        }
        if ($Verify -and $IsWindows) {
            $env:CODELINK_TEST_EXE = (Resolve-Path $file).Path
            $env:CODELINK_TEST_ARCH = $target
            $env:GOARCH = $null
            Invoke-CodeLinkGo test -count=1 -run '^TestAssembledUpdate$' ./internal/app
        }
        Get-FileHash -Algorithm SHA256 -LiteralPath $file
    }
} finally {
    $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = $original
    $env:CODELINK_TEST_EXE, $env:CODELINK_TEST_ARCH = $testEnv
    Pop-Location
}
