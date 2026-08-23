package api

import (
	"net/http"
	"strings"

	"streaming-system/servicios"
)

// GET /api/recomendaciones/{perfilId}?generos=terror,drama
// Genera recomendaciones para un perfil según los géneros indicados en la
// query string, usando el servicio concurrente (goroutines + canales) de
// servicios.GenerarRecomendaciones.
func (h *Handler) Recomendaciones(w http.ResponseWriter, r *http.Request) {
	perfilID := r.PathValue("perfilId")
	if _, err := h.store.ObtenerPerfil(perfilID); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}

	generos := parseGeneros(r.URL.Query().Get("generos"))
	if len(generos) == 0 {
		generos = []string{"drama", "ciencia ficción", "terror"} // géneros por defecto para probar el endpoint fácilmente
	}

	catalogo := h.store.ListarContenido()
	recomendaciones := servicios.GenerarRecomendaciones(catalogo, generos)

	lista := make([]ContenidoDTO, 0, len(recomendaciones))
	for _, c := range recomendaciones {
		lista = append(lista, contenidoDTO("", c))
	}
	writeJSON(w, http.StatusOK, lista)
}

// parseGeneros convierte "terror, drama" en ["terror", "drama"].
func parseGeneros(q string) []string {
	if q == "" {
		return nil
	}
	partes := strings.Split(q, ",")
	generos := make([]string, 0, len(partes))
	for _, p := range partes {
		p = strings.TrimSpace(p)
		if p != "" {
			generos = append(generos, p)
		}
	}
	return generos
}
