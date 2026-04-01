package main

import (
	"github.com/BralyVN/okrs-api/bootstrap"
	"go.uber.org/fx"
)

// @title						API
// @version					1.0.0
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Enter your bearer token in the format: Bearer {token}
func main() {
	fx.New(bootstrap.All()).Run()
}
