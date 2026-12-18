package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCloneAndLinkRunButter(t *testing.T) {
	goBinary := goBinaryForTests(t)
	for _, test := range []struct {
		args []string
		want []string
	}{
		{[]string{"clone", "acme/site"}, []string{"clone https://btr.toasty.codes/acme/site site"}},
		{[]string{"clone", "acme/site", "work"}, []string{"clone https://btr.toasty.codes/acme/site work"}},
		{[]string{"clone", "-u", "upstream", "acme/site"}, []string{
			"clone https://btr.toasty.codes/acme/site site",
			"-R site remote add upstream https://btr.toasty.codes/acme/site",
			"-R site fetch upstream",
			"-R site remote remove origin",
		}},
		{[]string{"link", "acme/site"}, []string{"remote add origin https://btr.toasty.codes/acme/site"}},
	} {
		root := t.TempDir()
		bin := filepath.Join(root, "bin")
		log := filepath.Join(root, "calls")
		if err := os.MkdirAll(bin, 0700); err != nil {
			t.Fatal(err)
		}
		writeFixture(t, filepath.Join(bin, "butter"), "#!/bin/sh\necho \"$*\" >> '"+log+"'\n", 0500)
		path := filepath.Join(root, "profile", "config.json")
		writeConfigFixture(t, path, fullConfig("https://api.toasty.codes"))
		result := invoke(t, goBinary, root, test.args, []string{"TOASTY_CONFIG_DIR=" + filepath.Dir(path), "TOASTY_API_URL=https://api.toasty.codes", "PATH=" + bin + ":/usr/bin:/bin"})
		calls, _ := os.ReadFile(log)
		if result.Code != 0 || strings.TrimSpace(string(calls)) != strings.Join(test.want, "\n") {
			t.Fatalf("%v: code %d, calls %q, stderr %q", test.args, result.Code, calls, result.Stderr)
		}
	}
	for _, args := range [][]string{{"clone", "--jj", "acme/site"}, {"clone", "-u", "-bad", "acme/site"}, {"link"}} {
		root := t.TempDir()
		path := filepath.Join(root, "profile", "config.json")
		writeConfigFixture(t, path, fullConfig("https://api.toasty.codes"))
		if result := invoke(t, goBinary, root, args, []string{"TOASTY_CONFIG_DIR=" + filepath.Dir(path)}); result.Code == 0 {
			t.Fatalf("%v succeeded", args)
		}
	}
}
