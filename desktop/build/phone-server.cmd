@echo off
setlocal
title Gregal Server
chcp 65001 >nul
echo Gregal Server
echo.
echo Close the Gregal desktop app first. Allow access on private networks only.
echo Tanca Gregal abans de continuar. Permet l'acces nomes en xarxes privades.
echo.
set "work=%USERPROFILE%\Gregal"
if not exist "%work%\" mkdir "%work%"
cd /d "%work%" || goto failed
"%~dp0backend\gregal.exe" --phone
if not errorlevel 1 exit /b 0
:failed
echo.
echo Check your Wi-Fi and close any other running Gregal server.
pause
exit /b 1
