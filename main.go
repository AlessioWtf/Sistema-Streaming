// Sistema de Gestión de Streaming — servidor de la API REST.
//
// No hay frontend: cada funcionalidad del sistema se verifica accediendo
// directamente a su ruta (navegador, curl o Postman) y observando el JSON
// devuelto. Ver README.md para el listado completo de endpoints.
package main

import (
	"log"
	"net/http"

	"streaming-system/api"
	"streaming-system/store"
)

func main() {
	st := store.New()
	st.Seed() // carga datos de ejemplo para poder probar la API de inmediato

	router := api.NewRouter(st)

	addr := ":8080"
	log.Printf("Servidor de la API escuchando en http://localhost%s\n", addr)
	log.Printf("Prueba, por ejemplo: http://localhost%s/api/catalogo\n", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}
