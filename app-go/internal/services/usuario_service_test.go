package services

import (
	"testing"
	"time"
)

// Comprobar que se puede registrar un usuario.
func TestRegistrarUsuario(t *testing.T) {
	servicio := NuevoServicioPrueba()

	usuario, err := servicio.RegistrarUsuario(
		"Camila", "ClavePrueba123!",
	)

	if err != nil {
		t.Fatal("Error al registrar usuario:", err)
	}

	if usuario.ObtenerID() != 1 {
		t.Error("El ID deberia ser 1")
	}

	if usuario.ObtenerNombre() != "Camila" {
		t.Error("El nombre es incorrecto")
	}
}

// Comprobar que se puede buscar un usuario.
func TestBuscarUsuario(t *testing.T) {
	servicio := NuevoServicioPrueba()

	_, err := servicio.RegistrarUsuario(
		"Ashley", "ClavePrueba123!",
	)

	if err != nil {
		t.Fatal(err)
	}

	usuario, err := servicio.BuscarUsuario(1)

	if err != nil {
		t.Fatal("No se encontro el usuario:", err)
	}

	if usuario.ObtenerNombre() != "Ashley" {
		t.Error("Se encontro un usuario incorrecto")
	}
}

// Comprobar que se pueden listar usuarios.
func TestListarUsuarios(t *testing.T) {
	servicio := NuevoServicioPrueba()

	nombres := []string{"Camila", "Ashley", "Paula"}

	for _, nombre := range nombres {
		_, err := servicio.RegistrarUsuario(
			nombre, "ClavePrueba123!",
		)

		if err != nil {
			t.Fatal(err)
		}
	}

	usuarios := servicio.ListarUsuarios()

	if len(usuarios) != 3 {
		t.Errorf(
			"Se esperaban 3 usuarios, se encontraron %d",
			len(usuarios),
		)
	}
}

// Comprobar que no se acepten nombres vacios.
func TestRegistrarUsuarioVacio(t *testing.T) {
	servicio := NuevoServicioPrueba()

	_, err := servicio.RegistrarUsuario(
		"   ", "ClavePrueba123!",
	)

	if err == nil {
		t.Error("Se permitio registrar un usuario sin nombre")
	}
}

// Comprobar que se detecten usuarios inexistentes.
func TestBuscarUsuarioInexistente(t *testing.T) {
	servicio := NuevoServicioPrueba()

	_, err := servicio.BuscarUsuario(99)

	if err == nil {
		t.Error("Se encontro un usuario que no existe")
	}
}

// Comprobar que se rechacen contraseñas cortas.
func TestPasswordCorto(t *testing.T) {
	servicio := NuevoServicioPrueba()

	_, err := servicio.RegistrarUsuario("Camila", "123")

	if err == nil {
		t.Error("Se permitio una contraseña demasiado corta")
	}
}

// Comprobar el inicio de sesion correcto.
func TestIniciarSesionCorrecta(t *testing.T) {
	servicio := NuevoServicioPrueba()

	_, err := servicio.RegistrarUsuario(
		"Camila", "ClavePrueba123!",
	)

	if err != nil {
		t.Fatal(err)
	}

	usuario, err := servicio.IniciarSesion(
		1, "ClavePrueba123!",
	)

	if err != nil {
		t.Fatal("Error al iniciar sesion:", err)
	}

	if !usuario.EstaActivo() {
		t.Error("La sesion deberia estar activa")
	}
}

// Comprobar el rechazo de credenciales incorrectas.
func TestIniciarSesionIncorrecta(t *testing.T) {
	servicio := NuevoServicioPrueba()

	_, err := servicio.RegistrarUsuario(
		"Camila", "ClavePrueba123!",
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = servicio.IniciarSesion(
		1, "ClaveIncorrecta123!",
	)

	if err == nil {
		t.Error("Se permitio iniciar sesion con una clave incorrecta")
	}

	usuario, err := servicio.BuscarUsuario(1)

	if err != nil {
		t.Fatal(err)
	}

	if usuario.EstaActivo() {
		t.Error("El usuario no deberia estar autenticado")
	}
}

// Comprobar la creacion y validacion de tokens.
func TestCrearYValidarToken(t *testing.T) {
	servicio := NuevoServicioPrueba()

	_, err := servicio.RegistrarUsuario(
		"Camila", "ClavePrueba123!",
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = servicio.IniciarSesion(
		1, "ClavePrueba123!",
	)

	if err != nil {
		t.Fatal(err)
	}

	token, err := servicio.CrearToken(1)

	if err != nil {
		t.Fatal(err)
	}

	if token == "" {
		t.Fatal("El token no puede estar vacio")
	}

	id, err := servicio.ValidarToken(token)

	if err != nil {
		t.Fatal(err)
	}

	if id != 1 {
		t.Error("El token pertenece a un usuario incorrecto")
	}
}

// Comprobar que cerrar sesion invalida el token.
func TestCerrarSesionInvalidaToken(t *testing.T) {
	servicio := NuevoServicioPrueba()

	_, err := servicio.RegistrarUsuario(
		"Camila", "ClavePrueba123!",
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = servicio.IniciarSesion(
		1, "ClavePrueba123!",
	)

	if err != nil {
		t.Fatal(err)
	}

	token, err := servicio.CrearToken(1)

	if err != nil {
		t.Fatal(err)
	}

	usuario, err := servicio.CerrarSesion(1)

	if err != nil {
		t.Fatal(err)
	}

	if usuario.EstaActivo() {
		t.Error("La sesion deberia estar cerrada")
	}

	_, err = servicio.ValidarToken(token)

	if err == nil {
		t.Error("El token sigue siendo valido despues de cerrar sesion")
	}
}

// Comprobar que un token vigente permita el acceso.
func TestTokenVigente(t *testing.T) {
	servicio := NuevoServicioPrueba()

	_, err := servicio.RegistrarUsuario(
		"Usuario Prueba", "ClavePrueba123!",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = servicio.IniciarSesion(1, "ClavePrueba123!")
	if err != nil {
		t.Fatal(err)
	}

	token, err := servicio.CrearToken(1)
	if err != nil {
		t.Fatal(err)
	}

	id, err := servicio.ValidarToken(token)
	if err != nil {
		t.Fatal("El token vigente fue rechazado:", err)
	}

	if id != 1 {
		t.Error("El token pertenece a un usuario incorrecto")
	}
}

// Comprobar que un token expirado sea rechazado.
func TestTokenExpirado(t *testing.T) {
	servicio := NuevoServicioPrueba()

	_, err := servicio.RegistrarUsuario(
		"Usuario Prueba", "ClavePrueba123!",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = servicio.IniciarSesion(1, "ClavePrueba123!")
	if err != nil {
		t.Fatal(err)
	}

	token, err := servicio.CrearToken(1)
	if err != nil {
		t.Fatal(err)
	}

	// Simular una sesion expirada.
	servicio.mu.Lock()

	sesion := servicio.sesiones[token]
	sesion.expiraEn = time.Now().Add(-time.Minute)
	servicio.sesiones[token] = sesion

	servicio.mu.Unlock()

	_, err = servicio.ValidarToken(token)

	if err == nil {
		t.Fatal("Se permitio utilizar un token expirado")
	}

	servicio.mu.Lock()
	_, existe := servicio.sesiones[token]
	servicio.mu.Unlock()

	if existe {
		t.Error("El token expirado no fue eliminado")
	}

	usuario, err := servicio.BuscarUsuario(1)
	if err != nil {
		t.Fatal(err)
	}

	if usuario.EstaActivo() {
		t.Error("El usuario mantiene una sesion expirada activa")
	}
}

// Comprobar que el usuario pueda iniciar sesion nuevamente.
func TestReinicioSesionTrasExpiracion(t *testing.T) {
	servicio := NuevoServicioPrueba()

	_, err := servicio.RegistrarUsuario(
		"Usuario Prueba", "ClavePrueba123!",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = servicio.IniciarSesion(1, "ClavePrueba123!")
	if err != nil {
		t.Fatal(err)
	}

	tokenAnterior, err := servicio.CrearToken(1)
	if err != nil {
		t.Fatal(err)
	}

	// Simular la expiracion de la sesion anterior.
	servicio.mu.Lock()

	sesion := servicio.sesiones[tokenAnterior]
	sesion.expiraEn = time.Now().Add(-time.Minute)
	servicio.sesiones[tokenAnterior] = sesion

	servicio.mu.Unlock()

	// Iniciar sesion sin validar previamente el token expirado.
	_, err = servicio.IniciarSesion(1, "ClavePrueba123!")
	if err != nil {
		t.Fatal("No se pudo iniciar una nueva sesion:", err)
	}

	tokenNuevo, err := servicio.CrearToken(1)
	if err != nil {
		t.Fatal(err)
	}

	if tokenNuevo == tokenAnterior {
		t.Fatal("Se reutilizo el token anterior")
	}

	_, err = servicio.ValidarToken(tokenAnterior)
	if err == nil {
		t.Error("El token anterior sigue siendo valido")
	}

	id, err := servicio.ValidarToken(tokenNuevo)
	if err != nil {
		t.Fatal("El nuevo token no es valido:", err)
	}

	if id != 1 {
		t.Error("El nuevo token pertenece a otro usuario")
	}
}
