package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// crearClientePrueba prepara un cliente con una
// sesion simulada para las pruebas unitarias.
func crearClientePrueba(t *testing.T, servidor string) *Cliente {
	t.Helper()

	cliente, err := NuevoCliente(servidor)

	if err != nil {
		t.Fatal(err)
	}

	cliente.usuarioID = 1
	cliente.token = "token-simulado-prueba"

	return cliente
}

// Comprobar que se puede crear una conversacion.
func TestCrearConversacion(t *testing.T) {
	cliente := crearClientePrueba(t, "http://localhost:8080")

	conversacion, err := NuevaConversacion(cliente, 2)

	if err != nil {
		t.Fatal(err)
	}

	if conversacion.ObtenerDestinatario() != 2 {
		t.Error("El destinatario es incorrecto")
	}
}

// Comprobar que se rechace un cliente inexistente.
func TestConversacionClienteNulo(t *testing.T) {
	_, err := NuevaConversacion(nil, 2)

	if err == nil {
		t.Error("Se permitio una conversacion sin cliente")
	}
}

// Comprobar que se requiere iniciar sesion.
func TestConversacionSinSesion(t *testing.T) {
	cliente, err := NuevoCliente("http://localhost:8080")

	if err != nil {
		t.Fatal(err)
	}

	_, err = NuevaConversacion(cliente, 2)

	if err == nil {
		t.Error("Se permitio conversar sin autenticacion")
	}
}

// Comprobar que no se acepten destinatarios invalidos.
func TestConversacionDestinatarioInvalido(t *testing.T) {
	cliente := crearClientePrueba(t, "http://localhost:8080")

	_, err := NuevaConversacion(cliente, 0)

	if err == nil {
		t.Error("Se permitio un destinatario invalido")
	}
}

// Comprobar que no se permita conversar consigo mismo.
func TestConversacionMismoUsuario(t *testing.T) {
	cliente := crearClientePrueba(t, "http://localhost:8080")

	_, err := NuevaConversacion(cliente, 1)

	if err == nil {
		t.Error("Se permitio conversar consigo mismo")
	}
}

// Comprobar que una conversacion no pueda utilizarse
// despues de cerrar la sesion.
func TestConversacionSesionCerrada(t *testing.T) {
	cliente := crearClientePrueba(t, "http://localhost:8080")

	conversacion, err := NuevaConversacion(cliente, 2)

	if err != nil {
		t.Fatal(err)
	}

	cliente.usuarioID = 0
	cliente.token = ""

	if err := conversacion.Enviar("Hola"); err == nil {
		t.Error("Se permitio enviar mensajes sin sesion")
	}

	if err := conversacion.MostrarHistorial(); err == nil {
		t.Error("Se permitio consultar historial sin sesion")
	}
}

// Comprobar que el usuario autenticado no aparezca
// entre los posibles destinatarios.
func TestObtenerDestinatarios(t *testing.T) {
	servidor := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			if r.Method != http.MethodGet || r.URL.Path != "/usuarios" {
				http.Error(w, "Solicitud incorrecta", http.StatusBadRequest)
				return
			}

			if r.Header.Get("Authorization") != "Bearer token-simulado-prueba" {
				http.Error(w, "No autorizado", http.StatusUnauthorized)
				return
			}

			w.Header().Set("Content-Type", "application/json")

			json.NewEncoder(w).Encode([]Usuario{
				{ID: 1, Nombre: "Usuario A"},
				{ID: 2, Nombre: "Usuario B"},
				{ID: 3, Nombre: "Usuario C"},
			})
		}),
	)

	defer servidor.Close()

	cliente := crearClientePrueba(t, servidor.URL)

	destinatarios, err := cliente.ObtenerDestinatarios()

	if err != nil {
		t.Fatal(err)
	}

	if len(destinatarios) != 2 {
		t.Fatalf("Se esperaban 2 destinatarios, llegaron %d",
			len(destinatarios))
	}

	for _, usuario := range destinatarios {
		if usuario.ID == cliente.usuarioID {
			t.Error("El usuario autenticado aparece como destinatario")
		}
	}
}

// Comprobar el envio de mensajes al destinatario
// seleccionado mediante una solicitud HTTP.
func TestConversacionEnviarMensaje(t *testing.T) {
	servidor := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			if r.Method != http.MethodPost ||
				r.URL.Path != "/mensajes/enviar" {
				http.Error(w, "Solicitud incorrecta", http.StatusBadRequest)
				return
			}

			if r.Header.Get("Authorization") != "Bearer token-simulado-prueba" {
				http.Error(w, "No autorizado", http.StatusUnauthorized)
				return
			}

			var datos struct {
				RemitenteID    int    `json:"remitente_id"`
				DestinatarioID int    `json:"destinatario_id"`
				Contenido      string `json:"contenido"`
			}

			if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
				http.Error(w, "JSON invalido", http.StatusBadRequest)
				return
			}

			if datos.RemitenteID != 1 ||
				datos.DestinatarioID != 2 ||
				datos.Contenido != "Hola Connecta" {
				http.Error(w, "Datos incorrectos", http.StatusBadRequest)
				return
			}

			w.WriteHeader(http.StatusCreated)
		}),
	)

	defer servidor.Close()

	cliente := crearClientePrueba(t, servidor.URL)

	conversacion, err := NuevaConversacion(cliente, 2)

	if err != nil {
		t.Fatal(err)
	}

	if err := conversacion.Enviar("Hola Connecta"); err != nil {
		t.Fatal(err)
	}
}

// Comprobar la consulta del historial.
func TestConversacionConsultarHistorial(t *testing.T) {
	servidor := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			if r.Method != http.MethodGet ||
				r.URL.Path != "/mensajes/historial" ||
				r.URL.Query().Get("usuario1") != "1" ||
				r.URL.Query().Get("usuario2") != "2" {
				http.Error(w, "Solicitud incorrecta", http.StatusBadRequest)
				return
			}

			if r.Header.Get("Authorization") != "Bearer token-simulado-prueba" {
				http.Error(w, "No autorizado", http.StatusUnauthorized)
				return
			}

			w.Header().Set("Content-Type", "application/json")

			json.NewEncoder(w).Encode([]Mensaje{
				{
					ID:             1,
					RemitenteID:    1,
					DestinatarioID: 2,
					Contenido:      "Hola Connecta",
					Fecha:          "2026-12-09T21:00:00Z",
				},
			})
		}),
	)

	defer servidor.Close()

	cliente := crearClientePrueba(t, servidor.URL)

	conversacion, err := NuevaConversacion(cliente, 2)

	if err != nil {
		t.Fatal(err)
	}

	if err := conversacion.MostrarHistorial(); err != nil {
		t.Fatal(err)
	}
}

// Comprobar el manejo de una respuesta no autorizada.
func TestConversacionHistorialNoAutorizado(t *testing.T) {
	servidor := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Acceso prohibido", http.StatusForbidden)
		}),
	)

	defer servidor.Close()

	cliente := crearClientePrueba(t, servidor.URL)

	conversacion, err := NuevaConversacion(cliente, 2)

	if err != nil {
		t.Fatal(err)
	}

	if err := conversacion.MostrarHistorial(); err == nil {
		t.Error("No se detecto el acceso prohibido")
	}
}
