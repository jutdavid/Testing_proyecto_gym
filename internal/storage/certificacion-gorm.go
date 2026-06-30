package storage

import (
	"gorm.io/gorm"

	"atletismo-api/internal/models"
)

// CertificacionGORM implementa CertificacionRepository usando GORM sobre SQLite.
type CertificacionGORM struct {
	db *gorm.DB
}

func NuevoCertificacionGORM(db *gorm.DB) *CertificacionGORM {
	return &CertificacionGORM{db: db}
}

func (r *CertificacionGORM) ListarCertificaciones() []models.Certificacion {
	var certificaciones []models.Certificacion
	r.db.Find(&certificaciones)
	return certificaciones
}

func (r *CertificacionGORM) BuscarCertificacionPorID(id int) (models.Certificacion, bool) {
	var c models.Certificacion
	if err := r.db.First(&c, id).Error; err != nil {
		return models.Certificacion{}, false
	}
	return c, true
}

func (r *CertificacionGORM) CrearCertificacion(c models.Certificacion) models.Certificacion {
	r.db.Create(&c)
	return c
}

func (r *CertificacionGORM) ActualizarCertificacion(id int, datos models.Certificacion) (models.Certificacion, bool) {
	var existente models.Certificacion
	if err := r.db.First(&existente, id).Error; err != nil {
		return models.Certificacion{}, false
	}
	datos.ID = id
	r.db.Save(&datos)
	return datos, true
}

func (r *CertificacionGORM) BorrarCertificacion(id int) bool {
	res := r.db.Delete(&models.Certificacion{}, id)
	return res.RowsAffected > 0
}

// SembrarSiVacio inserta una certificación inicial solo si la tabla está vacía.
func (r *CertificacionGORM) SembrarSiVacio() {
	var n int64
	r.db.Model(&models.Certificacion{}).Count(&n)
	if n > 0 {
		return
	}

	cert := models.Certificacion{
		EntrenadorID: 1, Nombre: "Entrenador IAAF Nivel 2", Institucion: "World Athletics",
	}
	r.db.Create(&cert)
}

var _ CertificacionRepository = (*CertificacionGORM)(nil)
