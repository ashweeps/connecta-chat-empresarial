
# CONNECTA — Sistema de Chat Empresarial Distribuido

![Go](https://img.shields.io/badge/Go-1.27.1-00ADD8?logo=go&logoColor=white)
![Python](https://img.shields.io/badge/Python-3-3776AB?logo=python&logoColor=white)
![FastAPI](https://img.shields.io/badge/FastAPI-Autenticación-009688?logo=fastapi&logoColor=white)
![HTTPS](https://img.shields.io/badge/HTTPS-TLS-green)
![Security](https://img.shields.io/badge/Security-Argon2id-green)
![Version](https://img.shields.io/badge/Versión-1.0.0-blue)

## 1. Descripción del proyecto

CONNECTA es un sistema de chat empresarial distribuido desarrollado como parte del Proyecto Integrador de tercer semestre de la carrera de Ingeniería en Sistemas de la Información de la Universidad Internacional del Ecuador (UIDE).

La aplicación busca facilitar la comunicación interna entre colaboradores de una organización con dos sedes operativas, mediante una plataforma cliente-servidor desarrollada en Go e integrada con un servicio independiente de autenticación desarrollado en FastAPI.

El sistema permite intercambiar mensajes individuales, consultar conversaciones anteriores y proteger el acceso a la información mediante mecanismos de autenticación, autorización y comunicación cifrada.

## 2. Integrantes

| Integrante |
|---|
| Camila Lascano |
| Ashley Espinoza |
| Paula Simbaña |

**Universidad:** Universidad Internacional del Ecuador (UIDE).

**Carrera:** Ingeniería en Sistemas de la Información.

**Nivel:** Tercer semestre.

**Periodo académico:** Septiembre 2026 - Enero 2027.

## 3. Objetivo

Desarrollar una plataforma empresarial distribuida que permita la comunicación mediante mensajes de texto entre usuarios autenticados, aplicando principios de programación orientada a objetos, arquitectura cliente-servidor, seguridad informática, comunicación en red y análisis estadístico.

## 4. Funcionalidades

- Registro de usuarios.
- Inicio y cierre de sesión.
- Validación de credenciales.
- Consulta de usuarios registrados.
- Selección de destinatarios.
- Conversaciones individuales.
- Envío y recepción de mensajes.
- Consulta y actualización del historial.
- Almacenamiento persistente de usuarios y mensajes.
- Validación de datos y manejo de errores.
- Control de acceso a recursos protegidos.
- Expiración e invalidación de sesiones.
- Registro de métricas de funcionamiento.
- Comunicación segura mediante HTTPS.

## 5. Arquitectura del sistema

CONNECTA utiliza una arquitectura cliente-servidor modular compuesta por tres elementos principales:

- Cliente Go: interfaz interactiva de terminal.
- Servidor Go: procesamiento de solicitudes, sesiones, autorización, mensajes, persistencia y métricas.
- FastAPI: generación de hashes y verificación de contraseñas mediante Argon2id.

```mermaid
flowchart TD
    A[Cliente Go - Sede A]
    B[Cliente Go - Sede B]
    S[Servidor Go]
    H[Handlers HTTP]
    U[Servicio de usuarios]
    C[Servicio de chat]
    M[Servicio de métricas]
    F[FastAPI - Argon2id]
    D[(Almacenamiento JSON)]

    A <-->|HTTPS / JSON| S
    B <-->|HTTPS / JSON| S
    S --> H
    H --> U
    H --> C
    H --> M
    U <-->|HTTP local| F
    U --> D
    C --> D
    M --> D
```

El diagrama representa la arquitectura lógica prevista para las dos sedes. La implementación y las pruebas de la aplicación se han realizado en un entorno local de laboratorio.

## 6. Tecnologías utilizadas

| Tecnología | Propósito |
|---|---|
| Go | Desarrollo del cliente y servidor |
| Python | Servicio de autenticación e instrumentos de medición |
| FastAPI | API de generación y verificación de hashes |
| Uvicorn | Servidor del servicio FastAPI |
| Argon2id | Protección de contraseñas |
| HTTP y HTTPS | Comunicación entre componentes |
| TLS | Protección del canal cliente-servidor |
| JSON | Intercambio y persistencia de información |
| OpenSSL | Generación y verificación de certificados |
| Git y GitHub | Control de versiones |
| GitHub Codespaces | Entorno de desarrollo y pruebas |
| Cisco Packet Tracer | Simulación de infraestructura de red |
| Draw.io | Diagramas técnicos |

## 7. Estructura del repositorio

```text
connecta-chat-empresarial/
├── app-go/
│   ├── cmd/
│   │   ├── client/
│   │   └── server/
│   ├── internal/
│   │   ├── handlers/
│   │   ├── models/
│   │   ├── services/
│   │   └── storage/
│   ├── research/
│   │   └── instruments/
│   ├── scripts/
│   │   └── generar-certificados.sh
│   ├── .env.example
│   ├── go.mod
│   ├── go.sum
│   └── README.md
├── auth-service/
│   ├── main.py
│   ├── requirements.txt
│   └── README.md
├── database/
├── docs/
│   ├── diagramas/
│   └── phase2-network/
├── tests/
├── .gitignore
└── README.md
```

Los directorios `app-go/data/` y `app-go/certs/` se utilizan durante la ejecución local y no se publican en el repositorio.

## 8. Requisitos de instalación

- Go 1.27.1 o una versión compatible posterior.
- Python 3 con pip y soporte para entornos virtuales.
- Git.
- OpenSSL.
- Terminal Bash.
- Linux, macOS, WSL o GitHub Codespaces.

Los procedimientos siguientes corresponden a un entorno Bash.

## 9. Instalación y ejecución

### 9.1. Clonar el repositorio

```bash
git clone https://github.com/ashweeps/connecta-chat-empresarial.git
cd connecta-chat-empresarial
```

### 9.2. Iniciar el servicio de autenticación

Abrir una primera terminal desde la raíz del repositorio:

```bash
cd auth-service

python3 -m venv .venv
source .venv/bin/activate

pip install -r requirements.txt

python -m uvicorn main:app --host 127.0.0.1 --port 8000
```

Comprobar su disponibilidad desde otra terminal:

```bash
curl http://127.0.0.1:8000/salud
```

Mantener el servicio en ejecución.

### 9.3. Preparar el servidor Go

Abrir una segunda terminal desde la raíz del repositorio:

```bash
cd app-go

go mod download

bash scripts/generar-certificados.sh
```

El script genera un certificado autofirmado de laboratorio y su correspondiente clave privada. Si los archivos ya existen, no serán sobrescritos.

Cargar la configuración de ejemplo:

```bash
set -a
source .env.example
set +a
```

Iniciar el servidor:

```bash
go run ./cmd/server \
  -ip 127.0.0.1 \
  -puerto 8080 \
  -cert certs/server.crt \
  -key certs/server.key
```

Mantener el servidor en ejecución.

### 9.4. Iniciar el cliente Go

Abrir una tercera terminal desde la raíz del repositorio:

```bash
cd app-go

set -a
source .env.example
set +a

go run ./cmd/client
```

El cliente verificará el certificado TLS antes de establecer la comunicación HTTPS con el servidor.

### 9.5. Menú principal

```text
================================
       CONNECTA - CLIENTE GO
================================
1. Registrar usuario
2. Iniciar sesion
3. Ver usuarios
4. Abrir conversacion
5. Consultar mensajes recibidos
6. Ver historial
7. Cerrar sesion
0. Salir
================================
```

En una instalación nueva se deben registrar los usuarios antes de iniciar sesión.

Para probar el intercambio de mensajes se recomienda ejecutar dos clientes independientes y utilizar dos cuentas de prueba.

## 10. Configuración

| Parámetro | Valor de laboratorio | Descripción |
|---|---|---|
| CONNECTA_AUTH_URL | http://127.0.0.1:8000 | Servicio FastAPI |
| CONNECTA_SERVER | https://127.0.0.1:8080 | Dirección del servidor Go |
| CONNECTA_CA_CERT | certs/server.crt | Certificado de confianza |
| -ip | 127.0.0.1 | Dirección de escucha del servidor |
| -puerto | 8080 | Puerto del servidor |
| -cert | certs/server.crt | Certificado TLS |
| -key | certs/server.key | Clave privada TLS |

El archivo `.env.example` contiene valores de referencia y no incluye credenciales.

Las variables de entorno deben cargarse en cada terminal que las necesite.

## 11. Seguridad

CONNECTA incorpora los siguientes controles:

- Contraseñas con longitud mínima de 12 caracteres.
- Ocultamiento de contraseñas durante su ingreso.
- Almacenamiento de hashes Argon2id.
- Tokens de sesión generados mediante mecanismos criptográficos.
- Expiración de sesiones después de 30 minutos.
- Invalidación de tokens al cerrar sesión.
- Rechazo de solicitudes sin autenticación.
- Autorización basada en la participación en conversaciones.
- Validación de la identidad del remitente.
- Comunicación HTTPS mediante TLS 1.2 o superior.
- Verificación del certificado del servidor.
- Rechazo de certificados no confiables.
- Rechazo de solicitudes HTTP ordinarias en el puerto HTTPS.
- Tiempos de espera y límites de encabezados HTTP.
- Permisos restrictivos para archivos locales.
- Exclusión de datos privados y claves del control de versiones.
- Manejo de indisponibilidad del servicio FastAPI.

Durante las pruebas de laboratorio se verificó una conexión TLS 1.3 utilizando la suite TLS_AES_128_GCM_SHA256.

El servicio FastAPI permanece restringido a la interfaz local y utiliza HTTP para su comunicación interna con el servidor Go.

## 12. Gestión de datos

La aplicación utiliza almacenamiento persistente mediante archivos JSON.

| Archivo | Contenido |
|---|---|
| data/usuarios.json | Usuarios y hashes de contraseñas |
| data/mensajes.json | Mensajes e historial |
| data/metricas.json | Métricas de funcionamiento |

Los archivos se almacenan localmente y cuentan con permisos restrictivos en el entorno Linux utilizado para las pruebas.

Las contraseñas originales no se almacenan en texto plano.

Los mensajes no se encuentran cifrados en reposo. La protección del transporte y la protección del almacenamiento son controles diferentes.

## 13. Programación orientada a objetos

El proyecto aplica principios de programación orientada a objetos adaptados al lenguaje Go:

- Structs para representar entidades y servicios.
- Funciones constructoras.
- Métodos asociados a estructuras.
- Receptores por puntero para modificar estados.
- Encapsulamiento de atributos.
- Composición de estructuras.
- Interfaces para abstraer el servicio de autenticación.
- Separación de responsabilidades.
- Reutilización de código.
- Organización modular mediante paquetes.
- Manejo de errores mediante el tipo error.

Los paquetes principales son `models`, `services`, `handlers` y `storage`.

## 14. Pruebas y validación

Desde el directorio `app-go`:

### Compilación

```bash
go build ./...
```

### Pruebas automatizadas

```bash
go test ./... -count=1
```

### Análisis estático

```bash
go vet ./...
```

### Detección de condiciones de carrera

```bash
go test -race ./... -count=1
```

### Cobertura de pruebas

```bash
go test ./... -cover -count=1
```

### Verificación HTTPS

```bash
curl -i --cacert certs/server.crt \
  https://127.0.0.1:8080/salud
```

### Verificación TLS

```bash
openssl s_client \
  -connect 127.0.0.1:8080 \
  -CAfile certs/server.crt \
  -verify_ip 127.0.0.1 \
  -verify_return_error \
  -brief < /dev/null
```

Se realizaron pruebas funcionales, de autenticación, autorización, persistencia, expiración de sesiones, protección de credenciales, indisponibilidad de FastAPI y comunicación HTTPS.

## 15. Métricas estadísticas

El sistema registra información cuantitativa sobre sus operaciones:

- Tipo de operación.
- Fecha y hora.
- Resultado exitoso o fallido.
- Duración en milisegundos.
- Código de respuesta HTTP.

Estas métricas permiten analizar tiempos de respuesta, frecuencia de operaciones y tasas de éxito y fracaso.

Los datos generados constituyen una fuente para el componente de Probabilidad y Estadística del proyecto integrador.

## 16. Infraestructura de red

El proyecto contempla dos sedes empresariales interconectadas y un servidor de aplicaciones centralizado.

La documentación del diseño y del prototipo de red se encuentra en:

[Documentación de red](docs/phase2-network/)

La aplicación permite configurar la dirección IP y el puerto del servidor.

Para un despliegue entre equipos o sedes diferentes se requiere:

- Conectividad y enrutamiento entre las redes autorizadas.
- Configuración de firewall.
- Dirección IP de escucha accesible.
- Certificado TLS que incluya la identidad real del servidor.
- Distribución segura del certificado público de confianza.

El certificado generado por defecto corresponde al laboratorio local. La validación de HTTPS en loopback no constituye por sí sola una prueba de comunicación entre sedes reales.

## 17. Alcance y limitaciones

La versión actual corresponde al alcance académico establecido para CONNECTA.

No incluye:

- Conversaciones grupales.
- Llamadas de voz o video.
- Transferencia de archivos.
- Aplicación móvil.
- Notificaciones push.
- Presencia en tiempo real en la interfaz.
- Cifrado de extremo a extremo.
- Alta disponibilidad o balanceo de carga.

Asimismo, se identifican las siguientes limitaciones técnicas:

- Almacenamiento mediante archivos JSON.
- Sesiones almacenadas en memoria.
- Certificados autofirmados de laboratorio.
- Comunicación HTTP interna entre Go y FastAPI.
- Validación de la aplicación entre sedes reales pendiente de evidencia.

Estas condiciones podrán abordarse en futuras versiones.

## 18. Documentación complementaria

- [Aplicación Go](app-go/README.md)
- [Servicio de autenticación](auth-service/README.md)
- [Almacenamiento](database/README.md)
- [Documentación del proyecto](docs/)
- [Diagramas](docs/diagramas/)
- [Pruebas](tests/)

## 19. Repositorio oficial

https://github.com/ashweeps/connecta-chat-empresarial

Proyecto académico desarrollado para la Universidad Internacional del Ecuador.

2026 — CONNECTA.



## 20. Licencia y atribuciones

- [Licencia MIT](LICENSE)
- [Créditos y atribuciones](CREDITS.md)
- [Declaración de uso de inteligencia artificial](AI_USAGE.md)

El proyecto CONNECTA se distribuye bajo la licencia MIT.
