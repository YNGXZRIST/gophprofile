package users

import (
	"gophprofile/internal/server/handler/httpx"
	"net/http"

	"go.opentelemetry.io/otel/codes"
)

// Avatars handles GET /api/v1/users/{userID}/avatars. It returns every avatar
// of the user as a JSON array, which is empty when the user has none.
// Responds 200 on success and 500 on failure.
func (h *Handler) Avatars(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Avatars")
	defer span.End()
	userID := r.PathValue("userID")
	avatars, err := h.svc.ListUserAvatars(ctx, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "internal server error")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	items := make([]avatarResponse, 0, len(avatars))
	for i := range avatars {
		items = append(items, toResponse(&avatars[i]))
	}
	httpx.WriteJSON(w, http.StatusOK, items)
}
