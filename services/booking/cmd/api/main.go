// @title Booking Service API
// @version 1.0
// @description Voltake booking service REST API

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

package main

import (
	"github.com/antongolenev23/voltake-services/pkg/logger"
	"github.com/antongolenev23/voltake-services/services/booking/internal/app"
	"github.com/antongolenev23/voltake-services/services/booking/internal/config"

	_ "github.com/antongolenev23/voltake-services/services/booking/docs"
)

func main() {
	cfg := config.MustLoadAPIConfig()
	log := logger.MustInit(cfg.Env)

	app := app.New(cfg, log)
	app.Run()
}
