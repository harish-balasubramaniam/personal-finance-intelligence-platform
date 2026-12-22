package tests

import (
	"github.com/goravel/framework/testing"

	"github.com/harish-balasubramaniam/personal-finance-intelligence-platform/bootstrap"
)

func init() {
	bootstrap.Boot()
}

type TestCase struct {
	testing.TestCase
}
