package main

import (
	"github.com/mineamihai2001/mangiare/lib/env"
	"github.com/mineamihai2001/mangiare/lib/logger"
	"github.com/rs/zerolog/log"

	"github.com/mineamihai2001/mangiare/api"
)

func main() {
	logger.ConfigureLogger()

	r := api.CreateRouter()

	log.Info().Str("port", env.Config.Port).Msg("server is running")
	if err := r.Run(":" + env.Config.Port); err != nil {
		panic(err)
	}
}
