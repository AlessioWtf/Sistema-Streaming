package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"streaming-system/store"
)

func nuevoRouterDePrueba() http.Handler {
	st := store.New()
	st.Seed()
	return NewRouter(st)
}

func TestListarCatalogo(t *testing.T) {
	router := nuevoRouterDePrueba()

	req := httptest.NewRequest(http.MethodGet, "/api/catalogo", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("esperaba status 200, obtuve %d", rec.Code)
	}
	var lista []ContenidoDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &lista); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	if len(lista) != 3 {
		t.Fatalf("esperaba 3 elementos en el catálogo del seed, obtuve %d", len(lista))
	}
}

func TestObtenerContenido_NoEncontrado(t *testing.T) {
	router := nuevoRouterDePrueba()

	req := httptest.NewRequest(http.MethodGet, "/api/catalogo/no-existe", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("esperaba status 404, obtuve %d", rec.Code)
	}
}

func TestCrearUsuario(t *testing.T) {
	router := nuevoRouterDePrueba()

	body := strings.NewReader(`{"nombre":"Carlos","email":"carlos@example.com"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/usuarios", body)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("esperaba status 201, obtuve %d: %s", rec.Code, rec.Body.String())
	}
	var u UsuarioDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &u); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	if u.Email != "carlos@example.com" {
		t.Errorf("email inesperado: %s", u.Email)
	}
}

func TestCrearUsuario_EmailInvalido(t *testing.T) {
	router := nuevoRouterDePrueba()

	body := strings.NewReader(`{"nombre":"Carlos","email":"invalido"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/usuarios", body)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("esperaba status 422 por email inválido, obtuve %d", rec.Code)
	}
}

func TestRecomendaciones_UsaConcurrencia(t *testing.T) {
	router := nuevoRouterDePrueba()

	// prf-5 es el primer perfil creado por Seed() ("Ana").
	req := httptest.NewRequest(http.MethodGet, "/api/recomendaciones/prf-5?generos=terror", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("esperaba status 200, obtuve %d", rec.Code)
	}
	var lista []ContenidoDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &lista); err != nil {
		t.Fatalf("respuesta no es JSON válido: %v", err)
	}
	if len(lista) != 2 {
		t.Fatalf("esperaba 2 recomendaciones con género 'terror', obtuve %d", len(lista))
	}
}

func TestSalud(t *testing.T) {
	router := nuevoRouterDePrueba()

	req := httptest.NewRequest(http.MethodGet, "/api/salud", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("esperaba status 200, obtuve %d", rec.Code)
	}
}
