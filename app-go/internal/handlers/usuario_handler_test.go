package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/services"
)

// autenticadorHTTPPrueba simula el servicio de
// autenticacion exclusivamente durante las pruebas.
type autenticadorHTTPPrueba struct {
	err error
}

// GenerarHash simula la generacion de un hash.
func (a *autenticadorHTTPPrueba) GenerarHash(password string) (string, error) {
	if a.err != nil {
		return "", a.err
	}

	return "hash-simulado:" + password, nil
}

// VerificarPassword simula la validacion de credenciales.
func (a *autenticadorHTTPPrueba) VerificarPassword(password, hash string) error {
	if a.err != nil {
		return a.err
	}

	if hash != "hash-simulado:"+password {
		return services.ErrCredencialesInvalidas
	}

	return nil
}

// Verificar que el autenticador implemente la interfaz.
var _ services.Autenticador = (*autenticadorHTTPPrueba)(nil)

// prepararUsuarioHandler crea un entorno independiente
// para realizar las pruebas del controlador.
func prepararUsuarioHandler(t *testing.T) (
	*UsuarioHandler,
	*services.UsuarioService,
	*autenticadorHTTPPrueba,
) {
	t.Helper()

	autenticador := &autenticadorHTTPPrueba{}

	servicio := services.NewUsuarioServiceConAutenticador(
		autenticador,
	)

	_, err := servicio.RegistrarUsuario(
		"Usuario A",
		"ClavePrueba123!",
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = servicio.RegistrarUsuario(
		"Usuario B",
		"ClavePrueba456!",
	)

	if err != nil {
		t.Fatal(err)
	}

	return NewUsuarioHandler(servicio), servicio, autenticador
}

// ejecutarPeticion permite reutilizar la preparacion
// de solicitudes HTTP durante las pruebas.
func ejecutarPeticion(
	controlador http.HandlerFunc,
	metodo string,
	ruta string,
	cuerpo string,
	token string,
) *httptest.ResponseRecorder {

	solicitud := httptest.NewRequest(
		metodo,
		ruta,
		strings.NewReader(cuerpo),
	)

	solicitud.Header.Set("Content-Type", "application/json")

	if token != "" {
		solicitud.Header.Set(
			"Authorization",
			"Bearer "+token,
		)
	}

	respuesta := httptest.NewRecorder()

	controlador(respuesta, solicitud)

	return respuesta
}

// crearSesionPrueba genera una sesion valida.
func crearSesionPrueba(
	t *testing.T,
	servicio *services.UsuarioService,
) string {
	t.Helper()

	_, err := servicio.IniciarSesion(
		1,
		"ClavePrueba123!",
	)

	if err != nil {
		t.Fatal(err)
	}

	token, err := servicio.CrearToken(1)

	if err != nil {
		t.Fatal(err)
	}

	return token
}

// Comprobar el registro exitoso de un usuario.
func TestHTTPRegistrarUsuario(t *testing.T) {
	handler, _, _ := prepararUsuarioHandler(t)

	respuesta := ejecutarPeticion(
		handler.Registrar,
		http.MethodPost,
		"/usuarios/registrar",
		`{"nombre":"Usuario C","password":"ClavePrueba789!"}`,
		"",
	)

	if respuesta.Code != http.StatusCreated {
		t.Fatalf("Se esperaba HTTP 201, se obtuvo %d",
			respuesta.Code)
	}

	var datos map[string]interface{}

	if err := json.Unmarshal(
		respuesta.Body.Bytes(),
		&datos,
	); err != nil {
		t.Fatal(err)
	}

	if datos["nombre"] != "Usuario C" {
		t.Error("El nombre registrado es incorrecto")
	}

	if _, existe := datos["password"]; existe {
		t.Error("La respuesta expone la contraseña")
	}

	if _, existe := datos["password_hash"]; existe {
		t.Error("La respuesta expone el hash")
	}
}

// Comprobar el rechazo de datos incorrectos.
func TestHTTPRegistroInvalido(t *testing.T) {
	handler, _, _ := prepararUsuarioHandler(t)

	respuesta := ejecutarPeticion(
		handler.Registrar,
		http.MethodPost,
		"/usuarios/registrar",
		`{"nombre":"","password":"123"}`,
		"",
	)

	if respuesta.Code != http.StatusBadRequest {
		t.Errorf("Se esperaba HTTP 400, se obtuvo %d",
			respuesta.Code)
	}
}

// Comprobar el manejo de JSON incorrecto.
func TestHTTPRegistroJSONInvalido(t *testing.T) {
	handler, _, _ := prepararUsuarioHandler(t)

	respuesta := ejecutarPeticion(
		handler.Registrar,
		http.MethodPost,
		"/usuarios/registrar",
		`{json incorrecto`,
		"",
	)

	if respuesta.Code != http.StatusBadRequest {
		t.Errorf("Se esperaba HTTP 400, se obtuvo %d",
			respuesta.Code)
	}
}

// Comprobar el inicio de sesion correcto.
func TestHTTPLoginCorrecto(t *testing.T) {
	handler, servicio, _ := prepararUsuarioHandler(t)

	respuesta := ejecutarPeticion(
		handler.IniciarSesion,
		http.MethodPost,
		"/usuarios/iniciar-sesion",
		`{"id":1,"password":"ClavePrueba123!"}`,
		"",
	)

	if respuesta.Code != http.StatusOK {
		t.Fatalf("Se esperaba HTTP 200, se obtuvo %d",
			respuesta.Code)
	}

	var datos struct {
		Token string `json:"token"`
		ID    int    `json:"id"`
	}

	if err := json.Unmarshal(
		respuesta.Body.Bytes(),
		&datos,
	); err != nil {
		t.Fatal(err)
	}

	if datos.Token == "" {
		t.Fatal("No se genero un token")
	}

	id, err := servicio.ValidarToken(datos.Token)

	if err != nil || id != 1 || datos.ID != 1 {
		t.Error("El token generado no es valido")
	}
}

// Comprobar el rechazo de credenciales incorrectas.
func TestHTTPLoginIncorrecto(t *testing.T) {
	handler, _, _ := prepararUsuarioHandler(t)

	respuesta := ejecutarPeticion(
		handler.IniciarSesion,
		http.MethodPost,
		"/usuarios/iniciar-sesion",
		`{"id":1,"password":"ClaveIncorrecta"}`,
		"",
	)

	if respuesta.Code != http.StatusUnauthorized {
		t.Errorf("Se esperaba HTTP 401, se obtuvo %d",
			respuesta.Code)
	}
}

// Comprobar el rechazo de sesiones duplicadas.
func TestHTTPSesionDuplicada(t *testing.T) {
	handler, servicio, _ := prepararUsuarioHandler(t)

	crearSesionPrueba(t, servicio)

	respuesta := ejecutarPeticion(
		handler.IniciarSesion,
		http.MethodPost,
		"/usuarios/iniciar-sesion",
		`{"id":1,"password":"ClavePrueba123!"}`,
		"",
	)

	if respuesta.Code != http.StatusConflict {
		t.Errorf("Se esperaba HTTP 409, se obtuvo %d",
			respuesta.Code)
	}
}

// Comprobar el manejo de FastAPI no disponible.
func TestHTTPAutenticacionNoDisponible(t *testing.T) {
	handler, _, autenticador := prepararUsuarioHandler(t)

	autenticador.err = services.ErrAutenticacionNoDisponible

	respuesta := ejecutarPeticion(
		handler.IniciarSesion,
		http.MethodPost,
		"/usuarios/iniciar-sesion",
		`{"id":1,"password":"ClavePrueba123!"}`,
		"",
	)

	if respuesta.Code != http.StatusServiceUnavailable {
		t.Errorf("Se esperaba HTTP 503, se obtuvo %d",
			respuesta.Code)
	}
}

// Comprobar el manejo de respuestas invalidas de FastAPI.
func TestHTTPRespuestaAutenticacionInvalida(t *testing.T) {
	handler, _, autenticador := prepararUsuarioHandler(t)

	autenticador.err = services.ErrRespuestaAutenticacion

	respuesta := ejecutarPeticion(
		handler.IniciarSesion,
		http.MethodPost,
		"/usuarios/iniciar-sesion",
		`{"id":1,"password":"ClavePrueba123!"}`,
		"",
	)

	if respuesta.Code != http.StatusBadGateway {
		t.Errorf("Se esperaba HTTP 502, se obtuvo %d",
			respuesta.Code)
	}
}

// Comprobar que se rechacen solicitudes sin token.
func TestHTTPListarSinSesion(t *testing.T) {
	handler, _, _ := prepararUsuarioHandler(t)

	respuesta := ejecutarPeticion(
		handler.Listar,
		http.MethodGet,
		"/usuarios",
		"",
		"",
	)

	if respuesta.Code != http.StatusUnauthorized {
		t.Errorf("Se esperaba HTTP 401, se obtuvo %d",
			respuesta.Code)
	}
}

// Comprobar el acceso con una sesion valida.
func TestHTTPListarConSesion(t *testing.T) {
	handler, servicio, _ := prepararUsuarioHandler(t)

	token := crearSesionPrueba(t, servicio)

	respuesta := ejecutarPeticion(
		handler.Listar,
		http.MethodGet,
		"/usuarios",
		"",
		token,
	)

	if respuesta.Code != http.StatusOK {
		t.Fatalf("Se esperaba HTTP 200, se obtuvo %d",
			respuesta.Code)
	}

	var usuarios []map[string]interface{}

	if err := json.Unmarshal(
		respuesta.Body.Bytes(),
		&usuarios,
	); err != nil {
		t.Fatal(err)
	}

	if len(usuarios) != 2 {
		t.Error("Se esperaban dos usuarios")
	}

	for _, usuario := range usuarios {
		if _, existe := usuario["password_hash"]; existe {
			t.Error("Se expuso un hash de contraseña")
		}

		if _, existe := usuario["password"]; existe {
			t.Error("Se expuso una contraseña")
		}
	}
}

// Comprobar la consulta de un usuario inexistente.
func TestHTTPUsuarioInexistente(t *testing.T) {
	handler, servicio, _ := prepararUsuarioHandler(t)

	token := crearSesionPrueba(t, servicio)

	respuesta := ejecutarPeticion(
		handler.Buscar,
		http.MethodGet,
		"/usuarios/buscar?id=999",
		"",
		token,
	)

	if respuesta.Code != http.StatusNotFound {
		t.Errorf("Se esperaba HTTP 404, se obtuvo %d",
			respuesta.Code)
	}
}

// Comprobar el rechazo de metodos HTTP incorrectos.
func TestHTTPMetodoNoPermitido(t *testing.T) {
	handler, _, _ := prepararUsuarioHandler(t)

	respuesta := ejecutarPeticion(
		handler.Registrar,
		http.MethodGet,
		"/usuarios/registrar",
		"",
		"",
	)

	if respuesta.Code != http.StatusMethodNotAllowed {
		t.Errorf("Se esperaba HTTP 405, se obtuvo %d",
			respuesta.Code)
	}
}

// Comprobar que un usuario no pueda cerrar
// la sesion de otro usuario.
func TestHTTPCerrarSesionAjena(t *testing.T) {
	handler, servicio, _ := prepararUsuarioHandler(t)

	token := crearSesionPrueba(t, servicio)

	respuesta := ejecutarPeticion(
		handler.CerrarSesion,
		http.MethodPost,
		"/usuarios/cerrar-sesion",
		`{"id":2}`,
		token,
	)

	if respuesta.Code != http.StatusForbidden {
		t.Errorf("Se esperaba HTTP 403, se obtuvo %d",
			respuesta.Code)
	}
}

// Comprobar que cerrar sesion invalide el token.
func TestHTTPCerrarSesionCorrectamente(t *testing.T) {
	handler, servicio, _ := prepararUsuarioHandler(t)

	token := crearSesionPrueba(t, servicio)

	respuesta := ejecutarPeticion(
		handler.CerrarSesion,
		http.MethodPost,
		"/usuarios/cerrar-sesion",
		`{"id":1}`,
		token,
	)

	if respuesta.Code != http.StatusOK {
		t.Fatalf("Se esperaba HTTP 200, se obtuvo %d",
			respuesta.Code)
	}

	_, err := servicio.ValidarToken(token)

	if err == nil {
		t.Error("El token sigue activo despues de cerrar sesion")
	}

	respuesta = ejecutarPeticion(
		handler.Listar,
		http.MethodGet,
		"/usuarios",
		"",
		token,
	)

	if respuesta.Code != http.StatusUnauthorized {
		t.Error("Se permitio acceder con una sesion cerrada")
	}
}
