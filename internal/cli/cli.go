// package cli implements the server's cli
package cli

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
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

	// Verbose defines the verbosity of the app
	Verbose bool

	// Watch defines the file path to watch for changes
	Watch string

	// ReloadDelay defines the delay after the last file change before reloading the browser
	ReloadDelay time.Duration

	// Ignore defines a list of file paths to ignore
	//
	// An empty slice means no path is to be ignored
	Ignore []string
}

// Parse parses args with the field values
// of [Config] being the default value for each flag
//
// Parse is atomic, meaning that if Parse fails due to parsing error
// or validation error, the [Config] will not be mutated
func (c *Config) Parse(args []string) error {

	// create a copy of the Config
	tempC := *c
	tempC.Ignore = make([]string, 0, len(c.Ignore))
	ignoreFlagProvided := false // used to indicate if the user provided --ignore

	flagSet := flag.NewFlagSet("lvs", flag.ContinueOnError)

	// define the flags
	flagSet.IntVar(&tempC.Port, "port", tempC.Port, "The tcp port number that the server listens on")
	flagSet.StringVar(&tempC.Addr, "hostname", tempC.Addr, "The hostname of the network interface for the server to use")
	flagSet.BoolVar(&tempC.Verbose, "verbose", tempC.Verbose, "The verbosity of the server")
	flagSet.StringVar(&tempC.Watch, "watch", tempC.Watch, "The file path to watch for changes")
	flagSet.DurationVar(&tempC.ReloadDelay, "reload-delay", tempC.ReloadDelay, "The delay after the last file change before reloading the browser")
	flagSet.Func("ignore", "The file paths to ignore", func(arg string) error {
		ignoreFlagProvided = true

		arg = strings.TrimSpace(arg)

		if arg == "" {
			// "" means the user doesnt want to ignore any path
			tempC.Ignore = tempC.Ignore[:0] // take an empty slice out of tempC.Ignore which preserves the cap
			return nil
		}

		// even if the a prev --ignore="" was provided, the arg provided to this function
		// takes precedence

		for _, path := range strings.Split(arg, ",") {
			path = strings.TrimSpace(path)

			if path == "" {
				return errors.New("malformed path")
			}

			tempC.Ignore = append(tempC.Ignore, path)
		}

		return nil
	})

	err := flagSet.Parse(args)

	if err != nil {
		return err
	}

	if !ignoreFlagProvided {
		tempC.Ignore = append(tempC.Ignore, c.Ignore...)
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

	if c.ReloadDelay < 0 {
		errs = append(errs, errors.New("A valid 'reload-delay' be positive"))
	}

	// check if the watch path exist
	if _, err := os.Stat(c.Watch); err != nil {
		errs = append(errs, err)
	}

	// we dont need to check if the paths in c.Ignore exist

	return errors.Join(errs...)
}
