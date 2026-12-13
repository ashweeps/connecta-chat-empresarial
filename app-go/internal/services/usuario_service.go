package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/models"
	"github.com/ashweeps/connecta-chat-empresarial/app-go/internal/storage"
)

const duracionSesion = 30 * time.Minute

// Sesion representa una sesion autenticada temporal.
type Sesion struct {
	usuarioID int
	expiraEn  time.Time
}

// UsuarioService administra los usuarios de CONNECTA.
type UsuarioService struct {
	usuarios     map[int]*models.Usuario
	siguiente    int
	mu           sync.Mutex
	archivo      *storage.ArchivoJSON
	autenticador Autenticador

	// Tokens de las sesiones autenticadas.
	sesiones map[string]Sesion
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
		sesiones:     make(map[string]Sesion),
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
		return nil, ErrNombreVacio
	}

	if len(password) < 12 {
		return nil, ErrPasswordCorto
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
		return nil, fmt.Errorf("%w: %v", ErrPersistencia, err)
	}

	return usuario, nil
}

// BuscarUsuario busca un usuario por su ID.
func (s *UsuarioService) BuscarUsuario(id int) (*models.Usuario, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	usuario, existe := s.usuarios[id]

	if !existe {
		return nil, ErrUsuarioInexistente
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
		return nil, ErrCredencialesInvalidas
	}

	hash := usuario.ObtenerPasswordHash()

	s.mu.Unlock()

	if hash == "" {
		return nil, ErrCuentaSinPassword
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
		return nil, ErrCredencialesInvalidas
	}

	if usuario.EstaActivo() {
		for token, sesion := range s.sesiones {
			if sesion.usuarioID == id &&
				!time.Now().Before(sesion.expiraEn) {

				delete(s.sesiones, token)
				usuario.CerrarSesion()
			}
		}

		if usuario.EstaActivo() {
			return nil, ErrSesionActiva
		}
	}

	usuario.IniciarSesion()

	return usuario, nil
}

// CrearToken genera un token seguro con fecha de expiracion.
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
		return "", errors.New(
			"no se pudo generar el token",
		)
	}

	token := hex.EncodeToString(datos)

	if s.sesiones == nil {
		s.sesiones = make(map[string]Sesion)
	}

	// Mantener un solo token por usuario.
	for tokenAnterior, sesion := range s.sesiones {
		if sesion.usuarioID == id {
			delete(s.sesiones, tokenAnterior)
		}
	}

	s.sesiones[token] = Sesion{
		usuarioID: id,
		expiraEn:  time.Now().Add(duracionSesion),
	}

	return token, nil
}

// ValidarToken comprueba la identidad y vigencia de la sesion.
func (s *UsuarioService) ValidarToken(token string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if token == "" {
		return 0, errors.New("token no proporcionado")
	}

	sesion, existe := s.sesiones[token]

	if !existe {
		return 0, errors.New("token invalido")
	}

	usuario, existe := s.usuarios[sesion.usuarioID]

	if !existe || !usuario.EstaActivo() {
		delete(s.sesiones, token)
		return 0, errors.New("sesion no activa")
	}

	if !time.Now().Before(sesion.expiraEn) {
		delete(s.sesiones, token)
		usuario.CerrarSesion()

		return 0, errors.New("sesion expirada")
	}

	return sesion.usuarioID, nil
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

	for token, sesion := range s.sesiones {
		if sesion.usuarioID == id {
			delete(s.sesiones, token)
		}
	}

	return usuario, nil
}
