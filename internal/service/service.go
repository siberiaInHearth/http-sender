package service

import (
	"context"
	"strings"

	"http-sender/internal/engine"
	"http-sender/internal/model"
	"http-sender/internal/script"
	"http-sender/internal/storage"
)

// maxSendAttempts caps the number of times a request may be sent per call,
// including retries requested by a post-response script. It prevents a script
// from looping forever.
const maxSendAttempts = 3

// Service is the shared business logic used by both the web (HTTP API) and
// desktop (Wails bindings) modes. It keeps a single HTTP engine and a single
// storage handle so the two modes never diverge in behavior.
type Service struct {
	engine *engine.Engine
	store  *storage.Storage
	runner *script.Runner
}

// New builds a Service from the given engine and storage.
func New(eng *engine.Engine, store *storage.Storage) *Service {
	return &Service{
		engine: eng,
		store:  store,
		runner: script.New(script.Options{Send: eng.Send}),
	}
}

// Send executes a request. Transport-level failures (DNS, connection,
// timeout, cancellation) are returned as a Response with Error set so the
// frontend always has something to display, while a nil error indicates the
// operation was dispatched successfully.
func (s *Service) Send(ctx context.Context, cfg model.RequestConfig) *model.Response {
	vars, err := s.store.GetVariables()
	if err != nil {
		vars = nil
	}
	preScripts, postScripts := s.collectScripts(cfg)
	hasScripts := len(preScripts) > 0 || len(postScripts) > 0

	var last *model.Response
	for attempt := 0; attempt < maxSendAttempts; attempt++ {
		runCfg := cloneRequestConfig(cfg)

		for _, src := range preScripts {
			if serr := s.runner.RunPre(ctx, src, &runCfg, vars); serr != nil {
				s.persistScriptVars(vars)
				return &model.Response{Error: "pre-request script failed: " + serr.Error()}
			}
		}

		resolved := engine.Substitute(runCfg, vars)
		resp, serr := s.engine.Send(ctx, resolved)
		s.recordHistory(resolved, resp, serr)
		if serr != nil {
			if hasScripts {
				s.persistScriptVars(vars)
			}
			return &model.Response{Error: serr.Error()}
		}
		last = resp

		if len(postScripts) == 0 {
			if hasScripts {
				s.persistScriptVars(vars)
			}
			return resp
		}

		retry := false
		var scriptErr error
		for _, src := range postScripts {
			if perr := s.runner.RunPost(ctx, src, resp, vars, &retry); perr != nil {
				scriptErr = perr
				break
			}
		}
		s.persistScriptVars(vars)
		if scriptErr != nil {
			resp.ScriptError = "post-response script failed: " + scriptErr.Error()
			return resp
		}
		if !retry {
			return resp
		}
	}
	if hasScripts {
		s.persistScriptVars(vars)
	}
	return last
}

// collectScripts resolves the ordered list of pre-request and post-response
// scripts for a request. Pre-request scripts run collection (top) → request;
// post-response scripts run request → collection (top). Collection scripts are
// inherited from every folder on the path from the request's folder up to the
// root collection.
func (s *Service) collectScripts(cfg model.RequestConfig) (pre []string, post []string) {
	chain, _ := s.store.GetFolderChain(cfg.FolderID)

	for _, f := range chain {
		if strings.TrimSpace(f.PreRequestScript) != "" {
			pre = append(pre, f.PreRequestScript)
		}
	}
	if strings.TrimSpace(cfg.PreRequestScript) != "" {
		pre = append(pre, cfg.PreRequestScript)
	}

	if strings.TrimSpace(cfg.PostResponseScript) != "" {
		post = append(post, cfg.PostResponseScript)
	}
	for i := len(chain) - 1; i >= 0; i-- {
		if strings.TrimSpace(chain[i].PostResponseScript) != "" {
			post = append(post, chain[i].PostResponseScript)
		}
	}
	return pre, post
}

// cloneRequestConfig returns a copy of cfg whose slices are independent, so a
// pre-request script can mutate the copy without touching the caller's data.
func cloneRequestConfig(cfg model.RequestConfig) model.RequestConfig {
	cfg.Params = append([]model.QueryParam(nil), cfg.Params...)
	cfg.Headers = append([]model.Header(nil), cfg.Headers...)
	cfg.Body.Form = append([]model.FormField(nil), cfg.Body.Form...)
	return cfg
}

// persistScriptVars writes variables back to storage after a script ran. A
// full replace captures additions, updates and deletions atomically.
func (s *Service) persistScriptVars(vars map[string]string) {
	if vars != nil {
		_ = s.store.SetVariables(vars)
	}
}

// SetVariable upserts a single environment variable.
func (s *Service) SetVariable(key, value string) error {
	return s.store.SetVariable(key, value)
}

// recordHistory stores a best-effort entry for every send attempt, including
// failed ones (which carry an empty status).
func (s *Service) recordHistory(cfg model.RequestConfig, resp *model.Response, err error) {
	fullURL, uerr := engine.ResolveURL(cfg)
	if uerr != nil {
		fullURL = cfg.URL
	}
	entry := model.HistoryEntry{Method: cfg.Method, URL: fullURL}
	if resp != nil {
		entry.Status = resp.Status
		entry.StatusCode = resp.StatusCode
		entry.DurationMS = resp.DurationMS
	}
	_ = s.store.AddHistory(entry)
}

func (s *Service) ListRequests() ([]model.Request, error) {
	return s.store.ListRequests()
}

func (s *Service) GetRequest(id int64) (model.Request, error) {
	return s.store.GetRequest(id)
}

func (s *Service) CreateRequest(r model.Request) (model.Request, error) {
	return s.store.CreateRequest(r)
}

func (s *Service) UpdateRequest(r model.Request) error {
	return s.store.UpdateRequest(r)
}

func (s *Service) DeleteRequest(id int64) error {
	return s.store.DeleteRequest(id)
}

func (s *Service) GetSettings() (map[string]string, error) {
	return s.store.GetSettings()
}

func (s *Service) SetSettings(values map[string]string) error {
	return s.store.SetSettings(values)
}

func (s *Service) GetVariables() (map[string]string, error) {
	return s.store.GetVariables()
}

func (s *Service) SetVariables(values map[string]string) error {
	return s.store.SetVariables(values)
}

func (s *Service) ListFolders() ([]model.Folder, error) {
	return s.store.ListFolders()
}

func (s *Service) CreateFolder(name string, parentID int64) (model.Folder, error) {
	return s.store.CreateFolder(name, parentID)
}

func (s *Service) UpdateFolder(f model.Folder) error {
	return s.store.UpdateFolder(f)
}

func (s *Service) DeleteFolder(id int64) error {
	return s.store.DeleteFolder(id)
}

func (s *Service) ListHistory() ([]model.HistoryEntry, error) {
	return s.store.ListHistory()
}
