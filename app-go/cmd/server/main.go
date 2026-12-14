package main

import (
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/handlers"
	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/models"
	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/services"
)

// Colores para personalizar la terminal.
const (
	azul     = "\033[36m"
	verde    = "\033[32m"
	amarillo = "\033[33m"
	rojo     = "\033[31m"
	blanco   = "\033[0m"
)

// EstadoServidor guarda la informacion del servidor.
type EstadoServidor struct {
	Estado    string `json:"estado"`
	Sistema   string `json:"sistema"`
	Mensaje   string `json:"mensaje"`
	Protocolo string `json:"protocolo"`
	IP        string `json:"ip"`
	Puerto    string `json:"puerto"`
	Inicio    string `json:"inicio"`
}

// Mostrar la bienvenida del servidor.
func mostrarBienvenida(ip string, puerto string) {

	fmt.Println(azul)
	fmt.Println("=======================================")
	fmt.Println("           C O N N E C T A")
	fmt.Println("           CHAT EMPRESARIAL")
	fmt.Println("=======================================")
	fmt.Print(blanco)

	fmt.Println(verde + "[OK] Servidor iniciado correctamente" + blanco)
	fmt.Println("[INFO] Direccion IP:", ip)
	fmt.Println("[INFO] Puerto:", puerto)
	fmt.Println("[INFO] Protocolo: HTTPS")
	fmt.Println("[INFO] Estado: ACTIVO")
	fmt.Println("[INFO] Inicio:", time.Now().Format("02/01/2006 - 15:04:05"))

	fmt.Println(verde + "[OK] Modulo de metricas habilitado" + blanco)
	fmt.Println("[INFO] Archivo: data/metricas.json")

	fmt.Println(verde + "[OK] Interfaz grafica habilitada" + blanco)
	fmt.Printf("[INFO] Interfaz web: https://%s:%s/web/index.html\n", ip, puerto)

	fmt.Println(azul + "---------------------------------------" + blanco)
	fmt.Println(amarillo + "[ESPERANDO] Conexiones de usuarios..." + blanco)
}

// Verificar que el servidor esta funcionando.
func verificarServidor(estado EstadoServidor) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(
				w,
				"Metodo no permitido",
				http.StatusMethodNotAllowed,
			)
			return
		}

		fmt.Println(
			verde + "[INFO] Estado del servidor consultado" + blanco,
		)

		w.Header().Set(
			"Content-Type",
			"application/json; charset=utf-8",
		)

		w.Header().Set("Cache-Control", "no-store")

		if err := json.NewEncoder(w).Encode(estado); err != nil {

			log.Println(
				rojo+"[ERROR] No se pudo enviar la respuesta:"+blanco,
				err,
			)
		}
	}
}

// Registrar las rutas de la interfaz grafica.
func registrarInterfazWeb(mux *http.ServeMux) {

	// Unicamente se permite acceder a los archivos publicos
	// necesarios para la interfaz grafica.

	archivosPublicos := map[string]string{
		"/web/index.html":     "web/index.html",
		"/web/chat.html":      "web/chat.html",
		"/web/css/styles.css": "web/css/styles.css",
		"/web/js/auth.js":     "web/js/auth.js",
		"/web/js/chat.js":     "web/js/chat.js",
	}

	mux.HandleFunc("/web/", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet &&
			r.Method != http.MethodHead {

			w.Header().Set("Allow", "GET, HEAD")

			http.Error(
				w,
				"Metodo no permitido",
				http.StatusMethodNotAllowed,
			)

			return
		}

		if r.URL.Path == "/web/" {

			http.Redirect(
				w,
				r,
				"/web/index.html",
				http.StatusFound,
			)

			return
		}

		archivo, permitido := archivosPublicos[r.URL.Path]

		if !permitido {

			http.NotFound(w, r)

			return
		}

		w.Header().Set(
			"Cache-Control",
			"no-store",
		)

		contenido, err := os.Open(archivo)

		if err != nil {
			http.NotFound(w, r)
			return
		}

		defer contenido.Close()

		informacion, err := contenido.Stat()

		if err != nil {
			http.Error(
				w,
				"No se pudo cargar el archivo",
				http.StatusInternalServerError,
			)
			return
		}

		http.ServeContent(
			w,
			r,
			informacion.Name(),
			informacion.ModTime(),
			contenido,
		)
	})

	// Redireccionar la ruta principal a la pantalla de acceso.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		if r.URL.Path != "/" {

			http.NotFound(w, r)

			return
		}

		if r.Method != http.MethodGet &&
			r.Method != http.MethodHead {

			w.Header().Set("Allow", "GET, HEAD")

			http.Error(
				w,
				"Metodo no permitido",
				http.StatusMethodNotAllowed,
			)

			return
		}

		http.Redirect(
			w,
			r,
			"/web/index.html",
			http.StatusFound,
		)
	})
}

// Aplicar encabezados de seguridad a las respuestas HTTP.
func encabezadosSeguridad(siguiente http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set(
			"X-Content-Type-Options",
			"nosniff",
		)

		w.Header().Set(
			"X-Frame-Options",
			"DENY",
		)

		w.Header().Set(
			"Referrer-Policy",
			"no-referrer",
		)

		w.Header().Set(
			"Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self'; "+
				"style-src 'self'; "+
				"img-src 'self'; "+
				"connect-src 'self'; "+
				"object-src 'none'; "+
				"frame-ancestors 'none'; "+
				"base-uri 'none'; "+
				"form-action 'self'",
		)

		siguiente.ServeHTTP(w, r)
	})
}

func main() {

	ip := flag.String(
		"ip",
		"127.0.0.1",
		"IP del servidor",
	)

	puerto := flag.String(
		"puerto",
		"8080",
		"Puerto del servidor",
	)

	certificado := flag.String(
		"cert",
		"certs/server.crt",
		"Ruta del certificado TLS",
	)

	clave := flag.String(
		"key",
		"certs/server.key",
		"Ruta de la clave privada TLS",
	)

	flag.Parse()

	// Datos del estado del servidor.
	estado := EstadoServidor{
		Estado:    "activo",
		Sistema:   "CONNECTA Chat Empresarial",
		Mensaje:   "Servidor funcionando correctamente",
		Protocolo: "HTTPS",
		IP:        *ip,
		Puerto:    *puerto,
		Inicio:    time.Now().Format("02/01/2006 - 15:04:05"),
	}

	// Servicio de usuarios con almacenamiento JSON.
	usuarioService, err := services.NewUsuarioServiceConArchivo(
		"data/usuarios.json",
	)

	if err != nil {

		log.Fatalf(
			"Error al recuperar usuarios: %v",
			err,
		)
	}

	// Crear el controlador de usuarios.
	usuarioHandler := handlers.NewUsuarioHandler(
		usuarioService,
	)

	// Servicio de mensajeria con almacenamiento JSON.
	chatService, err := services.NewChatServiceConArchivo(
		usuarioService,
		"data/mensajes.json",
	)

	if err != nil {

		log.Fatalf(
			"Error al recuperar mensajes: %v",
			err,
		)
	}

	// Crear el controlador de mensajeria.
	chatHandler := handlers.NewChatHandler(
		chatService,
		usuarioService,
	)

	// Servicio de metricas con almacenamiento persistente.
	metricasService, err := services.NewMetricasServiceConArchivo(
		"data/metricas.json",
	)

	if err != nil {

		log.Fatalf(
			"Error al recuperar metricas: %v",
			err,
		)
	}

	// Crear el middleware de metricas.
	metricasMiddleware := handlers.NewMetricasMiddleware(
		metricasService,
	)

	// Configurar las rutas HTTP.
	mux := http.NewServeMux()

	// Ruta para comprobar el estado del servidor.
	mux.HandleFunc(
		"/salud",
		verificarServidor(estado),
	)

	// Rutas de usuarios.
	mux.HandleFunc(
		"/usuarios/registrar",
		metricasMiddleware.Medir(
			models.OperacionRegistro,
			usuarioHandler.Registrar,
		),
	)

	mux.HandleFunc(
		"/usuarios",
		metricasMiddleware.Medir(
			models.OperacionUsuarios,
			usuarioHandler.Listar,
		),
	)

	mux.HandleFunc(
		"/usuarios/buscar",
		metricasMiddleware.Medir(
			models.OperacionUsuarios,
			usuarioHandler.Buscar,
		),
	)

	// Rutas de sesiones.
	mux.HandleFunc(
		"/usuarios/iniciar-sesion",
		metricasMiddleware.Medir(
			models.OperacionLogin,
			usuarioHandler.IniciarSesion,
		),
	)

	mux.HandleFunc(
		"/usuarios/cerrar-sesion",
		metricasMiddleware.Medir(
			models.OperacionLogout,
			usuarioHandler.CerrarSesion,
		),
	)

	// Rutas de mensajeria.
	mux.HandleFunc(
		"/mensajes/enviar",
		metricasMiddleware.Medir(
			models.OperacionMensaje,
			chatHandler.Enviar,
		),
	)

	mux.HandleFunc(
		"/mensajes/recibir",
		metricasMiddleware.Medir(
			models.OperacionRecibir,
			chatHandler.Recibir,
		),
	)

	mux.HandleFunc(
		"/mensajes/historial",
		metricasMiddleware.Medir(
			models.OperacionHistoria,
			chatHandler.Historial,
		),
	)

	// Registrar la interfaz grafica.
	registrarInterfazWeb(mux)

	// Iniciar servidor.
	direccion := *ip + ":" + *puerto

	mostrarBienvenida(*ip, *puerto)

	servidor := &http.Server{

		Addr:              direccion,
		Handler:           encabezadosSeguridad(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 * 1024,

		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	if err := servidor.ListenAndServeTLS(
		*certificado,
		*clave,
	); err != nil {

		log.Fatalf(
			"[ERROR] No se pudo iniciar el servidor HTTPS: %v",
			err,
		)
	}
}
