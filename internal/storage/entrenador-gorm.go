package storage

import (
	"gorm.io/gorm"

	"atletismo-api/internal/models"
)

// EntrenadorGORM implementa EntrenadorRepository usando GORM sobre SQLite.
//
// Los métodos tienen exactamente las mismas firmas que los de Memoria,
// por eso el Server y los handlers no se enteran de cuál de los dos reciben.
type EntrenadorGORM struct {
	db *gorm.DB
}

// NuevoEntrenadorGORM envuelve una conexión *gorm.DB ya abierta y migrada.
func NuevoEntrenadorGORM(db *gorm.DB) *EntrenadorGORM {
	return &EntrenadorGORM{db: db}
}

func (r *EntrenadorGORM) ListarEntrenadores() []models.Entrenador {
	var entrenadores []models.Entrenador
	r.db.Find(&entrenadores)
	return entrenadores
}

func (r *EntrenadorGORM) BuscarEntrenadorPorID(id int) (models.Entrenador, bool) {
	var e models.Entrenador
	if err := r.db.First(&e, id).Error; err != nil {
		return models.Entrenador{}, false
	}
	return e, true
}

func (r *EntrenadorGORM) CrearEntrenador(e models.Entrenador) models.Entrenador {
	r.db.Create(&e) // GORM rellena el ID autogenerado en &e
	return e
}

func (r *EntrenadorGORM) ActualizarEntrenador(id int, datos models.Entrenador) (models.Entrenador, bool) {
	var existente models.Entrenador
	if err := r.db.First(&existente, id).Error; err != nil {
		return models.Entrenador{}, false
	}
	datos.ID = id
	r.db.Save(&datos)
	return datos, true
}

func (r *EntrenadorGORM) BorrarEntrenador(id int) bool {
	res := r.db.Delete(&models.Entrenador{}, id)
	return res.RowsAffected > 0
}

// SembrarSiVacio inserta entrenadores iniciales solo si la tabla está vacía.
// Así no duplicamos datos en cada arranque del servidor.
func (r *EntrenadorGORM) SembrarSiVacio() {
	var n int64
	r.db.Model(&models.Entrenador{}).Count(&n)
	if n > 0 {
		return
	}

	entrenadores := []models.Entrenador{
		{Nombre: "Carlos Mendoza", Especialidad: "Velocidad", CapacidadMaxima: 10, CargaActual: 2.5},
		{Nombre: "Ana Ríos", Especialidad: "Resistencia", CapacidadMaxima: 8, CargaActual: 3.0},
		{Nombre: "Luis Paredes", Especialidad: "Fuerza", CapacidadMaxima: 6, CargaActual: 1.5},
	}
	r.db.Create(&entrenadores)
}

// Chequeo en tiempo de compilación: EntrenadorGORM debe cumplir EntrenadorRepository.
var _ EntrenadorRepository = (*EntrenadorGORM)(nil)
