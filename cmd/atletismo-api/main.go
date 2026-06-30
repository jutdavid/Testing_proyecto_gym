// Command atletismo-api arranca el servidor HTTP del sistema de atletismo.
package main

import (
	"log"
	"net/http"

	"github.com/glebarez/sqlite" // driver GORM (pure-Go)
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"gorm.io/gorm"

	"atletismo-api/internal/handlers"
	"atletismo-api/internal/middleware"
	"atletismo-api/internal/models"
	"atletismo-api/internal/service"
	"atletismo-api/internal/storage"
)

func main() {
	// 1. GORM es el dueño del esquema para tu módulo (Entrenador, Horario,
	// Certificacion) y para Usuario: abre la DB y migra.
	gdb, err := gorm.Open(sqlite.Open("atletismo.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("no se pudo abrir la base de datos: ", err)
	}
	if err := gdb.AutoMigrate(
		&models.Usuario{},
		&models.Entrenador{},
		&models.HorarioAtencion{},
		&models.Certificacion{},
	); err != nil {
		log.Fatal("falló AutoMigrate: ", err)
	}

	// 2. Repositorios GORM para tu módulo.
	entrenadorRepo := storage.NuevoEntrenadorGORM(gdb)
	horarioRepo := storage.NuevoHorarioGORM(gdb)
	certificacionRepo := storage.NuevoCertificacionGORM(gdb)

	// Datos iniciales: solo se insertan si las tablas están vacías.
	// Entrenador va primero porque horario y certificacion dependen de su ID.
	entrenadorRepo.SembrarSiVacio()
	horarioRepo.SembrarSiVacio()
	certificacionRepo.SembrarSiVacio()

	// 3. Almacén en memoria para el resto de entidades del dominio
	// (atleta, ciclo, lesion, metrica, microciclo, evaluacion).
	almacen := storage.NuevaMemoria()
	almacen.SeedAtletas()
	almacen.SeedCiclos()
	almacen.SeedLesiones()
	almacen.SeedMetricas()
	almacen.SeedMicrociclos()
	almacen.SeedEvaluaciones()

	// 4. Servicios con inyección de dependencias.
	usuarioRepo := storage.NewUsuarioRepository(gdb)
	authService := service.NuevoAuthService(usuarioRepo)
	atletaService := service.NuevoAtletaService(almacen)
	entrenadorService := service.NuevoEntrenadorService(entrenadorRepo)
	cicloService := service.NuevoCicloService(almacen)
	lesionService := service.NuevoLesionService(almacen)
	metricaService := service.NuevoMetricaService(almacen)
	microcicloService := service.NuevoMicrocicloService(almacen)
	evaluacionService := service.NuevoEvaluacionService(almacen)
	horarioService := service.NuevoHorarioService(horarioRepo)
	certificacionService := service.NuevoCertificacionService(certificacionRepo)

	servidor := handlers.NewServer(
		atletaService,
		entrenadorService,
		cicloService,
		lesionService,
		metricaService,
		microcicloService,
		evaluacionService,
		horarioService,
		certificacionService,
		authService,
	)

	// 4. Router + middleware.
	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(middleware.CORS)

	// 5. Rutas versionadas /api/v1/.
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/registrar", servidor.Registrar)
		r.Post("/auth/login", servidor.Login)

		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(authService))

			// Entrenadores CRUD
			r.Get("/entrenadores", servidor.ListarEntrenadores)
			r.Post("/entrenadores", servidor.CrearEntrenador)
			r.Get("/entrenadores/{id}", servidor.ObtenerEntrenador)
			r.Put("/entrenadores/{id}", servidor.ActualizarEntrenador)
			r.Delete("/entrenadores/{id}", servidor.BorrarEntrenador)

			// Atletas CRUD
			r.Get("/atletas", servidor.ListarAtletas)
			r.Post("/atletas", servidor.CrearAtleta)
			r.Get("/atletas/{id}", servidor.ObtenerAtleta)
			r.Put("/atletas/{id}", servidor.ActualizarAtleta)
			r.Delete("/atletas/{id}", servidor.BorrarAtleta)

			// Ciclos de entrenamiento CRUD
			r.Get("/ciclos", servidor.ListarCiclos)
			r.Post("/ciclos", servidor.CrearCiclo)
			r.Get("/ciclos/{id}", servidor.ObtenerCiclo)
			r.Put("/ciclos/{id}", servidor.ActualizarCiclo)
			r.Delete("/ciclos/{id}", servidor.BorrarCiclo)

			// Lesiones CRUD
			r.Get("/lesiones", servidor.ListarLesiones)
			r.Post("/lesiones", servidor.CrearLesion)
			r.Get("/lesiones/{id}", servidor.ObtenerLesion)
			r.Put("/lesiones/{id}", servidor.ActualizarLesion)
			r.Delete("/lesiones/{id}", servidor.BorrarLesion)

			// Métricas Físicas CRUD
			r.Get("/metricas", servidor.ListarMetricas)
			r.Post("/metricas", servidor.CrearMetrica)
			r.Get("/metricas/{id}", servidor.ObtenerMetrica)
			r.Delete("/metricas/{id}", servidor.BorrarMetrica)

			// Microciclos CRUD
			r.Get("/microciclos", servidor.ListarMicrociclos)
			r.Post("/microciclos", servidor.CrearMicrociclo)
			r.Get("/microciclos/{id}", servidor.ObtenerMicrociclo)
			r.Delete("/microciclos/{id}", servidor.BorrarMicrociclo)

			// Evaluaciones de Ciclo CRUD
			r.Get("/evaluaciones", servidor.ListarEvaluaciones)
			r.Post("/evaluaciones", servidor.CrearEvaluacion)
			r.Get("/evaluaciones/{id}", servidor.ObtenerEvaluacion)
			r.Delete("/evaluaciones/{id}", servidor.BorrarEvaluacion)

			// Horarios de Atención CRUD
			r.Get("/horarios", servidor.ListarHorarios)
			r.Post("/horarios", servidor.CrearHorario)
			r.Get("/horarios/{id}", servidor.ObtenerHorario)
			r.Delete("/horarios/{id}", servidor.BorrarHorario)

			// Certificaciones CRUD
			r.Get("/certificaciones", servidor.ListarCertificaciones)
			r.Post("/certificaciones", servidor.CrearCertificacion)
			r.Get("/certificaciones/{id}", servidor.ObtenerCertificacion)
			r.Delete("/certificaciones/{id}", servidor.BorrarCertificacion)
		})
	})

	log.Println("Servidor escuchando en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
