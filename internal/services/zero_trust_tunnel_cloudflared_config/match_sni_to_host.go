// This file is intentionally NOT code-generated.

package zero_trust_tunnel_cloudflared_config

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The API field matchSNItoHost is generated as match_sn_ito_host: the generator
// splits "SNIto" as "SN" + "Ito" (GitHub issue #7508). match_sni_to_host is the
// name to use, and match_sn_ito_host stays as a deprecated alias so existing
// configs and state keep working. Both attributes map to the one API field.
//
// Only MatchSnItoHost carries the JSON tag, so it is the one sent and decoded.
// Before a request, foldMatchSNIToHost copies match_sni_to_host into it. After
// a response, matchSNIToHostSpellings puts the API's value back under the name
// the prior plan or state used: the deprecated name if that was set, otherwise
// match_sni_to_host (including on import). The data source fills both names
// (copyMatchSNIToHostInDataSourceState).

type matchSNIToHostSpelling int

const (
	matchSNIToHostUnset matchSNIToHostSpelling = iota
	matchSNIToHostPreferred
	matchSNIToHostDeprecated
)

func spellingOf(preferred, deprecated types.Bool) matchSNIToHostSpelling {
	switch {
	case !preferred.IsNull():
		return matchSNIToHostPreferred
	case !deprecated.IsNull():
		return matchSNIToHostDeprecated
	default:
		return matchSNIToHostUnset
	}
}

// matchSNIToHostSpellings records which name each origin_request used, for
// config.origin_request and for each ingress rule by position.
type matchSNIToHostSpellings struct {
	top     matchSNIToHostSpelling
	ingress []matchSNIToHostSpelling
}

func captureMatchSNIToHostSpellings(m *ZeroTrustTunnelCloudflaredConfigModel) matchSNIToHostSpellings {
	var s matchSNIToHostSpellings
	if m == nil || m.Config == nil {
		return s
	}
	if o := m.Config.OriginRequest; o != nil {
		s.top = spellingOf(o.MatchSniToHost, o.MatchSnItoHost)
	}
	if m.Config.Ingress != nil {
		for _, ing := range *m.Config.Ingress {
			spelling := matchSNIToHostUnset
			if ing != nil && ing.OriginRequest != nil {
				spelling = spellingOf(ing.OriginRequest.MatchSniToHost, ing.OriginRequest.MatchSnItoHost)
			}
			s.ingress = append(s.ingress, spelling)
		}
	}
	return s
}

// apply moves the decoded API value, which is in MatchSnItoHost, under the
// recorded name and nulls the other attribute.
func (s matchSNIToHostSpellings) apply(m *ZeroTrustTunnelCloudflaredConfigModel) {
	if m == nil || m.Config == nil {
		return
	}
	if o := m.Config.OriginRequest; o != nil {
		o.MatchSniToHost, o.MatchSnItoHost = splitMatchSNIToHost(o.MatchSnItoHost, s.top)
	}
	if m.Config.Ingress == nil {
		return
	}
	for i, ing := range *m.Config.Ingress {
		if ing == nil || ing.OriginRequest == nil {
			continue
		}
		spelling := matchSNIToHostUnset
		if i < len(s.ingress) {
			spelling = s.ingress[i]
		}
		o := ing.OriginRequest
		o.MatchSniToHost, o.MatchSnItoHost = splitMatchSNIToHost(o.MatchSnItoHost, spelling)
	}
}

func splitMatchSNIToHost(value types.Bool, spelling matchSNIToHostSpelling) (preferred, deprecated types.Bool) {
	if spelling == matchSNIToHostDeprecated {
		return types.BoolNull(), value
	}
	return value, types.BoolNull()
}

// foldMatchSNIToHost copies match_sni_to_host into the attribute that is sent
// to the API. Run it on a plan or state model before marshalling it. It leaves
// MatchSniToHost set, so captureMatchSNIToHostSpellings still sees which name
// the user wrote.
func foldMatchSNIToHost(m *ZeroTrustTunnelCloudflaredConfigModel) {
	if m == nil || m.Config == nil {
		return
	}
	if o := m.Config.OriginRequest; o != nil && !o.MatchSniToHost.IsNull() {
		o.MatchSnItoHost = o.MatchSniToHost
	}
	if m.Config.Ingress == nil {
		return
	}
	for _, ing := range *m.Config.Ingress {
		if ing != nil && ing.OriginRequest != nil && !ing.OriginRequest.MatchSniToHost.IsNull() {
			ing.OriginRequest.MatchSnItoHost = ing.OriginRequest.MatchSniToHost
		}
	}
}

// copyMatchSNIToHostInDataSourceState copies match_sn_ito_host, which the data
// source decodes from the API, into match_sni_to_host, for config.origin_request
// and each ingress rule's origin_request.
func copyMatchSNIToHostInDataSourceState(ctx context.Context, state *tfsdk.State) (diags diag.Diagnostics) {
	config := path.Root("config")
	originRequests := []path.Path{config.AtName("origin_request")}
	var ingress customfield.NestedObjectList[ZeroTrustTunnelCloudflaredConfigConfigIngressDataSourceModel]
	diags.Append(state.GetAttribute(ctx, config.AtName("ingress"), &ingress)...)
	for i := range ingress.Elements() {
		originRequests = append(originRequests, config.AtName("ingress").AtListIndex(i).AtName("origin_request"))
	}
	for _, originRequest := range originRequests {
		var value types.Bool
		diags.Append(state.GetAttribute(ctx, originRequest.AtName("match_sn_ito_host"), &value)...)
		if diags.HasError() {
			return diags
		}
		if value.IsNull() {
			continue
		}
		diags.Append(state.SetAttribute(ctx, originRequest.AtName("match_sni_to_host"), value)...)
	}
	return diags
}
