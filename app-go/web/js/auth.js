
/* =========================================
   CONNECTA - Modulo de autenticacion web
   Proyecto Integrador UIDE 2026
   ========================================= */

"use strict";

const loginSection = document.getElementById("login-section");
const registerSection = document.getElementById("register-section");

const loginForm = document.getElementById("login-form");
const registerForm = document.getElementById("register-form");

const loginButton = document.getElementById("login-button");
const registerButton = document.getElementById("register-button");

const authMessage = document.getElementById("auth-message");
const statusDot = document.getElementById("status-dot");
const serverStatus = document.getElementById("server-status");

/* MENSAJES DEL SISTEMA */

function mostrarMensaje(mensaje, tipo = "info") {
    authMessage.textContent = mensaje;
    authMessage.className = `message-box ${tipo}`;
    authMessage.hidden = false;
}

function limpiarMensaje() {
    authMessage.textContent = "";
    authMessage.hidden = true;
}

/* COMUNICACION CON EL SERVIDOR GO */

async function solicitarAPI(ruta, opciones = {}) {

    const controlador = new AbortController();

    const temporizador = setTimeout(() => {
        controlador.abort();
    }, 20000);

    try {

        const respuesta = await fetch(ruta, {
            ...opciones,
            cache: "no-store",
            credentials: "same-origin",
            signal: controlador.signal
        });

        let datos;

        try {
            datos = await respuesta.json();
        } catch {
            throw new Error(
                `Respuesta invalida del servidor (HTTP ${respuesta.status}).`
            );
        }

        if (!respuesta.ok) {

            if (respuesta.status === 503) {
                throw new Error(
                    "El servicio de autenticacion no esta disponible. Intenta nuevamente."
                );
            }

            throw new Error(
                `${datos.error || "Solicitud rechazada"} (HTTP ${respuesta.status})`
            );
        }

        return datos;

    } catch (error) {

        if (error.name === "AbortError") {
            throw new Error(
                "El servidor tardo demasiado en responder."
            );
        }

        if (error instanceof TypeError) {
            throw new Error(
                "No se pudo conectar con el servidor CONNECTA."
            );
        }

        throw error;

    } finally {

        clearTimeout(temporizador);

    }
}

/* VERIFICACION DEL SERVIDOR */

async function verificarServidor() {

    try {

        const datos = await solicitarAPI("/salud");

        if (datos.estado !== "activo") {
            throw new Error("Servidor no disponible");
        }

        statusDot.className = "status-dot online";
        serverStatus.textContent = "Servidor conectado";

    } catch {

        statusDot.className = "status-dot offline";
        serverStatus.textContent = "Servidor no disponible";

    }
}

/* CAMBIO ENTRE FORMULARIOS */

document
    .getElementById("show-register")
    .addEventListener("click", () => {

        limpiarMensaje();

        loginForm.reset();

        loginSection.hidden = true;
        registerSection.hidden = false;

        document.getElementById("register-name").focus();

    });

document
    .getElementById("show-login")
    .addEventListener("click", () => {

        limpiarMensaje();

        registerForm.reset();

        registerSection.hidden = true;
        loginSection.hidden = false;

        document.getElementById("login-id").focus();

    });

/* REGISTRO DE USUARIOS */

registerForm.addEventListener("submit", async (evento) => {

    evento.preventDefault();

    limpiarMensaje();

    const nombre = document
        .getElementById("register-name")
        .value.trim();

    const password = document
        .getElementById("register-password")
        .value;

    const confirmacion = document
        .getElementById("register-confirm")
        .value;

    if (!nombre) {

        mostrarMensaje(
            "El nombre de usuario es obligatorio.",
            "error"
        );

        return;
    }

    if (password.length < 12) {

        mostrarMensaje(
            "La contraseña debe tener al menos 12 caracteres.",
            "error"
        );

        return;
    }

    if (password !== confirmacion) {

        mostrarMensaje(
            "Las contraseñas no coinciden.",
            "error"
        );

        return;
    }

    registerButton.disabled = true;
    registerButton.textContent = "Registrando...";

    try {

        const usuario = await solicitarAPI(
            "/usuarios/registrar",
            {
                method: "POST",

                headers: {
                    "Content-Type": "application/json"
                },

                body: JSON.stringify({
                    nombre: nombre,
                    password: password
                })
            }
        );

        registerForm.reset();

        registerSection.hidden = true;
        loginSection.hidden = false;

        document.getElementById("login-id").value = usuario.id;

        mostrarMensaje(
            `Cuenta creada correctamente. Tu ID de usuario es ${usuario.id}. Guardalo para iniciar sesion.`,
            "success"
        );

        document.getElementById("login-password").focus();

    } catch (error) {

        mostrarMensaje(error.message, "error");

    } finally {

        registerButton.disabled = false;
        registerButton.textContent = "Crear cuenta";

    }
});

/* INICIO DE SESION */

loginForm.addEventListener("submit", async (evento) => {

    evento.preventDefault();

    limpiarMensaje();

    const id = Number(
        document.getElementById("login-id").value
    );

    const password = document
        .getElementById("login-password")
        .value;

    if (!Number.isSafeInteger(id) || id <= 0) {

        mostrarMensaje(
            "Ingresa un ID de usuario valido.",
            "error"
        );

        return;
    }

    if (!password) {

        mostrarMensaje(
            "Ingresa tu contraseña.",
            "error"
        );

        return;
    }

    loginButton.disabled = true;
    loginButton.textContent = "Verificando credenciales...";

    try {

        const usuario = await solicitarAPI(
            "/usuarios/iniciar-sesion",
            {
                method: "POST",

                headers: {
                    "Content-Type": "application/json"
                },

                body: JSON.stringify({
                    id: id,
                    password: password
                })
            }
        );

        if (usuario.id !== id ||
            typeof usuario.token !== "string" ||
            !usuario.token) {

            throw new Error(
                "El servidor devolvio una sesion invalida."
            );
        }

        /* Guardar la sesion temporal del navegador */

        sessionStorage.setItem(
            "connecta_token",
            usuario.token
        );

        sessionStorage.setItem(
            "connecta_usuario_id",
            String(usuario.id)
        );

        sessionStorage.setItem(
            "connecta_usuario_nombre",
            usuario.nombre
        );

        loginForm.reset();

        mostrarMensaje(
            `Bienvenida/o, ${usuario.nombre}.`,
            "success"
        );

        window.location.replace("/web/chat.html");

    } catch (error) {

        mostrarMensaje(error.message, "error");

    } finally {

        document.getElementById("login-password").value = "";

        loginButton.disabled = false;
        loginButton.textContent = "Iniciar sesion";

    }
});

/* INICIALIZACION */

verificarServidor();

setInterval(verificarServidor, 15000);
