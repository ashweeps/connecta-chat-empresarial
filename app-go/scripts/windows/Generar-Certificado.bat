
@echo off
setlocal

cd /d "%~dp0"

title CONNECTA - Generacion de certificado TLS
color 0B

echo ==========================================
echo       CONNECTA - CHAT EMPRESARIAL
echo       Generacion de certificado TLS
echo ==========================================
echo.

set "IP_SERVIDOR=10.10.20.2"

if not "%~1"=="" set "IP_SERVIDOR=%~1"

set "OPENSSL=openssl"

where openssl >nul 2>&1

if errorlevel 1 (
    if exist "%ProgramFiles%\Git\usr\bin\openssl.exe" (
        set "OPENSSL=%ProgramFiles%\Git\usr\bin\openssl.exe"
    ) else (
        goto error_openssl
    )
)

echo [OK] OpenSSL disponible.
echo [INFO] IP del servidor: %IP_SERVIDOR%
echo.

if not exist "certs" mkdir "certs"

if exist "certs\server.crt" goto existente
if exist "certs\server.key" goto existente

set "SAN=DNS:localhost,IP:127.0.0.1"

if not "%IP_SERVIDOR%"=="127.0.0.1" (
    set "SAN=%SAN%,IP:%IP_SERVIDOR%"
)

echo [INFO] Generando certificado TLS...
echo.

"%OPENSSL%" req -x509 -newkey rsa:2048 -sha256 ^
    -days 365 -nodes ^
    -keyout "certs\server.key" ^
    -out "certs\server.crt" ^
    -subj "/CN=CONNECTA" ^
    -addext "subjectAltName=%SAN%" ^
    -addext "extendedKeyUsage=serverAuth"

if errorlevel 1 goto error

echo.
echo [INFO] Verificando certificado...

"%OPENSSL%" verify ^
    -CAfile "certs\server.crt" ^
    -verify_ip "%IP_SERVIDOR%" ^
    "certs\server.crt"

if errorlevel 1 goto error

echo.
"%OPENSSL%" x509 ^
    -in "certs\server.crt" ^
    -noout -subject -dates -ext subjectAltName

if errorlevel 1 goto error

echo.
echo ==========================================
echo [OK] Certificado generado correctamente.
echo ==========================================
echo.
echo Certificado publico: certs\server.crt
echo Clave privada: certs\server.key
echo.
echo Comparta unicamente el certificado publico
echo con las computadoras cliente.
echo.
echo NO compartir ni publicar la clave privada.
echo.
pause
exit /b 0

:existente

echo.
echo [AVISO] Ya existen archivos TLS.
echo No se sobrescribiran los archivos existentes.
echo Verifique el certificado antes de continuar.
pause
exit /b 1

:error_openssl

echo.
echo [ERROR] No se encontro OpenSSL.
echo Instale Git para Windows u OpenSSL.
pause
exit /b 1

:error

echo.
echo [ERROR] No se pudo completar la generacion TLS.
echo Revise los mensajes anteriores.
pause
exit /b 1
