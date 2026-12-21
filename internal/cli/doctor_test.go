package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDoctorChecksButter(t *testing.T) {
	goBinary := goBinaryForTests(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"ignored":"fixture-human-session"}`)
	}))
	defer server.Close()
	for scenario, want := range map[string]string{
		"healthy":        "butter    ok",
		"missing-butter": "butter    not installed (toasty.sh repositories use butter)",
		"butter-error":   "butter health check failed",
	} {
		t.Run(scenario, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "profile", "config.json")
			bin := filepath.Join(root, "bin")
			if err := os.MkdirAll(bin, 0700); err != nil {
				t.Fatal(err)
			}
			if scenario != "missing-butter" {
				if runtime.GOOS == "windows" {
					t.Skip("Unix executable fixtures")
				}
				code := "0"
				if scenario == "butter-error" {
					code = "7"
				}
				writeFixture(t, filepath.Join(bin, "butter"), "#!/bin/sh\nprintf 'butter output must not be shown\\n'\nexit "+code+"\n", 0500)
			}
			writeConfigFixture(t, path, fullConfig(server.URL))
			result := invoke(t, goBinary, root, []string{"doctor"}, []string{"TOASTY_CONFIG_DIR=" + filepath.Dir(path), "TOASTY_API_URL=" + server.URL, "PATH=" + bin})
			output := result.Stdout + result.Stderr
			if !strings.Contains(output, want) || strings.Contains(output, "must not be shown") || strings.Contains(output, "fixture-human-session") {
				t.Fatalf("doctor said %q", output)
			}
		})
	}
}
