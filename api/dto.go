package api

import (
	"time"

	"streaming-system/dominio"
)

// Los structs del paquete dominio guardan sus campos en privado
// (encapsulación), por lo que encoding/json no puede serializarlos
// directamente. Los DTOs de este archivo son la "traducción pública" de
// cada entidad: se construyen llamando a los getters del dominio y sí
// exponen campos exportados con etiquetas json, sin romper la
// encapsulación del núcleo de negocio.

type UsuarioDTO struct {
	ID            string `json:"id"`
	Nombre        string `json:"nombre"`
	Email         string `json:"email"`
	FechaRegistro string `json:"fecha_registro"`
}

func usuarioDTO(u *dominio.Usuario) UsuarioDTO {
	return UsuarioDTO{
		ID:            u.ID(),
		Nombre:        u.Nombre(),
		Email:         u.Email(),
		FechaRegistro: u.FechaRegistro().Format(time.RFC3339),
	}
}

type PerfilDTO struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Tipo   string `json:"tipo"`
}

func perfilDTO(p *dominio.Perfil) PerfilDTO {
	return PerfilDTO{ID: p.ID(), Nombre: p.Nombre(), Tipo: string(p.Tipo())}
}

type ContenidoDTO struct {
	ID              string   `json:"id"`
	Titulo          string   `json:"titulo"`
	DuracionMinutos int      `json:"duracion_minutos"`
	Resumen         string   `json:"resumen"`
	Generos         []string `json:"generos,omitempty"`
}

func contenidoDTO(id string, c dominio.Contenido) ContenidoDTO {
	return ContenidoDTO{
		ID:              id,
		Titulo:          c.Titulo(),
		DuracionMinutos: c.DuracionMinutos(),
		Resumen:         c.Resumen(),
		Generos:         c.Generos(),
	}
}

type HistorialItemDTO struct {
	Contenido   ContenidoDTO `json:"contenido"`
	ProgresoSeg int          `json:"progreso_seg"`
}

type SuscripcionDTO struct {
	ID          string  `json:"id"`
	Plan        string  `json:"plan"`
	Precio      float64 `json:"precio"`
	FechaInicio string  `json:"fecha_inicio"`
	FechaFin    string  `json:"fecha_fin"`
	Estado      string  `json:"estado"`
	Vigente     bool    `json:"vigente"`
}

func suscripcionDTO(id string, s *dominio.Suscripcion) SuscripcionDTO {
	return SuscripcionDTO{
		ID:          id,
		Plan:        s.Plan().Nombre(),
		Precio:      s.Plan().Precio(),
		FechaInicio: s.FechaInicio().Format(time.RFC3339),
		FechaFin:    s.FechaFin().Format(time.RFC3339),
		Estado:      string(s.Estado()),
		Vigente:     s.EstaVigente(),
	}
}

type ErrorDTO struct {
	Error string `json:"error"`
}
