package apapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/auth"
)

type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("platform API HTTP %d: %s", e.StatusCode, e.Body)
}

type Client struct {
	creds *auth.StoredCredentials
	http  *http.Client
}

func NewClient(creds *auth.StoredCredentials) *Client {
	return &Client{
		creds: creds,
		http:  http.DefaultClient,
	}
}

// WithHTTPClient returns a copy with bounded or test-specific transport options.
func (c *Client) WithHTTPClient(client *http.Client) *Client {
	copy := *c
	copy.http = client
	return &copy
}

func (c *Client) Credentials() *auth.StoredCredentials {
	return c.creds
}

func (c *Client) do(method, path string, body any, out any) error {
	if err := auth.EnsureFreshToken(c.creds); err != nil {
		return err
	}

	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(data)
	}

	endpoint := strings.TrimRight(c.creds.BackendURL, "/") + path
	req, err := http.NewRequest(method, endpoint, payload)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+auth.AuthToken(c.creds))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	resBody, _ := io.ReadAll(res.Body)

	if res.StatusCode == http.StatusUnauthorized && !auth.UsesAPIKey(c.creds) {
		if refreshErr := auth.RefreshAccessToken(c.creds); refreshErr != nil {
			return refreshErr
		}
		return c.do(method, path, body, out)
	}
	if res.StatusCode >= 400 {
		return &APIError{
			StatusCode: res.StatusCode,
			Body:       strings.TrimSpace(string(resBody)),
		}
	}
	if out == nil || len(resBody) == 0 {
		return nil
	}
	return json.Unmarshal(resBody, out)
}

func (c *Client) organizationPath(segment string) string {
	return fmt.Sprintf("/my/organizations/%s/%s", url.PathEscape(c.creds.OrganizationID), segment)
}

func (c *Client) roundTrip(method, path string, body []byte, contentType string, timeout time.Duration) ([]byte, error) {
	send := func() ([]byte, int, error) {
		if err := auth.EnsureFreshToken(c.creds); err != nil {
			return nil, 0, err
		}
		var payload io.Reader
		if body != nil {
			payload = bytes.NewReader(body)
		}
		endpoint := strings.TrimRight(c.creds.BackendURL, "/") + path
		req, err := http.NewRequest(method, endpoint, payload)
		if err != nil {
			return nil, 0, err
		}
		if timeout > 0 {
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			req = req.WithContext(ctx)
		}
		req.Header.Set("Authorization", "Bearer "+auth.AuthToken(c.creds))
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		res, err := c.http.Do(req)
		if err != nil {
			return nil, 0, err
		}
		defer res.Body.Close()
		resBody, _ := io.ReadAll(res.Body)
		return resBody, res.StatusCode, nil
	}

	resBody, status, err := send()
	if err != nil {
		return nil, err
	}
	if status == http.StatusUnauthorized && !auth.UsesAPIKey(c.creds) {
		if refreshErr := auth.RefreshAccessToken(c.creds); refreshErr != nil {
			return nil, refreshErr
		}
		resBody, status, err = send()
		if err != nil {
			return nil, err
		}
	}
	if status >= 400 {
		return nil, &APIError{
			StatusCode: status,
			Body:       strings.TrimSpace(string(resBody)),
		}
	}
	return resBody, nil
}

func (c *Client) doMultipart(path string, fields map[string]string, fileField, filename string, file []byte, out any) error {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	for key, value := range fields {
		if strings.TrimSpace(key) == "" {
			continue
		}
		if err := writer.WriteField(key, value); err != nil {
			return err
		}
	}
	if fileField != "" {
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition",
			fmt.Sprintf(`form-data; name="%s"; filename="%s"`, escapeQuotes(fileField), escapeQuotes(filename)))
		header.Set("Content-Type", "application/zip")
		part, err := writer.CreatePart(header)
		if err != nil {
			return err
		}
		if _, err := part.Write(file); err != nil {
			return err
		}
	}
	if err := writer.Close(); err != nil {
		return err
	}
	resBody, err := c.roundTrip(http.MethodPost, path, buf.Bytes(), writer.FormDataContentType(), 15*time.Minute)
	if err != nil {
		return err
	}
	if out == nil || len(resBody) == 0 {
		return nil
	}
	return json.Unmarshal(resBody, out)
}

func (c *Client) doRaw(method, path string) ([]byte, error) {
	return c.roundTrip(method, path, nil, "", 10*time.Minute)
}

func escapeQuotes(value string) string {
	return strings.ReplaceAll(value, `"`, `\"`)
}
