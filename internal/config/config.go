package config

import (
	"bufio"
	"os"
	"strings"
)

type Config struct {
	Port                      string
	AllowedOrigin             string
	DatabaseDriver            string
	DatabaseDSN               string
	JWTSecret                 string
	SnapshotSeconds           string
	SnapshotDir               string
	SnapshotMaxMB             string
	WebSocketPublicURL        string
	WebSocketHeartbeatSeconds string
	StreamStaleSeconds        string
	MaxStreamViewers          string
	STUNURL                   string
	TURNURL                   string
	TURNSecret                string
	TURNCredentialTTLSeconds  string
}

func Load() Config {
	loadDotEnv(".env")
	return Config{
		Port:                      getEnv("CBT_BE_PORT", "8080"),
		AllowedOrigin:             getEnv("CBT_ALLOWED_ORIGIN", "http://localhost:5173"),
		DatabaseDriver:            getEnv("CBT_DATABASE_DRIVER", "mysql"),
		DatabaseDSN:               getEnv("CBT_DATABASE_DSN", "cbt_user:cbt_password@tcp(localhost:3306)/cbt?parseTime=true"),
		JWTSecret:                 getEnv("CBT_JWT_SECRET", "change-me"),
		SnapshotSeconds:           getEnv("CBT_SNAPSHOT_SECONDS", "10"),
		SnapshotDir:               getEnv("CBT_SNAPSHOT_DIR", "storage/snapshots"),
		SnapshotMaxMB:             getEnv("CBT_SNAPSHOT_MAX_MB", "5"),
		WebSocketPublicURL:        getEnv("CBT_WS_PUBLIC_URL", "ws://localhost:8080/api/ws"),
		WebSocketHeartbeatSeconds: getEnv("CBT_WS_HEARTBEAT_SECONDS", "15"),
		StreamStaleSeconds:        getEnv("CBT_STREAM_STALE_SECONDS", "45"),
		MaxStreamViewers:          getEnv("CBT_MAX_STREAM_VIEWERS", "1"),
		STUNURL:                   getEnv("CBT_STUN_URL", "stun:stun.l.google.com:19302"),
		TURNURL:                   getEnv("CBT_TURN_URL", ""),
		TURNSecret:                getEnv("CBT_TURN_SECRET", ""),
		TURNCredentialTTLSeconds:  getEnv("CBT_TURN_CREDENTIAL_TTL_SECONDS", "3600"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func loadDotEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}
