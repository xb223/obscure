package jail

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	DefaultConfigDir = "/etc/obscure/jails"
	DefaultRootDir   = "/var/lib/obscure/jails"
)

// Config describes an isolated application environment managed by doit.
type Config struct {
	Name           string   `toml:"name"`
	Root           string   `toml:"root"`
	Distro         string   `toml:"distro"`
	Release        string   `toml:"release"`
	MemoryMax      string   `toml:"memory_max"`
	CPUQuota       string   `toml:"cpu_quota"`
	PrivateNetwork bool     `toml:"private_network"`
	AllowPorts     []int    `toml:"allow_ports"`
	ReadOnly       []string `toml:"read_only"`
	ReadWrite      []string `toml:"read_write"`
}

func validName(name string) error {
	if name == "" {
		return fmt.Errorf("jail name is required")
	}
	if strings.ContainsAny(name, "/\\ \t\n") || name != filepath.Base(name) || name == "." || name == ".." {
		return fmt.Errorf("jail name must be a simple directory name")
	}
	return nil
}

func configPath(configDir, name string) string {
	return filepath.Join(configDir, name+".toml")
}

func rootPath(rootDir, name string) string {
	return filepath.Join(rootDir, name)
}

// Load reads and validates a jail configuration.
func Load(configDir, name string) (*Config, error) {
	if err := validName(name); err != nil {
		return nil, err
	}
	var cfg Config
	if _, err := toml.DecodeFile(configPath(configDir, name), &cfg); err != nil {
		return nil, fmt.Errorf("load jail %s: %w", name, err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Validate checks required fields and unsafe values.
func (c *Config) Validate() error {
	if err := validName(c.Name); err != nil {
		return err
	}
	if c.Root == "" {
		return fmt.Errorf("jail %s: root is required", c.Name)
	}
	if !filepath.IsAbs(c.Root) {
		return fmt.Errorf("jail %s: root must be an absolute path", c.Name)
	}
	if c.Distro == "" {
		c.Distro = "debian"
	}
	if c.Release == "" {
		c.Release = "bookworm"
	}
	return nil
}

// List returns the names of configured jails.
func List(configDir string) ([]string, error) {
	entries, err := os.ReadDir(configDir)
	if os.IsNotExist(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".toml") {
			continue
		}
		names = append(names, strings.TrimSuffix(entry.Name(), ".toml"))
	}
	sort.Strings(names)
	return names, nil
}

// Exists reports whether a jail configuration exists.
func Exists(configDir, name string) bool {
	_, err := os.Stat(configPath(configDir, name))
	return err == nil
}

// Create writes a new jail definition and creates its root directory.
func Create(configDir, rootDir, name string) (*Config, error) {
	if err := validName(name); err != nil {
		return nil, err
	}
	if Exists(configDir, name) {
		return nil, fmt.Errorf("jail %s already exists", name)
	}
	cfg := &Config{
		Name:           name,
		Root:           rootPath(rootDir, name),
		Distro:         "debian",
		Release:        "bookworm",
		MemoryMax:      "512M",
		CPUQuota:       "50%",
		PrivateNetwork: true,
	}
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.Root, 0o755); err != nil {
		return nil, err
	}
	if err := Save(configDir, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Save writes a jail definition with restrictive permissions.
func Save(configDir string, cfg *Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(configPath(configDir, cfg.Name), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	encoder := toml.NewEncoder(file)
	return encoder.Encode(cfg)
}

// Delete removes a jail definition and its root filesystem.
func Delete(configDir, rootDir, name string) error {
	if err := validName(name); err != nil {
		return err
	}
	if !Exists(configDir, name) {
		return fmt.Errorf("jail %s does not exist", name)
	}
	if err := os.RemoveAll(rootPath(rootDir, name)); err != nil {
		return fmt.Errorf("remove jail root: %w", err)
	}
	if err := os.Remove(configPath(configDir, name)); err != nil {
		return fmt.Errorf("remove jail configuration: %w", err)
	}
	return nil
}

// Running reports whether systemd-nspawn reports the jail as running.
func Running(name string) (bool, error) {
	out, err := exec.Command("machinectl", "list", "--no-legend").Output()
	if err != nil {
		return false, fmt.Errorf("query running jails: %w", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == name {
			return true, nil
		}
	}
	return false, nil
}

// Start launches a configured jail with systemd-nspawn.
func Start(cfg *Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	running, err := Running(cfg.Name)
	if err != nil {
		return err
	}
	if running {
		return fmt.Errorf("jail %s is already running", cfg.Name)
	}
	args := []string{
		"--boot", "--quiet",
		"--machine", cfg.Name,
		"--directory", cfg.Root,
		"--property", "MemoryMax=" + cfg.MemoryMax,
		"--property", "CPUQuota=" + cfg.CPUQuota,
	}
	if cfg.PrivateNetwork {
		args = append(args, "--network-veth")
	}
	for _, path := range cfg.ReadOnly {
		args = append(args, "--bind-ro", path)
	}
	for _, path := range cfg.ReadWrite {
		args = append(args, "--bind", path)
	}
	cmd := exec.Command("systemd-nspawn", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Stop terminates a running jail.
func Stop(name string) error {
	return exec.Command("machinectl", "terminate", name).Run()
}

// Exec runs a command inside a running jail.
func Exec(name string, command []string) error {
	if len(command) == 0 {
		return fmt.Errorf("jail exec requires a command")
	}
	args := append([]string{"shell", name}, command...)
	cmd := exec.Command("machinectl", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
