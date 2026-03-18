package cmd

import "fmt"

var Commit = "dev"
var BuildDate = "unknown"

func versionString() string {
	return fmt.Sprintf("standupgen commit %s (built %s)", Commit, BuildDate)
}
