// Package script executes user-supplied pre-request and post-response scripts
// in a sandboxed JavaScript VM (goja). Scripts can read/write variables, issue
// nested HTTP requests through the shared engine, and request a retry of the
// original request. This replaces a request-specific "auto re-auth" config with
// a general, reusable mechanism.
package script

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/dop251/goja"

	"http-sender/internal/model"
)

// DefaultTimeout bounds a single script execution.
const DefaultTimeout = 5 * time.Second

// Sender issues an HTTP request on behalf of a script. It is the shared engine,
// so nested requests inherit the same SSRF policy and timeout as normal sends.
type Sender func(ctx context.Context, cfg model.RequestConfig) (*model.Response, error)

// Options configures a Runner.
type Options struct {
	Send    Sender
	Timeout time.Duration
}

// Runner executes scripts. A Runner is safe to reuse across requests.
type Runner struct {
	send    Sender
	timeout time.Duration
}

// New builds a Runner. A nil Send means nested send() calls return an error.
func New(opts Options) *Runner {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	return &Runner{send: opts.Send, timeout: timeout}
}

// RunPre executes a pre-request script. It may mutate req (method, url, body
// and headers) and vars. Changes to vars are reflected in the map; the caller
// is responsible for persisting them.
func (r *Runner) RunPre(ctx context.Context, src string, req *model.RequestConfig, vars map[string]string) error {
	if strings.TrimSpace(src) == "" {
		return nil
	}
	vm := r.newVM(ctx, vars)

	initMethod := req.Method
	initURL := req.URL
	initBody := req.Body.Raw

	reqObj := vm.NewObject()
	reqObj.Set("method", req.Method)
	reqObj.Set("url", req.URL)
	headersObj := vm.NewObject()
	for _, h := range req.Headers {
		if h.Enabled && strings.TrimSpace(h.Key) != "" {
			headersObj.Set(h.Key, h.Value)
		}
	}
	reqObj.Set("headers", headersObj)
	reqObj.Set("body", req.Body.Raw)
	vm.Set("request", reqObj)

	if err := r.run(vm, src); err != nil {
		return err
	}

	if v := reqObj.Get("method"); v != nil {
		if m := v.String(); m != initMethod && strings.TrimSpace(m) != "" {
			req.Method = m
		}
	}
	if v := reqObj.Get("url"); v != nil {
		if u := v.String(); u != initURL && strings.TrimSpace(u) != "" {
			req.URL = u
		}
	}
	if v := reqObj.Get("body"); v != nil {
		if b := v.String(); b != initBody {
			req.Body = model.Body{Type: model.BodyRaw, Raw: b, ContentType: req.Body.ContentType}
		}
	}
	if v := reqObj.Get("headers"); v != nil {
		if ho, ok := v.(*goja.Object); ok {
			for _, k := range ho.Keys() {
				mergeHeader(req, k, ho.Get(k).String())
			}
		}
	}
	return nil
}

// RunPost executes a post-response script. It may mutate vars and set *retry to
// request that the original request be sent again (with the updated variables).
func (r *Runner) RunPost(ctx context.Context, src string, resp *model.Response, vars map[string]string, retry *bool) error {
	if strings.TrimSpace(src) == "" {
		return nil
	}
	vm := r.newVM(ctx, vars)
	vm.Set("response", r.responseObject(vm, resp))
	vm.Set("retry", func(goja.FunctionCall) goja.Value {
		*retry = true
		return goja.Undefined()
	})
	return r.run(vm, src)
}

func (r *Runner) newVM(ctx context.Context, vars map[string]string) *goja.Runtime {
	vm := goja.New()
	vm.Set("vars", vm.NewDynamicObject(&varsObject{rt: vm, m: vars}))
	vm.Set("send", func(call goja.FunctionCall) goja.Value {
		return r.jsSend(ctx, vm, call)
	})
	return vm
}

func (r *Runner) run(vm *goja.Runtime, src string) error {
	timer := time.AfterFunc(r.timeout, func() { vm.Interrupt("script timeout") })
	defer timer.Stop()
	_, err := vm.RunString(src)
	if err != nil {
		return fmt.Errorf("script: %w", err)
	}
	return nil
}

func (r *Runner) jsSend(ctx context.Context, vm *goja.Runtime, call goja.FunctionCall) goja.Value {
	if r.send == nil {
		return vm.ToValue(map[string]any{"error": "nested send is unavailable"})
	}
	if len(call.Arguments) == 0 {
		return vm.ToValue(map[string]any{"error": "send(config) requires an object argument"})
	}
	obj := call.Argument(0).ToObject(vm)
	cfg := model.RequestConfig{
		Method: obj.Get("method").String(),
		URL:    obj.Get("url").String(),
	}
	if hv := obj.Get("headers"); hv != nil {
		if ho, ok := hv.(*goja.Object); ok {
			for _, k := range ho.Keys() {
				cfg.Headers = append(cfg.Headers, model.Header{Key: k, Value: ho.Get(k).String(), Enabled: true})
			}
		}
	}
	if bv := obj.Get("body"); bv != nil {
		if b := bv.String(); b != "" {
			cfg.Body = model.Body{Type: model.BodyRaw, Raw: b}
		}
	}
	resp, err := r.send(ctx, cfg)
	if err != nil {
		return vm.ToValue(map[string]any{"error": err.Error()})
	}
	return r.responseObject(vm, resp)
}

// responseObject converts a model.Response into a plain JS object with a
// headers map (duplicate header names collapse to the last value).
func (r *Runner) responseObject(vm *goja.Runtime, resp *model.Response) goja.Value {
	if resp == nil {
		return goja.Undefined()
	}
	obj := vm.NewObject()
	obj.Set("status", resp.Status)
	obj.Set("status_code", resp.StatusCode)
	obj.Set("proto", resp.Proto)
	obj.Set("duration_ms", resp.DurationMS)
	obj.Set("size_bytes", resp.SizeBytes)
	obj.Set("truncated", resp.Truncated)
	obj.Set("body", resp.Body)
	obj.Set("body_base64", resp.BodyBase64)
	obj.Set("error", resp.Error)
	headers := vm.NewObject()
	for _, h := range resp.Headers {
		headers.Set(h.Key, h.Value)
	}
	obj.Set("headers", headers)
	return obj
}

// mergeHeader sets a header value by name (case-insensitive), appending a new
// header when the name is not already present.
func mergeHeader(req *model.RequestConfig, key, value string) {
	for i := range req.Headers {
		if strings.EqualFold(req.Headers[i].Key, key) {
			req.Headers[i].Value = value
			req.Headers[i].Enabled = true
			return
		}
	}
	req.Headers = append(req.Headers, model.Header{Key: key, Value: value, Enabled: true})
}

// varsObject exposes a map[string]string to JS as a live read/write object.
type varsObject struct {
	rt *goja.Runtime
	m  map[string]string
}

func (v *varsObject) Get(key string) goja.Value {
	if val, ok := v.m[key]; ok {
		return v.rt.ToValue(val)
	}
	return nil
}

func (v *varsObject) Set(key string, val goja.Value) bool {
	v.m[key] = val.String()
	return true
}

func (v *varsObject) Has(key string) bool {
	_, ok := v.m[key]
	return ok
}

func (v *varsObject) Delete(key string) bool {
	delete(v.m, key)
	return true
}

func (v *varsObject) Keys() []string {
	out := make([]string, 0, len(v.m))
	for k := range v.m {
		out = append(out, k)
	}
	return out
}
