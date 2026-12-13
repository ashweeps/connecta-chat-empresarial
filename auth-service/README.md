
# CONNECTA — Servicio de autenticación FastAPI

## 1. Descripción

Servicio independiente desarrollado en Python y FastAPI, encargado de proporcionar las operaciones criptográficas necesarias para proteger y verificar las contraseñas de los usuarios de CONNECTA.

El servidor Go administra los usuarios, las sesiones y la autorización de acceso a los recursos del chat.

## 2. Responsabilidades

- Generar hashes de contraseñas.
- Verificar contraseñas contra hashes almacenados.
- Utilizar el algoritmo Argon2id.
- Proporcionar respuestas al servidor Go.
- Permitir comprobar la disponibilidad del servicio.

FastAPI no administra directamente los mensajes, las conversaciones ni los tokens de sesión de CONNECTA.

## 3. Tecnologías

| Tecnología | Propósito |
|---|---|
| Python | Lenguaje de programación |
| FastAPI | Desarrollo de la API |
| Uvicorn | Servidor de aplicaciones |
| argon2-cffi | Generación y verificación de hashes Argon2id |
| JSON | Intercambio de información |

## 4. Estructura

```text
auth-service/
├── main.py
├── requirements.txt
└── README.md
```

## 5. Instalación

Desde la raíz del repositorio:

```bash
cd auth-service

python3 -m venv .venv
source .venv/bin/activate

pip install -r requirements.txt
```

## 6. Ejecución

```bash
python -m uvicorn main:app \
  --host 127.0.0.1 \
  --port 8000
```

El servicio escucha exclusivamente en la interfaz local para el entorno de laboratorio.

## 7. Verificación del servicio

Desde otra terminal:

```bash
curl -i http://127.0.0.1:8000/salud
```

La documentación interactiva de FastAPI se encuentra disponible localmente en:

http://127.0.0.1:8000/docs

## 8. Integración con Go

El servidor Go utiliza la variable de entorno:

```bash
CONNECTA_AUTH_URL=http://127.0.0.1:8000
```

Flujo de registro:

1. El usuario proporciona sus datos desde el cliente Go.
2. El servidor Go recibe la solicitud.
3. FastAPI genera el hash Argon2id de la contraseña.
4. El servidor Go almacena el hash y los datos del usuario.

Flujo de autenticación:

1. El usuario proporciona su identificador y contraseña.
2. El servidor Go solicita la verificación a FastAPI.
3. FastAPI comprueba la contraseña contra el hash almacenado.
4. Si la verificación es correcta, el servidor Go establece una sesión.
5. Si las credenciales son incorrectas, el acceso es rechazado.

## 9. Seguridad

- Las contraseñas no se almacenan en texto plano.
- Se utiliza Argon2id para proteger las credenciales.
- El almacenamiento persistente es administrado por Go.
- El servicio permanece restringido a la interfaz local.
- No se deben publicar contraseñas, hashes reales, tokens ni secretos.
- La comunicación externa de los clientes se realiza mediante HTTPS hacia el servidor Go.

## 10. Disponibilidad y manejo de errores

Cuando FastAPI no está disponible, el servidor Go rechaza los intentos de autenticación mediante una respuesta HTTP 503 Service Unavailable.

Durante las pruebas de laboratorio se comprobó que, después de restablecer FastAPI, los usuarios pueden volver a autenticarse sin reiniciar el servidor Go.

## 11. Limitaciones

La comunicación entre el servidor Go y FastAPI utiliza HTTP sobre la interfaz local.

Si ambos componentes se despliegan en máquinas diferentes, deberá implementarse una protección adicional del canal interno.

## 12. Documentación relacionada

- [Proyecto CONNECTA](../README.md)
- [Aplicación Go](../app-go/README.md)

Universidad Internacional del Ecuador — Proyecto Integrador 2026.

