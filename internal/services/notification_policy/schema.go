// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package notification_policy

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/schemata"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*NotificationPolicyResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: schemata.Description{
			Scopes: []string{
				"Account Settings Read",
				"Account Settings Write",
				"Notifications Read",
				"Notifications Write",
				"Observability Read",
				"Observability Write",
				"Zero Trust: PII Read",
			},
		}.String(),
		Version: 500,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "UUID",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"account_id": schema.StringAttribute{
				Description:   "The account id",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"alert_type": schema.StringAttribute{
				Description: "Refers to which event will trigger a Notification dispatch. You can use the endpoint to get available alert types which then will give you a list of possible values. This enum lists every alert type, not the ones a given account can create, since some types depend on entitlements or account type. To get the alert types an account can create, call `GET /accounts/{account_id}/alerting/v3/available_alerts`.\nAvailable values: \"abuse_report_alert\", \"access_custom_certificate_expiration_type\", \"advanced_ddos_attack_l4_alert\", \"advanced_ddos_attack_l7_alert\", \"advanced_http_alert_error\", \"attack_lifecycle\", \"bgp_advertisement_change\", \"bgp_hijack_notification\", \"billing_budget_alert\", \"billing_usage_alert\", \"block_notification_block_removed\", \"block_notification_new_block\", \"block_notification_review_rejected\", \"bot_traffic_basic_alert\", \"brand_protection_alert\", \"brand_protection_digest\", \"casb_weekly_digest\", \"clickhouse_alert_fw_anomaly\", \"clickhouse_alert_fw_ent_anomaly\", \"closed_port_scan_alert\", \"cloudforce_one_request_notification\", \"cmd_managed_defense_notification\", \"cni_maintenance_notification\", \"containers_security_alert\", \"custom_analytics\", \"custom_bot_detection_alert\", \"custom_ssl_certificate_event_type\", \"dedicated_ssl_certificate_event_type\", \"device_connectivity_anomaly_alert\", \"dex_device_connectivity_alert\", \"dex_synthetic_test_availability_alert\", \"dex_synthetic_test_latency_alert\", \"dos_attack_l4\", \"dos_attack_l7\", \"executive_communications\", \"expiring_service_token_alert\", \"failing_logpush_job_disabled_alert\", \"fbm_auto_advertisement\", \"fbm_dosd_attack\", \"fbm_volumetric_attack\", \"health_check_status_notification\", \"hostname_aop_custom_certificate_expiration_type\", \"http_alert_edge_error\", \"http_alert_origin_error\", \"image_notification\", \"image_resizing_notification\", \"incident_alert\", \"leaked_service_token_alert\", \"load_balancing_health_alert\", \"load_balancing_pool_enablement_alert\", \"log_explorer_ingest_rate_limit\", \"log_explorer_scheduled_query_results_alert\", \"logo_match_alert\", \"magic_endpoint_healthcheck_alert\", \"magic_tunnel_health_check_event\", \"magic_wan_tunnel_health\", \"maintenance_event_notification\", \"mtls_certificate_store_certificate_expiration_type\", \"open_port_scan_alert\", \"pages_event_alert\", \"radar_notification\", \"real_origin_monitoring\", \"scriptmonitor_alert_new_code_change_detections\", \"scriptmonitor_alert_new_hosts\", \"scriptmonitor_alert_new_malicious_hosts\", \"scriptmonitor_alert_new_malicious_scripts\", \"scriptmonitor_alert_new_malicious_url\", \"scriptmonitor_alert_new_max_length_resource_url\", \"scriptmonitor_alert_new_resources\", \"secondary_dns_all_primaries_failing\", \"secondary_dns_primaries_failing\", \"secondary_dns_warning\", \"secondary_dns_zone_successfully_updated\", \"secondary_dns_zone_validation_warning\", \"security_insights_alert\", \"sentinel_alert\", \"stakeout_credential_leak_alert\", \"stakeout_saved_query_daily_digest_alert\", \"stakeout_saved_query_immediate_alert\", \"stream_live_notifications\", \"synthetic_test_latency_alert\", \"synthetic_test_low_availability_alert\", \"traffic_anomalies_alert\", \"tunnel_health_event\", \"tunnel_update_event\", \"universal_ssl_event_type\", \"web_analytics_metrics_update\", \"workers_for_platforms_security_alert\", \"workers_observability_alert\", \"workers_observability_real_time_issue\", \"zone_aop_custom_certificate_expiration_type\".",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(
						"abuse_report_alert",
						"access_custom_certificate_expiration_type",
						"advanced_ddos_attack_l4_alert",
						"advanced_ddos_attack_l7_alert",
						"advanced_http_alert_error",
						"attack_lifecycle",
						"bgp_advertisement_change",
						"bgp_hijack_notification",
						"billing_budget_alert",
						"billing_usage_alert",
						"block_notification_block_removed",
						"block_notification_new_block",
						"block_notification_review_rejected",
						"bot_traffic_basic_alert",
						"brand_protection_alert",
						"brand_protection_digest",
						"casb_weekly_digest",
						"clickhouse_alert_fw_anomaly",
						"clickhouse_alert_fw_ent_anomaly",
						"closed_port_scan_alert",
						"cloudforce_one_request_notification",
						"cmd_managed_defense_notification",
						"cni_maintenance_notification",
						"containers_security_alert",
						"custom_analytics",
						"custom_bot_detection_alert",
						"custom_ssl_certificate_event_type",
						"dedicated_ssl_certificate_event_type",
						"device_connectivity_anomaly_alert",
						"dex_device_connectivity_alert",
						"dex_synthetic_test_availability_alert",
						"dex_synthetic_test_latency_alert",
						"dos_attack_l4",
						"dos_attack_l7",
						"executive_communications",
						"expiring_service_token_alert",
						"failing_logpush_job_disabled_alert",
						"fbm_auto_advertisement",
						"fbm_dosd_attack",
						"fbm_volumetric_attack",
						"health_check_status_notification",
						"hostname_aop_custom_certificate_expiration_type",
						"http_alert_edge_error",
						"http_alert_origin_error",
						"image_notification",
						"image_resizing_notification",
						"incident_alert",
						"leaked_service_token_alert",
						"load_balancing_health_alert",
						"load_balancing_pool_enablement_alert",
						"log_explorer_ingest_rate_limit",
						"log_explorer_scheduled_query_results_alert",
						"logo_match_alert",
						"magic_endpoint_healthcheck_alert",
						"magic_tunnel_health_check_event",
						"magic_wan_tunnel_health",
						"maintenance_event_notification",
						"mtls_certificate_store_certificate_expiration_type",
						"open_port_scan_alert",
						"pages_event_alert",
						"radar_notification",
						"real_origin_monitoring",
						"scriptmonitor_alert_new_code_change_detections",
						"scriptmonitor_alert_new_hosts",
						"scriptmonitor_alert_new_malicious_hosts",
						"scriptmonitor_alert_new_malicious_scripts",
						"scriptmonitor_alert_new_malicious_url",
						"scriptmonitor_alert_new_max_length_resource_url",
						"scriptmonitor_alert_new_resources",
						"secondary_dns_all_primaries_failing",
						"secondary_dns_primaries_failing",
						"secondary_dns_warning",
						"secondary_dns_zone_successfully_updated",
						"secondary_dns_zone_validation_warning",
						"security_insights_alert",
						"sentinel_alert",
						"stakeout_credential_leak_alert",
						"stakeout_saved_query_daily_digest_alert",
						"stakeout_saved_query_immediate_alert",
						"stream_live_notifications",
						"synthetic_test_latency_alert",
						"synthetic_test_low_availability_alert",
						"traffic_anomalies_alert",
						"tunnel_health_event",
						"tunnel_update_event",
						"universal_ssl_event_type",
						"web_analytics_metrics_update",
						"workers_for_platforms_security_alert",
						"workers_observability_alert",
						"workers_observability_real_time_issue",
						"zone_aop_custom_certificate_expiration_type",
					),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the policy.",
				Required:    true,
			},
			"mechanisms": schema.SingleNestedAttribute{
				Description: "List of IDs that will be used when dispatching a notification. IDs for email type will be the email address.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"email": schema.SetNestedAttribute{
						Optional:   true,
						CustomType: customfield.NewNestedObjectSetType[NotificationPolicyMechanismsEmailModel](ctx),
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Description: "The email address",
									Optional:    true,
								},
							},
						},
					},
					"pagerduty": schema.SetNestedAttribute{
						Optional:   true,
						CustomType: customfield.NewNestedObjectSetType[NotificationPolicyMechanismsPagerdutyModel](ctx),
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Description: "UUID",
									Optional:    true,
								},
							},
						},
					},
					"webhooks": schema.SetNestedAttribute{
						Optional:   true,
						CustomType: customfield.NewNestedObjectSetType[NotificationPolicyMechanismsWebhooksModel](ctx),
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id": schema.StringAttribute{
									Description: "UUID",
									Optional:    true,
								},
							},
						},
					},
				},
			},
			"alert_interval": schema.StringAttribute{
				Description: "Optional specification of how often to re-alert from the same incident, not support on all alert types.",
				Optional:    true,
			},
			"description": schema.StringAttribute{
				Description: "Optional description for the Notification policy.",
				Optional:    true,
			},
			"enabled": schema.BoolAttribute{
				Description: "Whether or not the Notification policy is enabled.",
				Computed:    true,
				Optional:    true,
				Default:     booldefault.StaticBool(true),
			},
			"filters": schema.SingleNestedAttribute{
				Description: "Optional filters that allow you to be alerted only on a subset of events for that alert type based on some criteria. This is only available for select alert types. See alert type documentation for more details.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[NotificationPolicyFiltersModel](ctx),
				Attributes: map[string]schema.Attribute{
					"actions": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
					"affected_asns": schema.ListAttribute{
						Description: "Used for configuring radar_notification",
						Optional:    true,
						ElementType: types.StringType,
					},
					"affected_components": schema.ListAttribute{
						Description: "Used for configuring incident_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"affected_locations": schema.ListAttribute{
						Description: "Used for configuring radar_notification",
						Optional:    true,
						ElementType: types.StringType,
					},
					"airport_code": schema.ListAttribute{
						Description: "Used for configuring maintenance_event_notification",
						Optional:    true,
						ElementType: types.StringType,
					},
					"alert_trigger_preferences": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
					"alert_trigger_preferences_long_window": schema.ListAttribute{
						Description: "Usage depends on specific alert type. Takes at most one value, a duration such as `4h`. custom_analytics requires it when alert_trigger_preferences is slo, zscore_spike, zscore_drop or zscore_spike_and_drop. There it must be at most 24h, and for the z-score types at least six times alert_trigger_preferences_short_window.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"alert_trigger_preferences_minimum_threshold": schema.ListAttribute{
						Description: "Usage depends on specific alert type. Takes at most one value, a number as a string.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"alert_trigger_preferences_operator": schema.ListAttribute{
						Description: "Used for configuring custom_analytics, which requires it. Takes exactly one value, the operator that compares the result with alert_trigger_preferences_value. It must be `<` unless alert_trigger_preferences is threshold.",
						Optional:    true,
						Validators: []validator.List{
							listvalidator.ValueStringsAre(
								stringvalidator.OneOfCaseInsensitive(
									"<",
									">",
									"<=",
									">=",
									"==",
									"!=",
								),
							),
						},
						ElementType: types.StringType,
					},
					"alert_trigger_preferences_short_window": schema.ListAttribute{
						Description: "Usage depends on specific alert type. Takes at most one value, a duration such as `5m`. custom_analytics requires it, and it must be at least 1m there. queues_lag_alert requires it, at least 5m.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"alert_trigger_preferences_value": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
					"check_id": schema.ListAttribute{
						Description: "Used for configuring magic_endpoint_healthcheck_alert. Takes one or more health check IDs, each a UUID. That alert type requires check_id together with alert_trigger_preferences set to slo, a numeric alert_trigger_preferences_value, and selectors set to failures.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"enabled": schema.ListAttribute{
						Description: "Used for configuring load_balancing_pool_enablement_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"environment": schema.ListAttribute{
						Description: "Used for configuring pages_event_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"event": schema.ListAttribute{
						Description: "Used for configuring pages_event_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"event_source": schema.ListAttribute{
						Description: "Used for configuring load_balancing_health_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"event_type": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
					"execution_interval": schema.ListAttribute{
						Description: "Used for configuring custom_analytics when source is sql_api. Other sources reject it. Takes at most one value, how often the query runs, as a duration in whole seconds such as `5m`. It can't be shorter than the minimum for the query, which is 1m, or 10m for Log Explorer datasets. If it's omitted, the API sets it to that minimum. Removing it from the configuration while nothing else changes keeps the stored value.",
						Computed:    true,
						Optional:    true,
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
					"group_by": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
					"health_check_id": schema.ListAttribute{
						Description: "Used for configuring health_check_status_notification",
						Optional:    true,
						ElementType: types.StringType,
					},
					"incident_impact": schema.ListAttribute{
						Description: "Used for configuring incident_alert",
						Optional:    true,
						Validators: []validator.List{
							listvalidator.ValueStringsAre(
								stringvalidator.OneOfCaseInsensitive(
									"INCIDENT_IMPACT_NONE",
									"INCIDENT_IMPACT_MINOR",
									"INCIDENT_IMPACT_MAJOR",
									"INCIDENT_IMPACT_CRITICAL",
								),
							),
						},
						ElementType: types.StringType,
					},
					"input_id": schema.ListAttribute{
						Description: "Used for configuring stream_live_notifications",
						Optional:    true,
						ElementType: types.StringType,
					},
					"insight_class": schema.ListAttribute{
						Description: "Used for configuring security_insights_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"limit": schema.ListAttribute{
						Description: "Used for configuring billing_usage_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"logo_tag": schema.ListAttribute{
						Description: "Used for configuring logo_match_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"megabits_per_second": schema.ListAttribute{
						Description: "Used for configuring advanced_ddos_attack_l4_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"new_health": schema.ListAttribute{
						Description: "Used for configuring load_balancing_health_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"new_status": schema.ListAttribute{
						Description: "Used for configuring tunnel_health_event",
						Optional:    true,
						ElementType: types.StringType,
					},
					"packets_per_second": schema.ListAttribute{
						Description: "Used for configuring advanced_ddos_attack_l4_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"pool_id": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
					"pop_names": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
					"product": schema.ListAttribute{
						Description: "Used for configuring billing_usage_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"project_id": schema.ListAttribute{
						Description: "Used for configuring pages_event_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"protocol": schema.ListAttribute{
						Description: "Used for configuring advanced_ddos_attack_l4_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"query_id": schema.ListAttribute{
						Description: "Used for configuring stakeout_saved_query_daily_digest_alert and stakeout_saved_query_immediate_alert, which require it. Takes exactly one value, the saved query ID.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"query_tag": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
					"requests_per_second": schema.ListAttribute{
						Description: "Used for configuring advanced_ddos_attack_l7_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"selectors": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
					"services": schema.ListAttribute{
						Description: "Used for configuring clickhouse_alert_fw_ent_anomaly",
						Optional:    true,
						ElementType: types.StringType,
					},
					"slo": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
					"source": schema.ListAttribute{
						Description: "Used for configuring custom_analytics, which requires it. Takes exactly one value, the dataset the alert queries.",
						Optional:    true,
						Validators: []validator.List{
							listvalidator.ValueStringsAre(
								stringvalidator.OneOfCaseInsensitive("workers_analytics_engine", "sql_api"),
							),
						},
						ElementType: types.StringType,
					},
					"status": schema.ListAttribute{
						Description: "Used for configuring health_check_status_notification",
						Optional:    true,
						ElementType: types.StringType,
					},
					"target_hostname": schema.ListAttribute{
						Description: "Used for configuring advanced_ddos_attack_l7_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"target_ip": schema.ListAttribute{
						Description: "Used for configuring advanced_ddos_attack_l4_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"target_zone_name": schema.ListAttribute{
						Description: "Used for configuring advanced_ddos_attack_l7_alert",
						Optional:    true,
						ElementType: types.StringType,
					},
					"token_id": schema.ListAttribute{
						Description: "Access service token IDs to include for expiring_service_token_alert. Omit this property to include all current and future service tokens.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"total_spend_dollars": schema.ListAttribute{
						Description: "Used for configuring billing_budget_alert. Takes exactly one value, the budget threshold in US dollars, as a string greater than zero.",
						Optional:    true,
						ElementType: types.StringType,
					},
					"traffic_exclusions": schema.ListAttribute{
						Description: "Used for configuring traffic_anomalies_alert",
						Optional:    true,
						Validators: []validator.List{
							listvalidator.ValueStringsAre(
								stringvalidator.OneOfCaseInsensitive("security_events"),
							),
						},
						ElementType: types.StringType,
					},
					"tunnel_id": schema.ListAttribute{
						Description: "Used for configuring tunnel_health_event",
						Optional:    true,
						ElementType: types.StringType,
					},
					"tunnel_name": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
					"type": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
					"where": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
					"zones": schema.ListAttribute{
						Description: "Usage depends on specific alert type",
						Optional:    true,
						ElementType: types.StringType,
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseNonNullStateForUnknown()},
			},
			"created": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"modified": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
		},
	}
}

func (r *NotificationPolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *NotificationPolicyResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
