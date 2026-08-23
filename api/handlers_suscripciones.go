package api

import "net/http"

type crearSuscripcionRequest struct {
	Plan                 string  `json:"plan"`
	Precio               float64 `json:"precio"`
	PantallasSimultaneas int     `json:"pantallas_simultaneas"`
	Meses                int     `json:"meses"`
}

// POST /api/suscripciones
// Crea una nueva suscripción (y su plan) a partir del JSON recibido.
func (h *Handler) CrearSuscripcion(w http.ResponseWriter, r *http.Request) {
	var req crearSuscripcionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	id, sus, err := h.store.CrearSuscripcion(req.Plan, req.Precio, req.PantallasSimultaneas, req.Meses)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(w, http.StatusCreated, suscripcionDTO(id, sus))
}

// GET /api/suscripciones/{id}
// Consulta el estado y vigencia de una suscripción.
func (h *Handler) ObtenerSuscripcion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sus, err := h.store.ObtenerSuscripcion(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, suscripcionDTO(id, sus))
}
