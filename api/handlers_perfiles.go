package api

import "net/http"

type registrarVisualizacionRequest struct {
	ContenidoID string `json:"contenido_id"`
	ProgresoSeg int    `json:"progreso_seg"`
}

// POST /api/perfiles/{id}/historial
// Registra que un perfil vio (o siguió viendo) un contenido.
func (h *Handler) RegistrarVisualizacion(w http.ResponseWriter, r *http.Request) {
	perfilID := r.PathValue("id")
	perfil, err := h.store.ObtenerPerfil(perfilID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}

	var req registrarVisualizacionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	contenido, err := h.store.ObtenerContenido(req.ContenidoID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}

	if err := perfil.RegistrarVisualizacion(contenido, req.ProgresoSeg); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(w, http.StatusCreated, contenidoDTO(req.ContenidoID, contenido))
}

// GET /api/perfiles/{id}/historial
// Retorna el historial de visualización de un perfil.
func (h *Handler) ObtenerHistorial(w http.ResponseWriter, r *http.Request) {
	perfilID := r.PathValue("id")
	perfil, err := h.store.ObtenerPerfil(perfilID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}

	historial := perfil.Historial()
	lista := make([]HistorialItemDTO, 0, len(historial))
	for _, item := range historial {
		lista = append(lista, HistorialItemDTO{
			Contenido:   contenidoDTO("", item.Contenido),
			ProgresoSeg: item.ProgresoSeg,
		})
	}
	writeJSON(w, http.StatusOK, lista)
}
