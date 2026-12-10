package services

import "testing"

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
