package service

import (
	"testing"

	"atletismo-api/internal/models"
)

// entrenadorRepoMock es un doble de prueba que implementa EntrenadorRepository
// SIN tocar ninguna base de datos real ni memoria persistente. Solo registra
// si alguno de sus métodos fue llamado, para verificar que el service nunca
// delega al repositorio cuando los datos son inválidos.
type entrenadorRepoMock struct {
	crearFueLlamado bool
}

func (m *entrenadorRepoMock) ListarEntrenadores() []models.Entrenador { return nil }

func (m *entrenadorRepoMock) BuscarEntrenadorPorID(id int) (models.Entrenador, bool) {
	return models.Entrenador{}, false
}

func (m *entrenadorRepoMock) CrearEntrenador(e models.Entrenador) models.Entrenador {
	m.crearFueLlamado = true
	e.ID = 1
	return e
}

func (m *entrenadorRepoMock) ActualizarEntrenador(id int, datos models.Entrenador) (models.Entrenador, bool) {
	return models.Entrenador{}, false
}

func (m *entrenadorRepoMock) BorrarEntrenador(id int) bool { return false }

// TestCrearEntrenador_RechazaCapacidadInvalida prueba una regla de negocio real:
// un entrenador con capacidad_maxima <= 0 debe ser rechazado por el service,
// y la creación NO debe llegar nunca al repositorio.
func TestCrearEntrenador_RechazaCapacidadInvalida(t *testing.T) {
	mock := &entrenadorRepoMock{}
	servicio := NuevoEntrenadorService(mock)

	entrenadorInvalido := models.Entrenador{
		Nombre:          "Carlos Mendoza",
		Especialidad:    "Velocidad",
		CapacidadMaxima: 0, // regla de negocio: debe ser > 0
		CargaActual:     1.0,
	}

	_, err := servicio.Crear(entrenadorInvalido)

	if err == nil {
		t.Fatal("se esperaba un error por capacidad_maxima inválida, pero no se devolvió ninguno")
	}
	if err != ErrCapacidadInvalida {
		t.Errorf("se esperaba ErrCapacidadInvalida, se obtuvo: %v", err)
	}
	if mock.crearFueLlamado {
		t.Error("el repositorio NO debía ser llamado: un dato inválido no debe llegar al repository")
	}
}
