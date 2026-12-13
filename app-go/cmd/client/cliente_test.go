package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Verifica que una respuesta 401 elimine la sesion local.
func TestClienteSesionExpirada(t *testing.T) {
	servidor := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}),
	)
	defer servidor.Close()

	cliente, err := NuevoCliente(servidor.URL)
	if err != nil {
		t.Fatal(err)
	}

	cliente.usuarioID = 1
	cliente.token = "token-ficticio"

	_, err = cliente.ejecutarSolicitud(
		http.MethodGet,
		"/usuarios",
		nil,
		true,
	)

	if err == nil {
		t.Fatal("Se esperaba un error de autenticacion")
	}

	if cliente.usuarioID != 0 {
		t.Error("El ID de usuario no fue eliminado")
	}

	if cliente.token != "" {
		t.Error("El token expirado no fue eliminado")
	}
}

// Verifica que una respuesta 403 conserve la sesion.
func TestClienteAccesoProhibido(t *testing.T) {
	servidor := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		}),
	)
	defer servidor.Close()

	cliente, err := NuevoCliente(servidor.URL)
	if err != nil {
		t.Fatal(err)
	}

	cliente.usuarioID = 1
	cliente.token = "token-ficticio"

	respuesta, err := cliente.ejecutarSolicitud(
		http.MethodGet,
		"/usuarios",
		nil,
		true,
	)

	if err != nil {
		t.Fatal(err)
	}
	defer respuesta.Body.Close()

	if respuesta.StatusCode != http.StatusForbidden {
		t.Error("Se esperaba una respuesta HTTP 403")
	}

	if cliente.usuarioID != 1 {
		t.Error("Se elimino incorrectamente el usuario")
	}

	if cliente.token != "token-ficticio" {
		t.Error("Se elimino incorrectamente el token")
	}
}

// Verifica que una respuesta exitosa conserve la sesion.
func TestClienteSesionValida(t *testing.T) {
	servidor := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer token-ficticio" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			w.WriteHeader(http.StatusOK)
		}),
	)
	defer servidor.Close()

	cliente, err := NuevoCliente(servidor.URL)
	if err != nil {
		t.Fatal(err)
	}

	cliente.usuarioID = 1
	cliente.token = "token-ficticio"

	respuesta, err := cliente.ejecutarSolicitud(
		http.MethodGet,
		"/usuarios",
		nil,
		true,
	)

	if err != nil {
		t.Fatal(err)
	}
	defer respuesta.Body.Close()

	if respuesta.StatusCode != http.StatusOK {
		t.Error("Se esperaba una respuesta HTTP 200")
	}

	if cliente.usuarioID != 1 {
		t.Error("La sesion valida fue eliminada")
	}

	if cliente.token != "token-ficticio" {
		t.Error("El token valido fue eliminado")
	}
}
