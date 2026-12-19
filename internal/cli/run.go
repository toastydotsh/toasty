// Package cli contains the Go migration of the toasty command-line client.
package cli

import (
	"fmt"
	"io"
	"runtime"
)

const cliHelp = `toasty: the toasty.sh command line (also installed as tsy)

  login                    authorize this machine
  logout                   revoke the local session
  whoami                   show the signed-in account
  repo view <owner/repo>   show repository metadata
  repo create [options] <[owner/]name>  create a repository
  machine enroll [options] enroll with a setup key or owner session
  machine run <id>        send heartbeats in the foreground
  machine heartbeat <id>  send one heartbeat
  workflow check [file]   validate local workflow plans
  deployment <command>   configure, approve and inspect native deployments
  secret set <name> --owner <owner> | --repo <owner/repo>  create or replace a workflow secret
  doctor                   check API and authentication
  version                  print version

Repository creation options:
      --public / --private        set visibility (default: private)
      --json                      print the API response as JSON
`

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	command := "help"
	if len(args) != 0 {
		command = args[0]
	}
	switch command {
	case "machine":
		return machineCommand(args[1:], stdin, stdout, stderr)
	case "doctor":
		return doctor(stdout)
	case "deployment":
		return runDeployment(args[1:], stdin, stdout)
	case "secret":
		return secretCommand(args[1:], stdin, stdout)
	case "repo":
		return repositoryCommand(args[1:], stdout, stderr)
	case "login":
		return login(stdin, stdout, stderr)
	case "version", "--version", "-V":
		_, err := fmt.Fprintln(stdout, "toasty", Version)
		return err
	case "workflow":
		return runWorkflow(args[1:], stdin, stdout, stderr)
	case "whoami":
		return whoami(stdout)
	case "logout":
		return logout(stdout, stderr)
	case "help", "--help", "-h":
		path := "~/.config/toasty/config.json"
		if runtime.GOOS == "windows" {
			path = `%APPDATA%\toasty\config.json`
		}
		_, err := fmt.Fprintf(stdout, "%s\nConfiguration: %s (or $XDG_CONFIG_HOME/toasty/config.json; an existing co directory is reused).\nSet TOASTY_CONFIG_DIR to override only the CLI configuration directory.\nEnvironment: TOASTY_API_URL overrides https://api.toasty.sh.\n", cliHelp, path)
		return err
	default:
		return fmt.Errorf("unknown command %q (try: toasty help)", command)
	}
}
