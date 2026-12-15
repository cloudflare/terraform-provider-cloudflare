// This file is intentionally NOT code-generated.

package snippet

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The content endpoint names each multipart part after its file, as in
// `Content-Disposition: form-data; name="worker.js"; filename="worker.js"`.
// Read must keep those parts, or the state never holds the code and a change made
// outside Terraform never shows in a plan.
func TestUnmarshalMultipartKeepsPartsNamedAfterTheirFile(t *testing.T) {
	t.Parallel()

	const boundary = "snippet-boundary"
	body := "--" + boundary + "\r\n" +
		"Content-Disposition: form-data; name=\"main.js\"; filename=\"main.js\"\r\n" +
		"Content-Type: application/javascript+module\r\n\r\n" +
		"import { greet } from \"./helper.js\"\nexport default { async fetch(request) { return new Response(greet()) } }\r\n" +
		"--" + boundary + "\r\n" +
		"Content-Disposition: form-data; name=\"helper.js\"; filename=\"helper.js\"\r\n" +
		"Content-Type: application/javascript+module\r\n\r\n" +
		"export const greet = () => \"hello\"\r\n" +
		"--" + boundary + "--\r\n"

	var got SnippetModel
	if err := got.UnmarshalMultipart([]byte(body), "multipart/form-data; boundary="+boundary); err != nil {
		t.Fatalf("UnmarshalMultipart: %v", err)
	}
	if got.Files == nil || len(*got.Files) != 2 {
		t.Fatalf("files = %v, want two files", got.Files)
	}
	want := []struct{ name, content string }{
		{"main.js", "import { greet } from \"./helper.js\"\nexport default { async fetch(request) { return new Response(greet()) } }"},
		{"helper.js", "export const greet = () => \"hello\""},
	}
	for i, w := range want {
		attrs := (*got.Files)[i].Attributes()
		if !attrs["name"].Equal(types.StringValue(w.name)) || !attrs["content"].Equal(types.StringValue(w.content)) {
			t.Errorf("file %d = %v, want name %q with content %q", i, attrs, w.name, w.content)
		}
	}
}

// A part without a file name, such as a JSON metadata field, is not a file.
func TestUnmarshalMultipartSkipsPartsWithoutAFileName(t *testing.T) {
	t.Parallel()

	const boundary = "snippet-boundary"
	body := "--" + boundary + "\r\n" +
		"Content-Disposition: form-data; name=\"metadata\"\r\n\r\n" +
		"{\"main_module\":\"main.js\"}\r\n" +
		"--" + boundary + "\r\n" +
		"Content-Disposition: form-data; name=\"main.js\"; filename=\"main.js\"\r\n\r\n" +
		"export default {}\r\n" +
		"--" + boundary + "--\r\n"

	var got SnippetModel
	if err := got.UnmarshalMultipart([]byte(body), "multipart/form-data; boundary="+boundary); err != nil {
		t.Fatalf("UnmarshalMultipart: %v", err)
	}
	if got.Files == nil || len(*got.Files) != 1 || (*got.Files)[0].Name() != "main.js" {
		t.Fatalf("files = %v, want main.js only", got.Files)
	}
}

// A snippet uploaded with the dashboard or the API, which names each part after
// its file, must import with its code. Terraform uploads every file as a part
// named "files", which TestReadAfterImportSetsMainModule covers.
func TestImportReadsFilesOfASnippetUploadedOutsideTerraform(t *testing.T) {
	t.Parallel()

	const boundary = "snippet-boundary"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/zones/test-zone/snippets/test_snippet":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"success":true,"errors":[],"messages":[],"result":{"snippet_name":"test_snippet","created_on":"2026-01-01T00:00:00Z","modified_on":"2026-01-02T00:00:00Z"}}`)
		case req.Method == http.MethodGet && req.URL.Path == "/zones/test-zone/snippets/test_snippet/content":
			w.Header().Set("Content-Type", "multipart/form-data; boundary="+boundary)
			w.Header().Set("Cf-Entrypoint", "main.js")
			fmt.Fprintf(w, "--%[1]s\r\n"+
				"Content-Disposition: form-data; name=\"main.js\"; filename=\"main.js\"\r\n"+
				"Content-Type: application/javascript+module\r\n\r\n"+
				"export default {}\r\n"+
				"--%[1]s\r\n"+
				"Content-Disposition: form-data; name=\"helper.js\"; filename=\"helper.js\"\r\n"+
				"Content-Type: application/javascript+module\r\n\r\n"+
				"export const greet = () => \"hello\"\r\n"+
				"--%[1]s--\r\n", boundary)
		default:
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	r := &SnippetResource{client: cloudflare.NewClient(
		option.WithBaseURL(server.URL),
		option.WithAPIToken("test-token"),
		option.WithMaxRetries(0),
	)}
	ctx := context.Background()

	importResp := resource.ImportStateResponse{State: tfsdk.State{Schema: ResourceSchema(ctx)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "test-zone/test_snippet"}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("import failed: %v", importResp.Diagnostics)
	}
	readResp := resource.ReadResponse{State: importResp.State}
	r.Read(ctx, resource.ReadRequest{State: importResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read failed: %v", readResp.Diagnostics)
	}

	var got SnippetModel
	if diags := readResp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	if got.Files == nil || len(*got.Files) != 2 {
		t.Fatalf("files = %v, want main.js and helper.js", got.Files)
	}
	want := []struct{ name, content string }{
		{"main.js", "export default {}"},
		{"helper.js", "export const greet = () => \"hello\""},
	}
	for i, w := range want {
		attrs := (*got.Files)[i].Attributes()
		if !attrs["name"].Equal(types.StringValue(w.name)) || !attrs["content"].Equal(types.StringValue(w.content)) {
			t.Errorf("file %d = %v, want name %q with content %q", i, attrs, w.name, w.content)
		}
	}
}

// A file stored under a path keeps it: multipart.Part.FileName would drop the
// directory and read `lib/helper.js` back as `helper.js`.
func TestUnmarshalMultipartKeepsTheFilePath(t *testing.T) {
	t.Parallel()

	const boundary = "snippet-boundary"
	body := "--" + boundary + "\r\n" +
		"Content-Disposition: form-data; name=\"lib/helper.js\"; filename=\"lib/helper.js\"\r\n\r\n" +
		"export const greet = () => \"hello\"\r\n" +
		"--" + boundary + "--\r\n"

	var got SnippetModel
	if err := got.UnmarshalMultipart([]byte(body), "multipart/form-data; boundary="+boundary); err != nil {
		t.Fatalf("UnmarshalMultipart: %v", err)
	}
	if got.Files == nil || len(*got.Files) != 1 || (*got.Files)[0].Name() != "lib/helper.js" {
		t.Fatalf("files = %v, want lib/helper.js", got.Files)
	}
}
