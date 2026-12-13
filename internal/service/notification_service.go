package service

import (
	"log"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/email"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
)

// CountingNotifier é chamado pelo módulo de contagem após eventos de estoque.
type CountingNotifier interface {
	NotifyProcessFinalized(process domain.CountingProcess, finalizedBy uuid.UUID)
	NotifyIndividualEntry(entry domain.IndividualEntry)
}

type NotificationService struct {
	preferences repository.NotificationPreferenceRepository
	users       repository.UserRepository
	orgs        repository.OrganizationRepository
	messages    repository.MessageRepository
	sender      EmailSender
}

func NewNotificationService(
	preferences repository.NotificationPreferenceRepository,
	users repository.UserRepository,
	orgs repository.OrganizationRepository,
	messages repository.MessageRepository,
	sender EmailSender,
) *NotificationService {
	return &NotificationService{
		preferences: preferences,
		users:       users,
		orgs:        orgs,
		messages:    messages,
		sender:      sender,
	}
}

type ListNotificationUsersResponse struct {
	Items []dto.NotificationUser `json:"items"`
	Pages *repository.Pagination `json:"pagination"`
}

func (s *NotificationService) GetSettings(organizationID uuid.UUID) (*dto.NotificationSettingsResponse, error) {
	preferences, err := s.preferences.ListByOrganization(organizationID)
	if err != nil {
		return nil, err
	}

	users, err := s.users.ListAllActive(organizationID)
	if err != nil {
		return nil, err
	}

	usersByID := make(map[uuid.UUID]dto.NotificationUser, len(users))
	for _, user := range users {
		usersByID[user.ID] = dto.NotificationUser{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		}
	}

	userIDsByType := make(map[domain.NotificationType][]uuid.UUID)
	usersByType := make(map[domain.NotificationType][]dto.NotificationUser)

	for _, preference := range preferences {
		user, active := usersByID[preference.UserID]
		if !active {
			continue
		}

		userIDsByType[preference.Type] = append(userIDsByType[preference.Type], user.ID)
		usersByType[preference.Type] = append(usersByType[preference.Type], user)
	}

	types := make([]dto.NotificationTypeSettings, 0, len(domain.NotificationTypes()))
	for _, notificationType := range domain.NotificationTypes() {
		userIDs := userIDsByType[notificationType]
		if userIDs == nil {
			userIDs = []uuid.UUID{}
		}

		typeUsers := usersByType[notificationType]
		if typeUsers == nil {
			typeUsers = []dto.NotificationUser{}
		}

		types = append(types, dto.NotificationTypeSettings{
			Type:    string(notificationType),
			Label:   notificationType.Label(),
			UserIDs: userIDs,
			Users:   typeUsers,
		})
	}

	return &dto.NotificationSettingsResponse{Types: types}, nil
}

func (s *NotificationService) ListUsers(
	pageQuery, pageSizeQuery, search string,
	organizationID uuid.UUID,
) (*ListNotificationUsersResponse, error) {
	page, pageSize, err := parsePagination(pageQuery, pageSizeQuery)
	if err != nil {
		return nil, err
	}

	search = strings.TrimSpace(search)
	total, err := s.users.CountActive(search, organizationID)
	if err != nil {
		return nil, err
	}

	pagination, err := repository.NewPagination(page, pageSize, total)
	if err != nil {
		return nil, err
	}

	users, pagination, err := s.users.ListActive(pagination, search, organizationID)
	if err != nil {
		return nil, err
	}

	items := make([]dto.NotificationUser, 0, len(users))
	for _, user := range users {
		items = append(items, dto.NotificationUser{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		})
	}

	return &ListNotificationUsersResponse{
		Items: items,
		Pages: pagination,
	}, nil
}

func (s *NotificationService) UpdateSettings(
	organizationID uuid.UUID,
	request dto.UpdateNotificationSettingsRequest,
) error {
	users, err := s.users.ListAllActive(organizationID)
	if err != nil {
		return err
	}

	validUsers := make(map[uuid.UUID]struct{}, len(users))
	for _, user := range users {
		validUsers[user.ID] = struct{}{}
	}

	preferences := make([]domain.NotificationPreference, 0)
	seenTypes := make(map[domain.NotificationType]struct{})

	for _, input := range request.Preferences {
		notificationType := domain.NotificationType(strings.TrimSpace(input.Type))
		if !notificationType.IsValid() {
			return apperror.BadRequest("Tipo de notificação inválido", nil)
		}

		if _, exists := seenTypes[notificationType]; exists {
			return apperror.BadRequest("Tipo de notificação duplicado", nil)
		}
		seenTypes[notificationType] = struct{}{}

		seenUsers := make(map[uuid.UUID]struct{})
		for _, userID := range input.UserIDs {
			if _, exists := seenUsers[userID]; exists {
				continue
			}
			seenUsers[userID] = struct{}{}

			if _, exists := validUsers[userID]; !exists {
				return apperror.BadRequest("Um dos usuários selecionados não está ativo na organização", nil)
			}

			preferences = append(preferences, domain.NotificationPreference{
				ID:             uuid.New(),
				OrganizationID: organizationID,
				UserID:         userID,
				Type:           notificationType,
			})
		}
	}

	return s.preferences.ReplaceForOrganization(organizationID, preferences)
}

func (s *NotificationService) NotifyProcessFinalized(
	process domain.CountingProcess,
	finalizedBy uuid.UUID,
) {
	type itemGroup struct {
		name     string
		category string
		quantity int
	}

	entryGroups := make(map[string]*itemGroup)
	exitGroups := make(map[string]*itemGroup)

	for _, item := range process.Items {
		direction := item.Direction
		if direction == "" {
			direction = domain.MovementEntry
		}

		groups := entryGroups
		if direction == domain.MovementExit {
			groups = exitGroups
		}

		key := item.StockItemID.String()
		if key == uuid.Nil.String() {
			key = item.ItemName + "|" + item.CategoryName
		}

		group, exists := groups[key]
		if !exists {
			group = &itemGroup{
				name:     item.ItemName,
				category: item.CategoryName,
			}
			groups[key] = group
		}

		group.quantity += item.Quantity
	}

	buildItems := func(groups map[string]*itemGroup) ([]email.NotificationItem, int) {
		items := make([]email.NotificationItem, 0, len(groups))
		total := 0

		for _, group := range groups {
			items = append(items, email.NotificationItem{
				Name:     group.name,
				Category: group.category,
				Quantity: group.quantity,
			})
			total += group.quantity
		}

		sort.Slice(items, func(i, j int) bool {
			return items[i].Name < items[j].Name
		})

		return items, total
	}

	entryItems, entryQuantity := buildItems(entryGroups)
	exitItems, exitQuantity := buildItems(exitGroups)

	organizationName := s.organizationName(process.OrganizationID)
	actorName := s.userName(finalizedBy, process.OrganizationID)

	if entryQuantity > 0 {
		s.notify(domain.NotificationProcessEntry, process.OrganizationID, email.NotificationDetails{
			OrganizationName: organizationName,
			ActorName:        actorName,
			ProcessName:      process.Name,
			Direction:        domain.MovementEntry,
			Quantity:         entryQuantity,
			ItemsCount:       len(entryItems),
			Items:            entryItems,
			OccurredAt:       time.Now(),
			ProcessFinalized: true,
		})
	}

	if exitQuantity > 0 {
		s.notify(domain.NotificationProcessExit, process.OrganizationID, email.NotificationDetails{
			OrganizationName: organizationName,
			ActorName:        actorName,
			ProcessName:      process.Name,
			Direction:        domain.MovementExit,
			Quantity:         exitQuantity,
			ItemsCount:       len(exitItems),
			Items:            exitItems,
			OccurredAt:       time.Now(),
			ProcessFinalized: true,
		})
	}
}

func (s *NotificationService) NotifyIndividualEntry(entry domain.IndividualEntry) {
	notificationType := domain.NotificationItemEntry
	if entry.Direction == domain.MovementExit {
		notificationType = domain.NotificationItemExit
	}

	actorName := entry.UserName
	if strings.TrimSpace(actorName) == "" {
		actorName = s.userName(entry.UserID, entry.OrganizationID)
	}

	s.notify(notificationType, entry.OrganizationID, email.NotificationDetails{
		OrganizationName: s.organizationName(entry.OrganizationID),
		ActorName:        actorName,
		ItemName:         entry.ItemName,
		CategoryName:     entry.CategoryName,
		Direction:        entry.Direction,
		Quantity:         entry.Quantity,
		OccurredAt:       entry.EntryDate,
	})
}

func (s *NotificationService) notify(
	notificationType domain.NotificationType,
	organizationID uuid.UUID,
	details email.NotificationDetails,
) {
	userIDs, err := s.preferences.ListUserIDsByType(organizationID, notificationType)
	if err != nil {
		log.Printf("[NOTIFICAÇÕES] falha ao buscar destinatários de %s: %v", notificationType, err)
		return
	}

	if len(userIDs) == 0 {
		return
	}

	users, err := s.users.ListAllActive(organizationID)
	if err != nil {
		log.Printf("[NOTIFICAÇÕES] falha ao carregar usuários de %s: %v", notificationType, err)
		return
	}

	usersByID := make(map[uuid.UUID]domain.User, len(users))
	for _, user := range users {
		usersByID[user.ID] = user
	}

	for _, userID := range userIDs {
		user, exists := usersByID[userID]
		if !exists || strings.TrimSpace(user.Email) == "" {
			continue
		}

		message := email.NewNotificationMessage(notificationType, user.Email, user.Name, details)
		message.UserID = &userID
		organizationIDCopy := organizationID
		message.OrganizationID = &organizationIDCopy

		if err := deliverMessage(s.messages, s.sender, message); err != nil {
			log.Printf("[NOTIFICAÇÕES] falha ao registrar mensagem para %s: %v", user.Email, err)
		}
	}
}

func (s *NotificationService) organizationName(organizationID uuid.UUID) string {
	organization, err := s.orgs.FindByID(organizationID)
	if err != nil || organization == nil {
		return ""
	}

	return organization.Name
}

func (s *NotificationService) userName(userID, organizationID uuid.UUID) string {
	user, err := s.users.FindByID(userID, organizationID)
	if err != nil || user == nil {
		return ""
	}

	return user.Name
}
