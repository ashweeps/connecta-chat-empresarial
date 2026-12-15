
/* =========================================
   CONNECTA - Modulo de mensajeria web
   Proyecto Integrador UIDE 2026
   ========================================= */

"use strict";

/* CONFIGURACION */

const INTERVALO_MENSAJES = 3000;
const INTERVALO_USUARIOS = 15000;
const TIEMPO_ESPERA = 20000;

/* SESION DEL USUARIO */

let token = sessionStorage.getItem("connecta_token");

const usuarioID = Number(
    sessionStorage.getItem("connecta_usuario_id")
);

const usuarioNombre = sessionStorage.getItem(
    "connecta_usuario_nombre"
);

/* ESTADO DE LA APLICACION */

let usuarios = [];
let destinatario = null;
let historialAnterior = null;
let consultandoHistorial = false;
let consultandoUsuarios = false;
let enviandoMensaje = false;
let cerrandoSesion = false;
let versionConversacion = 0;

let temporizadorMensajes;
let temporizadorUsuarios;
let temporizadorNotificacion;

/* ELEMENTOS DE LA INTERFAZ */

const obtener = (id) => document.getElementById(id);

const chatApp = obtener("chat-app");
const usersList = obtener("users-list");
const usersCount = obtener("users-count");
const searchUsers = obtener("search-users");

const emptyConversation = obtener("empty-conversation");
const activeConversation = obtener("active-conversation");

const messagesList = obtener("messages-list");
const messageForm = obtener("message-form");
const messageInput = obtener("message-input");
const sendButton = obtener("send-button");

const chatMessage = obtener("chat-message");
const globalMessage = obtener("global-message");

const logoutButton = obtener("logout-button");

/* MENSAJES Y NOTIFICACIONES */

function mostrarNotificacion(mensaje, tipo = "info") {

    clearTimeout(temporizadorNotificacion);

    globalMessage.textContent = mensaje;
    globalMessage.className = `global-message ${tipo}`;
    globalMessage.hidden = false;

    temporizadorNotificacion = setTimeout(() => {
        globalMessage.hidden = true;
    }, 5000);
}

function mostrarErrorChat(mensaje) {

    chatMessage.textContent = mensaje;
    chatMessage.className = "message-box error";
    chatMessage.hidden = false;
}

function limpiarErrorChat() {

    chatMessage.textContent = "";
    chatMessage.hidden = true;
}

/* GESTION DE SESIONES */

function limpiarSesion(motivo = "") {

    token = null;

    sessionStorage.removeItem("connecta_token");
    sessionStorage.removeItem("connecta_usuario_id");
    sessionStorage.removeItem("connecta_usuario_nombre");

    clearInterval(temporizadorMensajes);
    clearInterval(temporizadorUsuarios);

    if (motivo) {
        sessionStorage.setItem(
            "connecta_aviso",
            motivo
        );
    }

    chatApp.hidden = true;

    window.location.replace("/web/index.html");
}

/* ESTADO DE CONEXION */

function actualizarConexion(conectado) {

    obtener("chat-status-dot").className =
        conectado
            ? "status-dot online"
            : "status-dot offline";

    obtener("chat-server-status").textContent =
        conectado
            ? "Servidor conectado"
            : "Sin conexion";
}

/* COMUNICACION CON LA API */

async function solicitarAPI(ruta, opciones = {}) {

    const controlador = new AbortController();

    const temporizador = setTimeout(() => {
        controlador.abort();
    }, TIEMPO_ESPERA);

    try {

        const respuesta = await fetch(ruta, {

            ...opciones,

            headers: {
                "Authorization": `Bearer ${token}`,
                "Content-Type": "application/json",
                ...opciones.headers
            },

            cache: "no-store",
            credentials: "same-origin",
            signal: controlador.signal

        });

        actualizarConexion(true);

        if (respuesta.status === 401) {

            limpiarSesion(
                "Tu sesion ha expirado o ya no es valida."
            );

            throw new Error("Sesion invalida");
        }

        let datos;

        try {

            datos = await respuesta.json();

        } catch {

            throw new Error(
                `Respuesta invalida (HTTP ${respuesta.status}).`
            );
        }

        if (!respuesta.ok) {

            throw new Error(
                `${datos.error || "Solicitud rechazada"} (HTTP ${respuesta.status})`
            );
        }

        return datos;

    } catch (error) {

        if (error.name === "AbortError") {

            actualizarConexion(false);

            throw new Error(
                "El servidor tardo demasiado en responder."
            );
        }

        if (error instanceof TypeError) {

            actualizarConexion(false);

            throw new Error(
                "No se pudo conectar con CONNECTA."
            );
        }

        throw error;

    } finally {

        clearTimeout(temporizador);

    }
}

/* FUNCIONES AUXILIARES */

function inicial(nombre) {

    return String(nombre || "U")
        .trim()
        .charAt(0)
        .toUpperCase() || "U";
}

function crearElemento(etiqueta, clase, texto) {

    const elemento = document.createElement(etiqueta);

    if (clase) {
        elemento.className = clase;
    }

    if (texto !== undefined) {
        elemento.textContent = texto;
    }

    return elemento;
}

function formatearHora(fecha) {

    const valor = new Date(fecha);

    if (Number.isNaN(valor.getTime())) {
        return "";
    }

    return valor.toLocaleTimeString("es-EC", {
        hour: "2-digit",
        minute: "2-digit"
    });
}

function formatearFecha(fecha) {

    const valor = new Date(fecha);

    if (Number.isNaN(valor.getTime())) {
        return "Fecha desconocida";
    }

    return valor.toLocaleDateString("es-EC", {
        day: "numeric",
        month: "long",
        year: "numeric"
    });
}

/* CARGA DE USUARIOS */

async function cargarUsuarios(notificar = false) {

    if (!token || consultandoUsuarios || cerrandoSesion) {
        return;
    }

    consultandoUsuarios = true;

    try {

        const datos = await solicitarAPI("/usuarios");

        if (!Array.isArray(datos)) {

            throw new Error(
                "La lista de usuarios no es valida."
            );
        }

        usuarios = datos
            .filter(usuario => usuario.id !== usuarioID)
            .sort((a, b) =>
                a.nombre.localeCompare(b.nombre)
            );

        if (destinatario) {

            const actualizado = usuarios.find(
                usuario => usuario.id === destinatario.id
            );

            if (actualizado) {

                destinatario = actualizado;
                actualizarDestinatario();
            }
        }

        renderizarUsuarios();

        if (notificar) {

            mostrarNotificacion(
                "Lista de usuarios actualizada.",
                "success"
            );
        }

    } catch (error) {

        if (token) {
            mostrarNotificacion(error.message, "error");
        }

    } finally {

        consultandoUsuarios = false;

    }
}

/* MOSTRAR LISTA DE USUARIOS */

function renderizarUsuarios() {

    const busqueda = searchUsers.value
        .trim()
        .toLowerCase();

    const filtrados = usuarios.filter(usuario => {

        return usuario.nombre
            .toLowerCase()
            .includes(busqueda) ||

            String(usuario.id).includes(busqueda);
    });

    usersCount.textContent = filtrados.length;

    usersList.replaceChildren();

    if (filtrados.length === 0) {

        usersList.appendChild(
            crearElemento(
                "p",
                "empty-users",
                "No se encontraron usuarios."
            )
        );

        return;
    }

    for (const usuario of filtrados) {

        const boton = crearElemento(
            "button",
            "user-item"
        );

        boton.type = "button";
        boton.disabled = enviandoMensaje || cerrandoSesion;

        if (destinatario?.id === usuario.id) {
            boton.classList.add("selected");
        }

        boton.setAttribute(
            "aria-pressed",
            String(destinatario?.id === usuario.id)
        );

        const avatar = crearElemento(
            "div",
            "user-avatar",
            inicial(usuario.nombre)
        );

        const informacion = crearElemento(
            "div",
            "user-info"
        );

        informacion.appendChild(
            crearElemento(
                "span",
                "user-name",
                usuario.nombre
            )
        );

        informacion.appendChild(
            crearElemento(
                "span",
                "user-detail",
                `ID: ${usuario.id} | ${
                    usuario.activo
                        ? "Sesion activa"
                        : "Sin sesion activa"
                }`
            )
        );

        const estado = crearElemento(
            "span",
            usuario.activo
                ? "user-status online"
                : "user-status"
        );

        boton.append(avatar, informacion, estado);

        boton.addEventListener("click", () => {

            seleccionarUsuario(usuario);

        });

        usersList.appendChild(boton);
    }
}

/* SELECCION DE CONVERSACION */

function actualizarDestinatario() {

    if (!destinatario) {
        return;
    }

    obtener("recipient-avatar").textContent =
        inicial(destinatario.nombre);

    obtener("recipient-name").textContent =
        destinatario.nombre;

    obtener("recipient-status").textContent =
        destinatario.activo
            ? "Sesion activa"
            : "Conversacion individual";
}

function seleccionarUsuario(usuario) {

    if (enviandoMensaje || cerrandoSesion) {
        return;
    }

    destinatario = usuario;
    versionConversacion++;
    historialAnterior = null;

    limpiarErrorChat();

    actualizarDestinatario();

    emptyConversation.hidden = true;
    activeConversation.hidden = false;

    messagesList.replaceChildren(
        crearElemento(
            "div",
            "messages-placeholder",
            "Cargando conversacion..."
        )
    );

    messageInput.value = "";

    renderizarUsuarios();

    cargarHistorial();

    messageInput.focus();
}

/* CARGA DEL HISTORIAL */

async function cargarHistorial() {

    if (!token ||
        !destinatario ||
        consultandoHistorial ||
        cerrandoSesion) {

        return;
    }

    consultandoHistorial = true;

    const versionActual = versionConversacion;

    const destinatarioActual = destinatario.id;

    try {

        const ruta =
            `/mensajes/historial?usuario1=${usuarioID}` +
            `&usuario2=${destinatarioActual}`;

        const datos = await solicitarAPI(ruta);

        if (versionActual !== versionConversacion) {
            return;
        }

        if (!Array.isArray(datos)) {

            throw new Error(
                "El historial recibido no es valido."
            );
        }

        const mensajes = datos.sort((a, b) => {

            return new Date(a.fecha) - new Date(b.fecha)
                || a.id - b.id;

        });

        const firma = JSON.stringify(mensajes);

        if (firma !== historialAnterior) {

            renderizarMensajes(mensajes);

            historialAnterior = firma;
        }

    } catch (error) {

        if (token &&
            versionActual === versionConversacion) {

            mostrarErrorChat(error.message);
        }

    } finally {

        consultandoHistorial = false;

        if (token &&
            versionActual !== versionConversacion) {

            cargarHistorial();
        }
    }
}

/* MOSTRAR MENSAJES */

function renderizarMensajes(mensajes) {

    const primeraCarga = historialAnterior === null;

    const cercaDelFinal =
        messagesList.scrollHeight -
        messagesList.scrollTop -
        messagesList.clientHeight < 100;

    const posicionAnterior = messagesList.scrollTop;

    messagesList.replaceChildren();

    if (mensajes.length === 0) {

        messagesList.appendChild(
            crearElemento(
                "div",
                "messages-placeholder",
                "Aun no hay mensajes. Inicia la conversacion."
            )
        );

        return;
    }

    let fechaAnterior = "";

    for (const mensaje of mensajes) {

        const fechaActual = formatearFecha(
            mensaje.fecha
        );

        if (fechaActual !== fechaAnterior) {

            messagesList.appendChild(
                crearElemento(
                    "div",
                    "date-divider",
                    fechaActual
                )
            );

            fechaAnterior = fechaActual;
        }

        const enviado =
            mensaje.remitente_id === usuarioID;

        const fila = crearElemento(
            "div",
            enviado
                ? "message-row sent"
                : "message-row received"
        );

        const burbuja = crearElemento(
            "div",
            "message-bubble"
        );

        const contenido = crearElemento(
            "p",
            "message-content",
            mensaje.contenido
        );

        const informacion = crearElemento(
            "div",
            "message-meta"
        );

        informacion.appendChild(
            crearElemento(
                "span",
                "",
                formatearHora(mensaje.fecha)
            )
        );

        if (enviado) {

            const marca = crearElemento(
                "span",
                "message-check",
                "✓"
            );

            marca.title = "Registrado en el servidor";

            informacion.appendChild(marca);
        }

        burbuja.append(contenido, informacion);

        fila.appendChild(burbuja);

        messagesList.appendChild(fila);
    }

    if (primeraCarga || cercaDelFinal) {

        messagesList.scrollTop =
            messagesList.scrollHeight;

    } else {

        messagesList.scrollTop = posicionAnterior;

    }
}

/* ENVIO DE MENSAJES */

messageForm.addEventListener("submit", async (evento) => {

    evento.preventDefault();

    if (!token ||
        !destinatario ||
        enviandoMensaje ||
        cerrandoSesion) {

        return;
    }

    limpiarErrorChat();

    const contenido = messageInput.value.trim();

    if (!contenido) {

        mostrarErrorChat(
            "El mensaje no puede estar vacio."
        );

        return;
    }

    const destinatarioID = destinatario.id;

    enviandoMensaje = true;
    sendButton.disabled = true;
    messageInput.disabled = true;

    renderizarUsuarios();

    try {

        await solicitarAPI(
            "/mensajes/enviar",
            {
                method: "POST",

                body: JSON.stringify({
                    remitente_id: usuarioID,
                    destinatario_id: destinatarioID,
                    contenido: contenido
                })
            }
        );

        messageInput.value = "";
        historialAnterior = null;

        await cargarHistorial();

    } catch (error) {

        if (token) {
            mostrarErrorChat(error.message);
        }

    } finally {

        enviandoMensaje = false;
        sendButton.disabled = false;
        messageInput.disabled = false;

        renderizarUsuarios();

        if (token) {
            messageInput.focus();
        }
    }
});

/* ENVIO MEDIANTE ENTER */

messageInput.addEventListener("keydown", (evento) => {

    if (evento.key === "Enter" &&
        !evento.shiftKey &&
        !evento.isComposing) {

        evento.preventDefault();

        if (!enviandoMensaje) {
            messageForm.requestSubmit();
        }
    }
});

/* AJUSTE AUTOMATICO DEL CAMPO DE TEXTO */

messageInput.addEventListener("input", () => {

    messageInput.style.height = "auto";

    messageInput.style.height =
        Math.min(messageInput.scrollHeight, 140) + "px";

});

/* BUSCADOR Y ACTUALIZACION MANUAL */

searchUsers.addEventListener(
    "input",
    renderizarUsuarios
);

obtener("refresh-users").addEventListener(
    "click",
    () => cargarUsuarios(true)
);

obtener("refresh-messages").addEventListener(
    "click",
    () => {

        limpiarErrorChat();

        cargarHistorial();
    }
);

/* CIERRE DE SESION */

logoutButton.addEventListener("click", async () => {

    if (cerrandoSesion || enviandoMensaje) {
        return;
    }

    cerrandoSesion = true;
    logoutButton.disabled = true;
    sendButton.disabled = true;

    try {

        await solicitarAPI(
            "/usuarios/cerrar-sesion",
            {
                method: "POST",

                body: JSON.stringify({
                    id: usuarioID
                })
            }
        );

        limpiarSesion();

    } catch (error) {

        if (token) {

            mostrarNotificacion(
                "No se pudo cerrar la sesion: " +
                error.message,
                "error"
            );
        }

    } finally {

        cerrandoSesion = false;
        logoutButton.disabled = false;
        sendButton.disabled = false;

    }
});

/* INICIALIZACION DE CONNECTA */

async function iniciarAplicacion() {

    if (!token ||
        !Number.isSafeInteger(usuarioID) ||
        usuarioID <= 0 ||
        !usuarioNombre) {

        limpiarSesion();

        return;
    }

    try {

        // Verificar la sesion directamente en el servidor.

        const datos = await solicitarAPI("/usuarios");

        if (!Array.isArray(datos)) {

            throw new Error(
                "Respuesta de usuarios no valida."
            );
        }

        const usuarioActual = datos.find(
            usuario => usuario.id === usuarioID
        );

        if (!usuarioActual) {

            limpiarSesion();

            return;
        }

        obtener("current-user-name").textContent =
            usuarioActual.nombre;

        obtener("current-user-id").textContent =
            `ID: ${usuarioID}`;

        obtener("current-user-avatar").textContent =
            inicial(usuarioActual.nombre);

        usuarios = datos
            .filter(usuario => usuario.id !== usuarioID)
            .sort((a, b) =>
                a.nombre.localeCompare(b.nombre)
            );

        chatApp.hidden = false;

        renderizarUsuarios();

        // Actualizacion automatica del historial.

        temporizadorMensajes = setInterval(
            cargarHistorial,
            INTERVALO_MENSAJES
        );

        // Actualizacion automatica de usuarios.

        temporizadorUsuarios = setInterval(
            cargarUsuarios,
            INTERVALO_USUARIOS
        );

    } catch (error) {

        if (token) {

            mostrarNotificacion(
                error.message +
                " Recarga la pagina para volver a intentar.",
                "error"
            );
        }
    }
}

iniciarAplicacion();
