package dto

type UserResponse struct {
	ID                string             `json:"id"`
	Name              string             `json:"name"`
	Email             string             `json:"email"`
	OrganizationID    string             `json:"organization_id"`
	OrganizationName  string             `json:"organization_name"`
	TutorialCompleted bool               `json:"tutorial_completed"`
	Tutorials         []TutorialResponse `json:"tutorials"`
	Roles             []string           `json:"roles"`
}

type TutorialResponse struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
}
