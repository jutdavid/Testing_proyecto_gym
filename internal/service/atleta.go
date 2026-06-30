package service

import (
	"atletismo-api/internal/models"
	"atletismo-api/internal/storage"
	"strings"
)

type AtletaService struct {
	repo storage.AtletaRepository
}

func NuevoAtletaService(repo storage.AtletaRepository) *AtletaService {
	return &AtletaService{repo: repo}
}

func (s *AtletaService) Listar() []models.Atleta {
	return s.repo.ListarAtletas()
}

func (s *AtletaService) Obtener(id int) (models.Atleta, error) {
	a, ok := s.repo.BuscarAtletaPorID(id)
	if !ok {
		return models.Atleta{}, ErrNoEncontrado
	}
	return a, nil
}

func (s *AtletaService) Crear(a models.Atleta) (models.Atleta, error) {
	if err := validacionAtleta(a); err != nil {
		return models.Atleta{}, err
	}
	return s.repo.CrearAtleta(a), nil
}

func (s *AtletaService) Actualizar(id int, a models.Atleta) (models.Atleta, error) {
	if err := validacionAtleta(a); err != nil {
		return models.Atleta{}, err
	}
	actualizado, ok := s.repo.ActualizarAtleta(id, a)
	if !ok {
		return models.Atleta{}, ErrNoEncontrado
	}
	return actualizado, nil
}

func (s *AtletaService) Borrar(id int) error {
	if !s.repo.BorrarAtleta(id) {
		return ErrNoEncontrado
	}
	return nil
}

func validacionAtleta(a models.Atleta) error {
	if strings.TrimSpace(a.Nombre) == "" {
		return ErrNombreVacio
	}
	if a.Peso < 0 {
		return ErrPesoNegativo
	}
	return nil
}
