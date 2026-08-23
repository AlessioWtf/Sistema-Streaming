// Package api expone el dominio del sistema como servicios web REST,
// serializados en JSON, siguiendo los temas de la Unidad IV (servicios
// web, serialización de datos y testing). No incluye frontend: cada
// endpoint se verifica accediendo directamente a su ruta.
package api

import (
	"net/http"

	"streaming-system/store"
)

// NewRouter registra las rutas del sistema sobre un *store.Store y
// retorna el http.Handler listo para servirse. Se usa el ServeMux nativo
// de Go 1.22+, que ya soporta patrones con método HTTP y parámetros de
// ruta ("GET /api/catalogo/{id}"), sin necesidad de un router de terceros.
func NewRouter(st *store.Store) http.Handler {
	h := &Handler{store: st}
	mux := http.NewServeMux()

	// Catálogo
	mux.HandleFunc("GET /api/catalogo", h.ListarCatalogo)
	mux.HandleFunc("GET /api/catalogo/{id}", h.ObtenerContenido)

	// Usuarios y perfiles
	mux.HandleFunc("POST /api/usuarios", h.CrearUsuario)
	mux.HandleFunc("GET /api/usuarios/{id}/perfiles", h.ListarPerfiles)
	mux.HandleFunc("POST /api/usuarios/{id}/perfiles", h.CrearPerfil)

	// Reproducción / historial
	mux.HandleFunc("POST /api/perfiles/{id}/historial", h.RegistrarVisualizacion)
	mux.HandleFunc("GET /api/perfiles/{id}/historial", h.ObtenerHistorial)

	// Suscripciones
	mux.HandleFunc("POST /api/suscripciones", h.CrearSuscripcion)
	mux.HandleFunc("GET /api/suscripciones/{id}", h.ObtenerSuscripcion)

	// Recomendaciones (usa goroutines y canales)
	mux.HandleFunc("GET /api/recomendaciones/{perfilId}", h.Recomendaciones)

	// Endpoint de salud simple, útil para probar que el servidor responde.
	mux.HandleFunc("GET /api/salud", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"estado": "ok"})
	})

	return mux
}
