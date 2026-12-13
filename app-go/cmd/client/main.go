package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// leerTexto obtiene el texto ingresado por el usuario.
func leerTexto(lector *bufio.Reader) string {
	texto, err := lector.ReadString('\n')

	if err != nil && len(texto) == 0 {
		return ""
	}

	return strings.TrimSpace(texto)
}

// leerNumero convierte la entrada del usuario
// en un numero entero.
func leerNumero(lector *bufio.Reader) (int, error) {
	texto := leerTexto(lector)
	return strconv.Atoi(texto)
}

// mostrarMenu presenta las opciones principales.
func mostrarMenu(cliente *Cliente) {
	fmt.Println("\n================================")
	fmt.Println("       CONNECTA - CLIENTE GO")
	fmt.Println("================================")

	if cliente.usuarioID > 0 && cliente.token != "" {
		fmt.Printf(
			"Sesion activa - Usuario ID: %d\n",
			cliente.usuarioID,
		)
	} else {
		fmt.Println("Estado: Sin iniciar sesion")
	}

	fmt.Println("--------------------------------")
	fmt.Println("1. Registrar usuario")
	fmt.Println("2. Iniciar sesion")
	fmt.Println("3. Ver usuarios")
	fmt.Println("4. Abrir conversacion")
	fmt.Println("5. Consultar mensajes recibidos")
	fmt.Println("6. Ver historial")
	fmt.Println("7. Cerrar sesion")
	fmt.Println("0. Salir")
	fmt.Println("--------------------------------")
	fmt.Print("Seleccione una opcion: ")
}

func main() {
	servidor := strings.TrimSpace(
		os.Getenv("CONNECTA_SERVER"),
	)

	if servidor == "" {
		servidor = "https://localhost:8080"
	}

	if !strings.HasPrefix(servidor, "https://") {
		fmt.Println("Error: CONNECTA requiere una conexion HTTPS.")
		return
	}

	cliente, err := NuevoCliente(servidor)

	if err != nil {
		fmt.Println("Error al configurar el cliente:", err)
		return
	}

	fmt.Println("Servidor configurado:", cliente.servidor)

	lector := bufio.NewReader(os.Stdin)

	for {
		mostrarMenu(cliente)

		opcion, err := leerNumero(lector)

		if err != nil {
			fmt.Println("Error: ingrese un numero valido.")
			continue
		}

		switch opcion {

		case 1:
			fmt.Print("Ingrese el nombre del usuario: ")
			nombre := leerTexto(lector)

			if nombre == "" {
				fmt.Println(
					"Error: el nombre no puede estar vacio.",
				)
				continue
			}

			fmt.Print(
				"Ingrese una contraseña (minimo 12 caracteres): ",
			)

			password, err := leerPassword()

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			if len(password) < 12 {
				fmt.Println(
					"Error: la contraseña debe tener al menos 12 caracteres.",
				)
				continue
			}

			if err := cliente.RegistrarUsuario(
				nombre,
				password,
			); err != nil {
				fmt.Println("Error:", err)
			}

		case 2:
			if cliente.usuarioID > 0 && cliente.token != "" {
				fmt.Println(
					"Ya tiene una sesion activa. Cierre sesion primero.",
				)
				continue
			}

			fmt.Print("Ingrese su ID de usuario: ")
			id, err := leerNumero(lector)

			if err != nil || id <= 0 {
				fmt.Println(
					"Error: ingrese un ID numerico valido.",
				)
				continue
			}

			fmt.Print("Ingrese su contraseña: ")

			password, err := leerPassword()

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			if password == "" {
				fmt.Println(
					"Error: la contraseña es obligatoria.",
				)
				continue
			}

			if err := cliente.IniciarSesion(
				id,
				password,
			); err != nil {
				fmt.Println("Error:", err)
			}

		case 3:
			if err := cliente.ListarUsuarios(); err != nil {
				fmt.Println("Error:", err)
			}

		case 4:
			// Seleccionar un destinatario y abrir
			// su conversacion individual.
			if err := cliente.SeleccionarConversacion(
				lector,
			); err != nil {
				fmt.Println("Error:", err)
			}

		case 5:
			if cliente.usuarioID <= 0 || cliente.token == "" {
				fmt.Println(
					"Error: debe iniciar sesion para consultar mensajes.",
				)
				continue
			}

			if err := cliente.ConsultarMensajes(); err != nil {
				fmt.Println("Error:", err)
			}

		case 6:
			if cliente.usuarioID <= 0 || cliente.token == "" {
				fmt.Println(
					"Error: debe iniciar sesion para consultar el historial.",
				)
				continue
			}

			fmt.Print(
				"Ingrese el ID del usuario para consultar el historial: ",
			)

			otroUsuarioID, err := leerNumero(lector)

			if err != nil || otroUsuarioID <= 0 {
				fmt.Println(
					"Error: ingrese un ID numerico valido.",
				)
				continue
			}

			if otroUsuarioID == cliente.usuarioID {
				fmt.Println(
					"Error: debe seleccionar otro usuario.",
				)
				continue
			}

			if err := cliente.ConsultarHistorial(
				otroUsuarioID,
			); err != nil {
				fmt.Println("Error:", err)
			}

		case 7:
			if cliente.usuarioID <= 0 || cliente.token == "" {
				fmt.Println("No hay una sesion activa.")
				continue
			}

			if err := cliente.CerrarSesion(); err != nil {
				fmt.Println("Error:", err)
			}

		case 0:
			if cliente.usuarioID > 0 && cliente.token != "" {
				fmt.Println("Cerrando sesion activa...")

				if err := cliente.CerrarSesion(); err != nil {
					fmt.Println("Error al cerrar sesion:", err)
					fmt.Println(
						"No se pudo confirmar el cierre en el servidor.",
					)
					continue
				}
			}

			fmt.Println("Gracias por usar CONNECTA.")
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}
