package services

import (
	"errors"
	"strings"
)

// ErrTieneDependencias: se intentó eliminar una fila que todavía tiene registros hijos
// (ORA-02292) — ej. borrar un HISTORIAL_KPI o una CONFIGURACION_ALERTA que ya generó
// alguna ALERTA_GENERADA. Cualquier service con `Delete` sobre una entidad que sea
// referenciada por otra tabla debe capturar isForeignKeyChildExists y devolver este error
// en vez de dejar pasar el ORA-02292 crudo.
var ErrTieneDependencias = errors.New("no se puede eliminar: tiene registros que dependen de él")

// isUniqueViolation detecta una violación de restricción UNIQUE de Oracle (ORA-00001).
func isUniqueViolation(err error) bool {
	return strings.Contains(err.Error(), "ORA-00001")
}

// isForeignKeyViolation detecta una referencia a una fila padre inexistente (ORA-02291,
// "integrity constraint violated - parent key not found").
func isForeignKeyViolation(err error) bool {
	return strings.Contains(err.Error(), "ORA-02291")
}

// isForeignKeyChildExists detecta que una fila no se puede borrar porque otra tabla todavía
// la referencia (ORA-02292, "integrity constraint violated - child record found").
func isForeignKeyChildExists(err error) bool {
	return strings.Contains(err.Error(), "ORA-02292")
}
