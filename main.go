package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

const usage = "usage: facts-fixture -template DIR -out DIR -names FILE -seed TEXT -at TIME [-unique KEYS] [-addresses NETWORKS] | facts-fixture -version"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	templateDir := flag.String("template", "", "the *.jsonl of one real host, in `DIR`")
	out := flag.String("out", "", "write one directory per fake host in `DIR`, which must not exist")
	namesFile := flag.String("names", "", "one fake host a line, by name, in `FILE`")
	unique := flag.String("unique", "", "comma-separated property `KEYS` whose string values each host gets its own of, such as serial,mac_address")
	addresses := flag.String("addresses", "", "comma-separated `NETWORKS` whose addresses each host gets its own of, such as 10.0.0.0/8,2001:db8::/32")
	seed := flag.String("seed", "", "`TEXT` the machine IDs and unique values are derived from; the same seed gives the same hosts")
	at := flag.String("at", "", "generated_at of every record, as RFC 3339 `TIME`")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if flag.NArg() > 0 {
		return fmt.Errorf("unexpected arguments %q; %s", flag.Args(), usage)
	}
	if *showVersion {
		printVersion()
		return nil
	}
	if *templateDir == "" || *out == "" || *namesFile == "" || *seed == "" || *at == "" {
		return fmt.Errorf("-template, -out, -names, -seed and -at are required; %s", usage)
	}
	if _, err := time.Parse(time.RFC3339, *at); err != nil {
		return fmt.Errorf("-at: %w", err)
	}

	names, err := readNames(*namesFile)
	if err != nil {
		return err
	}
	templates, err := readTemplates(*templateDir)
	if err != nil {
		return err
	}
	f := fixture{out: *out, names: names, seed: *seed, at: *at}
	if *unique != "" {
		f.unique = uniquePattern(strings.Split(*unique, ","))
	}
	if *addresses != "" {
		f.networks, err = parseNetworks(*addresses)
	}
	if err != nil {
		return err
	}
	return writeFixture(templates, f)
}
