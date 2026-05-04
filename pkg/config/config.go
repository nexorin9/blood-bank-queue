package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/viper"

	errors2 "blood-bank-queue/pkg/errors"
)

// Config holds all configuration for the application
type Config struct {
	Queue  QueueConfig  `mapstructure:"queue"`
	Blood  BloodConfig  `mapstructure:"blood"`
	Buffer BufferConfig `mapstructure:"buffer"`
	Log    LogConfig    `mapstructure:"log"`
	Output OutputConfig `mapstructure:"output"`
}

// QueueConfig holds queue theory parameters
type QueueConfig struct {
	ArrivalRate float64 `mapstructure:"arrival-rate"`
	ServiceRate float64 `mapstructure:"service-rate"`
	Servers     int     `mapstructure:"servers"`
}

// BloodConfig holds blood inventory parameters
type BloodConfig struct {
	ValidityDays  int    `mapstructure:"validity-days"`
	InventoryFile string `mapstructure:"inventory-file"`
}

// BufferConfig holds buffer inventory calculation parameters
type BufferConfig struct {
	SafetyFactor   float64 `mapstructure:"safety-factor"`
	ServiceLevel   float64 `mapstructure:"service-level"`
	MonteCarloRuns int     `mapstructure:"monte-carlo-runs"`
}

// LogConfig holds logging configuration
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

// OutputConfig holds output configuration
type OutputConfig struct {
	Format   string `mapstructure:"format"`
	Visual   bool   `mapstructure:"visual"`
	Progress bool   `mapstructure:"progress"`
}

// Global config instance
var cfg *Config

// GetConfig returns the global config instance
func GetConfig() *Config {
	return cfg
}

// LoadConfig loads configuration from file and environment variables
func LoadConfig(configPath string) (*Config, error) {
	v := viper.New()

	// Set config file path if provided
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		// Set config file name and paths
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("$HOME/.blood-bank-queue/")
	}

	// Enable environment variable override
	v.SetEnvPrefix("BBQ")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Set defaults
	setDefaults(v)

	// Read config file
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		// Config file not found, use defaults and env vars only
	}

	// Unmarshal config
	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	cfg = &config
	return &config, nil
}

// setDefaults sets default values for configuration
func setDefaults(v *viper.Viper) {
	// Queue defaults
	v.SetDefault("queue.arrival-rate", 4.0)
	v.SetDefault("queue.service-rate", 1.0)
	v.SetDefault("queue.servers", 3)

	// Blood defaults
	v.SetDefault("blood.validity-days", 35)
	v.SetDefault("blood.inventory-file", "data/sample_inventory.json")

	// Buffer defaults
	v.SetDefault("buffer.safety-factor", 1.65)
	v.SetDefault("buffer.service-level", 0.95)
	v.SetDefault("buffer.monte-carlo-runs", 1000)

	// Log defaults
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "text")

	// Output defaults
	v.SetDefault("output.format", "text")
	v.SetDefault("output.visual", true)
	v.SetDefault("output.progress", true)
}

// MergeFlags merges command line flags into config
func MergeFlags(c *Config, arrivalRate float64, serviceRate float64, servers int,
	validityDays int, safetyFactor float64, serviceLevel float64,
	monteCarloRuns int, logLevel string, outputFormat string,
	visual bool, progress bool) *Config {

	if arrivalRate > 0 {
		c.Queue.ArrivalRate = arrivalRate
	}
	if serviceRate > 0 {
		c.Queue.ServiceRate = serviceRate
	}
	if servers > 0 {
		c.Queue.Servers = servers
	}
	if validityDays > 0 {
		c.Blood.ValidityDays = validityDays
	}
	if safetyFactor > 0 {
		c.Buffer.SafetyFactor = safetyFactor
	}
	if serviceLevel > 0 && serviceLevel <= 1 {
		c.Buffer.ServiceLevel = serviceLevel
	}
	if monteCarloRuns > 0 {
		c.Buffer.MonteCarloRuns = monteCarloRuns
	}
	if logLevel != "" {
		c.Log.Level = logLevel
	}
	if outputFormat != "" {
		c.Output.Format = outputFormat
	}
	// Visual and progress are booleans, always apply if explicitly set
	c.Output.Visual = visual
	c.Output.Progress = progress

	return c
}

// AppError imported for validation error wrapping
type AppError = errors2.AppError

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Queue.ArrivalRate <= 0 {
		return errors2.WrapError(errors2.CodeInvalidInput, "arrival-rate must be positive", fmt.Errorf("got %v", c.Queue.ArrivalRate))
	}
	if c.Queue.ServiceRate <= 0 {
		return errors2.WrapError(errors2.CodeInvalidInput, "service-rate must be positive", fmt.Errorf("got %v", c.Queue.ServiceRate))
	}
	if c.Queue.Servers <= 0 {
		return errors2.WrapError(errors2.CodeInvalidInput, "servers must be positive", fmt.Errorf("got %v", c.Queue.Servers))
	}
	if c.Blood.ValidityDays <= 0 {
		return errors2.WrapError(errors2.CodeInvalidInput, "validity-days must be positive", fmt.Errorf("got %v", c.Blood.ValidityDays))
	}
	if c.Buffer.SafetyFactor <= 0 {
		return errors2.WrapError(errors2.CodeInvalidInput, "safety-factor must be positive", fmt.Errorf("got %v", c.Buffer.SafetyFactor))
	}
	if c.Buffer.ServiceLevel <= 0 || c.Buffer.ServiceLevel > 1 {
		return errors2.WrapError(errors2.CodeInvalidInput, "service-level must be between 0 and 1", fmt.Errorf("got %v", c.Buffer.ServiceLevel))
	}
	if c.Buffer.MonteCarloRuns <= 0 {
		return errors2.WrapError(errors2.CodeInvalidInput, "monte-carlo-runs must be positive", fmt.Errorf("got %v", c.Buffer.MonteCarloRuns))
	}
	return nil
}
