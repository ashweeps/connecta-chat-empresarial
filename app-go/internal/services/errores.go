package services

import "errors"

// Errores de autenticacion.
var (
	ErrCredencialesInvalidas = errors.New(
		"credenciales incorrectas",
	)

	ErrAutenticacionNoDisponible = errors.New(
		"servicio de autenticacion no disponible",
	)

	ErrRespuestaAutenticacion = errors.New(
		"respuesta del servicio de autenticacion invalida",
	)

	ErrSesionActiva = errors.New(
		"el usuario ya tiene una sesion activa",
	)

	ErrCuentaSinPassword = errors.New(
		"la cuenta necesita configurar una contraseña",
	)
)

// Errores de validacion.
var (
	ErrNombreVacio = errors.New(
		"el nombre no puede estar vacio",
	)

	ErrPasswordCorto = errors.New(
		"la contraseña debe tener al menos 12 caracteres",
	)

	ErrUsuarioInexistente = errors.New(
		"el usuario no existe",
	)
)

// Errores de persistencia.
var (
	ErrPersistencia = errors.New(
		"no se pudo almacenar la informacion",
	)
)
