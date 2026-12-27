// Package cli 是运营后台 /v1/admin 的命令行客户端，只通过 HTTP 接口访问，权限与审计由服务端负责。
package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Pagination struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"pageSize"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"totalPages"`
}

type Response struct {
	Data       json.RawMessage
	Pagination *Pagination
}

// APIError 是服务端返回的业务错误。
type APIError struct {
	Status    int
	Code      string
	Message   string
	RequestID string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("HTTP %d %s: %s (requestId=%s)", e.Status, e.Code, e.Message, e.RequestID)
}

type Session struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

// SessionStore 把令牌按 API 地址缓存到本机文件（0600），只存令牌不存密码。
type SessionStore struct{ Path string }

func DefaultSessionPath() string {
	if p := os.Getenv("PBCLI_SESSION_FILE"); p != "" {
		return p
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "pbcli", "session.json")
}

func (s *SessionStore) read() map[string]Session {
	out := map[string]Session{}
	if s == nil || s.Path == "" {
		return out
	}
	if b, err := os.ReadFile(s.Path); err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return out
}

func (s *SessionStore) Load(base string) (Session, bool) {
	v, ok := s.read()[base]
	return v, ok
}

func (s *SessionStore) Save(base string, v Session) error {
	if s == nil || s.Path == "" {
		return nil
	}
	all := s.read()
	all[base] = v
	return s.write(all)
}

func (s *SessionStore) Delete(base string) error {
	if s == nil || s.Path == "" {
		return nil
	}
	all := s.read()
	delete(all, base)
	return s.write(all)
}

func (s *SessionStore) write(all map[string]Session) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(all, "", "  ")
	return os.WriteFile(s.Path, b, 0o600)
}

type Client struct {
	Base              string // 形如 http://localhost:18090/v1
	HTTP              *http.Client
	Store             *SessionStore
	Account, Password string // 来自环境变量，用于无缓存或刷新失败时重新登录
	Token             string // 显式令牌（PBCLI_TOKEN），优先于缓存
	session           Session
	loaded            bool
}

func (c *Client) httpc() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 60 * time.Second}
}

func (c *Client) loadSession() {
	if c.loaded {
		return
	}
	c.loaded = true
	if c.Token != "" {
		c.session = Session{AccessToken: c.Token}
		return
	}
	if s, ok := c.Store.Load(c.Base); ok {
		c.session = s
	}
}

// Login 用账号密码登录并缓存令牌。
func (c *Client) Login(account, password string) (json.RawMessage, error) {
	body, _ := json.Marshal(map[string]string{"account": account, "password": password})
	res, err := c.send("POST", "/admin/auth/login", nil, body, "application/json", nil, false)
	if err != nil {
		return nil, err
	}
	return res.Data, c.storeTokens(res.Data)
}

func (c *Client) storeTokens(data json.RawMessage) error {
	var s Session
	if err := json.Unmarshal(data, &s); err != nil || s.AccessToken == "" {
		return errors.New("登录响应缺少 accessToken")
	}
	c.session, c.loaded = s, true
	return c.Store.Save(c.Base, s)
}

func (c *Client) relogin() error {
	if c.session.RefreshToken != "" {
		body, _ := json.Marshal(map[string]string{"refreshToken": c.session.RefreshToken})
		if res, err := c.send("POST", "/admin/auth/refresh", nil, body, "application/json", nil, false); err == nil {
			return c.storeTokens(res.Data)
		}
	}
	if c.Account != "" && c.Password != "" {
		_, err := c.Login(c.Account, c.Password)
		return err
	}
	return &APIError{Status: 401, Code: "UNAUTHENTICATED", Message: "未登录：请先 pbcli login，或设置 PBCLI_ACCOUNT / PBCLI_PASSWORD"}
}

// Do 发请求。body 为原始字节，contentType 为空时按 JSON 处理；遇 401 刷新令牌或重新登录后重试一次。
func (c *Client) Do(method, path string, query url.Values, body []byte, contentType string, headers map[string]string) (*Response, error) {
	c.loadSession()
	if c.session.AccessToken == "" {
		if err := c.relogin(); err != nil {
			return nil, err
		}
	}
	res, err := c.send(method, path, query, body, contentType, headers, true)
	if ae, ok := err.(*APIError); ok && ae.Status == 401 && c.Token == "" {
		if rerr := c.relogin(); rerr != nil {
			return nil, err
		}
		return c.send(method, path, query, body, contentType, headers, true)
	}
	return res, err
}

func (c *Client) send(method, path string, query url.Values, body []byte, contentType string, headers map[string]string, auth bool) (*Response, error) {
	u := strings.TrimRight(c.Base, "/") + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequest(method, u, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if body != nil {
		if contentType == "" {
			contentType = "application/json"
		}
		req.Header.Set("Content-Type", contentType)
	}
	if auth && c.session.AccessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.session.AccessToken)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.httpc().Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求 %s 失败: %w", c.Base, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var env struct {
		Data       json.RawMessage `json:"data"`
		Pagination *Pagination     `json:"pagination"`
		RequestID  string          `json:"requestId"`
		Error      *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(raw, &env)
	if resp.StatusCode >= 400 {
		ae := &APIError{Status: resp.StatusCode, RequestID: env.RequestID, Code: http.StatusText(resp.StatusCode), Message: strings.TrimSpace(string(raw))}
		if env.Error != nil {
			ae.Code, ae.Message = env.Error.Code, env.Error.Message
		}
		return nil, ae
	}
	return &Response{Data: env.Data, Pagination: env.Pagination}, nil
}
