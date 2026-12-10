package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// AutenticadorFastAPI implementa la autenticacion
// mediante el servicio externo FastAPI.
type AutenticadorFastAPI struct {
	url     string
	cliente *http.Client
}

// NewAutenticadorFastAPI crea el autenticador.
func NewAutenticadorFastAPI() *AutenticadorFastAPI {
	url := strings.TrimSpace(
		os.Getenv("CONNECTA_AUTH_URL"),
	)

	if url == "" {
		url = "http://127.0.0.1:8000"
	}

	return &AutenticadorFastAPI{
		url: strings.TrimRight(url, "/"),
		cliente: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// ejecutarSolicitud centraliza la comunicacion
// HTTP con el servicio de autenticacion.
func (a *AutenticadorFastAPI) ejecutarSolicitud(
	ruta string,
	datos map[string]string,
) (*http.Response, error) {

	cuerpo, err := json.Marshal(datos)

	if err != nil {
		return nil, fmt.Errorf(
			"%w: no se pudo preparar la solicitud",
			ErrRespuestaAutenticacion,
		)
	}

	respuesta, err := a.cliente.Post(
		a.url+ruta,
		"application/json",
		bytes.NewReader(cuerpo),
	)

	if err != nil {
		return nil, ErrAutenticacionNoDisponible
	}

	return respuesta, nil
}

// GenerarHash solicita un hash Argon2id a FastAPI.
func (a *AutenticadorFastAPI) GenerarHash(
	password string,
) (string, error) {

	respuesta, err := a.ejecutarSolicitud(
		"/auth/hash",
		map[string]string{
			"password": password,
		},
	)

	if err != nil {
		return "", err
	}

	defer respuesta.Body.Close()

	if respuesta.StatusCode >= 500 {
		return "", ErrAutenticacionNoDisponible
	}

	if respuesta.StatusCode != http.StatusOK {
		return "", ErrRespuestaAutenticacion
	}

	var resultado struct {
		PasswordHash string `json:"password_hash"`
	}

	if err := json.NewDecoder(
		respuesta.Body,
	).Decode(&resultado); err != nil {
		return "", ErrRespuestaAutenticacion
	}

	if !strings.HasPrefix(
		resultado.PasswordHash,
		"$argon2id$",
	) {
		return "", ErrRespuestaAutenticacion
	}

	return resultado.PasswordHash, nil
}

// VerificarPassword comprueba las credenciales
// mediante el servicio FastAPI.
func (a *AutenticadorFastAPI) VerificarPassword(
	password, hash string,
) error {

	respuesta, err := a.ejecutarSolicitud(
		"/auth/verificar",
		map[string]string{
			"password":      password,
			"password_hash": hash,
		},
	)

	if err != nil {
		return err
	}

	defer respuesta.Body.Close()

	if respuesta.StatusCode == http.StatusUnauthorized {
		return ErrCredencialesInvalidas
	}

	if respuesta.StatusCode >= 500 {
		return ErrAutenticacionNoDisponible
	}

	if respuesta.StatusCode != http.StatusOK {
		return ErrRespuestaAutenticacion
	}

	var resultado struct {
		Valido *bool `json:"valido"`
	}

	if err := json.NewDecoder(
		respuesta.Body,
	).Decode(&resultado); err != nil {
		return ErrRespuestaAutenticacion
	}

	if resultado.Valido == nil {
		return ErrRespuestaAutenticacion
	}

	if !*resultado.Valido {
		return ErrCredencialesInvalidas
	}

	return nil
}

// Comprueba que la estructura implemente
// correctamente la interfaz Autenticador.
var _ Autenticador = (*AutenticadorFastAPI)(nil)
