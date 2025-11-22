package config

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config 应用配置结构
type Config struct {
	Server ServerConfig `yaml:"server"`
	JWT    JWTConfig    `yaml:"jwt"`
	SLS    SLSConfig    `yaml:"sls"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port string `yaml:"port"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret string `yaml:"secret"`
}

// SLSConfig SLS配置
type SLSConfig struct {
	Enabled         bool   `yaml:"enabled"`
	Endpoint        string `yaml:"endpoint"`
	AccessKeyID     string `yaml:"access_key_id"`
	AccessKeySecret string `yaml:"access_key_secret"`
	ProjectName     string `yaml:"project_name"`
	LogstoreName    string `yaml:"logstore_name"`
	Topic           string `yaml:"topic"`
	Source          string `yaml:"source"`
}

var globalConfig *Config

// LoadConfig 加载配置文件
// 支持从本地文件或HTTP/HTTPS URL加载配置
// 如果configPath以http://或https://开头，则从URL加载
// 否则从本地文件系统加载
func LoadConfig(configPath string) (*Config, error) {
	var data []byte
	var err error

	// 判断是URL还是本地文件路径
	if strings.HasPrefix(configPath, "http://") || strings.HasPrefix(configPath, "https://") {
		// 从HTTP URL加载配置
		data, err = loadConfigFromURL(configPath)
		if err != nil {
			return nil, fmt.Errorf("从URL加载配置文件失败: %w", err)
		}
	} else {
		// 从本地文件加载配置
		// 如果配置文件不存在，返回错误
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			return nil, fmt.Errorf("配置文件不存在: %s，请参考 config.yaml.example 创建配置文件", configPath)
		}

		// 读取配置文件
		data, err = os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("读取配置文件失败: %w", err)
		}
	}

	// 解析YAML
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 设置默认值
	setDefaults(&config)

	// 验证配置
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("配置验证失败: %w", err)
	}

	globalConfig = &config
	return &config, nil
}

// loadConfigFromURL 从HTTP/HTTPS URL加载配置文件
func loadConfigFromURL(url string) ([]byte, error) {
	// 创建HTTP客户端，设置超时时间
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// 发送GET请求
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP请求返回非200状态码: %d", resp.StatusCode)
	}

	// 读取响应体
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败: %w", err)
	}

	return data, nil
}

// GetConfig 获取全局配置
func GetConfig() *Config {
	return globalConfig
}

// setDefaults 设置默认值
func setDefaults(config *Config) {
	// 服务器默认端口
	if config.Server.Port == "" {
		config.Server.Port = ":8080"
	}

	// SLS默认值
	if config.SLS.LogstoreName == "" {
		config.SLS.LogstoreName = "gin-access-log"
	}
	if config.SLS.Source == "" {
		config.SLS.Source = "gin-server"
	}
}

// validateConfig 验证配置
func validateConfig(config *Config) error {
	// 验证JWT配置
	if config.JWT.Secret == "" {
		return fmt.Errorf("JWT secret不能为空")
	}

	// 如果SLS启用，验证SLS配置
	if config.SLS.Enabled {
		if config.SLS.Endpoint == "" {
			return fmt.Errorf("SLS endpoint不能为空")
		}
		if config.SLS.AccessKeyID == "" {
			return fmt.Errorf("SLS access_key_id不能为空")
		}
		if config.SLS.AccessKeySecret == "" {
			return fmt.Errorf("SLS access_key_secret不能为空")
		}
		if config.SLS.ProjectName == "" {
			return fmt.Errorf("SLS project_name不能为空")
		}
	}

	return nil
}
