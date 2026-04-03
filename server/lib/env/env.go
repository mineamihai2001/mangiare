package env

import (
	cenv "github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Schema contains all app environment variables.
// Redis is intentionally omitted for now.
type Schema struct {
	Port string `env:"PORT" envDefault:"8080"`

	MongoURI      string `env:"MONGO_URI" envDefault:"mongodb://mongo:27017"`
	MongoDatabase string `env:"MONGO_DATABASE" envDefault:"mangiare"`
	MongoUser     string `env:"MONGO_USER"`
	MongoPassword string `env:"MONGO_PASSWORD"`
	GeminiAPIKey  string `env:"GEMINI_API_KEY"`
}

var Config = Parse()

// Parse reads environment variables into Config.
func Parse() Schema {
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	var cfg, parseErr = cenv.ParseAs[Schema]()

	if parseErr != nil {
		panic(parseErr)
	}

	return cfg
}
