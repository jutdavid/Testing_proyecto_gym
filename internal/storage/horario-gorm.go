package storage

import (
	"gorm.io/gorm"

	"atletismo-api/internal/models"
)

// HorarioGORM implementa HorarioRepository usando GORM sobre SQLite.
type HorarioGORM struct {
	db *gorm.DB
}

func NuevoHorarioGORM(db *gorm.DB) *HorarioGORM {
	return &HorarioGORM{db: db}
}

func (r *HorarioGORM) ListarHorarios() []models.HorarioAtencion {
	var horarios []models.HorarioAtencion
	r.db.Find(&horarios)
	return horarios
}

func (r *HorarioGORM) BuscarHorarioPorID(id int) (models.HorarioAtencion, bool) {
	var h models.HorarioAtencion
	if err := r.db.First(&h, id).Error; err != nil {
		return models.HorarioAtencion{}, false
	}
	return h, true
}

func (r *HorarioGORM) CrearHorario(h models.HorarioAtencion) models.HorarioAtencion {
	r.db.Create(&h)
	return h
}

func (r *HorarioGORM) ActualizarHorario(id int, datos models.HorarioAtencion) (models.HorarioAtencion, bool) {
	var existente models.HorarioAtencion
	if err := r.db.First(&existente, id).Error; err != nil {
		return models.HorarioAtencion{}, false
	}
	datos.ID = id
	r.db.Save(&datos)
	return datos, true
}

func (r *HorarioGORM) BorrarHorario(id int) bool {
	res := r.db.Delete(&models.HorarioAtencion{}, id)
	return res.RowsAffected > 0
}

// SembrarSiVacio inserta un horario inicial solo si la tabla está vacía.
func (r *HorarioGORM) SembrarSiVacio() {
	var n int64
	r.db.Model(&models.HorarioAtencion{}).Count(&n)
	if n > 0 {
		return
	}

	horario := models.HorarioAtencion{
		EntrenadorID: 1, DiaSemana: "Lunes", HoraInicio: "08:00", HoraFin: "12:00",
	}
	r.db.Create(&horario)
}

var _ HorarioRepository = (*HorarioGORM)(nil)
