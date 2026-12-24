package cmd

import (
	"encoding/json"
	"fmt"

	"goforj.dev/command"
	"goforj.dev/str/v3"

	"example.com/mvpci/internal/runtime"
)

// ResourceDescription identifies an App-owned durable resource without exposing secret values.
type ResourceDescription struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Name       string   `json:"name"`
	Driver     string   `json:"driver"`
	ConfigKeys []string `json:"config_keys"`
	IsDefault  bool     `json:"is_default"`
}

// ResourcesDescription is the stable resource discovery contract consumed by operator tooling.
type ResourcesDescription struct {
	Version   int                   `json:"version"`
	App       string                `json:"app"`
	Resources []ResourceDescription `json:"resources"`
}

// ResourcesCmd describes App-owned resources as secret-free JSON.
type ResourcesCmd struct {
	JSON bool
}

// NewResourcesCmd creates a resource description command.
func NewResourcesCmd() *ResourcesCmd { return &ResourcesCmd{} }

// Define declares CLI metadata for the resource description command.
func (c *ResourcesCmd) Define(cmd *command.Command) {
	cmd.Name("resources:describe").Summary("Describe app resources for operator tooling")
	cmd.Flag(&c.JSON).Help("Print the versioned machine-readable contract")
}

// Run prints the App resource contract as JSON.
func (*ResourcesCmd) Run() error {
	contract := ResourcesDescription{Version: 1, App: runtime.CurrentApp().Name}
	for _, database := range runtime.DiscoverDatabaseInstances() {
		contract.Resources = append(contract.Resources, ResourceDescription{
			ID: "db." + database.Name, Kind: "database", Name: database.Name,
			Driver: database.Driver, ConfigKeys: databaseConfigKeys(database.Name), IsDefault: database.IsDefault,
		})
	}
	data, err := json.MarshalIndent(contract, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

// databaseConfigKeys returns names of environment keys used by one database.
func databaseConfigKeys(name string) []string {
	prefix := "DB"
	if name != "default" {
		prefix += "_" + resourceEnvName(name)
	}
	return []string{prefix + "_DRIVER", prefix + "_DSN", prefix + "_HOST", prefix + "_PORT", prefix + "_DATABASE", prefix + "_USERNAME", prefix + "_PASSWORD"}
}

// resourceEnvName converts a resource name to the generated environment convention.
func resourceEnvName(name string) string {
	return str.Of(name).
		ReplaceAll("-", "_").
		ReplaceAll(" ", "_").
		ReplaceAll(".", "_").
		ToUpper().
		String()
}
