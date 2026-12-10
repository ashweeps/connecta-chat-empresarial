package main

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"
)

// leerPassword permite ingresar una contraseña
// sin mostrar sus caracteres en la terminal.
func leerPassword() (string, error) {
	descriptor := int(os.Stdin.Fd())

	if !term.IsTerminal(descriptor) {
		return "", errors.New(
			"se requiere una terminal interactiva",
		)
	}

	password, err := term.ReadPassword(descriptor)

	fmt.Println()

	if err != nil {
		return "", fmt.Errorf(
			"error al leer la contraseña: %w", err,
		)
	}

	if len(password) == 0 {
		return "", errors.New(
			"la contraseña no puede estar vacia",
		)
	}

	return string(password), nil
}
