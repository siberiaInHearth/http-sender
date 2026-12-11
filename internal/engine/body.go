package engine

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/url"
	"strings"

	"http-sender/internal/model"
)

// buildBody converts a model.Body into a reader and the Content-Type header
// value to apply. A nil reader and empty content type mean "no body".
func buildBody(body model.Body) (io.Reader, string, error) {
	switch body.Type {
	case "", model.BodyNone:
		return nil, "", nil
	case model.BodyRaw:
		if body.Raw == "" {
			return nil, "", nil
		}
		return strings.NewReader(body.Raw), body.ContentType, nil
	case model.BodyURLEncoded:
		v := url.Values{}
		for _, f := range body.Form {
			if f.Enabled && f.Key != "" {
				v.Add(f.Key, f.Value)
			}
		}
		return strings.NewReader(v.Encode()), "application/x-www-form-urlencoded", nil
	case model.BodyFormData:
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		for _, f := range body.Form {
			if f.Enabled && f.Key != "" {
				if err := w.WriteField(f.Key, f.Value); err != nil {
					return nil, "", fmt.Errorf("encode form-data: %w", err)
				}
			}
		}
		if err := w.Close(); err != nil {
			return nil, "", fmt.Errorf("close form-data: %w", err)
		}
		return &buf, w.FormDataContentType(), nil
	default:
		return nil, "", fmt.Errorf("unsupported body type %q", body.Type)
	}
}
