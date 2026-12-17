package spec

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	DefaultLevel    = "intermediate"
	DefaultLang     = "auto"
	DefaultSpecLang = "en"
)

// ConfigKeys lists the supported configuration keys in canonical write order.
var ConfigKeys = []string{"level", "lang", "spec_lang"}

// ConfigLevels lists the supported user knowledge levels.
var ConfigLevels = []string{"beginner", "intermediate", "expert"}

// Config holds effective execspec settings.
type Config struct {
	Level    string
	Lang     string
	SpecLang string
}

// ConfigInfo describes the effective configuration and the files consulted.
type ConfigInfo struct {
	Effective   Config
	GlobalPath  string
	GlobalFound bool
	LocalPath   string
	LocalFound  bool
}

// DefaultConfig returns the built-in default settings.
func DefaultConfig() Config {
	return Config{
		Level:    DefaultLevel,
		Lang:     DefaultLang,
		SpecLang: DefaultSpecLang,
	}
}

// GlobalConfigPath returns the path to the user-level execspec config file.
func GlobalConfigPath() (string, error) {
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return filepath.Join(xdg, "execspec", ConfigFile), nil
	}
	if runtime.GOOS == "windows" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(dir, "execspec", ConfigFile), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "execspec", ConfigFile), nil
}

// ProjectConfigPath returns the path to the optional project-level config file.
func ProjectConfigPath(root string) string {
	return filepath.Join(root, Dir, ConfigFile)
}

// LoadConfig merges built-in defaults, the global config file (if present),
// and the project config file under root (when root is non-empty and present).
func LoadConfig(root string) (*ConfigInfo, error) {
	info := &ConfigInfo{
		Effective: DefaultConfig(),
	}

	globalPath, err := GlobalConfigPath()
	if err != nil {
		return nil, err
	}
	info.GlobalPath = globalPath

	if vals, found, err := readConfigFile(globalPath); err != nil {
		return nil, err
	} else if found {
		info.GlobalFound = true
		applyConfigMap(&info.Effective, vals)
	}

	if root != "" {
		info.LocalPath = ProjectConfigPath(root)
		if vals, found, err := readConfigFile(info.LocalPath); err != nil {
			return nil, err
		} else if found {
			info.LocalFound = true
			applyConfigMap(&info.Effective, vals)
		}
	}

	return info, nil
}

// SetConfigValue validates and persists a single key in the config file at path.
func SetConfigValue(path, key, value string) error {
	k, v, err := validateConfigKV(key, value)
	if err != nil {
		return err
	}
	vals, _, err := readConfigFile(path)
	if err != nil {
		return err
	}
	vals[k] = v
	return writeConfigFile(path, vals)
}

// UnsetConfigValue removes key from the config file at path.
// It returns true if the key was present and removed.
func UnsetConfigValue(path, key string) (bool, error) {
	k := strings.ToLower(strings.TrimSpace(key))
	if !isValidConfigKey(k) {
		return false, fmt.Errorf("unknown config key %q, available: %s", key, strings.Join(ConfigKeys, ", "))
	}
	vals, found, err := readConfigFile(path)
	if err != nil {
		return false, err
	}
	if !found {
		return false, nil
	}
	if _, ok := vals[k]; !ok {
		return false, nil
	}
	delete(vals, k)
	if len(vals) == 0 {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return false, err
		}
		return true, nil
	}
	return true, writeConfigFile(path, vals)
}

func isValidConfigKey(k string) bool {
	for _, valid := range ConfigKeys {
		if valid == k {
			return true
		}
	}
	return false
}

func isValidConfigLevel(level string) bool {
	for _, valid := range ConfigLevels {
		if valid == level {
			return true
		}
	}
	return false
}

func validateConfigKV(key, value string) (string, string, error) {
	k := strings.ToLower(strings.TrimSpace(key))
	if !isValidConfigKey(k) {
		return "", "", fmt.Errorf("unknown config key %q, available: %s", key, strings.Join(ConfigKeys, ", "))
	}
	v := strings.TrimSpace(value)
	if v == "" || strings.ContainsAny(v, " \t\r\n") {
		return "", "", fmt.Errorf("invalid value %q for %s: expected a single non-empty token", value, k)
	}
	if k == "level" {
		v = strings.ToLower(v)
		if !isValidConfigLevel(v) {
			return "", "", fmt.Errorf("unknown level %q, available: %s", value, strings.Join(ConfigLevels, ", "))
		}
	}
	return k, v, nil
}

func readConfigFile(path string) (map[string]string, bool, error) {
	vals := map[string]string{}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return vals, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		k, v, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}
		k = strings.ToLower(strings.TrimSpace(k))
		v = unquoteConfigValue(strings.TrimSpace(v))
		if _, cleanV, err := validateConfigKV(k, v); err == nil {
			vals[k] = cleanV
		}
	}
	return vals, true, nil
}

func unquoteConfigValue(s string) string {
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		return s[1 : len(s)-1]
	}
	return s
}

func applyConfigMap(cfg *Config, vals map[string]string) {
	if v, ok := vals["level"]; ok {
		cfg.Level = v
	}
	if v, ok := vals["lang"]; ok {
		cfg.Lang = v
	}
	if v, ok := vals["spec_lang"]; ok {
		cfg.SpecLang = v
	}
}

func writeConfigFile(path string, vals map[string]string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	for _, k := range ConfigKeys {
		if v, ok := vals[k]; ok {
			fmt.Fprintf(&b, "%s: %s\n", k, v)
		}
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}
