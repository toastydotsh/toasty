package cli

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestAgentGrantSelectionExpiryAndOriginMapping(t *testing.T) {
	config := fullConfig("https://api.toasty.sh")
	agent := "agent"
	if _, err := selectAgentGrant(config, "owner", "repo", &agent, "push", 4000000000); err == nil {
		t.Fatal("grant allowed at exact expiry")
	}
	if _, err := selectAgentGrant(config, "owner", "repo", &agent, "push", 3999999999); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ api, want string }{{"https://api.toasty.codes", "https://git.toasty.codes"}, {"https://api.toasty.codes:443///", "https://git.toasty.codes"},
		{"https://api.toasty.sh", "https://git.toasty.sh"}, {"http://api.toasty.codes", "https://git.toasty.sh"}, {"https://API.toasty.codes", "https://git.toasty.sh"},
		{"https://api.toasty.codes/extra", "https://git.toasty.sh"}, {"https://api.toasty.localhost", "http://127.0.0.1:7700"}, {"http://127.0.0.1:8787", "http://127.0.0.1:7700"}} {
		if got := butterOriginForAPI(test.api); got != test.want {
			t.Fatal("butter/API pair broadened", test.api, got)
		}
	}
}

func TestAgentMintIsFreshAndRevocationNeverUsesHuman(t *testing.T) {
	isolatedConfig(t)
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != "Lineage fixture-lineage" {
			t.Error("minting substituted human credentials")
		}
		if calls.Add(1) == 1 {
			io.WriteString(writer, `{"accessToken":"`+fixtureAgentToken+`"}`)
		} else {
			writer.WriteHeader(403)
			io.WriteString(writer, `{"error":"grant revoked"}`)
		}
	}))
	defer server.Close()
	t.Setenv("TOASTY_API_URL", server.URL)
	config := fullConfig(server.URL)
	agent := "agent"
	first, err := mintAgentToken(t.Context(), config, "owner", "repo", &agent, "push")
	if err != nil || first != fixtureAgentToken {
		t.Fatal("mint failed", err)
	}
	if second, err := mintAgentToken(t.Context(), config, "owner", "repo", &agent, "push"); err == nil || second != "" || calls.Load() != 2 {
		t.Fatal("minted token was cached or revocation fell back")
	}
}

func TestUnsafeMintResponsesAndRedirectsNeverEmitCredentials(t *testing.T) {
	isolatedConfig(t)
	var targetCalls atomic.Int64
	target := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		targetCalls.Add(1)
		io.WriteString(writer, `{"accessToken":"foreign-token"}`)
	}))
	defer target.Close()
	agent := "agent"
	for _, scenario := range []string{"empty", "newline", "missing", "wrong-type", "duplicate", "reflected-error", "redirect"} {
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			switch scenario {
			case "empty":
				io.WriteString(writer, `{"accessToken":""}`)
			case "newline":
				io.WriteString(writer, `{"accessToken":"token\npassword=human-fallback"}`)
			case "missing":
				io.WriteString(writer, `{}`)
			case "wrong-type":
				io.WriteString(writer, `{"accessToken":7}`)
			case "duplicate":
				io.WriteString(writer, `{"accessToken":"a","accessToken":"b"}`)
			case "reflected-error":
				writer.WriteHeader(403)
				io.WriteString(writer, `{"error_description":"fixture-lineage was refused"}`)
			case "redirect":
				http.Redirect(writer, request, target.URL, http.StatusTemporaryRedirect)
			}
		}))
		t.Setenv("TOASTY_API_URL", server.URL)
		token, err := mintAgentToken(t.Context(), fullConfig(server.URL), "owner", "repo", &agent, "push")
		server.Close()
		if err == nil || token != "" || strings.Contains(err.Error(), "fixture-lineage") || strings.Contains(err.Error(), "human-fallback") {
			t.Fatal("mint response failed open or exposed secrets", scenario, err)
		}
	}
	if targetCalls.Load() != 0 {
		t.Fatal("scoped mint followed a redirect")
	}
}

func TestMintCancellationAndEarlyHostRejection(t *testing.T) {
	isolatedConfig(t)
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) { close(started); <-request.Context().Done() }))
	defer server.Close()
	config := fullConfig(server.URL)
	t.Setenv("TOASTY_API_URL", server.URL)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := mintAgentToken(ctx, config, "owner", "repo", nil, "push"); done <- err }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("mint did not start")
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("canceled mint succeeded")
		}
	case <-time.After(time.Second):
		t.Fatal("mint ignored cancellation")
	}
}
