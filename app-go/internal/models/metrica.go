package models

import (
	"errors"
	"time"
)

// Operaciones que se pueden registrar en CONNECTA.
const (
	OperacionRegistro = "registro_usuario"
	OperacionLogin    = "inicio_sesion"
	OperacionLogout   = "cierre_sesion"
	OperacionMensaje  = "envio_mensaje"
	OperacionUsuarios = "consulta_usuarios"
	OperacionRecibir  = "recepcion_mensajes"
	OperacionHistoria = "consulta_historial"
)

// Metrica representa el resultado y el tiempo
// de respuesta de una operacion del sistema.
type Metrica struct {
	operacion  string
	fecha      time.Time
	exitosa    bool
	duracionMs float64
	codigoHTTP int
}

// NewMetrica crea y valida una metrica.
func NewMetrica(
	operacion string,
	codigoHTTP int,
	duracion time.Duration,
) (*Metrica, error) {

	switch operacion {
	case OperacionRegistro,
		OperacionLogin,
		OperacionLogout,
		OperacionMensaje,
		OperacionUsuarios,
		OperacionRecibir,
		OperacionHistoria:
	default:
		return nil, errors.New("operacion no valida")
	}

	if codigoHTTP < 100 || codigoHTTP > 599 {
		return nil, errors.New("codigo HTTP no valido")
	}

	if duracion < 0 {
		return nil, errors.New("duracion no valida")
	}

	return &Metrica{
		operacion:  operacion,
		fecha:      time.Now().UTC(),
		exitosa:    codigoHTTP >= 200 && codigoHTTP < 300,
		duracionMs: float64(duracion) / float64(time.Millisecond),
		codigoHTTP: codigoHTTP,
	}, nil
}

// ObtenerOperacion devuelve la operacion registrada.
func (m *Metrica) ObtenerOperacion() string {
	return m.operacion
}

// ObtenerFecha devuelve la fecha del evento.
func (m *Metrica) ObtenerFecha() time.Time {
	return m.fecha
}

// EsExitosa indica si la operacion fue satisfactoria.
func (m *Metrica) EsExitosa() bool {
	return m.exitosa
}

// ObtenerDuracion devuelve el tiempo en milisegundos.
func (m *Metrica) ObtenerDuracion() float64 {
	return m.duracionMs
}

// ObtenerCodigoHTTP devuelve el estado de la respuesta.
func (m *Metrica) ObtenerCodigoHTTP() int {
	return m.codigoHTTP
}

// RegistroMetrica representa los datos serializables
// que se almacenaran en el archivo JSON.
type RegistroMetrica struct {
	Operacion  string    `json:"operacion"`
	Fecha      time.Time `json:"fecha"`
	Exitosa    bool      `json:"exitosa"`
	DuracionMs float64   `json:"duracion_ms"`
	CodigoHTTP int       `json:"codigo_http"`
}

// ObtenerRegistro convierte la metrica en un
// registro preparado para su almacenamiento.
func (m *Metrica) ObtenerRegistro() RegistroMetrica {
	return RegistroMetrica{
		Operacion:  m.operacion,
		Fecha:      m.fecha,
		Exitosa:    m.exitosa,
		DuracionMs: m.duracionMs,
		CodigoHTTP: m.codigoHTTP,
	}
}
