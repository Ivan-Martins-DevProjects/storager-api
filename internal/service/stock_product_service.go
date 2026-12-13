package service

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	queryfilter "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/query_filter"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
)

type StockProductService interface {
	ListAllStockProducts(
		pageQuery, pageSizeQuery, idString string,
		filters []queryfilter.Filter,
		organizationID uuid.UUID,
	) (*ListAllProductsResponse, error)
}

type stockProductService struct {
	repo repository.StockProductRepository
}

func NewStockProductService(db repository.StockProductRepository) *stockProductService {
	return &stockProductService{
		repo: db,
	}
}

type ProductsResponse struct {
	Products   []domain.StockProduct `json:"items"`
	TotalItems int64                 `json:"total_items"`
	Quantity   int64                 `json:"quantity"`
}

type ListAllProductsResponse struct {
	Items ProductsResponse       `json:"items"`
	Pages *repository.Pagination `json:"pagination"`
}

func (s *stockProductService) ListAllStockProducts(
	pageQuery, pageSizeQuery, idString string,
	filters []queryfilter.Filter,
	organizationID uuid.UUID,
) (*ListAllProductsResponse, error) {
	page, err := strconv.Atoi(pageQuery)
	if err != nil {
		return nil, apperror.BadRequest("Erro ao buscar dados da página solicitada", err)
	}

	pageSize, err := strconv.Atoi(pageSizeQuery)
	if err != nil {
		return nil, apperror.BadRequest("Tamanho limite da página inválido", err)
	}

	id, err := uuid.Parse(idString)
	if err != nil {
		return nil, err
	}

	total, err := s.repo.CountAllStockProducts(id, organizationID)
	if err != nil {
		return nil, err
	}

	pg, err := repository.NewPagination(page, pageSize, total)
	if err != nil {
		return nil, err
	}

	stockItems, err := s.repo.ListAllStockProducts(pg, id, filters, organizationID)
	if err != nil {
		return nil, err
	}

	items := ProductsResponse{
		Products:   stockItems,
		TotalItems: total,
		Quantity:   10,
	}

	return &ListAllProductsResponse{
		Items: items,
		Pages: pg,
	}, nil
}
