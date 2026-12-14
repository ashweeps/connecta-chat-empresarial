
@echo off
setlocal

cd /d "%~dp0"

title CONNECTA - Servidor Empresarial
color 0B

echo ==========================================
echo       CONNECTA - CHAT EMPRESARIAL
echo          Servidor Empresarial
echo          Proyecto UIDE 2026
echo ==========================================
echo.

REM CONFIGURACION DEL SERVIDOR

set "IP_SERVIDOR=10.10.20.2"
set "PUERTO_SERVIDOR=8080"
set "CONNECTA_AUTH_URL=http://127.0.0.1:8000"

if not "%~1"=="" set "IP_SERVIDOR=%~1"

REM VALIDAR ARCHIVOS NECESARIOS

echo [INFO] Verificando archivos...

if not exist "connecta-servidor.exe" goto error_archivos
if not exist "web\index.html" goto error_archivos
if not exist "web\chat.html" goto error_archivos
if not exist "web\css\styles.css" goto error_archivos
if not exist "web\js\auth.js" goto error_archivos
if not exist "web\js\chat.js" goto error_archivos

if not exist "auth-service\main.py" goto error_python

if not exist "auth-service\.venv\Scripts\python.exe" goto error_python

if not exist "certs\server.crt" goto error_tls
if not exist "certs\server.key" goto error_tls

if not exist "data" mkdir "data"

echo [OK] Archivos verificados.
echo.

REM VERIFICAR DISPONIBILIDAD DE PUERTOS

powershell -NoProfile -Command "if (Get-NetTCPConnection -LocalPort 8080 -State Listen -ErrorAction SilentlyContinue) { exit 1 }"

if errorlevel 1 goto error_puerto

powershell -NoProfile -Command "if (Get-NetTCPConnection -LocalPort 8000 -State Listen -ErrorAction SilentlyContinue) { exit 1 }"

if errorlevel 1 goto error_puerto

REM INICIAR FASTAPI

echo [INFO] Iniciando servicio de autenticacion...

start "CONNECTA - FastAPI" /D "%~dp0auth-service" ".venv\Scripts\python.exe" -m uvicorn main:app --host 127.0.0.1 --port 8000

REM ESPERAR A QUE FASTAPI RESPONDA

set /a INTENTOS=0

:esperar_fastapi

set /a INTENTOS+=1

powershell -NoProfile -Command "try { $r = Invoke-WebRequest -Uri 'http://127.0.0.1:8000/openapi.json' -UseBasicParsing -TimeoutSec 2; if ($r.StatusCode -eq 200) { exit 0 } else { exit 1 } } catch { exit 1 }" >nul 2>&1

if not errorlevel 1 goto fastapi_listo

if %INTENTOS% GEQ 15 goto error_fastapi

timeout /t 2 /nobreak >nul

goto esperar_fastapi

:fastapi_listo

echo [OK] FastAPI disponible.
echo.

REM INICIAR SERVIDOR GO

echo ==========================================
echo [INFO] Iniciando servidor CONNECTA.
echo.
echo Protocolo: HTTPS
echo Puerto: %PUERTO_SERVIDOR%
echo.
echo Acceso local:
echo https://127.0.0.1:%PUERTO_SERVIDOR%
echo.
echo Acceso desde la red empresarial:
echo https://%IP_SERVIDOR%:%PUERTO_SERVIDOR%
echo ==========================================
echo.
echo Mantenga abiertas las terminales del servidor.
echo.

connecta-servidor.exe ^
    -ip 0.0.0.0 ^
    -puerto %PUERTO_SERVIDOR% ^
    -cert certs/server.crt ^
    -key certs/server.key

echo.
echo [AVISO] El servidor Go ha finalizado.
echo Cierre tambien la ventana de FastAPI
echo si desea detener completamente CONNECTA.
pause
exit /b

:error_archivos

echo.
echo [ERROR] Faltan archivos de CONNECTA.
echo Verifique que el paquete este completo.
pause
exit /b 1

:error_python

echo.
echo [ERROR] FastAPI no esta preparado.
echo Ejecute primero Preparar-Servidor.bat.
pause
exit /b 1

:error_tls

echo.
echo [ERROR] No se encontraron los archivos TLS.
echo Ejecute primero Generar-Certificado.bat.
pause
exit /b 1

:error_puerto

echo.
echo [ERROR] El puerto 8000 o 8080 esta ocupado.
echo Compruebe si CONNECTA ya esta ejecutandose.
pause
exit /b 1

:error_fastapi

echo.
echo [ERROR] FastAPI no respondio correctamente.
echo Revise la ventana del servicio de autenticacion.
pause
exit /b 1
