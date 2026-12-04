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
	"regexp"
	"strings"
	"sync"

	"github.com/CiscoDevNet/terraform-provider-sdwan/internal/provider/helpers"
	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-sdwan"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure provider defined types fully satisfy framework interfaces
var _ resource.Resource = &ServiceRoutingBGPProfileParcelResource{}
var _ resource.ResourceWithImportState = &ServiceRoutingBGPProfileParcelResource{}

func NewServiceRoutingBGPProfileParcelResource() resource.Resource {
	return &ServiceRoutingBGPProfileParcelResource{}
}

type ServiceRoutingBGPProfileParcelResource struct {
	client      *sdwan.Client
	updateMutex *sync.Mutex
}

func (r *ServiceRoutingBGPProfileParcelResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service_routing_bgp_feature"
}

func (r *ServiceRoutingBGPProfileParcelResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource can manage a Service Routing BGP Feature.").AddMinimumVersionDescription("20.15.0").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the Feature",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"version": schema.Int64Attribute{
				MarkdownDescription: "The version of the Feature",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the Feature",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description of the Feature",
				Optional:            true,
			},
			"feature_profile_id": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Feature Profile ID").String,
				Required:            true,
			},
			"as_number": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Set autonomous system number <1..4294967295> or <XX.YY>").String,
				Optional:            true,
			},
			"as_number_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"router_id": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Configure BGP router identifier").String,
				Optional:            true,
			},
			"router_id_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"propagate_as_path": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Propagate AS Path").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"propagate_as_path_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"propagate_community": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Propagate Community").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"propagate_community_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"external_routes_distance": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Set administrative distance for external BGP routes").AddIntegerRangeDescription(1, 255).AddDefaultValueDescription("20").String,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 255),
				},
			},
			"external_routes_distance_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"internal_routes_distance": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Set administrative distance for internal BGP routes").AddIntegerRangeDescription(1, 255).AddDefaultValueDescription("200").String,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 255),
				},
			},
			"internal_routes_distance_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"local_routes_distance": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Set administrative distance for local BGP routes").AddIntegerRangeDescription(1, 255).AddDefaultValueDescription("20").String,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 255),
				},
			},
			"local_routes_distance_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"keepalive_time": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Interval (seconds) of keepalive messages sent to its BGP peer").AddIntegerRangeDescription(0, 65535).AddDefaultValueDescription("60").String,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.AtMost(65535),
				},
			},
			"keepalive_time_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"hold_time": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Interval (seconds) not receiving a keepalive message declares a BGP peer down").AddIntegerRangeDescription(0, 65535).AddDefaultValueDescription("180").String,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.AtMost(65535),
				},
			},
			"hold_time_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"always_compare_med": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Compare MEDs from all ASs when selecting active BGP paths").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"always_compare_med_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"deterministic_med": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Compare MEDs from all routes from same AS when selecting active BGP paths").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"deterministic_med_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"missing_med_as_worst": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("If path has no MED, consider it to be worst path when selecting active BGP paths").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"missing_med_as_worst_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"compare_router_id": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Compare router IDs when selecting active BGP paths").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"compare_router_id_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"multipath_relax": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Ignore AS for multipath selection").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"multipath_relax_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"ipv4_neighbors": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Set BGP IPv4 neighbors").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"address": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set neighbor address").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^((25[0-5]|2[0-4]\d|1\d\d|[1-9]\d|\d)\.){3}(25[0-5]|2[0-4]\d|1\d\d|[1-9]\d|\d)$`), ""),
							},
						},
						"address_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set description").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 32),
							},
						},
						"description_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"shutdown": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Enable or disable a BGP neighbor").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
						"shutdown_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"remote_as": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set remote autonomous system number").String,
							Optional:            true,
						},
						"remote_as_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"local_as": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set local autonomous number,Local-AS cannot have the local BGP protocol AS number or the AS number of the remote peer.The local-as is valid only if the peer is a true eBGP peer. It does not work for two peers in different sub-ASs in a confederation.").String,
							Optional:            true,
						},
						"local_as_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"keepalive_time": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Interval (seconds) of keepalive messages sent to its BGP peer").AddIntegerRangeDescription(0, 65535).AddDefaultValueDescription("60").String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.AtMost(65535),
							},
						},
						"keepalive_time_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"hold_time": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Interval (seconds) not receiving a keepalive message declares a BGP peer down").AddIntegerRangeDescription(0, 65535).AddDefaultValueDescription("180").String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.AtMost(65535),
							},
						},
						"hold_time_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"update_source_interface": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Source interface name for BGP neighbor").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(3, 32),
								stringvalidator.RegexMatches(regexp.MustCompile(`(ATM|ATM-ACR|AppGigabitEthernet|AppNav-Compress|AppNav-UnCompress|Async|BD-VIF|BDI|CEM|CEM-ACR|Cellular|Dialer|Embedded-Service-Engine|Ethernet|Ethernet-Internal|FastEthernet|FiftyGigabitEthernet|FiveGigabitEthernet|FortyGigabitEthernet|FourHundredGigE|GMPLS|GigabitEthernet|Group-Async|HundredGigE|L2LISP|LISP|Loopback|MFR|Multilink|Port-channel|SM|Serial|Service-Engine|TenGigabitEthernet|Tunnel|TwentyFiveGigE|TwentyFiveGigabitEthernet|TwoGigabitEthernet|TwoHundredGigE|Vif|Virtual-PPP|Virtual-Template|VirtualPortGroup|Vlan|Wlan-GigabitEthernet|nat64|nat66|ntp|nve|ospfv3|overlay|pseudowire|ucse|vasileft|vasiright|vmi)([0-9]*(. ?[1-9][0-9]*)*|[0-9/]+|[0-9]+/[0-9]+/[0-9]+:[0-9]+|[0-9]+/[0-9]+/[0-9]+|[0-9]+/[0-9]+|[0-9]+)`), ""),
							},
						},
						"update_source_interface_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"next_hop_self": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set router to be next hop for routes advertised to neighbor").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
						"next_hop_self_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"send_community": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Send community attribute").AddDefaultValueDescription("true").String,
							Optional:            true,
						},
						"send_community_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"send_extended_community": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Send extended community attribute").AddDefaultValueDescription("true").String,
							Optional:            true,
						},
						"send_extended_community_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"ebgp_multihop": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set TTL value for peers that are not directly connected").AddIntegerRangeDescription(1, 255).AddDefaultValueDescription("1").String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.Between(1, 255),
							},
						},
						"ebgp_multihop_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"password": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set MD5 password on TCP connection with BGP peer [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]").AddNote("Only one of `password`, `password_variable` and `password_wo` can be set.").AddNote("This attribute stores the secret in Terraform state. Prefer `password_wo` together with `password_wo_version`, which keeps it out of state.").String,
							Sensitive:           true,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 25),
							},
						},
						"password_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"password_wo": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set MD5 password on TCP connection with BGP peer [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]").AddNote("Only one of `password`, `password_variable` and `password_wo` can be set.").String,
							Sensitive:           true,
							WriteOnly:           true,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 25),
							},
						},
						"password_wo_version": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Rotation trigger for `password_wo`. Increment this integer whenever the write-only value changes so that Terraform sends the new secret. The value is stored in state; the secret is not.").String,
							Optional:            true,
						},
						"send_label": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Send label").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
						"send_label_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"as_override": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Override matching AS-number while sending update").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
						"as_override_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"allowas_in_number": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("The number of accept as-path with my AS present in it").AddIntegerRangeDescription(1, 10).String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.Between(1, 10),
							},
						},
						"allowas_in_number_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"address_families": schema.ListNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set BGP address family").String,
							Optional:            true,
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"family_type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set IPv4 unicast address family").AddStringEnumDescription("ipv4-unicast").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.OneOf("ipv4-unicast"),
										},
									},
									"policy_type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Neighbor received maximum prefix policy is disabled.").AddStringEnumDescription("restart", "off", "warning-only", "disable-peer").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.OneOf("restart", "off", "warning-only", "disable-peer"),
										},
									},
									"restart_max_number_of_prefixes": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set maximum number of prefixes accepted from BGP peer, Attribute conditional on `policy_type` equal to `restart`").AddIntegerRangeDescription(1, 4294967295).String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 4294967295),
										},
									},
									"restart_max_number_of_prefixes_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `restart`").String,
										Optional:            true,
									},
									"restart_threshold": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set threshold(1 to 100) at which to generate a warning message, Attribute conditional on `policy_type` equal to `restart`").AddIntegerRangeDescription(1, 100).AddDefaultValueDescription("75").String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 100),
										},
									},
									"restart_threshold_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `restart`").String,
										Optional:            true,
									},
									"restart_interval": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set the restart interval(minutes) when to restart BGP connection if threshold is exceeded, Attribute conditional on `policy_type` equal to `restart`").AddIntegerRangeDescription(1, 65535).String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 65535),
										},
									},
									"restart_interval_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `restart`").String,
										Optional:            true,
									},
									"warning_message_max_number_of_prefixes": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set maximum number of prefixes accepted from BGP peer, Attribute conditional on `policy_type` equal to `warning-only`").AddIntegerRangeDescription(1, 4294967295).String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 4294967295),
										},
									},
									"warning_message_max_number_of_prefixes_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `warning-only`").String,
										Optional:            true,
									},
									"warning_message_threshold": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set threshold(1 to 100) at which to generate a warning message, Attribute conditional on `policy_type` equal to `warning-only`").AddIntegerRangeDescription(1, 100).AddDefaultValueDescription("75").String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 100),
										},
									},
									"warning_message_threshold_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `warning-only`").String,
										Optional:            true,
									},
									"disable_peer_max_number_of_prefixes": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set maximum number of prefixes accepted from BGP peer, Attribute conditional on `policy_type` equal to `disable-peer`").AddIntegerRangeDescription(1, 4294967295).String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 4294967295),
										},
									},
									"disable_peer_max_number_of_prefixes_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `disable-peer`").String,
										Optional:            true,
									},
									"disable_peer_threshold": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set threshold(1 to 100) at which to generate a warning message, Attribute conditional on `policy_type` equal to `disable-peer`").AddIntegerRangeDescription(1, 100).AddDefaultValueDescription("75").String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 100),
										},
									},
									"disable_peer_threshold_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `disable-peer`").String,
										Optional:            true,
									},
									"in_route_policy_id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set either in_route_policy_id or in_route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `in_route_policy_id` being set").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.RegexMatches(regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`), ""),
										},
									},
									"in_route_policy_id_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `in_route_policy_id` being set").String,
										Optional:            true,
									},
									"out_route_policy_id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set either out_route_policy_id or out_route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `out_route_policy_id` being set").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.RegexMatches(regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`), ""),
										},
									},
									"out_route_policy_id_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `out_route_policy_id` being set").String,
										Optional:            true,
									},
								},
							},
						},
					},
				},
			},
			"ipv6_neighbors": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Set BGP IPv6 neighbors").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"address": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set IPv6 neighbor address").String,
							Optional:            true,
						},
						"address_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set description").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 32),
							},
						},
						"description_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"shutdown": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Enable or disable a BGP neighbor").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
						"shutdown_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"remote_as": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set remote autonomous system number").String,
							Optional:            true,
						},
						"remote_as_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"local_as": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set local autonomous number,Local-AS cannot have the local BGP protocol AS number or the AS number of the remote peer.The local-as is valid only if the peer is a true eBGP peer. It does not work for two peers in different sub-ASs in a confederation.").String,
							Optional:            true,
						},
						"local_as_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"keepalive_time": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set how often to advertise keepalive messages to BGP peer").AddIntegerRangeDescription(0, 65535).AddDefaultValueDescription("60").String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.AtMost(65535),
							},
						},
						"keepalive_time_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"hold_time": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set how long to wait since receiving a keepalive message to consider BGP peer unavailable").AddIntegerRangeDescription(0, 65535).AddDefaultValueDescription("180").String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.AtMost(65535),
							},
						},
						"hold_time_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"update_source_interface": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Source interface name for BGP neighbor").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(3, 32),
								stringvalidator.RegexMatches(regexp.MustCompile(`(ATM|ATM-ACR|AppGigabitEthernet|AppNav-Compress|AppNav-UnCompress|Async|BD-VIF|BDI|CEM|CEM-ACR|Cellular|Dialer|Embedded-Service-Engine|Ethernet|Ethernet-Internal|FastEthernet|FiftyGigabitEthernet|FiveGigabitEthernet|FortyGigabitEthernet|FourHundredGigE|GMPLS|GigabitEthernet|Group-Async|HundredGigE|L2LISP|LISP|Loopback|MFR|Multilink|Port-channel|SM|Serial|Service-Engine|TenGigabitEthernet|Tunnel|TwentyFiveGigE|TwentyFiveGigabitEthernet|TwoGigabitEthernet|TwoHundredGigE|Vif|Virtual-PPP|Virtual-Template|VirtualPortGroup|Vlan|Wlan-GigabitEthernet|nat64|nat66|ntp|nve|ospfv3|overlay|pseudowire|ucse|vasileft|vasiright|vmi)([0-9]*(. ?[1-9][0-9]*)*|[0-9/]+|[0-9]+/[0-9]+/[0-9]+:[0-9]+|[0-9]+/[0-9]+/[0-9]+|[0-9]+/[0-9]+|[0-9]+)`), ""),
							},
						},
						"update_source_interface_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"next_hop_self": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set router to be next hop for routes advertised to neighbor").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
						"next_hop_self_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"send_community": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Send community attribute").AddDefaultValueDescription("true").String,
							Optional:            true,
						},
						"send_community_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"send_extended_community": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Send extended community attribute").AddDefaultValueDescription("true").String,
							Optional:            true,
						},
						"send_extended_community_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"ebgp_multihop": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set TTL value for peers that are not directly connected").AddIntegerRangeDescription(1, 255).AddDefaultValueDescription("1").String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.Between(1, 255),
							},
						},
						"ebgp_multihop_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"password": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set MD5 password on TCP connection with BGP peer [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]").AddNote("Only one of `password`, `password_variable` and `password_wo` can be set.").AddNote("This attribute stores the secret in Terraform state. Prefer `password_wo` together with `password_wo_version`, which keeps it out of state.").String,
							Sensitive:           true,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 25),
							},
						},
						"password_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"password_wo": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set MD5 password on TCP connection with BGP peer [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]").AddNote("Only one of `password`, `password_variable` and `password_wo` can be set.").String,
							Sensitive:           true,
							WriteOnly:           true,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 25),
							},
						},
						"password_wo_version": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Rotation trigger for `password_wo`. Increment this integer whenever the write-only value changes so that Terraform sends the new secret. The value is stored in state; the secret is not.").String,
							Optional:            true,
						},
						"as_override": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Override matching AS-number while sending update").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
						"as_override_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"allowas_in_number": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("The number of accept as-path with my AS present in it").AddIntegerRangeDescription(1, 10).String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.Between(1, 10),
							},
						},
						"allowas_in_number_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"address_families": schema.ListNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set IPv6 BGP address family").String,
							Optional:            true,
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"family_type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set IPv6 unicast address family").AddStringEnumDescription("ipv6-unicast").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.OneOf("ipv6-unicast"),
										},
									},
									"policy_type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Neighbor received maximum prefix policy is disabled.").AddStringEnumDescription("restart", "off", "warning-only", "disable-peer").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.OneOf("restart", "off", "warning-only", "disable-peer"),
										},
									},
									"restart_max_number_of_prefixes": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set maximum number of prefixes accepted from BGP peer, Attribute conditional on `policy_type` equal to `restart`").AddIntegerRangeDescription(1, 4294967295).String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 4294967295),
										},
									},
									"restart_max_number_of_prefixes_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `restart`").String,
										Optional:            true,
									},
									"restart_threshold": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set threshold(1 to 100) at which to generate a warning message, Attribute conditional on `policy_type` equal to `restart`").AddIntegerRangeDescription(1, 100).AddDefaultValueDescription("75").String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 100),
										},
									},
									"restart_threshold_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `restart`").String,
										Optional:            true,
									},
									"restart_interval": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set the restart interval(minutes) when to restart BGP connection if threshold is exceeded, Attribute conditional on `policy_type` equal to `restart`").AddIntegerRangeDescription(1, 65535).String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 65535),
										},
									},
									"restart_interval_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `restart`").String,
										Optional:            true,
									},
									"warning_message_max_number_of_prefixes": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set maximum number of prefixes accepted from BGP peer, Attribute conditional on `policy_type` equal to `warning-only`").AddIntegerRangeDescription(1, 4294967295).String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 4294967295),
										},
									},
									"warning_message_max_number_of_prefixes_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `warning-only`").String,
										Optional:            true,
									},
									"warning_message_threshold": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set threshold(1 to 100) at which to generate a warning message, Attribute conditional on `policy_type` equal to `warning-only`").AddIntegerRangeDescription(1, 100).AddDefaultValueDescription("75").String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 100),
										},
									},
									"warning_message_threshold_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `warning-only`").String,
										Optional:            true,
									},
									"disable_peer_max_number_of_prefixes": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set maximum number of prefixes accepted from BGP peer, Attribute conditional on `policy_type` equal to `disable-peer`").AddIntegerRangeDescription(1, 4294967295).String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 4294967295),
										},
									},
									"disable_peer_max_number_of_prefixes_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `disable-peer`").String,
										Optional:            true,
									},
									"disable_peer_threshold": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set threshold(1 to 100) at which to generate a warning message, Attribute conditional on `policy_type` equal to `disable-peer`").AddIntegerRangeDescription(1, 100).AddDefaultValueDescription("75").String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 100),
										},
									},
									"disable_peer_threshold_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `policy_type` equal to `disable-peer`").String,
										Optional:            true,
									},
									"in_route_policy_id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set either in_route_policy_id or in_route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `in_route_policy_id` being set").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.RegexMatches(regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`), ""),
										},
									},
									"in_route_policy_id_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `in_route_policy_id` being set").String,
										Optional:            true,
									},
									"out_route_policy_id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set either out_route_policy_id or out_route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `out_route_policy_id` being set").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.RegexMatches(regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`), ""),
										},
									},
									"out_route_policy_id_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `out_route_policy_id` being set").String,
										Optional:            true,
									},
								},
							},
						},
					},
				},
			},
			"ipv4_aggregate_addresses": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Aggregate prefixes in specific range").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"network_address": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("IP Address").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^((25[0-5]|2[0-4]\d|1\d\d|[1-9]\d|\d)\.){3}(25[0-5]|2[0-4]\d|1\d\d|[1-9]\d|\d)$`), ""),
							},
						},
						"network_address_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"subnet_mask": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Subnet Mask").AddStringEnumDescription("255.255.255.255", "255.255.255.254", "255.255.255.252", "255.255.255.248", "255.255.255.240", "255.255.255.224", "255.255.255.192", "255.255.255.128", "255.255.255.0", "255.255.254.0", "255.255.252.0", "255.255.248.0", "255.255.240.0", "255.255.224.0", "255.255.192.0", "255.255.128.0", "255.255.0.0", "255.254.0.0", "255.252.0.0", "255.248.0.0", "255.240.0.0", "255.224.0.0", "255.192.0.0", "255.128.0.0", "255.0.0.0", "254.0.0.0", "252.0.0.0", "248.0.0.0", "240.0.0.0", "224.0.0.0", "192.0.0.0", "128.0.0.0", "0.0.0.0").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("255.255.255.255", "255.255.255.254", "255.255.255.252", "255.255.255.248", "255.255.255.240", "255.255.255.224", "255.255.255.192", "255.255.255.128", "255.255.255.0", "255.255.254.0", "255.255.252.0", "255.255.248.0", "255.255.240.0", "255.255.224.0", "255.255.192.0", "255.255.128.0", "255.255.0.0", "255.254.0.0", "255.252.0.0", "255.248.0.0", "255.240.0.0", "255.224.0.0", "255.192.0.0", "255.128.0.0", "255.0.0.0", "254.0.0.0", "252.0.0.0", "248.0.0.0", "240.0.0.0", "224.0.0.0", "192.0.0.0", "128.0.0.0", "0.0.0.0"),
							},
						},
						"subnet_mask_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"as_set_path": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set AS set path information").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
						"as_set_path_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"summary_only": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Filter out more specific routes from updates").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
						"summary_only_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
					},
				},
			},
			"ipv4_networks": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Configure the networks for BGP to advertise").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"network_address": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("IP Address").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^((25[0-5]|2[0-4]\d|1\d\d|[1-9]\d|\d)\.){3}(25[0-5]|2[0-4]\d|1\d\d|[1-9]\d|\d)$`), ""),
							},
						},
						"network_address_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"subnet_mask": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Subnet Mask").AddStringEnumDescription("255.255.255.255", "255.255.255.254", "255.255.255.252", "255.255.255.248", "255.255.255.240", "255.255.255.224", "255.255.255.192", "255.255.255.128", "255.255.255.0", "255.255.254.0", "255.255.252.0", "255.255.248.0", "255.255.240.0", "255.255.224.0", "255.255.192.0", "255.255.128.0", "255.255.0.0", "255.254.0.0", "255.252.0.0", "255.248.0.0", "255.240.0.0", "255.224.0.0", "255.192.0.0", "255.128.0.0", "255.0.0.0", "254.0.0.0", "252.0.0.0", "248.0.0.0", "240.0.0.0", "224.0.0.0", "192.0.0.0", "128.0.0.0", "0.0.0.0").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("255.255.255.255", "255.255.255.254", "255.255.255.252", "255.255.255.248", "255.255.255.240", "255.255.255.224", "255.255.255.192", "255.255.255.128", "255.255.255.0", "255.255.254.0", "255.255.252.0", "255.255.248.0", "255.255.240.0", "255.255.224.0", "255.255.192.0", "255.255.128.0", "255.255.0.0", "255.254.0.0", "255.252.0.0", "255.248.0.0", "255.240.0.0", "255.224.0.0", "255.192.0.0", "255.128.0.0", "255.0.0.0", "254.0.0.0", "252.0.0.0", "248.0.0.0", "240.0.0.0", "224.0.0.0", "192.0.0.0", "128.0.0.0", "0.0.0.0"),
							},
						},
						"subnet_mask_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
					},
				},
			},
			"ipv4_eibgp_maximum_paths": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Set maximum number of parallel IBGP paths for multipath load sharing").AddIntegerRangeDescription(1, 32).String,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 32),
				},
			},
			"ipv4_eibgp_maximum_paths_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"ipv4_originate": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("BGP Default Information Originate").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"ipv4_originate_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"ipv4_table_map_route_policy_id": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Set either ipv4_table_map_route_policy_id or ipv4_table_map_route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `ipv4_table_map_route_policy_id` being set").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`), ""),
				},
			},
			"ipv4_table_map_route_policy_id_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `ipv4_table_map_route_policy_id` being set").String,
				Optional:            true,
			},
			"ipv4_table_map_filter": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Table map filtered or not").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"ipv4_table_map_filter_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"ipv4_redistributes": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Redistribute routes into BGP").String,
				Optional:            true,
				Validators: []validator.List{
					listvalidator.SizeAtMost(7),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"protocol": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the protocol to redistribute routes from").AddStringEnumDescription("static", "connected", "omp", "nat", "ospf", "ospfv3", "eigrp").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("static", "connected", "omp", "nat", "ospf", "ospfv3", "eigrp"),
							},
						},
						"protocol_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"route_policy_id": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set either route_policy_id or route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `route_policy_id` being set").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`), ""),
							},
						},
						"route_policy_id_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `route_policy_id` being set").String,
							Optional:            true,
						},
						"translate_rib_metric": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Devices within the Cisco Catalyst SD-WAN overlay network use OMP for control plane information. Outside of the overlay, devices use other control plane protocols such as BGP or OSPF. A device at the interface between devices within the overlay network and devices outside of the overlay can translate OMP route metrics when redistributing routes to BGP or OSPF, to be usable by devices outside the overlay network., Attribute conditional on `protocol` equal to `omp`").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
						"translate_rib_metric_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `protocol` equal to `omp`").String,
							Optional:            true,
						},
						"metric": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Metric value, the metric value helps determine the preference of routes when multiple paths are available. A lower metric is typically more preferred").AddIntegerRangeDescription(0, 4294967295).String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.AtMost(4294967295),
							},
						},
						"metric_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"ospf_match_route": schema.SetAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match the OSPF internal,external type 1 or external type 2 route and redistribute them to BGP., Attribute conditional on `protocol` equal to `ospf`").String,
							ElementType:         types.StringType,
							Optional:            true,
							Validators: []validator.Set{
								setvalidator.SizeAtLeast(1),
							},
						},
						"ospf_match_route_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `protocol` equal to `ospf`").String,
							Optional:            true,
						},
					},
				},
			},
			"ipv6_aggregate_addresses": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("IPv6 Aggregate prefixes in specific range").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"aggregate_prefix": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Configure the IPv6 prefixes to aggregate").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`((^\s*((([0-9A-Fa-f]{1,4}:){7}([0-9A-Fa-f]{1,4}|:))|(([0-9A-Fa-f]{1,4}:){6}(:[0-9A-Fa-f]{1,4}|((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3})|:))|(([0-9A-Fa-f]{1,4}:){5}(((:[0-9A-Fa-f]{1,4}){1,2})|:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3})|:))|(([0-9A-Fa-f]{1,4}:){4}(((:[0-9A-Fa-f]{1,4}){1,3})|((:[0-9A-Fa-f]{1,4})?:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9A-Fa-f]{1,4}:){3}(((:[0-9A-Fa-f]{1,4}){1,4})|((:[0-9A-Fa-f]{1,4}){0,2}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9A-Fa-f]{1,4}:){2}(((:[0-9A-Fa-f]{1,4}){1,5})|((:[0-9A-Fa-f]{1,4}){0,3}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9A-Fa-f]{1,4}:){1}(((:[0-9A-Fa-f]{1,4}){1,6})|((:[0-9A-Fa-f]{1,4}){0,4}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(:(((:[0-9A-Fa-f]{1,4}){1,7})|((:[0-9A-Fa-f]{1,4}){0,5}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:)))(%.+)?\s*(\/)(\b([0-9]{1,2}|1[01][0-9]|12[0-8])\b)$))`), ""),
							},
						},
						"aggregate_prefix_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"as_set_path": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set AS set path information").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
						"as_set_path_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"summary_only": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Filter out more specific routes from updates").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
						"summary_only_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
					},
				},
			},
			"ipv6_networks": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Configure the networks for BGP to advertise").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"network_prefix": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Configure the prefixes for BGP to announce").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`((^\s*((([0-9A-Fa-f]{1,4}:){7}([0-9A-Fa-f]{1,4}|:))|(([0-9A-Fa-f]{1,4}:){6}(:[0-9A-Fa-f]{1,4}|((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3})|:))|(([0-9A-Fa-f]{1,4}:){5}(((:[0-9A-Fa-f]{1,4}){1,2})|:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3})|:))|(([0-9A-Fa-f]{1,4}:){4}(((:[0-9A-Fa-f]{1,4}){1,3})|((:[0-9A-Fa-f]{1,4})?:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9A-Fa-f]{1,4}:){3}(((:[0-9A-Fa-f]{1,4}){1,4})|((:[0-9A-Fa-f]{1,4}){0,2}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9A-Fa-f]{1,4}:){2}(((:[0-9A-Fa-f]{1,4}){1,5})|((:[0-9A-Fa-f]{1,4}){0,3}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9A-Fa-f]{1,4}:){1}(((:[0-9A-Fa-f]{1,4}){1,6})|((:[0-9A-Fa-f]{1,4}){0,4}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(:(((:[0-9A-Fa-f]{1,4}){1,7})|((:[0-9A-Fa-f]{1,4}){0,5}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:)))(%.+)?\s*(\/)(\b([0-9]{1,2}|1[01][0-9]|12[0-8])\b)$))`), ""),
							},
						},
						"network_prefix_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
					},
				},
			},
			"ipv6_eibgp_maximum_paths": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Set maximum number of parallel IBGP paths for multipath load sharing").AddIntegerRangeDescription(1, 32).String,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 32),
				},
			},
			"ipv6_eibgp_maximum_paths_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"ipv6_originate": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("BGP Default Information Originate").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"ipv6_originate_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"ipv6_table_map_route_policy_id": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Set either ipv6_table_map_route_policy_id or ipv6_table_map_route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `ipv6_table_map_route_policy_id` being set").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`), ""),
				},
			},
			"ipv6_table_map_route_policy_id_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `ipv6_table_map_route_policy_id` being set").String,
				Optional:            true,
			},
			"ipv6_table_map_filter": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Table map filtered or not").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"ipv6_table_map_filter_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"ipv6_redistributes": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Redistribute routes into BGP").String,
				Optional:            true,
				Validators: []validator.List{
					listvalidator.SizeAtMost(5),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"protocol": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the protocol to redistribute routes from").AddStringEnumDescription("static", "connected", "ospf", "omp").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("static", "connected", "ospf", "omp"),
							},
						},
						"protocol_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"route_policy_id": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set either route_policy_id or route_policy_id_variable, not both, and the variable option requires SD-WAN Manager 20.18.5 or later, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `route_policy_id` being set").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`), ""),
							},
						},
						"route_policy_id_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `route_policy_id` being set").String,
							Optional:            true,
						},
						"translate_rib_metric": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Devices within the Cisco Catalyst SD-WAN overlay network use OMP for control plane information. Outside of the overlay, devices use other control plane protocols such as BGP or OSPF. A device at the interface between devices within the overlay network and devices outside of the overlay can translate OMP route metrics when redistributing routes to BGP or OSPF, to be usable by devices outside the overlay network., Attribute conditional on `protocol` equal to `omp`").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
						"translate_rib_metric_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `protocol` equal to `omp`").String,
							Optional:            true,
						},
						"metric": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Metric value, the metric value helps determine the preference of routes when multiple paths are available. A lower metric is typically more preferred, Attribute conditional on `protocol` equal to `ospf`").AddIntegerRangeDescription(0, 4294967295).String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.AtMost(4294967295),
							},
						},
						"metric_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `protocol` equal to `ospf`").String,
							Optional:            true,
						},
						"ospf_match_route": schema.SetAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match the OSPF internal,external type 1 or external type 2 route and redistribute them to BGP., Attribute conditional on `protocol` equal to `ospf`").String,
							ElementType:         types.StringType,
							Optional:            true,
							Validators: []validator.Set{
								setvalidator.SizeAtLeast(1),
							},
						},
						"ospf_match_route_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on `protocol` equal to `ospf`").String,
							Optional:            true,
						},
					},
				},
			},
		},
	}
}

func (r *ServiceRoutingBGPProfileParcelResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*SdwanProviderData).Client
	r.updateMutex = req.ProviderData.(*SdwanProviderData).UpdateMutex
}

var _ resource.ResourceWithValidateConfig = &ServiceRoutingBGPProfileParcelResource{}

// ValidateConfig enforces the rules between a secret attribute, its "_variable"
// sibling and its write-only twin.
//
// All diagnostics here are resource-scoped (AddError/AddWarning, never
// AddAttributeError) and the schema deliberately carries no
// ConflictsWith/ExactlyOneOf/AlsoRequires validators. Terraform renders an
// attribute-scoped diagnostic together with the offending raw configuration line,
// which would print the secret into plan output and CI logs. Sensitive: true does
// not suppress that.
func (r *ServiceRoutingBGPProfileParcelResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {

	{
		// Secrets nested in "ipv4_neighbors" are validated per element. A list that cannot be
		// read as a whole - because it is still unknown at validate time - is skipped rather
		// than reported, since there is nothing to check yet.
		var cfgIpv4Neighbors []ServiceRoutingBGPIpv4Neighbors
		if diags := req.Config.GetAttribute(ctx, path.Root("ipv4_neighbors"), &cfgIpv4Neighbors); !diags.HasError() {
			for i := range cfgIpv4Neighbors {
				el := cfgIpv4Neighbors[i]

				// An unknown value is one that is not resolved yet at validate time, for example an
				// ephemeral resource attribute or a random_password reference. Treat it as "not
				// decided" rather than "set", otherwise every such configuration trips a false error.
				if !el.Password.IsUnknown() && !el.PasswordWo.IsUnknown() && !el.Password.IsNull() && !el.PasswordWo.IsNull() {
					resp.Diagnostics.AddError(
						"Invalid Attribute Combination",
						fmt.Sprintf("Only one of `password` and `password_wo` can be set in `ipv4_neighbors` element %d.", i),
					)
				}
				if !el.PasswordVariable.IsUnknown() && !el.PasswordWo.IsUnknown() && !el.PasswordVariable.IsNull() && !el.PasswordWo.IsNull() {
					resp.Diagnostics.AddError(
						"Invalid Attribute Combination",
						fmt.Sprintf("`password_variable` and `password_wo` cannot both be set in `ipv4_neighbors` element %d. `password_variable` defers the value to a device variable, so the write-only value would never be sent.", i),
					)
				}
				if !el.Password.IsUnknown() && !el.PasswordVariable.IsUnknown() && !el.Password.IsNull() && !el.PasswordVariable.IsNull() {
					resp.Diagnostics.AddWarning(
						"Conflicting Attribute Combination",
						fmt.Sprintf("Both `password` and `password_variable` are set in `ipv4_neighbors` element %d. `password_variable` takes precedence, so the value of `password` is not sent to the device - but it is still stored in Terraform state. Set only one of them.", i),
					)
				}
				if !el.PasswordWo.IsUnknown() && !el.PasswordWoVersion.IsUnknown() && !el.PasswordWo.IsNull() && el.PasswordWoVersion.IsNull() {
					resp.Diagnostics.AddError(
						"Missing Required Attribute",
						fmt.Sprintf("`password_wo_version` must be set when `password_wo` is used in `ipv4_neighbors` element %d. The write-only value is not stored in state, so Terraform can only detect a change to it through the version.", i),
					)
				}
				if !el.PasswordWoVersion.IsUnknown() && !el.PasswordWo.IsUnknown() && !el.PasswordWoVersion.IsNull() && el.PasswordWo.IsNull() {
					resp.Diagnostics.AddError(
						"Missing Required Attribute",
						fmt.Sprintf("`password_wo` must be set when `password_wo_version` is used in `ipv4_neighbors` element %d.", i),
					)
				}
			}
		}
	}

	{
		// Secrets nested in "ipv6_neighbors" are validated per element. A list that cannot be
		// read as a whole - because it is still unknown at validate time - is skipped rather
		// than reported, since there is nothing to check yet.
		var cfgIpv6Neighbors []ServiceRoutingBGPIpv6Neighbors
		if diags := req.Config.GetAttribute(ctx, path.Root("ipv6_neighbors"), &cfgIpv6Neighbors); !diags.HasError() {
			for i := range cfgIpv6Neighbors {
				el := cfgIpv6Neighbors[i]

				// An unknown value is one that is not resolved yet at validate time, for example an
				// ephemeral resource attribute or a random_password reference. Treat it as "not
				// decided" rather than "set", otherwise every such configuration trips a false error.
				if !el.Password.IsUnknown() && !el.PasswordWo.IsUnknown() && !el.Password.IsNull() && !el.PasswordWo.IsNull() {
					resp.Diagnostics.AddError(
						"Invalid Attribute Combination",
						fmt.Sprintf("Only one of `password` and `password_wo` can be set in `ipv6_neighbors` element %d.", i),
					)
				}
				if !el.PasswordVariable.IsUnknown() && !el.PasswordWo.IsUnknown() && !el.PasswordVariable.IsNull() && !el.PasswordWo.IsNull() {
					resp.Diagnostics.AddError(
						"Invalid Attribute Combination",
						fmt.Sprintf("`password_variable` and `password_wo` cannot both be set in `ipv6_neighbors` element %d. `password_variable` defers the value to a device variable, so the write-only value would never be sent.", i),
					)
				}
				if !el.Password.IsUnknown() && !el.PasswordVariable.IsUnknown() && !el.Password.IsNull() && !el.PasswordVariable.IsNull() {
					resp.Diagnostics.AddWarning(
						"Conflicting Attribute Combination",
						fmt.Sprintf("Both `password` and `password_variable` are set in `ipv6_neighbors` element %d. `password_variable` takes precedence, so the value of `password` is not sent to the device - but it is still stored in Terraform state. Set only one of them.", i),
					)
				}
				if !el.PasswordWo.IsUnknown() && !el.PasswordWoVersion.IsUnknown() && !el.PasswordWo.IsNull() && el.PasswordWoVersion.IsNull() {
					resp.Diagnostics.AddError(
						"Missing Required Attribute",
						fmt.Sprintf("`password_wo_version` must be set when `password_wo` is used in `ipv6_neighbors` element %d. The write-only value is not stored in state, so Terraform can only detect a change to it through the version.", i),
					)
				}
				if !el.PasswordWoVersion.IsUnknown() && !el.PasswordWo.IsUnknown() && !el.PasswordWoVersion.IsNull() && el.PasswordWo.IsNull() {
					resp.Diagnostics.AddError(
						"Missing Required Attribute",
						fmt.Sprintf("`password_wo` must be set when `password_wo_version` is used in `ipv6_neighbors` element %d.", i),
					)
				}
			}
		}
	}
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin create
func (r *ServiceRoutingBGPProfileParcelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ServiceRoutingBGP

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Write-only values in list "ipv4_neighbors" are not stored in plan or state; read the
	// parent list from the configuration and copy them into the plan element by element.
	// The positional join is sound because the parent is an ordered List - write_only_tf
	// is rejected at generate time anywhere under a Set.
	{
		var cfgIpv4Neighbors []ServiceRoutingBGPIpv4Neighbors
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("ipv4_neighbors"), &cfgIpv4Neighbors)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.Ipv4Neighbors {
			if i < len(cfgIpv4Neighbors) {
				plan.Ipv4Neighbors[i].PasswordWo = cfgIpv4Neighbors[i].PasswordWo
			}
		}
	}

	// Write-only values in list "ipv6_neighbors" are not stored in plan or state; read the
	// parent list from the configuration and copy them into the plan element by element.
	// The positional join is sound because the parent is an ordered List - write_only_tf
	// is rejected at generate time anywhere under a Set.
	{
		var cfgIpv6Neighbors []ServiceRoutingBGPIpv6Neighbors
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("ipv6_neighbors"), &cfgIpv6Neighbors)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.Ipv6Neighbors {
			if i < len(cfgIpv6Neighbors) {
				plan.Ipv6Neighbors[i].PasswordWo = cfgIpv6Neighbors[i].PasswordWo
			}
		}
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Name.ValueString()))

	// Create object

	ver := version.Must(version.NewVersion(r.client.ManagerVersion))
	body := plan.toBody(ctx, ver)

	res, err := r.client.Post(plan.getPath(), body)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), got error: %s, %s", err, res.String()))
		return
	}

	plan.Id = types.StringValue(res.Get("parcelId").String())
	plan.Version = types.Int64Value(0)

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Name.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end create

// Section below is generated&owned by "gen/generator.go". //template:begin read
func (r *ServiceRoutingBGPProfileParcelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ServiceRoutingBGP

	// Read state
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", state.Name.String()))

	res, err := r.client.Get(state.getPath() + "/" + url.QueryEscape(state.Id.ValueString()))
	if res.Get("error.message").String() == "Invalid feature Id" {
		resp.State.RemoveResource(ctx)
		return
	} else if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
		return
	}

	// If every attribute is set to null we are dealing with an import operation and therefore reading all attributes
	imp, diags := helpers.IsFlagImporting(ctx, req)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	state.fromBody(ctx, res, imp)
	if state.Version.IsNull() {
		state.Version = types.Int64Value(0)
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", state.Name.ValueString()))

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end read

// Section below is generated&owned by "gen/generator.go". //template:begin update
func (r *ServiceRoutingBGPProfileParcelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ServiceRoutingBGP

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Write-only values in list "ipv4_neighbors" are not stored in plan or state; read the
	// parent list from the configuration and copy them into the plan element by element.
	// The positional join is sound because the parent is an ordered List - write_only_tf
	// is rejected at generate time anywhere under a Set.
	{
		var cfgIpv4Neighbors []ServiceRoutingBGPIpv4Neighbors
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("ipv4_neighbors"), &cfgIpv4Neighbors)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.Ipv4Neighbors {
			if i < len(cfgIpv4Neighbors) {
				plan.Ipv4Neighbors[i].PasswordWo = cfgIpv4Neighbors[i].PasswordWo
			}
		}
	}

	// Write-only values in list "ipv6_neighbors" are not stored in plan or state; read the
	// parent list from the configuration and copy them into the plan element by element.
	// The positional join is sound because the parent is an ordered List - write_only_tf
	// is rejected at generate time anywhere under a Set.
	{
		var cfgIpv6Neighbors []ServiceRoutingBGPIpv6Neighbors
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("ipv6_neighbors"), &cfgIpv6Neighbors)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.Ipv6Neighbors {
			if i < len(cfgIpv6Neighbors) {
				plan.Ipv6Neighbors[i].PasswordWo = cfgIpv6Neighbors[i].PasswordWo
			}
		}
	}
	// Read state
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Update", plan.Name.ValueString()))

	ver := version.Must(version.NewVersion(r.client.ManagerVersion))
	body := plan.toBody(ctx, ver)

	// Opting a secret into its write-only twin moves the same value from "x" to
	// "x_wo". Both spellings serialise to the same payload path, so the body built
	// from the plan equals the body built from state and there is nothing to send.
	// PUTting anyway would bump the parcel version, which in Network as Code bumps
	// the configuration group and redeploys every device attached to it - for a
	// payload the Manager already has.
	//
	// Only this migration case can produce equal bodies. Rotating the secret, or
	// changing any other attribute, yields a different body and still PUTs.
	if helpers.JSONEqual(body, state.toBody(ctx, ver)) {
		plan.Version = state.Version
		tflog.Debug(ctx, fmt.Sprintf("%s: Update is a no-op, skipping PUT to avoid a version bump", plan.Name.ValueString()))
		diags = resp.State.Set(ctx, &plan)
		resp.Diagnostics.Append(diags...)
		return
	}
	res, err := r.client.Put(plan.getPath()+"/"+url.QueryEscape(plan.Id.ValueString()), body)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (PUT), got error: %s, %s", err, res.String()))
		return
	}

	plan.Version = types.Int64Value(state.Version.ValueInt64() + 1)

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Name.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end update

// Section below is generated&owned by "gen/generator.go". //template:begin delete
func (r *ServiceRoutingBGPProfileParcelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ServiceRoutingBGP

	// Read state
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Delete", state.Name.ValueString()))

	res, err := r.client.Delete(state.getPath() + "/" + url.QueryEscape(state.Id.ValueString()))
	if err != nil && res.Get("error.message").String() != "Invalid Template Id" {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to delete object (DELETE), got error: %s, %s", err, res.String()))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Delete finished successfully", state.Name.ValueString()))

	resp.State.RemoveResource(ctx)
}

// End of section. //template:end delete

// Section below is generated&owned by "gen/generator.go". //template:begin import
func (r *ServiceRoutingBGPProfileParcelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	count := 1
	parts := strings.SplitN(req.ID, ",", (count + 1))

	pattern := "service_routing_bgp_feature_id" + ",feature_profile_id"
	if len(parts) != (count + 1) {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier", fmt.Sprintf("Expected import identifier with the format: %s. Got: %q", pattern, req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("feature_profile_id"), parts[1])...)

	helpers.SetFlagImporting(ctx, true, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end import
