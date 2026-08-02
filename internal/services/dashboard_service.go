package services

import (
	"backend/internal/dto"
	"backend/internal/repositories"
)

type DashboardService struct {
	kpiService    *KPIService
	areaRepo      repositories.AreaRepository
	categoriaRepo repositories.CategoriaKPIRepository
	historialRepo repositories.HistorialKPIRepository
	metaRepo      repositories.MetaPeriodicaRepository
	configRepo    repositories.ConfiguracionAlertaRepository
	alertaRepo    repositories.AlertaGeneradaRepository
}

func NewDashboardService(
	kpiService *KPIService,
	areaRepo repositories.AreaRepository,
	categoriaRepo repositories.CategoriaKPIRepository,
	historialRepo repositories.HistorialKPIRepository,
	metaRepo repositories.MetaPeriodicaRepository,
	configRepo repositories.ConfiguracionAlertaRepository,
	alertaRepo repositories.AlertaGeneradaRepository,
) *DashboardService {
	return &DashboardService{
		kpiService:    kpiService,
		areaRepo:      areaRepo,
		categoriaRepo: categoriaRepo,
		historialRepo: historialRepo,
		metaRepo:      metaRepo,
		configRepo:    configRepo,
		alertaRepo:    alertaRepo,
	}
}

// Consolidado arma el panel de CU-01: por cada KPI visible para idUsuario (reutiliza
// KPIService.FindAll, así que respeta KPI_PERMISO_ROL.puede_ver igual que GET /kpis), junta
// su último valor, meta vigente y semáforo. Áreas/categorías/configuraciones de alerta se
// traen una sola vez y se cachean en memoria durante la llamada para no repetir queries por
// cada KPI -- el último valor y la meta sí son una consulta por KPI (FindUltimos/FindByKPI),
// aceptable para el volumen de KPIs de un catálogo académico.
//
// idCategoria (opcional) filtra a una sola categoría de KPI — es cómo se resuelve CU-08
// (Monitoreo Financiero) sin un módulo aparte: "el panel financiero" es este mismo
// dashboard filtrado por la categoría que el Admin haya marcado como financiera en
// CATEGORIA_KPI. No hay ningún concepto de "financiero" hardcodeado en el backend.
func (s *DashboardService) Consolidado(idUsuario uint32, idCategoria *uint32) ([]dto.DashboardKPIResponse, error) {
	kpis, err := s.kpiService.FindAll(idUsuario)
	if err != nil {
		return nil, err
	}
	if idCategoria != nil {
		kpisFiltrados := kpis[:0]
		for _, kpi := range kpis {
			if kpi.IDCategoria == *idCategoria {
				kpisFiltrados = append(kpisFiltrados, kpi)
			}
		}
		kpis = kpisFiltrados
	}

	areas, err := s.areaRepo.FindAll()
	if err != nil {
		return nil, err
	}
	areasPorID := make(map[uint32]string, len(areas))
	for _, a := range areas {
		areasPorID[a.IDArea] = a.NombreArea
	}

	categorias, err := s.categoriaRepo.FindAll()
	if err != nil {
		return nil, err
	}
	categoriasPorID := make(map[uint32]string, len(categorias))
	for _, cat := range categorias {
		categoriasPorID[cat.IDCategoria] = cat.NombreCategoria
	}

	configs, err := s.configRepo.FindAll()
	if err != nil {
		return nil, err
	}
	configsPorKPIActivas := make(map[uint32]bool)
	kpiPorConfig := make(map[uint32]uint32, len(configs))
	for _, cfg := range configs {
		kpiPorConfig[cfg.IDConfigAlerta] = cfg.IDKPI
		if cfg.Activo {
			configsPorKPIActivas[cfg.IDKPI] = true
		}
	}

	sinReconocer := false
	alertasSinReconocer, err := s.alertaRepo.FindAll(repositories.AlertaGeneradaFiltro{Reconocida: &sinReconocer})
	if err != nil {
		return nil, err
	}
	kpisConAlertaCritica := make(map[uint32]bool)
	for _, alerta := range alertasSinReconocer {
		if idKPI, ok := kpiPorConfig[alerta.IDConfigAlerta]; ok {
			kpisConAlertaCritica[idKPI] = true
		}
	}

	respuestas := make([]dto.DashboardKPIResponse, 0, len(kpis))
	for _, kpi := range kpis {
		item := dto.DashboardKPIResponse{
			IDKPI:           kpi.IDKPI,
			NombreKPI:       kpi.NombreKPI,
			IDArea:          kpi.IDArea,
			NombreArea:      areasPorID[kpi.IDArea],
			IDCategoria:     kpi.IDCategoria,
			NombreCategoria: categoriasPorID[kpi.IDCategoria],
			UnidadMedida:    kpi.UnidadMedida,
		}

		ultimos, err := s.historialRepo.FindUltimos(kpi.IDKPI, 1)
		if err != nil {
			return nil, err
		}
		if len(ultimos) > 0 {
			valor := ultimos[0].ValorCalculado
			fecha := ultimos[0].FechaReferencia
			item.UltimoValor = &valor
			item.FechaUltimoValor = &fecha
		}

		metas, err := s.metaRepo.FindByKPI(kpi.IDKPI)
		if err != nil {
			return nil, err
		}
		if len(metas) > 0 {
			valorMeta := metas[0].ValorMeta
			item.ValorMetaVigente = &valorMeta
		}

		switch {
		case kpisConAlertaCritica[kpi.IDKPI]:
			item.Semaforo = dto.SemaforoCritico
		case configsPorKPIActivas[kpi.IDKPI]:
			item.Semaforo = dto.SemaforoVigilado
		default:
			item.Semaforo = dto.SemaforoSinAlertasConfiguradas
		}

		respuestas = append(respuestas, item)
	}

	return respuestas, nil
}
