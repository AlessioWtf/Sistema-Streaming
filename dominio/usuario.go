package dominio

import (
	"regexp"
	"time"
)

// emailRegex valida un formato de correo simple pero suficiente para el
// alcance del proyecto.
var emailRegex = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// maxPerfilesPorCuenta es una regla de negocio de la plataforma: cada
// cuenta admite como máximo 5 perfiles.
const maxPerfilesPorCuenta = 5

// Usuario representa la cuenta principal en la plataforma. Los campos son
// privados (encapsulación): solo se accede o modifica su información a
// través de getters y setters que validan las reglas de negocio.
type Usuario struct {
	id            string
	nombre        string
	email         string
	fechaRegistro time.Time
	perfiles      []*Perfil
}

// NewUsuario es el constructor: valida nombre y email antes de crear la
// instancia, evitando usuarios inconsistentes en el sistema.
func NewUsuario(id, nombre, email string) (*Usuario, error) {
	if nombre == "" {
		return nil, NuevoErrCampoObligatorio("nombre")
	}
	if !emailRegex.MatchString(email) {
		return nil, NuevoErrValorInvalido("email", "formato de correo inválido")
	}
	return &Usuario{
		id:            id,
		nombre:        nombre,
		email:         email,
		fechaRegistro: time.Now(),
		perfiles:      []*Perfil{},
	}, nil
}

// --- Getters ---
func (u *Usuario) ID() string               { return u.id }
func (u *Usuario) Nombre() string           { return u.nombre }
func (u *Usuario) Email() string            { return u.email }
func (u *Usuario) FechaRegistro() time.Time { return u.fechaRegistro }
func (u *Usuario) Perfiles() []*Perfil      { return u.perfiles }

// --- Setters con validación ---

// SetNombre actualiza el nombre, rechazando cadenas vacías.
func (u *Usuario) SetNombre(nombre string) error {
	if nombre == "" {
		return NuevoErrCampoObligatorio("nombre")
	}
	u.nombre = nombre
	return nil
}

// SetEmail actualiza el correo, validando el formato antes de aplicarlo.
func (u *Usuario) SetEmail(email string) error {
	if !emailRegex.MatchString(email) {
		return NuevoErrValorInvalido("email", "formato de correo inválido")
	}
	u.email = email
	return nil
}

// AgregarPerfil agrega un nuevo perfil a la cuenta, respetando el límite
// máximo de perfiles. Encapsula la regla de negocio en un único punto para
// que ningún otro módulo pueda saltarla manipulando el slice directamente
// (el slice interno nunca se expone para escritura, solo por Perfiles()).
func (u *Usuario) AgregarPerfil(p *Perfil) error {
	if p == nil {
		return NuevoErrCampoObligatorio("perfil")
	}
	if len(u.perfiles) >= maxPerfilesPorCuenta {
		return NuevoErrReglaDeNegocio("se alcanzó el número máximo de perfiles por cuenta")
	}
	u.perfiles = append(u.perfiles, p)
	return nil
}
