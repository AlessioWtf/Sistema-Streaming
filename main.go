package main

import (
	"fmt"

	"streaming-system/dominio"
)

func main() {
	fmt.Println("=== Sistema de Gestión de Streaming — Avance de desarrollo ===")

	// --- 1. Creación de usuario y perfiles (encapsulación + errores) ---
	usuario, err := dominio.NewUsuario("u1", "Ana Torres", "ana@example.com")
	if err != nil {
		fmt.Println("Error creando usuario:", err)
		return
	}

	perfilAdulto, err := dominio.NewPerfil("p1", "Ana", dominio.PerfilAdulto)
	if err != nil {
		fmt.Println("Error creando perfil:", err)
		return
	}
	perfilInfantil, err := dominio.NewPerfil("p2", "Sofi", dominio.PerfilInfantil)
	if err != nil {
		fmt.Println("Error creando perfil:", err)
		return
	}

	if err := usuario.AgregarPerfil(perfilAdulto); err != nil {
		fmt.Println("Error agregando perfil:", err)
	}
	if err := usuario.AgregarPerfil(perfilInfantil); err != nil {
		fmt.Println("Error agregando perfil:", err)
	}
	fmt.Printf("Usuario %s registrado con %d perfil(es).\n", usuario.Nombre(), len(usuario.Perfiles()))

	// --- 2. Ejemplo de setter con validación fallida ---
	if err := usuario.SetEmail("correo-invalido"); err != nil {
		fmt.Println("Validación de email funcionando correctamente ->", err)
	}

	// --- 3. Catálogo: Pelicula y Serie implementando la interfaz Contenido ---
	pelicula, err := dominio.NewPelicula("Interestelar", "C. Nolan", 169, "APTA")
	if err != nil {
		fmt.Println("Error creando película:", err)
		return
	}
	serie, err := dominio.NewSerie("Stranger Things", 4)
	if err != nil {
		fmt.Println("Error creando serie:", err)
		return
	}
	if err := serie.AgregarEpisodio(dominio.Episodio{Numero: 1, Temporada: 1, Titulo: "El comienzo", DuracionMin: 50}); err != nil {
		fmt.Println("Error agregando episodio:", err)
	}

	// Polimorfismo mediante interfaces: el catálogo trata a Pelicula y
	// Serie de forma uniforme a través de la interfaz Contenido.
	catalogo := []dominio.Contenido{pelicula, serie}
	fmt.Println("\nCatálogo disponible:")
	for _, c := range catalogo {
		fmt.Println(" -", c.Resumen())
	}

	// --- 4. Reproducción con regla de negocio para perfiles infantiles ---
	if err := perfilAdulto.RegistrarVisualizacion(pelicula, 3600); err != nil {
		fmt.Println("Error registrando visualización:", err)
	} else {
		fmt.Println("\nAna vio:", pelicula.Titulo())
	}

	peliculaNoApta, _ := dominio.NewPelicula("Terror Nocturno", "J. Perez", 95, "R")
	if err := perfilInfantil.RegistrarVisualizacion(peliculaNoApta, 0); err != nil {
		fmt.Println("Restricción de contenido infantil funcionando ->", err)
	}

	// --- 5. Suscripción y vigencia ---
	plan, err := dominio.NewPlan("Premium", 12.99, 4)
	if err != nil {
		fmt.Println("Error creando plan:", err)
		return
	}
	suscripcion, err := dominio.NewSuscripcion(plan, 1)
	if err != nil {
		fmt.Println("Error creando suscripción:", err)
		return
	}
	fmt.Printf("\nSuscripción al plan %s — ¿vigente? %v\n", suscripcion.Plan().Nombre(), suscripcion.EstaVigente())

	if err := suscripcion.Cancelar(); err != nil {
		fmt.Println("Error cancelando:", err)
	}
	if err := suscripcion.Cancelar(); err != nil {
		fmt.Println("Manejo de error al cancelar dos veces ->", err)
	}
}
