package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"sync"

	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/models"
	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/storage"
)

// UsuarioService administra los usuarios de CONNECTA.
type UsuarioService struct {
	usuarios     map[int]*models.Usuario
	siguiente    int
	mu           sync.Mutex
	archivo      *storage.ArchivoJSON
	autenticador Autenticador

	// Tokens de las sesiones autenticadas.
	sesiones map[string]int
}

// NewUsuarioService crea el servicio de usuarios
// utilizando FastAPI como autenticador predeterminado.
func NewUsuarioService() *UsuarioService {
	return NewUsuarioServiceConAutenticador(
		NewAutenticadorFastAPI(),
	)
}

// NewUsuarioServiceConAutenticador permite utilizar
// diferentes implementaciones de autenticacion.
func NewUsuarioServiceConAutenticador(
	autenticador Autenticador,
) *UsuarioService {

	if autenticador == nil {
		autenticador = NewAutenticadorFastAPI()
	}

	return &UsuarioService{
		usuarios:     make(map[int]*models.Usuario),
		siguiente:    1,
		sesiones:     make(map[string]int),
		autenticador: autenticador,
	}
}

// RegistrarUsuario crea y guarda un usuario.
func (s *UsuarioService) RegistrarUsuario(
	nombre string,
	password string,
) (*models.Usuario, error) {

	nombre = strings.TrimSpace(nombre)

	if nombre == "" {
		return nil, errors.New("el nombre no puede estar vacio")
	}

	if len(password) < 12 {
		return nil, errors.New(
			"la contraseña debe tener al menos 12 caracteres",
		)
	}

	// El autenticador genera el hash de la contraseña.
	hash, err := s.autenticador.GenerarHash(password)

	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	usuario, err := models.NewUsuario(s.siguiente, nombre)

	if err != nil {
		return nil, err
	}

	usuario.EstablecerPasswordHash(hash)

	s.usuarios[s.siguiente] = usuario
	s.siguiente++

	if err := s.guardarUsuariosBloqueados(); err != nil {
		s.siguiente--
		delete(s.usuarios, usuario.ObtenerID())
		return nil, err
	}

	return usuario, nil
}

// BuscarUsuario busca un usuario por su ID.
func (s *UsuarioService) BuscarUsuario(id int) (*models.Usuario, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	usuario, existe := s.usuarios[id]

	if !existe {
		return nil, errors.New("el usuario no existe")
	}

	return usuario, nil
}

// ListarUsuarios devuelve todos los usuarios registrados.
func (s *UsuarioService) ListarUsuarios() []*models.Usuario {
	s.mu.Lock()
	defer s.mu.Unlock()

	lista := make([]*models.Usuario, 0, len(s.usuarios))

	for _, usuario := range s.usuarios {
		lista = append(lista, usuario)
	}

	return lista
}

// IniciarSesion verifica las credenciales del usuario
// mediante la implementacion de Autenticador.
func (s *UsuarioService) IniciarSesion(
	id int,
	password string,
) (*models.Usuario, error) {

	s.mu.Lock()

	usuario, existe := s.usuarios[id]

	if !existe {
		s.mu.Unlock()
		return nil, errors.New("credenciales incorrectas")
	}

	hash := usuario.ObtenerPasswordHash()

	s.mu.Unlock()

	if hash == "" {
		return nil, errors.New(
			"la cuenta necesita configurar una contraseña",
		)
	}

	// Verificacion mediante la interfaz Autenticador.
	if err := s.autenticador.VerificarPassword(
		password,
		hash,
	); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	usuario, existe = s.usuarios[id]

	if !existe {
		return nil, errors.New("credenciales incorrectas")
	}

	if usuario.ObtenerPasswordHash() != hash {
		return nil, errors.New("credenciales modificadas")
	}

	if usuario.EstaActivo() {
		return nil, errors.New(
			"el usuario ya tiene una sesion activa",
		)
	}

	usuario.IniciarSesion()

	return usuario, nil
}

// CrearToken genera un token seguro para un usuario autenticado.
func (s *UsuarioService) CrearToken(id int) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	usuario, existe := s.usuarios[id]

	if !existe || !usuario.EstaActivo() {
		return "", errors.New(
			"el usuario no tiene una sesion activa",
		)
	}

	datos := make([]byte, 32)

	if _, err := rand.Read(datos); err != nil {
		return "", errors.New("no se pudo generar el token")
	}

	token := hex.EncodeToString(datos)

	if s.sesiones == nil {
		s.sesiones = make(map[string]int)
	}

	s.sesiones[token] = id

	return token, nil
}

// ValidarToken identifica al usuario de una sesion.
func (s *UsuarioService) ValidarToken(token string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if token == "" {
		return 0, errors.New("token no proporcionado")
	}

	id, existe := s.sesiones[token]

	if !existe {
		return 0, errors.New("token invalido")
	}

	usuario, existe := s.usuarios[id]

	if !existe || !usuario.EstaActivo() {
		return 0, errors.New("sesion no activa")
	}

	return id, nil
}

// CerrarSesion finaliza la sesion de un usuario registrado.
func (s *UsuarioService) CerrarSesion(id int) (*models.Usuario, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	usuario, existe := s.usuarios[id]

	if !existe {
		return nil, errors.New("el usuario no existe")
	}

	if !usuario.EstaActivo() {
		return nil, errors.New(
			"el usuario no tiene una sesion activa",
		)
	}

	usuario.CerrarSesion()

	for token, usuarioID := range s.sesiones {
		if usuarioID == id {
			delete(s.sesiones, token)
		}
	}

	return usuario, nil
}
