// Command testdata prints seeded fake test data: names, emails, addresses, phones,
// companies, dates and person records, as text, JSON or CSV. Run "testdata --help".
package main

import (
	"os"

	"github.com/coreyhaines31/go-test-data/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:], os.Stdout, os.Stderr))
}
