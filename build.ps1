
if ($args.Count -ne 1) {
    Write-Host "Usage: .\build.ps1 <version>"
    exit 1
}

$version = $args[0]

$buildDir = "build"
if (-Not (Test-Path $buildDir)) {
    New-Item -ItemType Directory -Path $buildDir
}

$oses = @("windows","linux","darwin")
$arches = @("amd64","386","arm","arm64")
# 64-bit x86 / Intel / AMD CPUs
# 32-bit x86 CPUs
# 32-bit ARM CPUs (ARMv5, ARMv6, ARMv7)
# 64-bit ARM CPUs (AArch64, modern ARM processors)

$upxTargets = @(
    "windows/amd64",
    "windows/386",
    "linux/amd64",
    "linux/386"
)

foreach ($os in $oses) {
    foreach ($arch in $arches) {
        $outfile = "$buildDir\mcc-$os-$arch-$version"
        if ($os -eq "windows") { $outfile += ".exe" }

        Write-Host "Building $outfile ..."
        $env:GOOS = $os
        $env:GOARCH = $arch
        # $env:CGO_ENABLED = "0"

        go build -ldflags="-s -w" -o $outfile .\src

        if ($upxTargets -contains "$os/$arch") {
            Write-Host "Compressing $outfile with UPX..."
            upx --best --lzma $outfile
        }
    }
}
