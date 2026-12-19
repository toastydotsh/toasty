package cli

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"unicode"
)

func profileAPI(config configuration) string {
	if value := config.stringValue("api_url"); value != nil {
		return strings.TrimRight(*value, "/")
	}
	return "https://api.toasty.sh"
}

func humanCredential(config configuration) (*apiCredential, error) {
	token := config.stringValue("session_token")
	if token == nil {
		return nil, errors.New("not signed in; run `toasty login` and have a human authorize this machine")
	}
	if effectiveAPI(config) != profileAPI(config) {
		return nil, errors.New("profile contains credentials for another API; use a separate TOASTY_CONFIG_DIR")
	}
	return &apiCredential{scheme: "Bearer", secret: *token, scoped: true}, nil
}

// validRecordID accepts the server-issued IDs of machines and jobs.
func validRecordID(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for _, character := range []byte(id) {
		if !(character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' || character == '-') {
			return false
		}
	}
	return true
}

func cleanCredential(value string) bool {
	if len(value) == 0 || len(value) > 64<<10 {
		return false
	}
	for _, character := range value {
		if unicode.IsControl(character) || unicode.IsSpace(character) {
			return false
		}
	}
	return true
}

func redactSecrets(err error, secrets ...string) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	for _, secret := range secrets {
		if secret != "" {
			for _, form := range []string{secret, url.PathEscape(secret), url.QueryEscape(secret)} {
				message = strings.ReplaceAll(message, form, "[redacted]")
			}
		}
	}
	return errors.New(message)
}

func repositorySpec(spec string) (string, string, error) {
	invalid := errors.New("repository must be written as <owner/repo>")
	owner, repo, found := strings.Cut(spec, "/")
	if !found || len(owner) < 2 || len(owner) > 64 || len(repo) < 1 || len(repo) > 128 || repo == "." || repo == ".." {
		return "", "", invalid
	}
	for index, character := range []byte(owner) {
		if !(character >= 'a' && character <= 'z' || character >= '0' && character <= '9' || index > 0 && character == '-') {
			return "", "", invalid
		}
	}
	for index, character := range []byte(repo) {
		if !(character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' || index > 0 && strings.ContainsRune("._-", rune(character))) {
			return "", "", invalid
		}
	}
	return owner, repo, nil
}

// profileSecrets lists every credential stored in the profile, so responses
// that echo one of them can be refused.
func profileSecrets(config configuration, token string) []string {
	secrets := []string{token}
	if value := config.stringValue("session_token"); value != nil {
		secrets = append(secrets, *value)
	}
	var machines []configuration
	_ = json.Unmarshal(config["machines"], &machines)
	for _, machine := range machines {
		if value := machine.stringValue("credential"); value != nil {
			secrets = append(secrets, *value)
		}
	}
	return secrets
}

func privateJSON(value any, secrets []string) bool {
	switch data := value.(type) {
	case string:
		for _, secret := range secrets {
			if secret != "" && (strings.Contains(data, secret) || strings.Contains(data, url.PathEscape(secret)) || strings.Contains(data, url.QueryEscape(secret))) {
				return true
			}
		}
	case []any:
		for _, item := range data {
			if privateJSON(item, secrets) {
				return true
			}
		}
	case map[string]any:
		for key, item := range data {
			if privateJSON(key, secrets) || privateJSON(item, secrets) {
				return true
			}
		}
	}
	return false
}
