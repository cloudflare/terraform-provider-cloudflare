// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package zero_trust_device_posture_rule

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*ZeroTrustDevicePostureRuleResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Zero Trust Write",
			},
		}.String(),
		Version: 500,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "API UUID.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"account_id": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Description: "The name of the device posture rule.",
				Optional:    true,
			},
			"type": schema.StringAttribute{
				Description: "The type of device posture rule.\nAvailable values: \"file\", \"application\", \"tanium\", \"gateway\", \"warp\", \"disk_encryption\", \"serial_number\", \"sentinelone\", \"carbonblack\", \"firewall\", \"os_version\", \"domain_joined\", \"client_certificate\", \"client_certificate_v2\", \"antivirus\", \"unique_client_id\", \"kolide\", \"tanium_s2s\", \"crowdstrike_s2s\", \"intune\", \"workspace_one\", \"sentinelone_s2s\", \"custom_s2s\".",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"file",
						"application",
						"tanium",
						"gateway",
						"warp",
						"disk_encryption",
						"serial_number",
						"sentinelone",
						"carbonblack",
						"firewall",
						"os_version",
						"domain_joined",
						"client_certificate",
						"client_certificate_v2",
						"antivirus",
						"unique_client_id",
						"kolide",
						"tanium_s2s",
						"crowdstrike_s2s",
						"intune",
						"workspace_one",
						"sentinelone_s2s",
						"custom_s2s",
					),
				},
			},
			"description": schema.StringAttribute{
				Description: "The description of the device posture rule.",
				Optional:    true,
				Computed:    true,
			},
			"expiration": schema.StringAttribute{
				Description: "Sets the expiration time for a posture check result. If empty, the result remains valid until it is overwritten by new data from the WARP client.",
				Optional:    true,
			},
			"schedule": schema.StringAttribute{
				Description: "Polling frequency for the WARP client posture check. Default: `5m` (poll every five minutes). Minimum: `1m`.",
				Optional:    true,
			},
			"input": schema.SingleNestedAttribute{
				Description: "The value to be checked against.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"operating_system": schema.StringAttribute{
						Description: "Operating system.\n\nOperating System.\nAvailable values: \"windows\", \"linux\", \"mac\", \"android\", \"ios\", \"chromeos\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"windows",
								"linux",
								"mac",
								"android",
								"ios",
								"chromeos",
							),
						},
					},
					"path": schema.StringAttribute{
						Description: "File path.\n\nPath for the application.",
						Optional:    true,
					},
					"exists": schema.BoolAttribute{
						Description: "Whether or not file exists.",
						Optional:    true,
					},
					"sha256": schema.StringAttribute{
						Description: "SHA-256.",
						Optional:    true,
					},
					"thumbprint": schema.StringAttribute{
						Description: "Signing certificate thumbprint.",
						Optional:    true,
					},
					"id": schema.StringAttribute{
						Description: "List ID.\n\nUUID of Access List.",
						Optional:    true,
					},
					"domain": schema.StringAttribute{
						Description: "Domain.",
						Optional:    true,
					},
					"operator": schema.StringAttribute{
						Description: "Operator.\n\nOperator to evaluate risk_level or eid_last_seen.\nAvailable values: \"<\", \"<=\", \">\", \">=\", \"==\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"<",
								"<=",
								">",
								">=",
								"==",
							),
						},
					},
					"version": schema.StringAttribute{
						Description: "Version of OS.\n\nVersion.",
						Optional:    true,
					},
					"os_distro_name": schema.StringAttribute{
						Description: "Operating System Distribution Name (linux only).",
						Optional:    true,
					},
					"os_distro_revision": schema.StringAttribute{
						Description: "Version of OS Distribution (linux only).",
						Optional:    true,
					},
					"os_version_extra": schema.StringAttribute{
						Description: "Additional operating system version details. For Windows, the UBR (Update Build Revision). For Mac or iOS, the Product Version Extra. For Linux, the distribution name and version.",
						Optional:    true,
					},
					"enabled": schema.BoolAttribute{
						Description: "Enabled.",
						Optional:    true,
					},
					"check_disks": schema.ListAttribute{
						Description: "List of volume names to be checked for encryption.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"require_all": schema.BoolAttribute{
						Description: "Whether to check all disks for encryption.",
						Optional:    true,
					},
					"certificate_id": schema.StringAttribute{
						Description: "UUID of Cloudflare managed certificate.",
						Optional:    true,
					},
					"cn": schema.StringAttribute{
						Description: "Common Name that is protected by the certificate.\n\nCertificate Common Name. This may include one or more variables in the ${ } notation. Only ${serial_number} and ${hostname} are valid variables.",
						Optional:    true,
					},
					"check_private_key": schema.BoolAttribute{
						Description: "Confirm the certificate was not imported from another device. We recommend keeping this enabled unless the certificate was deployed without a private key.",
						Optional:    true,
					},
					"extended_key_usage": schema.ListAttribute{
						Description: "List of values indicating purposes for which the certificate public key can be used.",
						Optional:    true,
						Validators: []validator.List{
							listvalidator.ValueStringsAre(
								stringvalidator.OneOfCaseInsensitive("clientAuth", "emailProtection"),
							),
						},
						ElementType: types.StringType,
					},
					"locations": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"paths": schema.ListAttribute{
								Description: "List of paths to check for client certificate on linux.",
								Optional:    true,
								ElementType: types.StringType,
							},
							"trust_stores": schema.ListAttribute{
								Description: "List of trust stores to check for client certificate.",
								Optional:    true,
								Validators: []validator.List{
									listvalidator.ValueStringsAre(
										stringvalidator.OneOfCaseInsensitive("system", "user"),
									),
								},
								ElementType: types.StringType,
							},
						},
					},
					"subject_alternative_names": schema.ListAttribute{
						Description: "List of certificate Subject Alternative Names.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"system_extensions": schema.ListNestedAttribute{
						Description: "System extensions that count as antivirus software. The check passes if any listed system extension is activated and enabled. macOS only, and required when the rule matches the `mac` platform.",
						Optional:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"bundle_id": schema.StringAttribute{
									Description: "The bundle identifier of the system extension.",
									Required:    true,
								},
								"team_id": schema.StringAttribute{
									Description: "The Apple Developer Team ID that signed the system extension.",
									Required:    true,
								},
							},
						},
					},
					"update_window_days": schema.Float64Attribute{
						Description: "Number of days that the antivirus should be updated within. Windows only.",
						Optional:    true,
					},
					"compliance_status": schema.StringAttribute{
						Description: "Compliance Status.\nAvailable values: \"compliant\", \"noncompliant\", \"unknown\", \"notapplicable\", \"ingraceperiod\", \"error\", \"conflict\", \"configmanager\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"compliant",
								"noncompliant",
								"unknown",
								"notapplicable",
								"ingraceperiod",
								"error",
								"conflict",
								"configmanager",
							),
						},
					},
					"connection_id": schema.StringAttribute{
						Description: "Posture Integration ID.",
						Optional:    true,
					},
					"last_seen": schema.StringAttribute{
						Description: "For more details on last seen, please refer to the Crowdstrike documentation.",
						Optional:    true,
					},
					"os": schema.StringAttribute{
						Description: "Os Version.",
						Optional:    true,
					},
					"overall": schema.StringAttribute{
						Description: "Overall.",
						Optional:    true,
					},
					"sensor_config": schema.StringAttribute{
						Description: "SensorConfig.",
						Optional:    true,
					},
					"state": schema.StringAttribute{
						Description: "For more details on state, please refer to the Crowdstrike documentation.\nAvailable values: \"online\", \"offline\", \"unknown\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"online",
								"offline",
								"unknown",
							),
						},
					},
					"version_operator": schema.StringAttribute{
						Description: "Version Operator.\nAvailable values: \"<\", \"<=\", \">\", \">=\", \"==\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"<",
								"<=",
								">",
								">=",
								"==",
							),
						},
					},
					"auth_state": schema.ListAttribute{
						Description: "The set of Kolide device authentication states that pass the posture check. Device must match one of the specified states.",
						Optional:    true,
						Validators: []validator.List{
							listvalidator.ValueStringsAre(
								stringvalidator.OneOfCaseInsensitive(
									"Good",
									"Notified",
									"Will Block",
									"Blocked",
								),
							),
						},
						ElementType: types.StringType,
					},
					"count_operator": schema.StringAttribute{
						Description: "Count Operator.\nAvailable values: \"<\", \"<=\", \">\", \">=\", \"==\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"<",
								"<=",
								">",
								">=",
								"==",
							),
						},
					},
					"issue_count": schema.StringAttribute{
						Description: "The Number of Issues.",
						Optional:    true,
					},
					"eid_last_seen": schema.StringAttribute{
						Description: "For more details on eid last seen, refer to the Tanium documentation.",
						Optional:    true,
					},
					"risk_level": schema.StringAttribute{
						Description: "For more details on risk level, refer to the Tanium documentation.\nAvailable values: \"low\", \"medium\", \"high\", \"critical\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"low",
								"medium",
								"high",
								"critical",
							),
						},
					},
					"score_operator": schema.StringAttribute{
						Description: "Score Operator.\nAvailable values: \"<\", \"<=\", \">\", \">=\", \"==\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"<",
								"<=",
								">",
								">=",
								"==",
							),
						},
					},
					"total_score": schema.Float64Attribute{
						Description: "For more details on total score, refer to the Tanium documentation.",
						Optional:    true,
					},
					"active_threats": schema.Float64Attribute{
						Description: "The Number of active threats.",
						Optional:    true,
					},
					"infected": schema.BoolAttribute{
						Description: "Whether device is infected.",
						Optional:    true,
					},
					"is_active": schema.BoolAttribute{
						Description: "Whether device is active.",
						Optional:    true,
					},
					"network_status": schema.StringAttribute{
						Description: "Network status of device.\nAvailable values: \"connected\", \"disconnected\", \"disconnecting\", \"connecting\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"connected",
								"disconnected",
								"disconnecting",
								"connecting",
							),
						},
					},
					"operational_state": schema.StringAttribute{
						Description: "Agent operational state.\nAvailable values: \"na\", \"partially_disabled\", \"auto_fully_disabled\", \"fully_disabled\", \"auto_partially_disabled\", \"disabled_error\", \"db_corruption\".",
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive(
								"na",
								"partially_disabled",
								"auto_fully_disabled",
								"fully_disabled",
								"auto_partially_disabled",
								"disabled_error",
								"db_corruption",
							),
						},
					},
					"score": schema.Float64Attribute{
						Description: "A value between 0-100 assigned to devices set by the 3rd party posture provider.",
						Optional:    true,
					},
				},
			},
			"match": schema.ListNestedAttribute{
				Description: "The conditions that the client must match to run the rule.",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"platform": schema.StringAttribute{
							Description: `Available values: "windows", "mac", "linux", "android", "ios", "chromeos".`,
							Optional:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive(
									"windows",
									"mac",
									"linux",
									"android",
									"ios",
									"chromeos",
								),
							},
						},
					},
				},
			},
			"enabled": schema.BoolAttribute{
				Description: "Whether the rule is enabled. This is a computed, read-only value. It is false for deprecated Kolide posture rules that still use the issue_count input, and true otherwise.",
				Computed:    true,
			},
		},
	}
}

func (r *ZeroTrustDevicePostureRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *ZeroTrustDevicePostureRuleResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
