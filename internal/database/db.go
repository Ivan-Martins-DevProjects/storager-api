package database

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"sort"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
)

func ConnectDB() (*gorm.DB, error) {
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "data.db"
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatal("Erro ao abrir banco de dados SQLite: ", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// A migração abaixo renomeia/recria tabelas e depende de uma única conexão
	// para que o PRAGMA foreign_keys valha em todas as operações.
	sqlDB.SetMaxOpenConns(1)
	db.Exec("PRAGMA foreign_keys = OFF")

	baseTables := []any{
		&domain.Organization{},
		&domain.Roles{},
		&domain.UserRole{},
		&domain.User{},
		&domain.RoleGroupRole{},
		&domain.UserRoleGroup{},
	}

	// Usuários que já existiam antes da verificação de e-mail continuam
	// podendo entrar; apenas contas novas precisam confirmar o e-mail.
	needsEmailVerifiedBackfill := db.Migrator().HasTable(&domain.User{}) &&
		!db.Migrator().HasColumn(&domain.User{}, "email_verified")

	for _, item := range baseTables {
		if err := db.AutoMigrate(item); err != nil {
			typeName := reflect.TypeOf(item).Name()
			log.Fatalf("Falha ao migrar tabela %s: %v", typeName, err)
		}
	}

	if needsEmailVerifiedBackfill {
		if err := db.Exec("UPDATE users SET email_verified = 1").Error; err != nil {
			log.Fatalf("Falha ao marcar usuários existentes como verificados: %v", err)
		}
	}

	defaultOrganization, err := ensureDefaultOrganization(db)
	if err != nil {
		log.Fatalf("Falha ao garantir organização padrão: %v", err)
	}

	if err := migrateLegacyTenantTables(db, defaultOrganization.ID); err != nil {
		log.Fatalf("Falha ao migrar tabelas para multi-tenant: %v", err)
	}

	tables := []any{
		&domain.User{},
		&domain.PasswordResetToken{},
		&domain.EmailVerificationToken{},
		&domain.Message{},
		&domain.NotificationPreference{},
		&domain.Category{},
		&domain.StockItem{},
		&domain.Roles{},
		&domain.UserRole{},
		&domain.RoleGroup{},
		&domain.RoleGroupRole{},
		&domain.UserRoleGroup{},
		&domain.StockProduct{},
		&domain.CountingProcess{},
		&domain.CountingItem{},
		&domain.FinalizedCountingItem{},
		&domain.IndividualEntry{},
		&domain.StockMovement{},
		&domain.Tutorial{},
	}

	for _, item := range tables {
		if err := db.AutoMigrate(item); err != nil {
			typeName := reflect.TypeOf(item).Name()
			log.Fatalf("Falha ao migrar tabela %s: %v", typeName, err)
		}
	}

	if err := ensureTenantUniqueIndexes(db); err != nil {
		log.Fatalf("Falha ao ajustar índices multi-tenant: %v", err)
	}

	if err := assignMissingOrganization(db, defaultOrganization.ID); err != nil {
		log.Fatalf("Falha ao vincular registros à organização padrão: %v", err)
	}

	db.Exec("PRAGMA foreign_keys = ON")

	if err := backfillStockMovements(db, defaultOrganization.ID); err != nil {
		log.Fatalf("Falha ao reconstruir a conta corrente do estoque: %v", err)
	}

	if err := backfillTutorials(db); err != nil {
		log.Fatalf("Falha ao migrar o progresso dos tutoriais: %v", err)
	}

	return db, nil
}

func ensureDefaultOrganization(db *gorm.DB) (*domain.Organization, error) {
	var organization domain.Organization

	result := db.Order("created_at ASC").First(&organization)
	if result.Error == nil {
		return &organization, nil
	}

	organization = domain.Organization{
		ID:     uuid.New(),
		Name:   "Organização padrão",
		Email:  "default@local",
		Active: true,
	}

	if err := db.Create(&organization).Error; err != nil {
		return nil, err
	}

	return &organization, nil
}

func migrateLegacyTenantTables(db *gorm.DB, defaultOrganizationID uuid.UUID) error {
	rebuilds := []struct {
		model     any
		table     string
		copyTo    string
		selectSQL string
	}{
		{
			model:     &domain.Category{},
			table:     "categories",
			copyTo:    "id, organization_id, name, description, active, created_by, created_at, updated_at",
			selectSQL: "id, ?, name, description, active, created_by, created_at, updated_at",
		},
		{
			model:     &domain.StockItem{},
			table:     "stock_items",
			copyTo:    "id, organization_id, name, description, category_id, quantity, created_by, active, created_at, updated_at",
			selectSQL: "id, ?, name, description, category_id, quantity, created_by, active, created_at, updated_at",
		},
		{
			model:     &domain.StockProduct{},
			table:     "stock_products",
			copyTo:    "id, organization_id, name, stock_item_id, last_count, created_by, created_at, updated_at",
			selectSQL: "id, ?, name, stock_item_id, last_count, created_by, created_at, updated_at",
		},
		{
			model:     &domain.RoleGroup{},
			table:     "role_groups",
			copyTo:    "id, organization_id, name, description, active, created_at, updated_at",
			selectSQL: "id, ?, name, description, active, created_at, updated_at",
		},
	}

	for _, rebuild := range rebuilds {
		if err := rebuildTenantTable(db, rebuild.model, rebuild.table, rebuild.copyTo, rebuild.selectSQL, defaultOrganizationID); err != nil {
			return err
		}
	}

	return nil
}

func rebuildTenantTable(
	db *gorm.DB,
	model any,
	table string,
	copyTo string,
	selectSQL string,
	organizationID uuid.UUID,
) error {
	if !db.Migrator().HasTable(table) {
		return nil
	}

	if db.Migrator().HasColumn(model, "organization_id") {
		return nil
	}

	legacyTable := table + "_legacy"

	if db.Migrator().HasTable(legacyTable) {
		if err := db.Migrator().DropTable(legacyTable); err != nil {
			return err
		}
	}

	if err := db.Migrator().RenameTable(table, legacyTable); err != nil {
		return err
	}

	if err := db.AutoMigrate(model); err != nil {
		return err
	}

	statement := fmt.Sprintf(
		"INSERT INTO %s (%s) SELECT %s FROM %s",
		table,
		copyTo,
		selectSQL,
		legacyTable,
	)

	if err := db.Exec(statement, organizationID.String()).Error; err != nil {
		return err
	}

	return db.Migrator().DropTable(legacyTable)
}

func ensureTenantUniqueIndexes(db *gorm.DB) error {
	indexes := []struct {
		name  string
		table string
	}{
		{name: "idx_categories_org_name", table: "categories"},
		{name: "idx_stock_items_org_name", table: "stock_items"},
		{name: "idx_stock_products_org_name", table: "stock_products"},
		{name: "idx_role_groups_org_name", table: "role_groups"},
	}

	for _, item := range indexes {
		if !db.Migrator().HasTable(item.table) {
			continue
		}

		if err := db.Exec("DROP INDEX IF EXISTS " + item.name).Error; err != nil {
			return err
		}

		statement := fmt.Sprintf(
			"CREATE UNIQUE INDEX IF NOT EXISTS %s ON %s (organization_id, name)",
			item.name,
			item.table,
		)

		if err := db.Exec(statement).Error; err != nil {
			return err
		}
	}

	return nil
}

func assignMissingOrganization(db *gorm.DB, organizationID uuid.UUID) error {
	tables := []string{
		"users",
		"categories",
		"stock_items",
		"stock_products",
		"role_groups",
		"counting_processes",
		"counting_items",
		"finalized_counting_items",
		"individual_entries",
		"stock_movements",
	}

	for _, table := range tables {
		if !db.Migrator().HasTable(table) {
			continue
		}

		statement := fmt.Sprintf(
			"UPDATE %s SET organization_id = ? WHERE organization_id IS NULL OR organization_id = ''",
			table,
		)

		if err := db.Exec(statement, organizationID.String()).Error; err != nil {
			return err
		}
	}

	return nil
}

// backfillTutorials garante uma linha por tutorial para cada usuário. Quem já
// tinha tutorial_completed=true na versão anterior entra com todos concluídos.
func backfillTutorials(db *gorm.DB) error {
	if !db.Migrator().HasTable(&domain.User{}) ||
		!db.Migrator().HasTable(&domain.Tutorial{}) ||
		!db.Migrator().HasColumn(&domain.User{}, "tutorial_completed") {
		return nil
	}

	var users []domain.User
	if err := db.
		Select("id", "tutorial_completed").
		Find(&users).Error; err != nil {
		return err
	}

	for _, user := range users {
		var existing int64
		if err := db.
			Model(&domain.Tutorial{}).
			Where("user_id = ?", user.ID).
			Count(&existing).Error; err != nil {
			return err
		}

		status := domain.TutorialStatusPending
		if existing == 0 && user.TutorialCompleted {
			status = domain.TutorialStatusCompleted
		}

		for _, definition := range domain.TutorialCatalog {
			tutorial := domain.Tutorial{
				ID:          definition.ID,
				UserID:      user.ID,
				Description: definition.Description,
				Status:      status,
			}

			if err := db.
				Clauses(clause.OnConflict{DoNothing: true}).
				Create(&tutorial).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

// backfillStockMovements reconstrói a conta corrente para bancos que já possuíam
// inserções individuais e/ou processos finalizados antes da criação da tabela
// stock_movements. Roda apenas uma vez, quando a conta corrente está vazia.
func backfillStockMovements(db *gorm.DB, organizationID uuid.UUID) error {
	var existing int64
	if err := db.Model(&domain.StockMovement{}).Count(&existing).Error; err != nil {
		return err
	}

	if existing > 0 {
		return nil
	}

	var entries []domain.IndividualEntry
	if err := db.Order("entry_date ASC, created_at ASC").Find(&entries).Error; err != nil {
		return err
	}

	var finalized []domain.FinalizedCountingItem
	if err := db.Order("counted_at ASC, created_at ASC").Find(&finalized).Error; err != nil {
		return err
	}

	if len(entries) == 0 && len(finalized) == 0 {
		return nil
	}

	type pendingMovement struct {
		movement  domain.StockMovement
		createdAt time.Time
	}

	pending := make([]pendingMovement, 0, len(entries)+len(finalized))

	for _, entry := range entries {
		pending = append(pending, pendingMovement{
			createdAt: entry.CreatedAt,
			movement: domain.StockMovement{
				OrganizationID: entry.OrganizationID,
				Source:         "individual",
				StockItemID:    entry.StockItemID,
				ItemName:       entry.ItemName,
				CategoryID:     entry.CategoryID,
				CategoryName:   entry.CategoryName,
				Direction:      entry.Direction,
				Quantity:       entry.Quantity,
				Date:           entry.EntryDate,
				UserID:         entry.UserID,
				UserName:       entry.UserName,
			},
		})
	}

	for _, item := range finalized {
		processID := item.ProcessID

		pending = append(pending, pendingMovement{
			createdAt: item.CreatedAt,
			movement: domain.StockMovement{
				OrganizationID: item.OrganizationID,
				Source:         "process",
				StockItemID:    item.StockItemID,
				ItemName:       item.ItemName,
				CategoryID:     item.CategoryID,
				CategoryName:   item.CategoryName,
				Direction:      item.Direction,
				Quantity:       item.Quantity,
				Date:           item.CountedAt,
				UserID:         item.UserID,
				UserName:       item.UserName,
				ProcessID:      &processID,
				ProcessName:    item.ProcessName,
			},
		})
	}

	sort.SliceStable(pending, func(i, j int) bool {
		if pending[i].createdAt.Equal(pending[j].createdAt) {
			return pending[i].movement.Date.Before(pending[j].movement.Date)
		}

		return pending[i].createdAt.Before(pending[j].createdAt)
	})

	var stockItems []domain.StockItem
	if err := db.Find(&stockItems).Error; err != nil {
		return err
	}

	currentBalance := make(map[uuid.UUID]int, len(stockItems))
	netMovement := make(map[uuid.UUID]int, len(stockItems))
	organizationByItem := make(map[uuid.UUID]uuid.UUID, len(stockItems))

	for _, item := range stockItems {
		currentBalance[item.ID] = item.Quantity
		organizationByItem[item.ID] = item.OrganizationID
	}

	for _, item := range pending {
		netMovement[item.movement.StockItemID] += domain.SignedQuantity(
			item.movement.Direction,
			item.movement.Quantity,
		)
	}

	runningBalance := make(map[uuid.UUID]int, len(stockItems))
	for _, item := range stockItems {
		runningBalance[item.ID] = currentBalance[item.ID] - netMovement[item.ID]
	}

	return db.Transaction(func(tx *gorm.DB) error {
		for _, item := range pending {
			movement := item.movement
			if movement.OrganizationID == uuid.Nil {
				movement.OrganizationID = organizationByItem[movement.StockItemID]
			}
			if movement.OrganizationID == uuid.Nil {
				movement.OrganizationID = organizationID
			}

			runningBalance[movement.StockItemID] += domain.SignedQuantity(
				movement.Direction,
				movement.Quantity,
			)
			movement.BalanceAfter = runningBalance[movement.StockItemID]
			movement.CreatedAt = item.createdAt

			if err := tx.Create(&movement).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
