package service

import (
	"http-sender/internal/model"
)

// Export assembles the full collection tree (folders and their requests) plus
// the environment variables into a portable config structure.
func (s *Service) Export() (model.ExportData, error) {
	folders, err := s.store.ListFolders()
	if err != nil {
		return model.ExportData{}, err
	}
	requests, err := s.store.ListRequests()
	if err != nil {
		return model.ExportData{}, err
	}
	variables, err := s.store.GetVariables()
	if err != nil {
		return model.ExportData{}, err
	}

	children := map[int64][]model.Folder{}
	for _, f := range folders {
		children[f.ParentID] = append(children[f.ParentID], f)
	}
	byFolder := map[int64][]model.Request{}
	for _, r := range requests {
		byFolder[r.FolderID] = append(byFolder[r.FolderID], r)
	}

	var build func(parentID int64) []model.ExportFolder
	build = func(parentID int64) []model.ExportFolder {
		out := make([]model.ExportFolder, 0)
		for _, f := range children[parentID] {
			ef := model.ExportFolder{
				Name:               f.Name,
				PreRequestScript:   f.PreRequestScript,
				PostResponseScript: f.PostResponseScript,
			}
			ef.Folders = build(f.ID)
			for _, r := range byFolder[f.ID] {
				ef.Requests = append(ef.Requests, model.ExportRequest{
					Name:               r.Name,
					Method:             r.Method,
					URL:                r.URL,
					Params:             r.Params,
					Headers:            r.Headers,
					Body:               r.Body,
					PreRequestScript:   r.PreRequestScript,
					PostResponseScript: r.PostResponseScript,
				})
			}
			out = append(out, ef)
		}
		return out
	}

	return model.ExportData{Version: 1, Folders: build(0), Variables: variables}, nil
}

// Import recreates collections and their requests from a portable config
// structure. When replace is false it is additive: existing data is left
// untouched, and imported variables merge over existing ones (imported keys
// win, others stay). When replace is true, all existing collections, requests
// and variables are cleared first, so the imported config becomes the whole
// configuration.
func (s *Service) Import(data model.ExportData, replace bool) error {
	if replace {
		if err := s.store.ClearCollections(); err != nil {
			return err
		}
		if err := s.importFolders(data.Folders, 0); err != nil {
			return err
		}
		vars := data.Variables
		if vars == nil {
			vars = map[string]string{}
		}
		return s.store.SetVariables(vars)
	}

	if err := s.importFolders(data.Folders, 0); err != nil {
		return err
	}
	if data.Variables == nil {
		return nil
	}
	existing, err := s.store.GetVariables()
	if err != nil {
		return err
	}
	for k, v := range data.Variables {
		existing[k] = v
	}
	return s.store.SetVariables(existing)
}

func (s *Service) importFolders(folders []model.ExportFolder, parentID int64) error {
	for _, ef := range folders {
		folder, err := s.store.CreateFolder(ef.Name, parentID)
		if err != nil {
			return err
		}
		if ef.PreRequestScript != "" || ef.PostResponseScript != "" {
			if err := s.store.UpdateFolder(model.Folder{
				ID:                 folder.ID,
				Name:               folder.Name,
				PreRequestScript:   ef.PreRequestScript,
				PostResponseScript: ef.PostResponseScript,
			}); err != nil {
				return err
			}
		}
		for _, er := range ef.Requests {
			r := model.Request{
				Name:               er.Name,
				Method:             er.Method,
				URL:                er.URL,
				Params:             er.Params,
				Headers:            er.Headers,
				Body:               er.Body,
				PreRequestScript:   er.PreRequestScript,
				PostResponseScript: er.PostResponseScript,
				FolderID:           folder.ID,
			}
			if _, err := s.store.CreateRequest(r); err != nil {
				return err
			}
		}
		if err := s.importFolders(ef.Folders, folder.ID); err != nil {
			return err
		}
	}
	return nil
}
