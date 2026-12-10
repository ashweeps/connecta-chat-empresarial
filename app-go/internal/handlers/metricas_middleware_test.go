package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/models"
	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/services"
)

// Comprobar que el middleware registre
// una operacion exitosa.
func TestMiddlewareOperacionExitosa(t *testing.T) {
	servicio := services.NewMetricasService()
	middleware := NewMetricasMiddleware(servicio)

	controlador := middleware.Medir(
		models.OperacionMensaje,
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte("Mensaje enviado"))
		},
	)

	solicitud := httptest.NewRequest(
		http.MethodPost,
		"/mensajes/enviar",
		nil,
	)

	respuesta := httptest.NewRecorder()

	controlador(respuesta, solicitud)

	if respuesta.Code != http.StatusCreated {
		t.Error("El codigo HTTP fue modificado")
	}

	resumen := servicio.ObtenerResumen()

	if resumen.MensajesEnviados != 1 {
		t.Error("No se registro el mensaje enviado")
	}

	if resumen.OperacionesExitosas != 1 {
		t.Error("No se registro la operacion exitosa")
	}
}

// Comprobar el registro de una autenticacion fallida.
func TestMiddlewareAutenticacionFallida(t *testing.T) {
	servicio := services.NewMetricasService()
	middleware := NewMetricasMiddleware(servicio)

	controlador := middleware.Medir(
		models.OperacionLogin,
		func(w http.ResponseWriter, r *http.Request) {
			http.Error(
				w,
				"Credenciales incorrectas",
				http.StatusUnauthorized,
			)
		},
	)

	solicitud := httptest.NewRequest(
		http.MethodPost,
		"/usuarios/iniciar-sesion",
		nil,
	)

	respuesta := httptest.NewRecorder()

	controlador(respuesta, solicitud)

	if respuesta.Code != http.StatusUnauthorized {
		t.Error("Se esperaba el codigo HTTP 401")
	}

	resumen := servicio.ObtenerResumen()

	if resumen.AutenticacionesFallidas != 1 {
		t.Error("No se registro la autenticacion fallida")
	}
}

// Comprobar que se capture el codigo HTTP 200
// cuando el controlador no lo especifica.
func TestMiddlewareRespuestaImplicita(t *testing.T) {
	servicio := services.NewMetricasService()
	middleware := NewMetricasMiddleware(servicio)

	controlador := middleware.Medir(
		models.OperacionUsuarios,
		func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Lista de usuarios"))
		},
	)

	solicitud := httptest.NewRequest(
		http.MethodGet,
		"/usuarios",
		nil,
	)

	respuesta := httptest.NewRecorder()

	controlador(respuesta, solicitud)

	registros := servicio.ListarMetricas()

	if len(registros) != 1 {
		t.Fatal("Se esperaba una metrica")
	}

	if registros[0].CodigoHTTP != http.StatusOK {
		t.Error("Se esperaba el codigo HTTP 200")
	}

	if !registros[0].Exitosa {
		t.Error("La operacion deberia ser exitosa")
	}
}

// Comprobar que se conserve el contenido
// original de la respuesta HTTP.
func TestMiddlewareConservarRespuesta(t *testing.T) {
	servicio := services.NewMetricasService()
	middleware := NewMetricasMiddleware(servicio)

	controlador := middleware.Medir(
		models.OperacionHistoria,
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			w.Write([]byte(`{"mensaje":"prueba"}`))
		},
	)

	solicitud := httptest.NewRequest(
		http.MethodGet,
		"/mensajes/historial",
		nil,
	)

	respuesta := httptest.NewRecorder()

	controlador(respuesta, solicitud)

	if respuesta.Body.String() != `{"mensaje":"prueba"}` {
		t.Error("El contenido de la respuesta fue alterado")
	}

	if respuesta.Header().Get("Content-Type") != "application/json" {
		t.Error("Las cabeceras HTTP fueron alteradas")
	}
}

// Comprobar que se registre el tiempo de respuesta.
func TestMiddlewareRegistrarDuracion(t *testing.T) {
	servicio := services.NewMetricasService()
	middleware := NewMetricasMiddleware(servicio)

	controlador := middleware.Medir(
		models.OperacionUsuarios,
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	)

	solicitud := httptest.NewRequest(
		http.MethodGet,
		"/usuarios",
		nil,
	)

	respuesta := httptest.NewRecorder()

	controlador(respuesta, solicitud)

	registros := servicio.ListarMetricas()

	if len(registros) != 1 {
		t.Fatal("No se registro la metrica")
	}

	if registros[0].DuracionMs < 0 {
		t.Error("La duracion no puede ser negativa")
	}

	if registros[0].Fecha.IsZero() {
		t.Error("La fecha de la operacion no fue registrada")
	}
}

// Comprobar que se conserve el primer codigo HTTP.
func TestRespuestaMedidaCodigoDuplicado(t *testing.T) {
	respuesta := httptest.NewRecorder()

	medida := &RespuestaMedida{
		ResponseWriter: respuesta,
		codigoHTTP:     http.StatusOK,
	}

	medida.WriteHeader(http.StatusCreated)
	medida.WriteHeader(http.StatusBadRequest)

	if medida.codigoHTTP != http.StatusCreated {
		t.Error("Se modifico el codigo HTTP original")
	}

	if respuesta.Code != http.StatusCreated {
		t.Error("La respuesta HTTP fue modificada")
	}
}

// Comprobar el registro de varias solicitudes.
func TestMiddlewareMultiplesOperaciones(t *testing.T) {
	servicio := services.NewMetricasService()
	middleware := NewMetricasMiddleware(servicio)

	controlador := middleware.Medir(
		models.OperacionMensaje,
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
		},
	)

	for i := 0; i < 5; i++ {
		solicitud := httptest.NewRequest(
			http.MethodPost,
			"/mensajes/enviar",
			nil,
		)

		respuesta := httptest.NewRecorder()

		controlador(respuesta, solicitud)
	}

	resumen := servicio.ObtenerResumen()

	if resumen.TotalOperaciones != 5 {
		t.Error("Se esperaban cinco operaciones")
	}

	if resumen.MensajesEnviados != 5 {
		t.Error("Se esperaban cinco mensajes enviados")
	}
}
