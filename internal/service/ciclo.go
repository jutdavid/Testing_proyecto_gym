package service

import (
	"atletismo-api/internal/models"
	"atletismo-api/internal/storage"
	"strings"
	"time"
)

type CicloService struct {
	repo storage.CicloRepository
}

func NuevoCicloService(repo storage.CicloRepository) *CicloService {
	return &CicloService{repo: repo}
}

func (s *CicloService) Listar() []models.CicloEntrenamiento {
	return s.repo.ListarCiclos()
}

func (s *CicloService) Obtener(id int) (models.CicloEntrenamiento, error) {
	c, ok := s.repo.BuscarCicloPorID(id)
	if !ok {
		return models.CicloEntrenamiento{}, ErrNoEncontrado
	}
	return c, nil
}

func (s *CicloService) Crear(c models.CicloEntrenamiento) (models.CicloEntrenamiento, error) {
	if err := validacionCiclo(c); err != nil {
		return models.CicloEntrenamiento{}, err
	}
	if c.FechaInicio.IsZero() {
		c.FechaInicio = time.Now()
	}
	return s.repo.CrearCiclo(c), nil
}

func (s *CicloService) Actualizar(id int, c models.CicloEntrenamiento) (models.CicloEntrenamiento, error) {
	if err := validacionCiclo(c); err != nil {
		return models.CicloEntrenamiento{}, err
	}
	actualizado, ok := s.repo.ActualizarCiclo(id, c)
	if !ok {
		return models.CicloEntrenamiento{}, ErrNoEncontrado
	}
	return actualizado, nil
}

func (s *CicloService) Borrar(id int) error {
	if !s.repo.BorrarCiclo(id) {
		return ErrNoEncontrado
	}
	return nil
}

func validacionCiclo(c models.CicloEntrenamiento) error {
	if c.AtletaID == 0 {
		return ErrAtletaIDObligatorio
	}
	if strings.TrimSpace(c.Estado) == "" {
		return ErrEstadoVacio
	}
	return nil
}
