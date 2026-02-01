package bootnodoor

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ethpandaops/cartographoor/pkg/discovery"
	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"

	"github.com/ethpandaops/mcp/pkg/plugin"
	"github.com/ethpandaops/mcp/pkg/resource"
	"github.com/ethpandaops/mcp/pkg/types"
)

// Plugin implements the plugin.Plugin interface for Bootnodoor bootnode discovery.
type Plugin struct {
	cfg                 Config
	cartographoorClient resource.CartographoorClient
	log                 logrus.FieldLogger
}

// New creates a new Bootnodoor plugin.
func New() *Plugin {
	return &Plugin{}
}

func (p *Plugin) Name() string { return "bootnodoor" }

// DefaultEnabled implements plugin.DefaultEnabled.
// Bootnodoor is enabled by default since it requires no configuration.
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

// findBootnodoorURL searches for a bootnodoor URL in network links.
func findBootnodoorURL(links []discovery.Link) string {
	for _, link := range links {
		if strings.Contains(strings.ToLower(link.Title), "bootnodoor") ||
			strings.Contains(strings.ToLower(link.URL), "bootnodoor") {
			return link.URL
		}
	}
	return ""
}

// SandboxEnv returns environment variables for the sandbox.
// Returns ETHPANDAOPS_BOOTNODOOR_NETWORKS with network->URL mapping from cartographoor.
func (p *Plugin) SandboxEnv() (map[string]string, error) {
	if !p.cfg.IsEnabled() {
		return nil, nil
	}

	if p.cartographoorClient == nil {
		// Cartographoor client not yet set - return empty.
		// This will be populated after SetCartographoorClient is called.
		return nil, nil
	}

	// Build network -> Bootnodoor URL mapping from cartographoor data.
	networks := p.cartographoorClient.GetActiveNetworks()
	bootnodoorNetworks := make(map[string]string, len(networks))

	for name, network := range networks {
		if url := findBootnodoorURL(network.Links); url != "" {
			bootnodoorNetworks[name] = url
		}
	}

	if len(bootnodoorNetworks) == 0 {
		return nil, nil
	}

	networksJSON, err := json.Marshal(bootnodoorNetworks)
	if err != nil {
		return nil, fmt.Errorf("marshaling bootnodoor networks: %w", err)
	}

	return map[string]string{
		"ETHPANDAOPS_BOOTNODOOR_NETWORKS": string(networksJSON),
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
		"bootnodoor": {
			Description: "Query Bootnodoor bootnode discovery service and generate deep links",
			Functions: map[string]types.FunctionDoc{
				"list_networks":   {Signature: "list_networks() -> list[dict]", Description: "List networks with Bootnodoor services"},
				"get_base_url":    {Signature: "get_base_url(network) -> str", Description: "Get Bootnodoor base URL for a network"},
				"get_enr":         {Signature: "get_enr(network) -> str", Description: "Get local ENR in base64 format"},
				"get_enode":       {Signature: "get_enode(network) -> str", Description: "Get local enode URL (EL format)"},
				"list_el_nodes":   {Signature: "list_el_nodes(network) -> list[dict]", Description: "List execution layer nodes"},
				"list_cl_nodes":   {Signature: "list_cl_nodes(network) -> list[dict]", Description: "List consensus layer nodes"},
				"link_bootnodoor": {Signature: "link_bootnodoor(network) -> str", Description: "Deep link to Bootnodoor dashboard"},
				"link_el_nodes":   {Signature: "link_el_nodes(network) -> str", Description: "Deep link to EL nodes page"},
				"link_cl_nodes":   {Signature: "link_cl_nodes(network) -> str", Description: "Deep link to CL nodes page"},
			},
		},
	}
}

func (p *Plugin) GettingStartedSnippet() string {
	if !p.cfg.IsEnabled() {
		return ""
	}

	return `## Bootnodoor Bootnode Discovery

Query the Bootnodoor bootnode discovery service for execution layer (EL) and 
consensus layer (CL) nodes. Generate deep links to view bootnode information 
in the Bootnodoor web UI.

` + "```python" + `
from ethpandaops import bootnodoor

# List networks with Bootnodoor services
networks = bootnodoor.list_networks()

# Get ENR for a network's bootnode
enr = bootnodoor.get_enr("holesky")
print(f"Bootnode ENR: {enr}")

# Get deep link to Bootnodoor dashboard
link = bootnodoor.link_bootnodoor("holesky")
print(f"View in Bootnodoor: {link}")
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
	p.log = log.WithField("plugin", "bootnodoor")
}

// RegisterResources is a no-op since Bootnodoor uses networks:// resources.
func (p *Plugin) RegisterResources(_ logrus.FieldLogger, _ plugin.ResourceRegistry) error {
	return nil
}

func (p *Plugin) Start(_ context.Context) error { return nil }

func (p *Plugin) Stop(_ context.Context) error { return nil }
