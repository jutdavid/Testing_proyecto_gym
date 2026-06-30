package models

// Entrenador representa a un profesional encargado de dirigir el
// entrenamiento de uno o varios atletas dentro del sistema.
type Entrenador struct {
	ID              int     `json:"id" gorm:"primaryKey"`
	Nombre          string  `json:"nombre" gorm:"not null"`
	Especialidad    string  `json:"especialidad"`
	CapacidadMaxima int     `json:"capacidad_maxima"`
	CargaActual     float64 `json:"carga_actual"`
}
