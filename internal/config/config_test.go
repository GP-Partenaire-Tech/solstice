package config

import (
	"os"
	"path/filepath"
	"testing"
)

func clearSolsticeEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"SOLSTICE_HOST",
		"SOLSTICE_PORT",
		"SOLSTICE_DATA_DIR",
		"SOLSTICE_LOG_LEVEL",
	} {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("unset %s: %v", k, err)
		}
	}
}

func TestDefaultsValid(t *testing.T) {
	cfg := Defaults()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Defaults() should be valid, got error: %v", err)
	}
	if cfg.Host != "127.0.0.1" {
		t.Errorf("expected default Host 127.0.0.1, got %q", cfg.Host)
	}
	if cfg.Port != DefaultPort {
		t.Errorf("expected default Port %d, got %d", DefaultPort, cfg.Port)
	}
	if cfg.DataDir != DefaultDataDir {
		t.Errorf("expected default DataDir %q, got %q", DefaultDataDir, cfg.DataDir)
	}
	if cfg.LogLevel != DefaultLogLevel {
		t.Errorf("expected default LogLevel %q, got %q", DefaultLogLevel, cfg.LogLevel)
	}
}

func TestLoadWithoutFileUsesDefaults(t *testing.T) {
	clearSolsticeEnv(t)

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load(\"\") returned error: %v", err)
	}
	if cfg != Defaults() {
		t.Errorf("expected %+v, got %+v", Defaults(), cfg)
	}
}

func TestLoadJSON(t *testing.T) {
	clearSolsticeEnv(t)

	path := filepath.Join(t.TempDir(), "config.json")
	content := `{"host": "0.0.0.0", "port": 9090, "data_dir": "/var/lib/solstice", "log_level": "DEBUG"}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp JSON: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load JSON failed: %v", err)
	}
	want := Config{
		Host:     "0.0.0.0",
		Port:     9090,
		DataDir:  "/var/lib/solstice",
		LogLevel: "debug",
	}
	if cfg != want {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadYAML(t *testing.T) {
	for _, ext := range []string{".yaml", ".yml"} {
		t.Run(ext, func(t *testing.T) {
			clearSolsticeEnv(t)

			path := filepath.Join(t.TempDir(), "config"+ext)
			content := "host: 192.168.1.10\nport: 7777\ndata_dir: custom-data\nlog_level: WARN\n"
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatalf("write temp YAML: %v", err)
			}

			cfg, err := Load(path)
			if err != nil {
				t.Fatalf("Load YAML failed: %v", err)
			}
			want := Config{
				Host:     "192.168.1.10",
				Port:     7777,
				DataDir:  "custom-data",
				LogLevel: "warn",
			}
			if cfg != want {
				t.Errorf("got %+v, want %+v", cfg, want)
			}
		})
	}
}

func TestEnvOverridesFileAndDefaults(t *testing.T) {
	clearSolsticeEnv(t)

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("host: 10.0.0.2\nport: 9000\n"), 0o600); err != nil {
		t.Fatalf("write temp YAML: %v", err)
	}

	t.Setenv("SOLSTICE_HOST", "127.0.0.2")
	t.Setenv("SOLSTICE_PORT", "8443")
	t.Setenv("SOLSTICE_DATA_DIR", "env-data")
	t.Setenv("SOLSTICE_LOG_LEVEL", "ERROR")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load with env overrides failed: %v", err)
	}
	want := Config{
		Host:     "127.0.0.2",
		Port:     8443,
		DataDir:  "env-data",
		LogLevel: "error",
	}
	if cfg != want {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadErrors(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		clearSolsticeEnv(t)
		if _, err := Load(filepath.Join(t.TempDir(), "missing.json")); err == nil {
			t.Fatal("expected error for missing file")
		}
	})

	t.Run("unsupported extension", func(t *testing.T) {
		clearSolsticeEnv(t)
		path := filepath.Join(t.TempDir(), "config.toml")
		if err := os.WriteFile(path, []byte("port = 8080\n"), 0o600); err != nil {
			t.Fatalf("write file: %v", err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("expected error for unsupported extension")
		}
	})

	t.Run("malformed json", func(t *testing.T) {
		clearSolsticeEnv(t)
		path := filepath.Join(t.TempDir(), "bad.json")
		if err := os.WriteFile(path, []byte("{bad"), 0o600); err != nil {
			t.Fatalf("write file: %v", err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("expected error for malformed JSON")
		}
	})

	t.Run("malformed yaml", func(t *testing.T) {
		clearSolsticeEnv(t)
		path := filepath.Join(t.TempDir(), "bad.yaml")
		if err := os.WriteFile(path, []byte("port: [unclosed"), 0o600); err != nil {
			t.Fatalf("write file: %v", err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("expected error for malformed YAML")
		}
	})

	t.Run("unknown field json", func(t *testing.T) {
		clearSolsticeEnv(t)
		path := filepath.Join(t.TempDir(), "unknown.json")
		if err := os.WriteFile(path, []byte(`{"prot": 9090}`), 0o600); err != nil {
			t.Fatalf("write file: %v", err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("expected error for unknown JSON field")
		}
	})

	t.Run("unknown field yaml", func(t *testing.T) {
		clearSolsticeEnv(t)
		path := filepath.Join(t.TempDir(), "unknown.yaml")
		if err := os.WriteFile(path, []byte("prot: 9090\n"), 0o600); err != nil {
			t.Fatalf("write file: %v", err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("expected error for unknown YAML field")
		}
	})

	t.Run("empty json file", func(t *testing.T) {
		clearSolsticeEnv(t)
		path := filepath.Join(t.TempDir(), "empty.json")
		if err := os.WriteFile(path, []byte(""), 0o600); err != nil {
			t.Fatalf("write file: %v", err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("expected error for empty JSON file")
		}
	})

	t.Run("empty yaml file", func(t *testing.T) {
		clearSolsticeEnv(t)
		path := filepath.Join(t.TempDir(), "empty.yaml")
		if err := os.WriteFile(path, []byte(""), 0o600); err != nil {
			t.Fatalf("write file: %v", err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("expected error for empty YAML file")
		}
	})

	t.Run("invalid env port", func(t *testing.T) {
		clearSolsticeEnv(t)
		t.Setenv("SOLSTICE_PORT", "not-a-number")
		if _, err := Load(""); err == nil {
			t.Fatal("expected error for non-numeric SOLSTICE_PORT")
		}
	})

	t.Run("empty env host", func(t *testing.T) {
		clearSolsticeEnv(t)
		t.Setenv("SOLSTICE_HOST", "")
		if _, err := Load(""); err == nil {
			t.Fatal("expected validation error for empty SOLSTICE_HOST")
		}
	})
}

func TestValidateErrors(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
	}{
		{
			name: "empty host",
			cfg:  Config{Host: "   ", Port: 8080, DataDir: "data", LogLevel: "info"},
		},
		{
			name: "port too low",
			cfg:  Config{Host: "127.0.0.1", Port: 0, DataDir: "data", LogLevel: "info"},
		},
		{
			name: "port too high",
			cfg:  Config{Host: "127.0.0.1", Port: 70000, DataDir: "data", LogLevel: "info"},
		},
		{
			name: "empty data_dir",
			cfg:  Config{Host: "127.0.0.1", Port: 8080, DataDir: "", LogLevel: "info"},
		},
		{
			name: "invalid log_level",
			cfg:  Config{Host: "127.0.0.1", Port: 8080, DataDir: "data", LogLevel: "verbose"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.cfg.Validate(); err == nil {
				t.Fatalf("expected validation error for %+v", tc.cfg)
			}
		})
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	want := Config{
		Host:     "127.0.0.1",
		Port:     9123,
		DataDir:  "solstice-data",
		LogLevel: "debug",
	}

	for _, name := range []string{"nested/dir/config.json", "nested/dir/config.yaml"} {
		t.Run(name, func(t *testing.T) {
			clearSolsticeEnv(t)

			path := filepath.Join(t.TempDir(), name)
			if err := Save(path, want); err != nil {
				t.Fatalf("Save(%q) failed: %v", path, err)
			}
			got, err := Load(path)
			if err != nil {
				t.Fatalf("Load(%q) failed: %v", path, err)
			}
			if got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestSaveErrors(t *testing.T) {
	t.Run("empty path", func(t *testing.T) {
		if err := Save("", Defaults()); err == nil {
			t.Fatal("expected error for empty path")
		}
	})

	t.Run("invalid config", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.json")
		bad := Config{Host: "", Port: 8080, DataDir: "data", LogLevel: "info"}
		if err := Save(path, bad); err == nil {
			t.Fatal("expected error for invalid config")
		}
	})

	t.Run("unsupported extension", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.toml")
		if err := Save(path, Defaults()); err == nil {
			t.Fatal("expected error for unsupported extension")
		}
	})

	t.Run("parent is a file", func(t *testing.T) {
		parentFile := filepath.Join(t.TempDir(), "not-a-dir")
		if err := os.WriteFile(parentFile, []byte("x"), 0o600); err != nil {
			t.Fatalf("write parent file: %v", err)
		}
		path := filepath.Join(parentFile, "config.yaml")
		if err := Save(path, Defaults()); err == nil {
			t.Fatal("expected error when parent path is a file")
		}
	})
}

func TestResetToDefaults(t *testing.T) {
	t.Run("without path", func(t *testing.T) {
		clearSolsticeEnv(t)
		cfg, err := ResetToDefaults("")
		if err != nil {
			t.Fatalf("ResetToDefaults(\"\") failed: %v", err)
		}
		if cfg != Defaults() {
			t.Errorf("got %+v, want %+v", cfg, Defaults())
		}
	})

	t.Run("persists defaults to file", func(t *testing.T) {
		clearSolsticeEnv(t)
		path := filepath.Join(t.TempDir(), "sub", "config.yaml")
		custom := Config{
			Host:     "0.0.0.0",
			Port:     9999,
			DataDir:  "other",
			LogLevel: "debug",
		}
		if err := Save(path, custom); err != nil {
			t.Fatalf("Save custom config: %v", err)
		}

		cfg, err := ResetToDefaults(path)
		if err != nil {
			t.Fatalf("ResetToDefaults(path) failed: %v", err)
		}
		if cfg != Defaults() {
			t.Errorf("got %+v, want %+v", cfg, Defaults())
		}

		reloaded, err := Load(path)
		if err != nil {
			t.Fatalf("Load after reset failed: %v", err)
		}
		if reloaded != Defaults() {
			t.Errorf("reloaded %+v, want %+v", reloaded, Defaults())
		}
	})
}
