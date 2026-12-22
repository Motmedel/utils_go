//go:build !go1.27

package claim_strings

import "encoding/json/v2"

var errSkipMarshaler = json.SkipFunc
