// Package servicios contiene lógica de negocio que combina varias
// entidades del dominio y, en este caso, aplica concurrencia
// (Unidad IV, Tema 1: goroutines y canales).
package servicios

import (
	"strings"
	"sync"

	"streaming-system/dominio"
)

// GenerarRecomendaciones busca contenido afín a una lista de géneros de
// interés. Para acelerar la búsqueda cuando el catálogo es grande, se
// lanza una goroutine POR CADA género de interés; cada goroutine recorre
// el catálogo de forma independiente y envía sus coincidencias a un canal
// compartido. Una goroutine adicional cierra el canal cuando todas las
// búsquedas terminan (sync.WaitGroup), y la goroutine principal consume
// el canal para armar el resultado final sin duplicados.
func GenerarRecomendaciones(catalogo map[string]dominio.Contenido, generosInteres []string) []dominio.Contenido {
	type hallazgo struct {
		id        string
		contenido dominio.Contenido
	}

	resultados := make(chan hallazgo, len(catalogo)*len(generosInteres)+1)
	var wg sync.WaitGroup

	// Una goroutine por género: búsqueda concurrente sobre el mismo catálogo.
	for _, genero := range generosInteres {
		wg.Add(1)
		go func(g string) {
			defer wg.Done()
			for id, c := range catalogo {
				if contieneGenero(c, g) {
					resultados <- hallazgo{id: id, contenido: c}
				}
			}
		}(genero)
	}

	// Goroutine "cerradora": espera a que todas las búsquedas terminen y
	// entonces cierra el canal, permitiendo que el bucle de abajo finalice.
	go func() {
		wg.Wait()
		close(resultados)
	}()

	vistos := map[string]bool{}
	var recomendaciones []dominio.Contenido
	for h := range resultados {
		if !vistos[h.id] {
			vistos[h.id] = true
			recomendaciones = append(recomendaciones, h.contenido)
		}
	}
	return recomendaciones
}

// contieneGenero verifica si un Contenido tiene el género indicado
// (comparación simple, sin distinguir mayúsculas/minúsculas).
func contieneGenero(c dominio.Contenido, genero string) bool {
	for _, g := range c.Generos() {
		if strings.EqualFold(g, genero) {
			return true
		}
	}
	return false
}
