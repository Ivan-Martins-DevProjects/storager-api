package repository

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/timeutil"
)

type CountingProcessFilters struct {
	OrganizationID uuid.UUID
	Status         domain.CountingStatus
	StartDate      *time.Time
	EndDate        *time.Time
}

type IndividualEntryFilters struct {
	OrganizationID uuid.UUID
	StartDate      *time.Time
	EndDate        *time.Time
	ItemName       string
	CategoryID     *uuid.UUID
	Direction      domain.MovementDirection
	UserName       string
}

type FinalizedItemFilters struct {
	OrganizationID uuid.UUID
	StartDate      *time.Time
	EndDate        *time.Time
	ItemName       string
	CategoryID     *uuid.UUID
	Direction      domain.MovementDirection
	UserName       string
	ProcessName    string
}

type CountingRepository interface {
	ListProcesses(pg *Pagination, filters CountingProcessFilters) ([]domain.CountingProcess, *Pagination, error)
	CountProcesses(filters CountingProcessFilters) (int64, error)
	FindProcessByID(id uuid.UUID, organizationID uuid.UUID) (*domain.CountingProcess, error)
	CreateProcess(process domain.CountingProcess) error
	UpdateProcess(process domain.CountingProcess) error
	CancelProcess(id uuid.UUID, organizationID uuid.UUID) error
	DeleteProcess(id uuid.UUID, organizationID uuid.UUID) error
	FinalizeProcess(id uuid.UUID, finalizedBy uuid.UUID, organizationID uuid.UUID) error

	ListProcessItems(processID uuid.UUID, pg *Pagination, organizationID uuid.UUID) ([]domain.CountingItem, *Pagination, error)
	CountProcessItems(processID uuid.UUID, organizationID uuid.UUID) (int64, error)
	CreateProcessItem(item domain.CountingItem) error
	DeleteProcessItem(processID, itemID uuid.UUID, organizationID uuid.UUID) error

	FindStockItem(id uuid.UUID, organizationID uuid.UUID) (*domain.StockItem, error)
	EnsureStockItem(name string, categoryID *uuid.UUID, userID uuid.UUID, organizationID uuid.UUID) (*domain.StockItem, error)
	ListStockItemsForCounting(pg *Pagination, categoryID *uuid.UUID, search string, organizationID uuid.UUID) ([]domain.StockItem, *Pagination, error)
	CountStockItemsForCounting(categoryID *uuid.UUID, search string, organizationID uuid.UUID) (int64, error)
	ListStockItemMovements(pg *Pagination, stockItemID uuid.UUID, start, end *time.Time, organizationID uuid.UUID) ([]domain.StockMovement, *Pagination, error)
	CountStockItemMovements(stockItemID uuid.UUID, start, end *time.Time, organizationID uuid.UUID) (int64, error)

	CreateIndividualEntry(entry domain.IndividualEntry) error
	ListIndividualEntries(pg *Pagination, filters IndividualEntryFilters) ([]domain.IndividualEntry, *Pagination, error)
	CountIndividualEntries(filters IndividualEntryFilters) (int64, error)
	SumIndividualEntries(filters IndividualEntryFilters) (int64, error)

	ListFinalizedItems(pg *Pagination, filters FinalizedItemFilters) ([]domain.FinalizedCountingItem, *Pagination, error)
	CountFinalizedItems(filters FinalizedItemFilters) (int64, error)
}

type countingRepository struct {
	db *gorm.DB
}

func NewCountingRepository(db *gorm.DB) CountingRepository {
	return &countingRepository{db: db}
}

func (r *countingRepository) ListProcesses(pg *Pagination, filters CountingProcessFilters) ([]domain.CountingProcess, *Pagination, error) {
	var processes []domain.CountingProcess

	query := applyCountingProcessFilters(r.db.Model(&domain.CountingProcess{}), filters)

	if err := query.
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order("counted_at DESC")
		}).
		Order(processTimeColumn(filters.Status) + " DESC").
		Limit(pg.PageSize).
		Offset(pg.Offset).
		Find(&processes).
		Error; err != nil {
		return nil, pg, apperror.InternalServerError("Erro ao listar processos de contagem", err)
	}

	return processes, pg, nil
}

func (r *countingRepository) CountProcesses(filters CountingProcessFilters) (int64, error) {
	var total int64

	query := applyCountingProcessFilters(r.db.Model(&domain.CountingProcess{}), filters)
	if err := query.Count(&total).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar processos de contagem", err)
	}

	return total, nil
}

func (r *countingRepository) FindProcessByID(id uuid.UUID, organizationID uuid.UUID) (*domain.CountingProcess, error) {
	var process domain.CountingProcess

	result := r.db.
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order("counted_at DESC")
		}).
		First(&process, "id = ? AND organization_id = ?", id, organizationID)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Processo de contagem não encontrado", result.Error)
		}

		return nil, apperror.InternalServerError("Erro ao buscar processo de contagem", result.Error)
	}

	return &process, nil
}

func (r *countingRepository) CreateProcess(process domain.CountingProcess) error {
	if err := r.db.Create(&process).Error; err != nil {
		return apperror.InternalServerError("Erro ao criar processo de contagem", err)
	}

	return nil
}

func (r *countingRepository) UpdateProcess(process domain.CountingProcess) error {
	if err := r.db.
		Model(&domain.CountingProcess{}).
		Where("id = ? AND status = ?", process.ID, domain.CountingStatusActive).
		Updates(map[string]any{
			"name":        process.Name,
			"description": process.Description,
			"started_at":  process.StartedAt,
			"direction":   process.Direction,
		}).Error; err != nil {
		return apperror.InternalServerError("Erro ao atualizar processo de contagem", err)
	}

	return nil
}

func (r *countingRepository) CancelProcess(id uuid.UUID, organizationID uuid.UUID) error {
	now := time.Now()

	result := r.db.
		Model(&domain.CountingProcess{}).
		Where("id = ? AND status = ? AND organization_id = ?", id, domain.CountingStatusActive, organizationID).
		Updates(map[string]any{
			"status":       domain.CountingStatusCancelled,
			"cancelled_at": now,
		})

	if result.Error != nil {
		return apperror.InternalServerError("Erro ao cancelar processo de contagem", result.Error)
	}

	if result.RowsAffected == 0 {
		return apperror.BadRequest("Somente processos em andamento podem ser cancelados", nil)
	}

	return nil
}

func (r *countingRepository) DeleteProcess(id uuid.UUID, organizationID uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("process_id = ?", id).Delete(&domain.CountingItem{}).Error; err != nil {
			return apperror.InternalServerError("Erro ao excluir itens do processo", err)
		}

		result := tx.Delete(&domain.CountingProcess{}, "id = ? AND organization_id = ?", id, organizationID)
		if result.Error != nil {
			return apperror.InternalServerError("Erro ao excluir processo de contagem", result.Error)
		}

		if result.RowsAffected == 0 {
			return apperror.NotFound("Processo de contagem não encontrado", nil)
		}

		return nil
	})
}

func (r *countingRepository) FinalizeProcess(id uuid.UUID, finalizedBy uuid.UUID, organizationID uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var process domain.CountingProcess

		if err := tx.
			Preload("Items", func(db *gorm.DB) *gorm.DB {
				return db.Order("counted_at DESC")
			}).
			First(&process, "id = ? AND organization_id = ?", id, organizationID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperror.NotFound("Processo de contagem não encontrado", err)
			}

			return apperror.InternalServerError("Erro ao buscar processo de contagem", err)
		}

		if process.Status != domain.CountingStatusActive {
			return apperror.BadRequest("Somente processos em andamento podem ser finalizados", nil)
		}

		if len(process.Items) == 0 {
			return apperror.BadRequest("Adicione ao menos um item antes de finalizar o processo", nil)
		}

		now := time.Now()
		processID := process.ID

		// Agrupa por item + direção: o mesmo item contado várias vezes no
		// processo vira uma única linha agregada na conta corrente.
		type finalizedGroup struct {
			item      domain.CountingItem
			direction domain.MovementDirection
			quantity  int
		}

		groups := make(map[string]*finalizedGroup, len(process.Items))
		order := make([]string, 0, len(process.Items))

		for _, item := range process.Items {
			direction := item.Direction
			if direction == "" {
				direction = domain.MovementEntry
			}

			key := item.StockItemID.String() + "|" + string(direction)
			group, exists := groups[key]
			if !exists {
				group = &finalizedGroup{
					item:      item,
					direction: direction,
				}
				groups[key] = group
				order = append(order, key)
			}

			group.quantity += item.Quantity

			if item.CountedAt.After(group.item.CountedAt) {
				group.item.UserID = item.UserID
				group.item.UserName = item.UserName
				group.item.CountedAt = item.CountedAt
			}
		}

		// Entradas primeiro para evitar falta de saldo quando o mesmo processo
		// tiver entrada e saída do mesmo item.
		sort.SliceStable(order, func(i, j int) bool {
			left := groups[order[i]]
			right := groups[order[j]]

			if left.direction != right.direction {
				return left.direction == domain.MovementEntry
			}

			return left.item.ItemName < right.item.ItemName
		})

		for _, key := range order {
			group := groups[key]
			item := group.item

			balanceAfter, err := applyStockDelta(tx, item.StockItemID, group.direction, group.quantity)
			if err != nil {
				return err
			}

			finalized := domain.FinalizedCountingItem{
				OrganizationID: process.OrganizationID,
				ProcessID:      process.ID,
				ProcessName:    process.Name,
				StockItemID:    item.StockItemID,
				ItemName:       item.ItemName,
				CategoryID:     item.CategoryID,
				CategoryName:   item.CategoryName,
				Direction:      group.direction,
				Quantity:       group.quantity,
				UserID:         item.UserID,
				UserName:       item.UserName,
				CountedAt:      item.CountedAt,
				FinalizedBy:    finalizedBy,
				FinalizedAt:    now,
			}

			if err := tx.Create(&finalized).Error; err != nil {
				return apperror.InternalServerError("Erro ao registrar item finalizado", err)
			}

			movement := domain.StockMovement{
				OrganizationID: process.OrganizationID,
				Source:         "process",
				StockItemID:    item.StockItemID,
				ItemName:       item.ItemName,
				CategoryID:     item.CategoryID,
				CategoryName:   item.CategoryName,
				Direction:      group.direction,
				Quantity:       group.quantity,
				BalanceAfter:   balanceAfter,
				Date:           item.CountedAt,
				UserID:         item.UserID,
				UserName:       item.UserName,
				ProcessID:      &processID,
				ProcessName:    process.Name,
			}

			if err := tx.Create(&movement).Error; err != nil {
				return apperror.InternalServerError("Erro ao registrar movimentação no estoque", err)
			}
		}

		if err := tx.Model(&process).Updates(map[string]any{
			"status":       domain.CountingStatusFinalized,
			"finalized_at": now,
		}).Error; err != nil {
			return apperror.InternalServerError("Erro ao finalizar processo de contagem", err)
		}

		return nil
	})
}

func (r *countingRepository) ListProcessItems(processID uuid.UUID, pg *Pagination, organizationID uuid.UUID) ([]domain.CountingItem, *Pagination, error) {
	var items []domain.CountingItem

	if err := r.db.
		Where("process_id = ?", processID).
		Order("counted_at DESC, created_at DESC").
		Limit(pg.PageSize).
		Offset(pg.Offset).
		Find(&items).
		Error; err != nil {
		return nil, pg, apperror.InternalServerError("Erro ao listar itens do processo", err)
	}

	return items, pg, nil
}

func (r *countingRepository) CountProcessItems(processID uuid.UUID, organizationID uuid.UUID) (int64, error) {
	var total int64

	if err := r.db.Model(&domain.CountingItem{}).Where("process_id = ?", processID).Count(&total).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar itens do processo", err)
	}

	return total, nil
}

func (r *countingRepository) CreateProcessItem(item domain.CountingItem) error {
	if err := r.db.Create(&item).Error; err != nil {
		return apperror.InternalServerError("Erro ao adicionar item ao processo", err)
	}

	return nil
}

func (r *countingRepository) DeleteProcessItem(processID, itemID uuid.UUID, organizationID uuid.UUID) error {
	result := r.db.Where("process_id = ? AND id = ?", processID, itemID).Delete(&domain.CountingItem{})
	if result.Error != nil {
		return apperror.InternalServerError("Erro ao remover item do processo", result.Error)
	}

	if result.RowsAffected == 0 {
		return apperror.NotFound("Item do processo não encontrado", nil)
	}

	return nil
}

func (r *countingRepository) FindStockItem(id uuid.UUID, organizationID uuid.UUID) (*domain.StockItem, error) {
	var item domain.StockItem

	result := r.db.Preload("Category").First(&item, "id = ? AND organization_id = ?", id, organizationID)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Item de estoque não encontrado", result.Error)
		}

		return nil, apperror.InternalServerError("Erro ao buscar item de estoque", result.Error)
	}

	return &item, nil
}

func (r *countingRepository) EnsureStockItem(name string, categoryID *uuid.UUID, userID uuid.UUID, organizationID uuid.UUID) (*domain.StockItem, error) {
	name = strings.TrimSpace(name)

	var item domain.StockItem

	result := r.db.Preload("Category").
		Where("LOWER(name) = LOWER(?) AND organization_id = ?", name, organizationID).
		First(&item)
	if result.Error == nil {
		if item.CategoryID == nil && categoryID != nil {
			if err := r.db.
				Model(&domain.StockItem{}).
				Where("id = ?", item.ID).
				UpdateColumn("category_id", *categoryID).Error; err != nil {
				return nil, apperror.InternalServerError("Erro ao vincular categoria ao item", err)
			}

			item.CategoryID = categoryID
		}

		return &item, nil
	}

	if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, apperror.InternalServerError("Erro ao buscar item de estoque", result.Error)
	}

	item = domain.StockItem{
		Name:           name,
		CategoryID:     categoryID,
		Quantity:       0,
		CreatedBy:      userID,
		Active:         true,
		OrganizationID: organizationID,
	}

	if err := r.db.Create(&item).Error; err != nil {
		if isUniqueViolation(err) {
			return nil, apperror.BadRequest("Já existe um item de estoque com esse nome", err)
		}

		return nil, apperror.InternalServerError("Erro ao criar item de estoque", err)
	}

	if categoryID != nil {
		if err := r.db.Preload("Category").First(&item, "id = ?", item.ID).Error; err != nil {
			return nil, apperror.InternalServerError("Erro ao carregar item criado", err)
		}
	}

	return &item, nil
}

func (r *countingRepository) ListStockItemsForCounting(pg *Pagination, categoryID *uuid.UUID, search string, organizationID uuid.UUID) ([]domain.StockItem, *Pagination, error) {
	var items []domain.StockItem

	query := applyStockItemFilters(r.db.Model(&domain.StockItem{}), categoryID, search, organizationID)

	if err := query.
		Preload("Category").
		Order("name ASC").
		Limit(pg.PageSize).
		Offset(pg.Offset).
		Find(&items).
		Error; err != nil {
		return nil, pg, apperror.InternalServerError("Erro ao listar itens do estoque", err)
	}

	return items, pg, nil
}

func (r *countingRepository) CountStockItemsForCounting(categoryID *uuid.UUID, search string, organizationID uuid.UUID) (int64, error) {
	var total int64

	query := applyStockItemFilters(r.db.Model(&domain.StockItem{}), categoryID, search, organizationID)
	if err := query.Count(&total).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar itens do estoque", err)
	}

	return total, nil
}

func (r *countingRepository) ListStockItemMovements(pg *Pagination, stockItemID uuid.UUID, start, end *time.Time, organizationID uuid.UUID) ([]domain.StockMovement, *Pagination, error) {
	var movements []domain.StockMovement

	query := r.db.Model(&domain.StockMovement{}).Where("stock_item_id = ?", stockItemID)
	query = applyDateRange(query, "date", start, end)

	if err := query.
		Order("created_at DESC, date DESC").
		Limit(pg.PageSize).
		Offset(pg.Offset).
		Find(&movements).
		Error; err != nil {
		return nil, pg, apperror.InternalServerError("Erro ao listar a conta corrente do item", err)
	}

	return movements, pg, nil
}

func (r *countingRepository) CountStockItemMovements(stockItemID uuid.UUID, start, end *time.Time, organizationID uuid.UUID) (int64, error) {
	var total int64

	query := r.db.Model(&domain.StockMovement{}).Where("stock_item_id = ?", stockItemID)
	query = applyDateRange(query, "date", start, end)

	if err := query.Count(&total).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar a conta corrente do item", err)
	}

	return total, nil
}

func (r *countingRepository) CreateIndividualEntry(entry domain.IndividualEntry) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if entry.Direction == "" {
			entry.Direction = domain.MovementEntry
		}

		balanceAfter, err := applyStockDelta(tx, entry.StockItemID, entry.Direction, entry.Quantity)
		if err != nil {
			return err
		}

		if err := tx.Create(&entry).Error; err != nil {
			return apperror.InternalServerError("Erro ao registrar inserção individual", err)
		}

		movement := domain.StockMovement{
			OrganizationID: entry.OrganizationID,
			Source:         "individual",
			StockItemID:    entry.StockItemID,
			ItemName:       entry.ItemName,
			CategoryID:     entry.CategoryID,
			CategoryName:   entry.CategoryName,
			Direction:      entry.Direction,
			Quantity:       entry.Quantity,
			BalanceAfter:   balanceAfter,
			Date:           entry.EntryDate,
			UserID:         entry.UserID,
			UserName:       entry.UserName,
		}

		if err := tx.Create(&movement).Error; err != nil {
			return apperror.InternalServerError("Erro ao registrar movimentação no estoque", err)
		}

		return nil
	})
}

func (r *countingRepository) ListIndividualEntries(pg *Pagination, filters IndividualEntryFilters) ([]domain.IndividualEntry, *Pagination, error) {
	var entries []domain.IndividualEntry

	query := applyIndividualEntryFilters(r.db.Model(&domain.IndividualEntry{}), filters)

	if err := query.
		Order("entry_date DESC, created_at DESC").
		Limit(pg.PageSize).
		Offset(pg.Offset).
		Find(&entries).
		Error; err != nil {
		return nil, pg, apperror.InternalServerError("Erro ao listar inserções individuais", err)
	}

	return entries, pg, nil
}

func (r *countingRepository) CountIndividualEntries(filters IndividualEntryFilters) (int64, error) {
	var total int64

	query := applyIndividualEntryFilters(r.db.Model(&domain.IndividualEntry{}), filters)

	if err := query.Count(&total).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar inserções individuais", err)
	}

	return total, nil
}

func (r *countingRepository) SumIndividualEntries(filters IndividualEntryFilters) (int64, error) {
	var total int64

	query := applyIndividualEntryFilters(r.db.Model(&domain.IndividualEntry{}), filters)

	if err := query.Select("COALESCE(SUM(quantity), 0)").Scan(&total).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao somar as inserções individuais", err)
	}

	return total, nil
}

func (r *countingRepository) ListFinalizedItems(pg *Pagination, filters FinalizedItemFilters) ([]domain.FinalizedCountingItem, *Pagination, error) {
	var items []domain.FinalizedCountingItem

	query := applyFinalizedItemFilters(r.db.Model(&domain.FinalizedCountingItem{}), filters)

	if err := query.
		Order("finalized_at DESC, created_at DESC").
		Limit(pg.PageSize).
		Offset(pg.Offset).
		Find(&items).
		Error; err != nil {
		return nil, pg, apperror.InternalServerError("Erro ao listar itens finalizados", err)
	}

	return items, pg, nil
}

func (r *countingRepository) CountFinalizedItems(filters FinalizedItemFilters) (int64, error) {
	var total int64

	query := applyFinalizedItemFilters(r.db.Model(&domain.FinalizedCountingItem{}), filters)

	if err := query.Count(&total).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar itens finalizados", err)
	}

	return total, nil
}

func applyIndividualEntryFilters(query *gorm.DB, filters IndividualEntryFilters) *gorm.DB {
	query = query.Where("organization_id = ?", filters.OrganizationID)
	query = applyDateRange(query, "entry_date", filters.StartDate, filters.EndDate)

	if strings.TrimSpace(filters.ItemName) != "" {
		query = query.Where("LOWER(item_name) LIKE ?", "%"+strings.ToLower(strings.TrimSpace(filters.ItemName))+"%")
	}

	if filters.CategoryID != nil {
		query = query.Where("category_id = ?", *filters.CategoryID)
	}

	if filters.Direction != "" {
		query = query.Where("direction = ?", filters.Direction)
	}

	if strings.TrimSpace(filters.UserName) != "" {
		query = query.Where("LOWER(user_name) LIKE ?", "%"+strings.ToLower(strings.TrimSpace(filters.UserName))+"%")
	}

	return query
}

func applyFinalizedItemFilters(query *gorm.DB, filters FinalizedItemFilters) *gorm.DB {
	query = query.Where("organization_id = ?", filters.OrganizationID)
	query = applyDateRange(query, "finalized_at", filters.StartDate, filters.EndDate)

	if strings.TrimSpace(filters.ItemName) != "" {
		query = query.Where("LOWER(item_name) LIKE ?", "%"+strings.ToLower(strings.TrimSpace(filters.ItemName))+"%")
	}

	if filters.CategoryID != nil {
		query = query.Where("category_id = ?", *filters.CategoryID)
	}

	if filters.Direction != "" {
		query = query.Where("direction = ?", filters.Direction)
	}

	if strings.TrimSpace(filters.UserName) != "" {
		query = query.Where("LOWER(user_name) LIKE ?", "%"+strings.ToLower(strings.TrimSpace(filters.UserName))+"%")
	}

	if strings.TrimSpace(filters.ProcessName) != "" {
		query = query.Where("LOWER(process_name) LIKE ?", "%"+strings.ToLower(strings.TrimSpace(filters.ProcessName))+"%")
	}

	return query
}

func applyCountingProcessFilters(query *gorm.DB, filters CountingProcessFilters) *gorm.DB {
	query = query.Where("organization_id = ?", filters.OrganizationID)

	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	}

	return applyDateRange(query, processTimeColumn(filters.Status), filters.StartDate, filters.EndDate)
}

func applyDateRange(query *gorm.DB, column string, start, end *time.Time) *gorm.DB {
	if start != nil {
		query = query.Where(column+" >= ?", *start)
	}

	if end != nil {
		query = query.Where(column+" < ?", timeutil.EndOfDay(*end))
	}

	return query
}

func processTimeColumn(status domain.CountingStatus) string {
	switch status {
	case domain.CountingStatusFinalized:
		return "finalized_at"
	case domain.CountingStatusCancelled:
		return "cancelled_at"
	default:
		return "created_at"
	}
}

func applyStockItemFilters(query *gorm.DB, categoryID *uuid.UUID, search string, organizationID uuid.UUID) *gorm.DB {
	query = query.Where("active = ? AND organization_id = ?", true, organizationID)

	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}

	search = strings.TrimSpace(search)
	if search != "" {
		query = query.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(search)+"%")
	}

	return query
}

func applyStockDelta(tx *gorm.DB, stockItemID uuid.UUID, direction domain.MovementDirection, quantity int) (int, error) {
	var item domain.StockItem

	if err := tx.First(&item, "id = ?", stockItemID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, apperror.BadRequest("O item informado não existe mais no estoque", nil)
		}

		return 0, apperror.InternalServerError("Erro ao buscar item de estoque", err)
	}

	newBalance := item.Quantity + domain.SignedQuantity(direction, quantity)
	if newBalance < 0 {
		return 0, apperror.BadRequest(
			fmt.Sprintf("Estoque insuficiente para o item %s (disponível: %d)", item.Name, item.Quantity),
			nil,
		)
	}

	if err := tx.
		Model(&domain.StockItem{}).
		Where("id = ?", stockItemID).
		UpdateColumn("quantity", newBalance).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao atualizar o saldo do item", err)
	}

	return newBalance, nil
}
