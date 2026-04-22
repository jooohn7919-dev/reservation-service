package config

type Config struct {
	PostgresDSN string
}

func Load() Config {
	return Config{
		PostgresDSN: "postgres://postgres:postgres@127.0.0.1:5432/reservation_db?sslmode=disable",
	}
}
