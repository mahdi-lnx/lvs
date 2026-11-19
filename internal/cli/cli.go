// package cli implements the server's cli
package cli

// Config defines a cli config
type Config struct {

	// Port defines the os port the app is running on
	Port int

	// Hostname defines the IP of the network interface the server
	// is using
	Hostname string

	// Defines the verbosity of the app
	Verbose bool
}

func (c *Config) Parse(args []string) {

}

func (c *Config) Validate() {

}
