// Package weread reads a user's books, highlights and thoughts from WeRead
// (微信读书) through its official Agent API, with the user's API key
// ("wrk-…", from WeRead ▸ 我 ▸ 设置 ▸ 微信读书 Skill).
//
// Every call is a POST of {"api_name": path, "skill_version": …, params…}
// to one gateway, with the key as a bearer token. The API has no public
// reference; the shapes here follow what it returns.
package weread

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Gateway is the Agent API's single endpoint.
const Gateway = "https://i.weread.qq.com/api/agent/gateway"

// SkillVersion is the protocol version the client speaks. The server
// answers with upgrade_info when it no longer accepts it.
const SkillVersion = "1.0.6"

var (
	// ErrNoKey is returned when the client has no API key.
	ErrNoKey = errors.New("no WeRead API key")
	// ErrUnauthorized is returned when WeRead rejects the API key.
	ErrUnauthorized = errors.New("WeRead rejected the API key")
	// ErrUpgradeRequired is returned when WeRead asks for a newer
	// protocol version: Shiori needs an update.
	ErrUpgradeRequired = errors.New("WeRead requires a newer version of Shiori")
)

// APIError is an error WeRead answered with.
type APIError struct {
	API  string
	Code int64
	Msg  string
}

func (e *APIError) Error() string {
	if e.Msg == "" {
		return fmt.Sprintf("weread %s: error %d", e.API, e.Code)
	}
	return fmt.Sprintf("weread %s: %s (%d)", e.API, e.Msg, e.Code)
}

// Client calls the Agent API.
type Client struct {
	Key string
	// URL is the gateway; empty means Gateway.
	URL string
	// HTTP is the HTTP client; nil means one with a 30s timeout.
	HTTP *http.Client
}

var defaultHTTP = &http.Client{Timeout: 30 * time.Second}

// envelope is what every answer may carry besides its data.
type envelope struct {
	ErrCode     json.Number     `json:"errcode"`
	ErrMsg      string          `json:"errmsg"`
	UpgradeInfo json.RawMessage `json:"upgrade_info"`
}

// call posts api with params and decodes the answer into out.
func (c *Client) call(ctx context.Context, api string, params map[string]any, out any) error {
	key := strings.TrimSpace(c.Key)
	if key == "" {
		return ErrNoKey
	}
	body := map[string]any{}
	for k, v := range params {
		body[k] = v
	}
	body["api_name"] = api
	body["skill_version"] = SkillVersion
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	url := c.URL
	if url == "" {
		url = Gateway
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	hc := c.HTTP
	if hc == nil {
		hc = defaultHTTP
	}
	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("weread %s: %w", api, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return fmt.Errorf("weread %s: %w", api, err)
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return ErrUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("weread %s: HTTP %d", api, resp.StatusCode)
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("weread %s: unreadable answer: %w", api, err)
	}
	if len(env.UpgradeInfo) > 0 && string(env.UpgradeInfo) != "null" {
		return ErrUpgradeRequired
	}
	if env.ErrCode != "" && env.ErrCode != "0" {
		code, _ := env.ErrCode.Int64()
		if isAuthCode(code) {
			return ErrUnauthorized
		}
		return &APIError{API: api, Code: code, Msg: env.ErrMsg}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("weread %s: unexpected answer: %w", api, err)
	}
	return nil
}

// isAuthCode reports whether an errcode means the key is not valid.
// -2010/-2012 are WeRead's "not logged in" and "login expired".
func isAuthCode(code int64) bool {
	return code == -2010 || code == -2012 || code == 401 || code == 403
}

// ID is an identifier WeRead sends as a string or a number.
type ID string

func (id *ID) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*id = ""
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*id = ID(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*id = ID(n.String())
	return nil
}

// Int is a number WeRead sends as a number or a string.
type Int int64

func (n *Int) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		*n = 0
		return nil
	}
	if v, err := strconv.ParseInt(s, 10, 64); err == nil {
		*n = Int(v)
		return nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("not a number: %s", b)
	}
	*n = Int(f)
	return nil
}
