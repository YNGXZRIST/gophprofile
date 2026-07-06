package avatars

import "net/http"

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if len(userID) == 0 {

	}
}
