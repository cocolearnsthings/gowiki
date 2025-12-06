package api

import (
	"fmt"
	"net/http"
)

type ServrConfig struct {
	Port    int
	Address string
}

type ApiServer struct {
}

func (apiServer *ApiServer) StartServing(config ServrConfig) {
	s := http.Server{
		Addr:    fmt.Sprintf("%s:%d", config.Address, config.Port),
		Handler: apiServer.Routes(),
	}
	s.ListenAndServe()
}

func (apiServer *ApiServer) Routes() *http.ServeMux {
	r := http.NewServeMux()
	// todo: consider upgrading to better multiplexer like gorilla/mux
	r.HandleFunc("/upload", apiServer.uploadHandler)

	return r
}
