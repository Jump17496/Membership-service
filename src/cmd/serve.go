package cmd

import (
	"github.com/spf13/cobra"
	"repo.blockfint.com/kbao/kbao-membership-service/logger"
)

var MembershipServiceCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start Membership API Service",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Init Logger
		logger.InitLogger()

		// Init Component
		initComponent()

		initTimezone()

		// Init Listen OS Signal
		initListenOsSignal()

		// Init Database
		if enableDatabase {
			initPostgresql()
		}

		// Init Redis
		if enableRedis {
			initRedis()
		}

		// Init Interface
		if enableInterface {
			initListenInterface()
		}

		logger.Logger.Info("Membership API is running")

		// Waiting for Component Shut Down
		wg.Wait()

		// Flush Log
		logger.SyncLogger()

		return nil

	},
}

func init() {
	rootCmd.AddCommand(MembershipServiceCmd)
}
