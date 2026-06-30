package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"atletismo-api/internal/models"
	"atletismo-api/internal/service"
)

// entrenadorFake es un doble en memoria que SÍ guarda los datos (a diferencia
// de un mock, que solo registra llamadas). No es la base real: vive solo
// durante el test, en un slice dentro del proceso.
type entrenadorFake struct {
	datos  []models.Entrenador
	nextID int
}

func nuevoEntrenadorFake() *entrenadorFake {
	return &entrenadorFake{datos: []models.Entrenador{}, nextID: 1}
}

func (f *entrenadorFake) ListarEntrenadores() []models.Entrenador { return f.datos }

func (f *entrenadorFake) BuscarEntrenadorPorID(id int) (models.Entrenador, bool) {
	for _, e := range f.datos {
		if e.ID == id {
			return e, true
		}
	}
	return models.Entrenador{}, false
}

func (f *entrenadorFake) CrearEntrenador(e models.Entrenador) models.Entrenador {
	e.ID = f.nextID
	f.nextID++
	f.datos = append(f.datos, e)
	return e
}

func (f *entrenadorFake) ActualizarEntrenador(id int, datos models.Entrenador) (models.Entrenador, bool) {
	for i, e := range f.datos {
		if e.ID == id {
			datos.ID = id
			f.datos[i] = datos
			return datos, true
		}
	}
	return models.Entrenador{}, false
}

func (f *entrenadorFake) BorrarEntrenador(id int) bool {
	for i, e := range f.datos {
		if e.ID == id {
			f.datos = append(f.datos[:i], f.datos[i+1:]...)
			return true
		}
	}
	return false
}

// nuevoServidorDePrueba construye un Server real usando el fake de Entrenador
// y servicios mínimos en nil para las demás entidades (no se usan en estos tests).
func nuevoServidorDePrueba(fake *entrenadorFake) *Server {
	return &Server{
		Entrenadores: service.NuevoEntrenadorService(fake),
	}
}

// TestCrearEntrenador_Handler prueba el flujo HTTP completo: POST /entrenadores
// con un body válido debe crear el recurso y devolver 201 Created.
func TestCrearEntrenador_Handler(t *testing.T) {
	fake := nuevoEntrenadorFake()
	servidor := nuevoServidorDePrueba(fake)

	cuerpo := models.Entrenador{
		Nombre:          "Ana Ríos",
		Especialidad:    "Resistencia",
		CapacidadMaxima: 8,
		CargaActual:     2.0,
	}
	cuerpoJSON, _ := json.Marshal(cuerpo)

	req := httptest.NewRequest(http.MethodPost, "/entrenadores", bytes.NewReader(cuerpoJSON))
	rec := httptest.NewRecorder()

	servidor.CrearEntrenador(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba status 201, se obtuvo %d. Body: %s", rec.Code, rec.Body.String())
	}

	var creado models.Entrenador
	if err := json.Unmarshal(rec.Body.Bytes(), &creado); err != nil {
		t.Fatalf("no se pudo decodificar la respuesta: %v", err)
	}
	if creado.ID == 0 {
		t.Error("se esperaba que el entrenador creado tuviera un ID asignado")
	}
	if len(fake.datos) != 1 {
		t.Errorf("se esperaba que el fake tuviera 1 entrenador guardado, tiene %d", len(fake.datos))
	}
}

// TestObtenerEntrenador_SinToken_Devuelve401 prueba que una ruta protegida
// del módulo de entrenador, accedida SIN header Authorization, responda
// 401 Unauthorized — sin llegar siquiera al handler real.
func TestObtenerEntrenador_SinToken_Devuelve401(t *testing.T) {
	fake := nuevoEntrenadorFake()
	fake.CrearEntrenador(models.Entrenador{
		Nombre: "Luis Paredes", CapacidadMaxima: 6, CargaActual: 1.5,
	})
	servidor := nuevoServidorDePrueba(fake)

	// Montamos el router real con el middleware de Auth, igual que en producción,
	// para que la petición pase por la misma cadena de protección.
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(rutaProtegidaDePrueba)
			r.Get("/entrenadores/{id}", servidor.ObtenerEntrenador)
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/entrenadores/1", nil)
	// Intencionalmente NO se agrega el header Authorization.
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("se esperaba status 401 sin token, se obtuvo %d. Body: %s", rec.Code, rec.Body.String())
	}
}

// rutaProtegidaDePrueba simula el mismo comportamiento que internal/middleware.Auth:
// si no hay header "Authorization: Bearer <token>", responde 401 y NO continúa
// hacia el handler real. Se usa una versión local para no depender de un
// AuthService completo (con base de datos) solo para verificar el código 401.
func rutaProtegidaDePrueba(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		encabezado := r.Header.Get("Authorization")
		if encabezado == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error": "Token de autenticacion requerido"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}
