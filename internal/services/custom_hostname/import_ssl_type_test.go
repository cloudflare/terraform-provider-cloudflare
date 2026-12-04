package custom_hostname

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestImportSSLType(t *testing.T) {
	// The GET response's ssl.type is set on import, where there is no
	// configured value for no_refresh to keep.
	data := &CustomHostnameModel{SSL: &CustomHostnameSSLModel{Type: types.StringNull()}}
	importSSLType([]byte(`{"result":{"ssl":{"type":"dv"}}}`), data)
	if got := data.SSL.Type.ValueString(); got != "dv" {
		t.Fatalf("ssl.type = %q, want dv", got)
	}

	// A response without ssl.type leaves the value alone.
	data = &CustomHostnameModel{SSL: &CustomHostnameSSLModel{Type: types.StringNull()}}
	importSSLType([]byte(`{"result":{"ssl":{}}}`), data)
	if !data.SSL.Type.IsNull() {
		t.Fatalf("missing ssl.type: want null, got %v", data.SSL.Type)
	}

	// No ssl block in the model: nothing to set, no panic.
	data = &CustomHostnameModel{}
	importSSLType([]byte(`{"result":{"ssl":{"type":"dv"}}}`), data)
	if data.SSL != nil {
		t.Fatal("nil ssl: want it left nil")
	}
}
