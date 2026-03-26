package configs

type Config struct {
	AMQPURL    string
	Workers    int
	PreFetch   int
	MaxRetries int
}

func Load() *Config {
	return &Config{
		AMQPURL:    "amqp://guest:guest@localhost:5672/",
		Workers:    5,
		PreFetch:   10,
		MaxRetries: 3,
	}
}
