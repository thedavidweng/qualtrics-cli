package config

import "os"

func ResolveSecret(value string) string {
	const prefix = "env:"
	if len(value) > len(prefix) && value[:len(prefix)] == prefix {
		return os.Getenv(value[len(prefix):])
	}
	return value
}
