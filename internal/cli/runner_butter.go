package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// runnerButter is how a job on a butter repository is checked out: a
// read-only job key and the pinned butter build to use (toasty.sh D262).
type runnerButter struct {
	URL        string           `json:"url"`
	PrivateKey string           `json:"privateKey"`
	PublicKey  string           `json:"publicKey"`
	Tool       runnerButterTool `json:"tool"`
}

type runnerButterTool struct {
	SHA256 string `json:"sha256"`
	URL    string `json:"url"`
}

var (
	runnerButterKeyLine = regexp.MustCompile(`^ssh-ed25519 [A-Za-z0-9+/]+={0,2}$`)
	runnerSHA256        = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

const runnerButterPrivateKeyHeader = "-----BEGIN OPENSSH PRIVATE KEY-----\n"

// trustedRunnerURL reports whether a URL belongs to the API's environment:
// toasty.sh's or toasty.codes's hosts, or loopback for a local API.
func trustedRunnerURL(raw, apiOrigin string, hosts ...string) bool {
	target, err := url.Parse(raw)
	if err != nil || target.User != nil || target.RawQuery != "" || target.ForceQuery || strings.Contains(raw, "#") {
		return false
	}
	api, err := url.Parse(apiOrigin)
	if err != nil {
		return false
	}
	apiHost, host := strings.ToLower(api.Hostname()), strings.ToLower(target.Hostname())
	if apiHost == "localhost" || apiHost == "127.0.0.1" || strings.HasSuffix(apiHost, ".localhost") {
		return target.Scheme == "http" && (host == "127.0.0.1" || host == "localhost") || target.Scheme == "https" && host == apiHost
	}
	if target.Scheme != "https" || target.Port() != "" && target.Port() != "443" || api.Scheme != "https" {
		return false
	}
	for _, allowed := range hosts {
		if host == allowed {
			return true
		}
	}
	return false
}

func validRunnerButter(butter runnerButter, apiOrigin string) bool {
	var butterHosts, apiHosts []string
	switch host := strings.ToLower(hostOf(apiOrigin)); host {
	case "api.toasty.sh":
		butterHosts, apiHosts = []string{"btr.toasty.sh"}, []string{"api.toasty.sh"}
	case "api.toasty.codes":
		butterHosts, apiHosts = []string{"btr.toasty.codes"}, []string{"api.toasty.codes"}
	}
	return trustedRunnerURL(butter.URL, apiOrigin, butterHosts...) && !strings.HasSuffix(butter.URL, ".git") &&
		strings.HasPrefix(butter.PrivateKey, runnerButterPrivateKeyHeader) && len(butter.PrivateKey) < 4096 &&
		runnerButterKeyLine.MatchString(butter.PublicKey) && runnerSHA256.MatchString(butter.Tool.SHA256) &&
		trustedRunnerURL(butter.Tool.URL, apiOrigin, apiHosts...)
}

func hostOf(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return parsed.Hostname()
}

// runnerButterBinary returns the pinned butter for linux x86_64, downloaded
// once and checked against its SHA-256, or butter from PATH elsewhere.
func runnerButterBinary(ctx context.Context, tool runnerButterTool) (string, error) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		path, err := exec.LookPath("butter")
		if err != nil {
			return "", errors.New("install butter to check out repositories on butter")
		}
		return path, nil
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	directory := filepath.Join(cache, "toasty", "butter-tools")
	path := filepath.Join(directory, tool.SHA256)
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
		return path, nil
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		return "", err
	}
	bounded, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	request, err := http.NewRequestWithContext(bounded, http.MethodGet, tool.URL, nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("unable to download butter: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unable to download butter (HTTP %d)", response.StatusCode)
	}
	temporary, err := os.CreateTemp(directory, "download-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(temporary.Name())
	digest := sha256.New()
	_, err = io.Copy(io.MultiWriter(temporary, digest), io.LimitReader(response.Body, 256<<20))
	if closeErr := temporary.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", fmt.Errorf("unable to download butter: %w", err)
	}
	if hex.EncodeToString(digest.Sum(nil)) != tool.SHA256 {
		return "", errors.New("the downloaded butter doesn't match its pinned SHA-256")
	}
	if err := os.Chmod(temporary.Name(), 0755); err != nil {
		return "", err
	}
	if err := os.Rename(temporary.Name(), path); err != nil {
		return "", err
	}
	return path, nil
}

// runnerButterCheckout clones the job's repository with butter into
// root/source and checks out the job's commit, with the job key held by an
// ssh-agent that lives only for the checkout.
func runnerButterCheckout(ctx context.Context, job runnerAssignment, root string) error {
	butter, err := runnerButterBinary(ctx, job.Butter.Tool)
	if err != nil {
		return err
	}
	keys, err := os.MkdirTemp(root, ".butter-checkout-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(keys)
	config := filepath.Join(keys, "config", "butter")
	if err := os.MkdirAll(config, 0700); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(keys, "home"), 0700); err != nil {
		return err
	}
	files := map[string]string{
		filepath.Join(keys, "key"):           job.Butter.PrivateKey,
		filepath.Join(keys, "key.pub"):       job.Butter.PublicKey + "\n",
		filepath.Join(config, "butter.toml"): fmt.Sprintf("[user]\nname = \"toasty.sh workflow\"\nemail = \"workflow@toasty.sh\"\n\n[sync]\nkey = %q\n", filepath.Join(keys, "key.pub")),
	}
	for path, contents := range files {
		if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
			return err
		}
	}
	socket := filepath.Join(keys, "agent.sock")
	agent, err := runnerProcess("ssh-agent", []string{"-D", "-a", socket})
	if err != nil {
		return fmt.Errorf("unable to start ssh-agent: %s", processError(err))
	}
	agent.Env = runnerEnvironment(nil)
	if err := agent.Start(); err != nil {
		return fmt.Errorf("unable to start ssh-agent: %s", processError(err))
	}
	defer func() {
		agent.Process.Kill()
		agent.Wait()
	}()
	environment := map[string]string{"HOME": filepath.Join(keys, "home"), "XDG_CONFIG_HOME": filepath.Join(keys, "config"), "SSH_AUTH_SOCK": socket}
	for wait := 0; wait < 50; wait++ {
		if _, err := os.Stat(socket); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	steps := []struct {
		name string
		args []string
		dir  string
		fail string
	}{
		{"ssh-add", []string{"-q", filepath.Join(keys, "key")}, root, "unable to load the job key"},
		{butter, []string{"clone", job.Butter.URL, "source"}, root, "unable to fetch the exact commit"},
		{butter, []string{"new", "-r", job.CommitOID}, filepath.Join(root, "source"), "exact commit is unavailable"},
	}
	for _, step := range steps {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var child *exec.Cmd
		if filepath.IsAbs(step.name) {
			child = &exec.Cmd{Path: step.name, Args: append([]string{"butter"}, step.args...)}
			isolateRunnerProcess(child)
		} else if child, err = runnerProcess(step.name, step.args); err != nil {
			return fmt.Errorf("%s: %s", step.fail, processError(err))
		}
		child.Dir, child.Env = step.dir, runnerEnvironment(environment)
		if err := child.Start(); err != nil {
			return fmt.Errorf("%s: %s", step.fail, processError(err))
		}
		bounded, cancel := context.WithTimeout(ctx, runnerStepTimeout)
		code, completed := waitRunnerProcess(bounded, child)
		cancel()
		if !completed || code != 0 {
			return errors.New(step.fail)
		}
	}
	return nil
}
