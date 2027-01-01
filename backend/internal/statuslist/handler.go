package statuslist

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
)

// Serve answers a request for the {list} of its path with the Status List Token
// get returns, or 404 when get fails with unknown. service names the caller in the log.
func Serve(w http.ResponseWriter, r *http.Request, service string, get func(ctx context.Context, list int64) (string, error), unknown error) {
	list, err := strconv.ParseInt(r.PathValue("list"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	token, err := get(r.Context(), list)
	if errors.Is(err, unknown) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), service+": status list", slog.Int64("list", list), slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", ContentType)
	if _, err := w.Write([]byte(token)); err != nil {
		slog.ErrorContext(r.Context(), service+": write status list", slog.Any("error", err))
	}
}
