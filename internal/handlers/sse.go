package handlers

import (
	"net/http"
)

func NewSSEHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//TODO: finish this function
	})
}
