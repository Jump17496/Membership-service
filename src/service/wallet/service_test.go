package wallet

import (
	"os"
	"testing"

	"repo.blockfint.com/kbao/kbao-membership-service/logger"
)

func TestMain(m *testing.M) {
	// Setup test environment
	os.Setenv("GO_ENV", "test")

	// Initialize logger for tests
	logger.InitLogger()

	// Run tests
	code := m.Run()

	// Exit with the same code as the test run
	os.Exit(code)
}
