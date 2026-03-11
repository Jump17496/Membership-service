package cmd

import (
	"github.com/spf13/cobra"
	"repo.blockfint.com/kbao/kbao-membership-service/database/postgresql"
	"repo.blockfint.com/kbao/kbao-membership-service/database/postgresql/migration"
	"repo.blockfint.com/kbao/kbao-membership-service/logger"
)

var forceMigrate bool = false

var MigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Migrate Membership API Database",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Init Logger
		logger.InitLogger()

		initComponent()

		initTimezone()

		migration.Migrate(false, -1, forceMigrate, false)
		postgresql.InitDatabasePool(false)
		logger.SyncLogger()

		return nil
	},
}

func init() {
	rootCmd.AddCommand(MigrateCmd)
	MigrateCmd.PersistentFlags().BoolVar(&forceMigrate, "force", false, "force migrate (default is false)")
}
