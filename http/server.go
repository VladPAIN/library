package http

import (
	"errors"
	"net/http"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	httpHandlers *HTTPHandlers
}

func NewHTTPServer(httpHandlers *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		httpHandlers: httpHandlers,
	}
}

func (s *HTTPServer) StartServer() error {
	router := mux.NewRouter()

	router.Path("/lib").Methods("POST").HandlerFunc(s.httpHandlers.HandleAddBook)

	router.Path("/lib/{name}").Methods("GET").HandlerFunc(s.httpHandlers.HandleGetBook)
	router.Path("/lib").Methods("GET").Queries("read", "false").HandlerFunc(s.httpHandlers.HandleGetAllUnreadBooks)
	router.Path("/lib").Methods("GET").Queries("author", "{author}").HandlerFunc(s.httpHandlers.HandleGetAllAuthorBooks)
	router.Path("/lib").Methods("GET").HandlerFunc(s.httpHandlers.HandleGetAllBooks)

	router.Path("/lib/{name}").Methods("PATCH").HandlerFunc(s.httpHandlers.HandleReadBook)
	router.Path("/lib/{name}").Methods("DELETE").HandlerFunc(s.httpHandlers.HandleDeleteBook)

	if err := http.ListenAndServe(":9091", router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	}

	return nil

}
