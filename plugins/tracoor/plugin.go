package tracoor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"

	"github.com/ethpandaops/mcp/pkg/plugin"
	"github.com/ethpandaops/mcp/pkg/resource"
	"github.com/ethpandaops/mcp/pkg/types"
)

// Plugin implements the plugin.Plugin interface for Tracoor debugging data aggregator.
type Plugin struct {
	cfg                 Config
	cartographoorClient resource.CartographoorClient
	log                 logrus.FieldLogger
}

// New creates a new Tracoor plugin.
func New() *Plugin {
	return &Plugin{}
}

func (p *Plugin) Name() string { return "tracoor" }

// DefaultEnabled implements plugin.DefaultEnabled.
// Tracoor is enabled by default since it requires no configuration.
func (p *Plugin) DefaultEnabled() bool { return true }

func (p *Plugin) Init(rawConfig []byte) error {
	if len(rawConfig) == 0 {
		// No config provided, use defaults (enabled = true).
		return nil
	}

	return yaml.Unmarshal(rawConfig, &p.cfg)
}

func (p *Plugin) ApplyDefaults() {
	// Defaults are handled by Config.IsEnabled().
}

func (p *Plugin) Validate() error {
	// No validation needed - config is minimal.
	return nil
}

// SandboxEnv returns environment variables for the sandbox.
// Returns ETHPANDAOPS_TRACOOR_NETWORKS with network->URL mapping from cartographoor.
func (p *Plugin) SandboxEnv() (map[string]string, error) {
	if !p.cfg.IsEnabled() {
		return nil, nil
	}

	if p.cartographoorClient == nil {
		// Cartographoor client not yet set - return empty.
		// This will be populated after SetCartographoorClient is called.
		return nil, nil
	}

	// Build network -> Tracoor URL mapping from cartographoor data.
	networks := p.cartographoorClient.GetActiveNetworks()
	tracoorNetworks := make(map[string]string, len(networks))

	for name, network := range networks {
		if network.ServiceURLs != nil && network.ServiceURLs.Tracoor != "" {
			tracoorNetworks[name] = network.ServiceURLs.Tracoor
		}
	}

	if len(tracoorNetworks) == 0 {
		return nil, nil
	}

	networksJSON, err := json.Marshal(tracoorNetworks)
	if err != nil {
		return nil, fmt.Errorf("marshaling tracoor networks: %w", err)
	}

	return map[string]string{
		"ETHPANDAOPS_TRACOOR_NETWORKS": string(networksJSON),
	}, nil
}

// DatasourceInfo returns empty since networks are the datasources,
// and those come from cartographoor.
func (p *Plugin) DatasourceInfo() []types.DatasourceInfo {
	return nil
}

func (p *Plugin) Examples() map[string]types.ExampleCategory {
	if !p.cfg.IsEnabled() {
		return nil
	}

	result := make(map[string]types.ExampleCategory, len(queryExamples))
	for k, v := range queryExamples {
		result[k] = v
	}

	return result
}

func (p *Plugin) PythonAPIDocs() map[string]types.ModuleDoc {
	if !p.cfg.IsEnabled() {
		return nil
	}

	return map[string]types.ModuleDoc{
		"tracoor": {
			Description: "Query Tracoor Ethereum debugging data aggregator for beacon states, blocks, traces, and bad blocks",
			Functions: map[string]types.FunctionDoc{
				"list_networks":                       {Signature: "list_networks() -> list[dict]", Description: "List networks with Tracoor instances"},
				"get_base_url":                        {Signature: "get_base_url(network) -> str", Description: "Get Tracoor base URL for a network"},
				"list_beacon_states":                  {Signature: "list_beacon_states(network, **filters) -> list[dict]", Description: "List beacon states with optional filters"},
				"count_beacon_states":                 {Signature: "count_beacon_states(network, **filters) -> int", Description: "Count beacon states matching filters"},
				"list_beacon_blocks":                  {Signature: "list_beacon_blocks(network, **filters) -> list[dict]", Description: "List beacon blocks with optional filters"},
				"count_beacon_blocks":                 {Signature: "count_beacon_blocks(network, **filters) -> int", Description: "Count beacon blocks matching filters"},
				"list_beacon_bad_blocks":              {Signature: "list_beacon_bad_blocks(network, **filters) -> list[dict]", Description: "List beacon bad blocks with optional filters"},
				"count_beacon_bad_blocks":             {Signature: "count_beacon_bad_blocks(network, **filters) -> int", Description: "Count beacon bad blocks matching filters"},
				"list_beacon_bad_blobs":               {Signature: "list_beacon_bad_blobs(network, **filters) -> list[dict]", Description: "List beacon bad blobs with optional filters"},
				"count_beacon_bad_blobs":              {Signature: "count_beacon_bad_blobs(network, **filters) -> int", Description: "Count beacon bad blobs matching filters"},
				"list_execution_block_traces":         {Signature: "list_execution_block_traces(network, **filters) -> list[dict]", Description: "List execution block traces with optional filters"},
				"count_execution_block_traces":        {Signature: "count_execution_block_traces(network, **filters) -> int", Description: "Count execution block traces matching filters"},
				"list_execution_bad_blocks":           {Signature: "list_execution_bad_blocks(network, **filters) -> list[dict]", Description: "List execution bad blocks with optional filters"},
				"count_execution_bad_blocks":          {Signature: "count_execution_bad_blocks(network, **filters) -> int", Description: "Count execution bad blocks matching filters"},
				"link_beacon_state":                   {Signature: "link_beacon_state(network, id) -> str", Description: "Deep link to beacon state"},
				"link_beacon_block":                   {Signature: "link_beacon_block(network, id) -> str", Description: "Deep link to beacon block"},
				"link_beacon_bad_block":               {Signature: "link_beacon_bad_block(network, id) -> str", Description: "Deep link to beacon bad block"},
				"link_beacon_bad_blob":                {Signature: "link_beacon_bad_blob(network, id) -> str", Description: "Deep link to beacon bad blob"},
				"link_execution_block_trace":          {Signature: "link_execution_block_trace(network, id) -> str", Description: "Deep link to execution block trace"},
				"link_execution_bad_block":            {Signature: "link_execution_bad_block(network, id) -> str", Description: "Deep link to execution bad block"},
			},
		},
	}
}

func (p *Plugin) GettingStartedSnippet() string {
	if !p.cfg.IsEnabled() {
		return ""
	}

	return `## Tracoor Debugging Data Aggregator

Query Tracoor for Ethereum debugging data including beacon states, blocks, execution traces, and bad blocks.
Generate deep links to view data in the Tracoor web UI.

` + "```python" + `
from ethpandaops import tracoor

# List networks with Tracoor instances
networks = tracoor.list_networks()

# Get recent beacon bad blocks for a network
bad_blocks = tracoor.list_beacon_bad_blocks("holesky", limit=10)
for block in bad_blocks:
    print(f"Bad block at slot {block['slot']}: {block['block_root']}")

# Get execution block traces
traces = tracoor.list_execution_block_traces("mainnet", limit=5)

# Generate deep links
link = tracoor.link_beacon_bad_block("holesky", block['id'])
print(f"View in Tracoor: {link}")
` + "```" + `
`
}

// SetCartographoorClient implements plugin.CartographoorAware.
// This is called by the builder to inject the cartographoor client.
func (p *Plugin) SetCartographoorClient(client any) {
	if c, ok := client.(resource.CartographoorClient); ok {
		p.cartographoorClient = c
	}
}

// SetLogger sets the logger for the plugin.
func (p *Plugin) SetLogger(log logrus.FieldLogger) {
	p.log = log.WithField("plugin", "tracoor")
}

// RegisterResources is a no-op since Tracoor uses networks:// resources.
func (p *Plugin) RegisterResources(_ logrus.FieldLogger, _ plugin.ResourceRegistry) error {
	return nil
}

func (p *Plugin) Start(_ context.Context) error { return nil }

func (p *Plugin) Stop(_ context.Context) error { return nil }
