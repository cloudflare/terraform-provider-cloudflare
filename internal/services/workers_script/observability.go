// This file is intentionally NOT code-generated.

package workers_script

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// normalizeObservabilityDefaults clears the observability values that GET
// /workers/scripts/{name}/settings fills in for fields the last upload left
// out. The service stores only what the upload sent, then makes the settings
// explicit on read: head_sampling_rate defaults to 1, logs and traces are
// always returned, and their unset fields get defaults. An upload without a
// field resets it to that same default, so a value that matches what the
// service returns for an unset field stays null when prior state has it null.
// Any other value is kept, so a change made outside Terraform still shows as
// drift.
func normalizeObservabilityDefaults(obs, prior *WorkersScriptMetadataObservabilityModel) {
	if obs == nil {
		return
	}
	if prior == nil {
		prior = &WorkersScriptMetadataObservabilityModel{}
	}

	rate := types.Float64Value(1)
	if !obs.HeadSamplingRate.IsNull() && !obs.HeadSamplingRate.IsUnknown() {
		rate = obs.HeadSamplingRate
	}

	if prior.Traces == nil {
		if isDefaultObservabilityTraces(obs.Traces, rate) {
			obs.Traces = nil
		}
	} else if obs.Traces != nil {
		nullIfDefault(&obs.Traces.Enabled, prior.Traces.Enabled, types.BoolValue(false))
		nullIfDefault(&obs.Traces.HeadSamplingRate, prior.Traces.HeadSamplingRate, rate)
	}

	if prior.Logs == nil {
		if isDefaultObservabilityLogs(obs.Logs, obs.Enabled, rate) {
			obs.Logs = nil
		}
	} else if obs.Logs != nil {
		nullIfDefault(&obs.Logs.HeadSamplingRate, prior.Logs.HeadSamplingRate, rate)
	}

	if prior.Issues != nil && obs.Issues != nil {
		nullIfDefault(&obs.Issues.Enabled, prior.Issues.Enabled, types.BoolValue(false))
	}

	nullIfDefault(&obs.HeadSamplingRate, prior.HeadSamplingRate, types.Float64Value(1))
}

// nullIfDefault keeps a field null when prior state has it null and the API
// returned its default. The zero value of types.Bool and types.Float64 is null.
func nullIfDefault[T attr.Value](got *T, prior T, def T) {
	if prior.IsNull() && (*got).Equal(def) {
		var null T
		*got = null
	}
}

func isDefaultObservabilityTraces(t *WorkersScriptMetadataObservabilityTracesModel, rate types.Float64) bool {
	return t != nil &&
		t.Enabled.Equal(types.BoolValue(false)) &&
		t.HeadSamplingRate.Equal(rate) &&
		t.Persist.Equal(types.BoolValue(true)) &&
		(t.Destinations == nil || len(*t.Destinations) == 0) &&
		t.PropagationPolicy.IsNull()
}

func isDefaultObservabilityLogs(l *WorkersScriptMetadataObservabilityLogsModel, enabled types.Bool, rate types.Float64) bool {
	return l != nil &&
		l.Enabled.Equal(types.BoolValue(enabled.ValueBool())) &&
		l.HeadSamplingRate.Equal(rate) &&
		l.Persist.Equal(types.BoolValue(true)) &&
		l.InvocationLogs.Equal(types.BoolValue(true)) &&
		(l.Destinations == nil || len(*l.Destinations) == 0)
}
