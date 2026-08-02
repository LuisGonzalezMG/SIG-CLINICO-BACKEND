package services

import (
	"errors"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

var ErrPlantillaNoEncontrada = errors.New("plantilla de reporte no encontrada")

type PlantillaReporteService struct {
	plantillaRepo repositories.PlantillaReporteRepository
}

func NewPlantillaReporteService(plantillaRepo repositories.PlantillaReporteRepository) *PlantillaReporteService {
	return &PlantillaReporteService{plantillaRepo: plantillaRepo}
}

func (s *PlantillaReporteService) Create(req dto.CrearPlantillaReporteRequest) (*dto.PlantillaReporteResponse, error) {
	plantilla := &models.PlantillaReporte{
		IDRolObjetivo:   req.IDRolObjetivo,
		NombrePlantilla: req.NombrePlantilla,
		Descripcion:     req.Descripcion,
		EstructuraJSON:  req.EstructuraJSON,
		FormatoSalida:   req.FormatoSalida,
		Activo:          req.Activo,
	}

	if err := s.plantillaRepo.Create(plantilla); err != nil {
		if isForeignKeyViolation(err) {
			return nil, ErrReferenciaInvalida
		}
		return nil, err
	}

	return toPlantillaReporteResponse(plantilla), nil
}

func (s *PlantillaReporteService) FindAll() ([]dto.PlantillaReporteResponse, error) {
	plantillas, err := s.plantillaRepo.FindAll()
	if err != nil {
		return nil, err
	}

	respuestas := make([]dto.PlantillaReporteResponse, 0, len(plantillas))
	for _, p := range plantillas {
		respuestas = append(respuestas, *toPlantillaReporteResponse(&p))
	}
	return respuestas, nil
}

func (s *PlantillaReporteService) FindByID(id uint32) (*dto.PlantillaReporteResponse, error) {
	plantilla, err := s.plantillaRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPlantillaNoEncontrada
		}
		return nil, err
	}
	return toPlantillaReporteResponse(plantilla), nil
}

func (s *PlantillaReporteService) Update(id uint32, req dto.ActualizarPlantillaReporteRequest) (*dto.PlantillaReporteResponse, error) {
	plantilla, err := s.plantillaRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPlantillaNoEncontrada
		}
		return nil, err
	}

	plantilla.IDRolObjetivo = req.IDRolObjetivo
	plantilla.NombrePlantilla = req.NombrePlantilla
	plantilla.Descripcion = req.Descripcion
	plantilla.EstructuraJSON = req.EstructuraJSON
	plantilla.FormatoSalida = req.FormatoSalida
	plantilla.Activo = req.Activo

	if err := s.plantillaRepo.Update(plantilla); err != nil {
		if isForeignKeyViolation(err) {
			return nil, ErrReferenciaInvalida
		}
		return nil, err
	}

	return toPlantillaReporteResponse(plantilla), nil
}

func (s *PlantillaReporteService) Delete(id uint32) error {
	if _, err := s.plantillaRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPlantillaNoEncontrada
		}
		return err
	}
	if err := s.plantillaRepo.Delete(id); err != nil {
		if isForeignKeyChildExists(err) {
			return ErrTieneDependencias
		}
		return err
	}
	return nil
}

func toPlantillaReporteResponse(p *models.PlantillaReporte) *dto.PlantillaReporteResponse {
	return &dto.PlantillaReporteResponse{
		IDPlantilla:     p.IDPlantilla,
		IDRolObjetivo:   p.IDRolObjetivo,
		NombrePlantilla: p.NombrePlantilla,
		Descripcion:     p.Descripcion,
		EstructuraJSON:  p.EstructuraJSON,
		FormatoSalida:   p.FormatoSalida,
		Activo:          p.Activo,
	}
}
