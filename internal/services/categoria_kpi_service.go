package services

import (
	"errors"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

var ErrCategoriaNoEncontrada = errors.New("categoría de KPI no encontrada")

type CategoriaKPIService struct {
	categoriaRepo repositories.CategoriaKPIRepository
}

func NewCategoriaKPIService(categoriaRepo repositories.CategoriaKPIRepository) *CategoriaKPIService {
	return &CategoriaKPIService{categoriaRepo: categoriaRepo}
}

func (s *CategoriaKPIService) Create(req dto.CrearCategoriaKPIRequest) (*dto.CategoriaKPIResponse, error) {
	categoria := &models.CategoriaKPI{
		NombreCategoria: req.NombreCategoria,
		Descripcion:     req.Descripcion,
	}

	if err := s.categoriaRepo.Create(categoria); err != nil {
		return nil, err
	}

	return toCategoriaKPIResponse(categoria), nil
}

func (s *CategoriaKPIService) FindAll() ([]dto.CategoriaKPIResponse, error) {
	categorias, err := s.categoriaRepo.FindAll()
	if err != nil {
		return nil, err
	}

	respuestas := make([]dto.CategoriaKPIResponse, 0, len(categorias))
	for _, categoria := range categorias {
		respuestas = append(respuestas, *toCategoriaKPIResponse(&categoria))
	}
	return respuestas, nil
}

func (s *CategoriaKPIService) FindByID(id uint32) (*dto.CategoriaKPIResponse, error) {
	categoria, err := s.categoriaRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCategoriaNoEncontrada
		}
		return nil, err
	}
	return toCategoriaKPIResponse(categoria), nil
}

func (s *CategoriaKPIService) Update(id uint32, req dto.ActualizarCategoriaKPIRequest) (*dto.CategoriaKPIResponse, error) {
	categoria, err := s.categoriaRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCategoriaNoEncontrada
		}
		return nil, err
	}

	categoria.NombreCategoria = req.NombreCategoria
	categoria.Descripcion = req.Descripcion

	if err := s.categoriaRepo.Update(categoria); err != nil {
		return nil, err
	}

	return toCategoriaKPIResponse(categoria), nil
}

func (s *CategoriaKPIService) Delete(id uint32) error {
	if _, err := s.categoriaRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCategoriaNoEncontrada
		}
		return err
	}
	return s.categoriaRepo.Delete(id)
}

func toCategoriaKPIResponse(categoria *models.CategoriaKPI) *dto.CategoriaKPIResponse {
	return &dto.CategoriaKPIResponse{
		IDCategoria:     categoria.IDCategoria,
		NombreCategoria: categoria.NombreCategoria,
		Descripcion:     categoria.Descripcion,
	}
}
