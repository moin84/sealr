package command

import (
	"fmt"
	"os"
	"os/user"
)

// LocalActor identifies the operator running a CLI command, for audit logs,
// as "cli:<user>@<host>".
func LocalActor() string {
	host, _ := os.Hostname()
	name := fmt.Sprintf("uid:%d", os.Getuid())
	if u, err := user.Current(); err == nil && u.Username != "" {
		name = u.Username
	}
	return fmt.Sprintf("cli:%s@%s", name, host)
}
