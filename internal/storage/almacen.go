package storage

import "atletismo-api/internal/models"

// Almacen define QUÉ sabe hacer un almacén del sistema de atletismo,
// sin decir CÓMO. Memoria (slices) cumple esta interfaz sin cambios.
// El Server depende de esta interfaz, no de una implementación concreta.

type AtletaRepository interface {
	ListarAtletas() []models.Atleta
	BuscarAtletaPorID(id int) (models.Atleta, bool)
	CrearAtleta(a models.Atleta) models.Atleta
	ActualizarAtleta(id int, datos models.Atleta) (models.Atleta, bool)
	BorrarAtleta(id int) bool
}

type EntrenadorRepository interface {
	ListarEntrenadores() []models.Entrenador
	BuscarEntrenadorPorID(id int) (models.Entrenador, bool)
	CrearEntrenador(e models.Entrenador) models.Entrenador
	ActualizarEntrenador(id int, datos models.Entrenador) (models.Entrenador, bool)
	BorrarEntrenador(id int) bool
}

type CicloRepository interface {
	ListarCiclos() []models.CicloEntrenamiento
	BuscarCicloPorID(id int) (models.CicloEntrenamiento, bool)
	CrearCiclo(c models.CicloEntrenamiento) models.CicloEntrenamiento
	ActualizarCiclo(id int, datos models.CicloEntrenamiento) (models.CicloEntrenamiento, bool)
	BorrarCiclo(id int) bool
}

type LesionRepository interface {
	ListarLesiones() []models.Lesion
	BuscarLesionPorID(id int) (models.Lesion, bool)
	CrearLesion(l models.Lesion) models.Lesion
	ActualizarLesion(id int, datos models.Lesion) (models.Lesion, bool)
	BorrarLesion(id int) bool
}

type MetricaRepository interface {
	ListarMetricas() []models.MetricaFisica
	BuscarMetricaPorID(id int) (models.MetricaFisica, bool)
	CrearMetrica(m models.MetricaFisica) models.MetricaFisica
	ActualizarMetrica(id int, datos models.MetricaFisica) (models.MetricaFisica, bool)
	BorrarMetrica(id int) bool
}

type MicrocicloRepository interface {
	ListarMicrociclos() []models.Microciclo
	BuscarMicrocicloPorID(id int) (models.Microciclo, bool)
	CrearMicrociclo(mc models.Microciclo) models.Microciclo
	ActualizarMicrociclo(id int, datos models.Microciclo) (models.Microciclo, bool)
	BorrarMicrociclo(id int) bool
}

type EvaluacionRepository interface {
	ListarEvaluaciones() []models.EvaluacionCiclo
	BuscarEvaluacionPorID(id int) (models.EvaluacionCiclo, bool)
	CrearEvaluacion(ev models.EvaluacionCiclo) models.EvaluacionCiclo
	ActualizarEvaluacion(id int, datos models.EvaluacionCiclo) (models.EvaluacionCiclo, bool)
	BorrarEvaluacion(id int) bool
}

type HorarioRepository interface {
	ListarHorarios() []models.HorarioAtencion
	BuscarHorarioPorID(id int) (models.HorarioAtencion, bool)
	CrearHorario(h models.HorarioAtencion) models.HorarioAtencion
	ActualizarHorario(id int, datos models.HorarioAtencion) (models.HorarioAtencion, bool)
	BorrarHorario(id int) bool
}

type CertificacionRepository interface {
	ListarCertificaciones() []models.Certificacion
	BuscarCertificacionPorID(id int) (models.Certificacion, bool)
	CrearCertificacion(c models.Certificacion) models.Certificacion
	ActualizarCertificacion(id int, datos models.Certificacion) (models.Certificacion, bool)
	BorrarCertificacion(id int) bool
}

type UsuarioRepository interface {
	CrearUsuario(u models.Usuario) (models.Usuario, error)
	BuscarUsuarioPorEmail(email string) (models.Usuario, bool)
}

type Almacen interface {
	AtletaRepository
	EntrenadorRepository
	CicloRepository
	LesionRepository
	MetricaRepository
	MicrocicloRepository
	EvaluacionRepository
	HorarioRepository
	CertificacionRepository
}

// Chequeo en tiempo de compilación: si Memoria dejara de cumplir Almacen,
// el proyecto NO compila.
var _ Almacen = (*Memoria)(nil)
