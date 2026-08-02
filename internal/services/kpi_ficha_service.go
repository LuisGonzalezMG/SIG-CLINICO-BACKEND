package services

import (
	"errors"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/repositories"
)

// tendenciaDefault es cuántos registros de HISTORIAL_KPI trae la ficha si el caller no
// pide una cantidad puntual con ?ultimos=.
const tendenciaDefault = 12

// tendenciaMaxima evita que alguien pida un historial completo de años a través de este
// endpoint compuesto — para eso ya está GET /historial-kpi con filtros de fecha.
const tendenciaMaxima = 60

type KPIFichaService struct {
	kpiService    *KPIService
	metaRepo      repositories.MetaPeriodicaRepository
	historialRepo repositories.HistorialKPIRepository
	areaRepo      repositories.AreaRepository
	usuarioRepo   repositories.UsuarioRepository
}

func NewKPIFichaService(
	kpiService *KPIService,
	metaRepo repositories.MetaPeriodicaRepository,
	historialRepo repositories.HistorialKPIRepository,
	areaRepo repositories.AreaRepository,
	usuarioRepo repositories.UsuarioRepository,
) *KPIFichaService {
	return &KPIFichaService{
		kpiService:    kpiService,
		metaRepo:      metaRepo,
		historialRepo: historialRepo,
		areaRepo:      areaRepo,
		usuarioRepo:   usuarioRepo,
	}
}

// Obtener arma la ficha completa de un KPI. Reutiliza KPIService.FindByID para el dato
// base porque ahí ya vive la verificación de KPI_PERMISO_ROL.puede_ver (CU-03) — no la
// duplica, así que un usuario sin permiso de ver el KPI recibe el mismo ErrSinPermisoVisibilidad
// acá que en GET /kpis/:id.
func (s *KPIFichaService) Obtener(idKPI, idUsuario uint32, ultimos int) (*dto.KPIFichaResponse, error) {
	kpiResp, err := s.kpiService.FindByID(idKPI, idUsuario)
	if err != nil {
		return nil, err
	}

	metas, err := s.metaRepo.FindByKPI(idKPI)
	if err != nil {
		return nil, err
	}
	metasResp := make([]dto.MetaPeriodicaResponse, 0, len(metas))
	for _, m := range metas {
		metasResp = append(metasResp, *toMetaPeriodicaResponse(&m))
	}

	if ultimos <= 0 {
		ultimos = tendenciaDefault
	}
	if ultimos > tendenciaMaxima {
		ultimos = tendenciaMaxima
	}
	historial, err := s.historialRepo.FindUltimos(idKPI, ultimos)
	if err != nil {
		return nil, err
	}
	tendenciaResp := make([]dto.HistorialKPIResponse, 0, len(historial))
	for _, h := range historial {
		tendenciaResp = append(tendenciaResp, *toHistorialKPIResponse(&h))
	}

	var responsable *dto.ResponsableInfo
	area, err := s.areaRepo.FindByID(kpiResp.IDArea)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err == nil {
		usuario, err := s.usuarioRepo.FindByID(area.IDResponsable)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if err == nil {
			responsable = &dto.ResponsableInfo{
				IDUsuario:         usuario.IDUsuario,
				Nombre:            usuario.Nombre,
				Apellido:          usuario.Apellido,
				CorreoElectronico: usuario.CorreoElectronico,
			}
		}
	}

	return &dto.KPIFichaResponse{
		KPI:         *kpiResp,
		Metas:       metasResp,
		Tendencia:   tendenciaResp,
		Responsable: responsable,
	}, nil
}
