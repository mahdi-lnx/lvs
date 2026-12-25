// package cli implements the server's cli
package cli

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/mahdi-lnx/lvs/internal/filepathutil"
	multivalueflag "github.com/mahdi-lnx/lvs/internal/multivalueflag"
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

	// recursive defines wether the dir watching should be recursive
	Recursive bool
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
	flagSet.StringVar(&tempC.Watch, "watch", tempC.Watch, "The file path to watch for changes")
	flagSet.DurationVar(&tempC.ReloadDelay, "reload-delay", tempC.ReloadDelay, "The delay after the last file change before reloading the browser")
	flagSet.BoolVar(&tempC.Recursive, "recursive", tempC.Recursive, "Recursively watch all non-ignored subdirectories")

	ignoreFlag := &multivalueflag.MultiValueFlag[string]{FlagName: "ignore", DefaultValues: tempC.Ignore}
	flagSet.Var(ignoreFlag, "ignore", "The file paths to ignore")

	err := flagSet.Parse(args)

	if err != nil {
		return err
	}

	if flagSet.NArg() > 0 {
		return fmt.Errorf("lvs does not accept positional args: %q", flagSet.Args())
	}

	tempC.Ignore = ignoreFlag.GetFinalFlagValue()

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
		errs = append(errs, errors.New("A valid 'port' must be between 0 and 65,535"))
	}

	if _, err := net.LookupIP(c.Addr); c.Addr != "" && err != nil {
		errs = append(errs, fmt.Errorf("Could not resolve Addr '%s': %w", c.Addr, err))
	}

	if c.ReloadDelay < 0 {
		errs = append(errs, errors.New("A valid 'reload-delay' must be non-negative"))
	}

	if err := filepathutil.ValidateIgnorePatterns(c.Ignore); err != nil {
		errs = append(errs, err)
	}

	// check if the watch path exist
	if _, err := os.Stat(c.Watch); err != nil {
		errs = append(errs, err)
	}

	// we dont need to check if the paths in c.Ignore exist

	return errors.Join(errs...)
}
