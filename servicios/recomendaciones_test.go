package servicios

import (
	"testing"

	"streaming-system/dominio"
)

func TestGenerarRecomendaciones_FiltraPorGenero(t *testing.T) {
	terror, _ := dominio.NewPelicula("Terror Nocturno", "J. Perez", 95, "R")
	terror.SetGeneros("terror")

	drama, _ := dominio.NewPelicula("Drama Real", "A. Gomez", 110, "APTA")
	drama.SetGeneros("drama")

	catalogo := map[string]dominio.Contenido{
		"cnt-1": terror,
		"cnt-2": drama,
	}

	recomendaciones := GenerarRecomendaciones(catalogo, []string{"terror"})

	if len(recomendaciones) != 1 {
		t.Fatalf("esperaba 1 recomendación, obtuve %d", len(recomendaciones))
	}
	if recomendaciones[0].Titulo() != "Terror Nocturno" {
		t.Errorf("recomendación inesperada: %s", recomendaciones[0].Titulo())
	}
}

func TestGenerarRecomendaciones_SinDuplicados(t *testing.T) {
	pelicula, _ := dominio.NewPelicula("Multi Género", "Dir", 100, "APTA")
	pelicula.SetGeneros("terror", "drama") // coincide con dos géneros de interés

	catalogo := map[string]dominio.Contenido{"cnt-1": pelicula}

	recomendaciones := GenerarRecomendaciones(catalogo, []string{"terror", "drama"})

	if len(recomendaciones) != 1 {
		t.Fatalf("no debe duplicarse aunque coincida con 2 géneros; obtuve %d", len(recomendaciones))
	}
}
