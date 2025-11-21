package webServer

import (
	"encoding/json"
	"net/http"

	"github.com/kardianos/service"
)

type program struct {
	logger service.Logger
}

func (s *Server) ActuatorRouter() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", s.handleHealth)

	return mux
}

type HealthResponse struct {
	Service string `json:"service"`
	//Version string `json:"version"`
	//Status  string `json:"status"`
}

func (s *Server) handleHealth(rw http.ResponseWriter, req *http.Request) {
	rw.Header().Set("Content-Type", "application/json")
	json.NewEncoder(rw).Encode(HealthResponse{Service: "FiSync"})
}
