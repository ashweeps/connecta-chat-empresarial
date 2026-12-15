
==================================================
CONNECTA - SISTEMA DE CHAT EMPRESARIAL DISTRIBUIDO
Proyecto Integrador UIDE 2026
Version prevista: 1.1.0
==================================================

INSTALACION DEL SERVIDOR - WINDOWS

1. REQUISITOS

- Windows 10 u 11 de 64 bits.
- Python 3.
- Git para Windows u OpenSSL.
- Navegador web.
- Conexion Ethernet para las pruebas fisicas.
- Internet durante la preparacion inicial.

No es necesario instalar Go.

2. PREPARACION INICIAL

Extraer completamente el archivo ZIP.

Ejecutar en este orden:

1. Preparar-Servidor.bat
2. Generar-Certificado.bat

Estos pasos se realizan antes de la defensa.

3. CONFIGURACION DE RED

Direccion IP prevista: 10.10.20.2
Mascara: 255.255.255.240
Gateway: 10.10.20.14
DNS: 10.10.20.14
VLAN: 20
Puerto HTTPS: 8080

Confirmar la disponibilidad de la IP con el
responsable de la infraestructura v5.

No modificar las configuraciones base del curso.

4. INICIAR CONNECTA

Ejecutar Iniciar-CONNECTA.bat.

Mantener abiertas las ventanas del servidor Go
y del servicio de autenticacion FastAPI.

Acceso local:
https://127.0.0.1:8080

Acceso desde la red fisica:
https://10.10.20.2:8080

5. CERTIFICADOS

Compartir exclusivamente:

certs/server.crt

Nunca compartir:

certs/server.key

Verificar la huella del certificado antes de
instalarlo como certificado de confianza.

Para ejecutar el cliente Go desde esta misma
carpeta, copiar el certificado publico
certs/server.crt a la raiz del paquete.

6. SEGURIDAD

FastAPI funciona localmente en el puerto 8000.
Solo el servidor Go necesita recibir conexiones
de las laptops cliente por el puerto TCP 8080.

No desactivar el firewall ni la validacion TLS.

No publicar contrasenas, tokens, claves privadas
ni archivos de datos personales.

7. DEMOSTRACION

- Registrar usuarios de prueba.
- Iniciar sesiones independientes.
- Enviar y recibir mensajes entre sedes.
- Consultar el historial.
- Validar el rechazo de credenciales incorrectas.
- Cerrar las sesiones correctamente.

==================================================
Universidad Internacional del Ecuador
Proyecto Integrador - CONNECTA
==================================================
