// Package store administra las entidades del dominio en memoria, de forma
// segura para acceso concurrente (varias goroutines de net/http pueden
// atender peticiones al mismo tiempo). Actúa como la capa de persistencia
// temporal mientras no se conecta una base de datos real.
package store

import (
	"errors"
	"fmt"
	"sync"

	"streaming-system/dominio"
)

// Store centraliza el acceso a usuarios, perfiles, catálogo y suscripciones.
// Todas las operaciones están protegidas por un sync.RWMutex, ya que el
// servidor HTTP puede recibir múltiples peticiones concurrentes.
type Store struct {
	mu            sync.RWMutex
	seq           int
	usuarios      map[string]*dominio.Usuario
	perfiles      map[string]*dominio.Perfil
	contenidos    map[string]dominio.Contenido
	suscripciones map[string]*dominio.Suscripcion
}

// New crea un store vacío, listo para usarse.
func New() *Store {
	return &Store{
		usuarios:      map[string]*dominio.Usuario{},
		perfiles:      map[string]*dominio.Perfil{},
		contenidos:    map[string]dominio.Contenido{},
		suscripciones: map[string]*dominio.Suscripcion{},
	}
}

// nextID genera un identificador simple y único con un prefijo legible
// (p. ej. "usr-1", "cnt-2"), protegido por el mismo mutex del store.
func (s *Store) nextID(prefix string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	return fmt.Sprintf("%s-%d", prefix, s.seq)
}

var (
	ErrNoEncontrado = errors.New("recurso no encontrado")
)

// --- Usuarios ------------------------------------------------------------

func (s *Store) CrearUsuario(nombre, email string) (*dominio.Usuario, error) {
	id := s.nextID("usr")
	u, err := dominio.NewUsuario(id, nombre, email)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.usuarios[id] = u
	s.mu.Unlock()
	return u, nil
}

func (s *Store) ObtenerUsuario(id string) (*dominio.Usuario, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.usuarios[id]
	if !ok {
		return nil, ErrNoEncontrado
	}
	return u, nil
}

// --- Perfiles --------------------------------------------------------------

func (s *Store) CrearPerfil(usuarioID, nombre string, tipo dominio.TipoPerfil) (*dominio.Perfil, error) {
	u, err := s.ObtenerUsuario(usuarioID)
	if err != nil {
		return nil, err
	}
	id := s.nextID("prf")
	p, err := dominio.NewPerfil(id, nombre, tipo)
	if err != nil {
		return nil, err
	}
	if err := u.AgregarPerfil(p); err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.perfiles[id] = p
	s.mu.Unlock()
	return p, nil
}

func (s *Store) ObtenerPerfil(id string) (*dominio.Perfil, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.perfiles[id]
	if !ok {
		return nil, ErrNoEncontrado
	}
	return p, nil
}

func (s *Store) ListarPerfilesDeUsuario(usuarioID string) ([]*dominio.Perfil, error) {
	u, err := s.ObtenerUsuario(usuarioID)
	if err != nil {
		return nil, err
	}
	return u.Perfiles(), nil
}

// --- Catálogo --------------------------------------------------------------

// AgregarPelicula construye una Pelicula, la guarda en el catálogo y
// retorna el id generado junto con el Contenido creado.
func (s *Store) AgregarPelicula(titulo, director string, duracionMin int, clasificacion string, generos []string) (string, dominio.Contenido, error) {
	pel, err := dominio.NewPelicula(titulo, director, duracionMin, clasificacion)
	if err != nil {
		return "", nil, err
	}
	pel.SetGeneros(generos...)
	id := s.nextID("cnt")
	s.mu.Lock()
	s.contenidos[id] = pel
	s.mu.Unlock()
	return id, pel, nil
}

// AgregarSerie construye una Serie, la guarda en el catálogo y retorna el
// id generado junto con el Contenido creado.
func (s *Store) AgregarSerie(titulo string, temporadas int, generos []string) (string, dominio.Contenido, error) {
	serie, err := dominio.NewSerie(titulo, temporadas)
	if err != nil {
		return "", nil, err
	}
	serie.SetGeneros(generos...)
	id := s.nextID("cnt")
	s.mu.Lock()
	s.contenidos[id] = serie
	s.mu.Unlock()
	return id, serie, nil
}

// ListarContenido retorna una copia del catálogo completo (id -> Contenido).
func (s *Store) ListarContenido() map[string]dominio.Contenido {
	s.mu.RLock()
	defer s.mu.RUnlock()
	copia := make(map[string]dominio.Contenido, len(s.contenidos))
	for k, v := range s.contenidos {
		copia[k] = v
	}
	return copia
}

func (s *Store) ObtenerContenido(id string) (dominio.Contenido, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.contenidos[id]
	if !ok {
		return nil, ErrNoEncontrado
	}
	return c, nil
}

// --- Suscripciones -----------------------------------------------------

func (s *Store) CrearSuscripcion(nombrePlan string, precio float64, pantallas, meses int) (string, *dominio.Suscripcion, error) {
	plan, err := dominio.NewPlan(nombrePlan, precio, pantallas)
	if err != nil {
		return "", nil, err
	}
	sus, err := dominio.NewSuscripcion(plan, meses)
	if err != nil {
		return "", nil, err
	}
	id := s.nextID("sus")
	s.mu.Lock()
	s.suscripciones[id] = sus
	s.mu.Unlock()
	return id, sus, nil
}

func (s *Store) ObtenerSuscripcion(id string) (*dominio.Suscripcion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sus, ok := s.suscripciones[id]
	if !ok {
		return nil, ErrNoEncontrado
	}
	return sus, nil
}

// Seed carga datos de ejemplo para poder probar la API inmediatamente
// después de levantar el servidor, sin pasos manuales previos.
func (s *Store) Seed() {
	_, _, _ = s.AgregarPelicula("Interestelar", "C. Nolan", 169, "APTA", []string{"ciencia ficción", "drama"})
	_, _, _ = s.AgregarPelicula("Terror Nocturno", "J. Perez", 95, "R", []string{"terror"})
	_, serie, _ := s.AgregarSerie("Stranger Things", 4, []string{"ciencia ficción", "terror"})
	if sr, ok := serie.(*dominio.Serie); ok {
		_ = sr.AgregarEpisodio(dominio.Episodio{Numero: 1, Temporada: 1, Titulo: "El comienzo", DuracionMin: 50})
	}

	u, _ := s.CrearUsuario("Ana Torres", "ana@example.com")
	p1, _ := s.CrearPerfil(u.ID(), "Ana", dominio.PerfilAdulto)
	_, _ = s.CrearPerfil(u.ID(), "Sofi", dominio.PerfilInfantil)

	catalogo := s.ListarContenido()
	for _, c := range catalogo {
		if c.Titulo() == "Interestelar" {
			_ = p1.RegistrarVisualizacion(c, 3600)
		}
	}

	_, _, _ = s.CrearSuscripcion("Premium", 12.99, 4, 1)
}
