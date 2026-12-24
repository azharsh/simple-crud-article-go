package configuration

import (
	"bufio"
	"log"
	"os"
	"strings"
)

type Database struct{ Address, User, Password, Name string }
type Config struct {
	Database    Database
	HTTPAddress string
}

func Load() Config {
	values := readDotEnv(".env")
	env := func(key, fallback string) string {
		if value, ok := os.LookupEnv(key); ok {
			return value
		}
		if value, ok := values[key]; ok {
			return value
		}
		return fallback
	}
	return Config{
		Database: Database{
			Address:  env("DB_ADDR", "altaria.proxy.rlwy.net:14819"),
			User:     env("DB_USER", "article"),
			Password: env("DB_PASSWORD", ""),
			Name:     env("DB_NAME", "article"),
		},
		HTTPAddress: env("HTTP_ADDR", ":"+env("PORT", "8080")),
	}
}

func readDotEnv(path string) map[string]string {
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		log.Fatalf("open %s: %v", path, err)
	}
	defer file.Close()

	values := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		s := strings.TrimSpace(scanner.Text())
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		key, value, ok := strings.Cut(strings.TrimPrefix(s, "export "), "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			log.Fatalf("%s:%d: expected KEY=value", path, line)
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		values[key] = value
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("read %s: %v", path, err)
	}
	return values
}
