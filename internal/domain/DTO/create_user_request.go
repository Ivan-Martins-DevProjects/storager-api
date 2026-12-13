package dto

type CreateUserRequest struct {
	Name     string `json:"name" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type RegisterOrganizationRequest struct {
	OrganizationName string `json:"organization_name" binding:"required,min=2,max=120" validate:"required,min=2,max=120"`
	OwnerName        string `json:"owner_name" binding:"required,min=3,max=50" validate:"required,min=3,max=50"`
	Email            string `json:"email" binding:"required,email" validate:"required,email"`
	Password         string `json:"password" binding:"required,min=8" validate:"required,min=8"`
}

type RegisterOrganizationResponse struct {
	Email   string `json:"email"`
	Message string `json:"message"`
}
