package api

import (
	"errors"
	"net/http"

	"streaming-system/store"
)

// Handler agrupa las dependencias que necesitan todos los endpoints. Se
// declara una sola vez y sus métodos se registran en el router.
type Handler struct {
	store *store.Store
}

// GET /api/catalogo
// Lista todo el contenido disponible (películas y series) en formato JSON.
func (h *Handler) ListarCatalogo(w http.ResponseWriter, r *http.Request) {
	catalogo := h.store.ListarContenido()
	lista := make([]ContenidoDTO, 0, len(catalogo))
	for id, c := range catalogo {
		lista = append(lista, contenidoDTO(id, c))
	}
	writeJSON(w, http.StatusOK, lista)
}

// GET /api/catalogo/{id}
// Retorna el detalle de un único contenido por su id.
func (h *Handler) ObtenerContenido(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := h.store.ObtenerContenido(id)
	if err != nil {
		writeError(w, http.StatusNotFound, errors.New("contenido no encontrado"))
		return
	}
	writeJSON(w, http.StatusOK, contenidoDTO(id, c))
}
