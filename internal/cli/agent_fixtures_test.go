package cli

import (
	"encoding/json"
	"testing"
)

const fixtureAgentToken = "fixture-minted-agent-token"

func changeGrants(t *testing.T, config configuration, update func([]agentGrant) []agentGrant) {
	t.Helper()
	var grants []agentGrant
	if err := json.Unmarshal(config["agent_grants"], &grants); err != nil {
		t.Fatal(err)
	}
	config["agent_grants"], _ = json.Marshal(update(grants))
}
