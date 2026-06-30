package service

import (
	"atletismo-api/internal/models"
	"atletismo-api/internal/storage"
	"strings"
	"time"
)

type CertificacionService struct {
	repo storage.CertificacionRepository
}

func NuevoCertificacionService(repo storage.CertificacionRepository) *CertificacionService {
	return &CertificacionService{repo: repo}
}

func (s *CertificacionService) Listar() []models.Certificacion {
	return s.repo.ListarCertificaciones()
}

func (s *CertificacionService) Obtener(id int) (models.Certificacion, error) {
	c, ok := s.repo.BuscarCertificacionPorID(id)
	if !ok {
		return models.Certificacion{}, ErrNoEncontrado
	}
	return c, nil
}

func (s *CertificacionService) Crear(c models.Certificacion) (models.Certificacion, error) {
	if err := validacionCertificacion(c); err != nil {
		return models.Certificacion{}, err
	}
	if c.FechaEmision.IsZero() {
		c.FechaEmision = time.Now()
	}
	return s.repo.CrearCertificacion(c), nil
}

func (s *CertificacionService) Borrar(id int) error {
	if !s.repo.BorrarCertificacion(id) {
		return ErrNoEncontrado
	}
	return nil
}

func validacionCertificacion(c models.Certificacion) error {
	if c.EntrenadorID <= 0 {
		return ErrEntrenadorIDInvalido
	}
	if strings.TrimSpace(c.Nombre) == "" {
		return ErrNombreVacio
	}
	return nil
}
