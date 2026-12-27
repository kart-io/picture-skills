package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func newTestClient(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	return &Client{Base: srv.URL + "/v1", HTTP: srv.Client(), Account: "ops@example.com", Password: "a-long-password-1",
		Store: &SessionStore{Path: filepath.Join(t.TempDir(), "session.json")}}
}

func TestClient未登录时自动登录并解包data(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/admin/auth/login":
			_, _ = w.Write([]byte(`{"data":{"accessToken":"A1","refreshToken":"R1"}}`))
		case "/v1/admin/stories":
			if r.Header.Get("Authorization") != "Bearer A1" {
				w.WriteHeader(401)
				return
			}
			_, _ = w.Write([]byte(`{"data":[{"id":"1"}],"pagination":{"page":1,"pageSize":20,"total":1,"totalPages":1}}`))
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	res, err := c.Do("GET", "/admin/stories", nil, nil, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(res.Data) != `[{"id":"1"}]` || res.Pagination == nil || res.Pagination.TotalPages != 1 {
		t.Fatalf("响应解包错误: %s %+v", res.Data, res.Pagination)
	}
	if s, _ := c.Store.Load(c.Base); s.RefreshToken != "R1" {
		t.Fatalf("令牌未缓存: %+v", s)
	}
}

func TestClient遇401先刷新令牌再重试一次(t *testing.T) {
	var refreshed int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/admin/auth/refresh":
			atomic.AddInt32(&refreshed, 1)
			_, _ = w.Write([]byte(`{"data":{"accessToken":"NEW","refreshToken":"R2"}}`))
		case "/v1/admin/me-test":
			if r.Header.Get("Authorization") != "Bearer NEW" {
				w.WriteHeader(401)
				_, _ = w.Write([]byte(`{"error":{"code":"UNAUTHENTICATED","message":"过期"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"data":{"ok":true}}`))
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	_ = c.Store.Save(c.Base, Session{AccessToken: "OLD", RefreshToken: "R1"})
	res, err := c.Do("GET", "/admin/me-test", nil, nil, "", nil)
	if err != nil || string(res.Data) != `{"ok":true}` || atomic.LoadInt32(&refreshed) != 1 {
		t.Fatalf("刷新重试失败: %v %v refreshed=%d", err, res, refreshed)
	}
}

func TestClient错误响应转为APIError并带状态码(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/admin/auth/login" {
			_, _ = w.Write([]byte(`{"data":{"accessToken":"A","refreshToken":"R"}}`))
			return
		}
		w.WriteHeader(403)
		_, _ = w.Write([]byte(`{"error":{"code":"FORBIDDEN","message":"没有操作权限"},"requestId":"rq1"}`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	_, err := c.Do("DELETE", "/admin/users/1", nil, nil, "", nil)
	ae, ok := err.(*APIError)
	if !ok || ae.Status != 403 || ae.Code != "FORBIDDEN" || ae.RequestID != "rq1" {
		t.Fatalf("错误类型不对: %#v", err)
	}
}

func TestClient透传IfMatch与JSON体(t *testing.T) {
	var gotMatch, gotCT string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/admin/auth/login" {
			_, _ = w.Write([]byte(`{"data":{"accessToken":"A","refreshToken":"R"}}`))
			return
		}
		gotMatch, gotCT = r.Header.Get("If-Match"), r.Header.Get("Content-Type")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	if _, err := c.Do("PATCH", "/admin/stories/1", nil, []byte(`{"titleZh":"新"}`), "", map[string]string{"If-Match": "3"}); err != nil {
		t.Fatal(err)
	}
	if gotMatch != "3" || gotCT != "application/json" || gotBody["titleZh"] != "新" {
		t.Fatalf("请求头/体不对: %q %q %v", gotMatch, gotCT, gotBody)
	}
}
