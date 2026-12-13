// This file is intentionally NOT code-generated.

package dns_record

import "slices"

// txtMaxStringBytes is the longest character-string a TXT record can hold
// (RFC 1035 section 3.3).
const txtMaxStringBytes = 255

// txtContentEqual reports whether the DNS API stores the same TXT record for
// both contents.
//
// The API keeps content that is not wrapped in quotes as typed. Content that
// starts and ends with a quote is parsed as zone file TXT data, split into
// strings of at most 255 bytes, and returned re-quoted and re-escaped. A config
// of one long quoted string therefore comes back as several quoted strings
// separated by spaces.
func txtContentEqual(a, b string) bool {
	if a == b {
		return true
	}
	aStrings, aOK := txtCharacterStrings(a)
	bStrings, bOK := txtCharacterStrings(b)
	return aOK && bOK && slices.Equal(aStrings, bStrings)
}

// txtCharacterStrings returns the strings, as raw bytes, that the DNS API
// stores for quoted TXT content. It returns false for content the API keeps as
// typed, and for any form it does not mirror exactly (unquoted words between
// the strings, parentheses, comments), so callers fall back to comparing the
// content as typed.
func txtCharacterStrings(content string) ([]string, bool) {
	if len(content) <= 2 || content[0] != '"' || content[len(content)-1] != '"' {
		return nil, false
	}

	var strs []string
	i := 0
	for {
		if content[i] != '"' {
			return nil, false
		}
		i++

		var raw []byte
		closed := false
		for i < len(content) && !closed {
			c := content[i]
			switch {
			case c == '"':
				closed = true
				i++
			case c != '\\':
				raw = append(raw, c)
				i++
			case i+3 < len(content) && isDigit(content[i+1]) && isDigit(content[i+2]) && isDigit(content[i+3]):
				v := int(content[i+1]-'0')*100 + int(content[i+2]-'0')*10 + int(content[i+3]-'0')
				if v > 255 {
					return nil, false
				}
				raw = append(raw, byte(v))
				i += 4
			case i+1 < len(content):
				raw = append(raw, content[i+1])
				i += 2
			default:
				return nil, false
			}
		}
		if !closed {
			return nil, false
		}
		strs = append(strs, splitTXTString(raw)...)

		if i == len(content) {
			return strs, true
		}
		start := i
		for i < len(content) && (content[i] == ' ' || content[i] == '\t') {
			i++
		}
		if i == start || i == len(content) {
			return nil, false
		}
	}
}

// splitTXTString splits one quoted string into the 255-byte strings the API
// stores. An empty string stays a single empty string.
func splitTXTString(raw []byte) []string {
	if len(raw) == 0 {
		return []string{""}
	}
	var out []string
	for len(raw) > txtMaxStringBytes {
		out = append(out, string(raw[:txtMaxStringBytes]))
		raw = raw[txtMaxStringBytes:]
	}
	return append(out, string(raw))
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}
