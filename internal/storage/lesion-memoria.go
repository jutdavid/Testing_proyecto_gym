package storage

import "atletismo-api/internal/models"

func (m *Memoria) SeedLesiones() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.lesiones = []models.Lesion{
		{ID: 1, AtletaID: 1, Descripcion: "Esguince de tobillo", Gravedad: "Media", Estado: "Recuperacion"},
	}
	m.nextLesionID = 2
}

func (m *Memoria) ListarLesiones() []models.Lesion {
	m.mu.Lock()
	defer m.mu.Unlock()

	copia := make([]models.Lesion, len(m.lesiones))
	copy(copia, m.lesiones)
	return copia
}

func (m *Memoria) BuscarLesionPorID(id int) (models.Lesion, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, l := range m.lesiones {
		if l.ID == id {
			return l, true
		}
	}
	return models.Lesion{}, false
}

func (m *Memoria) CrearLesion(l models.Lesion) models.Lesion {
	m.mu.Lock()
	defer m.mu.Unlock()

	l.ID = m.nextLesionID
	m.nextLesionID++
	m.lesiones = append(m.lesiones, l)
	return l
}

func (m *Memoria) ActualizarLesion(id int, datos models.Lesion) (models.Lesion, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i, l := range m.lesiones {
		if l.ID == id {
			datos.ID = id
			m.lesiones[i] = datos
			return datos, true
		}
	}
	return models.Lesion{}, false
}

func (m *Memoria) BorrarLesion(id int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i, l := range m.lesiones {
		if l.ID == id {
			m.lesiones = append(m.lesiones[:i], m.lesiones[i+1:]...)
			return true
		}
	}
	return false
}
