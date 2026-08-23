package api

import (
	"net/http"

	"streaming-system/dominio"
)

type crearUsuarioRequest struct {
	Nombre string `json:"nombre"`
	Email  string `json:"email"`
}

// POST /api/usuarios
// Crea un nuevo usuario a partir de un JSON { "nombre": "...", "email": "..." }.
func (h *Handler) CrearUsuario(w http.ResponseWriter, r *http.Request) {
	var req crearUsuarioRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	u, err := h.store.CrearUsuario(req.Nombre, req.Email)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(w, http.StatusCreated, usuarioDTO(u))
}

// GET /api/usuarios/{id}/perfiles
// Lista los perfiles asociados a una cuenta.
func (h *Handler) ListarPerfiles(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	perfiles, err := h.store.ListarPerfilesDeUsuario(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	lista := make([]PerfilDTO, 0, len(perfiles))
	for _, p := range perfiles {
		lista = append(lista, perfilDTO(p))
	}
	writeJSON(w, http.StatusOK, lista)
}

type crearPerfilRequest struct {
	Nombre string `json:"nombre"`
	Tipo   string `json:"tipo"` // "ADULTO" o "INFANTIL"
}

// POST /api/usuarios/{id}/perfiles
// Crea un nuevo perfil dentro de la cuenta indicada.
func (h *Handler) CrearPerfil(w http.ResponseWriter, r *http.Request) {
	usuarioID := r.PathValue("id")
	var req crearPerfilRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	p, err := h.store.CrearPerfil(usuarioID, req.Nombre, dominio.TipoPerfil(req.Tipo))
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(w, http.StatusCreated, perfilDTO(p))
}
