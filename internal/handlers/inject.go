package handlers

import (
	"bytes"
	"io"
	"slices"
	"unicode"

	"github.com/mahdi-lnx/lvs/internal/client"
)

// script contains the live-reload Js wrapped in HTML script tags
// for injection into HTML documents
var script = slices.Concat(
	[]byte("<!-- Live-reload script injected by lvs -->"),
	[]byte("<script type=\"module\">"),
	client.Script,
	[]byte("</script>"),
)

// asciiToLower returns a copy of s with ASCII uppercase letters
// converted to lowercase, leaving non-ASCII bytes unchanged
func asciiToLower[T ~[]byte | ~string](s T) T {
	result := slices.Clone([]byte(s))

	// note that in utf-8 each byte of a multi-byte character > 127;
	// hence iterating over the bytes works

	for i, v := range result {
		if v <= unicode.MaxASCII {
			result[i] = byte(unicode.ToLower(rune(v)))
		}
	}

	return T(result)
}

// injectScript inserts the live-reload [script] before the closing
// body or HTML tag, or appends it if neither tag is present
func injectScript(r io.Reader) (io.ReadSeeker, error) {
	buff, err := io.ReadAll(r)

	if err != nil {
		return nil, err
	}

	// If the file contains </body>, then we will insert the script before it.
	// If the file doesnt contain </body> but it contains </html>, then we will insert the script before </html>.
	// If the file doenst have </body> and </html>, then we will append the script to the end of the file

	lBuff := asciiToLower(buff)

	i := bytes.LastIndex(lBuff, []byte("</body>"))

	if i == -1 {
		i = bytes.LastIndex(lBuff, []byte("</html>"))
	}

	if i == -1 {
		i = len(lBuff)
	}

	// append the script at position i
	content := slices.Insert(buff, i, script...)

	return bytes.NewReader(content), nil
}
