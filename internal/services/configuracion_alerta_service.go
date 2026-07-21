package services

import (
	"errors"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

var ErrConfiguracionAlertaNoEncontrada = errors.New("configuración de alerta no encontrada")

type ConfiguracionAlertaService struct {
	configRepo repositories.ConfiguracionAlertaRepository
}

func NewConfiguracionAlertaService(configRepo repositories.ConfiguracionAlertaRepository) *ConfiguracionAlertaService {
	return &ConfiguracionAlertaService{configRepo: configRepo}
}

func (s *ConfiguracionAlertaService) Create(req dto.CrearConfiguracionAlertaRequest) (*dto.ConfiguracionAlertaResponse, error) {
	config := &models.ConfiguracionAlerta{
		IDKPI:       req.IDKPI,
		TipoUmbral:  req.TipoUmbral,
		ValorUmbral: req.ValorUmbral,
		Activo:      req.Activo,
	}

	if err := s.configRepo.Create(config); err != nil {
		if isForeignKeyViolation(err) {
			return nil, ErrReferenciaInvalida
		}
		return nil, err
	}

	return toConfiguracionAlertaResponse(config), nil
}

func (s *ConfiguracionAlertaService) FindAll() ([]dto.ConfiguracionAlertaResponse, error) {
	configs, err := s.configRepo.FindAll()
	if err != nil {
		return nil, err
	}

	respuestas := make([]dto.ConfiguracionAlertaResponse, 0, len(configs))
	for _, c := range configs {
		respuestas = append(respuestas, *toConfiguracionAlertaResponse(&c))
	}
	return respuestas, nil
}

func (s *ConfiguracionAlertaService) FindByID(id uint32) (*dto.ConfiguracionAlertaResponse, error) {
	config, err := s.configRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrConfiguracionAlertaNoEncontrada
		}
		return nil, err
	}
	return toConfiguracionAlertaResponse(config), nil
}

func (s *ConfiguracionAlertaService) Update(id uint32, req dto.ActualizarConfiguracionAlertaRequest) (*dto.ConfiguracionAlertaResponse, error) {
	config, err := s.configRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrConfiguracionAlertaNoEncontrada
		}
		return nil, err
	}

	config.IDKPI = req.IDKPI
	config.TipoUmbral = req.TipoUmbral
	config.ValorUmbral = req.ValorUmbral
	config.Activo = req.Activo

	if err := s.configRepo.Update(config); err != nil {
		if isForeignKeyViolation(err) {
			return nil, ErrReferenciaInvalida
		}
		return nil, err
	}

	return toConfiguracionAlertaResponse(config), nil
}

func (s *ConfiguracionAlertaService) Delete(id uint32) error {
	if _, err := s.configRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrConfiguracionAlertaNoEncontrada
		}
		return err
	}
	if err := s.configRepo.Delete(id); err != nil {
		if isForeignKeyChildExists(err) {
			return ErrTieneDependencias
		}
		return err
	}
	return nil
}

func toConfiguracionAlertaResponse(c *models.ConfiguracionAlerta) *dto.ConfiguracionAlertaResponse {
	return &dto.ConfiguracionAlertaResponse{
		IDConfigAlerta: c.IDConfigAlerta,
		IDKPI:          c.IDKPI,
		TipoUmbral:     c.TipoUmbral,
		ValorUmbral:    c.ValorUmbral,
		Activo:         c.Activo,
	}
}
