# MSYS2 UCRT64
$msys2 = "D:\softwares\msys64\ucrt64\bin"

# 指定 C 编译器
$env:CC = "$msys2\gcc.exe"

# 临时调整 PATH
$env:PATH = "$msys2;C:\Windows\System32;C:\Windows;" + (
    ($env:PATH -split ';' | Where-Object {
        $_ -and $_ -notmatch 'Anaconda|msys64\\usr\\bin|mingw-w64'
    }) -join ';'
)

Write-Host "Go Race Detector Environment Ready!" -ForegroundColor Green