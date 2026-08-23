package api

import (
	"encoding/json"
	"net/http"
)

// writeJSON serializa v como JSON y lo escribe en la respuesta con el
// status HTTP indicado. Centraliza la serialización (Unidad IV, Tema 2)
// para que todos los handlers respondan de forma consistente.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError responde con un JSON { "error": "..." } y el status indicado.
func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, ErrorDTO{Error: err.Error()})
}

// decodeJSON decodifica el cuerpo de la petición en dst, retornando un
// error legible si el JSON es inválido.
func decodeJSON(r *http.Request, dst interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(dst)
}
