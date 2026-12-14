package service

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
)

type UserAdminService interface {
	List(pageQuery, pageSizeQuery, search string, organizationID uuid.UUID) (*ListUsersResponse, error)
	Permissions(organizationID uuid.UUID) (*PermissionsResponse, error)
	Create(input dto.CreateUserAdminRequest, organizationID uuid.UUID) error
	Update(idString string, input dto.UpdateUserAdminRequest, organizationID uuid.UUID) error
	Delete(idString, currentUserID string, organizationID uuid.UUID) error
	ResetTutorials(idString string, organizationID uuid.UUID) error

	ListGroups(organizationID uuid.UUID) (*ListRoleGroupsResponse, error)
	CreateGroup(input dto.CreateRoleGroupRequest, organizationID uuid.UUID) error
	UpdateGroup(idString string, input dto.UpdateRoleGroupRequest, organizationID uuid.UUID) error
	DeleteGroup(idString string, organizationID uuid.UUID) error
}

type userAdminService struct {
	userRepo     repository.UserRepository
	roleRepo     repository.RoleRepository
	groupRepo    repository.RoleGroupRepository
	tutorialRepo repository.TutorialRepository
}

func NewUserAdminService(
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	groupRepo repository.RoleGroupRepository,
	tutorialRepo repository.TutorialRepository,
) UserAdminService {
	return &userAdminService{
		userRepo:     userRepo,
		roleRepo:     roleRepo,
		groupRepo:    groupRepo,
		tutorialRepo: tutorialRepo,
	}
}

type RoleSummary struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
}

type GroupSummary struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
}

type UserAdminResponse struct {
	ID        uuid.UUID      `json:"id"`
	Name      string         `json:"name"`
	Email     string         `json:"email"`
	Active    bool           `json:"active"`
	RoleIDs   []uuid.UUID    `json:"role_ids"`
	Roles     []RoleSummary  `json:"roles"`
	GroupIDs  []uuid.UUID    `json:"group_ids"`
	Groups    []GroupSummary `json:"groups"`
	CreatedAt time.Time      `json:"created_at"`
}

type ListUsersResponse struct {
	Items []UserAdminResponse    `json:"items"`
	Pages *repository.Pagination `json:"pagination"`
}

type RoleGroupResponse struct {
	ID          uuid.UUID     `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Active      bool          `json:"active"`
	RoleIDs     []uuid.UUID   `json:"role_ids"`
	Roles       []RoleSummary `json:"roles"`
}

type ListRoleGroupsResponse struct {
	Items []RoleGroupResponse `json:"items"`
}

type PermissionsResponse struct {
	Roles  []RoleSummary       `json:"roles"`
	Groups []RoleGroupResponse `json:"groups"`
}

func (s *userAdminService) List(pageQuery, pageSizeQuery, search string, organizationID uuid.UUID) (*ListUsersResponse, error) {
	page, pageSize, err := parsePagination(pageQuery, pageSizeQuery)
	if err != nil {
		return nil, err
	}

	total, err := s.userRepo.Count(strings.TrimSpace(search), organizationID)
	if err != nil {
		return nil, err
	}

	pg, err := repository.NewPagination(page, pageSize, total)
	if err != nil {
		return nil, err
	}

	users, pages, err := s.userRepo.List(pg, strings.TrimSpace(search), organizationID)
	if err != nil {
		return nil, err
	}

	items := make([]UserAdminResponse, 0, len(users))
	for _, user := range users {
		response, err := s.buildUserResponse(user, organizationID)
		if err != nil {
			return nil, err
		}

		items = append(items, *response)
	}

	return &ListUsersResponse{
		Items: items,
		Pages: pages,
	}, nil
}

func (s *userAdminService) Permissions(organizationID uuid.UUID) (*PermissionsResponse, error) {
	roles, err := s.roleRepo.FindAllRolesWithDetails()
	if err != nil {
		return nil, err
	}

	groups, err := s.ListGroups(organizationID)
	if err != nil {
		return nil, err
	}

	roleSummaries := make([]RoleSummary, 0, len(roles))
	for _, role := range roles {
		roleSummaries = append(roleSummaries, RoleSummary{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
		})
	}

	return &PermissionsResponse{
		Roles:  roleSummaries,
		Groups: groups.Items,
	}, nil
}

func (s *userAdminService) Create(input dto.CreateUserAdminRequest, organizationID uuid.UUID) error {
	name, err := validateUserName(input.Name)
	if err != nil {
		return err
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" {
		return apperror.BadRequest("O email é obrigatório", nil)
	}

	passwordHash, err := hashUserPassword(input.Password)
	if err != nil {
		return err
	}

	active := true
	if input.Active != nil {
		active = *input.Active
	}

	user := domain.User{
		ID:             uuid.New(),
		OrganizationID: organizationID,
		Name:           name,
		Email:          email,
		Password:       passwordHash,
		Active:         active,
		EmailVerified:  true,
	}

	if _, err := s.userRepo.CreateUser(user); err != nil {
		return err
	}

	if err := s.roleRepo.DeleteUserRoles(user.ID); err != nil {
		return err
	}

	if err := s.roleRepo.AssignRoles(user.ID, input.RoleIDs); err != nil {
		return err
	}

	if err := s.groupRepo.ReplaceGroupsForUser(user.ID, input.GroupIDs, organizationID); err != nil {
		return err
	}

	return nil
}

func (s *userAdminService) Update(idString string, input dto.UpdateUserAdminRequest, organizationID uuid.UUID) error {
	id, err := uuid.Parse(idString)
	if err != nil {
		return apperror.BadRequest("ID do usuário inválido", err)
	}

	user, err := s.userRepo.FindByID(id, organizationID)
	if err != nil {
		return err
	}

	name, err := validateUserName(input.Name)
	if err != nil {
		return err
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" {
		return apperror.BadRequest("O email é obrigatório", nil)
	}

	user.Name = name
	user.Email = email

	if input.Active != nil {
		user.Active = *input.Active
	}

	if strings.TrimSpace(input.Password) != "" {
		passwordHash, err := hashUserPassword(input.Password)
		if err != nil {
			return err
		}

		user.Password = passwordHash
	}

	if err := s.userRepo.Update(*user); err != nil {
		return err
	}

	if err := s.roleRepo.DeleteUserRoles(user.ID); err != nil {
		return err
	}

	if err := s.roleRepo.AssignRoles(user.ID, input.RoleIDs); err != nil {
		return err
	}

	if err := s.groupRepo.ReplaceGroupsForUser(user.ID, input.GroupIDs, organizationID); err != nil {
		return err
	}

	return nil
}

func (s *userAdminService) Delete(idString, currentUserID string, organizationID uuid.UUID) error {
	id, err := uuid.Parse(idString)
	if err != nil {
		return apperror.BadRequest("ID do usuário inválido", err)
	}

	if id.String() == currentUserID {
		return apperror.BadRequest("Você não pode excluir o próprio usuário", nil)
	}

	return s.userRepo.Delete(id, organizationID)
}

func (s *userAdminService) ResetTutorials(idString string, organizationID uuid.UUID) error {
	id, err := uuid.Parse(idString)
	if err != nil {
		return apperror.BadRequest("ID do usuário inválido", err)
	}

	if _, err := s.userRepo.FindByID(id, organizationID); err != nil {
		return err
	}

	return s.tutorialRepo.ResetForUser(id)
}

func (s *userAdminService) ListGroups(organizationID uuid.UUID) (*ListRoleGroupsResponse, error) {
	groups, err := s.groupRepo.ListAll(organizationID)
	if err != nil {
		return nil, err
	}

	items := make([]RoleGroupResponse, 0, len(groups))
	for _, group := range groups {
		response, err := s.buildGroupResponse(group, organizationID)
		if err != nil {
			return nil, err
		}

		items = append(items, *response)
	}

	return &ListRoleGroupsResponse{Items: items}, nil
}

func (s *userAdminService) CreateGroup(input dto.CreateRoleGroupRequest, organizationID uuid.UUID) error {
	name, description, err := validateGroupInput(input.Name, input.Description)
	if err != nil {
		return err
	}

	active := true
	if input.Active != nil {
		active = *input.Active
	}

	group := domain.RoleGroup{
		ID:             uuid.New(),
		OrganizationID: organizationID,
		Name:           name,
		Description:    description,
		Active:         active,
	}

	if err := s.groupRepo.Create(group); err != nil {
		return err
	}

	return s.groupRepo.ReplaceRoles(group.ID, input.RoleIDs, organizationID)
}

func (s *userAdminService) UpdateGroup(idString string, input dto.UpdateRoleGroupRequest, organizationID uuid.UUID) error {
	id, err := uuid.Parse(idString)
	if err != nil {
		return apperror.BadRequest("ID do grupo inválido", err)
	}

	group, err := s.groupRepo.FindByID(id, organizationID)
	if err != nil {
		return err
	}

	name, description, err := validateGroupInput(input.Name, input.Description)
	if err != nil {
		return err
	}

	group.Name = name
	group.Description = description

	if input.Active != nil {
		group.Active = *input.Active
	}

	if err := s.groupRepo.Update(*group); err != nil {
		return err
	}

	return s.groupRepo.ReplaceRoles(group.ID, input.RoleIDs, organizationID)
}

func (s *userAdminService) DeleteGroup(idString string, organizationID uuid.UUID) error {
	id, err := uuid.Parse(idString)
	if err != nil {
		return apperror.BadRequest("ID do grupo inválido", err)
	}

	return s.groupRepo.Delete(id, organizationID)
}

func (s *userAdminService) buildUserResponse(user domain.User, organizationID uuid.UUID) (*UserAdminResponse, error) {
	directRoleIDs := uniqueIDs(s.roleRepo.FindAllRolesFromUser(user.ID))
	effectiveRoleIDs := uniqueIDs(append(
		append([]uuid.UUID{}, directRoleIDs...),
		s.roleRepo.FindAllRolesFromGroups(user.ID, organizationID)...,
	))

	roleDetails, err := s.roleRepo.FindRolesByIDs(effectiveRoleIDs)
	if err != nil {
		return nil, err
	}

	groups, err := s.groupRepo.FindGroupsForUser(user.ID, organizationID)
	if err != nil {
		return nil, err
	}

	roles := make([]RoleSummary, 0, len(roleDetails))
	for _, role := range roleDetails {
		roles = append(roles, RoleSummary{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
		})
	}

	groupSummaries := make([]GroupSummary, 0, len(groups))
	groupIDs := make([]uuid.UUID, 0, len(groups))
	for _, group := range groups {
		groupIDs = append(groupIDs, group.ID)
		groupSummaries = append(groupSummaries, GroupSummary{
			ID:          group.ID,
			Name:        group.Name,
			Description: group.Description,
		})
	}

	return &UserAdminResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Active:    user.Active,
		RoleIDs:   directRoleIDs,
		Roles:     roles,
		GroupIDs:  groupIDs,
		Groups:    groupSummaries,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *userAdminService) buildGroupResponse(group domain.RoleGroup, organizationID uuid.UUID) (*RoleGroupResponse, error) {
	roleIDs, err := s.groupRepo.FindRoleIDs(group.ID, organizationID)
	if err != nil {
		return nil, err
	}

	roleDetails, err := s.roleRepo.FindRolesByIDs(roleIDs)
	if err != nil {
		return nil, err
	}

	roles := make([]RoleSummary, 0, len(roleDetails))
	for _, role := range roleDetails {
		roles = append(roles, RoleSummary{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
		})
	}

	return &RoleGroupResponse{
		ID:          group.ID,
		Name:        group.Name,
		Description: group.Description,
		Active:      group.Active,
		RoleIDs:     roleIDs,
		Roles:       roles,
	}, nil
}

func validateUserName(name string) (string, error) {
	name = strings.TrimSpace(name)

	if utf8.RuneCountInString(name) < 3 {
		return "", apperror.BadRequest("O nome deve possuir ao menos 3 caracteres", nil)
	}

	if utf8.RuneCountInString(name) > 50 {
		return "", apperror.BadRequest("O nome deve possuir no máximo 50 caracteres", nil)
	}

	return name, nil
}

func validateGroupInput(name, description string) (string, string, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)

	if utf8.RuneCountInString(name) < 3 {
		return "", "", apperror.BadRequest("O nome do grupo deve possuir ao menos 3 caracteres", nil)
	}

	if utf8.RuneCountInString(name) > 80 {
		return "", "", apperror.BadRequest("O nome do grupo deve possuir no máximo 80 caracteres", nil)
	}

	if utf8.RuneCountInString(description) > 500 {
		return "", "", apperror.BadRequest("A descrição deve possuir no máximo 500 caracteres", nil)
	}

	return name, description, nil
}

func hashUserPassword(password string) (string, error) {
	if utf8.RuneCountInString(password) < 8 {
		return "", apperror.BadRequest("A senha deve possuir ao menos 8 caracteres", nil)
	}

	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		return "", apperror.InternalServerError("Erro ao gerar hash de senha", err)
	}

	return string(bytes), nil
}

func uniqueIDs(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(ids))
	result := make([]uuid.UUID, 0, len(ids))

	for _, id := range ids {
		if _, exists := seen[id]; exists {
			continue
		}

		seen[id] = struct{}{}
		result = append(result, id)
	}

	return result
}
