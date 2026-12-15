// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package ai_gateway

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/apiquery"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/param"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/internal/requestconfig"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/packages/pagination"
)

// ModelAliasService contains methods and other services that help with interacting
// with the cloudflare API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewModelAliasService] method instead.
type ModelAliasService struct {
	Options []option.RequestOption
}

// NewModelAliasService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewModelAliasService(opts ...option.RequestOption) (r *ModelAliasService) {
	r = &ModelAliasService{}
	r.Options = opts
	return
}

// Creates a model alias on a gateway: a named, ordered list of catalog models,
// each optionally restricted to providers. Requests address it as `custom/<name>`.
func (r *ModelAliasService) New(ctx context.Context, gatewayID string, params ModelAliasNewParams, opts ...option.RequestOption) (res *ModelAliasNewResponse, err error) {
	var env ModelAliasNewResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if gatewayID == "" {
		err = errors.New("missing required gateway_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/gateways/%s/model_aliases", params.AccountID, gatewayID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Replaces a model alias. Omitting `routing` clears any previously stored routing
// options.
func (r *ModelAliasService) Update(ctx context.Context, gatewayID string, id string, params ModelAliasUpdateParams, opts ...option.RequestOption) (res *ModelAliasUpdateResponse, err error) {
	var env ModelAliasUpdateResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if gatewayID == "" {
		err = errors.New("missing required gateway_id parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/gateways/%s/model_aliases/%s", params.AccountID, gatewayID, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Lists the model aliases configured on a gateway, sorted by name.
func (r *ModelAliasService) List(ctx context.Context, gatewayID string, params ModelAliasListParams, opts ...option.RequestOption) (res *pagination.V4PagePaginationArray[ModelAliasListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if gatewayID == "" {
		err = errors.New("missing required gateway_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/gateways/%s/model_aliases", params.AccountID, gatewayID)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, params, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Lists the model aliases configured on a gateway, sorted by name.
func (r *ModelAliasService) ListAutoPaging(ctx context.Context, gatewayID string, params ModelAliasListParams, opts ...option.RequestOption) *pagination.V4PagePaginationArrayAutoPager[ModelAliasListResponse] {
	return pagination.NewV4PagePaginationArrayAutoPager(r.List(ctx, gatewayID, params, opts...))
}

// Deletes a model alias from a gateway.
func (r *ModelAliasService) Delete(ctx context.Context, gatewayID string, id string, body ModelAliasDeleteParams, opts ...option.RequestOption) (res *ModelAliasDeleteResponse, err error) {
	var env ModelAliasDeleteResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if body.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if gatewayID == "" {
		err = errors.New("missing required gateway_id parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/gateways/%s/model_aliases/%s", body.AccountID, gatewayID, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

// Retrieves a model alias configured on a gateway.
func (r *ModelAliasService) Get(ctx context.Context, gatewayID string, id string, query ModelAliasGetParams, opts ...option.RequestOption) (res *ModelAliasGetResponse, err error) {
	var env ModelAliasGetResponseEnvelope
	opts = slices.Concat(r.Options, opts)
	if query.AccountID.Value == "" {
		err = errors.New("missing required account_id parameter")
		return nil, err
	}
	if gatewayID == "" {
		err = errors.New("missing required gateway_id parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("accounts/%s/ai-gateway/gateways/%s/model_aliases/%s", query.AccountID, gatewayID, id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Result
	return res, nil
}

type ModelAliasNewResponse struct {
	ID        string                       `json:"id" api:"required"`
	CreatedAt int64                        `json:"created_at" api:"required"`
	GatewayID string                       `json:"gateway_id" api:"required"`
	Models    []ModelAliasNewResponseModel `json:"models" api:"required"`
	Name      string                       `json:"name" api:"required"`
	UpdatedAt int64                        `json:"updated_at" api:"required"`
	Routing   ModelAliasNewResponseRouting `json:"routing" api:"nullable"`
	JSON      modelAliasNewResponseJSON    `json:"-"`
}

// modelAliasNewResponseJSON contains the JSON metadata for the struct
// [ModelAliasNewResponse]
type modelAliasNewResponseJSON struct {
	ID          apijson.Field
	CreatedAt   apijson.Field
	GatewayID   apijson.Field
	Models      apijson.Field
	Name        apijson.Field
	UpdatedAt   apijson.Field
	Routing     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasNewResponseJSON) RawJSON() string {
	return r.raw
}

type ModelAliasNewResponseModel struct {
	Model     string                         `json:"model" api:"required"`
	Providers []string                       `json:"providers"`
	JSON      modelAliasNewResponseModelJSON `json:"-"`
}

// modelAliasNewResponseModelJSON contains the JSON metadata for the struct
// [ModelAliasNewResponseModel]
type modelAliasNewResponseModelJSON struct {
	Model       apijson.Field
	Providers   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasNewResponseModel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasNewResponseModelJSON) RawJSON() string {
	return r.raw
}

type ModelAliasNewResponseRouting struct {
	Algorithm ModelAliasNewResponseRoutingAlgorithm `json:"algorithm"`
	Mode      ModelAliasNewResponseRoutingMode      `json:"mode"`
	JSON      modelAliasNewResponseRoutingJSON      `json:"-"`
}

// modelAliasNewResponseRoutingJSON contains the JSON metadata for the struct
// [ModelAliasNewResponseRouting]
type modelAliasNewResponseRoutingJSON struct {
	Algorithm   apijson.Field
	Mode        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasNewResponseRouting) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasNewResponseRoutingJSON) RawJSON() string {
	return r.raw
}

type ModelAliasNewResponseRoutingAlgorithm string

const (
	ModelAliasNewResponseRoutingAlgorithmPreferred ModelAliasNewResponseRoutingAlgorithm = "preferred"
	ModelAliasNewResponseRoutingAlgorithmSmart     ModelAliasNewResponseRoutingAlgorithm = "smart"
)

func (r ModelAliasNewResponseRoutingAlgorithm) IsKnown() bool {
	switch r {
	case ModelAliasNewResponseRoutingAlgorithmPreferred, ModelAliasNewResponseRoutingAlgorithmSmart:
		return true
	}
	return false
}

type ModelAliasNewResponseRoutingMode string

const (
	ModelAliasNewResponseRoutingModeCost ModelAliasNewResponseRoutingMode = "cost"
	ModelAliasNewResponseRoutingModeBest ModelAliasNewResponseRoutingMode = "best"
)

func (r ModelAliasNewResponseRoutingMode) IsKnown() bool {
	switch r {
	case ModelAliasNewResponseRoutingModeCost, ModelAliasNewResponseRoutingModeBest:
		return true
	}
	return false
}

type ModelAliasUpdateResponse struct {
	ID        string                          `json:"id" api:"required"`
	CreatedAt int64                           `json:"created_at" api:"required"`
	GatewayID string                          `json:"gateway_id" api:"required"`
	Models    []ModelAliasUpdateResponseModel `json:"models" api:"required"`
	Name      string                          `json:"name" api:"required"`
	UpdatedAt int64                           `json:"updated_at" api:"required"`
	Routing   ModelAliasUpdateResponseRouting `json:"routing" api:"nullable"`
	JSON      modelAliasUpdateResponseJSON    `json:"-"`
}

// modelAliasUpdateResponseJSON contains the JSON metadata for the struct
// [ModelAliasUpdateResponse]
type modelAliasUpdateResponseJSON struct {
	ID          apijson.Field
	CreatedAt   apijson.Field
	GatewayID   apijson.Field
	Models      apijson.Field
	Name        apijson.Field
	UpdatedAt   apijson.Field
	Routing     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasUpdateResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasUpdateResponseJSON) RawJSON() string {
	return r.raw
}

type ModelAliasUpdateResponseModel struct {
	Model     string                            `json:"model" api:"required"`
	Providers []string                          `json:"providers"`
	JSON      modelAliasUpdateResponseModelJSON `json:"-"`
}

// modelAliasUpdateResponseModelJSON contains the JSON metadata for the struct
// [ModelAliasUpdateResponseModel]
type modelAliasUpdateResponseModelJSON struct {
	Model       apijson.Field
	Providers   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasUpdateResponseModel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasUpdateResponseModelJSON) RawJSON() string {
	return r.raw
}

type ModelAliasUpdateResponseRouting struct {
	Algorithm ModelAliasUpdateResponseRoutingAlgorithm `json:"algorithm"`
	Mode      ModelAliasUpdateResponseRoutingMode      `json:"mode"`
	JSON      modelAliasUpdateResponseRoutingJSON      `json:"-"`
}

// modelAliasUpdateResponseRoutingJSON contains the JSON metadata for the struct
// [ModelAliasUpdateResponseRouting]
type modelAliasUpdateResponseRoutingJSON struct {
	Algorithm   apijson.Field
	Mode        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasUpdateResponseRouting) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasUpdateResponseRoutingJSON) RawJSON() string {
	return r.raw
}

type ModelAliasUpdateResponseRoutingAlgorithm string

const (
	ModelAliasUpdateResponseRoutingAlgorithmPreferred ModelAliasUpdateResponseRoutingAlgorithm = "preferred"
	ModelAliasUpdateResponseRoutingAlgorithmSmart     ModelAliasUpdateResponseRoutingAlgorithm = "smart"
)

func (r ModelAliasUpdateResponseRoutingAlgorithm) IsKnown() bool {
	switch r {
	case ModelAliasUpdateResponseRoutingAlgorithmPreferred, ModelAliasUpdateResponseRoutingAlgorithmSmart:
		return true
	}
	return false
}

type ModelAliasUpdateResponseRoutingMode string

const (
	ModelAliasUpdateResponseRoutingModeCost ModelAliasUpdateResponseRoutingMode = "cost"
	ModelAliasUpdateResponseRoutingModeBest ModelAliasUpdateResponseRoutingMode = "best"
)

func (r ModelAliasUpdateResponseRoutingMode) IsKnown() bool {
	switch r {
	case ModelAliasUpdateResponseRoutingModeCost, ModelAliasUpdateResponseRoutingModeBest:
		return true
	}
	return false
}

type ModelAliasListResponse struct {
	ID        string                        `json:"id" api:"required"`
	CreatedAt int64                         `json:"created_at" api:"required"`
	GatewayID string                        `json:"gateway_id" api:"required"`
	Models    []ModelAliasListResponseModel `json:"models" api:"required"`
	Name      string                        `json:"name" api:"required"`
	UpdatedAt int64                         `json:"updated_at" api:"required"`
	Routing   ModelAliasListResponseRouting `json:"routing" api:"nullable"`
	JSON      modelAliasListResponseJSON    `json:"-"`
}

// modelAliasListResponseJSON contains the JSON metadata for the struct
// [ModelAliasListResponse]
type modelAliasListResponseJSON struct {
	ID          apijson.Field
	CreatedAt   apijson.Field
	GatewayID   apijson.Field
	Models      apijson.Field
	Name        apijson.Field
	UpdatedAt   apijson.Field
	Routing     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasListResponseJSON) RawJSON() string {
	return r.raw
}

type ModelAliasListResponseModel struct {
	Model     string                          `json:"model" api:"required"`
	Providers []string                        `json:"providers"`
	JSON      modelAliasListResponseModelJSON `json:"-"`
}

// modelAliasListResponseModelJSON contains the JSON metadata for the struct
// [ModelAliasListResponseModel]
type modelAliasListResponseModelJSON struct {
	Model       apijson.Field
	Providers   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasListResponseModel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasListResponseModelJSON) RawJSON() string {
	return r.raw
}

type ModelAliasListResponseRouting struct {
	Algorithm ModelAliasListResponseRoutingAlgorithm `json:"algorithm"`
	Mode      ModelAliasListResponseRoutingMode      `json:"mode"`
	JSON      modelAliasListResponseRoutingJSON      `json:"-"`
}

// modelAliasListResponseRoutingJSON contains the JSON metadata for the struct
// [ModelAliasListResponseRouting]
type modelAliasListResponseRoutingJSON struct {
	Algorithm   apijson.Field
	Mode        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasListResponseRouting) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasListResponseRoutingJSON) RawJSON() string {
	return r.raw
}

type ModelAliasListResponseRoutingAlgorithm string

const (
	ModelAliasListResponseRoutingAlgorithmPreferred ModelAliasListResponseRoutingAlgorithm = "preferred"
	ModelAliasListResponseRoutingAlgorithmSmart     ModelAliasListResponseRoutingAlgorithm = "smart"
)

func (r ModelAliasListResponseRoutingAlgorithm) IsKnown() bool {
	switch r {
	case ModelAliasListResponseRoutingAlgorithmPreferred, ModelAliasListResponseRoutingAlgorithmSmart:
		return true
	}
	return false
}

type ModelAliasListResponseRoutingMode string

const (
	ModelAliasListResponseRoutingModeCost ModelAliasListResponseRoutingMode = "cost"
	ModelAliasListResponseRoutingModeBest ModelAliasListResponseRoutingMode = "best"
)

func (r ModelAliasListResponseRoutingMode) IsKnown() bool {
	switch r {
	case ModelAliasListResponseRoutingModeCost, ModelAliasListResponseRoutingModeBest:
		return true
	}
	return false
}

type ModelAliasDeleteResponse struct {
	ID        string                          `json:"id" api:"required"`
	CreatedAt int64                           `json:"created_at" api:"required"`
	GatewayID string                          `json:"gateway_id" api:"required"`
	Models    []ModelAliasDeleteResponseModel `json:"models" api:"required"`
	Name      string                          `json:"name" api:"required"`
	UpdatedAt int64                           `json:"updated_at" api:"required"`
	Routing   ModelAliasDeleteResponseRouting `json:"routing" api:"nullable"`
	JSON      modelAliasDeleteResponseJSON    `json:"-"`
}

// modelAliasDeleteResponseJSON contains the JSON metadata for the struct
// [ModelAliasDeleteResponse]
type modelAliasDeleteResponseJSON struct {
	ID          apijson.Field
	CreatedAt   apijson.Field
	GatewayID   apijson.Field
	Models      apijson.Field
	Name        apijson.Field
	UpdatedAt   apijson.Field
	Routing     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasDeleteResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasDeleteResponseJSON) RawJSON() string {
	return r.raw
}

type ModelAliasDeleteResponseModel struct {
	Model     string                            `json:"model" api:"required"`
	Providers []string                          `json:"providers"`
	JSON      modelAliasDeleteResponseModelJSON `json:"-"`
}

// modelAliasDeleteResponseModelJSON contains the JSON metadata for the struct
// [ModelAliasDeleteResponseModel]
type modelAliasDeleteResponseModelJSON struct {
	Model       apijson.Field
	Providers   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasDeleteResponseModel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasDeleteResponseModelJSON) RawJSON() string {
	return r.raw
}

type ModelAliasDeleteResponseRouting struct {
	Algorithm ModelAliasDeleteResponseRoutingAlgorithm `json:"algorithm"`
	Mode      ModelAliasDeleteResponseRoutingMode      `json:"mode"`
	JSON      modelAliasDeleteResponseRoutingJSON      `json:"-"`
}

// modelAliasDeleteResponseRoutingJSON contains the JSON metadata for the struct
// [ModelAliasDeleteResponseRouting]
type modelAliasDeleteResponseRoutingJSON struct {
	Algorithm   apijson.Field
	Mode        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasDeleteResponseRouting) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasDeleteResponseRoutingJSON) RawJSON() string {
	return r.raw
}

type ModelAliasDeleteResponseRoutingAlgorithm string

const (
	ModelAliasDeleteResponseRoutingAlgorithmPreferred ModelAliasDeleteResponseRoutingAlgorithm = "preferred"
	ModelAliasDeleteResponseRoutingAlgorithmSmart     ModelAliasDeleteResponseRoutingAlgorithm = "smart"
)

func (r ModelAliasDeleteResponseRoutingAlgorithm) IsKnown() bool {
	switch r {
	case ModelAliasDeleteResponseRoutingAlgorithmPreferred, ModelAliasDeleteResponseRoutingAlgorithmSmart:
		return true
	}
	return false
}

type ModelAliasDeleteResponseRoutingMode string

const (
	ModelAliasDeleteResponseRoutingModeCost ModelAliasDeleteResponseRoutingMode = "cost"
	ModelAliasDeleteResponseRoutingModeBest ModelAliasDeleteResponseRoutingMode = "best"
)

func (r ModelAliasDeleteResponseRoutingMode) IsKnown() bool {
	switch r {
	case ModelAliasDeleteResponseRoutingModeCost, ModelAliasDeleteResponseRoutingModeBest:
		return true
	}
	return false
}

type ModelAliasGetResponse struct {
	ID        string                       `json:"id" api:"required"`
	CreatedAt int64                        `json:"created_at" api:"required"`
	GatewayID string                       `json:"gateway_id" api:"required"`
	Models    []ModelAliasGetResponseModel `json:"models" api:"required"`
	Name      string                       `json:"name" api:"required"`
	UpdatedAt int64                        `json:"updated_at" api:"required"`
	Routing   ModelAliasGetResponseRouting `json:"routing" api:"nullable"`
	JSON      modelAliasGetResponseJSON    `json:"-"`
}

// modelAliasGetResponseJSON contains the JSON metadata for the struct
// [ModelAliasGetResponse]
type modelAliasGetResponseJSON struct {
	ID          apijson.Field
	CreatedAt   apijson.Field
	GatewayID   apijson.Field
	Models      apijson.Field
	Name        apijson.Field
	UpdatedAt   apijson.Field
	Routing     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasGetResponseJSON) RawJSON() string {
	return r.raw
}

type ModelAliasGetResponseModel struct {
	Model     string                         `json:"model" api:"required"`
	Providers []string                       `json:"providers"`
	JSON      modelAliasGetResponseModelJSON `json:"-"`
}

// modelAliasGetResponseModelJSON contains the JSON metadata for the struct
// [ModelAliasGetResponseModel]
type modelAliasGetResponseModelJSON struct {
	Model       apijson.Field
	Providers   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasGetResponseModel) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasGetResponseModelJSON) RawJSON() string {
	return r.raw
}

type ModelAliasGetResponseRouting struct {
	Algorithm ModelAliasGetResponseRoutingAlgorithm `json:"algorithm"`
	Mode      ModelAliasGetResponseRoutingMode      `json:"mode"`
	JSON      modelAliasGetResponseRoutingJSON      `json:"-"`
}

// modelAliasGetResponseRoutingJSON contains the JSON metadata for the struct
// [ModelAliasGetResponseRouting]
type modelAliasGetResponseRoutingJSON struct {
	Algorithm   apijson.Field
	Mode        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasGetResponseRouting) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasGetResponseRoutingJSON) RawJSON() string {
	return r.raw
}

type ModelAliasGetResponseRoutingAlgorithm string

const (
	ModelAliasGetResponseRoutingAlgorithmPreferred ModelAliasGetResponseRoutingAlgorithm = "preferred"
	ModelAliasGetResponseRoutingAlgorithmSmart     ModelAliasGetResponseRoutingAlgorithm = "smart"
)

func (r ModelAliasGetResponseRoutingAlgorithm) IsKnown() bool {
	switch r {
	case ModelAliasGetResponseRoutingAlgorithmPreferred, ModelAliasGetResponseRoutingAlgorithmSmart:
		return true
	}
	return false
}

type ModelAliasGetResponseRoutingMode string

const (
	ModelAliasGetResponseRoutingModeCost ModelAliasGetResponseRoutingMode = "cost"
	ModelAliasGetResponseRoutingModeBest ModelAliasGetResponseRoutingMode = "best"
)

func (r ModelAliasGetResponseRoutingMode) IsKnown() bool {
	switch r {
	case ModelAliasGetResponseRoutingModeCost, ModelAliasGetResponseRoutingModeBest:
		return true
	}
	return false
}

type ModelAliasNewParams struct {
	AccountID param.Field[string]                     `path:"account_id" api:"required"`
	Models    param.Field[[]ModelAliasNewParamsModel] `json:"models" api:"required"`
	Name      param.Field[string]                     `json:"name" api:"required"`
	Routing   param.Field[ModelAliasNewParamsRouting] `json:"routing"`
}

func (r ModelAliasNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ModelAliasNewParamsModel struct {
	Model     param.Field[string]   `json:"model" api:"required"`
	Providers param.Field[[]string] `json:"providers"`
}

func (r ModelAliasNewParamsModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ModelAliasNewParamsRouting struct {
	Algorithm param.Field[ModelAliasNewParamsRoutingAlgorithm] `json:"algorithm"`
	Mode      param.Field[ModelAliasNewParamsRoutingMode]      `json:"mode"`
}

func (r ModelAliasNewParamsRouting) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ModelAliasNewParamsRoutingAlgorithm string

const (
	ModelAliasNewParamsRoutingAlgorithmPreferred ModelAliasNewParamsRoutingAlgorithm = "preferred"
	ModelAliasNewParamsRoutingAlgorithmSmart     ModelAliasNewParamsRoutingAlgorithm = "smart"
)

func (r ModelAliasNewParamsRoutingAlgorithm) IsKnown() bool {
	switch r {
	case ModelAliasNewParamsRoutingAlgorithmPreferred, ModelAliasNewParamsRoutingAlgorithmSmart:
		return true
	}
	return false
}

type ModelAliasNewParamsRoutingMode string

const (
	ModelAliasNewParamsRoutingModeCost ModelAliasNewParamsRoutingMode = "cost"
	ModelAliasNewParamsRoutingModeBest ModelAliasNewParamsRoutingMode = "best"
)

func (r ModelAliasNewParamsRoutingMode) IsKnown() bool {
	switch r {
	case ModelAliasNewParamsRoutingModeCost, ModelAliasNewParamsRoutingModeBest:
		return true
	}
	return false
}

type ModelAliasNewResponseEnvelope struct {
	Result  ModelAliasNewResponse                `json:"result" api:"required"`
	Success ModelAliasNewResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    modelAliasNewResponseEnvelopeJSON    `json:"-"`
}

// modelAliasNewResponseEnvelopeJSON contains the JSON metadata for the struct
// [ModelAliasNewResponseEnvelope]
type modelAliasNewResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasNewResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasNewResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ModelAliasNewResponseEnvelopeSuccess bool

const (
	ModelAliasNewResponseEnvelopeSuccessTrue ModelAliasNewResponseEnvelopeSuccess = true
)

func (r ModelAliasNewResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case ModelAliasNewResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type ModelAliasUpdateParams struct {
	AccountID param.Field[string]                        `path:"account_id" api:"required"`
	Models    param.Field[[]ModelAliasUpdateParamsModel] `json:"models" api:"required"`
	Name      param.Field[string]                        `json:"name" api:"required"`
	Routing   param.Field[ModelAliasUpdateParamsRouting] `json:"routing"`
}

func (r ModelAliasUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ModelAliasUpdateParamsModel struct {
	Model     param.Field[string]   `json:"model" api:"required"`
	Providers param.Field[[]string] `json:"providers"`
}

func (r ModelAliasUpdateParamsModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ModelAliasUpdateParamsRouting struct {
	Algorithm param.Field[ModelAliasUpdateParamsRoutingAlgorithm] `json:"algorithm"`
	Mode      param.Field[ModelAliasUpdateParamsRoutingMode]      `json:"mode"`
}

func (r ModelAliasUpdateParamsRouting) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type ModelAliasUpdateParamsRoutingAlgorithm string

const (
	ModelAliasUpdateParamsRoutingAlgorithmPreferred ModelAliasUpdateParamsRoutingAlgorithm = "preferred"
	ModelAliasUpdateParamsRoutingAlgorithmSmart     ModelAliasUpdateParamsRoutingAlgorithm = "smart"
)

func (r ModelAliasUpdateParamsRoutingAlgorithm) IsKnown() bool {
	switch r {
	case ModelAliasUpdateParamsRoutingAlgorithmPreferred, ModelAliasUpdateParamsRoutingAlgorithmSmart:
		return true
	}
	return false
}

type ModelAliasUpdateParamsRoutingMode string

const (
	ModelAliasUpdateParamsRoutingModeCost ModelAliasUpdateParamsRoutingMode = "cost"
	ModelAliasUpdateParamsRoutingModeBest ModelAliasUpdateParamsRoutingMode = "best"
)

func (r ModelAliasUpdateParamsRoutingMode) IsKnown() bool {
	switch r {
	case ModelAliasUpdateParamsRoutingModeCost, ModelAliasUpdateParamsRoutingModeBest:
		return true
	}
	return false
}

type ModelAliasUpdateResponseEnvelope struct {
	Result  ModelAliasUpdateResponse                `json:"result" api:"required"`
	Success ModelAliasUpdateResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    modelAliasUpdateResponseEnvelopeJSON    `json:"-"`
}

// modelAliasUpdateResponseEnvelopeJSON contains the JSON metadata for the struct
// [ModelAliasUpdateResponseEnvelope]
type modelAliasUpdateResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasUpdateResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasUpdateResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ModelAliasUpdateResponseEnvelopeSuccess bool

const (
	ModelAliasUpdateResponseEnvelopeSuccessTrue ModelAliasUpdateResponseEnvelopeSuccess = true
)

func (r ModelAliasUpdateResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case ModelAliasUpdateResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type ModelAliasListParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
	Page      param.Field[int64]  `query:"page"`
	PerPage   param.Field[int64]  `query:"per_page"`
}

// URLQuery serializes [ModelAliasListParams]'s query parameters as `url.Values`.
func (r ModelAliasListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatDots,
	})
}

type ModelAliasDeleteParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type ModelAliasDeleteResponseEnvelope struct {
	Result  ModelAliasDeleteResponse                `json:"result" api:"required"`
	Success ModelAliasDeleteResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    modelAliasDeleteResponseEnvelopeJSON    `json:"-"`
}

// modelAliasDeleteResponseEnvelopeJSON contains the JSON metadata for the struct
// [ModelAliasDeleteResponseEnvelope]
type modelAliasDeleteResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasDeleteResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasDeleteResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ModelAliasDeleteResponseEnvelopeSuccess bool

const (
	ModelAliasDeleteResponseEnvelopeSuccessTrue ModelAliasDeleteResponseEnvelopeSuccess = true
)

func (r ModelAliasDeleteResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case ModelAliasDeleteResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}

type ModelAliasGetParams struct {
	AccountID param.Field[string] `path:"account_id" api:"required"`
}

type ModelAliasGetResponseEnvelope struct {
	Result  ModelAliasGetResponse                `json:"result" api:"required"`
	Success ModelAliasGetResponseEnvelopeSuccess `json:"success" api:"required"`
	JSON    modelAliasGetResponseEnvelopeJSON    `json:"-"`
}

// modelAliasGetResponseEnvelopeJSON contains the JSON metadata for the struct
// [ModelAliasGetResponseEnvelope]
type modelAliasGetResponseEnvelopeJSON struct {
	Result      apijson.Field
	Success     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ModelAliasGetResponseEnvelope) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r modelAliasGetResponseEnvelopeJSON) RawJSON() string {
	return r.raw
}

type ModelAliasGetResponseEnvelopeSuccess bool

const (
	ModelAliasGetResponseEnvelopeSuccessTrue ModelAliasGetResponseEnvelopeSuccess = true
)

func (r ModelAliasGetResponseEnvelopeSuccess) IsKnown() bool {
	switch r {
	case ModelAliasGetResponseEnvelopeSuccessTrue:
		return true
	}
	return false
}
