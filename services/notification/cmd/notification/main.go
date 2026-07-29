package main

import (
	"github.com/antongolenev23/voltake-services/pkg/logger"
	"github.com/antongolenev23/voltake-services/services/notification/internal/app"
	"github.com/antongolenev23/voltake-services/services/notification/internal/config"
)

func main() {
	cfg := config.MustLoad()
	log := logger.MustInit(cfg.Env)

	app := app.New(cfg, log)
	app.Run()
}
