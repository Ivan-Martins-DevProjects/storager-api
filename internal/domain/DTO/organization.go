package dto

type UpdateOrganizationRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=120" validate:"required,min=2,max=120"`
	Email    string `json:"email" binding:"required,email" validate:"required,email"`
	Document string `json:"document" binding:"max=40" validate:"max=40"`
	Phone    string `json:"phone" binding:"max=40" validate:"max=40"`
	Address  string `json:"address" binding:"max=255" validate:"max=255"`
}

type DeleteOrganizationRequest struct {
	Password         string `json:"password" binding:"required" validate:"required"`
	ConfirmationName string `json:"confirmation_name" binding:"required" validate:"required"`
}
