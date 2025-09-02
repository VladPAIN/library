package main

import (
	"fmt"
	"restapi/http"
	"restapi/lib"
)

func main() {
	myLib := lib.NewLib()
	handlers := http.NewHTTPHandlers(myLib)
	server := http.NewHTTPServer(handlers)

	if err := server.StartServer(); err != nil {
		fmt.Println("failed to start http server:", err)
	}
}
