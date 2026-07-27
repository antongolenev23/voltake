package main

import (
	"github.com/antongolenev23/voltake-services/pkg/logger"
	"github.com/antongolenev23/voltake-services/services/booking/internal/config"
	"github.com/antongolenev23/voltake-services/services/booking/internal/worker"
)

func main() {
	cfg := config.MustLoadWorkerConfig()
	log := logger.MustInit(cfg.Env)

	worker := worker.New(cfg, log)
	worker.Run()
}
