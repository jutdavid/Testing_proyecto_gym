package service

import (
	"atletismo-api/internal/models"
	"atletismo-api/internal/storage"
	"strings"
)

type EntrenadorService struct {
	repo storage.EntrenadorRepository
}

func NuevoEntrenadorService(repo storage.EntrenadorRepository) *EntrenadorService {
	return &EntrenadorService{repo: repo}
}

func (s *EntrenadorService) Listar() []models.Entrenador {
	return s.repo.ListarEntrenadores()
}

func (s *EntrenadorService) Obtener(id int) (models.Entrenador, error) {
	e, ok := s.repo.BuscarEntrenadorPorID(id)
	if !ok {
		return models.Entrenador{}, ErrNoEncontrado
	}
	return e, nil
}

func (s *EntrenadorService) Crear(e models.Entrenador) (models.Entrenador, error) {
	if err := validacionEntrenador(e); err != nil {
		return models.Entrenador{}, err
	}
	return s.repo.CrearEntrenador(e), nil
}

func (s *EntrenadorService) Actualizar(id int, e models.Entrenador) (models.Entrenador, error) {
	if err := validacionEntrenador(e); err != nil {
		return models.Entrenador{}, err
	}
	actualizado, ok := s.repo.ActualizarEntrenador(id, e)
	if !ok {
		return models.Entrenador{}, ErrNoEncontrado
	}
	return actualizado, nil
}

func (s *EntrenadorService) Borrar(id int) error {
	if !s.repo.BorrarEntrenador(id) {
		return ErrNoEncontrado
	}
	return nil
}

func validacionEntrenador(e models.Entrenador) error {
	if strings.TrimSpace(e.Nombre) == "" {
		return ErrNombreVacio
	}
	if e.CapacidadMaxima <= 0 {
		return ErrCapacidadInvalida
	}
	if e.CargaActual < 0 {
		return ErrCargaNegativa
	}
	return nil
}
