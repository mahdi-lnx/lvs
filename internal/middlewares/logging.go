// package middlewares provides http middlewares
package middlewares

import (
	"log/slog"
	"net/http"
)

func NewRequestLogger(logger slog.Logger) func(http.Handler) http.Handler {
	//TODO: finish this function

	return nil
}
