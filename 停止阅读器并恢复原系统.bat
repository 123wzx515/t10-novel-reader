@echo off
setlocal
set "ADB=%~dp0pc\adb\adb.exe"
set "TMPDIR=%~dp0pc\data\adb_tmp"
if not exist "%TMPDIR%" mkdir "%TMPDIR%"
set "TEMP=%TMPDIR%"
set "TMP=%TMPDIR%"
set "ANDROID_ADB_SERVER_PORT=15037"

if not exist "%ADB%" (
    echo adb.exe not found: "%ADB%"
    pause
    exit /b 1
)

"%ADB%" shell /mnt/app/novel/reader --stop
if errorlevel 1 (
    echo.
    echo Failed to stop the reader. Make sure the pen is connected by USB.
) else (
    echo.
    echo The reader has been stopped and the stock system restored.
)
pause
exit /b 0
