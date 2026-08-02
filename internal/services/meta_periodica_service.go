package services

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

var ErrMetaPeriodicaNoEncontrada = errors.New("meta periódica no encontrada")

type MetaPeriodicaService struct {
	metaRepo repositories.MetaPeriodicaRepository
}

func NewMetaPeriodicaService(metaRepo repositories.MetaPeriodicaRepository) *MetaPeriodicaService {
	return &MetaPeriodicaService{metaRepo: metaRepo}
}

func (s *MetaPeriodicaService) Create(req dto.CrearMetaPeriodicaRequest) (*dto.MetaPeriodicaResponse, error) {
	meta := &models.MetaPeriodica{
		IDKPI:         req.IDKPI,
		Periodo:       req.Periodo,
		ValorMeta:     req.ValorMeta,
		FechaCreacion: time.Now(),
	}

	if err := s.metaRepo.Create(meta); err != nil {
		if isForeignKeyViolation(err) {
			return nil, ErrReferenciaInvalida
		}
		return nil, err
	}

	return toMetaPeriodicaResponse(meta), nil
}

func (s *MetaPeriodicaService) FindAll(idKPI *uint32) ([]dto.MetaPeriodicaResponse, error) {
	metas, err := s.metaRepo.FindAll(idKPI)
	if err != nil {
		return nil, err
	}

	respuestas := make([]dto.MetaPeriodicaResponse, 0, len(metas))
	for _, m := range metas {
		respuestas = append(respuestas, *toMetaPeriodicaResponse(&m))
	}
	return respuestas, nil
}

func (s *MetaPeriodicaService) FindByID(id uint32) (*dto.MetaPeriodicaResponse, error) {
	meta, err := s.metaRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMetaPeriodicaNoEncontrada
		}
		return nil, err
	}
	return toMetaPeriodicaResponse(meta), nil
}

func (s *MetaPeriodicaService) Update(id uint32, req dto.ActualizarMetaPeriodicaRequest) (*dto.MetaPeriodicaResponse, error) {
	meta, err := s.metaRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMetaPeriodicaNoEncontrada
		}
		return nil, err
	}

	meta.IDKPI = req.IDKPI
	meta.Periodo = req.Periodo
	meta.ValorMeta = req.ValorMeta

	if err := s.metaRepo.Update(meta); err != nil {
		if isForeignKeyViolation(err) {
			return nil, ErrReferenciaInvalida
		}
		return nil, err
	}

	return toMetaPeriodicaResponse(meta), nil
}

func (s *MetaPeriodicaService) Delete(id uint32) error {
	if _, err := s.metaRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrMetaPeriodicaNoEncontrada
		}
		return err
	}
	return s.metaRepo.Delete(id)
}

func toMetaPeriodicaResponse(m *models.MetaPeriodica) *dto.MetaPeriodicaResponse {
	return &dto.MetaPeriodicaResponse{
		IDMeta:        m.IDMeta,
		IDKPI:         m.IDKPI,
		Periodo:       m.Periodo,
		ValorMeta:     m.ValorMeta,
		FechaCreacion: m.FechaCreacion,
	}
}
