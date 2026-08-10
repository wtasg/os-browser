package config

import (
	"os"
	"path/filepath"
	"testing"
)

func noDotEnv(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "missing.env")
}

func clearAllEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"DATABASE_HOST", "DATABASE_PORT", "DATABASE_NAME",
		"DATABASE_USER", "DATABASE_PASSWORD",
		"SERVER_HOST", "SERVER_PORT",
		"CLIENT_HOST", "CLIENT_PORT",
		"FILESYSTEM_ROOT",
	}
	for _, k := range keys {
		t.Setenv(k, "")
	}
}

func TestDefaults(t *testing.T) {
	clearAllEnv(t)

	cfg, err := LoadFromFile(noDotEnv(t))
	if err != nil {
		t.Fatalf("LoadFromFile: %v", err)
	}

	if cfg.Database.Host != DefaultDatabaseHost {
		t.Errorf("Database.Host = %q, want %q", cfg.Database.Host, DefaultDatabaseHost)
	}
	if cfg.Database.Port != DefaultDatabasePort {
		t.Errorf("Database.Port = %d, want %d", cfg.Database.Port, DefaultDatabasePort)
	}
	if cfg.Server.Port != DefaultServerPort {
		t.Errorf("Server.Port = %d, want %d", cfg.Server.Port, DefaultServerPort)
	}
	if cfg.Client.Port != DefaultClientPort {
		t.Errorf("Client.Port = %d, want %d", cfg.Client.Port, DefaultClientPort)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("os.UserHomeDir: %v", err)
	}
	if cfg.Filesystem.Root != home {
		t.Errorf("Filesystem.Root = %q, want home %q", cfg.Filesystem.Root, home)
	}
}

func TestOverrides(t *testing.T) {
	clearAllEnv(t)

	root := t.TempDir()
	t.Setenv("DATABASE_HOST", "db.example")
	t.Setenv("DATABASE_PORT", "5544")
	t.Setenv("DATABASE_NAME", "mydb")
	t.Setenv("DATABASE_USER", "myuser")
	t.Setenv("DATABASE_PASSWORD", "secret")
	t.Setenv("SERVER_HOST", "10.0.0.1")
	t.Setenv("SERVER_PORT", "26000")
	t.Setenv("CLIENT_HOST", "0.0.0.0")
	t.Setenv("CLIENT_PORT", "26001")
	t.Setenv("FILESYSTEM_ROOT", root)

	cfg, err := LoadFromFile(noDotEnv(t))
	if err != nil {
		t.Fatalf("LoadFromFile: %v", err)
	}

	if cfg.Database.Host != "db.example" || cfg.Database.Port != 5544 {
		t.Errorf("Database = %+v", cfg.Database)
	}
	if cfg.Database.Name != "mydb" || cfg.Database.User != "myuser" || cfg.Database.Password != "secret" {
		t.Errorf("Database credentials = %+v", cfg.Database)
	}
	if cfg.Server.Address() != "10.0.0.1:26000" {
		t.Errorf("Server.Address() = %q", cfg.Server.Address())
	}
	if cfg.Client.Address() != "0.0.0.0:26001" {
		t.Errorf("Client.Address() = %q", cfg.Client.Address())
	}
	if cfg.Filesystem.Root != root {
		t.Errorf("Filesystem.Root = %q, want %q", cfg.Filesystem.Root, root)
	}
}

func TestDotEnvFile(t *testing.T) {
	clearAllEnv(t)

	root := t.TempDir()
	envPath := filepath.Join(t.TempDir(), ".env")
	content := `# comment
DATABASE_HOST=fromfile
DATABASE_PORT=5433
DATABASE_PASSWORD="p@ss word"
FILESYSTEM_ROOT=` + root + `
`
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg, err := LoadFromFile(envPath)
	if err != nil {
		t.Fatalf("LoadFromFile: %v", err)
	}

	if cfg.Database.Host != "fromfile" {
		t.Errorf("Database.Host = %q, want fromfile", cfg.Database.Host)
	}
	if cfg.Database.Port != 5433 {
		t.Errorf("Database.Port = %d, want 5433", cfg.Database.Port)
	}
	if cfg.Database.Password != "p@ss word" {
		t.Errorf("Database.Password = %q, want quoted value", cfg.Database.Password)
	}
	if cfg.Filesystem.Root != root {
		t.Errorf("Filesystem.Root = %q, want %q", cfg.Filesystem.Root, root)
	}
}

func TestEnvOverridesDotEnv(t *testing.T) {
	clearAllEnv(t)

	root := t.TempDir()
	envPath := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(envPath, []byte("SERVER_PORT=1111\nFILESYSTEM_ROOT="+root+"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	t.Setenv("SERVER_PORT", "2222")

	cfg, err := LoadFromFile(envPath)
	if err != nil {
		t.Fatalf("LoadFromFile: %v", err)
	}

	if cfg.Server.Port != 2222 {
		t.Errorf("Server.Port = %d, want env override 2222", cfg.Server.Port)
	}
}

func TestMalformedDotEnv(t *testing.T) {
	clearAllEnv(t)

	envPath := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(envPath, []byte("NOT_A_PAIR\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if _, err := LoadFromFile(envPath); err == nil {
		t.Fatal("expected error for malformed .env file")
	}
}

func TestInvalidPorts(t *testing.T) {
	clearAllEnv(t)

	cases := []struct {
		key   string
		value string
	}{
		{"SERVER_PORT", "abc"},
		{"SERVER_PORT", "0"},
		{"SERVER_PORT", "-1"},
		{"SERVER_PORT", "65536"},
		{"DATABASE_PORT", "not-a-port"},
		{"CLIENT_PORT", "99999"},
	}

	for _, tc := range cases {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			clearAllEnv(t)
			t.Setenv(tc.key, tc.value)
			if _, err := LoadFromFile(noDotEnv(t)); err == nil {
				t.Errorf("expected error for %s=%q", tc.key, tc.value)
			}
		})
	}
}

func TestFilesystemRootValidation(t *testing.T) {
	clearAllEnv(t)

	t.Run("missing root", func(t *testing.T) {
		clearAllEnv(t)
		t.Setenv("FILESYSTEM_ROOT", filepath.Join(t.TempDir(), "nope"))
		if _, err := LoadFromFile(noDotEnv(t)); err == nil {
			t.Fatal("expected error for missing root")
		}
	})

	t.Run("root is a file", func(t *testing.T) {
		clearAllEnv(t)
		file := filepath.Join(t.TempDir(), "file")
		if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		t.Setenv("FILESYSTEM_ROOT", file)
		if _, err := LoadFromFile(noDotEnv(t)); err == nil {
			t.Fatal("expected error for file root")
		}
	})

	t.Run("relative root cleaned", func(t *testing.T) {
		clearAllEnv(t)
		dir := t.TempDir()
		t.Setenv("FILESYSTEM_ROOT", dir+"/sub/..")
		cfg, err := LoadFromFile(noDotEnv(t))
		if err != nil {
			t.Fatalf("LoadFromFile: %v", err)
		}
		if cfg.Filesystem.Root != dir {
			t.Errorf("Filesystem.Root = %q, want %q", cfg.Filesystem.Root, dir)
		}
	})
}
