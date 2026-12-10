package services

// Autenticador define las operaciones necesarias para
// proteger y verificar las contraseñas de los usuarios.
type Autenticador interface {
	GenerarHash(password string) (string, error)
	VerificarPassword(password, hash string) error
}
