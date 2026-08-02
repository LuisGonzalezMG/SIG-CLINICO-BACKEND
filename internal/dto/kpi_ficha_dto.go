package dto

// ResponsableInfo: datos mínimos del usuario responsable del área del KPI (CU-03).
type ResponsableInfo struct {
	IDUsuario         uint32 `json:"id_usuario"`
	Nombre            string `json:"nombre"`
	Apellido          string `json:"apellido"`
	CorreoElectronico string `json:"correo_electronico"`
}

// KPIFichaResponse compone en una sola respuesta lo que CU-03 pide para la "ficha de KPI":
// datos base, metas periódicas, tendencia histórica reciente y responsable del área.
type KPIFichaResponse struct {
	KPI         KPIResponse             `json:"kpi"`
	Metas       []MetaPeriodicaResponse `json:"metas"`
	Tendencia   []HistorialKPIResponse  `json:"tendencia"`
	Responsable *ResponsableInfo        `json:"responsable"`
}
