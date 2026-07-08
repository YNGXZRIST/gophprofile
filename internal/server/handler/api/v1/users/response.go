package users

import (
	"time"

	"gophprofile/internal/domain"
)

type avatarResponse struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	URL       string    `json:"url"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type errorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

func toResponse(a *domain.Avatar) avatarResponse {
	return avatarResponse{
		ID:        a.ID,
		UserID:    a.UserID,
		URL:       "/api/v1/avatars/" + a.ID,
		Status:    statusLabel(a.ProcessingStatus),
		CreatedAt: a.CreatedAt,
	}
}

func statusLabel(processingStatus string) string {
	switch processingStatus {
	case domain.StatusReady, domain.StatusSuccess:
		return domain.StatusReady
	case domain.StatusFailed:
		return domain.StatusFailed
	default:
		return domain.StatusProcessing
	}
}
