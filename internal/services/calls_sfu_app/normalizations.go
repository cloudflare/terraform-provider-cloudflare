package calls_sfu_app

// preserveCallsSFUAppSecret keeps secret from state. Only create returns the
// secret (cffs handlers/calls/app.go AppRESTResponse), so a PUT response
// always leaves it null.
func preserveCallsSFUAppSecret(data *CallsSFUAppModel, state *CallsSFUAppModel) {
	if data == nil || state == nil || (!data.Secret.IsNull() && !data.Secret.IsUnknown()) {
		return
	}
	data.Secret = state.Secret
}
