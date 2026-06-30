package models

// HorarioAtencion define las franjas en las que el entrenador está disponible.
type HorarioAtencion struct {
	ID           int    `json:"id" gorm:"primaryKey"`
	EntrenadorID int    `json:"entrenador_id" gorm:"not null"`
	DiaSemana    string `json:"dia_semana" gorm:"not null"`
	HoraInicio   string `json:"hora_inicio" gorm:"not null"`
	HoraFin      string `json:"hora_fin" gorm:"not null"`
}
