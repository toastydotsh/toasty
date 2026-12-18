package cli

import (
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// toasty.sh hosts butter only (toasty.sh D261): clone and link run butter
// against the environment's butter origin, and butter signs in with the SSH
// keys people add under Settings > Security > SSH keys.

type repositoryCloneCommand struct {
	Spec, Remote string
	Directory    *string
}

// butterOriginForAPI is the butter host for the effective API: staging's for
// api.toasty.codes, local toastd for a local API, otherwise production.
func butterOriginForAPI(api string) string {
	switch trimmed := strings.TrimRight(api, "/"); {
	case trimmed == "https://api.toasty.codes" || trimmed == "https://api.toasty.codes:443":
		return "https://git.toasty.codes"
	case localAPI(trimmed):
		return "http://127.0.0.1:7700"
	default:
		return "https://git.toasty.sh"
	}
}

func localAPI(api string) bool {
	host := strings.ToLower(hostOf(api))
	return host == "localhost" || host == "127.0.0.1" || strings.HasSuffix(host, ".localhost")
}

func parseRepositoryClone(args []string, clone bool) (repositoryCloneCommand, error) {
	command := repositoryCloneCommand{Remote: "origin"}
	name, usage := "link", "usage: toasty link [-u <name>] <owner/repo>"
	if clone {
		name, usage = "clone", "usage: toasty clone [-u <name>] <owner/repo> [directory]"
	}
	options := true
	var positionals []string
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case options && arg == "--":
			options = false
		case options && (arg == "-u" || arg == "--set-upstream-name"):
			index++
			if index == len(args) {
				return command, fmt.Errorf("%s requires a remote name\n%s", arg, usage)
			}
			command.Remote = args[index]
		case options && strings.HasPrefix(arg, "--set-upstream-name="):
			command.Remote = strings.TrimPrefix(arg, "--set-upstream-name=")
		case options && strings.HasPrefix(arg, "-"):
			return command, fmt.Errorf("unknown %s option %q\n%s", name, arg, usage)
		default:
			positionals = append(positionals, arg)
		}
	}
	maximum := 1
	if clone {
		maximum = 2
	}
	if len(positionals) == 0 || len(positionals) > maximum {
		return command, errors.New(usage)
	}
	if _, _, err := repositorySpec(positionals[0]); err != nil {
		return command, err
	}
	if !validRemoteName(command.Remote) {
		return command, fmt.Errorf("%q is not a valid remote name", command.Remote)
	}
	command.Spec = positionals[0]
	if len(positionals) > 1 {
		command.Directory = &positionals[1]
	}
	return command, nil
}

// validRemoteName applies butter's name rules: those of a bookmark component.
func validRemoteName(name string) bool {
	if name == "" || len(name) > 255 || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "-") ||
		strings.HasSuffix(name, ".") || strings.HasSuffix(name, ".lock") {
		return false
	}
	for _, character := range name {
		if !(character >= 'A' && character <= 'Z' || character >= 'a' && character <= 'z' || character >= '0' && character <= '9' ||
			character == '.' || character == '_' || character == '-') {
			return false
		}
	}
	return true
}

func repositoryClone(args []string, clone bool, stdin io.Reader, stdout, stderr io.Writer) error {
	config, err := loadConfig()
	if err != nil {
		return err
	}
	command, err := parseRepositoryClone(args, clone)
	if err != nil {
		return err
	}
	url := butterOriginForAPI(effectiveAPI(config)) + "/" + command.Spec
	run := func(args []string, action string) error {
		child, err := repositoryProcess("butter", args)
		if err != nil {
			return fmt.Errorf("unable to run butter to %s: %s; install butter first", action, processError(err))
		}
		child.Stdin, child.Stdout, child.Stderr = stdin, stdout, stderr
		if err := child.Run(); err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				return fmt.Errorf("butter failed to %s (%s)", action, processStatus(exit.ProcessState))
			}
			return fmt.Errorf("unable to run butter to %s: %s", action, processError(err))
		}
		return nil
	}
	if !clone {
		return run([]string{"remote", "add", command.Remote, url}, "link repository")
	}
	directory := []string{}
	if command.Directory != nil {
		directory = append(directory, *command.Directory)
	} else {
		_, name, _ := repositorySpec(command.Spec)
		directory = append(directory, name)
	}
	if err := run(append([]string{"clone", url}, directory...), "clone repository"); err != nil {
		return err
	}
	if command.Remote == "origin" {
		return nil
	}
	// butter clone names its remote origin; give it the asked name instead.
	for _, step := range []struct {
		args   []string
		action string
	}{
		{[]string{"-R", directory[0], "remote", "add", command.Remote, url}, "name the remote"},
		{[]string{"-R", directory[0], "fetch", command.Remote}, "fetch from the remote"},
		{[]string{"-R", directory[0], "remote", "remove", "origin"}, "remove the origin remote"},
	} {
		if err := run(step.args, step.action); err != nil {
			return err
		}
	}
	return nil
}

func repositoryProcess(name string, args []string) (*exec.Cmd, error) {
	path, err := lookupExecutable(name)
	if err != nil {
		return nil, err
	}
	return &exec.Cmd{Path: path, Args: append([]string{name}, args...)}, nil
}
