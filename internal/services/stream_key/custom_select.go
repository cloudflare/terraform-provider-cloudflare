// This file is intentionally NOT code-generated.
// GET /accounts/{account_id}/stream/keys lists every signing key of the account
// and the API has no per-key GET, so import and the data source have to say
// which key they mean themselves.

package stream_key

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const streamKeyImportFormat = "<account_id>/<key_id>"

// parseStreamKeyImportID splits "<account_id>/<key_id>". A bare
// "<account_id>", the form earlier versions documented, parses with an empty
// keyID so that ImportState can list the account's keys in its error.
func parseStreamKeyImportID(id string) (accountID string, keyID string, diags diag.Diagnostics) {
	segments := strings.Split(id, "/")
	if len(segments) > 2 {
		diags.AddError("invalid ID", fmt.Sprintf("expected urlencoded segments %q, got %q", streamKeyImportFormat, id))
		return
	}

	for i, segment := range segments {
		value, err := url.PathUnescape(segment)
		if err != nil || value == "" {
			diags.AddError("invalid ID", fmt.Sprintf("expected urlencoded segments %q, got %q", streamKeyImportFormat, id))
			return
		}
		if i == 0 {
			accountID = value
		} else {
			keyID = value
		}
	}
	return
}

// missingStreamKeyImportID is the error for an import ID with no key id.
// Every signing key of an account is equally valid, so the import ID has to
// name one. keys lists the account's keys when they could be fetched; nil
// with listErr set means they could not.
func missingStreamKeyImportID(accountID string, keys []StreamKeyModel, listErr error) (diags diag.Diagnostics) {
	detail := fmt.Sprintf("The import ID %q does not say which Stream signing key to import. Use the ID %q, for example %q.", accountID, streamKeyImportFormat, accountID+"/<key_id>")
	switch {
	case listErr != nil:
		detail += fmt.Sprintf(" The account's keys could not be listed: %s", listErr)
	case len(keys) == 0:
		detail += fmt.Sprintf(" Account %q has no Stream signing keys.", accountID)
	default:
		detail += fmt.Sprintf(" The keys of account %q are: %s.", accountID, strings.Join(streamKeyIDs(keys), ", "))
	}
	diags.AddError("invalid ID", detail)
	return
}

// streamKeyImportRequestError reports a failed key list request on import. An
// import ID with no key id gets the import format error, which matters more.
func streamKeyImportRequestError(accountID string, keyID string, err error) (diags diag.Diagnostics) {
	if keyID == "" {
		return missingStreamKeyImportID(accountID, nil, err)
	}
	diags.AddError("failed to make http request", err.Error())
	return
}

// importStreamKeyFromList binds data to the signing key keyID of the list
// response. An empty keyID is an error that lists the account's keys.
func importStreamKeyFromList(data *StreamKeyModel, keyID string, body []byte) (diags diag.Diagnostics) {
	accountID := data.AccountID.ValueString()
	keys, err := decodeStreamKeyList(body)
	if err != nil {
		if keyID == "" {
			return missingStreamKeyImportID(accountID, nil, err)
		}
		diags.AddError("failed to deserialize http request", err.Error())
		return
	}

	if keyID == "" {
		return missingStreamKeyImportID(accountID, keys, nil)
	}

	for _, key := range keys {
		if key.ID.ValueString() == keyID {
			applyListedStreamKey(data, key)
			return
		}
	}

	diags.AddError("signing key not found", fmt.Sprintf("Account %q has no Stream signing key %q.", accountID, keyID))
	return
}

// recoverStreamKeyFromList handles a state with no key id, as written by
// imports with earlier versions. With exactly one key on the account there is
// only one key the state can mean, so it is bound with a warning. With several
// keys none can be picked, since every key is equally valid, so data is left
// unchanged with a warning that asks for a re-import; erroring on refresh would
// block every plan. It reports whether the resource stays in state; false
// means the account has no keys left.
func recoverStreamKeyFromList(data *StreamKeyModel, body []byte) (keep bool, diags diag.Diagnostics) {
	keys, err := decodeStreamKeyList(body)
	if err != nil {
		diags.AddError("failed to deserialize http request", err.Error())
		return false, diags
	}

	accountID := data.AccountID.ValueString()
	switch len(keys) {
	case 0:
		diags.AddWarning("Resource not found", fmt.Sprintf("Account %q has no Stream signing keys, so the resource will be removed from state.", accountID))
		return false, diags
	case 1:
		applyListedStreamKey(data, keys[0])
		keyID := keys[0].ID.ValueString()
		diags.AddWarning(
			"signing key recovered",
			fmt.Sprintf("The state of this resource had no key id, as left by an import with an earlier provider version. It is now bound to %q, the only Stream signing key of account %q. Re-importing it with the ID %q is recommended, for example %q.", keyID, accountID, streamKeyImportFormat, accountID+"/"+keyID),
		)
	default:
		diags.AddWarning(
			"signing key not identified",
			fmt.Sprintf("The state of this resource has no key id, as left by an import with an earlier provider version, and account %q has %d Stream signing keys: %s. The resource is kept in state unchanged. Remove it from state with terraform state rm and import it again with the ID %q, for example %q.", accountID, len(keys), strings.Join(streamKeyIDs(keys), ", "), streamKeyImportFormat, accountID+"/<key_id>"),
		)
	}
	return true, diags
}

// streamKeyIDForDelete returns the id of the signing key Delete removes. A
// state with no key id, as recoverStreamKeyFromList keeps on an account with
// several keys, names no key, so Delete must not call the API for it.
func streamKeyIDForDelete(data *StreamKeyModel) (keyID string, diags diag.Diagnostics) {
	keyID = resolveStreamKeyID(data)
	if keyID == "" {
		accountID := data.AccountID.ValueString()
		diags.AddError(
			"signing key not identified",
			fmt.Sprintf("The state of this resource has no key id, as left by an import with an earlier provider version, so it does not say which Stream signing key of account %q to delete. Remove it from state with terraform state rm and import it again with the ID %q, for example %q, then destroy it. To only stop managing it, remove it from state with terraform state rm.", accountID, streamKeyImportFormat, accountID+"/<key_id>"),
		)
	}
	return
}

// selectStreamKeyForDataSource fills created and key_id from the signing key
// the data source selects: the key whose id or key_id equals the configured
// key_id or, when key_id is not set, the account's only key. Every key is
// equally valid, so with several keys and no key_id it is an error.
func selectStreamKeyForDataSource(data *StreamKeyDataSourceModel, body []byte) (diags diag.Diagnostics) {
	keys, err := decodeStreamKeyList(body)
	if err != nil {
		diags.AddError("failed to deserialize http request", err.Error())
		return
	}

	accountID := data.AccountID.ValueString()
	want := data.KeyID.ValueString()
	if want != "" {
		for _, key := range keys {
			if key.ID.ValueString() == want || key.KeyID.ValueString() == want {
				data.Created = key.Created
				return
			}
		}
		diags.AddError("signing key not found", fmt.Sprintf("Account %q has no Stream signing key %q.", accountID, want))
		return
	}

	switch len(keys) {
	case 0:
		// Earlier versions returned nulls here without an error, so a config
		// that reads an account with no keys keeps working.
		diags.AddWarning("signing key not found", fmt.Sprintf("Account %q has no Stream signing keys, so created and key_id are null.", accountID))
		data.Created = timetypes.NewRFC3339Null()
		data.KeyID = types.StringNull()
	case 1:
		data.Created = keys[0].Created
		data.KeyID = keys[0].KeyID
		if data.KeyID.IsNull() {
			data.KeyID = keys[0].ID
		}
	default:
		diags.AddError(
			"signing key not specified",
			fmt.Sprintf("Account %q has %d Stream signing keys and none is preferred. Set key_id to the one to read. The keys are: %s.", accountID, len(keys), strings.Join(streamKeyIDs(keys), ", ")),
		)
	}
	return
}

func streamKeyIDs(keys []StreamKeyModel) []string {
	ids := make([]string, 0, len(keys))
	for _, key := range keys {
		ids = append(ids, key.ID.ValueString())
	}
	return ids
}
