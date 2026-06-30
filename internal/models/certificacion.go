package models

import "time"

// Certificacion representa un título, curso o aval técnico del entrenador.
// EntrenadorID referencia al Entrenador que posee la certificación.
type Certificacion struct {
	ID           int       `json:"id" gorm:"primaryKey"`
	EntrenadorID int       `json:"entrenador_id" gorm:"not null"`
	Nombre       string    `json:"nombre" gorm:"not null"`
	Institucion  string    `json:"institucion"`
	FechaEmision time.Time `json:"fecha_emision"`
}
