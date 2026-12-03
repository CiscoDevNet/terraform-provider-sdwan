// Copyright © 2023 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

package provider

// Section below is generated&owned by "gen/generator.go". //template:begin imports
import (
	"context"
	"fmt"
	"net/url"

	"github.com/CiscoDevNet/terraform-provider-sdwan/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-sdwan"
	"github.com/tidwall/gjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource                     = &ServiceRoutingBGPProfileParcelDataSource{}
	_ datasource.DataSourceWithConfigure        = &ServiceRoutingBGPProfileParcelDataSource{}
	_ datasource.DataSourceWithConfigValidators = &ServiceRoutingBGPProfileParcelDataSource{}
)

func NewServiceRoutingBGPProfileParcelDataSource() datasource.DataSource {
	return &ServiceRoutingBGPProfileParcelDataSource{}
}

type ServiceRoutingBGPProfileParcelDataSource struct {
	client *sdwan.Client
}

func (d *ServiceRoutingBGPProfileParcelDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service_routing_bgp_feature"
}

func (d *ServiceRoutingBGPProfileParcelDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "This data source can read the Service Routing BGP Feature.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the Feature",
				Optional:            true,
				Computed:            true,
			},
			"version": schema.Int64Attribute{
				MarkdownDescription: "The version of the Feature",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the Feature",
				Optional:            true,
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description of the Feature",
				Computed:            true,
			},
			"feature_profile_id": schema.StringAttribute{
				MarkdownDescription: "Feature Profile ID",
				Required:            true,
			},
			"as_number": schema.StringAttribute{
				MarkdownDescription: "Set autonomous system number <1..4294967295> or <XX.YY>",
				Computed:            true,
			},
			"as_number_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"router_id": schema.StringAttribute{
				MarkdownDescription: "Configure BGP router identifier",
				Computed:            true,
			},
			"router_id_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"propagate_as_path": schema.BoolAttribute{
				MarkdownDescription: "Propagate AS Path",
				Computed:            true,
			},
			"propagate_as_path_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"propagate_community": schema.BoolAttribute{
				MarkdownDescription: "Propagate Community",
				Computed:            true,
			},
			"propagate_community_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"external_routes_distance": schema.Int64Attribute{
				MarkdownDescription: "Set administrative distance for external BGP routes",
				Computed:            true,
			},
			"external_routes_distance_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"internal_routes_distance": schema.Int64Attribute{
				MarkdownDescription: "Set administrative distance for internal BGP routes",
				Computed:            true,
			},
			"internal_routes_distance_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"local_routes_distance": schema.Int64Attribute{
				MarkdownDescription: "Set administrative distance for local BGP routes",
				Computed:            true,
			},
			"local_routes_distance_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"keepalive_time": schema.Int64Attribute{
				MarkdownDescription: "Interval (seconds) of keepalive messages sent to its BGP peer",
				Computed:            true,
			},
			"keepalive_time_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"hold_time": schema.Int64Attribute{
				MarkdownDescription: "Interval (seconds) not receiving a keepalive message declares a BGP peer down",
				Computed:            true,
			},
			"hold_time_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"always_compare_med": schema.BoolAttribute{
				MarkdownDescription: "Compare MEDs from all ASs when selecting active BGP paths",
				Computed:            true,
			},
			"always_compare_med_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"deterministic_med": schema.BoolAttribute{
				MarkdownDescription: "Compare MEDs from all routes from same AS when selecting active BGP paths",
				Computed:            true,
			},
			"deterministic_med_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"missing_med_as_worst": schema.BoolAttribute{
				MarkdownDescription: "If path has no MED, consider it to be worst path when selecting active BGP paths",
				Computed:            true,
			},
			"missing_med_as_worst_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"compare_router_id": schema.BoolAttribute{
				MarkdownDescription: "Compare router IDs when selecting active BGP paths",
				Computed:            true,
			},
			"compare_router_id_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"multipath_relax": schema.BoolAttribute{
				MarkdownDescription: "Ignore AS for multipath selection",
				Computed:            true,
			},
			"multipath_relax_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"ipv4_neighbors": schema.ListNestedAttribute{
				MarkdownDescription: "Set BGP IPv4 neighbors",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"address": schema.StringAttribute{
							MarkdownDescription: "Set neighbor address",
							Computed:            true,
						},
						"address_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "Set description",
							Computed:            true,
						},
						"description_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"shutdown": schema.BoolAttribute{
							MarkdownDescription: "Enable or disable a BGP neighbor",
							Computed:            true,
						},
						"shutdown_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"remote_as": schema.StringAttribute{
							MarkdownDescription: "Set remote autonomous system number",
							Computed:            true,
						},
						"remote_as_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"local_as": schema.StringAttribute{
							MarkdownDescription: "Set local autonomous number,Local-AS cannot have the local BGP protocol AS number or the AS number of the remote peer.The local-as is valid only if the peer is a true eBGP peer. It does not work for two peers in different sub-ASs in a confederation.",
							Computed:            true,
						},
						"local_as_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"keepalive_time": schema.Int64Attribute{
							MarkdownDescription: "Interval (seconds) of keepalive messages sent to its BGP peer",
							Computed:            true,
						},
						"keepalive_time_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"hold_time": schema.Int64Attribute{
							MarkdownDescription: "Interval (seconds) not receiving a keepalive message declares a BGP peer down",
							Computed:            true,
						},
						"hold_time_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"update_source_interface": schema.StringAttribute{
							MarkdownDescription: "Source interface name for BGP neighbor",
							Computed:            true,
						},
						"update_source_interface_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"next_hop_self": schema.BoolAttribute{
							MarkdownDescription: "Set router to be next hop for routes advertised to neighbor",
							Computed:            true,
						},
						"next_hop_self_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"send_community": schema.BoolAttribute{
							MarkdownDescription: "Send community attribute",
							Computed:            true,
						},
						"send_community_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"send_extended_community": schema.BoolAttribute{
							MarkdownDescription: "Send extended community attribute",
							Computed:            true,
						},
						"send_extended_community_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"ebgp_multihop": schema.Int64Attribute{
							MarkdownDescription: "Set TTL value for peers that are not directly connected",
							Computed:            true,
						},
						"ebgp_multihop_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"password": schema.StringAttribute{
							MarkdownDescription: "Set MD5 password on TCP connection with BGP peer [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]",
							Sensitive:           true,
							Computed:            true,
						},
						"password_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"password_wo": schema.StringAttribute{
							MarkdownDescription: "Set MD5 password on TCP connection with BGP peer [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]",
							Sensitive:           true,
							Computed:            true,
						},
						"password_wo_version": schema.Int64Attribute{
							MarkdownDescription: "Rotation trigger for `password_wo`. Increment this integer whenever the write-only value changes so that Terraform sends the new secret. The value is stored in state; the secret is not.",
							Computed:            true,
						},
						"send_label": schema.BoolAttribute{
							MarkdownDescription: "Send label",
							Computed:            true,
						},
						"send_label_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"as_override": schema.BoolAttribute{
							MarkdownDescription: "Override matching AS-number while sending update",
							Computed:            true,
						},
						"as_override_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"allowas_in_number": schema.Int64Attribute{
							MarkdownDescription: "The number of accept as-path with my AS present in it",
							Computed:            true,
						},
						"allowas_in_number_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"address_families": schema.ListNestedAttribute{
							MarkdownDescription: "Set BGP address family",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"family_type": schema.StringAttribute{
										MarkdownDescription: "Set IPv4 unicast address family",
										Computed:            true,
									},
									"policy_type": schema.StringAttribute{
										MarkdownDescription: "Neighbor received maximum prefix policy is disabled.",
										Computed:            true,
									},
									"restart_max_number_of_prefixes": schema.Int64Attribute{
										MarkdownDescription: "Set maximum number of prefixes accepted from BGP peer",
										Computed:            true,
									},
									"restart_max_number_of_prefixes_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"restart_threshold": schema.Int64Attribute{
										MarkdownDescription: "Set threshold(1 to 100) at which to generate a warning message",
										Computed:            true,
									},
									"restart_threshold_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"restart_interval": schema.Int64Attribute{
										MarkdownDescription: "Set the restart interval(minutes) when to restart BGP connection if threshold is exceeded",
										Computed:            true,
									},
									"restart_interval_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"warning_message_max_number_of_prefixes": schema.Int64Attribute{
										MarkdownDescription: "Set maximum number of prefixes accepted from BGP peer",
										Computed:            true,
									},
									"warning_message_max_number_of_prefixes_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"warning_message_threshold": schema.Int64Attribute{
										MarkdownDescription: "Set threshold(1 to 100) at which to generate a warning message",
										Computed:            true,
									},
									"warning_message_threshold_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"disable_peer_max_number_of_prefixes": schema.Int64Attribute{
										MarkdownDescription: "Set maximum number of prefixes accepted from BGP peer",
										Computed:            true,
									},
									"disable_peer_max_number_of_prefixes_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"disable_peer_threshold": schema.Int64Attribute{
										MarkdownDescription: "Set threshold(1 to 100) at which to generate a warning message",
										Computed:            true,
									},
									"disable_peer_threshold_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"in_route_policy_id": schema.StringAttribute{
										MarkdownDescription: "Set either in_route_policy_id or in_route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later",
										Computed:            true,
									},
									"in_route_policy_id_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"out_route_policy_id": schema.StringAttribute{
										MarkdownDescription: "Set either out_route_policy_id or out_route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later",
										Computed:            true,
									},
									"out_route_policy_id_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
								},
							},
						},
					},
				},
			},
			"ipv6_neighbors": schema.ListNestedAttribute{
				MarkdownDescription: "Set BGP IPv6 neighbors",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"address": schema.StringAttribute{
							MarkdownDescription: "Set IPv6 neighbor address",
							Computed:            true,
						},
						"address_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "Set description",
							Computed:            true,
						},
						"description_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"shutdown": schema.BoolAttribute{
							MarkdownDescription: "Enable or disable a BGP neighbor",
							Computed:            true,
						},
						"shutdown_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"remote_as": schema.StringAttribute{
							MarkdownDescription: "Set remote autonomous system number",
							Computed:            true,
						},
						"remote_as_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"local_as": schema.StringAttribute{
							MarkdownDescription: "Set local autonomous number,Local-AS cannot have the local BGP protocol AS number or the AS number of the remote peer.The local-as is valid only if the peer is a true eBGP peer. It does not work for two peers in different sub-ASs in a confederation.",
							Computed:            true,
						},
						"local_as_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"keepalive_time": schema.Int64Attribute{
							MarkdownDescription: "Set how often to advertise keepalive messages to BGP peer",
							Computed:            true,
						},
						"keepalive_time_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"hold_time": schema.Int64Attribute{
							MarkdownDescription: "Set how long to wait since receiving a keepalive message to consider BGP peer unavailable",
							Computed:            true,
						},
						"hold_time_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"update_source_interface": schema.StringAttribute{
							MarkdownDescription: "Source interface name for BGP neighbor",
							Computed:            true,
						},
						"update_source_interface_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"next_hop_self": schema.BoolAttribute{
							MarkdownDescription: "Set router to be next hop for routes advertised to neighbor",
							Computed:            true,
						},
						"next_hop_self_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"send_community": schema.BoolAttribute{
							MarkdownDescription: "Send community attribute",
							Computed:            true,
						},
						"send_community_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"send_extended_community": schema.BoolAttribute{
							MarkdownDescription: "Send extended community attribute",
							Computed:            true,
						},
						"send_extended_community_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"ebgp_multihop": schema.Int64Attribute{
							MarkdownDescription: "Set TTL value for peers that are not directly connected",
							Computed:            true,
						},
						"ebgp_multihop_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"password": schema.StringAttribute{
							MarkdownDescription: "Set MD5 password on TCP connection with BGP peer [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]",
							Sensitive:           true,
							Computed:            true,
						},
						"password_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"password_wo": schema.StringAttribute{
							MarkdownDescription: "Set MD5 password on TCP connection with BGP peer [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]",
							Sensitive:           true,
							Computed:            true,
						},
						"password_wo_version": schema.Int64Attribute{
							MarkdownDescription: "Rotation trigger for `password_wo`. Increment this integer whenever the write-only value changes so that Terraform sends the new secret. The value is stored in state; the secret is not.",
							Computed:            true,
						},
						"as_override": schema.BoolAttribute{
							MarkdownDescription: "Override matching AS-number while sending update",
							Computed:            true,
						},
						"as_override_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"allowas_in_number": schema.Int64Attribute{
							MarkdownDescription: "The number of accept as-path with my AS present in it",
							Computed:            true,
						},
						"allowas_in_number_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"address_families": schema.ListNestedAttribute{
							MarkdownDescription: "Set IPv6 BGP address family",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"family_type": schema.StringAttribute{
										MarkdownDescription: "Set IPv6 unicast address family",
										Computed:            true,
									},
									"policy_type": schema.StringAttribute{
										MarkdownDescription: "Neighbor received maximum prefix policy is disabled.",
										Computed:            true,
									},
									"restart_max_number_of_prefixes": schema.Int64Attribute{
										MarkdownDescription: "Set maximum number of prefixes accepted from BGP peer",
										Computed:            true,
									},
									"restart_max_number_of_prefixes_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"restart_threshold": schema.Int64Attribute{
										MarkdownDescription: "Set threshold(1 to 100) at which to generate a warning message",
										Computed:            true,
									},
									"restart_threshold_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"restart_interval": schema.Int64Attribute{
										MarkdownDescription: "Set the restart interval(minutes) when to restart BGP connection if threshold is exceeded",
										Computed:            true,
									},
									"restart_interval_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"warning_message_max_number_of_prefixes": schema.Int64Attribute{
										MarkdownDescription: "Set maximum number of prefixes accepted from BGP peer",
										Computed:            true,
									},
									"warning_message_max_number_of_prefixes_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"warning_message_threshold": schema.Int64Attribute{
										MarkdownDescription: "Set threshold(1 to 100) at which to generate a warning message",
										Computed:            true,
									},
									"warning_message_threshold_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"disable_peer_max_number_of_prefixes": schema.Int64Attribute{
										MarkdownDescription: "Set maximum number of prefixes accepted from BGP peer",
										Computed:            true,
									},
									"disable_peer_max_number_of_prefixes_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"disable_peer_threshold": schema.Int64Attribute{
										MarkdownDescription: "Set threshold(1 to 100) at which to generate a warning message",
										Computed:            true,
									},
									"disable_peer_threshold_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"in_route_policy_id": schema.StringAttribute{
										MarkdownDescription: "Set either in_route_policy_id or in_route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later",
										Computed:            true,
									},
									"in_route_policy_id_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
									"out_route_policy_id": schema.StringAttribute{
										MarkdownDescription: "Set either out_route_policy_id or out_route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later",
										Computed:            true,
									},
									"out_route_policy_id_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Computed:            true,
									},
								},
							},
						},
					},
				},
			},
			"ipv4_aggregate_addresses": schema.ListNestedAttribute{
				MarkdownDescription: "Aggregate prefixes in specific range",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"network_address": schema.StringAttribute{
							MarkdownDescription: "IP Address",
							Computed:            true,
						},
						"network_address_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"subnet_mask": schema.StringAttribute{
							MarkdownDescription: "Subnet Mask",
							Computed:            true,
						},
						"subnet_mask_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"as_set_path": schema.BoolAttribute{
							MarkdownDescription: "Set AS set path information",
							Computed:            true,
						},
						"as_set_path_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"summary_only": schema.BoolAttribute{
							MarkdownDescription: "Filter out more specific routes from updates",
							Computed:            true,
						},
						"summary_only_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
					},
				},
			},
			"ipv4_networks": schema.ListNestedAttribute{
				MarkdownDescription: "Configure the networks for BGP to advertise",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"network_address": schema.StringAttribute{
							MarkdownDescription: "IP Address",
							Computed:            true,
						},
						"network_address_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"subnet_mask": schema.StringAttribute{
							MarkdownDescription: "Subnet Mask",
							Computed:            true,
						},
						"subnet_mask_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
					},
				},
			},
			"ipv4_eibgp_maximum_paths": schema.Int64Attribute{
				MarkdownDescription: "Set maximum number of parallel IBGP paths for multipath load sharing",
				Computed:            true,
			},
			"ipv4_eibgp_maximum_paths_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"ipv4_originate": schema.BoolAttribute{
				MarkdownDescription: "BGP Default Information Originate",
				Computed:            true,
			},
			"ipv4_originate_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"ipv4_table_map_route_policy_id": schema.StringAttribute{
				MarkdownDescription: "Set either ipv4_table_map_route_policy_id or ipv4_table_map_route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later",
				Computed:            true,
			},
			"ipv4_table_map_route_policy_id_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"ipv4_table_map_filter": schema.BoolAttribute{
				MarkdownDescription: "Table map filtered or not",
				Computed:            true,
			},
			"ipv4_table_map_filter_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"ipv4_redistributes": schema.ListNestedAttribute{
				MarkdownDescription: "Redistribute routes into BGP",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"protocol": schema.StringAttribute{
							MarkdownDescription: "Set the protocol to redistribute routes from",
							Computed:            true,
						},
						"protocol_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"route_policy_id": schema.StringAttribute{
							MarkdownDescription: "Set either route_policy_id or route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later",
							Computed:            true,
						},
						"route_policy_id_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"translate_rib_metric": schema.BoolAttribute{
							MarkdownDescription: "Devices within the Cisco Catalyst SD-WAN overlay network use OMP for control plane information. Outside of the overlay, devices use other control plane protocols such as BGP or OSPF. A device at the interface between devices within the overlay network and devices outside of the overlay can translate OMP route metrics when redistributing routes to BGP or OSPF, to be usable by devices outside the overlay network.",
							Computed:            true,
						},
						"translate_rib_metric_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"metric": schema.Int64Attribute{
							MarkdownDescription: "Metric value, the metric value helps determine the preference of routes when multiple paths are available. A lower metric is typically more preferred",
							Computed:            true,
						},
						"metric_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"ospf_match_route": schema.SetAttribute{
							MarkdownDescription: "Match the OSPF internal,external type 1 or external type 2 route and redistribute them to BGP.",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"ospf_match_route_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
					},
				},
			},
			"ipv6_aggregate_addresses": schema.ListNestedAttribute{
				MarkdownDescription: "IPv6 Aggregate prefixes in specific range",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"aggregate_prefix": schema.StringAttribute{
							MarkdownDescription: "Configure the IPv6 prefixes to aggregate",
							Computed:            true,
						},
						"aggregate_prefix_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"as_set_path": schema.BoolAttribute{
							MarkdownDescription: "Set AS set path information",
							Computed:            true,
						},
						"as_set_path_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"summary_only": schema.BoolAttribute{
							MarkdownDescription: "Filter out more specific routes from updates",
							Computed:            true,
						},
						"summary_only_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
					},
				},
			},
			"ipv6_networks": schema.ListNestedAttribute{
				MarkdownDescription: "Configure the networks for BGP to advertise",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"network_prefix": schema.StringAttribute{
							MarkdownDescription: "Configure the prefixes for BGP to announce",
							Computed:            true,
						},
						"network_prefix_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
					},
				},
			},
			"ipv6_eibgp_maximum_paths": schema.Int64Attribute{
				MarkdownDescription: "Set maximum number of parallel IBGP paths for multipath load sharing",
				Computed:            true,
			},
			"ipv6_eibgp_maximum_paths_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"ipv6_originate": schema.BoolAttribute{
				MarkdownDescription: "BGP Default Information Originate",
				Computed:            true,
			},
			"ipv6_originate_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"ipv6_table_map_route_policy_id": schema.StringAttribute{
				MarkdownDescription: "Set either ipv6_table_map_route_policy_id or ipv6_table_map_route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later",
				Computed:            true,
			},
			"ipv6_table_map_route_policy_id_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"ipv6_table_map_filter": schema.BoolAttribute{
				MarkdownDescription: "Table map filtered or not",
				Computed:            true,
			},
			"ipv6_table_map_filter_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Computed:            true,
			},
			"ipv6_redistributes": schema.ListNestedAttribute{
				MarkdownDescription: "Redistribute routes into BGP",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"protocol": schema.StringAttribute{
							MarkdownDescription: "Set the protocol to redistribute routes from",
							Computed:            true,
						},
						"protocol_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"route_policy_id": schema.StringAttribute{
							MarkdownDescription: "Set either route_policy_id or route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later",
							Computed:            true,
						},
						"route_policy_id_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"translate_rib_metric": schema.BoolAttribute{
							MarkdownDescription: "Devices within the Cisco Catalyst SD-WAN overlay network use OMP for control plane information. Outside of the overlay, devices use other control plane protocols such as BGP or OSPF. A device at the interface between devices within the overlay network and devices outside of the overlay can translate OMP route metrics when redistributing routes to BGP or OSPF, to be usable by devices outside the overlay network.",
							Computed:            true,
						},
						"translate_rib_metric_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"metric": schema.Int64Attribute{
							MarkdownDescription: "Metric value, the metric value helps determine the preference of routes when multiple paths are available. A lower metric is typically more preferred",
							Computed:            true,
						},
						"metric_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
						"ospf_match_route": schema.SetAttribute{
							MarkdownDescription: "Match the OSPF internal,external type 1 or external type 2 route and redistribute them to BGP.",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"ospf_match_route_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *ServiceRoutingBGPProfileParcelDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
		),
	}
}

func (d *ServiceRoutingBGPProfileParcelDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*SdwanProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read
func (d *ServiceRoutingBGPProfileParcelDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ServiceRoutingBGP

	// Read config
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", config.Id.String()))
	if config.Id.IsNull() && !config.Name.IsNull() {
		// Look up parcel ID by name
		res, err := d.client.Get(config.getPath())
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve parcels, got error: %s", err))
			return
		}
		found := false
		res.Get("data").ForEach(func(_, v gjson.Result) bool {
			if v.Get("payload.name").String() == config.Name.ValueString() {
				config.Id = types.StringValue(v.Get("parcelId").String())
				found = true
				return false
			}
			return true
		})
		if !found {
			resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No parcel found with name: %s", config.Name.ValueString()))
			return
		}
	}

	res, err := d.client.Get(config.getPath() + "/" + url.QueryEscape(config.Id.ValueString()))
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object, got error: %s", err))
		return
	}

	config.fromBody(ctx, res, true)

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", config.Name.ValueString()))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end read
