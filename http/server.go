package http

import (
	"context"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
)

const (
	defaultPort     = "9091"
	shutdownTimeout = 5 * time.Second
	portEnvVar      = "PORT"
)

type HTTPServer struct {
	handlers *HTTPHandlers
	server   *http.Server
}

func NewHTTPServer(handlers *HTTPHandlers) *HTTPServer {
	router := mux.NewRouter()

	router.Path("/miners").Methods(http.MethodPost).HandlerFunc(handlers.HandleCreateNewMiner)
	router.Path("/miners").Methods(http.MethodGet).HandlerFunc(handlers.HandlerGetMiners)
	router.Path("/miners/salaries").Methods(http.MethodGet).HandlerFunc(handlers.HandleGetMinersSalaries)

	router.Path("/equipment").Methods(http.MethodPost).HandlerFunc(handlers.HandleBuyEquipment)
	router.Path("/equipment").Methods(http.MethodGet).HandlerFunc(handlers.HandleCheckEquipment)
	router.Path("/equipment/prices").Methods(http.MethodGet).HandlerFunc(handlers.HandleGetEquipmentPrices)

	router.Path("/company").Methods(http.MethodGet).HandlerFunc(handlers.HandleGetCompanyStatistics)
	router.Path("/company/complete").Methods(http.MethodPost).HandlerFunc(handlers.HandleCompleteGame)

	port := os.Getenv(portEnvVar)
	if port == "" {
		port = defaultPort
	}

	s := &HTTPServer{
		handlers: handlers,
		server: &http.Server{
			Addr:    ":" + port,
			Handler: router,
		},
	}

	handlers.SetCloseServerFunc(s.gracefulClose)

	return s
}

func (s *HTTPServer) Run() error {
	err := s.server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return err
}

// Shutdown gracefully stops the server, waiting for active connections to finish.
func (s *HTTPServer) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func (s *HTTPServer) gracefulClose() error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	return s.Shutdown(ctx)
}
