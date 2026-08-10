package dominio

import "testing"

func TestNewUsuario_EmailInvalido(t *testing.T) {
	_, err := NewUsuario("u1", "Ana", "correo-invalido")
	if err == nil {
		t.Fatal("se esperaba un error de email inválido")
	}
}

func TestUsuario_LimitePerfiles(t *testing.T) {
	u, _ := NewUsuario("u1", "Ana", "ana@example.com")
	for i := 0; i < maxPerfilesPorCuenta; i++ {
		p, _ := NewPerfil("p", "Perfil", PerfilAdulto)
		if err := u.AgregarPerfil(p); err != nil {
			t.Fatalf("no se esperaba error al agregar perfil %d: %v", i, err)
		}
	}
	extra, _ := NewPerfil("extra", "Extra", PerfilAdulto)
	if err := u.AgregarPerfil(extra); err == nil {
		t.Fatal("se esperaba error al superar el máximo de perfiles")
	}
}

func TestPerfilInfantil_RestringeContenidoNoApto(t *testing.T) {
	perfil, _ := NewPerfil("p1", "Sofi", PerfilInfantil)
	pelicula, _ := NewPelicula("Terror", "Dir", 90, "R")
	if err := perfil.RegistrarVisualizacion(pelicula, 0); err == nil {
		t.Fatal("se esperaba error por contenido no apto para perfil infantil")
	}
}

func TestContenido_Polimorfismo(t *testing.T) {
	pelicula, _ := NewPelicula("Interestelar", "C. Nolan", 169, "APTA")
	serie, _ := NewSerie("Stranger Things", 4)
	_ = serie.AgregarEpisodio(Episodio{Numero: 1, Temporada: 1, Titulo: "Ep1", DuracionMin: 50})

	catalogo := []Contenido{pelicula, serie}
	if catalogo[0].DuracionMinutos() != 169 {
		t.Errorf("duración de película incorrecta")
	}
	if catalogo[1].DuracionMinutos() != 50 {
		t.Errorf("duración de serie incorrecta")
	}
}

func TestSuscripcion_VigenciaYCancelacion(t *testing.T) {
	plan, _ := NewPlan("Premium", 12.99, 4)
	sus, _ := NewSuscripcion(plan, 1)

	if !sus.EstaVigente() {
		t.Fatal("la suscripción recién creada debería estar vigente")
	}
	if err := sus.Cancelar(); err != nil {
		t.Fatalf("no se esperaba error al cancelar: %v", err)
	}
	if sus.EstaVigente() {
		t.Fatal("una suscripción cancelada no debería estar vigente")
	}
	if err := sus.Cancelar(); err == nil {
		t.Fatal("se esperaba error al cancelar una suscripción ya cancelada")
	}
}
