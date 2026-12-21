package cli

import (
	"os/exec"
	"strings"
)

// butterOriginForAPI is the butter host for the effective API (toasty.sh
// D263): staging's for api.toasty.codes, local toastd for a local API,
// otherwise production.
func butterOriginForAPI(api string) string {
	switch trimmed := strings.TrimRight(api, "/"); {
	case trimmed == "https://api.toasty.codes" || trimmed == "https://api.toasty.codes:443":
		return "https://btr.toasty.codes"
	case localAPI(trimmed):
		return "http://127.0.0.1:7700"
	default:
		return "https://btr.toasty.sh"
	}
}

func localAPI(api string) bool {
	host := strings.ToLower(hostOf(api))
	return host == "localhost" || host == "127.0.0.1" || strings.HasSuffix(host, ".localhost")
}

func repositoryProcess(name string, args []string) (*exec.Cmd, error) {
	path, err := lookupExecutable(name)
	if err != nil {
		return nil, err
	}
	return &exec.Cmd{Path: path, Args: append([]string{name}, args...)}, nil
}
