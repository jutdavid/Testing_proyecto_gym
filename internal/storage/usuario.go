package storage

import (
	"time"

	"gorm.io/gorm"

	"atletismo-api/internal/models"
)

// UsuarioRepository define las operaciones relacionadas con los usuarios.

type UsuarioGORM struct {
	db *gorm.DB
}

func NewUsuarioRepository(db *gorm.DB) *UsuarioGORM {
	return &UsuarioGORM{db: db}
}

func (r *UsuarioGORM) CrearUsuario(u models.Usuario) (models.Usuario, error) {
	u.CreadoEn = time.Now()
	if err := r.db.Create(&u).Error; err != nil {
		return models.Usuario{}, err
	}
	return u, nil
}

func (r *UsuarioGORM) BuscarUsuarioPorEmail(email string) (models.Usuario, bool) {
	var u models.Usuario
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		return models.Usuario{}, false
	}
	return u, true
}

var _ UsuarioRepository = (*UsuarioGORM)(nil)
