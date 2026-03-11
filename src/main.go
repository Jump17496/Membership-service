package main

import (
	"repo.blockfint.com/kbao/kbao-membership-service/cmd"
	_ "repo.blockfint.com/kbao/kbao-membership-service/docs"
)

// @BasePath /api/v1
// @Title API Spec KBAO Membership Service
// @Version 1.0.0
// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	cmd.Execute()
}
