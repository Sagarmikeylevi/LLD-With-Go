package configurationmanager

import (
	"os"
	"sync"
	"testing"
)

// resetSingleton resets package-level state between tests.
// Only possible because tests are in the same package (white-box testing).
func resetSingleton() {
	cfg = nil
	once = sync.Once{}
}

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	t.Cleanup(func() { os.Remove(f.Name()) })
	if _, err := f.WriteString(content); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	f.Close()
	return f.Name()
}

func TestInitConfig_PopulatesFields(t *testing.T) {
	resetSingleton()

	path := writeTempConfig(t, `{"DBHost":"localhost","DBPort":5432,"LogLevel":"info","MaxRetries":3}`)

	if err := InitConfig(path); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	c := GetConfig()
	if c.DBHost != "localhost" {
		t.Errorf("DBHost: got %q, want %q", c.DBHost, "localhost")
	}
	if c.DBPort != 5432 {
		t.Errorf("DBPort: got %d, want %d", c.DBPort, 5432)
	}
	if c.LogLevel != "info" {
		t.Errorf("LogLevel: got %q, want %q", c.LogLevel, "info")
	}
	if c.MaxRetries != 3 {
		t.Errorf("MaxRetries: got %d, want %d", c.MaxRetries, 3)
	}
}

func TestGetConfig_ReturnsSamePointer(t *testing.T) {
	resetSingleton()

	path := writeTempConfig(t, `{"DBHost":"localhost","DBPort":5432,"LogLevel":"info","MaxRetries":3}`)
	if err := InitConfig(path); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	c1 := GetConfig()
	c2 := GetConfig()

	if c1 != c2 {
		t.Errorf("GetConfig returned different pointers: %p vs %p", c1, c2)
	}
}

func TestGetConfig_PanicsBeforeInit(t *testing.T) {
	resetSingleton()

	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic but did not get one")
		}
	}()

	GetConfig()
}

func TestInitConfig_SubsequentCallsAreNoOps(t *testing.T) {
	resetSingleton()

	first := writeTempConfig(t, `{"DBHost":"first-host","DBPort":1111,"LogLevel":"debug","MaxRetries":1}`)
	second := writeTempConfig(t, `{"DBHost":"second-host","DBPort":2222,"LogLevel":"error","MaxRetries":9}`)

	if err := InitConfig(first); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := InitConfig(second); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	c := GetConfig()
	if c.DBHost != "first-host" {
		t.Errorf("DBHost: got %q, want %q (second InitConfig call should be a no-op)", c.DBHost, "first-host")
	}
}

func TestInitConfig_FileNotFound(t *testing.T) {
	resetSingleton()

	err := InitConfig("/nonexistent/path/config.json")
	if err == nil {
		t.Error("expected error for missing file, got nil")
	}
}

func TestInitConfig_ConcurrentAccess(t *testing.T) {
	resetSingleton()

	path := writeTempConfig(t, `{"DBHost":"localhost","DBPort":5432,"LogLevel":"info","MaxRetries":3}`)

	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			InitConfig(path)
		}()
	}
	wg.Wait()

	c := GetConfig()
	if c == nil {
		t.Fatal("config is nil after concurrent InitConfig calls")
	}
	if c.DBHost != "localhost" {
		t.Errorf("DBHost: got %q, want %q", c.DBHost, "localhost")
	}
}
