package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRunnerButterAssignment(t *testing.T) {
	butter := map[string]any{
		"url":        "https://btr.toasty.codes/acme/site",
		"privateKey": runnerButterPrivateKeyHeader + "AAAA\n-----END OPENSSH PRIVATE KEY-----\n",
		"publicKey":  "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIIJ62z2dkwWluDoFVoL4L12ScT+1dBMAplR4IAj1Cbay",
		"tool":       map[string]any{"sha256": strings.Repeat("b", 64), "url": "https://api.toasty.codes/butter-tools/" + strings.Repeat("b", 64)},
	}
	assignment := func(change func(map[string]any)) (runnerAssignment, error) {
		copied := map[string]any{}
		for key, value := range butter {
			copied[key] = value
		}
		change(copied)
		raw, _ := json.Marshal(map[string]any{"id": "job", "assignmentToken": "assignment", "checkoutUrl": "https://btr.toasty.codes/acme/site.git",
			"commitOid": strings.Repeat("a", 64), "scope": "owner", "steps": []any{}, "vcpus": 1, "ramMiB": 256, "butter": copied})
		return decodeRunnerAssignment(raw)
	}
	job, err := assignment(func(map[string]any) {})
	if err != nil || job.Butter == nil || !validRunnerAssignment(job, "https://api.toasty.codes") {
		t.Fatalf("valid butter assignment refused: %v", err)
	}
	if validRunnerAssignment(job, "https://api.toasty.sh") {
		t.Fatal("a staging butter checkout was trusted by production")
	}
	for name, change := range map[string]func(map[string]any){
		"foreign host": func(fields map[string]any) { fields["url"] = "https://git.example/acme/site" },
		"git host":     func(fields map[string]any) { fields["url"] = "https://git.toasty.codes/acme/site" },
		"git URL":      func(fields map[string]any) { fields["url"] = "https://btr.toasty.codes/acme/site.git" },
		"not a key":    func(fields map[string]any) { fields["privateKey"] = "secret" },
		"public key":   func(fields map[string]any) { fields["publicKey"] = "ssh-rsa AAAA" },
		"foreign tool": func(fields map[string]any) {
			fields["tool"] = map[string]any{"sha256": strings.Repeat("b", 64), "url": "https://example.com/butter"}
		},
		"short sha": func(fields map[string]any) {
			fields["tool"] = map[string]any{"sha256": "bb", "url": butter["tool"].(map[string]any)["url"]}
		},
		"plain http":    func(fields map[string]any) { fields["url"] = "http://btr.toasty.codes/acme/site" },
		"unknown field": func(fields map[string]any) { fields["extra"] = true },
	} {
		job, err := assignment(change)
		if err == nil && validRunnerAssignment(job, "https://api.toasty.codes") {
			t.Errorf("accepted %s", name)
		}
	}
	local, err := assignment(func(fields map[string]any) {
		fields["url"] = "http://127.0.0.1:7700/acme/site"
		fields["tool"] = map[string]any{"sha256": strings.Repeat("b", 64), "url": "http://127.0.0.1:8787/butter-tools/" + strings.Repeat("b", 64)}
	})
	local.CheckoutURL = "http://127.0.0.1:7700/acme/site.git"
	if err != nil || !validRunnerAssignment(local, "http://127.0.0.1:8787") {
		t.Fatalf("local butter assignment refused: %v", err)
	}
}
