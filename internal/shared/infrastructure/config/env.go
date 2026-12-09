package config

type Config struct {
	App       AppConfig
	API       APIConfig
	DB        DBConfig
	AppDB     AppDBConfig
	Redis     RedisConfig
	Server    ServerConfig
	JWT       JWTConfig
	Identity  IdentityConfig
	Platform  PlatformConfig
	Frontend  FrontendConfig
	Email     EmailConfig
	Worker    WorkerConfig
	Telemetry TelemetryConfig
	RateLimit RateLimitConfig
	Log       LogConfig
}
