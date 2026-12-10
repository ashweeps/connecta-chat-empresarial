package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/services"
)

// RespuestaMedida permite conocer el codigo HTTP
// devuelto por un controlador.
type RespuestaMedida struct {
	http.ResponseWriter
	codigoHTTP int
	enviada    bool
}

// WriteHeader captura el codigo de respuesta.
func (r *RespuestaMedida) WriteHeader(codigo int) {
	if r.enviada {
		return
	}

	r.codigoHTTP = codigo
	r.enviada = true

	r.ResponseWriter.WriteHeader(codigo)
}

// Write captura las respuestas que utilizan
// implicitamente el codigo HTTP 200.
func (r *RespuestaMedida) Write(datos []byte) (int, error) {
	if !r.enviada {
		r.WriteHeader(http.StatusOK)
	}

	return r.ResponseWriter.Write(datos)
}

// MetricasMiddleware administra la medicion
// de las solicitudes HTTP.
type MetricasMiddleware struct {
	servicio *services.MetricasService
}

// NewMetricasMiddleware crea el middleware.
func NewMetricasMiddleware(
	servicio *services.MetricasService,
) *MetricasMiddleware {

	return &MetricasMiddleware{
		servicio: servicio,
	}
}

// Medir ejecuta un controlador y registra
// el resultado y la duracion de la operacion.
func (m *MetricasMiddleware) Medir(
	operacion string,
	siguiente http.HandlerFunc,
) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		inicio := time.Now()

		respuesta := &RespuestaMedida{
			ResponseWriter: w,
			codigoHTTP:     http.StatusOK,
		}

		// Ejecutar el controlador original.
		siguiente(respuesta, r)

		// Calcular la duracion de la operacion.
		duracion := time.Since(inicio)

		// Registrar el resultado.
		err := m.servicio.RegistrarOperacion(
			operacion,
			respuesta.codigoHTTP,
			duracion,
		)

		if err != nil {
			log.Printf(
				"[ERROR] No se pudo registrar metrica %s: %v",
				operacion,
				err,
			)
		}
	}
}

// Comprueba que RespuestaMedida implemente
// la interfaz ResponseWriter de Go.
var _ http.ResponseWriter = (*RespuestaMedida)(nil)
