package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the main configuration
type Config struct {
	CDNProviders []CDNProvider `yaml:"cdn_providers"`
	ProbeConfig  ProbeConfig   `yaml:"probe_config"`
	DNSConfig    DNSConfig     `yaml:"dns_config"`
}

// CDNProvider represents a CDN provider
type CDNProvider struct {
	Name  string    `yaml:"name"`
	Nodes []CDNNode `yaml:"nodes"`
}

// CDNNode represents a CDN node to monitor
type CDNNode struct {
	Name           string   `yaml:"name"`
	Endpoint       string   `yaml:"endpoint"`
	IP             string   `yaml:"ip"`
	Region         string   `yaml:"region"`
	TestFileURL    string   `yaml:"test_file_url"`
	DNSServers     []string `yaml:"dns_servers"`
	Weight         int      `yaml:"weight"`
	Enabled        bool     `yaml:"enabled"`
}

// ProbeConfig contains probe-specific settings
type ProbeConfig struct {
	IntervalSeconds    int     `yaml:"interval_seconds"`
	TimeoutSeconds     int     `yaml:"timeout_seconds"`
	TestFileSizeMB     float64 `yaml:"test_file_size_mb"`
	ConcurrentProbes   int     `yaml:"concurrent_probes"`
	HTTPCheckEnabled   bool    `yaml:"http_check_enabled"`
	TCPCheckEnabled    bool    `yaml:"tcp_check_enabled"`
	DownloadTestEnabled bool   `yaml:"download_test_enabled"`
	DNSCheckEnabled    bool    `yaml:"dns_check_enabled"`
}

// DNSConfig contains DNS server settings
type DNSConfig struct {
	ListenAddr      string `yaml:"listen_addr"`
	Domain          string `yaml:"domain"`
	DefaultTTL      uint32 `yaml:"default_ttl"`
	GeoIPDBPath     string `yaml:"geoip_db_path"`
	MinQualityScore float64 `yaml:"min_quality_score"`
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Set defaults
	if config.ProbeConfig.IntervalSeconds == 0 {
		config.ProbeConfig.IntervalSeconds = 30
	}
	if config.ProbeConfig.TimeoutSeconds == 0 {
		config.ProbeConfig.TimeoutSeconds = 10
	}
	if config.ProbeConfig.TestFileSizeMB == 0 {
		config.ProbeConfig.TestFileSizeMB = 1.0
	}
	if config.ProbeConfig.ConcurrentProbes == 0 {
		config.ProbeConfig.ConcurrentProbes = 10
	}
	if config.DNSConfig.DefaultTTL == 0 {
		config.DNSConfig.DefaultTTL = 60
	}
	if config.DNSConfig.MinQualityScore == 0 {
		config.DNSConfig.MinQualityScore = 50.0
	}

	return &config, nil
}

// GetAllNodes returns all enabled CDN nodes from all providers
func (c *Config) GetAllNodes() []CDNNode {
	var nodes []CDNNode
	for _, provider := range c.CDNProviders {
		for _, node := range provider.Nodes {
			if node.Enabled {
				nodes = append(nodes, node)
			}
		}
	}
	return nodes
}
