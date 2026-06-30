package service

import (
	"atletismo-api/internal/models"
	"atletismo-api/internal/storage"
	"strings"
)

type HorarioService struct {
	repo storage.HorarioRepository
}

func NuevoHorarioService(repo storage.HorarioRepository) *HorarioService {
	return &HorarioService{repo: repo}
}

func (s *HorarioService) Listar() []models.HorarioAtencion {
	return s.repo.ListarHorarios()
}

func (s *HorarioService) Obtener(id int) (models.HorarioAtencion, error) {
	h, ok := s.repo.BuscarHorarioPorID(id)
	if !ok {
		return models.HorarioAtencion{}, ErrNoEncontrado
	}
	return h, nil
}

func (s *HorarioService) Crear(h models.HorarioAtencion) (models.HorarioAtencion, error) {
	if err := validacionHorario(h); err != nil {
		return models.HorarioAtencion{}, err
	}
	return s.repo.CrearHorario(h), nil
}

func (s *HorarioService) Borrar(id int) error {
	if !s.repo.BorrarHorario(id) {
		return ErrNoEncontrado
	}
	return nil
}

func validacionHorario(h models.HorarioAtencion) error {
	if h.EntrenadorID <= 0 {
		return ErrEntrenadorIDInvalido
	}
	if strings.TrimSpace(h.DiaSemana) == "" || strings.TrimSpace(h.HoraInicio) == "" || strings.TrimSpace(h.HoraFin) == "" {
		return ErrHorarioIncompleto
	}
	return nil
}
