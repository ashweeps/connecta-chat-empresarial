
==================================================
CONNECTA - SISTEMA DE CHAT EMPRESARIAL DISTRIBUIDO
Proyecto Integrador UIDE 2026
Version prevista: 1.1.0
==================================================

INSTALACION DEL CLIENTE - WINDOWS

1. REQUISITOS

- Windows 10 u 11 de 64 bits.
- Navegador web.
- Conexion Ethernet.

No es necesario instalar Go ni Python.

2. PREPARACION

Extraer completamente el archivo ZIP.

Solicitar a la administradora del servidor
el certificado publico server.crt.

Verificar su huella e instalarlo como certificado
de confianza siguiendo las instrucciones del equipo.

Guardar server.crt en la misma carpeta que
connecta-cliente.exe.

3. CONEXION A LA RED FISICA

Conectar la laptop al switch asignado.

Desactivar el Wi-Fi durante la demostracion.

Utilizar DHCP o la direccion IP autorizada por
el responsable de la infraestructura v5.

Servidor CONNECTA:

10.10.20.2
Puerto TCP 8080

4. INTERFAZ GRAFICA

Ejecutar Abrir-Chat.bat.

Tambien puede ingresar directamente mediante:

https://10.10.20.2:8080

Registrar una cuenta o iniciar sesion utilizando
el ID de usuario y la contrasena correspondiente.

5. CLIENTE DE TERMINAL

Ejecutar Iniciar-Cliente.bat.

Este cliente permite utilizar las funcionalidades
originales desarrolladas en Go.

6. DEMOSTRACION

- Iniciar sesion.
- Seleccionar otro usuario.
- Enviar un mensaje.
- Recibir una respuesta.
- Consultar el historial.
- Cerrar sesion.

No utilizar la misma cuenta simultaneamente
en el cliente de terminal y el navegador.

7. SEGURIDAD

No desactivar la validacion de certificados.
No compartir contrasenas ni tokens de sesion.
No solicitar ni copiar la clave privada del servidor.

==================================================
Universidad Internacional del Ecuador
Proyecto Integrador - CONNECTA
==================================================
