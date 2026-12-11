package main

import (
	"context"

	"http-sender/internal/config"
	"http-sender/internal/engine"
	"http-sender/internal/model"
	"http-sender/internal/service"
	"http-sender/internal/storage"
)

// App is the Wails-bound application. Its exported methods form the desktop
// binding surface; each delegates to the shared service layer so desktop and
// web modes behave identically.
type App struct {
	ctx   context.Context
	svc   *service.Service
	store *storage.Storage
}

// NewApp initializes storage and the shared service with the desktop network
// policy (private/loopback addresses are allowed for a local user).
func NewApp() (*App, error) {
	cfg, err := config.DesktopConfig()
	if err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	store, err := storage.Open(cfg.DBPath)
	if err != nil {
		return nil, err
	}
	eng := engine.New(engine.Options{AllowPrivate: cfg.AllowPrivateNetwork})
	return &App{
		svc:   service.New(eng, store),
		store: store,
	}, nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(ctx context.Context) {
	if a.store != nil {
		a.store.Close()
	}
}

// Send executes a request and always returns a displayable response.
func (a *App) Send(cfg model.RequestConfig) model.Response {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return *a.svc.Send(ctx, cfg)
}

func (a *App) ListRequests() ([]model.Request, error) {
	return a.svc.ListRequests()
}

func (a *App) GetRequest(id int64) (model.Request, error) {
	return a.svc.GetRequest(id)
}

func (a *App) CreateRequest(r model.Request) (model.Request, error) {
	return a.svc.CreateRequest(r)
}

func (a *App) UpdateRequest(r model.Request) error {
	return a.svc.UpdateRequest(r)
}

func (a *App) DeleteRequest(id int64) error {
	return a.svc.DeleteRequest(id)
}

func (a *App) GetSettings() (map[string]string, error) {
	return a.svc.GetSettings()
}

func (a *App) SetSettings(values map[string]string) error {
	return a.svc.SetSettings(values)
}

func (a *App) GetVariables() (map[string]string, error) {
	return a.svc.GetVariables()
}

func (a *App) SetVariables(values map[string]string) error {
	return a.svc.SetVariables(values)
}

func (a *App) SetVariable(key, value string) error {
	return a.svc.SetVariable(key, value)
}

func (a *App) ListFolders() ([]model.Folder, error) {
	return a.svc.ListFolders()
}

func (a *App) CreateFolder(name string, parentID int64) (model.Folder, error) {
	return a.svc.CreateFolder(name, parentID)
}

func (a *App) UpdateFolder(f model.Folder) error {
	return a.svc.UpdateFolder(f)
}

func (a *App) DeleteFolder(id int64) error {
	return a.svc.DeleteFolder(id)
}

func (a *App) ListHistory() ([]model.HistoryEntry, error) {
	return a.svc.ListHistory()
}

func (a *App) Export() (model.ExportData, error) {
	return a.svc.Export()
}

func (a *App) Import(data model.ExportData, replace bool) error {
	return a.svc.Import(data, replace)
}
