package service

import (
	"atletismo-api/internal/models"
	"atletismo-api/internal/storage"
	"strings"
)

type LesionService struct {
	repo storage.LesionRepository
}

func NuevoLesionService(repo storage.LesionRepository) *LesionService {
	return &LesionService{repo: repo}
}

func (s *LesionService) Listar() []models.Lesion {
	return s.repo.ListarLesiones()
}

func (s *LesionService) Obtener(id int) (models.Lesion, error) {
	l, ok := s.repo.BuscarLesionPorID(id)
	if !ok {
		return models.Lesion{}, ErrNoEncontrado
	}
	return l, nil
}

func (s *LesionService) Crear(l models.Lesion) (models.Lesion, error) {
	if err := validacionLesion(l); err != nil {
		return models.Lesion{}, err
	}
	return s.repo.CrearLesion(l), nil
}

func (s *LesionService) Actualizar(id int, l models.Lesion) (models.Lesion, error) {
	if err := validacionLesion(l); err != nil {
		return models.Lesion{}, err
	}
	actualizado, ok := s.repo.ActualizarLesion(id, l)
	if !ok {
		return models.Lesion{}, ErrNoEncontrado
	}
	return actualizado, nil
}

func (s *LesionService) Borrar(id int) error {
	if !s.repo.BorrarLesion(id) {
		return ErrNoEncontrado
	}
	return nil
}

func validacionLesion(l models.Lesion) error {
	if l.AtletaID <= 0 {
		return ErrAtletaIDObligatorio
	}
	if strings.TrimSpace(l.Descripcion) == "" || strings.TrimSpace(l.Estado) == "" {
		return ErrDescripcionVacia
	}
	return nil
}
