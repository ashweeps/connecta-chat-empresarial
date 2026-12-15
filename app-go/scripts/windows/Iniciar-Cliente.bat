
@echo off
setlocal

cd /d "%~dp0"

title CONNECTA - Cliente Empresarial
color 0B

echo ==========================================
echo       CONNECTA - CHAT EMPRESARIAL
echo          Cliente Empresarial
echo          Proyecto UIDE 2026
echo ==========================================
echo.

REM CONFIGURACION DEL SERVIDOR

set "IP_SERVIDOR=10.10.20.2"
set "PUERTO_SERVIDOR=8080"

if not "%~1"=="" set "IP_SERVIDOR=%~1"

set "CONNECTA_SERVER=https://%IP_SERVIDOR%:%PUERTO_SERVIDOR%"
set "CONNECTA_CA_CERT=%~dp0server.crt"

REM VALIDAR ARCHIVOS

if not exist "connecta-cliente.exe" goto error_cliente

if not exist "%CONNECTA_CA_CERT%" goto error_tls

echo [OK] Cliente CONNECTA disponible.
echo [OK] Certificado TLS disponible.
echo.

echo [INFO] Servidor: %CONNECTA_SERVER%
echo [INFO] Protocolo: HTTPS
echo.

REM VERIFICAR CONECTIVIDAD

echo [INFO] Verificando conexion con el servidor...

powershell -NoProfile -Command "if (Test-NetConnection -ComputerName '%IP_SERVIDOR%' -Port %PUERTO_SERVIDOR% -InformationLevel Quiet -WarningAction SilentlyContinue) { exit 0 } else { exit 1 }"

if errorlevel 1 goto error_conexion

echo [OK] Conexion TCP establecida.
echo.

REM INICIAR CLIENTE GO

connecta-cliente.exe

echo.
echo Gracias por utilizar CONNECTA.
pause
exit /b

:error_cliente

echo.
echo [ERROR] No se encontro connecta-cliente.exe.
echo Verifique que el paquete este completo.
pause
exit /b 1

:error_tls

echo.
echo [ERROR] No se encontro el certificado server.crt.
echo Solicite el certificado publico al servidor.
pause
exit /b 1

:error_conexion

echo.
echo [ERROR] No se pudo conectar con el servidor.
echo.
echo Verifique lo siguiente:
echo 1. Cable Ethernet conectado.
echo 2. Wi-Fi de la laptop desactivado.
echo 3. Direccion IP y gateway correctos.
echo 4. Servidor CONNECTA iniciado.
echo 5. Puerto TCP 8080 disponible.
echo.
pause
exit /b 1
