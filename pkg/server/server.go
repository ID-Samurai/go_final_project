package server

import (
	"go_final_project/pkg/api"
	"net/http"
)

func Start(port string) error {
	webDir := "./web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	api.Init()

	return http.ListenAndServe(":"+port, nil)
}
