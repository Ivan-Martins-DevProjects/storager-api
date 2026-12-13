package service

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
)

type DashboardService interface {
	Get(organizationID uuid.UUID) (*DashboardResponse, error)
}

type dashboardService struct {
	repo repository.DashboardRepository
}

func NewDashboardService(repo repository.DashboardRepository) DashboardService {
	return &dashboardService{repo: repo}
}

type DashboardMovement struct {
	ID          uuid.UUID                `json:"id"`
	ItemName    string                   `json:"item_name"`
	Source      string                   `json:"source"`
	Direction   domain.MovementDirection `json:"direction"`
	Quantity    int                      `json:"quantity"`
	Date        time.Time                `json:"date"`
	UserName    string                   `json:"user_name"`
	ProcessName string                   `json:"process_name,omitempty"`
}

type DashboardMonthly struct {
	Label   string `json:"label"`
	Entries int64  `json:"entries"`
	Exits   int64  `json:"exits"`
}

type DashboardPie struct {
	Entries int64 `json:"entries"`
	Exits   int64 `json:"exits"`
}

type DashboardResponse struct {
	TotalItems         int64               `json:"total_items"`
	TotalUnits         int64               `json:"total_units"`
	TotalCategories    int64               `json:"total_categories"`
	OutOfStock         int64               `json:"out_of_stock"`
	ActiveProcesses    int64               `json:"active_processes"`
	FinalizedProcesses int64               `json:"finalized_processes"`
	RecentMovements    []DashboardMovement `json:"recent_movements"`
	MonthlyData        []DashboardMonthly  `json:"monthly_data"`
	PieData            DashboardPie        `json:"pie_data"`
}

var monthLabels = []string{
	"jan", "fev", "mar", "abr", "mai", "jun",
	"jul", "ago", "set", "out", "nov", "dez",
}

func (s *dashboardService) Get(organizationID uuid.UUID) (*DashboardResponse, error) {
	totalItems, err := s.repo.CountActiveStockItems(organizationID)
	if err != nil {
		return nil, err
	}

	totalUnits, err := s.repo.SumStockQuantity(organizationID)
	if err != nil {
		return nil, err
	}

	totalCategories, err := s.repo.CountCategories(organizationID)
	if err != nil {
		return nil, err
	}

	outOfStock, err := s.repo.CountOutOfStockItems(organizationID)
	if err != nil {
		return nil, err
	}

	activeProcesses, err := s.repo.CountProcesses(domain.CountingStatusActive, organizationID)
	if err != nil {
		return nil, err
	}

	finalizedProcesses, err := s.repo.CountProcesses(domain.CountingStatusFinalized, organizationID)
	if err != nil {
		return nil, err
	}

	recent, err := s.repo.ListRecentMovements(8, organizationID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	firstOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	since := firstOfMonth.AddDate(0, -5, 0)

	movements, err := s.repo.ListMovementsSince(since, organizationID)
	if err != nil {
		return nil, err
	}

	monthly := make([]DashboardMonthly, 0, 6)
	indexByMonth := make(map[string]int, 6)
	entries, exits := int64(0), int64(0)

	for i := 0; i < 6; i++ {
		month := since.AddDate(0, i, 0)
		label := fmt.Sprintf("%s/%02d", monthLabels[int(month.Month())-1], month.Year()%100)
		indexByMonth[month.Format("2006-01")] = len(monthly)
		monthly = append(monthly, DashboardMonthly{Label: label})
	}

	for _, movement := range movements {
		key := movement.Date.Format("2006-01")
		index, exists := indexByMonth[key]
		if !exists {
			continue
		}

		if movement.Direction == domain.MovementExit {
			monthly[index].Exits += int64(movement.Quantity)
			exits += int64(movement.Quantity)
			continue
		}

		monthly[index].Entries += int64(movement.Quantity)
		entries += int64(movement.Quantity)
	}

	recentMovements := make([]DashboardMovement, 0, len(recent))
	for _, movement := range recent {
		recentMovements = append(recentMovements, DashboardMovement{
			ID:          movement.ID,
			ItemName:    movement.ItemName,
			Source:      movement.Source,
			Direction:   movement.Direction,
			Quantity:    movement.Quantity,
			Date:        movement.Date,
			UserName:    movement.UserName,
			ProcessName: movement.ProcessName,
		})
	}

	return &DashboardResponse{
		TotalItems:         totalItems,
		TotalUnits:         totalUnits,
		TotalCategories:    totalCategories,
		OutOfStock:         outOfStock,
		ActiveProcesses:    activeProcesses,
		FinalizedProcesses: finalizedProcesses,
		RecentMovements:    recentMovements,
		MonthlyData:        monthly,
		PieData: DashboardPie{
			Entries: entries,
			Exits:   exits,
		},
	}, nil
}
