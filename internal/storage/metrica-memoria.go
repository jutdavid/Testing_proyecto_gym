package storage

import "atletismo-api/internal/models"

func (m *Memoria) SeedMetricas() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.metricasFisicas = []models.MetricaFisica{
		{ID: 1, AtletaID: 1, PorcentajeGrasa: 12.4, MasaMuscular: 61.2},
		{ID: 2, AtletaID: 2, PorcentajeGrasa: 18.5, MasaMuscular: 45.0},
	}
	m.nextMetricaID = 3
}

func (m *Memoria) ListarMetricas() []models.MetricaFisica {
	m.mu.Lock()
	defer m.mu.Unlock()

	copia := make([]models.MetricaFisica, len(m.metricasFisicas))
	copy(copia, m.metricasFisicas)
	return copia
}

func (m *Memoria) BuscarMetricaPorID(id int) (models.MetricaFisica, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, mf := range m.metricasFisicas {
		if mf.ID == id {
			return mf, true
		}
	}
	return models.MetricaFisica{}, false
}

func (m *Memoria) CrearMetrica(mf models.MetricaFisica) models.MetricaFisica {
	m.mu.Lock()
	defer m.mu.Unlock()

	mf.ID = m.nextMetricaID
	m.nextMetricaID++
	m.metricasFisicas = append(m.metricasFisicas, mf)
	return mf
}

func (m *Memoria) ActualizarMetrica(id int, datos models.MetricaFisica) (models.MetricaFisica, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i, mf := range m.metricasFisicas {
		if mf.ID == id {
			datos.ID = id
			m.metricasFisicas[i] = datos
			return datos, true
		}
	}
	return models.MetricaFisica{}, false
}

func (m *Memoria) BorrarMetrica(id int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i, mf := range m.metricasFisicas {
		if mf.ID == id {
			m.metricasFisicas = append(m.metricasFisicas[:i], m.metricasFisicas[i+1:]...)
			return true
		}
	}
	return false
}
