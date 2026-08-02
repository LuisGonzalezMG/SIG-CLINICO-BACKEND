package dto

import "time"

// Semáforo del dashboard (CU-01): estados inferidos, ninguna fuente define la regla exacta.
// Se apoya en el motor de alertas ya existente en vez de inventar un umbral nuevo:
//   - CRITICO: el KPI tiene al menos una alerta generada sin reconocer.
//   - VIGILADO: tiene una configuración de alerta activa, pero sin alertas pendientes.
//   - SIN_ALERTAS_CONFIGURADAS: nadie configuró ninguna alerta para este KPI todavía.
const (
	SemaforoCritico                = "CRITICO"
	SemaforoVigilado               = "VIGILADO"
	SemaforoSinAlertasConfiguradas = "SIN_ALERTAS_CONFIGURADAS"
)

// DashboardKPIResponse resume un KPI para el panel consolidado (CU-01): último valor
// conocido, meta vigente (si existe) y el semáforo. No trae la serie histórica completa
// -- para eso está GET /kpis/:id/ficha o GET /historial-kpi.
type DashboardKPIResponse struct {
	IDKPI            uint32     `json:"id_kpi"`
	NombreKPI        string     `json:"nombre_kpi"`
	IDArea           uint32     `json:"id_area"`
	NombreArea       string     `json:"nombre_area"`
	IDCategoria      uint32     `json:"id_categoria"`
	NombreCategoria  string     `json:"nombre_categoria"`
	UnidadMedida     string     `json:"unidad_medida"`
	UltimoValor      *float64   `json:"ultimo_valor"`
	FechaUltimoValor *time.Time `json:"fecha_ultimo_valor"`
	ValorMetaVigente *float64   `json:"valor_meta_vigente"`
	Semaforo         string     `json:"semaforo"`
}
