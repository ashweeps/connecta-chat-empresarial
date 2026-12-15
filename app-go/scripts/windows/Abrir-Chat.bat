
@echo off
setlocal

cd /d "%~dp0"

title CONNECTA - Interfaz Grafica
color 0B

echo ==========================================
echo       CONNECTA - CHAT EMPRESARIAL
echo           Interfaz Grafica
echo          Proyecto UIDE 2026
echo ==========================================
echo.

REM CONFIGURACION DEL SERVIDOR

set "IP_SERVIDOR=10.10.20.2"
set "PUERTO_SERVIDOR=8080"

if not "%~1"=="" set "IP_SERVIDOR=%~1"

set "URL_CONNECTA=https://%IP_SERVIDOR%:%PUERTO_SERVIDOR%/web/index.html"

echo [INFO] Servidor: %IP_SERVIDOR%
echo [INFO] Puerto: %PUERTO_SERVIDOR%
echo [INFO] Protocolo: HTTPS
echo.

REM VERIFICAR CONECTIVIDAD

echo [INFO] Verificando conexion con CONNECTA...

powershell -NoProfile -Command "if (Test-NetConnection -ComputerName '%IP_SERVIDOR%' -Port %PUERTO_SERVIDOR% -InformationLevel Quiet -WarningAction SilentlyContinue) { exit 0 } else { exit 1 }"

if errorlevel 1 goto error_conexion

echo [OK] Conexion TCP establecida.
echo.
echo [INFO] Abriendo interfaz grafica...
echo.

REM ABRIR NAVEGADOR PREDETERMINADO

start "" "%URL_CONNECTA%"

if errorlevel 1 goto error_navegador

echo [OK] Solicitud de apertura enviada al navegador.
echo.
echo Bienvenido a CONNECTA.
echo.

timeout /t 3 /nobreak >nul

exit /b 0

:error_conexion

echo.
echo [ERROR] No se pudo conectar con CONNECTA.
echo.
echo Verifique lo siguiente:
echo 1. Cable Ethernet conectado.
echo 2. Wi-Fi desactivado durante la prueba fisica.
echo 3. Direccion IP y gateway correctos.
echo 4. Servidor CONNECTA iniciado.
echo 5. Puerto TCP 8080 disponible.
echo.
pause
exit /b 1

:error_navegador

echo.
echo [ERROR] No se pudo abrir el navegador.
echo Ingrese manualmente la siguiente direccion:
echo %URL_CONNECTA%
echo.
pause
exit /b 1
