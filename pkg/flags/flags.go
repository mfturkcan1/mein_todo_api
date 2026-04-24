package flags

import (
	"flag"
)

type AppFlags struct {
	IsDebug bool
}

func NewFlags() *AppFlags {
	appFlags := &AppFlags{}

	appFlags.Parse()

	return appFlags
}

func (af *AppFlags) Parse() {
	// Read flag variables
	isDebug := flag.Bool("is-debug", false, "is debug information")

	// Parse
	flag.Parse()

	// Assign to app flags
	af.IsDebug = *isDebug
}
