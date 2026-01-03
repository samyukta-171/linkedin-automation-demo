package config

type AppConfig struct {
	Headless bool
}

func LoadConfig() AppConfig {
	return AppConfig{
		Headless: false, // FORCE visible browser
	}
}
