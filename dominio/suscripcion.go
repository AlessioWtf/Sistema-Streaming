package dominio

import "time"

// EstadoSuscripcion enumera los posibles estados de una suscripción.
type EstadoSuscripcion string

const (
	Activa    EstadoSuscripcion = "ACTIVA"
	Vencida   EstadoSuscripcion = "VENCIDA"
	Cancelada EstadoSuscripcion = "CANCELADA"
)

// Plan representa un plan comercial de la plataforma (Básico, Premium, etc.).
type Plan struct {
	nombre               string
	precio               float64
	pantallasSimultaneas int
}

// NewPlan es el constructor de Plan, valida que el precio sea positivo.
func NewPlan(nombre string, precio float64, pantallasSimultaneas int) (*Plan, error) {
	if nombre == "" {
		return nil, NuevoErrCampoObligatorio("nombre")
	}
	if precio <= 0 {
		return nil, NuevoErrValorInvalido("precio", "debe ser mayor a 0")
	}
	return &Plan{nombre: nombre, precio: precio, pantallasSimultaneas: pantallasSimultaneas}, nil
}

func (pl *Plan) Nombre() string            { return pl.nombre }
func (pl *Plan) Precio() float64           { return pl.precio }
func (pl *Plan) PantallasSimultaneas() int { return pl.pantallasSimultaneas }

// Suscripcion representa la suscripción activa (o histórica) de un usuario.
type Suscripcion struct {
	plan        *Plan
	fechaInicio time.Time
	fechaFin    time.Time
	estado      EstadoSuscripcion
}

// NewSuscripcion crea una suscripción activa a partir de un plan y una
// duración en meses.
func NewSuscripcion(plan *Plan, meses int) (*Suscripcion, error) {
	if plan == nil {
		return nil, NuevoErrCampoObligatorio("plan")
	}
	if meses <= 0 {
		return nil, NuevoErrValorInvalido("meses", "debe ser mayor a 0")
	}
	inicio := time.Now()
	return &Suscripcion{
		plan:        plan,
		fechaInicio: inicio,
		fechaFin:    inicio.AddDate(0, meses, 0),
		estado:      Activa,
	}, nil
}

func (s *Suscripcion) Plan() *Plan               { return s.plan }
func (s *Suscripcion) FechaInicio() time.Time    { return s.fechaInicio }
func (s *Suscripcion) FechaFin() time.Time       { return s.fechaFin }
func (s *Suscripcion) Estado() EstadoSuscripcion { return s.estado }

// EstaVigente encapsula la regla de negocio de vigencia: una suscripción
// solo es válida si su estado es Activa y aún no superó su fecha de fin.
// Se centraliza aquí para que ningún otro módulo repita esta lógica.
func (s *Suscripcion) EstaVigente() bool {
	return s.estado == Activa && time.Now().Before(s.fechaFin)
}

// Cancelar cambia el estado a Cancelada, validando que no lo esté ya.
func (s *Suscripcion) Cancelar() error {
	if s.estado == Cancelada {
		return NuevoErrReglaDeNegocio("la suscripción ya se encuentra cancelada")
	}
	s.estado = Cancelada
	return nil
}

// Renovar extiende la fecha de fin y reactiva la suscripción si estaba
// vencida. No se permite renovar una suscripción cancelada explícitamente.
func (s *Suscripcion) Renovar(meses int) error {
	if s.estado == Cancelada {
		return NuevoErrReglaDeNegocio("no se puede renovar una suscripción cancelada")
	}
	if meses <= 0 {
		return NuevoErrValorInvalido("meses", "debe ser mayor a 0")
	}
	base := s.fechaFin
	if time.Now().After(base) {
		base = time.Now()
	}
	s.fechaFin = base.AddDate(0, meses, 0)
	s.estado = Activa
	return nil
}
