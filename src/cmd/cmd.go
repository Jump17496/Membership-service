package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/shopspring/decimal"
	"github.com/spf13/viper"
	"repo.blockfint.com/kbao/kbao-membership-service/database/postgresql"
	"repo.blockfint.com/kbao/kbao-membership-service/database/redis"
	"repo.blockfint.com/kbao/kbao-membership-service/global_variable"
	"repo.blockfint.com/kbao/kbao-membership-service/interface/http"
	"repo.blockfint.com/kbao/kbao-membership-service/logger"
	"repo.blockfint.com/kbao/kbao-membership-service/util/otel"
)

// Global Variable
var wg sync.WaitGroup
var configFile string
var enableDatabase bool
var enableRedis bool
var enableInterface bool
var isInitComponent bool = false
var otelProvider *otel.Provider

func initConfig() {
	// Init viper
	if configFile != "" {
		viper.SetConfigFile(configFile)
	} else {
		viper.AddConfigPath("./config")
		viper.AddConfigPath("..")
		viper.AddConfigPath(".")
		viper.AddConfigPath("/cfg")
		viper.AddConfigPath("../cfg")
		viper.SetConfigName("config")
	}

	// Read Config
	if err := viper.ReadInConfig(); err != nil {
		fmt.Fprintf(os.Stderr, "unable to read config: %v\n", err)
		os.Exit(1)
	}

	// Set Component Enable Flag
	enableInterface = viper.GetBool("Interface.Enable")
	enableDatabase = viper.GetBool("Database.Enable")
	enableRedis = viper.GetBool("Redis.Enable")

	// Parse Json Decimal to Float
	decimal.MarshalJSONWithoutQuotes = true
}

func initPostgresql() {
	wg.Add(1)

	postgresql.InitDatabasePool(false)
}

func shutdownPostgresql() {
	wg.Done()
}

func initRedis() {
	wg.Add(1)
	redis.Init()
}

func shutdownRedis() {
	redis.ShutDown()
	wg.Done()
}

func initListenInterface() {
	wg.Add(1)
	go func() {
		http.InitHttpServer()
		wg.Done()
	}()
}

func initListenOsSignal() {
	wg.Add(1)
	go func() {
		var count int
		chanOsSignal := make(chan os.Signal, 2)
		signal.Notify(chanOsSignal, syscall.SIGTERM, os.Interrupt)

		go func() {
			// Wait Os Signal
			for getSignal := range chanOsSignal {
				// Shutdown if Interrupt or SigTerm Signal is received
				if getSignal == os.Interrupt || getSignal == syscall.SIGTERM {
					count++
					// Get Twice Signal Force Exit without Waiting Close all Components
					if count == 2 {
						logger.Logger.Info("Forcefully exiting")
						os.Exit(1)
					}

					go func() {
						if enableDatabase {
							shutdownPostgresql()
						}
					}()

					go func() {
						if enableInterface {
							http.ShutdownHttpServer()
						}
					}()

					go func() {
						if enableRedis {
							shutdownRedis()
						}
					}()

					go func() {
						shutdownOtel()
					}()

					logger.Logger.Info("Signal SIGKILL caught. shutting down")
					logger.Logger.Info("Catching SIGKILL one more time will forcefully exit")

					wg.Done()
				}
			}
			close(chanOsSignal)
		}()
	}()
}

func initTimezone() {
	loc, err := time.LoadLocation(global_variable.TimeZone)
	if err != nil {
		logger.Logger.Error("unable to set timezone cuz: %s", err)
		os.Exit(0)
	}
	time.Local = loc
}

func initComponent() {

	if !isInitComponent {
		// Init Global Variable
		global_variable.InitVariable()

		// Init Otel
		initOtel()
	}

	isInitComponent = true
}

func initOtel() {
	ctx := context.Background()
	provider, err := otel.Init(ctx)
	if err != nil {
		logger.Logger.Errorf("unable to init otel: %v", err)
		return
	}
	otelProvider = provider
}

func shutdownOtel() {
	if otelProvider != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := otelProvider.Shutdown(ctx); err != nil {
			logger.Logger.Errorf("error shutting down otel provider: %v", err)
		}
	}
}
