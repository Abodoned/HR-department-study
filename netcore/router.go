package netcore

import (
	"net/http"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	HTTPHandlers *HTTPHandlers
}

func NewHTTPServer(HTTPHandlers *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		HTTPHandlers: HTTPHandlers,
	}
}

func (s *HTTPServer) StartServer() error {
	router := mux.NewRouter()
	router.Path("/employees").Methods("POST").HandlerFunc(s.HTTPHandlers.HandlerNewEmploye)
	router.Path("/employees").Methods("GET").HandlerFunc(s.HTTPHandlers.HandlerShowAllEmploye)
	router.Path("/employees").Methods("DELETE").Queries("ID", "{id}").HandlerFunc(s.HTTPHandlers.HandlerDeleteEmploye)
	return http.ListenAndServe(":9091", router)
}
