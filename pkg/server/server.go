package server

import (
	"fmt"
	"go_final_project/pkg/api"
	"net/http"
)

func Start(port string) error {
	webDir := "./web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	api.Init()

	fmt.Printf("Сервер запущен на порту %s\n", port)
	fmt.Printf("Доступен по адресу: http://localhost:%s\n", port)

	return http.ListenAndServe(":"+port, nil)
}
