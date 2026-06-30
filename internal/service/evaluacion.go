package service

import (
	"atletismo-api/internal/models"
	"atletismo-api/internal/storage"
	"strings"
	"time"
)

type EvaluacionService struct {
	repo storage.EvaluacionRepository
}

func NuevoEvaluacionService(repo storage.EvaluacionRepository) *EvaluacionService {
	return &EvaluacionService{repo: repo}
}

func (s *EvaluacionService) Listar() []models.EvaluacionCiclo {
	return s.repo.ListarEvaluaciones()
}

func (s *EvaluacionService) Obtener(id int) (models.EvaluacionCiclo, error) {
	ev, ok := s.repo.BuscarEvaluacionPorID(id)
	if !ok {
		return models.EvaluacionCiclo{}, ErrNoEncontrado
	}
	return ev, nil
}

func (s *EvaluacionService) Crear(ev models.EvaluacionCiclo) (models.EvaluacionCiclo, error) {
	if err := validacionEvaluacion(ev); err != nil {
		return models.EvaluacionCiclo{}, err
	}
	if ev.FechaEvaluacion.IsZero() {
		ev.FechaEvaluacion = time.Now()
	}
	return s.repo.CrearEvaluacion(ev), nil
}

func (s *EvaluacionService) Borrar(id int) error {
	if !s.repo.BorrarEvaluacion(id) {
		return ErrNoEncontrado
	}
	return nil
}

func validacionEvaluacion(ev models.EvaluacionCiclo) error {
	if ev.CicloEntrenamientoID <= 0 {
		return ErrCicloIDObligatorio
	}
	if ev.NivelFatiga < 1 || ev.NivelFatiga > 10 {
		return ErrFatigaFueraDeRango
	}
	if strings.TrimSpace(ev.Comentarios) == "" {
		return ErrComentariosVacios
	}
	return nil
}
