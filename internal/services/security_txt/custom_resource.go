package security_txt

import "github.com/tidwall/gjson"

func isSecurityTXTResponseEmpty(body []byte) bool {
	if len(body) == 0 {
		return true
	}

	response := gjson.ParseBytes(body)
	if response.Type == gjson.String {
		return response.String() == ""
	}

	result := response.Get("result")
	return result.Type == gjson.String && result.String() == ""
}
