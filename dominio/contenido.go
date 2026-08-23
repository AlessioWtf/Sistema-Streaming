package dominio

import "fmt"

// Contenido es la interfaz (Unidad III, Tema 2) que debe implementar todo
// tipo de contenido audiovisual del catálogo. Gracias a ella, el módulo de
// catálogo y el de reproducción pueden tratar películas y series de forma
// uniforme (polimorfismo mediante interfaces) sin conocer el tipo concreto.
type Contenido interface {
	Titulo() string
	DuracionMinutos() int
	Resumen() string
	Generos() []string
}

// --- Pelicula -------------------------------------------------------------

// Pelicula representa una película del catálogo. Los campos son privados
// (encapsulación, Unidad III Tema 1): solo se accede a ellos mediante
// getters, y se modifican mediante setters que validan la información.
type Pelicula struct {
	titulo        string
	director      string
	duracionMin   int
	clasificacion string
	generos       []string
}

// NewPelicula es el constructor de Pelicula. Valida los datos antes de
// crear la instancia para evitar contenido inconsistente en el catálogo.
func NewPelicula(titulo, director string, duracionMin int, clasificacion string) (*Pelicula, error) {
	if titulo == "" {
		return nil, NuevoErrCampoObligatorio("titulo")
	}
	if duracionMin <= 0 {
		return nil, NuevoErrValorInvalido("duracionMin", "debe ser mayor a 0")
	}
	return &Pelicula{
		titulo:        titulo,
		director:      director,
		duracionMin:   duracionMin,
		clasificacion: clasificacion,
	}, nil
}

// --- Getters ---
func (p *Pelicula) Titulo() string        { return p.titulo }
func (p *Pelicula) Director() string      { return p.director }
func (p *Pelicula) DuracionMinutos() int  { return p.duracionMin }
func (p *Pelicula) Clasificacion() string { return p.clasificacion }
func (p *Pelicula) Generos() []string     { return p.generos }

// SetGeneros asigna la lista de géneros asociados a la película.
func (p *Pelicula) SetGeneros(generos ...string) {
	p.generos = generos
}

// --- Setters con validación ---

// SetDuracionMinutos actualiza la duración, rechazando valores no positivos.
func (p *Pelicula) SetDuracionMinutos(min int) error {
	if min <= 0 {
		return NuevoErrValorInvalido("duracionMin", "debe ser mayor a 0")
	}
	p.duracionMin = min
	return nil
}

// SetClasificacion actualiza la clasificación de edad de la película.
func (p *Pelicula) SetClasificacion(clasificacion string) error {
	if clasificacion == "" {
		return NuevoErrCampoObligatorio("clasificacion")
	}
	p.clasificacion = clasificacion
	return nil
}

// Resumen implementa la interfaz Contenido para Pelicula.
func (p *Pelicula) Resumen() string {
	return fmt.Sprintf("Película: %s (%d min) — Dir. %s", p.titulo, p.duracionMin, p.director)
}

// --- Serie ------------------------------------------------------------

// Episodio es un tipo de valor simple asociado a una Serie.
type Episodio struct {
	Numero      int
	Temporada   int
	Titulo      string
	DuracionMin int
}

// Serie representa una serie del catálogo, compuesta por episodios.
type Serie struct {
	titulo     string
	temporadas int
	episodios  []Episodio
	generos    []string
}

// NewSerie es el constructor de Serie.
func NewSerie(titulo string, temporadas int) (*Serie, error) {
	if titulo == "" {
		return nil, NuevoErrCampoObligatorio("titulo")
	}
	if temporadas <= 0 {
		return nil, NuevoErrValorInvalido("temporadas", "debe ser mayor a 0")
	}
	return &Serie{titulo: titulo, temporadas: temporadas, episodios: []Episodio{}}, nil
}

func (s *Serie) Titulo() string        { return s.titulo }
func (s *Serie) Temporadas() int       { return s.temporadas }
func (s *Serie) Episodios() []Episodio { return s.episodios }
func (s *Serie) Generos() []string     { return s.generos }

// SetGeneros asigna la lista de géneros asociados a la serie.
func (s *Serie) SetGeneros(generos ...string) {
	s.generos = generos
}

// AgregarEpisodio agrega un episodio a la serie, validando que la
// temporada indicada exista dentro del rango declarado. Es una de las
// funcionalidades más complejas del módulo porque mantiene la consistencia
// del slice interno de episodios ante cada inserción.
func (s *Serie) AgregarEpisodio(ep Episodio) error {
	if ep.Temporada <= 0 || ep.Temporada > s.temporadas {
		return NuevoErrValorInvalido("temporada", fmt.Sprintf("debe estar entre 1 y %d", s.temporadas))
	}
	s.episodios = append(s.episodios, ep)
	return nil
}

// DuracionMinutos implementa Contenido sumando la duración de todos los
// episodios registrados hasta el momento.
func (s *Serie) DuracionMinutos() int {
	total := 0
	for _, ep := range s.episodios {
		total += ep.DuracionMin
	}
	return total
}

// Resumen implementa la interfaz Contenido para Serie.
func (s *Serie) Resumen() string {
	return fmt.Sprintf("Serie: %s — %d temporada(s), %d episodio(s)", s.titulo, s.temporadas, len(s.episodios))
}
