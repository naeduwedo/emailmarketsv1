package config

import (
	"crypto/tls"
	"fmt"
	"net/smtp"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	envConfig "github.com/clarkzhu2020/aidecms/pkg/config"
)

var mailEnvCache = make(map[string]string)

func loadMailEnvFile() {
	mailEnvCache = make(map[string]string)
	envPath := filepath.Join("config", "mail.env")
	data, err := os.ReadFile(envPath)
	if err != nil {
		return
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
				value = value[1 : len(value)-1]
			}
			mailEnvCache[key] = value
		}
	}
}

func getMailEnv(key, defaultValue string) string {
	if value, ok := mailEnvCache[key]; ok && value != "" {
		return value
	}
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getMailEnvInt(key string, defaultValue int) int {
	if value, ok := mailEnvCache[key]; ok && value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

type MailConfig struct {
	Driver     string `json:"driver"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	Encryption string `json:"encryption"`
	FromName   string `json:"from_name"`
	FromEmail  string `json:"from_email"`
}

func LoadMailConfig() (*MailConfig, error) {
	loadMailEnvFile()
	envConfig.LoadEnv(".env")

	port := getMailEnvInt("MAIL_PORT", 587)

	config := &MailConfig{
		Driver:     getMailEnv("MAIL_MAILER", "smtp"),
		Host:       getMailEnv("MAIL_HOST", "localhost"),
		Port:       port,
		Username:   getMailEnv("MAIL_USERNAME", ""),
		Password:   getMailEnv("MAIL_PASSWORD", ""),
		Encryption: getMailEnv("MAIL_ENCRYPTION", "tls"),
		FromName:   getMailEnv("MAIL_FROM_NAME", "AideCMS"),
		FromEmail:  getMailEnv("MAIL_FROM_ADDRESS", "noreply@example.com"),
	}

	return config, nil
}

func (c *MailConfig) GetSMTPAuth() smtp.Auth {
	if c.Username == "" {
		return nil
	}
	return smtp.PlainAuth("", c.Username, c.Password, c.Host)
}

func (c *MailConfig) GetTLSConfig() *tls.Config {
	return &tls.Config{
		ServerName:         c.Host,
		InsecureSkipVerify: false,
	}
}

func (c *MailConfig) GetAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
