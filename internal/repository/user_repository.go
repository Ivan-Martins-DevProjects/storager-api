package repository

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type UserRepository interface {
	FindByEmail(email string) (*domain.User, error)
	FindByID(id uuid.UUID, organizationID uuid.UUID) (*domain.User, error)
	ListAllActive(organizationID uuid.UUID) ([]domain.User, error)
	ListActive(pg *Pagination, search string, organizationID uuid.UUID) ([]domain.User, *Pagination, error)
	CountActive(search string, organizationID uuid.UUID) (int64, error)
	List(pg *Pagination, search string, organizationID uuid.UUID) ([]domain.User, *Pagination, error)
	Count(search string, organizationID uuid.UUID) (int64, error)
	CreateUser(user domain.User) (string, error)
	Update(user domain.User) error
	Delete(id uuid.UUID, organizationID uuid.UUID) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) FindByEmail(email string) (*domain.User, error) {
	var user domain.User

	result := r.db.Where("email = ?", email).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.Unauthorized("Credenciais inválidas", nil)
		}

		return nil, apperror.InternalServerError("Erro ao localizar usuário no banco de dados", result.Error)
	}

	return &user, nil
}

func (r *userRepository) FindByID(id uuid.UUID, organizationID uuid.UUID) (*domain.User, error) {
	var user domain.User

	result := r.db.First(&user, "id = ? AND organization_id = ?", id, organizationID)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Usuário não encontrado", result.Error)
		}

		return nil, apperror.InternalServerError("Erro ao localizar usuário no banco de dados", result.Error)
	}

	return &user, nil
}

func (r *userRepository) ListAllActive(organizationID uuid.UUID) ([]domain.User, error) {
	var users []domain.User

	if err := r.db.
		Where("organization_id = ? AND active = ?", organizationID, true).
		Order("name ASC").
		Find(&users).Error; err != nil {
		return nil, apperror.InternalServerError("Erro ao listar usuários", err)
	}

	return users, nil
}

func (r *userRepository) ListActive(pg *Pagination, search string, organizationID uuid.UUID) ([]domain.User, *Pagination, error) {
	var users []domain.User

	query := r.db.Model(&domain.User{}).
		Where("organization_id = ? AND active = ?", organizationID, true)
	query = applyUserSearch(query, search)

	if err := query.
		Order("name ASC").
		Limit(pg.PageSize).
		Offset(pg.Offset).
		Find(&users).
		Error; err != nil {
		return nil, pg, apperror.InternalServerError("Erro ao listar usuários", err)
	}

	return users, pg, nil
}

func (r *userRepository) CountActive(search string, organizationID uuid.UUID) (int64, error) {
	var total int64

	query := r.db.Model(&domain.User{}).
		Where("organization_id = ? AND active = ?", organizationID, true)
	query = applyUserSearch(query, search)

	if err := query.Count(&total).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar usuários", err)
	}

	return total, nil
}

func (r *userRepository) List(pg *Pagination, search string, organizationID uuid.UUID) ([]domain.User, *Pagination, error) {
	var users []domain.User

	query := r.db.Model(&domain.User{}).Where("organization_id = ?", organizationID)
	query = applyUserSearch(query, search)

	if err := query.
		Order("name ASC").
		Limit(pg.PageSize).
		Offset(pg.Offset).
		Find(&users).
		Error; err != nil {
		return nil, pg, apperror.InternalServerError("Erro ao listar usuários", err)
	}

	return users, pg, nil
}

func (r *userRepository) Count(search string, organizationID uuid.UUID) (int64, error) {
	var total int64

	query := r.db.Model(&domain.User{}).Where("organization_id = ?", organizationID)
	query = applyUserSearch(query, search)

	if err := query.Count(&total).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar usuários", err)
	}

	return total, nil
}

func (r *userRepository) Update(user domain.User) error {
	result := r.db.
		Model(&domain.User{}).
		Where("id = ? AND organization_id = ?", user.ID, user.OrganizationID).
		Updates(map[string]any{
			"name":               user.Name,
			"email":              user.Email,
			"password":           user.Password,
			"active":             user.Active,
			"email_verified":     user.EmailVerified,
			"tutorial_completed": user.TutorialCompleted,
		})
	if result.Error != nil {
		if isUniqueViolation(result.Error) {
			return apperror.BadRequest("Email já está cadastrado", result.Error)
		}

		return apperror.InternalServerError("Erro ao atualizar usuário", result.Error)
	}

	if result.RowsAffected == 0 {
		return apperror.NotFound("Usuário não encontrado", nil)
	}

	return nil
}

func (r *userRepository) Delete(id uuid.UUID, organizationID uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", id).Delete(&domain.UserRole{}).Error; err != nil {
			return apperror.InternalServerError("Erro ao remover roles do usuário", err)
		}

		if err := tx.Where("user_id = ?", id).Delete(&domain.UserRoleGroup{}).Error; err != nil {
			return apperror.InternalServerError("Erro ao remover grupos do usuário", err)
		}

		result := tx.Delete(&domain.User{}, "id = ? AND organization_id = ?", id, organizationID)
		if result.Error != nil {
			return apperror.InternalServerError("Erro ao excluir usuário", result.Error)
		}

		if result.RowsAffected == 0 {
			return apperror.NotFound("Usuário não encontrado", nil)
		}

		return nil
	})
}

func applyUserSearch(query *gorm.DB, search string) *gorm.DB {
	search = strings.TrimSpace(search)
	if search == "" {
		return query
	}

	term := "%" + strings.ToLower(search) + "%"

	return query.Where("LOWER(name) LIKE ? OR LOWER(email) LIKE ?", term, term)
}

func (r *userRepository) CreateUser(user domain.User) (string, error) {
	if user.Name == "" {
		return "", apperror.BadRequest("Nome inválido", nil)
	}

	result := r.db.Create(&user)
	if result.Error != nil {
		errMsg := result.Error.Error()

		if strings.Contains(errMsg, "UNIQUE constraint failed") {
			if strings.Contains(errMsg, "users.email") || strings.Contains(errMsg, "email") {
				return "", apperror.BadRequest("Email já está cadastrado", result.Error)
			}

			return "", apperror.BadRequest("Violação de chave única", result.Error)
		}

		return "", apperror.InternalServerError("Erro ao criar usuário", result.Error)
	}

	return user.ID.String(), nil
}

func (r *userRepository) DeleteUser(ID uint) error {
	var user domain.User

	result := r.db.First(&user, ID)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return apperror.BadRequest("Usuário não encontrado", result.Error)
		}

		return apperror.InternalServerError("Erro ao localizar usuário", result.Error)
	}

	delResult := r.db.Delete(&user)
	if delResult.Error != nil {
		return apperror.InternalServerError("Erro ao deletar usuário", delResult.Error)
	}

	return nil
}
