package main

import (
	"bufio"
	"errors"
	"fmt"
)

// Conversacion representa una conversacion individual
// entre el usuario autenticado y otro usuario.
type Conversacion struct {
	cliente        *Cliente
	destinatarioID int
	remitenteID    int
}

// NuevaConversacion crea una conversacion
// utilizando una sesion autenticada.
func NuevaConversacion(
	cliente *Cliente,
	destinatarioID int,
) (*Conversacion, error) {

	if cliente == nil {
		return nil, errors.New("el cliente no es valido")
	}

	if cliente.usuarioID <= 0 || cliente.token == "" {
		return nil, errors.New("debe iniciar sesion primero")
	}

	if destinatarioID <= 0 {
		return nil, errors.New("el destinatario no es valido")
	}

	if destinatarioID == cliente.usuarioID {
		return nil, errors.New("debe seleccionar otro usuario")
	}

	return &Conversacion{
		cliente:        cliente,
		destinatarioID: destinatarioID,
		remitenteID:    cliente.usuarioID,
	}, nil
}

// ObtenerDestinatario devuelve el ID del destinatario.
func (c *Conversacion) ObtenerDestinatario() int {
	return c.destinatarioID
}

// validarSesion comprueba que la conversacion
// pertenece al usuario autenticado actualmente.
func (c *Conversacion) validarSesion() error {
	if c.cliente.token == "" ||
		c.cliente.usuarioID != c.remitenteID {
		return errors.New("la sesion de la conversacion no es valida")
	}

	return nil
}

// MostrarHistorial consulta los mensajes
// almacenados de la conversacion.
func (c *Conversacion) MostrarHistorial() error {
	if err := c.validarSesion(); err != nil {
		return err
	}

	return c.cliente.ConsultarHistorial(c.destinatarioID)
}

// Enviar permite enviar un mensaje al destinatario
// seleccionado sin volver a ingresar su ID.
func (c *Conversacion) Enviar(contenido string) error {
	if err := c.validarSesion(); err != nil {
		return err
	}

	return c.cliente.EnviarMensaje(
		c.destinatarioID,
		contenido,
	)
}

// Ejecutar muestra el menu de la conversacion
// y permite continuar intercambiando mensajes.
func (c *Conversacion) Ejecutar(lector *bufio.Reader) error {

	// Comprobar que el historial sea accesible
	// antes de abrir el menu.
	if err := c.MostrarHistorial(); err != nil {
		return err
	}

	for {
		// Verificar que la sesion local continue activa.
		if err := c.validarSesion(); err != nil {
			return errors.New(
				"sesion invalida o expirada. Inicie sesion nuevamente",
			)
		}

		fmt.Println("\n================================")
		fmt.Println("      CONNECTA - CONVERSACION")
		fmt.Println("================================")

		fmt.Printf(
			"Conversacion con usuario ID: %d\n",
			c.destinatarioID,
		)

		fmt.Println("1. Enviar mensaje")
		fmt.Println("2. Actualizar historial")
		fmt.Println("0. Volver al menu principal")
		fmt.Print("Seleccione una opcion: ")

		opcion, err := leerNumero(lector)

		if err != nil {
			fmt.Println("Error: ingrese un numero valido.")
			continue
		}

		switch opcion {

		case 1:
			fmt.Print("Escriba su mensaje: ")
			contenido := leerTexto(lector)

			if err := c.Enviar(contenido); err != nil {

				if c.validarSesion() != nil {
					return err
				}

				fmt.Println("Error:", err)
				continue
			}

			if err := c.MostrarHistorial(); err != nil {

				if c.validarSesion() != nil {
					return err
				}

				fmt.Println("Error al actualizar historial:", err)
			}

		case 2:
			if err := c.MostrarHistorial(); err != nil {

				if c.validarSesion() != nil {
					return err
				}

				fmt.Println("Error:", err)
			}

		case 0:
			return nil

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// SeleccionarConversacion permite elegir un usuario
// registrado y abrir su conversacion.
func (c *Cliente) SeleccionarConversacion(
	lector *bufio.Reader,
) error {

	if c.usuarioID <= 0 || c.token == "" {
		return errors.New("debe iniciar sesion primero")
	}

	destinatarios, err := c.ObtenerDestinatarios()

	if err != nil {
		return err
	}

	if len(destinatarios) == 0 {
		fmt.Println("No hay otros usuarios registrados.")
		return nil
	}

	fmt.Println("\n--- SELECCIONAR CONVERSACION ---")

	for _, usuario := range destinatarios {
		fmt.Printf(
			"ID: %d | Nombre: %s\n",
			usuario.ID,
			usuario.Nombre,
		)
	}

	fmt.Println("0. Volver al menu principal")
	fmt.Print("Seleccione el ID del destinatario: ")

	id, err := leerNumero(lector)

	if err != nil {
		return errors.New("debe ingresar un ID numerico valido")
	}

	if id == 0 {
		return nil
	}

	for _, usuario := range destinatarios {
		if usuario.ID == id {

			conversacion, err := NuevaConversacion(c, id)

			if err != nil {
				return err
			}

			fmt.Printf(
				"\nAbriendo conversacion con %s...\n",
				usuario.Nombre,
			)

			return conversacion.Ejecutar(lector)
		}
	}

	return errors.New("el destinatario seleccionado no existe")
}
