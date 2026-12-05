// This file is intentionally NOT code-generated.

package snippet

import (
	"mime"
	"mime/multipart"
)

// partFileName returns the filename parameter of a multipart part as the
// content endpoint sent it, or "" when the part has none.
// multipart.Part.FileName applies filepath.Base, which would read a module
// stored as `lib/helper.js` back as `helper.js`.
func partFileName(part *multipart.Part) string {
	_, params, err := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
	if err != nil {
		return ""
	}
	return params["filename"]
}
