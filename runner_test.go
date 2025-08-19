//go:build test_no_robotgo

package main

import (
	"fmt"

	"github.com/urfave/cli/v2"
	"go.uber.org/zap"
)

// run is a dummy action for testing purposes.
// It does nothing and returns no error, allowing tests to compile
// without the cgo dependencies of robotgo.
func run(c *cli.Context, logger *zap.Logger) error {
	logger.Info("Running in test mode, robotgo functionality is disabled.")
	fmt.Println("DUMMY RUNNER - NO HOTKEY")
	return nil
}
