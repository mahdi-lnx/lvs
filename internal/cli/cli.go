// package cli implements the server's cli
package cli

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
)

// Config defines a cli config
type Config struct {

	// Port defines the os port the app is running on
	//
	// 0 indicates any available ports
	Port int

	// Addr defines the IP of the network interface the server is using
	//
	// Addr can be a valid IPv4, IPv6, or a valid local domain that resolves to
	// one of those
	//
	// An empty string means the IPs of all network interfaces
	Addr string

	// Defines the verbosity of the app
	Verbose bool

	// The dir/file to watch for changes
	//
	// If a dir path is given, then the watch
	// will be recursive
	Watch string
}

// Parse parses args with the field values
// of [Config] being the default value for each flag
//
// Parse is atomic, meaning that if Parse fails due to parsing error
// or validation error, the [Config] will not be mutated
func (c *Config) Parse(args []string) error {

	// create a copy of the Config
	tempC := *c

	flagSet := flag.NewFlagSet("lvs", flag.ContinueOnError)

	// define the flags
	flagSet.IntVar(&tempC.Port, "port", tempC.Port, "The tcp port number that the server listens on")
	flagSet.StringVar(&tempC.Addr, "hostname", tempC.Addr, "The hostname of the network interface for the server to use")
	flagSet.BoolVar(&tempC.Verbose, "verbose", tempC.Verbose, "The verbosity of the server")
	flagSet.StringVar(&tempC.Watch, "watch", tempC.Watch, "The dir/file path to watch for changes")

	err := flagSet.Parse(args)

	if err != nil {
		return err
	}

	err = tempC.validate()

	if err != nil {
		return err
	}

	// update c
	*c = tempC

	return nil
}

// validate validates [Config]
func (c *Config) validate() error {
	var errs []error

	if c.Port < 0 || c.Port > 65_535 {
		errs = append(errs, errors.New("A valid 'port' must be >= 0 and < 65,535"))
	}

	if _, err := net.LookupIP(c.Addr); c.Addr != "" && err != nil {
		errs = append(errs, fmt.Errorf("Could not resolve Addr '%s': %w", c.Addr, err))
	}

	if _, err := os.Stat(c.Watch); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}
