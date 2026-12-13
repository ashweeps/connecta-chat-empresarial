#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/.."

echo "======================================"
echo " CONNECTA - Generacion de certificados"
echo "======================================"

if ! command -v openssl >/dev/null 2>&1; then
    echo "Error: OpenSSL no esta instalado."
    exit 1
fi

mkdir -p certs
chmod 700 certs

if [ -e certs/server.crt ] || [ -e certs/server.key ]; then
    echo "Ya existen archivos de certificados."
    echo "No se sobrescribiran los archivos existentes."
    exit 1
fi

umask 077

openssl req -x509 -newkey rsa:2048 -sha256 \
    -days 365 -nodes \
    -keyout certs/server.key \
    -out certs/server.crt \
    -subj "/CN=CONNECTA" \
    -addext "subjectAltName=DNS:localhost,IP:127.0.0.1" \
    -addext "extendedKeyUsage=serverAuth"

chmod 600 certs/server.key
chmod 644 certs/server.crt

echo ""
echo "Certificados generados correctamente."
echo "Certificado publico: certs/server.crt"
echo "Clave privada: certs/server.key"
echo ""
echo "No compartir ni publicar la clave privada."