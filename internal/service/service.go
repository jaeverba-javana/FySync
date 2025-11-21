package service

import (
	"context"
	"fizync/internal/webServer"

	"github.com/kardianos/service"
)

type AzureSyncService struct {
	Logger    service.Logger
	ctx       context.Context
	ctxCancel context.CancelFunc
	webServer *webServer.Server
}

func NewAzureSyncService() *AzureSyncService {
	ctx, cancel := context.WithCancel(context.Background())
	return &AzureSyncService{
		ctx:       ctx,
		ctxCancel: cancel,
	}
}

func (this *AzureSyncService) Start(svc service.Service) error {
	this.Logger.Info("Starting Azure Sync Service...")

	// Start the web server
	this.webServer = webServer.NewServer(this.Logger, 8000)
	go func() {
		if err := this.webServer.Start(); err != nil {
			this.Logger.Error(err)
		}
	}()

	return nil
}

func (this *AzureSyncService) Stop(svc service.Service) error {
	this.Logger.Info("Stopping Azure Sync Service...")
	this.ctxCancel()

	if this.webServer != nil {
		this.webServer.Shutdown(context.Background())
	}

	return nil
}
