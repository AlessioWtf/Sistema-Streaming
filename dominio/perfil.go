package dominio

// TipoPerfil enumera los tipos de perfil disponibles dentro de una cuenta.
type TipoPerfil string

const (
	PerfilAdulto   TipoPerfil = "ADULTO"
	PerfilInfantil TipoPerfil = "INFANTIL"
)

// RegistroVisualizacion asocia un Contenido (interfaz: puede ser Pelicula
// o Serie indistintamente) con el progreso de reproducción del perfil.
type RegistroVisualizacion struct {
	Contenido   Contenido
	ProgresoSeg int
}

// Perfil representa un perfil individual dentro de una cuenta de usuario.
type Perfil struct {
	id        string
	nombre    string
	tipo      TipoPerfil
	historial []RegistroVisualizacion
}

// NewPerfil es el constructor de Perfil, valida nombre y tipo.
func NewPerfil(id, nombre string, tipo TipoPerfil) (*Perfil, error) {
	if nombre == "" {
		return nil, NuevoErrCampoObligatorio("nombre")
	}
	if tipo != PerfilAdulto && tipo != PerfilInfantil {
		return nil, NuevoErrValorInvalido("tipo", "debe ser ADULTO o INFANTIL")
	}
	return &Perfil{id: id, nombre: nombre, tipo: tipo, historial: []RegistroVisualizacion{}}, nil
}

// --- Getters ---
func (p *Perfil) ID() string                         { return p.id }
func (p *Perfil) Nombre() string                     { return p.nombre }
func (p *Perfil) Tipo() TipoPerfil                   { return p.tipo }
func (p *Perfil) Historial() []RegistroVisualizacion { return p.historial }

// RegistrarVisualizacion añade contenido visto al historial del perfil.
//
// Esta es una de las funcionalidades más complejas del módulo: recibe
// cualquier valor que implemente la interfaz Contenido (Pelicula o Serie,
// polimorfismo mediante interfaces) y, si el perfil es infantil, usa un
// type assertion para verificar la clasificación solo cuando el contenido
// concreto es una Pelicula que trae ese dato — sin que el resto de la
// lógica necesite conocer los tipos concretos del catálogo.
func (p *Perfil) RegistrarVisualizacion(c Contenido, progresoSeg int) error {
	if c == nil {
		return NuevoErrCampoObligatorio("contenido")
	}
	if progresoSeg < 0 {
		return NuevoErrValorInvalido("progresoSeg", "no puede ser negativo")
	}
	if p.tipo == PerfilInfantil {
		if pelicula, esPelicula := c.(*Pelicula); esPelicula {
			if pelicula.Clasificacion() != "" && pelicula.Clasificacion() != "APTA" {
				return NuevoErrReglaDeNegocio("contenido no apto para perfil infantil")
			}
		}
	}
	p.historial = append(p.historial, RegistroVisualizacion{Contenido: c, ProgresoSeg: progresoSeg})
	return nil
}
