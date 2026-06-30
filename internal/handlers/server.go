package handlers

import (
	"atletismo-api/internal/service"
)

// Server agrupa todos los servicios disponibles para los handlers HTTP.
type Server struct {
	Atletas         *service.AtletaService
	Entrenadores    *service.EntrenadorService
	Ciclos          *service.CicloService
	Lesiones        *service.LesionService
	Metricas        *service.MetricaService
	Microciclos     *service.MicrocicloService
	Evaluaciones    *service.EvaluacionService
	Horarios        *service.HorarioService
	Certificaciones *service.CertificacionService
	Auth            *service.AuthService
}

// NewServer construye un Server con inyección de dependencias de todos los servicios.
func NewServer(
	atletas *service.AtletaService,
	entrenadores *service.EntrenadorService,
	ciclos *service.CicloService,
	lesiones *service.LesionService,
	metricas *service.MetricaService,
	microciclos *service.MicrocicloService,
	evaluaciones *service.EvaluacionService,
	horarios *service.HorarioService,
	certificaciones *service.CertificacionService,
	auth *service.AuthService,
) *Server {
	return &Server{
		Atletas:         atletas,
		Entrenadores:    entrenadores,
		Ciclos:          ciclos,
		Lesiones:        lesiones,
		Metricas:        metricas,
		Microciclos:     microciclos,
		Evaluaciones:    evaluaciones,
		Horarios:        horarios,
		Certificaciones: certificaciones,
		Auth:            auth,
	}
}
