package service

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
)

type StockService interface {
	ListAllStockItems(pageQuery, pageSizeQuery, categoryIDQuery string, organizationID uuid.UUID) (*ListAllResponse, error)
	CreateStockItem(input dto.CreateStockItemRequest, organizationID uuid.UUID) error
	UpdateStockItem(idString string, input dto.UpdateStockItemRequest, organizationID uuid.UUID) error
	DeleteStockItem(idString string, organizationID uuid.UUID) error
}

type stockService struct {
	repo repository.StockRepository
}

func NewStockService(db repository.StockRepository) StockService {
	return &stockService{
		repo: db,
	}
}

type ListAllResponse struct {
	Items []domain.StockItem     `json:"items"`
	Pages *repository.Pagination `json:"pagination"`
}

func (s *stockService) ListAllStockItems(pageQuery, pageSizeQuery, categoryIDQuery string, organizationID uuid.UUID) (*ListAllResponse, error) {
	page, err := strconv.Atoi(pageQuery)
	if err != nil {
		return nil, apperror.BadRequest("Erro ao buscar dados da página solicitada", err)
	}

	pageSize, err := strconv.Atoi(pageSizeQuery)
	if err != nil {
		return nil, apperror.BadRequest("Tamanho limite da página inválido", err)
	}

	var categoryID *uuid.UUID
	if strings.TrimSpace(categoryIDQuery) != "" {
		parsed, err := uuid.Parse(categoryIDQuery)
		if err != nil {
			return nil, apperror.BadRequest("ID da categoria inválido", err)
		}

		categoryID = &parsed
	}

	total, err := s.repo.CountAllStockItems(categoryID, organizationID)
	if err != nil {
		return nil, err
	}

	pg, err := repository.NewPagination(page, pageSize, total)
	if err != nil {
		return nil, err
	}

	stockItems, pagination, err := s.repo.ListAllStockItems(pg, categoryID, organizationID)
	if err != nil {
		return nil, err
	}

	return &ListAllResponse{
		Items: stockItems,
		Pages: pagination,
	}, nil
}

func (s *stockService) CreateStockItem(input dto.CreateStockItemRequest, organizationID uuid.UUID) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	// Validação do nome
	if input.Name == "" {
		return apperror.BadRequest("o nome do item é obrigatório", nil)
	}

	if utf8.RuneCountInString(input.Name) > 120 {
		return apperror.BadRequest("o nome deve possuir no máximo 120 caracteres", nil)
	}

	// Validação da descrição
	if utf8.RuneCountInString(input.Description) > 500 {
		return apperror.BadRequest("a descrição deve possuir no máximo 500 caracteres", nil)
	}

	// Reativa um item excluído logicamente com o mesmo nome, preservando o histórico.
	existing, err := s.repo.FindStockItemByName(input.Name, organizationID)
	if err != nil {
		return err
	}

	if existing != nil {
		if existing.Active {
			return apperror.BadRequest("Já existe um item de estoque com esse nome", nil)
		}

		existing.Name = input.Name
		existing.Description = input.Description
		existing.CategoryID = input.CategoryID
		existing.Active = true
		existing.OrganizationID = organizationID

		return s.repo.UpdateStockItem(*existing)
	}

	// Construção da entidade
	item := domain.StockItem{
		ID:             uuid.New(),
		OrganizationID: organizationID,
		Name:           input.Name,
		Description:    input.Description,
		CategoryID:     input.CategoryID,
		CreatedBy:      input.CreatedBy,
		Active:         true,
	}

	// Persistência
	if err := s.repo.CreateStockItem(item); err != nil {
		return err
	}

	return nil
}

func (s *stockService) UpdateStockItem(idString string, input dto.UpdateStockItemRequest, organizationID uuid.UUID) error {
	id, err := uuid.Parse(idString)
	if err != nil {
		return apperror.BadRequest("ID do item inválido", err)
	}

	item, err := s.repo.FindStockItemByID(id, organizationID)
	if err != nil {
		return err
	}

	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)

	if name == "" {
		return apperror.BadRequest("o nome do item é obrigatório", nil)
	}

	if utf8.RuneCountInString(name) > 120 {
		return apperror.BadRequest("o nome deve possuir no máximo 120 caracteres", nil)
	}

	if utf8.RuneCountInString(description) > 500 {
		return apperror.BadRequest("a descrição deve possuir no máximo 500 caracteres", nil)
	}

	item.Name = name
	item.Description = description
	item.CategoryID = input.CategoryID

	if input.Active != nil {
		item.Active = *input.Active
	}

	if err := s.repo.UpdateStockItem(*item); err != nil {
		return err
	}

	return nil
}

func (s *stockService) DeleteStockItem(idString string, organizationID uuid.UUID) error {
	id, err := uuid.Parse(idString)
	if err != nil {
		return apperror.BadRequest("ID do item inválido", err)
	}

	item, err := s.repo.FindStockItemByID(id, organizationID)
	if err != nil {
		return err
	}

	item.Active = false

	return s.repo.UpdateStockItem(*item)
}
