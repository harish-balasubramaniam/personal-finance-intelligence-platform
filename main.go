package main

import (
	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/bootstrap"
)

func main() {
	app := bootstrap.Boot()

	app.Start()
}
