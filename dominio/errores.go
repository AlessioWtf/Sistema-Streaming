package dominio

import "fmt"

// ErrCampoObligatorio se retorna cuando un campo requerido no fue
// proporcionado al construir una entidad (p. ej. título, nombre, email).
type ErrCampoObligatorio struct {
	Campo string
}

func (e *ErrCampoObligatorio) Error() string {
	return fmt.Sprintf("el campo '%s' es obligatorio", e.Campo)
}

// NuevoErrCampoObligatorio construye el error para el campo indicado.
func NuevoErrCampoObligatorio(campo string) error {
	return &ErrCampoObligatorio{Campo: campo}
}

// ErrValorInvalido se retorna cuando un valor no cumple una regla de
// negocio (p. ej. duración negativa, email mal formado, plan sin precio).
type ErrValorInvalido struct {
	Campo  string
	Motivo string
}

func (e *ErrValorInvalido) Error() string {
	return fmt.Sprintf("valor inválido para '%s': %s", e.Campo, e.Motivo)
}

// NuevoErrValorInvalido construye el error indicando el campo y el motivo.
func NuevoErrValorInvalido(campo, motivo string) error {
	return &ErrValorInvalido{Campo: campo, Motivo: motivo}
}

// ErrReglaDeNegocio se usa para violaciones de reglas que no corresponden
// a un único campo (p. ej. límite de perfiles, suscripción ya cancelada).
type ErrReglaDeNegocio struct {
	Mensaje string
}

func (e *ErrReglaDeNegocio) Error() string {
	return e.Mensaje
}

func NuevoErrReglaDeNegocio(mensaje string) error {
	return &ErrReglaDeNegocio{Mensaje: mensaje}
}
