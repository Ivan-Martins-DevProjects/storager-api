package seeds

import (
	"gorm.io/gorm"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
)

func Run(db *gorm.DB) error {
	seeders := []func(*gorm.DB) error{
		RolesSeed,
	}

	for _, seed := range seeders {
		if err := seed(db); err != nil {
			return err
		}
	}

	var organizations []domain.Organization
	if err := db.Find(&organizations).Error; err != nil {
		return err
	}

	roleGroupRepository := repository.NewRoleGroupRepository(db)
	for _, organization := range organizations {
		if err := roleGroupRepository.EnsureDefaults(organization.ID); err != nil {
			return err
		}
	}

	return nil
}
