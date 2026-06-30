package service

import (
	"atletismo-api/internal/models"
	"atletismo-api/internal/storage"
	"strings"
	"time"
)

type MicrocicloService struct {
	repo storage.MicrocicloRepository
}

func NuevoMicrocicloService(repo storage.MicrocicloRepository) *MicrocicloService {
	return &MicrocicloService{repo: repo}
}

func (s *MicrocicloService) Listar() []models.Microciclo {
	return s.repo.ListarMicrociclos()
}

func (s *MicrocicloService) Obtener(id int) (models.Microciclo, error) {
	mc, ok := s.repo.BuscarMicrocicloPorID(id)
	if !ok {
		return models.Microciclo{}, ErrNoEncontrado
	}
	return mc, nil
}

func (s *MicrocicloService) Crear(mc models.Microciclo) (models.Microciclo, error) {
	if err := validacionMicrociclo(mc); err != nil {
		return models.Microciclo{}, err
	}
	if mc.FechaInicio.IsZero() {
		mc.FechaInicio = time.Now()
	}
	return s.repo.CrearMicrociclo(mc), nil
}

func (s *MicrocicloService) Borrar(id int) error {
	if !s.repo.BorrarMicrociclo(id) {
		return ErrNoEncontrado
	}
	return nil
}

func validacionMicrociclo(mc models.Microciclo) error {
	if mc.CicloEntrenamientoID <= 0 {
		return ErrCicloIDObligatorio
	}
	if strings.TrimSpace(mc.EnfoqueEspecifico) == "" {
		return ErrEnfoqueVacio
	}
	if mc.NumeroSemana <= 0 {
		return ErrSemanaInvalida
	}
	return nil
}
