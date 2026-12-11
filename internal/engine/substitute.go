package engine

import (
	"strings"

	"http-sender/internal/model"
)

// Substitute replaces {{name}} placeholders in a request's URL, params and
// headers with values from vars. A placeholder whose name has no matching
// variable is left unchanged. An empty vars map is a no-op.
func Substitute(cfg model.RequestConfig, vars map[string]string) model.RequestConfig {
	if len(vars) == 0 {
		return cfg
	}
	cfg.URL = substituteString(cfg.URL, vars)
	// Copy each slice so we mutate a private backing array, not the caller's.
	cfg.Params = append([]model.QueryParam(nil), cfg.Params...)
	for i := range cfg.Params {
		cfg.Params[i].Key = substituteString(cfg.Params[i].Key, vars)
		cfg.Params[i].Value = substituteString(cfg.Params[i].Value, vars)
	}
	cfg.Headers = append([]model.Header(nil), cfg.Headers...)
	for i := range cfg.Headers {
		cfg.Headers[i].Key = substituteString(cfg.Headers[i].Key, vars)
		cfg.Headers[i].Value = substituteString(cfg.Headers[i].Value, vars)
	}
	cfg.Body.Raw = substituteString(cfg.Body.Raw, vars)
	cfg.Body.ContentType = substituteString(cfg.Body.ContentType, vars)
	cfg.Body.Form = append([]model.FormField(nil), cfg.Body.Form...)
	for i := range cfg.Body.Form {
		cfg.Body.Form[i].Key = substituteString(cfg.Body.Form[i].Key, vars)
		cfg.Body.Form[i].Value = substituteString(cfg.Body.Form[i].Value, vars)
	}
	return cfg
}

func substituteString(s string, vars map[string]string) string {
	if !strings.Contains(s, "{{") {
		return s
	}
	var b strings.Builder
	for {
		i := strings.Index(s, "{{")
		if i < 0 {
			b.WriteString(s)
			break
		}
		b.WriteString(s[:i])
		rest := s[i+2:]
		j := strings.Index(rest, "}}")
		if j < 0 {
			b.WriteString(rest)
			break
		}
		name := strings.TrimSpace(rest[:j])
		if v, ok := vars[name]; ok {
			b.WriteString(v)
		} else {
			b.WriteString("{{")
			b.WriteString(rest[:j])
			b.WriteString("}}")
		}
		s = rest[j+2:]
	}
	return b.String()
}
