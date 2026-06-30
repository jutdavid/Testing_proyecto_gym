package service

import "errors"

var (
	ErrNombreVacio           = errors.New("el campo nombre es obligatorio")
	ErrPesoNegativo          = errors.New("el peso no puede ser negativo")
	ErrCapacidadInvalida     = errors.New("capacidad_maxima debe ser mayor a 0")
	ErrCargaNegativa         = errors.New("carga_actual no puede ser negativa")
	ErrAtletaIDObligatorio   = errors.New("el campo atleta_id es obligatorio")
	ErrEstadoVacio           = errors.New("el campo estado es obligatorio")
	ErrMetricaNegativa       = errors.New("las metricas fisicas no pueden ser negativas")
	ErrDescripcionVacia      = errors.New("descripcion y estado son campos obligatorios")
	ErrCicloIDObligatorio    = errors.New("el campo ciclo_entrenamiento_id es obligatorio")
	ErrSemanaInvalida        = errors.New("numero_semana debe ser mayor a 0")
	ErrEnfoqueVacio          = errors.New("el campo enfoque_especifico es obligatorio")
	ErrFatigaFueraDeRango    = errors.New("el nivel de fatiga debe ser entre 1 y 10")
	ErrComentariosVacios     = errors.New("los comentarios son obligatorios")
	ErrEntrenadorIDInvalido  = errors.New("el campo entrenador_id es obligatorio")
	ErrHorarioIncompleto     = errors.New("dia_semana, hora_inicio y hora_fin son obligatorios")
	ErrNoEncontrado          = errors.New("entidad no encontrada")
	ErrEmailEnUso            = errors.New("el email ya está registrado")
	ErrCredencialesInvalidas = errors.New("Email o contraseña incorrectos")
)
