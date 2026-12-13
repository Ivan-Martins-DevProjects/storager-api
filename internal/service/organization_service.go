package service

import (
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
)

type OrganizationService interface {
	Get(organizationID uuid.UUID) (*OrganizationResponse, error)
	Update(organizationID uuid.UUID, input dto.UpdateOrganizationRequest) error
	Delete(organizationID uuid.UUID, userID uuid.UUID, input dto.DeleteOrganizationRequest) error
}

type organizationService struct {
	orgRepo  repository.OrganizationRepository
	userRepo repository.UserRepository
}

func NewOrganizationService(
	orgRepo repository.OrganizationRepository,
	userRepo repository.UserRepository,
) OrganizationService {
	return &organizationService{
		orgRepo:  orgRepo,
		userRepo: userRepo,
	}
}

type OrganizationResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Document  string    `json:"document"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (s *organizationService) Get(organizationID uuid.UUID) (*OrganizationResponse, error) {
	organization, err := s.orgRepo.FindByID(organizationID)
	if err != nil {
		return nil, err
	}

	return &OrganizationResponse{
		ID:        organization.ID,
		Name:      organization.Name,
		Email:     organization.Email,
		Document:  organization.Document,
		Phone:     organization.Phone,
		Address:   organization.Address,
		Active:    organization.Active,
		CreatedAt: organization.CreatedAt,
		UpdatedAt: organization.UpdatedAt,
	}, nil
}

func (s *organizationService) Update(organizationID uuid.UUID, input dto.UpdateOrganizationRequest) error {
	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := validate.Struct(input); err != nil {
		return apperror.BadRequest("Confira os dados informados da empresa", err)
	}

	organization, err := s.orgRepo.FindByID(organizationID)
	if err != nil {
		return err
	}

	organization.Name = strings.TrimSpace(input.Name)
	organization.Email = strings.ToLower(strings.TrimSpace(input.Email))
	organization.Document = strings.TrimSpace(input.Document)
	organization.Phone = strings.TrimSpace(input.Phone)
	organization.Address = strings.TrimSpace(input.Address)

	return s.orgRepo.Update(*organization)
}

func (s *organizationService) Delete(
	organizationID uuid.UUID,
	userID uuid.UUID,
	input dto.DeleteOrganizationRequest,
) error {
	organization, err := s.orgRepo.FindByID(organizationID)
	if err != nil {
		return err
	}

	if strings.TrimSpace(input.ConfirmationName) != organization.Name {
		return apperror.BadRequest(
			"Digite exatamente o nome da empresa para confirmar a exclusão",
			nil,
		)
	}

	user, err := s.userRepo.FindByID(userID, organizationID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return apperror.BadRequest("Senha incorreta", nil)
	}

	return s.orgRepo.Delete(organizationID)
}
