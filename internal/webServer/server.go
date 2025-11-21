package webServer

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/kardianos/service"
)

type Server struct {
	logger service.Logger
	port   int
	server *http.Server
}

func NewServer(logger service.Logger, port int) *Server {
	return &Server{
		logger: logger,
		port:   port,
	}
}

func isExpressUp(logger service.Logger) bool {
	if isPortListening("localhost", "8001") {
		client := &http.Client{Timeout: 10 * time.Second}

		//return true

		if resp, err := client.Get("http://localhost:8001/health"); err == nil {
			//defer resp.Body.Close()

			logger.Info("Checking health of Express...")
			logger.Infof("Response status: %d", resp.StatusCode)

			var health HealthResponse
			if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
				logger.Error("Decoding health response failed.")
				return false
			}

			if health.Service == "FiSync" {
				return true
			} else {
				logger.Warning("Express is not running FiSync.")
				return false
			}
		}

		logger.Info("Port is occupied with another service.")
		return false
	}

	logger.Info("Port is not listening.")
	return false
}

func (server *Server) Start() error {
	mux := http.NewServeMux()

	server.logger.Info("Setting up server routes...")

	server.logger.Info("Setting up actuator routes...")
	mux.Handle("/actuator/",
		http.StripPrefix("/actuator", server.ActuatorRouter()))

	/*mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			w.Write([]byte("No Api"))
			return
		} else {
			w.Write([]byte("Api"))
			return
		}
	})*/

	server.server = &http.Server{
		Addr:         fmt.Sprintf(":%d", server.port),
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	//if server.logger != nil {
	server.logger.Info("Starting web server...")
	//}

	go func() {
		server.server.ListenAndServe()
	}()

	server.logger.Info("Setting up ux server routes...")
	if isExpressUp(server.logger) {
		expressURL, _ := url.Parse("http://localhost:8001")
		expressProxy := httputil.NewSingleHostReverseProxy(expressURL)

		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasPrefix(r.URL.Path, "/api") {
				expressProxy.ServeHTTP(w, r)
			} else {
				http.NotFound(w, r)
			}
		})
	} else {
		// serving static files
		ex, _ := os.Executable()

		server.logger.Infof("Executable path: %s", ex)

		staticPath := strings.Replace(ex, "main.exe", "web/dist", 1)

		server.logger.Infof("Static path: %s", staticPath)

		server.logger.Info("Serving static Files")
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			//check if file exists
			if _, err := os.Stat(staticPath + r.URL.Path); err == nil {
				http.FileServer(http.Dir(staticPath)).ServeHTTP(w, r)
				return
			}

			//servin default index.html
			http.ServeFile(w, r, staticPath+"/index.html")
		})
	}

	return nil
}

func (server *Server) Shutdown(ctx context.Context) error {
	return server.server.Shutdown(ctx)
}

func isPortListening(host string, port string) bool {
	timeout := 3 * time.Second
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), timeout)
	if err != nil {
		return false
	}
	defer conn.Close()
	return true
}
