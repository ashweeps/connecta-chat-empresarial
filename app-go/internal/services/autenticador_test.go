package services

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// AutenticadorPrueba simula el comportamiento de
// FastAPI exclusivamente durante las pruebas unitarias.
type AutenticadorPrueba struct{}

// GenerarHash genera un hash simulado para las pruebas.
// No debe utilizarse en la aplicacion de produccion.
func (a *AutenticadorPrueba) GenerarHash(password string) (string, error) {
	if len(password) < 12 {
		return "", errors.New(
			"la contraseña debe tener al menos 12 caracteres",
		)
	}

	hash := sha256.Sum256([]byte(password))

	return "prueba:" + hex.EncodeToString(hash[:]), nil
}

// VerificarPassword comprueba las credenciales
// utilizando el mecanismo simulado de pruebas.
func (a *AutenticadorPrueba) VerificarPassword(password, hash string) error {
	hashCalculado, err := a.GenerarHash(password)

	if err != nil {
		return err
	}

	if hashCalculado != hash {
		return errors.New("credenciales incorrectas")
	}

	return nil
}

// Comprueba que AutenticadorPrueba implemente
// correctamente la interfaz Autenticador.
var _ Autenticador = (*AutenticadorPrueba)(nil)

// NuevoServicioPrueba crea un servicio de usuarios
// independiente del servicio externo FastAPI.
func NuevoServicioPrueba() *UsuarioService {
	return NewUsuarioServiceConAutenticador(
		&AutenticadorPrueba{},
	)
}
