package config

type Config struct {
	App       AppConfig
	API       APIConfig
	DB        DBConfig
	AppDB     AppDBConfig
	Redis     RedisConfig
	Server    ServerConfig
	JWT       JWTConfig
	Frontend  FrontendConfig
	Worker    WorkerConfig
	Telemetry TelemetryConfig
	RateLimit RateLimitConfig
	Log       LogConfig
}
