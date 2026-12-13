package service

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/timeutil"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
)

type CountingService interface {
	ListProcesses(pageQuery, pageSizeQuery, status, startDate, endDate string, organizationID uuid.UUID) (*ListCountingProcessesResponse, error)
	GetProcess(idString string, organizationID uuid.UUID) (*CountingProcessResponse, error)
	CreateProcess(input dto.CreateCountingProcessRequest, organizationID uuid.UUID) error
	UpdateProcess(idString string, input dto.UpdateCountingProcessRequest, organizationID uuid.UUID) error
	CancelProcess(idString string, organizationID uuid.UUID) error
	FinalizeProcess(idString string, userID uuid.UUID, organizationID uuid.UUID) error
	DeleteProcess(idString string, organizationID uuid.UUID) error

	ListProcessItems(processIDString, pageQuery, pageSizeQuery string, organizationID uuid.UUID) (*ListProcessItemsResponse, error)
	AddProcessItem(processIDString string, input dto.AddCountingItemRequest, organizationID uuid.UUID) error
	DeleteProcessItem(processIDString, itemIDString string, organizationID uuid.UUID) error

	ListStockItems(pageQuery, pageSizeQuery, categoryID, search string, organizationID uuid.UUID) (*ListCountingStockItemsResponse, error)
	GetStockItemDetail(idString, pageQuery, pageSizeQuery, startDate, endDate string, organizationID uuid.UUID) (*StockItemDetailResponse, error)
	CreateIndividualEntry(input dto.CreateIndividualEntryRequest, organizationID uuid.UUID) error
	ListIndividualEntries(pageQuery, pageSizeQuery, startDate, endDate, itemName, categoryID, direction, userName string, organizationID uuid.UUID) (*ListIndividualEntriesResponse, error)
	ListFinalizedItems(pageQuery, pageSizeQuery, startDate, endDate, itemName, categoryID, direction, userName, processName string, organizationID uuid.UUID) (*ListFinalizedItemsResponse, error)
}

type countingService struct {
	repo     repository.CountingRepository
	userRepo repository.UserRepository
	notifier CountingNotifier
}

func NewCountingService(
	repo repository.CountingRepository,
	userRepo repository.UserRepository,
	notifier CountingNotifier,
) CountingService {
	return &countingService{
		repo:     repo,
		userRepo: userRepo,
		notifier: notifier,
	}
}

type CountingProcessResponse struct {
	domain.CountingProcess
	ItemsCount    int `json:"items_count"`
	TotalQuantity int `json:"total_quantity"`
}

type ListCountingProcessesResponse struct {
	Items []CountingProcessResponse `json:"items"`
	Pages *repository.Pagination    `json:"pagination"`
}

type ListProcessItemsResponse struct {
	Items []domain.CountingItem  `json:"items"`
	Pages *repository.Pagination `json:"pagination"`
}

type ListCountingStockItemsResponse struct {
	Items []domain.StockItem     `json:"items"`
	Pages *repository.Pagination `json:"pagination"`
}

type StockItemDetailResponse struct {
	Item      domain.StockItem       `json:"item"`
	Movements []domain.StockMovement `json:"movements"`
	Pages     *repository.Pagination `json:"pagination"`
}

type ListIndividualEntriesResponse struct {
	Items         []domain.IndividualEntry `json:"items"`
	TotalQuantity int64                    `json:"total_quantity"`
	Pages         *repository.Pagination   `json:"pagination"`
}

type ListFinalizedItemsResponse struct {
	Items []domain.FinalizedCountingItem `json:"items"`
	Pages *repository.Pagination         `json:"pagination"`
}

func (s *countingService) ListProcesses(pageQuery, pageSizeQuery, status, startDate, endDate string, organizationID uuid.UUID) (*ListCountingProcessesResponse, error) {
	page, pageSize, err := parsePagination(pageQuery, pageSizeQuery)
	if err != nil {
		return nil, err
	}

	processStatus, err := parseProcessStatus(status)
	if err != nil {
		return nil, err
	}

	start, err := timeutil.ParseOptionalDate(startDate)
	if err != nil {
		return nil, apperror.BadRequest("Data inicial inválida", err)
	}

	end, err := timeutil.ParseOptionalDate(endDate)
	if err != nil {
		return nil, apperror.BadRequest("Data final inválida", err)
	}

	filters := repository.CountingProcessFilters{
		OrganizationID: organizationID,
		Status:         processStatus,
		StartDate:      start,
		EndDate:        end,
	}

	total, err := s.repo.CountProcesses(filters)
	if err != nil {
		return nil, err
	}

	pg, err := repository.NewPagination(page, pageSize, total)
	if err != nil {
		return nil, err
	}

	processes, pages, err := s.repo.ListProcesses(pg, filters)
	if err != nil {
		return nil, err
	}

	items := make([]CountingProcessResponse, 0, len(processes))
	for _, process := range processes {
		items = append(items, buildProcessResponse(process))
	}

	return &ListCountingProcessesResponse{
		Items: items,
		Pages: pages,
	}, nil
}

func (s *countingService) GetProcess(idString string, organizationID uuid.UUID) (*CountingProcessResponse, error) {
	id, err := uuid.Parse(idString)
	if err != nil {
		return nil, apperror.BadRequest("ID do processo inválido", err)
	}

	process, err := s.repo.FindProcessByID(id, organizationID)
	if err != nil {
		return nil, err
	}

	response := buildProcessResponse(*process)

	return &response, nil
}

func (s *countingService) CreateProcess(input dto.CreateCountingProcessRequest, organizationID uuid.UUID) error {
	name, description, err := validateProcessInput(input.Name, input.Description)
	if err != nil {
		return err
	}

	startedAt, err := parseOptionalTime(input.StartDate)
	if err != nil {
		return apperror.BadRequest("Data de início inválida", err)
	}

	direction, err := parseDirection(input.Direction)
	if err != nil {
		return err
	}

	process := domain.CountingProcess{
		ID:             uuid.New(),
		OrganizationID: organizationID,
		Name:           name,
		Description:    description,
		UserID:         input.UserID,
		Status:         domain.CountingStatusActive,
		Direction:      direction,
		StartedAt:      startedAt,
	}

	if err := s.repo.CreateProcess(process); err != nil {
		return err
	}

	return nil
}

func (s *countingService) UpdateProcess(idString string, input dto.UpdateCountingProcessRequest, organizationID uuid.UUID) error {
	id, err := uuid.Parse(idString)
	if err != nil {
		return apperror.BadRequest("ID do processo inválido", err)
	}

	name, description, err := validateProcessInput(input.Name, input.Description)
	if err != nil {
		return err
	}

	startedAt, err := parseOptionalTime(input.StartDate)
	if err != nil {
		return apperror.BadRequest("Data de início inválida", err)
	}

	direction, err := parseDirection(input.Direction)
	if err != nil {
		return err
	}

	process, err := s.repo.FindProcessByID(id, organizationID)
	if err != nil {
		return err
	}

	if process.Status != domain.CountingStatusActive {
		return apperror.BadRequest("Somente processos em andamento podem ser editados", nil)
	}

	process.Name = name
	process.Description = description
	process.StartedAt = startedAt
	process.Direction = direction

	return s.repo.UpdateProcess(*process)
}

func (s *countingService) CancelProcess(idString string, organizationID uuid.UUID) error {
	id, err := uuid.Parse(idString)
	if err != nil {
		return apperror.BadRequest("ID do processo inválido", err)
	}

	return s.repo.CancelProcess(id, organizationID)
}

func (s *countingService) FinalizeProcess(idString string, userID uuid.UUID, organizationID uuid.UUID) error {
	id, err := uuid.Parse(idString)
	if err != nil {
		return apperror.BadRequest("ID do processo inválido", err)
	}

	process, err := s.repo.FindProcessByID(id, organizationID)
	if err != nil {
		return err
	}

	if err := s.repo.FinalizeProcess(id, userID, organizationID); err != nil {
		return err
	}

	if s.notifier != nil {
		s.notifier.NotifyProcessFinalized(*process, userID)
	}

	return nil
}

func (s *countingService) DeleteProcess(idString string, organizationID uuid.UUID) error {
	id, err := uuid.Parse(idString)
	if err != nil {
		return apperror.BadRequest("ID do processo inválido", err)
	}

	return s.repo.DeleteProcess(id, organizationID)
}

func (s *countingService) ListProcessItems(processIDString, pageQuery, pageSizeQuery string, organizationID uuid.UUID) (*ListProcessItemsResponse, error) {
	processID, err := uuid.Parse(processIDString)
	if err != nil {
		return nil, apperror.BadRequest("ID do processo inválido", err)
	}

	page, pageSize, err := parsePagination(pageQuery, pageSizeQuery)
	if err != nil {
		return nil, err
	}

	if _, err := s.repo.FindProcessByID(processID, organizationID); err != nil {
		return nil, err
	}

	total, err := s.repo.CountProcessItems(processID, organizationID)
	if err != nil {
		return nil, err
	}

	pg, err := repository.NewPagination(page, pageSize, total)
	if err != nil {
		return nil, err
	}

	items, pages, err := s.repo.ListProcessItems(processID, pg, organizationID)
	if err != nil {
		return nil, err
	}

	return &ListProcessItemsResponse{
		Items: items,
		Pages: pages,
	}, nil
}

func (s *countingService) AddProcessItem(processIDString string, input dto.AddCountingItemRequest, organizationID uuid.UUID) error {
	processID, err := uuid.Parse(processIDString)
	if err != nil {
		return apperror.BadRequest("ID do processo inválido", err)
	}

	process, err := s.repo.FindProcessByID(processID, organizationID)
	if err != nil {
		return err
	}

	if process.Status != domain.CountingStatusActive {
		return apperror.BadRequest("Somente processos em andamento podem receber novos itens", nil)
	}

	if input.Quantity < 1 {
		return apperror.BadRequest("A quantidade deve ser maior que zero", nil)
	}

	stockItem, err := s.resolveStockItem(input.StockItemID, input.ItemName, input.CategoryID, input.UserID, organizationID)
	if err != nil {
		return err
	}

	countedAt, err := parseCountDate(input.Date)
	if err != nil {
		return apperror.BadRequest("Data da contagem inválida", err)
	}

	direction := process.Direction
	if strings.TrimSpace(input.Direction) != "" {
		direction, err = parseDirection(input.Direction)
		if err != nil {
			return err
		}
	}

	item := domain.CountingItem{
		OrganizationID: process.OrganizationID,
		ProcessID:      process.ID,
		StockItemID:    stockItem.ID,
		ItemName:       stockItem.Name,
		CategoryID:     stockItem.CategoryID,
		CategoryName:   categoryName(stockItem),
		Direction:      direction,
		Quantity:       input.Quantity,
		UserID:         input.UserID,
		UserName:       s.userName(input.UserID, organizationID),
		CountedAt:      countedAt,
	}

	return s.repo.CreateProcessItem(item)
}

func (s *countingService) DeleteProcessItem(processIDString, itemIDString string, organizationID uuid.UUID) error {
	processID, err := uuid.Parse(processIDString)
	if err != nil {
		return apperror.BadRequest("ID do processo inválido", err)
	}

	itemID, err := uuid.Parse(itemIDString)
	if err != nil {
		return apperror.BadRequest("ID do item inválido", err)
	}

	process, err := s.repo.FindProcessByID(processID, organizationID)
	if err != nil {
		return err
	}

	if process.Status != domain.CountingStatusActive {
		return apperror.BadRequest("Somente processos em andamento podem ter itens removidos", nil)
	}

	return s.repo.DeleteProcessItem(processID, itemID, organizationID)
}

func (s *countingService) ListStockItems(pageQuery, pageSizeQuery, categoryIDString, search string, organizationID uuid.UUID) (*ListCountingStockItemsResponse, error) {
	page, pageSize, err := parsePagination(pageQuery, pageSizeQuery)
	if err != nil {
		return nil, err
	}

	var categoryID *uuid.UUID
	if strings.TrimSpace(categoryIDString) != "" {
		parsed, err := uuid.Parse(categoryIDString)
		if err != nil {
			return nil, apperror.BadRequest("ID da categoria inválido", err)
		}

		categoryID = &parsed
	}

	total, err := s.repo.CountStockItemsForCounting(categoryID, search, organizationID)
	if err != nil {
		return nil, err
	}

	pg, err := repository.NewPagination(page, pageSize, total)
	if err != nil {
		return nil, err
	}

	items, pages, err := s.repo.ListStockItemsForCounting(pg, categoryID, search, organizationID)
	if err != nil {
		return nil, err
	}

	return &ListCountingStockItemsResponse{
		Items: items,
		Pages: pages,
	}, nil
}

func (s *countingService) GetStockItemDetail(idString, pageQuery, pageSizeQuery, startDate, endDate string, organizationID uuid.UUID) (*StockItemDetailResponse, error) {
	id, err := uuid.Parse(idString)
	if err != nil {
		return nil, apperror.BadRequest("ID do item de estoque inválido", err)
	}

	page, pageSize, err := parsePagination(pageQuery, pageSizeQuery)
	if err != nil {
		return nil, err
	}

	start, err := timeutil.ParseOptionalDate(startDate)
	if err != nil {
		return nil, apperror.BadRequest("Data inicial inválida", err)
	}

	end, err := timeutil.ParseOptionalDate(endDate)
	if err != nil {
		return nil, apperror.BadRequest("Data final inválida", err)
	}

	item, err := s.repo.FindStockItem(id, organizationID)
	if err != nil {
		return nil, err
	}

	total, err := s.repo.CountStockItemMovements(id, start, end, organizationID)
	if err != nil {
		return nil, err
	}

	pg, err := repository.NewPagination(page, pageSize, total)
	if err != nil {
		return nil, err
	}

	movements, pages, err := s.repo.ListStockItemMovements(pg, id, start, end, organizationID)
	if err != nil {
		return nil, err
	}

	return &StockItemDetailResponse{
		Item:      *item,
		Movements: movements,
		Pages:     pages,
	}, nil
}

func (s *countingService) CreateIndividualEntry(input dto.CreateIndividualEntryRequest, organizationID uuid.UUID) error {
	if input.Quantity < 1 {
		return apperror.BadRequest("A quantidade deve ser maior que zero", nil)
	}

	stockItem, err := s.resolveStockItem(input.StockItemID, input.ItemName, input.CategoryID, input.UserID, organizationID)
	if err != nil {
		return err
	}

	entryDate, err := parseCountDate(input.Date)
	if err != nil {
		return apperror.BadRequest("Data da inserção inválida", err)
	}

	direction, err := parseDirection(input.Direction)
	if err != nil {
		return err
	}

	entry := domain.IndividualEntry{
		OrganizationID: organizationID,
		StockItemID:    stockItem.ID,
		ItemName:       stockItem.Name,
		CategoryID:     stockItem.CategoryID,
		CategoryName:   categoryName(stockItem),
		Direction:      direction,
		Quantity:       input.Quantity,
		EntryDate:      entryDate,
		UserID:         input.UserID,
		UserName:       s.userName(input.UserID, organizationID),
	}

	if err := s.repo.CreateIndividualEntry(entry); err != nil {
		return err
	}

	if s.notifier != nil {
		s.notifier.NotifyIndividualEntry(entry)
	}

	return nil
}

func (s *countingService) ListIndividualEntries(pageQuery, pageSizeQuery, startDate, endDate, itemName, categoryID, direction, userName string, organizationID uuid.UUID) (*ListIndividualEntriesResponse, error) {
	page, pageSize, err := parsePagination(pageQuery, pageSizeQuery)
	if err != nil {
		return nil, err
	}

	start, err := timeutil.ParseOptionalDate(startDate)
	if err != nil {
		return nil, apperror.BadRequest("Data inicial inválida", err)
	}

	end, err := timeutil.ParseOptionalDate(endDate)
	if err != nil {
		return nil, apperror.BadRequest("Data final inválida", err)
	}

	category, err := parseOptionalUUID(categoryID, "ID da categoria")
	if err != nil {
		return nil, err
	}

	directionFilter, err := parseDirectionFilter(direction)
	if err != nil {
		return nil, err
	}

	filters := repository.IndividualEntryFilters{
		OrganizationID: organizationID,
		StartDate:      start,
		EndDate:        end,
		ItemName:       itemName,
		CategoryID:     category,
		Direction:      directionFilter,
		UserName:       userName,
	}

	total, err := s.repo.CountIndividualEntries(filters)
	if err != nil {
		return nil, err
	}

	pg, err := repository.NewPagination(page, pageSize, total)
	if err != nil {
		return nil, err
	}

	entries, pages, err := s.repo.ListIndividualEntries(pg, filters)
	if err != nil {
		return nil, err
	}

	totalQuantity, err := s.repo.SumIndividualEntries(filters)
	if err != nil {
		return nil, err
	}

	return &ListIndividualEntriesResponse{
		Items:         entries,
		TotalQuantity: totalQuantity,
		Pages:         pages,
	}, nil
}

func (s *countingService) ListFinalizedItems(pageQuery, pageSizeQuery, startDate, endDate, itemName, categoryID, direction, userName, processName string, organizationID uuid.UUID) (*ListFinalizedItemsResponse, error) {
	page, pageSize, err := parsePagination(pageQuery, pageSizeQuery)
	if err != nil {
		return nil, err
	}

	start, err := timeutil.ParseOptionalDate(startDate)
	if err != nil {
		return nil, apperror.BadRequest("Data inicial inválida", err)
	}

	end, err := timeutil.ParseOptionalDate(endDate)
	if err != nil {
		return nil, apperror.BadRequest("Data final inválida", err)
	}

	category, err := parseOptionalUUID(categoryID, "ID da categoria")
	if err != nil {
		return nil, err
	}

	directionFilter, err := parseDirectionFilter(direction)
	if err != nil {
		return nil, err
	}

	filters := repository.FinalizedItemFilters{
		OrganizationID: organizationID,
		StartDate:      start,
		EndDate:        end,
		ItemName:       itemName,
		CategoryID:     category,
		Direction:      directionFilter,
		UserName:       userName,
		ProcessName:    processName,
	}

	total, err := s.repo.CountFinalizedItems(filters)
	if err != nil {
		return nil, err
	}

	pg, err := repository.NewPagination(page, pageSize, total)
	if err != nil {
		return nil, err
	}

	items, pages, err := s.repo.ListFinalizedItems(pg, filters)
	if err != nil {
		return nil, err
	}

	return &ListFinalizedItemsResponse{
		Items: items,
		Pages: pages,
	}, nil
}

func (s *countingService) resolveStockItem(stockItemIDString, itemName, categoryIDString string, userID uuid.UUID, organizationID uuid.UUID) (*domain.StockItem, error) {
	if strings.TrimSpace(stockItemIDString) != "" {
		stockItemID, err := uuid.Parse(stockItemIDString)
		if err != nil {
			return nil, apperror.BadRequest("ID do item de estoque inválido", err)
		}

		return s.repo.FindStockItem(stockItemID, organizationID)
	}

	itemName = strings.TrimSpace(itemName)
	if itemName == "" {
		return nil, apperror.BadRequest("Selecione um item ou informe o nome do novo item", nil)
	}

	var categoryID *uuid.UUID
	if strings.TrimSpace(categoryIDString) != "" {
		parsed, err := uuid.Parse(categoryIDString)
		if err != nil {
			return nil, apperror.BadRequest("ID da categoria inválido", err)
		}

		categoryID = &parsed
	}

	return s.repo.EnsureStockItem(itemName, categoryID, userID, organizationID)
}

func (s *countingService) userName(userID uuid.UUID, organizationID uuid.UUID) string {
	user, err := s.userRepo.FindByID(userID, organizationID)
	if err != nil || user == nil {
		return "Usuário"
	}

	return user.Name
}

func buildProcessResponse(process domain.CountingProcess) CountingProcessResponse {
	total := 0
	for _, item := range process.Items {
		total += item.Quantity
	}

	return CountingProcessResponse{
		CountingProcess: process,
		ItemsCount:      len(process.Items),
		TotalQuantity:   total,
	}
}

func validateProcessInput(name, description string) (string, string, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)

	if name == "" {
		return "", "", apperror.BadRequest("o nome do processo é obrigatório", nil)
	}

	if utf8.RuneCountInString(name) > 120 {
		return "", "", apperror.BadRequest("o nome deve possuir no máximo 120 caracteres", nil)
	}

	if utf8.RuneCountInString(description) > 500 {
		return "", "", apperror.BadRequest("a descrição deve possuir no máximo 500 caracteres", nil)
	}

	return name, description, nil
}

func parsePagination(pageQuery, pageSizeQuery string) (int, int, error) {
	page, err := strconv.Atoi(pageQuery)
	if err != nil {
		return 0, 0, apperror.BadRequest("Erro ao buscar dados da página solicitada", err)
	}

	pageSize, err := strconv.Atoi(pageSizeQuery)
	if err != nil {
		return 0, 0, apperror.BadRequest("Tamanho limite da página inválido", err)
	}

	return page, pageSize, nil
}

func parseOptionalUUID(value, field string) (*uuid.UUID, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	parsed, err := uuid.Parse(value)
	if err != nil {
		return nil, apperror.BadRequest(field+" inválido", err)
	}

	return &parsed, nil
}

func parseDirectionFilter(value string) (domain.MovementDirection, error) {
	switch strings.TrimSpace(value) {
	case "":
		return "", nil
	case string(domain.MovementEntry):
		return domain.MovementEntry, nil
	case string(domain.MovementExit):
		return domain.MovementExit, nil
	default:
		return "", apperror.BadRequest("Tipo de movimentação inválido", nil)
	}
}

func parseDirection(value string) (domain.MovementDirection, error) {
	switch strings.TrimSpace(value) {
	case "", string(domain.MovementEntry):
		return domain.MovementEntry, nil
	case string(domain.MovementExit):
		return domain.MovementExit, nil
	default:
		return "", apperror.BadRequest("Tipo de movimentação inválido", nil)
	}
}

func parseProcessStatus(status string) (domain.CountingStatus, error) {
	switch strings.TrimSpace(status) {
	case "":
		return "", nil
	case string(domain.CountingStatusActive):
		return domain.CountingStatusActive, nil
	case string(domain.CountingStatusFinalized):
		return domain.CountingStatusFinalized, nil
	case string(domain.CountingStatusCancelled):
		return domain.CountingStatusCancelled, nil
	default:
		return "", apperror.BadRequest("Status do processo inválido", nil)
	}
}

func parseOptionalTime(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	parsed, err := timeutil.ParseDate(value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

func parseCountDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		now := time.Now()

		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()), nil
	}

	return timeutil.ParseDate(value)
}

func categoryName(item *domain.StockItem) string {
	if item == nil || item.Category == nil {
		return ""
	}

	return item.Category.Name
}
