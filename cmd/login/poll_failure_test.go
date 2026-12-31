package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/loginsite"
)

type pollTestTransport func(*http.Request) (*http.Response, error)

func (f pollTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type pollTestExit int

func capturePollExit(run func()) (code int) {
	oldExit := exitFunc
	exitFunc = func(code int) { panic(pollTestExit(code)) }
	defer func() {
		exitFunc = oldExit
		if value := recover(); value != nil {
			if exitCode, ok := value.(pollTestExit); ok {
				code = int(exitCode)
			} else {
				panic(value)
			}
		}
	}()
	run()
	return 0
}

func TestRunPollPreservesStateOnAccountFailure(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		err    error
	}{
		{name: "transport", err: errors.New("test connection closed")},
		{name: "HTTP", status: 503, body: "unavailable"},
		{name: "envelope JSON", status: 200, body: "not JSON"},
		{name: "account JSON type", status: 200, body: `{"code":0,"data":{"uid":42}}`},
		{name: "missing UID", status: 200, body: `{"code":0,"data":{}}`},
		{name: "blank UID", status: 200, body: `{"code":0,"data":{"uid":"  "}}`},
		{name: "pending", status: 200, body: `{"code":12151,"msg":"account pending"}`},
		{name: "license failure", status: 200, body: `{"code":12005,"msg":"license limit"}`},
		{name: "other business error", status: 200, body: `{"code":50000,"msg":"temporary failure"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			statePath, original := writePollTestState(t)
			client := pollTestClient(t, func() (*http.Response, error) {
				if tc.err != nil {
					return nil, tc.err
				}
				return pollTestResponse(tc.status, tc.body), nil
			})
			var out bytes.Buffer
			site := loginsite.For(loginsite.SiteCN)
			site.API = "http://login.test"
			code := capturePollExit(func() { runPoll(site, statePath, client, &out) })
			if code != 1 {
				t.Fatalf("exit=%d want 1", code)
			}
			if out.Len() != 0 {
				t.Fatal("failed account query must not emit a success payload")
			}
			got, err := os.ReadFile(statePath)
			if err != nil || !bytes.Equal(got, original) {
				t.Fatalf("login state was not preserved: %v", err)
			}
		})
	}
}

func writePollTestState(t *testing.T) (string, []byte) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "state.json")
	raw := []byte(`{"state":"test-state","realm":"cn","site":"cn"}`)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return path, raw
}

func pollTestResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func pollTestClient(t *testing.T, account func() (*http.Response, error)) *http.Client {
	t.Helper()
	return &http.Client{Transport: pollTestTransport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/v2/plugin/auth/token":
			return pollTestResponse(200, `{"code":0,"data":{"accessToken":"test-access","refreshToken":"test-refresh","expiresIn":3600}}`), nil
		case "/v2/plugin/login/account":
			return account()
		default:
			t.Errorf("unexpected request path %q", r.URL.Path)
			return nil, errors.New("unexpected request")
		}
	})}
}

type failedPollOutput struct{}

func (failedPollOutput) Write([]byte) (int, error) { return 0, errors.New("test output closed") }

func TestRunPollConsumesStateOnlyAfterOutput(t *testing.T) {
	for _, outputFails := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "output failure"}[outputFails], func(t *testing.T) {
			statePath, original := writePollTestState(t)
			client := pollTestClient(t, func() (*http.Response, error) {
				return pollTestResponse(200, `{"code":0,"data":{"uid":"test-user","nickname":"Test"}}`), nil
			})
			site := loginsite.For(loginsite.SiteCN)
			site.API = "http://login.test"
			var out bytes.Buffer
			var writer io.Writer = &out
			if outputFails {
				writer = failedPollOutput{}
			}
			code := capturePollExit(func() { runPoll(site, statePath, client, writer) })
			if outputFails {
				if code != 1 {
					t.Fatalf("exit=%d want 1", code)
				}
				got, err := os.ReadFile(statePath)
				if err != nil || !bytes.Equal(got, original) {
					t.Fatalf("state lost after output failure: %v", err)
				}
				return
			}
			if code != 0 {
				t.Fatalf("exit=%d want 0", code)
			}
			var result map[string]any
			if err := json.Unmarshal(out.Bytes(), &result); err != nil || result["uid"] != "test-user" {
				t.Fatalf("success payload invalid: %v", err)
			}
			if _, err := os.Stat(statePath); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("successful output must consume state: %v", err)
			}
		})
	}
}
