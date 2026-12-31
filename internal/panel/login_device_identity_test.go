package panel

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/loginsite"
	"github.com/misakano7545/workbuddy2api-panel/internal/pool"
	"github.com/misakano7545/workbuddy2api-panel/internal/proxypool"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
)

// TestLoginPersistsAndReusesDeviceIdentity：登录时显式指定的设备令牌与设备 ID
// 必须带到 auth/state 头并落盘到账号 auth；已知 uid 重登时复用已保存的设备 ID
// 与设备令牌，使同一账号每次登录都是同一台设备。
func TestLoginPersistsAndReusesDeviceIdentity(t *testing.T) {
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN", "")
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN_FILE", "")

	var mu sync.Mutex
	stateN := 0
	lastID := map[string]string{}
	lastTok := map[string]string{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		lastID[r.URL.Path] = r.Header.Get("X-Device-Id")
		lastTok[r.URL.Path] = r.Header.Get("X-Device-Token")
		stateN++
		n := stateN
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		base := "http://" + r.Host
		switch {
		case strings.HasSuffix(r.URL.Path, "/v2/plugin/auth/state"):
			fmt.Fprintf(w, `{"code":0,"msg":"OK","data":{"state":"st-%d","authUrl":"%s/login?state=st-%d"}}`, n, base, n)
		case strings.HasSuffix(r.URL.Path, "/v2/plugin/auth/token"):
			fmt.Fprint(w, `{"code":0,"msg":"OK","data":{"accessToken":"at-1","refreshToken":"rt-1","expiresIn":3600}}`)
		case strings.HasSuffix(r.URL.Path, "/v2/plugin/login/account"):
			fmt.Fprint(w, `{"code":0,"msg":"OK","data":{"uid":"uid-dev-1","nickname":"dev"}}`)
		default:
			fmt.Fprint(w, `{"code":50000,"msg":"unsupported in test"}`)
		}
	}))
	t.Cleanup(srv.Close)
	withTestSite(t, srv.URL, loginsite.SiteCN)

	m, err := proxypool.New(filepath.Join(t.TempDir(), "proxy-pool.json"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	origLoginHTTP := loginHTTP
	loginHTTP = &http.Client{Timeout: 5 * time.Second}
	t.Cleanup(func() { loginHTTP = origLoginHTTP })

	up := &upstream.Client{
		HTTP:          &http.Client{Timeout: 5 * time.Second},
		ChatBaseCN:    srv.URL,
		BillingBaseCN: srv.URL,
		WebBaseCN:     srv.URL,
	}
	authDir := filepath.Join(t.TempDir(), "auths")
	p := New(Config{Pool: pool.New(""), ProxyPool: m, Upstream: up, AuthDir: authDir})

	start := func(body string) (state string) {
		t.Helper()
		rec := httptest.NewRecorder()
		p.loginStart(rec, httptest.NewRequest("POST", "/panel/api/login/start", strings.NewReader(body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("login/start(%s) code=%d body=%s", body, rec.Code, rec.Body)
		}
		var out struct {
			State string `json:"state"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.State == "" {
			t.Fatalf("login/start 响应无 state: %s", rec.Body)
		}
		return out.State
	}
	poll := func(state string) {
		t.Helper()
		rec := httptest.NewRecorder()
		p.loginPoll(rec, httptest.NewRequest("GET", "/panel/api/login/poll?state="+state, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("login/poll code=%d body=%s", rec.Code, rec.Body)
		}
		var done map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &done)
		if done["done"] != true {
			t.Fatalf("登录未完成: %s", rec.Body)
		}
	}

	const wantID = "11111111-1111-4111-8111-111111111111"
	const wantTok = "v3:acct-token"
	st := start(`{"site":"cn","device_id":"` + wantID + `","device_token":"` + wantTok + `"}`)
	mu.Lock()
	gotID := lastID["/v2/plugin/auth/state"]
	gotTok := lastTok["/v2/plugin/auth/state"]
	mu.Unlock()
	if gotID != wantID || gotTok != wantTok {
		t.Fatalf("auth/state 头 X-Device-Id=%q X-Device-Token=%q want %q / %q", gotID, gotTok, wantID, wantTok)
	}
	poll(st)

	authPath := filepath.Join(authDir, "workbuddy-uid-dev-1.json")
	raw, err := os.ReadFile(authPath)
	if err != nil {
		t.Fatalf("读取落盘 auth: %v", err)
	}
	a, err := auth.Parse(raw)
	if err != nil {
		t.Fatalf("解析落盘 auth: %v", err)
	}
	if a.DeviceID != wantID || a.DeviceToken != wantTok {
		t.Fatalf("落盘 device_id=%q device_token=%q want %q / %q", a.DeviceID, a.DeviceToken, wantID, wantTok)
	}

	// 重登已有账号：只给 uid，设备 ID 与设备令牌都应复用已落盘值。
	st2 := start(`{"site":"cn","uid":"uid-dev-1"}`)
	mu.Lock()
	gotID = lastID["/v2/plugin/auth/state"]
	gotTok = lastTok["/v2/plugin/auth/state"]
	mu.Unlock()
	if gotID != wantID {
		t.Errorf("重登 X-Device-Id=%q want 复用 %q", gotID, wantID)
	}
	if gotTok != wantTok {
		t.Errorf("重登 X-Device-Token=%q want 复用 %q", gotTok, wantTok)
	}
	poll(st2)

	// 按号目录文件优先级高于账号凭证：目录里给该号放了令牌就用它。
	dir := filepath.Join(t.TempDir(), "tokens")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "uid-dev-1.txt"), []byte("v3:dir-token"), 0o600); err != nil {
		t.Fatal(err)
	}
	up.DeviceTokenFile = dir
	st3 := start(`{"site":"cn","uid":"uid-dev-1"}`)
	mu.Lock()
	gotTok = lastTok["/v2/plugin/auth/state"]
	mu.Unlock()
	if gotTok != "v3:dir-token" {
		t.Errorf("按号目录令牌未生效: X-Device-Token=%q", gotTok)
	}
	poll(st3)
}

// TestLoginRejectsInvalidDeviceIdentity：非法 device_id / device_token / uid 在发起阶段拒绝。
func TestLoginRejectsInvalidDeviceIdentity(t *testing.T) {
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN", "")
	for _, tc := range []struct {
		name string
		body string
	}{
		{"bad_device_id", `{"site":"cn","device_id":"not-a-uuid"}`},
		{"bad_device_token", `{"site":"cn","device_token":"has space"}`},
		{"bad_uid", `{"site":"cn","uid":"../evil"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := New(Config{Pool: pool.New(""), Upstream: &upstream.Client{}})
			rec := httptest.NewRecorder()
			p.loginStart(rec, httptest.NewRequest("POST", "/panel/api/login/start", strings.NewReader(tc.body)))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("code=%d want 400 body=%s", rec.Code, rec.Body)
			}
		})
	}
}

// TestAddAccountDeviceIdentityWiring 前端添加账号表单提供可选的 UID / 设备令牌 /
// 设备 ID 输入，并在 login/start 请求体里传给后端。
func TestAddAccountDeviceIdentityWiring(t *testing.T) {
	page, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`id="addUid"`, `id="addDeviceToken"`, `id="addDeviceId"`} {
		if !strings.Contains(string(page), want) {
			t.Errorf("index.html 缺少 %s（添加账号设备身份输入）", want)
		}
	}
	js, err := os.ReadFile("app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`deviceBody.uid = uid`,
		`deviceBody.device_token = deviceToken`,
		`deviceBody.device_id = deviceId`,
		`JSON.stringify({ site, proxy, ...deviceBody })`,
	} {
		if !strings.Contains(string(js), want) {
			t.Errorf("app.js 缺少 %q（设备身份接线）", want)
		}
	}
}
