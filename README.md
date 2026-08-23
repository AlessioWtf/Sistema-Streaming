# Sistema de Gestión de Streaming

**Grupo:** Alessio Redrovan
**Asignatura:** Programación Orientada a Objetos
**Fecha:** 22 de agosto de 2026
**Repositorio:** https://github.com/AlessioWtf/Sistema-Streaming

## Objetivo del sistema

Sistema de gestión para una plataforma de streaming de video, que administra
usuarios, perfiles, catálogo de contenido (películas y series), suscripciones
y el historial de reproducción. El sistema **no tiene interfaz gráfica**: se
expone completamente como una **API REST** en JSON, para que cualquier
aplicación externa (web, móvil, otro backend) pueda conectarse a ella.

## Tecnología

- **Lenguaje:** Go 1.22
- **Librerías:** únicamente librería estándar de Go (`net/http`, `encoding/json`, `sync`)
- No requiere base de datos externa: los datos viven en memoria (`store/`) y
  se recargan con datos de ejemplo (`Seed()`) cada vez que se levanta el servidor.

## Estructura del proyecto

```
streaming-system/
  go.mod
  main.go                 -> arranca el servidor HTTP (puerto 8080)
  dominio/                -> entidades del negocio (encapsulación, interfaces, errores)
    usuario.go
    perfil.go
    contenido.go           (interfaz Contenido + Pelicula, Serie)
    suscripcion.go
    errores.go
    dominio_test.go
  servicios/
    recomendaciones.go     -> lógica concurrente (goroutines + canales)
    recomendaciones_test.go
  store/
    store.go                -> persistencia en memoria, segura para concurrencia (sync.RWMutex)
  api/
    router.go                -> registro de rutas (net/http, Go 1.22)
    dto.go                    -> serialización JSON del dominio
    response.go               -> helpers de respuesta/errores JSON
    handlers_catalogo.go
    handlers_usuarios.go
    handlers_perfiles.go
    handlers_suscripciones.go
    handlers_recomendaciones.go
    api_test.go
  cmd/demo/main.go          -> demo de consola de las Etapas 1 y 2 (opcional)
```

## Cómo ejecutar

```bash
go run .
```

El servidor queda escuchando en `http://localhost:8080` y se carga con datos
de ejemplo automáticamente. Cada endpoint se puede verificar **solo con la
ruta**, desde el navegador, `curl` o Postman — no hace falta frontend.

```bash
go test ./... -v      # corre todas las pruebas unitarias y de la API
go test ./... -race   # corre las pruebas verificando condiciones de carrera
```

## Endpoints disponibles

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/salud` | Verifica que el servidor está activo |
| GET | `/api/catalogo` | Lista todo el contenido (películas y series) |
| GET | `/api/catalogo/{id}` | Detalle de un contenido |
| POST | `/api/usuarios` | Crea un usuario (`{"nombre","email"}`) |
| GET | `/api/usuarios/{id}/perfiles` | Lista los perfiles de una cuenta |
| POST | `/api/usuarios/{id}/perfiles` | Crea un perfil (`{"nombre","tipo"}`) |
| POST | `/api/perfiles/{id}/historial` | Registra una visualización (`{"contenido_id","progreso_seg"}`) |
| GET | `/api/perfiles/{id}/historial` | Historial de un perfil |
| POST | `/api/suscripciones` | Crea una suscripción (`{"plan","precio","pantallas_simultaneas","meses"}`) |
| GET | `/api/suscripciones/{id}` | Consulta estado y vigencia |
| GET | `/api/recomendaciones/{perfilId}?generos=terror,drama` | Recomendaciones (usa goroutines + canales) |

## Conceptos de la asignatura aplicados

- **Unidad 1 — Fundamentos:** validaciones mediante funciones puras en los constructores del dominio.
- **Unidad 2 — Estructuras de datos y objetos:** `structs`, `slices` y `maps` en `dominio/` y `store/`.
- **Unidad 3 — POO:** encapsulación (getters/setters), manejo de errores propio, e interfaces con polimorfismo (`Contenido` implementada por `Pelicula` y `Serie`).
- **Unidad 4 — Concurrencia y Web:** `servicios/recomendaciones.go` usa una goroutine por género de interés y un canal para combinar resultados; `api/` expone el sistema como servicios web con serialización JSON y pruebas automatizadas.
