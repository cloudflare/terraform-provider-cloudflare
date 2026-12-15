package workers_script

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

func writeFileBytes(partName string, filename string, contentType string, content io.Reader, writer *multipart.Writer) error {
	h := make(textproto.MIMEHeader)
	header := "form-data"

	if escapeQuotes(partName) != "" {
		header += fmt.Sprintf(`; name="%s"`, escapeQuotes(partName))
	}

	if escapeQuotes(filename) != "" {
		header += fmt.Sprintf(`; filename="%s"`, escapeQuotes(filename))
	}

	h.Set("Content-Disposition", header)
	h.Set("Content-Type", contentType)
	filewriter, err := writer.CreatePart(h)
	if err != nil {
		return err
	}
	_, err = io.Copy(filewriter, content)
	return err
}

var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, "\\\"")

func escapeQuotes(s string) string {
	return quoteEscaper.Replace(s)
}

func readFile(path string) (string, error) {
	if strings.HasPrefix(path, "~/") {
		dirname, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("could not expand home directory in path %s: %w", path, err)
		}
		path = filepath.Join(dirname, path[2:])
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("could not read file %s: %w", path, err)
	}

	return string(content), nil
}

func calculateFileHash(filePath string) (string, error) {
	if strings.HasPrefix(filePath, "~/") {
		dirname, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("could not expand home directory in path %s: %w", filePath, err)
		}
		filePath = filepath.Join(dirname, filePath[2:])
	}
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func calculateStringHash(content string) (string, error) {
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:]), nil
}

func ComputeSHA256HashOfFileContent() planmodifier.String {
	return computeSHA256HashOfFileContentModifier{}
}

var _ planmodifier.String = &computeSHA256HashOfFileContentModifier{}

type computeSHA256HashOfFileContentModifier struct{}

func (computeSHA256HashOfFileContentModifier) Description(_ context.Context) string {
	return "Calculates the SHA-256 hash of the provided file content."
}

func (m computeSHA256HashOfFileContentModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (computeSHA256HashOfFileContentModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.Config.Raw.IsNull() {
		return
	}

	var contentFile, contentBase64 types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, req.Path.ParentPath().AtName("content_file"), &contentFile)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, req.Path.ParentPath().AtName("content_base64"), &contentBase64)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !contentFile.IsNull() && !contentFile.IsUnknown() {
		hash, err := calculateFileHash(contentFile.ValueString())
		if err != nil {
			resp.Diagnostics.AddAttributeError(req.Path, "Error computing SHA-256 hash", err.Error())
			return
		}
		resp.PlanValue = types.StringValue(hash)
		return
	}

	if !contentBase64.IsNull() && !contentBase64.IsUnknown() {
		content, err := base64.StdEncoding.DecodeString(contentBase64.ValueString())
		if err != nil {
			resp.Diagnostics.AddAttributeError(req.Path, "Error decoding base64", err.Error())
			return
		}
		hash, err := calculateStringHash(string(content))
		if err != nil {
			resp.Diagnostics.AddAttributeError(req.Path, "Error computing SHA-256 hash", err.Error())
			return
		}
		resp.PlanValue = types.StringValue(hash)
	}
}

var _ validator.String = &contentSHA256Validator{}

type contentSHA256Validator struct {
	ContentPath     string
	ContentFilePath string
}

func (v contentSHA256Validator) Description(_ context.Context) string {
	return fmt.Sprintf("Validates that the provided value matches the SHA-256 hash of content in either `content` or `content_file`.")
}

func (v contentSHA256Validator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v contentSHA256Validator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	providedHash := req.ConfigValue.ValueString()

	var config WorkersScriptModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var hasContent, hasContentFile bool

	if !config.Content.IsNull() {
		hasContent = true
	}

	if !config.ContentFile.IsNull() {
		hasContentFile = true
	}

	var actualHash string
	var err error

	if hasContent {
		actualHash, err = calculateStringHash(config.Content.ValueString())
		if err != nil {
			resp.Diagnostics.AddAttributeError(
				req.Path,
				"Hash Calculation Error",
				fmt.Sprintf("Failed to calculate SHA-256 hash of content: %s", err.Error()),
			)
			return
		}
	} else if hasContentFile {
		actualHash, err = calculateFileHash(config.ContentFile.ValueString())
		if err != nil {
			resp.Diagnostics.AddAttributeError(
				req.Path,
				"Hash Calculation Error",
				fmt.Sprintf("Failed to calculate SHA-256 hash of file '%s': %s", config.ContentFile.ValueString(), err.Error()),
			)
			return
		}
	}

	if providedHash != actualHash {
		var source string
		if hasContent {
			source = "content"
		} else if hasContentFile {
			source = fmt.Sprintf("content_file (%s)", config.ContentFile.ValueString())
		}

		resp.Diagnostics.AddAttributeError(
			req.Path,
			"SHA-256 Hash Mismatch",
			fmt.Sprintf("The provided SHA-256 hash '%s' does not match the actual hash '%s' of %s",
				providedHash, actualHash, source),
		)
	}
}

func ValidateContentSHA256() validator.String {
	return contentSHA256Validator{
		ContentPath:     "content",
		ContentFilePath: "content_file",
	}
}

// UpdateSecretTextsFromState reconciles the bindings read from the API with
// the bindings in prior state.
//
// The API decides which bindings exist. A binding it no longer returns drops
// out of state, and one that state doesn't have is appended in API order,
// except a secret_text binding, which Terraform doesn't manage unless it's in
// the configuration. Bindings found in both keep their state order, since the
// API's order can differ from the configuration's. When the API returns null,
// the script has no bindings.
//
// A binding is found in both when its name and type match, ignoring case in
// the type as the schema does. Its attributes take the API's values, so a
// change or removal made outside Terraform shows in the next plan, with two
// exceptions:
//
//   - The attributes in writeOnlyBindingAttributes, which the API never
//     returns, keep their state value.
//   - An attribute that is null in state stays null. The API fills in values
//     the configuration left out, such as a service binding's environment,
//     and none of these reached state before, so taking them now would plan a
//     change on every run.
//
// An inherit binding takes its value from the previous version, and the API
// returns it with the inherited binding's own type. It stays in state as
// configured, and the API's binding of the same name isn't appended.
func UpdateSecretTextsFromState[T any](
	ctx context.Context,
	refreshed customfield.NestedObjectList[T],
	state customfield.NestedObjectList[T],
) (customfield.NestedObjectList[T], diag.Diagnostics) {
	var diags diag.Diagnostics

	if refreshed.IsUnknown() || (refreshed.IsNull() && state.IsNull()) {
		return refreshed, diags
	}

	refreshedByKey := make(map[bindingKey]basetypes.ObjectValue)
	for _, val := range refreshed.Elements() {
		obj, ok := val.(basetypes.ObjectValue)
		if !ok {
			continue
		}
		if key, ok := bindingKeyOf(obj); ok {
			if _, dup := refreshedByKey[key]; !dup {
				refreshedByKey[key] = obj
			}
		}
	}

	updatedElems := make([]attr.Value, 0, len(refreshed.Elements()))
	inState := make(map[bindingKey]bool)
	inherited := make(map[string]bool)

	for _, stateVal := range state.Elements() {
		stateObj, ok := stateVal.(basetypes.ObjectValue)
		if !ok {
			continue
		}
		key, ok := bindingKeyOf(stateObj)
		if !ok || inState[key] || inherited[key.name] {
			continue
		}
		if key.bindingType == "inherit" {
			inherited[key.name] = true
			updatedElems = append(updatedElems, stateObj)
			continue
		}
		refreshedObj, ok := refreshedByKey[key]
		if !ok {
			continue
		}
		inState[key] = true
		merged, d := mergeRefreshedBindingValue(ctx, refreshedObj, stateObj)
		diags.Append(d...)
		updatedElems = append(updatedElems, merged)
	}

	for _, val := range refreshed.Elements() {
		obj, ok := val.(basetypes.ObjectValue)
		if !ok {
			updatedElems = append(updatedElems, val)
			continue
		}
		key, ok := bindingKeyOf(obj)
		if !ok {
			updatedElems = append(updatedElems, val)
			continue
		}
		if inState[key] || inherited[key.name] || key.bindingType == "secret_text" {
			continue
		}
		inState[key] = true
		updatedElems = append(updatedElems, obj)
	}

	if diags.HasError() {
		return refreshed, diags
	}

	value, d := customfield.NewObjectListFromAttributes[T](ctx, updatedElems)
	diags.Append(d...)
	return value, diags
}

// writeOnlyBindingAttributes are the binding attributes the API accepts but
// never returns: secret_text text, secret_key key material, the part a
// data_blob, text_blob or wasm_module binding reads, and an inherit
// binding's old name.
var writeOnlyBindingAttributes = map[string]bool{
	"text":       true,
	"key_base64": true,
	"key_jwk":    true,
	"part":       true,
	"old_name":   true,
}

type bindingKey struct {
	bindingType string
	name        string
}

func bindingKeyOf(obj basetypes.ObjectValue) (bindingKey, bool) {
	attrs := obj.Attributes()
	bindingType, ok := attrs["type"].(types.String)
	if !ok || bindingType.IsNull() || bindingType.IsUnknown() {
		return bindingKey{}, false
	}
	name, ok := attrs["name"].(types.String)
	if !ok || name.IsNull() || name.IsUnknown() {
		return bindingKey{}, false
	}
	return bindingKey{bindingType: strings.ToLower(bindingType.ValueString()), name: name.ValueString()}, true
}

// mergeRefreshedBindingValue merges one binding, or one nested object in a
// binding, as UpdateSecretTextsFromState describes. The type and name keep
// their state values, which match the API's apart from the case of the type.
func mergeRefreshedBindingValue(ctx context.Context, refreshed basetypes.ObjectValue, state basetypes.ObjectValue) (attr.Value, diag.Diagnostics) {
	var diags diag.Diagnostics
	stateAttrs := state.Attributes()
	merged := make(map[string]attr.Value, len(refreshed.Attributes()))
	for name, refreshedAttr := range refreshed.Attributes() {
		stateAttr, ok := stateAttrs[name]
		switch {
		case !ok || stateAttr.IsUnknown():
			merged[name] = refreshedAttr
		case stateAttr.IsNull(), name == "type", name == "name":
			merged[name] = stateAttr
		case refreshedAttr.IsNull() || refreshedAttr.IsUnknown():
			if writeOnlyBindingAttributes[name] {
				merged[name] = stateAttr
			} else {
				merged[name] = refreshedAttr
			}
		default:
			refreshedObj, refreshedIsObj := refreshedAttr.(basetypes.ObjectValue)
			stateObj, stateIsObj := stateAttr.(basetypes.ObjectValue)
			if !refreshedIsObj || !stateIsObj {
				merged[name] = refreshedAttr
				continue
			}
			value, d := mergeRefreshedBindingValue(ctx, refreshedObj, stateObj)
			diags.Append(d...)
			merged[name] = value
		}
	}
	if diags.HasError() {
		return refreshed, diags
	}

	value, d := basetypes.NewObjectValue(refreshed.AttributeTypes(ctx), merged)
	diags.Append(d...)
	return value, diags
}

// UnknownOnlyIfModifier only allows a value to be marked as unknown if
// some other attribute is equal to a given value.
//
// This can be useful in cases where a collection type is polymorphic and a
// Computed nested attribute is causing unwanted plan diffs for unaffected element types.
// Essentially, this plan modifier is a workaround for the lack of support for
// discriminated unions in Terraform's resource schemas.
type UnknownOnlyIfModifier struct {
	conditionAttributeName string
	triggerValue           attr.Value
}

func (m UnknownOnlyIfModifier) Description(_ context.Context) string {
	return fmt.Sprintf("Marks attribute as known unless %s equals %s", m.conditionAttributeName, m.triggerValue.String())
}

func (m UnknownOnlyIfModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m UnknownOnlyIfModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	m.planModify(ctx, req.Path, req.ConfigValue, req.StateValue, req.Plan, &resp.Diagnostics, func(knownValue attr.Value) {
		resp.PlanValue = knownValue.(types.String)
	})
}

func (m UnknownOnlyIfModifier) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	m.planModify(ctx, req.Path, req.ConfigValue, req.StateValue, req.Plan, &resp.Diagnostics, func(knownValue attr.Value) {
		resp.PlanValue = knownValue.(types.Int64)
	})
}

func (m UnknownOnlyIfModifier) PlanModifyBool(ctx context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	m.planModify(ctx, req.Path, req.ConfigValue, req.StateValue, req.Plan, &resp.Diagnostics, func(knownValue attr.Value) {
		resp.PlanValue = knownValue.(types.Bool)
	})
}

func (m UnknownOnlyIfModifier) planModify(ctx context.Context, attrPath path.Path, configValue attr.Value, stateValue attr.Value, plan tfsdk.Plan, diags *diag.Diagnostics, setPlanValue func(attr.Value)) {
	parentPath := attrPath.ParentPath()
	conditionPath := parentPath.AtName(m.conditionAttributeName)

	var planValue attr.Value
	var conditionValue attr.Value

	diags.Append(plan.GetAttribute(ctx, attrPath, &planValue)...)
	diags.Append(plan.GetAttribute(ctx, conditionPath, &conditionValue)...)

	if diags.HasError() {
		return
	}

	if conditionValue.Equal(m.triggerValue) {
		return
	}

	if planValue.IsUnknown() {
		setPlanValue(configValue)
	}
}

// UnknownOnlyIf creates a modifier that keeps an attribute from being marked as unknown unless a sibling attribute has a given value
func UnknownOnlyIf(siblingName string, triggerValue string) planmodifier.String {
	return UnknownOnlyIfModifier{
		conditionAttributeName: siblingName,
		triggerValue:           types.StringValue(triggerValue),
	}
}

// placementIsEmpty reports whether the API returned no placement settings.
func placementIsEmpty(placement customfield.NestedObject[WorkersScriptMetadataPlacementModel]) bool {
	attrs := placement.Attributes()
	for _, name := range []string{"mode", "region", "hostname", "host", "target"} {
		if v, ok := attrs[name]; ok && !v.IsNull() {
			return false
		}
	}
	return true
}

// placementFromService returns the placement reported by the services GET.
// The settings GET returns placement targets as integer IDs
// ({"mode":"targeted","target":[410]}), which decode into empty target
// objects. The services GET returns them as full objects.
func placementFromService(ctx context.Context, script WorkersScriptModel) customfield.NestedObject[WorkersScriptMetadataPlacementModel] {
	if placementIsEmpty(script.Placement) {
		return customfield.NullObject[WorkersScriptMetadataPlacementModel](ctx)
	}
	return script.Placement
}

// legacyPlacementFieldValidator rejects the top-level placement region,
// hostname and host. The API stores each as mode "targeted" with a target and
// reads it back that way, so a config using them never converges.
type legacyPlacementFieldValidator struct {
	field string
}

func (v legacyPlacementFieldValidator) Description(ctx context.Context) string {
	return fmt.Sprintf(`Not supported: use mode = "targeted" and target = [{ %s = ... }] instead.`, v.field)
}

func (v legacyPlacementFieldValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v legacyPlacementFieldValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	resp.Diagnostics.AddAttributeError(
		req.Path,
		"Unsupported placement attribute",
		fmt.Sprintf(
			`placement.%[1]s is not supported. The API stores it as a placement target and returns it only in that form, so every plan would show a change. Use mode = "targeted" and target = [{ %[1]s = %[2]q }] instead.`,
			v.field, req.ConfigValue.ValueString(),
		),
	)
}

func legacyPlacementField(field string) validator.String {
	return legacyPlacementFieldValidator{field: field}
}

// targetRequiresTargetedModeValidator rejects placement.target unless mode is
// "targeted". The API ignores a target for any other mode and doesn't return
// it, so the plan never converges.
type targetRequiresTargetedModeValidator struct{}

func (v targetRequiresTargetedModeValidator) Description(ctx context.Context) string {
	return `Only allowed with mode = "targeted".`
}

func (v targetRequiresTargetedModeValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v targetRequiresTargetedModeValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	var mode types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, req.Path.ParentPath().AtName("mode"), &mode)...)
	if resp.Diagnostics.HasError() || mode.IsUnknown() || strings.EqualFold(mode.ValueString(), "targeted") {
		return
	}
	detail := `placement.target requires mode = "targeted". Without it, the API ignores the target and doesn't return it, so every plan would show a change. Add mode = "targeted".`
	if !mode.IsNull() {
		detail = fmt.Sprintf(`placement.target is only used with mode = "targeted". The API ignores it for mode = %[1]q and doesn't return it, so every plan would show a change. Set mode = "targeted", or remove target to keep mode = %[1]q.`, mode.ValueString())
	}
	resp.Diagnostics.AddAttributeError(req.Path, "Placement target requires targeted mode", detail)
}

func targetRequiresTargetedMode() validator.List {
	return targetRequiresTargetedModeValidator{}
}

// targetedModeRequiresTargetValidator rejects mode "targeted" without a
// target, which the API rejects at apply.
type targetedModeRequiresTargetValidator struct{}

func (v targetedModeRequiresTargetValidator) Description(ctx context.Context) string {
	return `mode = "targeted" requires a target.`
}

func (v targetedModeRequiresTargetValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v targetedModeRequiresTargetValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || !strings.EqualFold(req.ConfigValue.ValueString(), "targeted") {
		return
	}
	parent := req.Path.ParentPath()
	var target types.List
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, parent.AtName("target"), &target)...)
	if resp.Diagnostics.HasError() || target.IsUnknown() || len(target.Elements()) > 0 {
		return
	}
	// A legacy region, hostname or host already fails with its own error.
	for _, name := range []string{"region", "hostname", "host"} {
		var legacy types.String
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, parent.AtName(name), &legacy)...)
		if resp.Diagnostics.HasError() || !legacy.IsNull() {
			return
		}
	}
	resp.Diagnostics.AddAttributeError(
		req.Path,
		"Missing placement target",
		`mode = "targeted" requires a target. Add target = [{ region = "aws:us-east-1" }], with hostname or host in place of region as needed, or use mode = "smart" for Smart Placement.`,
	)
}

func targetedModeRequiresTarget() validator.String {
	return targetedModeRequiresTargetValidator{}
}

// migrationsForUpload returns the Durable Object migrations to send with a
// script upload, given the script's current migration tag. The API applies a
// migration once and then rejects any upload that carries migrations whose
// old_tag isn't the current tag (412, code 10079), so re-sending the
// configured migrations on every upload fails once they are applied. This
// follows wrangler: with no current tag, send the migrations as configured;
// when new_tag is already the current tag, send none; otherwise send them
// with old_tag set to the current tag, unless old_tag is configured, which
// the API then checks as is.
func migrationsForUpload(ctx context.Context, configured customfield.NestedObject[WorkersScriptMetadataMigrationsModel], currentTag string) (customfield.NestedObject[WorkersScriptMetadataMigrationsModel], diag.Diagnostics) {
	if configured.IsNull() || configured.IsUnknown() || currentTag == "" {
		return configured, nil
	}
	migrations, diags := configured.Value(ctx)
	if diags.HasError() || migrations == nil {
		return configured, diags
	}
	// Without a new_tag there is no way to tell whether these migrations
	// were applied.
	if migrations.NewTag.ValueString() == "" {
		return configured, diags
	}
	if migrations.NewTag.ValueString() == currentTag {
		return customfield.NullObject[WorkersScriptMetadataMigrationsModel](ctx), diags
	}
	if migrations.OldTag.ValueString() != "" {
		return configured, diags
	}
	withOldTag := *migrations
	withOldTag.OldTag = types.StringValue(currentTag)
	upload, d := customfield.NewObject(ctx, &withOldTag)
	diags.Append(d...)
	return upload, diags
}

// currentMigrationTag returns the script's migration tag from the services
// GET, the same read wrangler makes before an upload. State can be stale (for
// example under -refresh=false), so it isn't used. A script that doesn't exist
// yet has no tag.
func (r *WorkersScriptResource) currentMigrationTag(ctx context.Context, accountID, scriptName string) (string, error) {
	res := new(http.Response)
	err := r.client.Get(
		ctx,
		fmt.Sprintf("accounts/%s/workers/services/%s", accountID, scriptName),
		nil,
		&res,
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if res != nil && res.Body != nil {
		defer res.Body.Close()
	}
	if res != nil && res.StatusCode == http.StatusNotFound {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}
	var service WorkersServiceResultEnvelope
	if err := apijson.Unmarshal(body, &service); err != nil {
		return "", err
	}
	return service.Result.DefaultEnvironment.Script.MigrationTag.ValueString(), nil
}

// setUploadMigrations replaces data.Migrations with the migrations to upload
// (see migrationsForUpload). The caller keeps the configured migrations for
// state.
func (r *WorkersScriptResource) setUploadMigrations(ctx context.Context, data *WorkersScriptModel) diag.Diagnostics {
	var diags diag.Diagnostics
	if data.Migrations.IsNull() || data.Migrations.IsUnknown() {
		return diags
	}
	currentTag, err := r.currentMigrationTag(ctx, data.AccountID.ValueString(), data.ScriptName.ValueString())
	if err != nil {
		diags.AddError("failed to read the script's current migration tag", err.Error())
		return diags
	}
	data.Migrations, diags = migrationsForUpload(ctx, data.Migrations, currentTag)
	return diags
}
