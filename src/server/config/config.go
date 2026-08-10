package config

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	DefaultDatabaseHost = "localhost"
	DefaultDatabasePort = 5432
	DefaultServerHost   = "127.0.0.1"
	DefaultServerPort   = 25001
	DefaultClientHost   = "127.0.0.1"
	DefaultClientPort   = 25002
)

type Database struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
}

type Server struct {
	Host string
	Port int
}

func (s Server) Address() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

type Client struct {
	Host string
	Port int
}

func (c Client) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

type Filesystem struct {
	Root string
}

type Config struct {
	Database   Database
	Server     Server
	Client     Client
	Filesystem Filesystem
}

func Load() (*Config, error) {
	return LoadFromFile(".env")
}

func LoadFromFile(path string) (*Config, error) {
	dotenv, err := readDotEnv(path)
	if err != nil {
		return nil, err
	}

	databasePort, err := portValue("DATABASE_PORT", dotenv, DefaultDatabasePort)
	if err != nil {
		return nil, err
	}
	serverPort, err := portValue("SERVER_PORT", dotenv, DefaultServerPort)
	if err != nil {
		return nil, err
	}
	clientPort, err := portValue("CLIENT_PORT", dotenv, DefaultClientPort)
	if err != nil {
		return nil, err
	}

	root, err := filesystemRoot(dotenv)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		Database: Database{
			Host:     lookup("DATABASE_HOST", dotenv, DefaultDatabaseHost),
			Port:     databasePort,
			Name:     lookup("DATABASE_NAME", dotenv, "os_browser"),
			User:     lookup("DATABASE_USER", dotenv, "osbrowser1user"),
			Password: lookup("DATABASE_PASSWORD", dotenv, ""),
		},
		Server: Server{
			Host: lookup("SERVER_HOST", dotenv, DefaultServerHost),
			Port: serverPort,
		},
		Client: Client{
			Host: lookup("CLIENT_HOST", dotenv, DefaultClientHost),
			Port: clientPort,
		},
		Filesystem: Filesystem{
			Root: root,
		},
	}

	slog.Info("configuration loaded",
		"database_host", cfg.Database.Host,
		"database_port", cfg.Database.Port,
		"database_name", cfg.Database.Name,
		"server", cfg.Server.Address(),
		"client", cfg.Client.Address(),
		"filesystem_root", cfg.Filesystem.Root,
	)

	return cfg, nil
}

func readDotEnv(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("read env file: %w", err)
	}
	return parseDotEnv(data)
}

func parseDotEnv(data []byte) (map[string]string, error) {
	env := map[string]string{}
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("env file line %d: expected KEY=VALUE", i+1)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return nil, fmt.Errorf("env file line %d: empty key", i+1)
		}
		env[key] = unquote(strings.TrimSpace(value))
	}
	return env, nil
}

func unquote(s string) string {
	if len(s) >= 2 {
		first, last := s[0], s[len(s)-1]
		if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func lookup(key string, dotenv map[string]string, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	if v := dotenv[key]; v != "" {
		return v
	}
	return def
}

func portValue(key string, dotenv map[string]string, def int) (int, error) {
	raw := lookup(key, dotenv, "")
	if raw == "" {
		return def, nil
	}
	port, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", key, raw, err)
	}
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("invalid %s %d: out of range 1-65535", key, port)
	}
	return port, nil
}

func filesystemRoot(dotenv map[string]string) (string, error) {
	root := lookup("FILESYSTEM_ROOT", dotenv, "")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("determine home directory: %w", err)
		}
		root = home
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve filesystem root: %w", err)
	}
	abs = filepath.Clean(abs)

	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("filesystem root %q: %w", abs, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("filesystem root %q is not a directory", abs)
	}
	return abs, nil
}
