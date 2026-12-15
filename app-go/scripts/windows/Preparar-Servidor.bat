
@echo off
setlocal

cd /d "%~dp0"

title CONNECTA - Preparacion del servidor
color 0B

echo ==========================================
echo       CONNECTA - CHAT EMPRESARIAL
echo         Preparacion del servidor
echo ==========================================
echo.

echo [INFO] Verificando instalacion de Python...

py -3 --version >nul 2>&1

if errorlevel 1 (
    echo [ERROR] Python 3 no esta instalado.
    echo Instale Python antes de continuar.
    pause
    exit /b 1
)

if not exist "auth-service\requirements.txt" (
    echo [ERROR] No se encontro auth-service.
    pause
    exit /b 1
)

echo [OK] Python disponible.
echo.

echo [INFO] Preparando entorno virtual...

if not exist "auth-service\.venv\Scripts\python.exe" (
    py -3 -m venv "auth-service\.venv"

    if errorlevel 1 goto error
)

echo [INFO] Instalando dependencias...

"auth-service\.venv\Scripts\python.exe" -m pip install -r "auth-service\requirements.txt"

if errorlevel 1 goto error

echo.
echo ==========================================
echo [OK] Servidor preparado correctamente.
echo ==========================================
echo.
echo Ya puede continuar con la configuracion TLS.
echo.
pause
exit /b 0

:error

echo.
echo [ERROR] No se pudo preparar el servidor.
pause
exit /b 1
