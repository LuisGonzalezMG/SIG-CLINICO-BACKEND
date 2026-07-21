package services

import (
	"errors"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

type AlertaSuscripcionService struct {
	suscripcionRepo repositories.AlertaSuscripcionRepository
	configRepo      repositories.ConfiguracionAlertaRepository
}

func NewAlertaSuscripcionService(suscripcionRepo repositories.AlertaSuscripcionRepository, configRepo repositories.ConfiguracionAlertaRepository) *AlertaSuscripcionService {
	return &AlertaSuscripcionService{suscripcionRepo: suscripcionRepo, configRepo: configRepo}
}

// Suscribir es idempotente: si el usuario ya está suscrito a esa configuración, devuelve la
// suscripción existente en vez de crear una duplicada.
func (s *AlertaSuscripcionService) Suscribir(idConfigAlerta, idUsuario uint32) (*dto.AlertaSuscripcionResponse, error) {
	if _, err := s.configRepo.FindByID(idConfigAlerta); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrConfiguracionAlertaNoEncontrada
		}
		return nil, err
	}

	existente, err := s.suscripcionRepo.FindByConfigAndUsuario(idConfigAlerta, idUsuario)
	if err == nil {
		return toAlertaSuscripcionResponse(existente), nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	suscripcion := &models.AlertaSuscripcion{
		IDConfigAlerta: idConfigAlerta,
		IDUsuario:      idUsuario,
	}
	if err := s.suscripcionRepo.Create(suscripcion); err != nil {
		return nil, err
	}
	return toAlertaSuscripcionResponse(suscripcion), nil
}

func (s *AlertaSuscripcionService) Desuscribir(idConfigAlerta, idUsuario uint32) error {
	return s.suscripcionRepo.DeleteByConfigAndUsuario(idConfigAlerta, idUsuario)
}

func (s *AlertaSuscripcionService) ListarPorConfig(idConfigAlerta uint32) ([]dto.AlertaSuscripcionResponse, error) {
	suscripciones, err := s.suscripcionRepo.ListByConfig(idConfigAlerta)
	if err != nil {
		return nil, err
	}
	return toAlertaSuscripcionResponses(suscripciones), nil
}

func (s *AlertaSuscripcionService) ListarPorUsuario(idUsuario uint32) ([]dto.AlertaSuscripcionResponse, error) {
	suscripciones, err := s.suscripcionRepo.ListByUsuario(idUsuario)
	if err != nil {
		return nil, err
	}
	return toAlertaSuscripcionResponses(suscripciones), nil
}

func toAlertaSuscripcionResponses(suscripciones []models.AlertaSuscripcion) []dto.AlertaSuscripcionResponse {
	respuestas := make([]dto.AlertaSuscripcionResponse, 0, len(suscripciones))
	for _, s := range suscripciones {
		respuestas = append(respuestas, *toAlertaSuscripcionResponse(&s))
	}
	return respuestas
}

func toAlertaSuscripcionResponse(s *models.AlertaSuscripcion) *dto.AlertaSuscripcionResponse {
	return &dto.AlertaSuscripcionResponse{
		IDSuscripcion:  s.IDSuscripcion,
		IDConfigAlerta: s.IDConfigAlerta,
		IDUsuario:      s.IDUsuario,
	}
}
