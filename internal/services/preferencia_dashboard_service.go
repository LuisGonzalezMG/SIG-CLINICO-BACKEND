package services

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

var ErrPreferenciasNoEncontradas = errors.New("todavía no guardaste preferencias de dashboard")

type PreferenciaDashboardService struct {
	prefRepo repositories.PreferenciaDashboardRepository
}

func NewPreferenciaDashboardService(prefRepo repositories.PreferenciaDashboardRepository) *PreferenciaDashboardService {
	return &PreferenciaDashboardService{prefRepo: prefRepo}
}

func (s *PreferenciaDashboardService) Obtener(idUsuario uint32) (*dto.PreferenciaDashboardResponse, error) {
	pref, err := s.prefRepo.FindByUsuario(idUsuario)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPreferenciasNoEncontradas
		}
		return nil, err
	}
	return toPreferenciaDashboardResponse(pref), nil
}

// Guardar es un upsert: si el usuario ya tenía preferencias guardadas las actualiza, si no
// crea la fila. Siempre opera sobre idUsuario (el del propio JWT) — no hay forma de guardar
// preferencias en nombre de otro usuario.
func (s *PreferenciaDashboardService) Guardar(idUsuario uint32, req dto.GuardarPreferenciasDashboardRequest) (*dto.PreferenciaDashboardResponse, error) {
	existente, err := s.prefRepo.FindByUsuario(idUsuario)
	ahora := time.Now()

	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		nueva := &models.PreferenciaDashboard{
			IDUsuario:          idUsuario,
			PreferenciasJSON:   req.PreferenciasJSON,
			FechaActualizacion: ahora,
		}
		if err := s.prefRepo.Create(nueva); err != nil {
			return nil, err
		}
		return toPreferenciaDashboardResponse(nueva), nil
	}

	existente.PreferenciasJSON = req.PreferenciasJSON
	existente.FechaActualizacion = ahora
	if err := s.prefRepo.Update(existente); err != nil {
		return nil, err
	}
	return toPreferenciaDashboardResponse(existente), nil
}

func toPreferenciaDashboardResponse(p *models.PreferenciaDashboard) *dto.PreferenciaDashboardResponse {
	return &dto.PreferenciaDashboardResponse{
		IDUsuario:          p.IDUsuario,
		PreferenciasJSON:   p.PreferenciasJSON,
		FechaActualizacion: p.FechaActualizacion,
	}
}
