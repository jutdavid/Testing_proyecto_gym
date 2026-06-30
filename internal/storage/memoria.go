// Package storage gestiona el almacenamiento en memoria del sistema de atletismo.
package storage

import (
	"sync"

	"atletismo-api/internal/models"
)

// Memoria es un almacén unificado del sistema de atletismo.
type Memoria struct {
	atletas      []models.Atleta
	nextAtletaID int

	entrenadores     []models.Entrenador
	nextEntrenadorID int

	ciclos      []models.CicloEntrenamiento
	nextCicloID int

	lesiones     []models.Lesion
	nextLesionID int

	metricasFisicas []models.MetricaFisica
	nextMetricaID   int

	microciclos      []models.Microciclo
	nextMicrocicloID int

	evaluaciones     []models.EvaluacionCiclo
	nextEvaluacionID int

	horarios      []models.HorarioAtencion
	nextHorarioID int

	certificaciones []models.Certificacion
	nextCertID      int

	mu sync.Mutex
}

// NuevaMemoria crea un almacén vacío y listo para usar.
func NuevaMemoria() *Memoria {
	return &Memoria{
		atletas:          []models.Atleta{},
		nextAtletaID:     1,
		entrenadores:     []models.Entrenador{},
		nextEntrenadorID: 1,
		ciclos:           []models.CicloEntrenamiento{},
		nextCicloID:      1,
		lesiones:         []models.Lesion{},
		nextLesionID:     1,
		metricasFisicas:  []models.MetricaFisica{},
		nextMetricaID:    1,
		microciclos:      []models.Microciclo{},
		nextMicrocicloID: 1,
		evaluaciones:     []models.EvaluacionCiclo{},
		nextEvaluacionID: 1,
		horarios:         []models.HorarioAtencion{},
		nextHorarioID:    1,
		certificaciones:  []models.Certificacion{},
		nextCertID:       1,
	}
}
