// Package models define las entidades del dominio atletismo.
package models

// Atleta representa un atleta registrado en el sistema.
//
// CoachID referencia el ID de un Entrenador por numero.
type Atleta struct {
	ID                  int     `json:"id" gorm:"primaryKey"`
	Nombre              string  `json:"nombre" gorm:"not null"`
	MetodologiaObjetivo string  `json:"metodologia_objetivo"`
	Peso                float64 `json:"peso"`
	CoachID             int     `json:"coach_id"`
}
