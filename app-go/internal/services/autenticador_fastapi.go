package services

import (
	"bytes"
	"encoding/json"
	"errors"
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

// NewAutenticadorFastAPI crea un autenticador
// utilizando la configuracion del entorno.
func NewAutenticadorFastAPI() *AutenticadorFastAPI {
	url := os.Getenv("CONNECTA_AUTH_URL")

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

// GenerarHash solicita a FastAPI un hash Argon2id.
func (a *AutenticadorFastAPI) GenerarHash(
	password string,
) (string, error) {

	datos, err := json.Marshal(map[string]string{
		"password": password,
	})

	if err != nil {
		return "", errors.New(
			"error al preparar credenciales",
		)
	}

	respuesta, err := a.cliente.Post(
		a.url+"/auth/hash",
		"application/json",
		bytes.NewReader(datos),
	)

	if err != nil {
		return "", errors.New(
			"servicio de autenticacion no disponible",
		)
	}

	defer respuesta.Body.Close()

	if respuesta.StatusCode != http.StatusOK {
		return "", errors.New(
			"no se pudo proteger la contraseña",
		)
	}

	var resultado struct {
		PasswordHash string `json:"password_hash"`
	}

	if err := json.NewDecoder(
		respuesta.Body,
	).Decode(&resultado); err != nil {
		return "", errors.New(
			"respuesta de autenticacion invalida",
		)
	}

	if !strings.HasPrefix(
		resultado.PasswordHash, "$argon2id$",
	) {
		return "", errors.New(
			"hash de contraseña invalido",
		)
	}

	return resultado.PasswordHash, nil
}

// VerificarPassword solicita a FastAPI verificar
// una contraseña utilizando su hash almacenado.
func (a *AutenticadorFastAPI) VerificarPassword(
	password, hash string,
) error {

	datos, err := json.Marshal(map[string]string{
		"password":      password,
		"password_hash": hash,
	})

	if err != nil {
		return errors.New(
			"error al preparar credenciales",
		)
	}

	respuesta, err := a.cliente.Post(
		a.url+"/auth/verificar",
		"application/json",
		bytes.NewReader(datos),
	)

	if err != nil {
		return errors.New(
			"servicio de autenticacion no disponible",
		)
	}

	defer respuesta.Body.Close()

	if respuesta.StatusCode == http.StatusUnauthorized {
		return errors.New("credenciales incorrectas")
	}

	if respuesta.StatusCode != http.StatusOK {
		return errors.New(
			"error del servicio de autenticacion",
		)
	}

	var resultado struct {
		Valido bool `json:"valido"`
	}

	if err := json.NewDecoder(
		respuesta.Body,
	).Decode(&resultado); err != nil {
		return errors.New(
			"respuesta de autenticacion invalida",
		)
	}

	if !resultado.Valido {
		return errors.New("credenciales incorrectas")
	}

	return nil
}

// Comprueba que AutenticadorFastAPI implemente
// correctamente la interfaz Autenticador.
var _ Autenticador = (*AutenticadorFastAPI)(nil)
