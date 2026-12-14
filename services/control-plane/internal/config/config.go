package config
import "os"
type Config struct {
	Port string; SigningKey string; CertRenewalHours int; CommandTimeoutSec int; MaxRetries int; BaseBackoffMs int
}
func Load() Config {
	return Config{ Port: env("PORT","8080"), SigningKey: env("SIGNING_KEY","change-me-dev-signing-key"), CertRenewalHours: 72, CommandTimeoutSec: 60, MaxRetries: 5, BaseBackoffMs: 500 }
}
func env(k, d string) string { if v:=os.Getenv(k); v!="" { return v }; return d }
