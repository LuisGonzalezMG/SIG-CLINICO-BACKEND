package services

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

var (
	ErrKPINoEncontrado       = errors.New("KPI no encontrado")
	ErrSinPermisoVisibilidad = errors.New("no tienes permiso para ver este KPI")
	ErrSinPermisoExportacion = errors.New("no tienes permiso para exportar este KPI")
)

type KPIService struct {
	kpiRepo        repositories.KPIRepository
	kpiPermisoRepo repositories.KPIPermisoRolRepository
	usuarioRolRepo repositories.UsuarioRolRepository
}

func NewKPIService(kpiRepo repositories.KPIRepository, kpiPermisoRepo repositories.KPIPermisoRolRepository, usuarioRolRepo repositories.UsuarioRolRepository) *KPIService {
	return &KPIService{kpiRepo: kpiRepo, kpiPermisoRepo: kpiPermisoRepo, usuarioRolRepo: usuarioRolRepo}
}

// esAdminYRoles resuelve, para el usuario dado, si tiene el rol Administrador del Sistema
// (que queda exento del filtro de KPI_PERMISO_ROL.puede_ver) y la lista de ids de sus
// roles (para consultar qué KPIs tiene visibles si no es Admin).
func (s *KPIService) esAdminYRoles(idUsuario uint32) (bool, []uint32, error) {
	roles, err := s.usuarioRolRepo.ListRolesByUsuario(idUsuario)
	if err != nil {
		return false, nil, err
	}

	idsRol := make([]uint32, 0, len(roles))
	esAdmin := false
	for _, rol := range roles {
		idsRol = append(idsRol, rol.IDRol)
		if rol.NombreRol == models.RolAdministradorSistema {
			esAdmin = true
		}
	}
	return esAdmin, idsRol, nil
}

// PuedeExportar decide si idUsuario puede exportar idKPI (CU-11), con el mismo criterio
// deny-by-default que la visibilidad: Administrador del Sistema exento, cualquier otro rol
// necesita KPI_PERMISO_ROL.puede_exportar=true explícito. No valida que el KPI exista —
// eso lo resuelve el caller (ExportacionService) antes de llamar acá.
func (s *KPIService) PuedeExportar(idKPI, idUsuario uint32) (bool, error) {
	esAdmin, idsRol, err := s.esAdminYRoles(idUsuario)
	if err != nil {
		return false, err
	}
	if esAdmin {
		return true, nil
	}

	idsExportables, err := s.kpiPermisoRepo.ListKPIIDsExportables(idsRol)
	if err != nil {
		return false, err
	}
	for _, id := range idsExportables {
		if id == idKPI {
			return true, nil
		}
	}
	return false, nil
}

func (s *KPIService) Create(req dto.CrearKPIRequest) (*dto.KPIResponse, error) {
	kpi := &models.KPI{
		IDArea:            req.IDArea,
		IDCategoria:       req.IDCategoria,
		IDFuente:          req.IDFuente,
		NombreKPI:         req.NombreKPI,
		Descripcion:       req.Descripcion,
		FormulaCalculo:    req.FormulaCalculo,
		UnidadMedida:      req.UnidadMedida,
		FrecuenciaCalculo: req.FrecuenciaCalculo,
		Activo:            req.Activo,
		FechaCreacion:     time.Now(),
	}

	if err := s.kpiRepo.Create(kpi); err != nil {
		if isForeignKeyViolation(err) {
			return nil, ErrReferenciaInvalida
		}
		return nil, err
	}

	return toKPIResponse(kpi), nil
}

// FindAll lista los KPIs visibles para idUsuario (CU-03): Administrador del Sistema ve
// todos; cualquier otro rol solo ve los KPIs donde KPI_PERMISO_ROL.puede_ver=true para
// alguno de sus roles.
func (s *KPIService) FindAll(idUsuario uint32) ([]dto.KPIResponse, error) {
	kpis, err := s.kpiRepo.FindAll()
	if err != nil {
		return nil, err
	}

	esAdmin, idsRol, err := s.esAdminYRoles(idUsuario)
	if err != nil {
		return nil, err
	}

	if !esAdmin {
		idsVisibles, err := s.kpiPermisoRepo.ListKPIIDsVisibles(idsRol)
		if err != nil {
			return nil, err
		}
		visibles := make(map[uint32]bool, len(idsVisibles))
		for _, id := range idsVisibles {
			visibles[id] = true
		}

		kpisFiltrados := kpis[:0]
		for _, kpi := range kpis {
			if visibles[kpi.IDKPI] {
				kpisFiltrados = append(kpisFiltrados, kpi)
			}
		}
		kpis = kpisFiltrados
	}

	respuestas := make([]dto.KPIResponse, 0, len(kpis))
	for _, kpi := range kpis {
		respuestas = append(respuestas, *toKPIResponse(&kpi))
	}
	return respuestas, nil
}

// FindByID obtiene un KPI si idUsuario tiene permiso de verlo (mismo criterio que FindAll).
func (s *KPIService) FindByID(id uint32, idUsuario uint32) (*dto.KPIResponse, error) {
	kpi, err := s.kpiRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrKPINoEncontrado
		}
		return nil, err
	}

	esAdmin, idsRol, err := s.esAdminYRoles(idUsuario)
	if err != nil {
		return nil, err
	}
	if !esAdmin {
		idsVisibles, err := s.kpiPermisoRepo.ListKPIIDsVisibles(idsRol)
		if err != nil {
			return nil, err
		}
		visible := false
		for _, visibleID := range idsVisibles {
			if visibleID == kpi.IDKPI {
				visible = true
				break
			}
		}
		if !visible {
			return nil, ErrSinPermisoVisibilidad
		}
	}

	return toKPIResponse(kpi), nil
}

func (s *KPIService) Update(id uint32, req dto.ActualizarKPIRequest) (*dto.KPIResponse, error) {
	kpi, err := s.kpiRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrKPINoEncontrado
		}
		return nil, err
	}

	kpi.IDArea = req.IDArea
	kpi.IDCategoria = req.IDCategoria
	kpi.IDFuente = req.IDFuente
	kpi.NombreKPI = req.NombreKPI
	kpi.Descripcion = req.Descripcion
	kpi.FormulaCalculo = req.FormulaCalculo
	kpi.UnidadMedida = req.UnidadMedida
	kpi.FrecuenciaCalculo = req.FrecuenciaCalculo
	kpi.Activo = req.Activo

	if err := s.kpiRepo.Update(kpi); err != nil {
		if isForeignKeyViolation(err) {
			return nil, ErrReferenciaInvalida
		}
		return nil, err
	}

	return toKPIResponse(kpi), nil
}

func (s *KPIService) Delete(id uint32) error {
	if _, err := s.kpiRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrKPINoEncontrado
		}
		return err
	}
	return s.kpiRepo.Delete(id)
}

func (s *KPIService) AsignarPermisoRol(idKPI, idRol uint32, req dto.AsignarPermisoRolRequest) error {
	if _, err := s.kpiRepo.FindByID(idKPI); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrKPINoEncontrado
		}
		return err
	}

	permiso := &models.KPIPermisoRol{
		IDKPI:         idKPI,
		IDRol:         idRol,
		PuedeVer:      req.PuedeVer,
		PuedeExportar: req.PuedeExportar,
	}

	if err := s.kpiPermisoRepo.Upsert(permiso); err != nil {
		if isForeignKeyViolation(err) {
			return ErrReferenciaInvalida
		}
		return err
	}
	return nil
}

func (s *KPIService) RevocarPermisoRol(idKPI, idRol uint32) error {
	return s.kpiPermisoRepo.Revoke(idKPI, idRol)
}

func (s *KPIService) ListarPermisos(idKPI uint32) ([]dto.KPIPermisoRolResponse, error) {
	permisos, err := s.kpiPermisoRepo.ListByKPI(idKPI)
	if err != nil {
		return nil, err
	}

	respuestas := make([]dto.KPIPermisoRolResponse, 0, len(permisos))
	for _, permiso := range permisos {
		respuestas = append(respuestas, dto.KPIPermisoRolResponse{
			IDKPI:         permiso.IDKPI,
			IDRol:         permiso.IDRol,
			PuedeVer:      permiso.PuedeVer,
			PuedeExportar: permiso.PuedeExportar,
		})
	}
	return respuestas, nil
}

func toKPIResponse(kpi *models.KPI) *dto.KPIResponse {
	return &dto.KPIResponse{
		IDKPI:             kpi.IDKPI,
		IDArea:            kpi.IDArea,
		IDCategoria:       kpi.IDCategoria,
		IDFuente:          kpi.IDFuente,
		NombreKPI:         kpi.NombreKPI,
		Descripcion:       kpi.Descripcion,
		FormulaCalculo:    kpi.FormulaCalculo,
		UnidadMedida:      kpi.UnidadMedida,
		FrecuenciaCalculo: kpi.FrecuenciaCalculo,
		Activo:            kpi.Activo,
		FechaCreacion:     kpi.FechaCreacion,
	}
}
