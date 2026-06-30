package service

import (
	"atletismo-api/internal/models"
	"atletismo-api/internal/storage"
	"time"
)

type MetricaService struct {
	repo storage.MetricaRepository
}

func NuevoMetricaService(repo storage.MetricaRepository) *MetricaService {
	return &MetricaService{repo: repo}
}

func (s *MetricaService) Listar() []models.MetricaFisica {
	return s.repo.ListarMetricas()
}

func (s *MetricaService) Obtener(id int) (models.MetricaFisica, error) {
	mf, ok := s.repo.BuscarMetricaPorID(id)
	if !ok {
		return models.MetricaFisica{}, ErrNoEncontrado
	}
	return mf, nil
}

func (s *MetricaService) Crear(mf models.MetricaFisica) (models.MetricaFisica, error) {
	if err := validacionMetrica(mf); err != nil {
		return models.MetricaFisica{}, err
	}
	if mf.FechaMedicion.IsZero() {
		mf.FechaMedicion = time.Now()
	}
	return s.repo.CrearMetrica(mf), nil
}

func (s *MetricaService) Borrar(id int) error {
	if !s.repo.BorrarMetrica(id) {
		return ErrNoEncontrado
	}
	return nil
}

func validacionMetrica(mf models.MetricaFisica) error {
	if mf.AtletaID <= 0 {
		return ErrAtletaIDObligatorio
	}
	if mf.PorcentajeGrasa < 0 || mf.MasaMuscular < 0 {
		return ErrMetricaNegativa
	}
	return nil
}
