package services

import (
	"fmt"
	"sync"
	"time"

	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/models"
	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/storage"
)

// MetricasService administra las metricas
// generadas por las operaciones de CONNECTA.
type MetricasService struct {
	registros []models.RegistroMetrica
	archivo   *storage.ArchivoJSON
	mu        sync.Mutex
}

// NewMetricasService crea un servicio de metricas
// que funciona en memoria.
func NewMetricasService() *MetricasService {
	return &MetricasService{
		registros: make([]models.RegistroMetrica, 0),
	}
}

// NewMetricasServiceConArchivo crea el servicio
// y recupera las metricas almacenadas anteriormente.
func NewMetricasServiceConArchivo(
	ruta string,
) (*MetricasService, error) {

	servicio := NewMetricasService()

	servicio.archivo = storage.NuevoArchivoJSON(ruta)

	if err := servicio.archivo.Cargar(
		&servicio.registros,
	); err != nil {
		return nil, fmt.Errorf(
			"error al cargar metricas: %w", err,
		)
	}

	return servicio, nil
}

// RegistrarOperacion crea y almacena una metrica
// correspondiente a una operacion del sistema.
func (s *MetricasService) RegistrarOperacion(
	operacion string,
	codigoHTTP int,
	duracion time.Duration,
) error {

	metrica, err := models.NewMetrica(
		operacion,
		codigoHTTP,
		duracion,
	)

	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.registros = append(
		s.registros,
		metrica.ObtenerRegistro(),
	)

	// Guardar las metricas si existe un archivo configurado.
	if s.archivo != nil {

		if err := s.archivo.Guardar(
			s.registros,
		); err != nil {

			// Revertir el registro si falla el almacenamiento.
			s.registros = s.registros[:len(s.registros)-1]

			return fmt.Errorf(
				"error al guardar metrica: %w", err,
			)
		}
	}

	return nil
}

// ListarMetricas devuelve una copia de los registros
// para proteger los datos internos del servicio.
func (s *MetricasService) ListarMetricas() []models.RegistroMetrica {
	s.mu.Lock()
	defer s.mu.Unlock()

	registros := make(
		[]models.RegistroMetrica,
		len(s.registros),
	)

	copy(registros, s.registros)

	return registros
}

// ResumenMetricas contiene los resultados
// acumulados de las operaciones registradas.
type ResumenMetricas struct {
	TotalOperaciones        int     `json:"total_operaciones"`
	OperacionesExitosas     int     `json:"operaciones_exitosas"`
	OperacionesFallidas     int     `json:"operaciones_fallidas"`
	UsuariosRegistrados     int     `json:"usuarios_registrados"`
	SesionesIniciadas       int     `json:"sesiones_iniciadas"`
	AutenticacionesFallidas int     `json:"autenticaciones_fallidas"`
	SesionesCerradas        int     `json:"sesiones_cerradas"`
	MensajesEnviados        int     `json:"mensajes_enviados"`
	TiempoPromedioMs        float64 `json:"tiempo_promedio_ms"`
}

// ObtenerResumen calcula las estadisticas basicas
// utilizando las metricas almacenadas.
func (s *MetricasService) ObtenerResumen() ResumenMetricas {

	registros := s.ListarMetricas()

	resumen := ResumenMetricas{
		TotalOperaciones: len(registros),
	}

	var tiempoTotal float64

	for _, registro := range registros {

		tiempoTotal += registro.DuracionMs

		if registro.Exitosa {
			resumen.OperacionesExitosas++
		} else {
			resumen.OperacionesFallidas++
		}

		switch registro.Operacion {

		case models.OperacionRegistro:
			if registro.Exitosa {
				resumen.UsuariosRegistrados++
			}

		case models.OperacionLogin:
			if registro.Exitosa {
				resumen.SesionesIniciadas++
			} else if registro.CodigoHTTP == 401 {
				resumen.AutenticacionesFallidas++
			}

		case models.OperacionLogout:
			if registro.Exitosa {
				resumen.SesionesCerradas++
			}

		case models.OperacionMensaje:
			if registro.Exitosa {
				resumen.MensajesEnviados++
			}
		}
	}

	if resumen.TotalOperaciones > 0 {
		resumen.TiempoPromedioMs =
			tiempoTotal / float64(resumen.TotalOperaciones)
	}

	return resumen
}
