
# CONNECTA — Aplicación Go

## 1. Descripción

Componente principal del sistema de chat empresarial distribuido CONNECTA, desarrollado en Go bajo una arquitectura cliente-servidor.

El cliente proporciona una interfaz interactiva mediante terminal, mientras que el servidor procesa las solicitudes, administra usuarios, sesiones, mensajes, autorización, almacenamiento y métricas.

## 2. Organización modular

| Paquete | Responsabilidad |
|---|---|
| cmd/client | Interfaz de usuario, comunicación HTTPS y conversaciones |
| cmd/server | Inicialización del servidor y configuración de rutas |
| internal/models | Entidades y estructuras del sistema |
| internal/services | Lógica de negocio, autenticación y sesiones |
| internal/handlers | Procesamiento de solicitudes HTTP |
| internal/storage | Persistencia mediante archivos JSON |
| research/instruments | Instrumentos de medición estadística |
| scripts | Utilidades para preparar el entorno |

## 3. Programación orientada a objetos

La aplicación implementa principios de POO adaptados a Go:

- Structs para representar entidades y servicios.
- Constructores para inicializar componentes.
- Métodos asociados a estructuras.
- Receptores por puntero.
- Encapsulamiento de atributos.
- Composición de estructuras.
- Interfaces para abstraer la autenticación.
- Separación de responsabilidades.
- Manejo de errores mediante el tipo error.

Entre los principales componentes se encuentran Usuario, Mensaje, Cliente, Conversacion, UsuarioService, ChatService y Autenticador.

## 4. Requisitos

- Go 1.27.1 o versión compatible posterior.
- OpenSSL.
- Bash.
- Servicio FastAPI disponible.
- Git.

## 5. Preparación del entorno

Ejecutar desde el directorio app-go:

```bash
go mod download
bash scripts/generar-certificados.sh
```

El script genera un certificado autofirmado para el laboratorio local.

Si los certificados ya existen, no se sobrescriben.

Cargar las variables de entorno:

```bash
set -a
source .env.example
set +a
```

## 6. Ejecución del servidor

FastAPI debe estar disponible en el puerto 8000 antes de realizar operaciones de autenticación.

```bash
go run ./cmd/server \
  -ip 127.0.0.1 \
  -puerto 8080 \
  -cert certs/server.crt \
  -key certs/server.key
```

Verificar el estado del servidor:

```bash
curl --cacert certs/server.crt \
  https://127.0.0.1:8080/salud
```

## 7. Ejecución del cliente

Abrir una terminal independiente desde app-go:

```bash
set -a
source .env.example
set +a

go run ./cmd/client
```

El cliente requiere una dirección HTTPS y verifica el certificado del servidor.

## 8. Funcionalidades

- Registro de usuarios.
- Inicio y cierre de sesión.
- Consulta de usuarios registrados.
- Selección de destinatarios.
- Envío y recepción de mensajes.
- Consulta y actualización de conversaciones.
- Validación de entradas.
- Control de acceso a recursos protegidos.
- Registro de métricas.

## 9. Seguridad

- Comunicación HTTPS mediante TLS 1.2 o superior.
- Verificación de identidad del servidor mediante certificado.
- Contraseñas protegidas con Argon2id mediante FastAPI.
- Longitud mínima de contraseña de 12 caracteres.
- Tokens de sesión con duración máxima de 30 minutos.
- Invalidación de tokens al cerrar sesión.
- Autorización basada en los participantes de una conversación.
- Recuperación del cliente ante sesiones inválidas o expiradas.
- Tiempos de espera HTTP.
- Permisos restrictivos de almacenamiento.

## 10. Almacenamiento

La aplicación genera los siguientes archivos durante su funcionamiento:

| Archivo | Información |
|---|---|
| data/usuarios.json | Usuarios y hashes de contraseñas |
| data/mensajes.json | Mensajes e historial |
| data/metricas.json | Métricas de operaciones |

Estos archivos no se incluyen en Git.

Las sesiones se mantienen en memoria y se invalidan cuando el servidor se reinicia.

Los mensajes se almacenan en JSON sin cifrado en reposo.

## 11. Métricas

Cada operación instrumentada registra:

- Tipo de operación.
- Fecha y hora.
- Resultado.
- Duración en milisegundos.
- Código HTTP.

Esta información sirve como fuente de datos para el análisis estadístico del proyecto integrador.

## 12. Pruebas automatizadas

Compilar:

```bash
go build ./...
```

Ejecutar pruebas:

```bash
go test ./... -count=1
```

Análisis estático:

```bash
go vet ./...
```

Detección de condiciones de carrera:

```bash
go test -race ./... -count=1
```

Cobertura:

```bash
go test ./... -cover -count=1
```

Pruebas específicas de expiración:

```bash
go test ./internal/services \
  -run '^(TestTokenVigente|TestTokenExpirado|TestReinicioSesionTrasExpiracion)$' \
  -v -count=1
```

Pruebas de recuperación de sesiones en el cliente:

```bash
go test ./cmd/client \
  -run '^(TestClienteSesionExpirada|TestClienteAccesoProhibido|TestClienteSesionValida)$' \
  -v -count=1
```

## 13. Limitaciones

- Interfaz de usuario mediante terminal.
- Conversaciones individuales.
- Persistencia mediante archivos JSON.
- Certificados autofirmados de laboratorio.
- Comunicación interna HTTP con FastAPI sobre loopback.
- Sin cifrado de extremo a extremo.
- Validación entre sedes reales pendiente de evidencia.

## 14. Documentación relacionada

- [Proyecto CONNECTA](../README.md)
- [Servicio de autenticación FastAPI](../auth-service/README.md)

Universidad Internacional del Ecuador — Proyecto Integrador 2026.
