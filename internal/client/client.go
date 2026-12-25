// pacakge client provides the js client script
package client

import _ "embed"

//go:generate tsc

//go:embed script.js
var Script []byte
