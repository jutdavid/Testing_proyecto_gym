package storage

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"atletismo-api/internal/models"
)

// abrirDBPrueba abre una base de datos SQLite real, pero en memoria
// (":memory:"), exclusiva para este test. No deja archivos en disco
// y se descarta automáticamente al terminar el proceso de prueba.
func abrirDBPrueba(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("no se pudo abrir la base de datos en memoria: %v", err)
	}
	if err := db.AutoMigrate(&models.Entrenador{}); err != nil {
		t.Fatalf("falló AutoMigrate en la base de prueba: %v", err)
	}
	return db
}

// TestEntrenadorGORM_CrearYListar prueba el repositorio real (no un mock,
// no un fake): crea un entrenador contra SQLite real en memoria y verifica
// que BuscarPorID y ListarEntrenadores reflejen exactamente lo guardado.
func TestEntrenadorGORM_CrearYListar(t *testing.T) {
	db := abrirDBPrueba(t)
	repo := NuevoEntrenadorGORM(db)

	nuevo := models.Entrenador{
		Nombre:          "Carlos Mendoza",
		Especialidad:    "Velocidad",
		CapacidadMaxima: 10,
		CargaActual:     2.5,
	}

	creado := repo.CrearEntrenador(nuevo)
	if creado.ID == 0 {
		t.Fatal("se esperaba que GORM asignara un ID autogenerado al crear")
	}

	// Verifica que BuscarEntrenadorPorID refleje lo que se acaba de crear.
	encontrado, ok := repo.BuscarEntrenadorPorID(creado.ID)
	if !ok {
		t.Fatalf("se esperaba encontrar el entrenador con ID %d", creado.ID)
	}
	if encontrado.Nombre != "Carlos Mendoza" {
		t.Errorf("nombre esperado 'Carlos Mendoza', se obtuvo '%s'", encontrado.Nombre)
	}
	if encontrado.CapacidadMaxima != 10 {
		t.Errorf("capacidad_maxima esperada 10, se obtuvo %d", encontrado.CapacidadMaxima)
	}

	// Verifica que ListarEntrenadores también lo refleje.
	todos := repo.ListarEntrenadores()
	if len(todos) != 1 {
		t.Fatalf("se esperaba 1 entrenador en la lista, se obtuvieron %d", len(todos))
	}
	if todos[0].Nombre != "Carlos Mendoza" {
		t.Errorf("se esperaba que el primer entrenador listado fuera 'Carlos Mendoza', se obtuvo '%s'", todos[0].Nombre)
	}
}
