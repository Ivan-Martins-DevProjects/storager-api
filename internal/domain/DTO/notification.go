package dto

import "github.com/google/uuid"

type NotificationUser struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Email string    `json:"email"`
}

type NotificationTypeSettings struct {
	Type    string             `json:"type"`
	Label   string             `json:"label"`
	UserIDs []uuid.UUID        `json:"user_ids"`
	Users   []NotificationUser `json:"users"`
}

type NotificationSettingsResponse struct {
	Types []NotificationTypeSettings `json:"types"`
}

type NotificationPreferenceInput struct {
	Type    string      `json:"type" binding:"required"`
	UserIDs []uuid.UUID `json:"user_ids"`
}

type UpdateNotificationSettingsRequest struct {
	Preferences []NotificationPreferenceInput `json:"preferences" binding:"dive"`
}
