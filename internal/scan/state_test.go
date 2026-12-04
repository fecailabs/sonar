package scan

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/fecailabs/sonar/internal/probe"
)

func TestStateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state")
	store := newStateStore(path)
	store.record("example.com", "1.2.3.4", 80, true, probe.Service{Name: "http", Version: "1.1"})
	store.record("example.com", "1.2.3.4", 81, false, probe.Service{})
	store.close()

	done, found := loadState(path)
	if !done[probeKey("1.2.3.4", 80)] || !done[probeKey("1.2.3.4", 81)] {
		t.Fatalf("expected both probes marked done: %+v", done)
	}
	if len(found) != 1 || found[0].Port != 80 || found[0].Service.Name != "http" {
		t.Fatalf("expected one open result with service, got %+v", found)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("state file missing: %v", err)
	}
}
