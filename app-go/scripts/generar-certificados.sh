
#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/.."

echo "======================================"
echo " CONNECTA - Generacion de certificados"
echo "======================================"

# Configuracion del certificado.

IP_SERVIDOR="${1:-127.0.0.1}"
DIRECTORIO_CERTS="${2:-certs}"

# Verificar dependencias.

if ! command -v openssl >/dev/null 2>&1; then
    echo "Error: OpenSSL no esta instalado."
    exit 1
fi

# Preparar directorio.

mkdir -p "$DIRECTORIO_CERTS"

chmod 700 "$DIRECTORIO_CERTS"

CERTIFICADO="$DIRECTORIO_CERTS/server.crt"
CLAVE_PRIVADA="$DIRECTORIO_CERTS/server.key"

# Evitar sobrescribir certificados existentes.

if [ -e "$CERTIFICADO" ] || [ -e "$CLAVE_PRIVADA" ]; then
    echo "Ya existen archivos de certificados."
    echo "No se sobrescribiran los archivos existentes."
    exit 1
fi

# Configurar nombres y direcciones autorizadas.

SAN="DNS:localhost,IP:127.0.0.1"

if [ "$IP_SERVIDOR" != "127.0.0.1" ]; then
    SAN="$SAN,IP:$IP_SERVIDOR"
fi

echo ""
echo "IP del servidor: $IP_SERVIDOR"
echo "Directorio: $DIRECTORIO_CERTS"
echo ""

umask 077

# Generar certificado TLS.

openssl req -x509 -newkey rsa:2048 -sha256 \
    -days 365 -nodes \
    -keyout "$CLAVE_PRIVADA" \
    -out "$CERTIFICADO" \
    -subj "/CN=CONNECTA" \
    -addext "subjectAltName=$SAN" \
    -addext "extendedKeyUsage=serverAuth"

# Proteger los archivos generados.

chmod 600 "$CLAVE_PRIVADA"
chmod 644 "$CERTIFICADO"

echo ""
echo "Certificados generados correctamente."
echo "Certificado publico: $CERTIFICADO"
echo "Clave privada: $CLAVE_PRIVADA"

echo ""
echo "Direcciones autorizadas:"

openssl x509 \
    -in "$CERTIFICADO" \
    -noout \
    -ext subjectAltName

echo ""
echo "No compartir ni publicar la clave privada."
