package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 全局配置根结构，承载服务运行所需的全部参数。
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Fetch    FetchConfig    `mapstructure:"fetch"`
	Email    EmailConfig    `mapstructure:"email"`
	Health   HealthConfig   `mapstructure:"health"`
	Log      LogConfig      `mapstructure:"log"`
}

// ServerConfig HTTP API 服务监听参数。
type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

// DatabaseConfig 数据库连接参数，当前支持 SQLite。
type DatabaseConfig struct {
	Driver       string `mapstructure:"driver"`
	DSN          string `mapstructure:"dsn"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
}

// FetchConfig 抓取引擎运行参数。
type FetchConfig struct {
	Interval    string        `mapstructure:"interval"`
	Timeout     string        `mapstructure:"timeout"`
	Concurrency int           `mapstructure:"concurrency"`
	MaxRetries  int           `mapstructure:"max_retries"`
}

// EmailConfig 邮件推送引擎参数。
type EmailConfig struct {
	SMTPHost         string   `mapstructure:"smtp_host"`
	SMTPPort         int      `mapstructure:"smtp_port"`
	SMTPUsername     string   `mapstructure:"smtp_username"`
	SMTPPassword     string   `mapstructure:"smtp_password"`
	From             string   `mapstructure:"from"`
	UseTLS           bool     `mapstructure:"use_tls"`
	DefaultRecipients []string `mapstructure:"default_recipients"`
	DigestMode       string   `mapstructure:"digest_mode"`
	Schedule         string   `mapstructure:"schedule"`
}

// HealthConfig 订阅源健康检查参数。
type HealthConfig struct {
	Interval string `mapstructure:"interval"`
}

// LogConfig 日志输出参数。
type LogConfig struct {
	Level    string `mapstructure:"level"`
	Encoding string `mapstructure:"encoding"`
	Output   string `mapstructure:"output"`
}

// Load 从指定路径（或默认路径）读取并解析配置文件。
func Load(path string) (*Config, error) {
	if path != "" {
		viper.SetConfigFile(path)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath("./config")
		viper.AddConfigPath(".")
	}

	setDefaults()
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置失败: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}
	return &cfg, nil
}

// setDefaults 填充默认值，确保缺省配置时仍可运行。
func setDefaults() {
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("database.driver", "sqlite")
	viper.SetDefault("database.dsn", "data/rss.db")
	viper.SetDefault("database.max_idle_conns", 10)
	viper.SetDefault("database.max_open_conns", 50)
	viper.SetDefault("fetch.interval", "30m")
	viper.SetDefault("fetch.timeout", "15s")
	viper.SetDefault("fetch.concurrency", 5)
	viper.SetDefault("fetch.max_retries", 3)
	viper.SetDefault("email.smtp_port", 587)
	viper.SetDefault("email.use_tls", true)
	viper.SetDefault("email.digest_mode", "digest")
	viper.SetDefault("email.schedule", "0 8 * * *")
	viper.SetDefault("health.interval", "6h")
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.encoding", "json")
	viper.SetDefault("log.output", "data/app.log")
}

// ParseDuration 安全解析时长字符串，支持如 "30m"、"6h"、"1.5h" 等形式。
func ParseDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("无法解析时长 %q: %w", s, err)
	}
	return d, nil
}
