// pbcli：运营后台命令行，见 docs/cli-design.md。
package main

import (
	"os"

	"github.com/costa92/picturebook-api/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Getenv, os.Stdin, os.Stdout, os.Stderr))
}
