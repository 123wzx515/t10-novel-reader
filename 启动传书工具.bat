@echo off
setlocal
cd /d "%~dp0pc"

where pyw >nul 2>nul
if not errorlevel 1 (
    start "" pyw -3 reader_gui.py
    exit /b 0
)

where pythonw >nul 2>nul
if not errorlevel 1 (
    start "" pythonw reader_gui.py
    exit /b 0
)

where py >nul 2>nul
if not errorlevel 1 (
    start "" py -3 reader_gui.py
    exit /b 0
)

echo Python 3 was not found. Please install Python 3.10 or newer, then run this file again.
pause
exit /b 1
