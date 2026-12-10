package services

import (
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/models"
)

// Comprobar que el servicio registre correctamente
// una operacion exitosa.
func TestRegistrarMetrica(t *testing.T) {
	servicio := NewMetricasService()

	err := servicio.RegistrarOperacion(
		models.OperacionMensaje,
		http.StatusCreated,
		50*time.Millisecond,
	)

	if err != nil {
		t.Fatal(err)
	}

	registros := servicio.ListarMetricas()

	if len(registros) != 1 {
		t.Fatal("Se esperaba una metrica registrada")
	}

	registro := registros[0]

	if registro.Operacion != models.OperacionMensaje {
		t.Error("La operacion registrada es incorrecta")
	}

	if !registro.Exitosa {
		t.Error("La operacion deberia ser exitosa")
	}

	if registro.DuracionMs != 50 {
		t.Error("La duracion registrada es incorrecta")
	}

	if registro.CodigoHTTP != http.StatusCreated {
		t.Error("El codigo HTTP es incorrecto")
	}

	if registro.Fecha.IsZero() {
		t.Error("La fecha no puede estar vacia")
	}
}

// Comprobar el registro de autenticaciones fallidas.
func TestMetricaAutenticacionFallida(t *testing.T) {
	servicio := NewMetricasService()

	err := servicio.RegistrarOperacion(
		models.OperacionLogin,
		http.StatusUnauthorized,
		100*time.Millisecond,
	)

	if err != nil {
		t.Fatal(err)
	}

	resumen := servicio.ObtenerResumen()

	if resumen.AutenticacionesFallidas != 1 {
		t.Error("No se registro la autenticacion fallida")
	}

	if resumen.OperacionesFallidas != 1 {
		t.Error("No se contabilizo la operacion fallida")
	}

	if resumen.SesionesIniciadas != 0 {
		t.Error("No deberia existir una sesion iniciada")
	}
}

// Comprobar que se rechacen operaciones desconocidas.
func TestMetricaOperacionInvalida(t *testing.T) {
	servicio := NewMetricasService()

	err := servicio.RegistrarOperacion(
		"operacion_desconocida",
		http.StatusOK,
		time.Millisecond,
	)

	if err == nil {
		t.Error("Se permitio registrar una operacion invalida")
	}

	if len(servicio.ListarMetricas()) != 0 {
		t.Error("No deberian existir registros")
	}
}

// Comprobar que se rechacen duraciones negativas.
func TestMetricaDuracionNegativa(t *testing.T) {
	servicio := NewMetricasService()

	err := servicio.RegistrarOperacion(
		models.OperacionMensaje,
		http.StatusCreated,
		-time.Millisecond,
	)

	if err == nil {
		t.Error("Se permitio una duracion negativa")
	}
}

// Comprobar que se rechacen codigos HTTP invalidos.
func TestMetricaCodigoHTTPInvalido(t *testing.T) {
	servicio := NewMetricasService()

	err := servicio.RegistrarOperacion(
		models.OperacionLogin,
		999,
		time.Millisecond,
	)

	if err == nil {
		t.Error("Se permitio un codigo HTTP invalido")
	}
}

// Comprobar el resumen cuando no existen metricas.
func TestResumenMetricasVacio(t *testing.T) {
	servicio := NewMetricasService()

	resumen := servicio.ObtenerResumen()

	if resumen.TotalOperaciones != 0 {
		t.Error("No deberian existir operaciones")
	}

	if resumen.TiempoPromedioMs != 0 {
		t.Error("El tiempo promedio deberia ser cero")
	}
}

// Comprobar los calculos estadisticos del servicio.
func TestResumenMetricas(t *testing.T) {
	servicio := NewMetricasService()

	operaciones := []struct {
		operacion string
		codigo    int
		duracion  time.Duration
	}{
		{models.OperacionRegistro, 201, 100 * time.Millisecond},
		{models.OperacionLogin, 200, 200 * time.Millisecond},
		{models.OperacionLogin, 401, 150 * time.Millisecond},
		{models.OperacionMensaje, 201, 50 * time.Millisecond},
		{models.OperacionLogout, 200, 20 * time.Millisecond},
	}

	for _, operacion := range operaciones {
		err := servicio.RegistrarOperacion(
			operacion.operacion,
			operacion.codigo,
			operacion.duracion,
		)

		if err != nil {
			t.Fatal(err)
		}
	}

	resumen := servicio.ObtenerResumen()

	if resumen.TotalOperaciones != 5 {
		t.Error("Se esperaban 5 operaciones")
	}

	if resumen.OperacionesExitosas != 4 {
		t.Error("Se esperaban 4 operaciones exitosas")
	}

	if resumen.OperacionesFallidas != 1 {
		t.Error("Se esperaba 1 operacion fallida")
	}

	if resumen.UsuariosRegistrados != 1 {
		t.Error("Se esperaba 1 usuario registrado")
	}

	if resumen.SesionesIniciadas != 1 {
		t.Error("Se esperaba 1 sesion iniciada")
	}

	if resumen.AutenticacionesFallidas != 1 {
		t.Error("Se esperaba 1 autenticacion fallida")
	}

	if resumen.MensajesEnviados != 1 {
		t.Error("Se esperaba 1 mensaje enviado")
	}

	if resumen.SesionesCerradas != 1 {
		t.Error("Se esperaba 1 sesion cerrada")
	}

	if math.Abs(resumen.TiempoPromedioMs-104) > 0.001 {
		t.Errorf(
			"Tiempo promedio incorrecto: %f",
			resumen.TiempoPromedioMs,
		)
	}
}

// Comprobar que las metricas se recuperen
// al crear nuevamente el servicio.
func TestPersistenciaMetricas(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "metricas.json")

	servicio, err := NewMetricasServiceConArchivo(ruta)

	if err != nil {
		t.Fatal(err)
	}

	err = servicio.RegistrarOperacion(
		models.OperacionMensaje,
		http.StatusCreated,
		25*time.Millisecond,
	)

	if err != nil {
		t.Fatal(err)
	}

	servicioRecuperado, err := NewMetricasServiceConArchivo(ruta)

	if err != nil {
		t.Fatal(err)
	}

	resumen := servicioRecuperado.ObtenerResumen()

	if resumen.MensajesEnviados != 1 {
		t.Error("No se recuperaron las metricas almacenadas")
	}
}

// Comprobar que los datos internos no puedan
// modificarse desde una lista externa.
func TestEncapsulamientoMetricas(t *testing.T) {
	servicio := NewMetricasService()

	err := servicio.RegistrarOperacion(
		models.OperacionMensaje,
		http.StatusCreated,
		time.Millisecond,
	)

	if err != nil {
		t.Fatal(err)
	}

	registros := servicio.ListarMetricas()
	registros[0].Operacion = "modificada"

	originales := servicio.ListarMetricas()

	if originales[0].Operacion != models.OperacionMensaje {
		t.Error("Se modificaron los registros internos")
	}
}

// Comprobar el registro concurrente de operaciones.
func TestMetricasConcurrentes(t *testing.T) {
	servicio := NewMetricasService()

	var grupo sync.WaitGroup

	for i := 0; i < 50; i++ {
		grupo.Add(1)

		go func() {
			defer grupo.Done()

			err := servicio.RegistrarOperacion(
				models.OperacionMensaje,
				http.StatusCreated,
				time.Millisecond,
			)

			if err != nil {
				t.Error(err)
			}
		}()
	}

	grupo.Wait()

	resumen := servicio.ObtenerResumen()

	if resumen.MensajesEnviados != 50 {
		t.Errorf(
			"Se esperaban 50 mensajes, se registraron %d",
			resumen.MensajesEnviados,
		)
	}
}

// Comprobar el manejo de archivos JSON invalidos.
func TestMetricasArchivoInvalido(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "metricas.json")

	err := os.WriteFile(
		ruta,
		[]byte("JSON invalido"),
		0600,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = NewMetricasServiceConArchivo(ruta)

	if err == nil {
		t.Error("No se detecto el archivo JSON invalido")
	}
}
