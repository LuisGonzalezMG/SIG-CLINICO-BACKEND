package services

import "strings"

// isUniqueViolation detecta una violación de restricción UNIQUE de Oracle (ORA-00001).
func isUniqueViolation(err error) bool {
	return strings.Contains(err.Error(), "ORA-00001")
}

// isForeignKeyViolation detecta una referencia a una fila padre inexistente (ORA-02291,
// "integrity constraint violated - parent key not found").
func isForeignKeyViolation(err error) bool {
	return strings.Contains(err.Error(), "ORA-02291")
}
