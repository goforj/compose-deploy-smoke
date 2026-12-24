package runtime

import (
	"testing"
)

func TestAppMetadataUsesDeterministicDefaults(t *testing.T) {
	app := App("app")
	if app.Index != 0 || app.HTTPPort != 3000 || app.RuntimeBase != 10000 {
		t.Fatalf("app defaults = index %d http %d runtime %d", app.Index, app.HTTPPort, app.RuntimeBase)
	}
}

// TestAppMetadataUsesPerAppComponents verifies process selection retains each App's compiled capabilities.
func TestAppMetadataUsesPerAppComponents(t *testing.T) {
	if got, want := App("app").Components, (AppComponents{
		CLI:              false,
		DemoApp:          false,
		Mail:             false,
		Auth:             false,
		OAuth:            false,
		WebAPI:           true,
		WebUI:            false,
		Metrics:          false,
		Observability:    false,
		Grafana:          false,
		Docker:           true,
		DatabaseMySQL:    false,
		DatabasePostgres: false,
		DatabaseSQLite:   false,
		Scheduler:        false,
		Cache:            false,
		Jobs:             false,
	}); got != want {
		t.Fatalf("App app components = %#v, want %#v", got, want)
	}
}

func TestAppPortResolutionUsesAppScopedOverrides(t *testing.T) {
	t.Setenv("FORJ_APP", "app")
	t.Setenv("PORT", "3100")
	t.Setenv("METRICS_PORT", "11000")
	t.Setenv("SCHEDULER_METRICS_PORT", "11001")

	if got := HTTPPort(); got != "3100" {
		t.Fatalf("default HTTP port = %q", got)
	}
	if got := MetricsPort(); got != "11000" {
		t.Fatalf("default metrics port = %q", got)
	}
	if got := SchedulerMetricsPort(); got != "11001" {
		t.Fatalf("default scheduler metrics port = %q", got)
	}
}

func TestDatabaseDiscoveryIgnoresDriverHelperDatabaseKeys(t *testing.T) {
	t.Setenv("DB_DRIVER", "mysql")
	t.Setenv("DB_DATABASE", "db")
	t.Setenv("DB_SQLITE_DATABASE", "./_data/sqlite/app.db")

	instances := DiscoverDatabaseInstances()
	if len(instances) != 1 {
		t.Fatalf("database instances = %#v, want only default", instances)
	}
	if instances[0].Name != "default" || instances[0].Driver != "mysql" {
		t.Fatalf("default database instance = %#v, want mysql default", instances[0])
	}
}

// TestDatabaseDiscoveryKeepsMultiwordNamedConnections verifies scoped discovery preserves complete child names.
func TestDatabaseDiscoveryKeepsMultiwordNamedConnections(t *testing.T) {
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("DB_REPORTING_ARCHIVE_DRIVER", "postgres")

	for _, instance := range DiscoverDatabaseInstances() {
		if instance.Name == "reporting_archive" && instance.Driver == "postgres" {
			return
		}
	}
	t.Fatalf("database instances = %#v, want reporting_archive postgres instance", DiscoverDatabaseInstances())
}
