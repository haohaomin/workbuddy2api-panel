package panel

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/loginsite"
	"github.com/misakano7545/workbuddy2api-panel/internal/pool"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
)

type loginLifecycleTransport func(*http.Request) (*http.Response, error)

func (f loginLifecycleTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLoginPollSessionExpiry(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name string
		sess loginSession
		want int
	}{
		{"pending expired", loginSession{created: now.Add(-loginTTL - time.Second)}, http.StatusGone},
		{"result expired", loginSession{created: now, completedAt: now.Add(-loginResultTTL - time.Second), result: map[string]any{"done": true}}, http.StatusGone},
		{"recent completion of old flow", loginSession{created: now.Add(-loginTTL - time.Second), completedAt: now, result: map[string]any{"done": true}}, http.StatusOK},
		{"active write may finish", loginSession{created: now.Add(-loginTTL - time.Second), processing: true}, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := New(Config{})
			p.logins["test-state"] = tc.sess
			oldHTTP := loginHTTP
			loginHTTP = &http.Client{Transport: loginLifecycleTransport(func(*http.Request) (*http.Response, error) {
				t.Error("session-only response must not contact upstream")
				return nil, errors.New("network disabled in test")
			})}
			t.Cleanup(func() { loginHTTP = oldHTTP })
			rec := httptest.NewRecorder()
			p.loginPoll(rec, httptest.NewRequest("GET", "/panel/api/login/poll?state=test-state", nil))
			if rec.Code != tc.want {
				t.Fatalf("status=%d want %d: %s", rec.Code, tc.want, rec.Body)
			}
			if _, kept := p.logins["test-state"]; kept != (tc.want == http.StatusOK) {
				t.Fatalf("session retained=%v", kept)
			}
		})
	}
}

type droppedLoginResponse struct{ header http.Header }

func (w *droppedLoginResponse) Header() http.Header { return w.header }
func (*droppedLoginResponse) WriteHeader(int)       {}
func (*droppedLoginResponse) Write([]byte) (int, error) {
	return 0, errors.New("client disconnected")
}

func TestLoginPollReplaysLostSuccess(t *testing.T) {
	var mu sync.Mutex
	calls := 0
	client := &http.Client{Transport: loginLifecycleTransport(func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		body := `{"code":50000,"msg":"no optional services in test"}`
		switch r.URL.Path {
		case "/v2/plugin/auth/token":
			body = `{"code":0,"data":{"accessToken":"test-access","refreshToken":"test-refresh","expiresIn":3600}}`
		case "/v2/plugin/login/account":
			body = `{"code":0,"data":{"uid":"test-user","nickname":"Test"}}`
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
	oldHTTP := loginHTTP
	loginHTTP = client
	t.Cleanup(func() { loginHTTP = oldHTTP })
	withTestSite(t, "http://login.test", loginsite.SiteCN)
	accounts := pool.New("")
	accounts.Add(&auth.Auth{UID: "test-user", AccessToken: "previous-access"})
	p := New(Config{Pool: accounts, AuthDir: filepath.Join(t.TempDir(), "auths"), Upstream: &upstream.Client{
		HTTP: client, ChatBaseCN: "http://login.test", BillingBaseCN: "http://login.test", WebBaseCN: "http://login.test",
	}})
	p.logins["test-state"] = loginSession{created: time.Now(), realm: "cn", site: "cn"}
	poll := func(w http.ResponseWriter) {
		p.loginPoll(w, httptest.NewRequest("GET", "/panel/api/login/poll?state=test-state", nil))
	}
	poll(&droppedLoginResponse{header: make(http.Header)})
	if a := accounts.AuthByUID("test-user"); a == nil || a.AccessTokenValue() != "test-access" {
		t.Fatal("successful login was not saved before response loss")
	}
	mu.Lock()
	afterSuccess := calls
	mu.Unlock()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			poll(rec)
			var got struct {
				Done bool   `json:"done"`
				UID  string `json:"uid"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || !got.Done || got.UID != "test-user" {
				t.Errorf("retry did not replay success: status=%d body=%s err=%v", rec.Code, rec.Body, err)
			}
		}()
	}
	wg.Wait()
	mu.Lock()
	defer mu.Unlock()
	if calls != afterSuccess {
		t.Fatalf("retry repeated login side effects: requests=%d want %d", calls, afterSuccess)
	}
}
