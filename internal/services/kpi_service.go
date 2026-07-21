package services

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

var ErrKPINoEncontrado = errors.New("KPI no encontrado")

type KPIService struct {
	kpiRepo        repositories.KPIRepository
	kpiPermisoRepo repositories.KPIPermisoRolRepository
}

func NewKPIService(kpiRepo repositories.KPIRepository, kpiPermisoRepo repositories.KPIPermisoRolRepository) *KPIService {
	return &KPIService{kpiRepo: kpiRepo, kpiPermisoRepo: kpiPermisoRepo}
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

func (s *KPIService) FindAll() ([]dto.KPIResponse, error) {
	kpis, err := s.kpiRepo.FindAll()
	if err != nil {
		return nil, err
	}

	respuestas := make([]dto.KPIResponse, 0, len(kpis))
	for _, kpi := range kpis {
		respuestas = append(respuestas, *toKPIResponse(&kpi))
	}
	return respuestas, nil
}

func (s *KPIService) FindByID(id uint32) (*dto.KPIResponse, error) {
	kpi, err := s.kpiRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrKPINoEncontrado
		}
		return nil, err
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
