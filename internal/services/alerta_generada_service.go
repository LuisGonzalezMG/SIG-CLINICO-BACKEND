package services

import (
	"errors"
	"math"
	"time"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

var ErrAlertaNoEncontrada = errors.New("alerta no encontrada")

type AlertaGeneradaService struct {
	alertaRepo    repositories.AlertaGeneradaRepository
	configRepo    repositories.ConfiguracionAlertaRepository
	historialRepo repositories.HistorialKPIRepository
}

func NewAlertaGeneradaService(alertaRepo repositories.AlertaGeneradaRepository, configRepo repositories.ConfiguracionAlertaRepository, historialRepo repositories.HistorialKPIRepository) *AlertaGeneradaService {
	return &AlertaGeneradaService{alertaRepo: alertaRepo, configRepo: configRepo, historialRepo: historialRepo}
}

func (s *AlertaGeneradaService) FindAll(idConfigAlerta *uint32, reconocida *bool, idUsuarioSuscrito *uint32) ([]dto.AlertaGeneradaResponse, error) {
	alertas, err := s.alertaRepo.FindAll(repositories.AlertaGeneradaFiltro{
		IDConfigAlerta:    idConfigAlerta,
		Reconocida:        reconocida,
		IDUsuarioSuscrito: idUsuarioSuscrito,
	})
	if err != nil {
		return nil, err
	}
	return toAlertaGeneradaResponses(alertas), nil
}

func (s *AlertaGeneradaService) FindByID(id uint64) (*dto.AlertaGeneradaResponse, error) {
	alerta, err := s.alertaRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAlertaNoEncontrada
		}
		return nil, err
	}
	return toAlertaGeneradaResponse(alerta), nil
}

// Reconocer implementa CU-07: marca la alerta como vista por un usuario, con actor,
// timestamp y nota opcional. No exige ningún rol específico — cualquier autenticado que
// vea la alerta puede reconocerla.
func (s *AlertaGeneradaService) Reconocer(id uint64, idUsuario uint32, nota string) (*dto.AlertaGeneradaResponse, error) {
	alerta, err := s.alertaRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAlertaNoEncontrada
		}
		return nil, err
	}

	ahora := time.Now()
	alerta.Reconocida = true
	alerta.IDUsuarioReconocio = &idUsuario
	alerta.FechaReconocimiento = &ahora
	alerta.NotaReconocimiento = nota

	if err := s.alertaRepo.Update(alerta); err != nil {
		return nil, err
	}
	return toAlertaGeneradaResponse(alerta), nil
}

// Evaluar es el motor de alertas: recorre las configuraciones activas, compara el último
// valor de HISTORIAL_KPI del KPI correspondiente contra el umbral configurado, y genera
// una AlertaGenerada por cada una que lo cruce. Es un disparo manual (no hay scheduler en
// este backend) — mismo enfoque que el generador sintético del Módulo 3. Es idempotente
// para un mismo (config, historial): no vuelve a generar una alerta ya creada para ese par.
func (s *AlertaGeneradaService) Evaluar() ([]dto.AlertaGeneradaResponse, error) {
	configs, err := s.configRepo.FindAll()
	if err != nil {
		return nil, err
	}

	var nuevas []models.AlertaGenerada
	for _, config := range configs {
		if !config.Activo {
			continue
		}

		registros, err := s.historialRepo.FindUltimos(config.IDKPI, 2)
		if err != nil {
			return nil, err
		}
		if len(registros) == 0 {
			continue
		}

		disparada, valorDisparador := evaluarUmbral(config, registros)
		if !disparada {
			continue
		}

		ultimo := registros[0]
		yaExiste, err := s.alertaRepo.ExisteParaHistorial(config.IDConfigAlerta, ultimo.IDHistorial)
		if err != nil {
			return nil, err
		}
		if yaExiste {
			continue
		}

		alerta := models.AlertaGenerada{
			IDConfigAlerta:  config.IDConfigAlerta,
			IDHistorialKPI:  ultimo.IDHistorial,
			FechaGeneracion: time.Now(),
			ValorDisparador: valorDisparador,
			Estado:          "PENDIENTE_ENVIO",
			Reconocida:      false,
		}
		if err := s.alertaRepo.Create(&alerta); err != nil {
			return nil, err
		}
		nuevas = append(nuevas, alerta)
	}

	return toAlertaGeneradaResponses(nuevas), nil
}

// evaluarUmbral decide si una configuración se disparó contra los últimos registros
// (registros[0] es el más reciente) y qué valor guardar como disparador: el valor crudo
// para SUPERIOR/INFERIOR, o el porcentaje de variación para VARIACION_PORCENTUAL (para la
// cual hace falta un periodo anterior, si no hay, no se puede evaluar y no se dispara).
func evaluarUmbral(config models.ConfiguracionAlerta, registros []models.HistorialKPI) (bool, float64) {
	ultimo := registros[0].ValorCalculado

	switch config.TipoUmbral {
	case "SUPERIOR":
		return ultimo > config.ValorUmbral, ultimo
	case "INFERIOR":
		return ultimo < config.ValorUmbral, ultimo
	case "VARIACION_PORCENTUAL":
		if len(registros) < 2 || registros[1].ValorCalculado == 0 {
			return false, ultimo
		}
		anterior := registros[1].ValorCalculado
		variacion := (ultimo - anterior) / anterior * 100
		return math.Abs(variacion) > config.ValorUmbral, variacion
	default:
		return false, ultimo
	}
}

func toAlertaGeneradaResponses(alertas []models.AlertaGenerada) []dto.AlertaGeneradaResponse {
	respuestas := make([]dto.AlertaGeneradaResponse, 0, len(alertas))
	for _, a := range alertas {
		respuestas = append(respuestas, *toAlertaGeneradaResponse(&a))
	}
	return respuestas
}

func toAlertaGeneradaResponse(a *models.AlertaGenerada) *dto.AlertaGeneradaResponse {
	return &dto.AlertaGeneradaResponse{
		IDAlerta:            a.IDAlerta,
		IDConfigAlerta:      a.IDConfigAlerta,
		IDHistorialKPI:      a.IDHistorialKPI,
		FechaGeneracion:     a.FechaGeneracion,
		ValorDisparador:     a.ValorDisparador,
		Estado:              a.Estado,
		Reconocida:          a.Reconocida,
		IDUsuarioReconocio:  a.IDUsuarioReconocio,
		FechaReconocimiento: a.FechaReconocimiento,
		NotaReconocimiento:  a.NotaReconocimiento,
	}
}
