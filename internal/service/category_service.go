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

type CategoryService interface {
	List(pageQuery, pageSizeQuery, search string, organizationID uuid.UUID) (*ListCategoriesResponse, error)
	ListAll(organizationID uuid.UUID) ([]domain.Category, error)
	Create(input dto.CreateCategoryRequest, organizationID uuid.UUID) error
	Update(idString string, input dto.UpdateCategoryRequest, organizationID uuid.UUID) error
	Delete(idString string, organizationID uuid.UUID) error
}

type categoryService struct {
	repo repository.CategoryRepository
}

func NewCategoryService(repo repository.CategoryRepository) CategoryService {
	return &categoryService{repo: repo}
}

type ListCategoriesResponse struct {
	Items []domain.Category      `json:"items"`
	Pages *repository.Pagination `json:"pagination"`
}

func (s *categoryService) List(pageQuery, pageSizeQuery, search string, organizationID uuid.UUID) (*ListCategoriesResponse, error) {
	page, err := strconv.Atoi(pageQuery)
	if err != nil {
		return nil, apperror.BadRequest("Erro ao buscar dados da página solicitada", err)
	}

	pageSize, err := strconv.Atoi(pageSizeQuery)
	if err != nil {
		return nil, apperror.BadRequest("Tamanho limite da página inválido", err)
	}

	total, err := s.repo.Count(strings.TrimSpace(search), organizationID)
	if err != nil {
		return nil, err
	}

	pg, err := repository.NewPagination(page, pageSize, total)
	if err != nil {
		return nil, err
	}

	categories, pages, err := s.repo.List(pg, strings.TrimSpace(search), organizationID)
	if err != nil {
		return nil, err
	}

	return &ListCategoriesResponse{
		Items: categories,
		Pages: pages,
	}, nil
}

func (s *categoryService) ListAll(organizationID uuid.UUID) ([]domain.Category, error) {
	return s.repo.ListAll(organizationID)
}

func (s *categoryService) Create(input dto.CreateCategoryRequest, organizationID uuid.UUID) error {
	name, description, err := validateCategoryInput(input.Name, input.Description)
	if err != nil {
		return err
	}

	active := true
	if input.Active != nil {
		active = *input.Active
	}

	category := domain.Category{
		ID:             uuid.New(),
		OrganizationID: organizationID,
		Name:           name,
		Description:    description,
		Active:         active,
		CreatedBy:      input.CreatedBy,
	}

	return s.repo.Create(category)
}

func (s *categoryService) Update(idString string, input dto.UpdateCategoryRequest, organizationID uuid.UUID) error {
	id, err := uuid.Parse(idString)
	if err != nil {
		return apperror.BadRequest("ID da categoria inválido", err)
	}

	name, description, err := validateCategoryInput(input.Name, input.Description)
	if err != nil {
		return err
	}

	category, err := s.repo.FindByID(id, organizationID)
	if err != nil {
		return err
	}

	category.Name = name
	category.Description = description

	if input.Active != nil {
		category.Active = *input.Active
	}

	return s.repo.Update(*category)
}

func (s *categoryService) Delete(idString string, organizationID uuid.UUID) error {
	id, err := uuid.Parse(idString)
	if err != nil {
		return apperror.BadRequest("ID da categoria inválido", err)
	}

	if _, err := s.repo.FindByID(id, organizationID); err != nil {
		return err
	}

	linkedItems, err := s.repo.CountStockItems(id, organizationID)
	if err != nil {
		return err
	}

	if linkedItems > 0 {
		return apperror.BadRequest(
			"Não é possível excluir uma categoria vinculada a itens do estoque",
			nil,
		)
	}

	return s.repo.Delete(id, organizationID)
}

func validateCategoryInput(name, description string) (string, string, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)

	if name == "" {
		return "", "", apperror.BadRequest("o nome da categoria é obrigatório", nil)
	}

	if utf8.RuneCountInString(name) > 120 {
		return "", "", apperror.BadRequest("o nome deve possuir no máximo 120 caracteres", nil)
	}

	if utf8.RuneCountInString(description) > 500 {
		return "", "", apperror.BadRequest("a descrição deve possuir no máximo 500 caracteres", nil)
	}

	return name, description, nil
}
