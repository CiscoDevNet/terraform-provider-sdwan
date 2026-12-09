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
var _ resource.Resource = &SystemAAAProfileParcelResource{}
var _ resource.ResourceWithImportState = &SystemAAAProfileParcelResource{}

func NewSystemAAAProfileParcelResource() resource.Resource {
	return &SystemAAAProfileParcelResource{}
}

type SystemAAAProfileParcelResource struct {
	client      *sdwan.Client
	updateMutex *sync.Mutex
}

func (r *SystemAAAProfileParcelResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_system_aaa_feature"
}

func (r *SystemAAAProfileParcelResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource can manage a System AAA Feature.").AddMinimumVersionDescription("20.15.0").String,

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
			"authentication_group": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Authentication configurations parameters").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"authentication_group_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"accounting_group": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Accounting configurations parameters").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"accounting_group_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"server_auth_order": schema.ListAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("ServerGroups priority order").String,
				ElementType:         types.StringType,
				Required:            true,
			},
			"users": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Create local login account").String,
				Optional:            true,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the username").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 64),
								stringvalidator.RegexMatches(regexp.MustCompile(`^[^&<>! "]+$`), ""),
							},
						},
						"name_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"password": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the user password [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]").AddNote("Only one of `password`, `password_variable` and `password_wo` can be set.").AddNote("This attribute stores the secret in Terraform state. Prefer `password_wo` together with `password_wo_version`, which keeps it out of state.").String,
							Sensitive:           true,
							Optional:            true,
						},
						"password_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"password_wo": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the user password [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]").AddNote("Only one of `password`, `password_variable` and `password_wo` can be set.").String,
							Sensitive:           true,
							WriteOnly:           true,
							Optional:            true,
						},
						"password_wo_version": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Rotation trigger for `password_wo`. Increment this integer whenever the write-only value changes so that Terraform sends the new secret. The value is stored in state; the secret is not.").String,
							Optional:            true,
						},
						"privilege": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set Privilege Level for this user").AddStringEnumDescription("1", "15").AddDefaultValueDescription("15").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("1", "15"),
							},
						},
						"privilege_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"public_keys": schema.ListNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("List of RSA public-keys per user").String,
							Optional:            true,
							Validators: []validator.List{
								listvalidator.SizeAtMost(2),
							},
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"key_string": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set the RSA key string").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.LengthBetween(1, 1024),
											stringvalidator.RegexMatches(regexp.MustCompile(`^AAAA[0-9A-Za-z+/]+[=]{0,3}$`), ""),
										},
									},
									"key_string_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Optional:            true,
									},
									"key_type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Only RSA is supported").AddStringEnumDescription("ssh-rsa").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.OneOf("ssh-rsa"),
										},
									},
								},
							},
						},
					},
				},
			},
			"radius_groups": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Configure the Radius serverGroup").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"group_name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set Radius server Group Name").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 32),
							},
						},
						"vpn": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set VPN in which Radius server is located").AddIntegerRangeDescription(0, 65530).AddDefaultValueDescription("0").String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.AtMost(65530),
							},
						},
						"vpn_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"source_interface": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set interface to use to reach Radius server").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(3, 32),
								stringvalidator.RegexMatches(regexp.MustCompile(`(ATM|ATM-ACR|AppGigabitEthernet|AppNav-Compress|AppNav-UnCompress|Async|BD-VIF|BDI|CEM|CEM-ACR|Cellular|Dialer|Embedded-Service-Engine|Ethernet|Ethernet-Internal|FastEthernet|FiftyGigabitEthernet|FiveGigabitEthernet|FortyGigabitEthernet|FourHundredGigE|GMPLS|GigabitEthernet|Group-Async|HundredGigE|L2LISP|LISP|Loopback|MFR|Multilink|Port-channel|SM|Serial|Service-Engine|TenGigabitEthernet|Tunnel|TwentyFiveGigE|TwentyFiveGigabitEthernet|TwoGigabitEthernet|TwoHundredGigE|Vif|Virtual-PPP|Virtual-Template|VirtualPortGroup|Vlan|Wlan-GigabitEthernet|nat64|nat66|ntp|nve|ospfv3|overlay|pseudowire|ucse|vasileft|vasiright|vmi)([0-9]*(. ?[1-9][0-9]*)*|[0-9/]+|[0-9]+/[0-9]+/[0-9]+:[0-9]+|[0-9]+/[0-9]+/[0-9]+|[0-9]+/[0-9]+|[0-9]+)`), ""),
							},
						},
						"source_interface_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"servers": schema.ListNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Configure the Radius server").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"address": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set IP address of Radius server, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `address_variable` not being set").String,
										Optional:            true,
									},
									"address_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `address_variable` not being set").String,
										Optional:            true,
									},
									"auth_port": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set Authentication port to use to connect to Radius server").AddIntegerRangeDescription(1, 65534).AddDefaultValueDescription("1812").String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 65534),
										},
									},
									"auth_port_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Optional:            true,
									},
									"acct_port": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set Accounting port to use to connect to Radius server").AddIntegerRangeDescription(1, 65534).AddDefaultValueDescription("1813").String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 65534),
										},
									},
									"acct_port_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Optional:            true,
									},
									"timeout": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Configure how long to wait for replies from the Radius server").AddIntegerRangeDescription(1, 1000).AddDefaultValueDescription("5").String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 1000),
										},
									},
									"timeout_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Optional:            true,
									},
									"retransmit": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Configure how many times to contact this Radius server").AddIntegerRangeDescription(1, 100).AddDefaultValueDescription("3").String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 100),
										},
									},
									"retransmit_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Optional:            true,
									},
									"key": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set the Radius server shared key [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]").AddNote("Only one of `key`, `key_variable` and `key_wo` can be set.").AddNote("This attribute stores the secret in Terraform state. Prefer `key_wo` together with `key_wo_version`, which keeps it out of state.").String,
										Sensitive:           true,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.LengthAtLeast(1),
										},
									},
									"key_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Optional:            true,
									},
									"key_wo": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set the Radius server shared key [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]").AddNote("Only one of `key`, `key_variable` and `key_wo` can be set.").String,
										Sensitive:           true,
										WriteOnly:           true,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.LengthAtLeast(1),
										},
									},
									"key_wo_version": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Rotation trigger for `key_wo`. Increment this integer whenever the write-only value changes so that Terraform sends the new secret. The value is stored in state; the secret is not.").String,
										Optional:            true,
									},
									"secret_key": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set the Radius server shared type 7 encrypted key").AddNote("Only one of `secret_key`, `secret_key_variable` and `secret_key_wo` can be set.").AddNote("This attribute stores the secret in Terraform state. Prefer `secret_key_wo` together with `secret_key_wo_version`, which keeps it out of state.").String,
										Sensitive:           true,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.LengthBetween(1, 150),
										},
									},
									"secret_key_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Optional:            true,
									},
									"secret_key_wo": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set the Radius server shared type 7 encrypted key").AddNote("Only one of `secret_key`, `secret_key_variable` and `secret_key_wo` can be set.").String,
										Sensitive:           true,
										WriteOnly:           true,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.LengthBetween(1, 150),
										},
									},
									"secret_key_wo_version": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Rotation trigger for `secret_key_wo`. Increment this integer whenever the write-only value changes so that Terraform sends the new secret. The value is stored in state; the secret is not.").String,
										Optional:            true,
									},
									"key_enum": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of encyption. To be used for type 6").AddStringEnumDescription("6", "7").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.OneOf("6", "7"),
										},
									},
									"key_type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("key type").AddStringEnumDescription("key", "pac").AddDefaultValueDescription("key").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.OneOf("key", "pac"),
										},
									},
									"key_type_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Optional:            true,
									},
								},
							},
						},
					},
				},
			},
			"trustsec_cts_auth_list": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("CTS Authorization List, Attribute conditional on SD-WAN Manager version `20.18.1` or higher").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
				},
			},
			"trustsec_cts_auth_list_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on SD-WAN Manager version `20.18.1` or higher").String,
				Optional:            true,
			},
			"trustsec_radius_group": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("RADIUS group, Attribute conditional on SD-WAN Manager version `20.18.1` or higher").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 32),
				},
			},
			"tacacs_groups": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Configure the TACACS serverGroup").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"group_name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set TACACS server Group Name").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 32),
							},
						},
						"vpn": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set VPN in which TACACS server is located").AddIntegerRangeDescription(0, 65530).AddDefaultValueDescription("0").String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.AtMost(65530),
							},
						},
						"vpn_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"source_interface": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set interface to use to reach TACACS server").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(3, 32),
								stringvalidator.RegexMatches(regexp.MustCompile(`(ATM|ATM-ACR|AppGigabitEthernet|AppNav-Compress|AppNav-UnCompress|Async|BD-VIF|BDI|CEM|CEM-ACR|Cellular|Dialer|Embedded-Service-Engine|Ethernet|Ethernet-Internal|FastEthernet|FiftyGigabitEthernet|FiveGigabitEthernet|FortyGigabitEthernet|FourHundredGigE|GMPLS|GigabitEthernet|Group-Async|HundredGigE|L2LISP|LISP|Loopback|MFR|Multilink|Port-channel|SM|Serial|Service-Engine|TenGigabitEthernet|Tunnel|TwentyFiveGigE|TwentyFiveGigabitEthernet|TwoGigabitEthernet|TwoHundredGigE|Vif|Virtual-PPP|Virtual-Template|VirtualPortGroup|Vlan|Wlan-GigabitEthernet|nat64|nat66|ntp|nve|ospfv3|overlay|pseudowire|ucse|vasileft|vasiright|vmi)([0-9]*(. ?[1-9][0-9]*)*|[0-9/]+|[0-9]+/[0-9]+/[0-9]+:[0-9]+|[0-9]+/[0-9]+/[0-9]+|[0-9]+/[0-9]+|[0-9]+)`), ""),
							},
						},
						"source_interface_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"servers": schema.ListNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Configure the TACACS server").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"address": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set IP address of TACACS server, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `address_variable` not being set").String,
										Optional:            true,
									},
									"address_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on SD-WAN Manager version `20.18.5` or higher or `address_variable` not being set").String,
										Optional:            true,
									},
									"port": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("TACACS Port").AddIntegerRangeDescription(1, 65535).AddDefaultValueDescription("49").String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 65535),
										},
									},
									"port_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Optional:            true,
									},
									"timeout": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Configure how long to wait for replies from the TACACS server").AddIntegerRangeDescription(1, 1000).AddDefaultValueDescription("5").String,
										Optional:            true,
										Validators: []validator.Int64{
											int64validator.Between(1, 1000),
										},
									},
									"timeout_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Optional:            true,
									},
									"key": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set the TACACS server shared key [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]").AddNote("Only one of `key`, `key_variable` and `key_wo` can be set.").AddNote("This attribute stores the secret in Terraform state. Prefer `key_wo` together with `key_wo_version`, which keeps it out of state.").String,
										Sensitive:           true,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.LengthAtLeast(1),
										},
									},
									"key_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Optional:            true,
									},
									"key_wo": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set the TACACS server shared key [Note: Catalyst SD-WAN Manager will encrypt this field before saving. Cleartext strings will not be returned back to the user in GET responses for sensitive fields.]").AddNote("Only one of `key`, `key_variable` and `key_wo` can be set.").String,
										Sensitive:           true,
										WriteOnly:           true,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.LengthAtLeast(1),
										},
									},
									"key_wo_version": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Rotation trigger for `key_wo`. Increment this integer whenever the write-only value changes so that Terraform sends the new secret. The value is stored in state; the secret is not.").String,
										Optional:            true,
									},
									"secret_key": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set the TACACS server shared type 7 encrypted key").AddNote("Only one of `secret_key`, `secret_key_variable` and `secret_key_wo` can be set.").AddNote("This attribute stores the secret in Terraform state. Prefer `secret_key_wo` together with `secret_key_wo_version`, which keeps it out of state.").String,
										Sensitive:           true,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.LengthBetween(1, 150),
										},
									},
									"secret_key_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
										Optional:            true,
									},
									"secret_key_wo": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Set the TACACS server shared type 7 encrypted key").AddNote("Only one of `secret_key`, `secret_key_variable` and `secret_key_wo` can be set.").String,
										Sensitive:           true,
										WriteOnly:           true,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.LengthBetween(1, 150),
										},
									},
									"secret_key_wo_version": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Rotation trigger for `secret_key_wo`. Increment this integer whenever the write-only value changes so that Terraform sends the new secret. The value is stored in state; the secret is not.").String,
										Optional:            true,
									},
									"key_enum": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of encyption. To be used for type 6").AddStringEnumDescription("6", "7").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.OneOf("6", "7"),
										},
									},
								},
							},
						},
					},
				},
			},
			"accounting_rules": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Configure the accounting rules").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"rule_id": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Configure Accounting Rule ID").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthAtMost(32),
							},
						},
						"method": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Configure Accounting Method").AddStringEnumDescription("commands", "exec", "network", "system").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("commands", "exec", "network", "system"),
							},
						},
						"level": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Privilege level when method is commands").AddStringEnumDescription("1", "15").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("1", "15"),
							},
						},
						"start_stop": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Record start and stop without waiting").AddDefaultValueDescription("true").String,
							Optional:            true,
						},
						"start_stop_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"group": schema.ListAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Use Server-group").String,
							ElementType:         types.StringType,
							Optional:            true,
						},
					},
				},
			},
			"authorization_console": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("For enabling console authorization").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"authorization_console_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"authorization_config_commands": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("For configuration mode commands.").AddDefaultValueDescription("false").String,
				Optional:            true,
			},
			"authorization_config_commands_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
				Optional:            true,
			},
			"authorization_rules": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Configure the Authorization Rules").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"rule_id": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Configure Authorization Rule ID").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthAtMost(32),
							},
						},
						"method": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Method").AddStringEnumDescription("commands").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("commands"),
							},
						},
						"level": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Privilege level when method is commands").AddStringEnumDescription("1", "15").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("1", "15"),
							},
						},
						"group": schema.ListAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Use Server-group").String,
							ElementType:         types.StringType,
							Optional:            true,
						},
						"if_authenticated": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Succeed if user has authenticated").AddDefaultValueDescription("false").String,
							Optional:            true,
						},
					},
				},
			},
		},
	}
}

func (r *SystemAAAProfileParcelResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*SdwanProviderData).Client
	r.updateMutex = req.ProviderData.(*SdwanProviderData).UpdateMutex
}

var _ resource.ResourceWithValidateConfig = &SystemAAAProfileParcelResource{}

// ValidateConfig enforces the rules between a secret attribute, its "_variable"
// sibling and its write-only twin.
//
// All diagnostics here are resource-scoped (AddError/AddWarning, never
// AddAttributeError) and the schema deliberately carries no
// ConflictsWith/ExactlyOneOf/AlsoRequires validators. Terraform renders an
// attribute-scoped diagnostic together with the offending raw configuration line,
// which would print the secret into plan output and CI logs. Sensitive: true does
// not suppress that.
func (r *SystemAAAProfileParcelResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {

	{
		// Secrets nested in "users" are validated per element. A list that cannot be
		// read as a whole - because it is still unknown at validate time - is skipped rather
		// than reported, since there is nothing to check yet.
		var cfgUsers []SystemAAAUsers
		if diags := req.Config.GetAttribute(ctx, path.Root("users"), &cfgUsers); !diags.HasError() {
			for i := range cfgUsers {
				el := cfgUsers[i]

				// An unknown value is one that is not resolved yet at validate time, for example an
				// ephemeral resource attribute or a random_password reference. Treat it as "not
				// decided" rather than "set", otherwise every such configuration trips a false error.
				if !el.Password.IsUnknown() && !el.PasswordWo.IsUnknown() && !el.Password.IsNull() && !el.PasswordWo.IsNull() {
					resp.Diagnostics.AddError(
						"Invalid Attribute Combination",
						fmt.Sprintf("Only one of `password` and `password_wo` can be set in `users` element %d.", i),
					)
				}
				if !el.PasswordVariable.IsUnknown() && !el.PasswordWo.IsUnknown() && !el.PasswordVariable.IsNull() && !el.PasswordWo.IsNull() {
					resp.Diagnostics.AddError(
						"Invalid Attribute Combination",
						fmt.Sprintf("`password_variable` and `password_wo` cannot both be set in `users` element %d. `password_variable` defers the value to a device variable, so the write-only value would never be sent.", i),
					)
				}
				if !el.Password.IsUnknown() && !el.PasswordVariable.IsUnknown() && !el.Password.IsNull() && !el.PasswordVariable.IsNull() {
					resp.Diagnostics.AddWarning(
						"Conflicting Attribute Combination",
						fmt.Sprintf("Both `password` and `password_variable` are set in `users` element %d. `password_variable` takes precedence, so the value of `password` is not sent to the device - but it is still stored in Terraform state. Set only one of them.", i),
					)
				}
				if !el.PasswordWo.IsUnknown() && !el.PasswordWoVersion.IsUnknown() && !el.PasswordWo.IsNull() && el.PasswordWoVersion.IsNull() {
					resp.Diagnostics.AddError(
						"Missing Required Attribute",
						fmt.Sprintf("`password_wo_version` must be set when `password_wo` is used in `users` element %d. The write-only value is not stored in state, so Terraform can only detect a change to it through the version.", i),
					)
				}
				if !el.PasswordWoVersion.IsUnknown() && !el.PasswordWo.IsUnknown() && !el.PasswordWoVersion.IsNull() && el.PasswordWo.IsNull() {
					resp.Diagnostics.AddError(
						"Missing Required Attribute",
						fmt.Sprintf("`password_wo` must be set when `password_wo_version` is used in `users` element %d.", i),
					)
				}
			}
		}
	}

	{
		// Secrets nested two list levels under "radius_groups" are validated per element pair.
		// A list that cannot be read as a whole - because it is still unknown at validate
		// time - is skipped rather than reported, since there is nothing to check yet.
		var cfgRadiusGroups []SystemAAARadiusGroups
		if diags := req.Config.GetAttribute(ctx, path.Root("radius_groups"), &cfgRadiusGroups); !diags.HasError() {
			for i := range cfgRadiusGroups {
				for j := range cfgRadiusGroups[i].Servers {
					el := cfgRadiusGroups[i].Servers[j]

					// An unknown value is one that is not resolved yet at validate time, for example an
					// ephemeral resource attribute or a random_password reference. Treat it as "not
					// decided" rather than "set", otherwise every such configuration trips a false error.
					if !el.Key.IsUnknown() && !el.KeyWo.IsUnknown() && !el.Key.IsNull() && !el.KeyWo.IsNull() {
						resp.Diagnostics.AddError(
							"Invalid Attribute Combination",
							fmt.Sprintf("Only one of `key` and `key_wo` can be set in `radius_groups` element %d, `servers` element %d.", i, j),
						)
					}
					if !el.KeyVariable.IsUnknown() && !el.KeyWo.IsUnknown() && !el.KeyVariable.IsNull() && !el.KeyWo.IsNull() {
						resp.Diagnostics.AddError(
							"Invalid Attribute Combination",
							fmt.Sprintf("`key_variable` and `key_wo` cannot both be set in `radius_groups` element %d, `servers` element %d. `key_variable` defers the value to a device variable, so the write-only value would never be sent.", i, j),
						)
					}
					if !el.Key.IsUnknown() && !el.KeyVariable.IsUnknown() && !el.Key.IsNull() && !el.KeyVariable.IsNull() {
						resp.Diagnostics.AddWarning(
							"Conflicting Attribute Combination",
							fmt.Sprintf("Both `key` and `key_variable` are set in `radius_groups` element %d, `servers` element %d. `key_variable` takes precedence, so the value of `key` is not sent to the device - but it is still stored in Terraform state. Set only one of them.", i, j),
						)
					}
					if !el.KeyWo.IsUnknown() && !el.KeyWoVersion.IsUnknown() && !el.KeyWo.IsNull() && el.KeyWoVersion.IsNull() {
						resp.Diagnostics.AddError(
							"Missing Required Attribute",
							fmt.Sprintf("`key_wo_version` must be set when `key_wo` is used in `radius_groups` element %d, `servers` element %d. The write-only value is not stored in state, so Terraform can only detect a change to it through the version.", i, j),
						)
					}
					if !el.KeyWoVersion.IsUnknown() && !el.KeyWo.IsUnknown() && !el.KeyWoVersion.IsNull() && el.KeyWo.IsNull() {
						resp.Diagnostics.AddError(
							"Missing Required Attribute",
							fmt.Sprintf("`key_wo` must be set when `key_wo_version` is used in `radius_groups` element %d, `servers` element %d.", i, j),
						)
					}

					// An unknown value is one that is not resolved yet at validate time, for example an
					// ephemeral resource attribute or a random_password reference. Treat it as "not
					// decided" rather than "set", otherwise every such configuration trips a false error.
					if !el.SecretKey.IsUnknown() && !el.SecretKeyWo.IsUnknown() && !el.SecretKey.IsNull() && !el.SecretKeyWo.IsNull() {
						resp.Diagnostics.AddError(
							"Invalid Attribute Combination",
							fmt.Sprintf("Only one of `secret_key` and `secret_key_wo` can be set in `radius_groups` element %d, `servers` element %d.", i, j),
						)
					}
					if !el.SecretKeyVariable.IsUnknown() && !el.SecretKeyWo.IsUnknown() && !el.SecretKeyVariable.IsNull() && !el.SecretKeyWo.IsNull() {
						resp.Diagnostics.AddError(
							"Invalid Attribute Combination",
							fmt.Sprintf("`secret_key_variable` and `secret_key_wo` cannot both be set in `radius_groups` element %d, `servers` element %d. `secret_key_variable` defers the value to a device variable, so the write-only value would never be sent.", i, j),
						)
					}
					if !el.SecretKey.IsUnknown() && !el.SecretKeyVariable.IsUnknown() && !el.SecretKey.IsNull() && !el.SecretKeyVariable.IsNull() {
						resp.Diagnostics.AddWarning(
							"Conflicting Attribute Combination",
							fmt.Sprintf("Both `secret_key` and `secret_key_variable` are set in `radius_groups` element %d, `servers` element %d. `secret_key_variable` takes precedence, so the value of `secret_key` is not sent to the device - but it is still stored in Terraform state. Set only one of them.", i, j),
						)
					}
					if !el.SecretKeyWo.IsUnknown() && !el.SecretKeyWoVersion.IsUnknown() && !el.SecretKeyWo.IsNull() && el.SecretKeyWoVersion.IsNull() {
						resp.Diagnostics.AddError(
							"Missing Required Attribute",
							fmt.Sprintf("`secret_key_wo_version` must be set when `secret_key_wo` is used in `radius_groups` element %d, `servers` element %d. The write-only value is not stored in state, so Terraform can only detect a change to it through the version.", i, j),
						)
					}
					if !el.SecretKeyWoVersion.IsUnknown() && !el.SecretKeyWo.IsUnknown() && !el.SecretKeyWoVersion.IsNull() && el.SecretKeyWo.IsNull() {
						resp.Diagnostics.AddError(
							"Missing Required Attribute",
							fmt.Sprintf("`secret_key_wo` must be set when `secret_key_wo_version` is used in `radius_groups` element %d, `servers` element %d.", i, j),
						)
					}
				}
			}
		}
	}

	{
		// Secrets nested two list levels under "tacacs_groups" are validated per element pair.
		// A list that cannot be read as a whole - because it is still unknown at validate
		// time - is skipped rather than reported, since there is nothing to check yet.
		var cfgTacacsGroups []SystemAAATacacsGroups
		if diags := req.Config.GetAttribute(ctx, path.Root("tacacs_groups"), &cfgTacacsGroups); !diags.HasError() {
			for i := range cfgTacacsGroups {
				for j := range cfgTacacsGroups[i].Servers {
					el := cfgTacacsGroups[i].Servers[j]

					// An unknown value is one that is not resolved yet at validate time, for example an
					// ephemeral resource attribute or a random_password reference. Treat it as "not
					// decided" rather than "set", otherwise every such configuration trips a false error.
					if !el.Key.IsUnknown() && !el.KeyWo.IsUnknown() && !el.Key.IsNull() && !el.KeyWo.IsNull() {
						resp.Diagnostics.AddError(
							"Invalid Attribute Combination",
							fmt.Sprintf("Only one of `key` and `key_wo` can be set in `tacacs_groups` element %d, `servers` element %d.", i, j),
						)
					}
					if !el.KeyVariable.IsUnknown() && !el.KeyWo.IsUnknown() && !el.KeyVariable.IsNull() && !el.KeyWo.IsNull() {
						resp.Diagnostics.AddError(
							"Invalid Attribute Combination",
							fmt.Sprintf("`key_variable` and `key_wo` cannot both be set in `tacacs_groups` element %d, `servers` element %d. `key_variable` defers the value to a device variable, so the write-only value would never be sent.", i, j),
						)
					}
					if !el.Key.IsUnknown() && !el.KeyVariable.IsUnknown() && !el.Key.IsNull() && !el.KeyVariable.IsNull() {
						resp.Diagnostics.AddWarning(
							"Conflicting Attribute Combination",
							fmt.Sprintf("Both `key` and `key_variable` are set in `tacacs_groups` element %d, `servers` element %d. `key_variable` takes precedence, so the value of `key` is not sent to the device - but it is still stored in Terraform state. Set only one of them.", i, j),
						)
					}
					if !el.KeyWo.IsUnknown() && !el.KeyWoVersion.IsUnknown() && !el.KeyWo.IsNull() && el.KeyWoVersion.IsNull() {
						resp.Diagnostics.AddError(
							"Missing Required Attribute",
							fmt.Sprintf("`key_wo_version` must be set when `key_wo` is used in `tacacs_groups` element %d, `servers` element %d. The write-only value is not stored in state, so Terraform can only detect a change to it through the version.", i, j),
						)
					}
					if !el.KeyWoVersion.IsUnknown() && !el.KeyWo.IsUnknown() && !el.KeyWoVersion.IsNull() && el.KeyWo.IsNull() {
						resp.Diagnostics.AddError(
							"Missing Required Attribute",
							fmt.Sprintf("`key_wo` must be set when `key_wo_version` is used in `tacacs_groups` element %d, `servers` element %d.", i, j),
						)
					}

					// An unknown value is one that is not resolved yet at validate time, for example an
					// ephemeral resource attribute or a random_password reference. Treat it as "not
					// decided" rather than "set", otherwise every such configuration trips a false error.
					if !el.SecretKey.IsUnknown() && !el.SecretKeyWo.IsUnknown() && !el.SecretKey.IsNull() && !el.SecretKeyWo.IsNull() {
						resp.Diagnostics.AddError(
							"Invalid Attribute Combination",
							fmt.Sprintf("Only one of `secret_key` and `secret_key_wo` can be set in `tacacs_groups` element %d, `servers` element %d.", i, j),
						)
					}
					if !el.SecretKeyVariable.IsUnknown() && !el.SecretKeyWo.IsUnknown() && !el.SecretKeyVariable.IsNull() && !el.SecretKeyWo.IsNull() {
						resp.Diagnostics.AddError(
							"Invalid Attribute Combination",
							fmt.Sprintf("`secret_key_variable` and `secret_key_wo` cannot both be set in `tacacs_groups` element %d, `servers` element %d. `secret_key_variable` defers the value to a device variable, so the write-only value would never be sent.", i, j),
						)
					}
					if !el.SecretKey.IsUnknown() && !el.SecretKeyVariable.IsUnknown() && !el.SecretKey.IsNull() && !el.SecretKeyVariable.IsNull() {
						resp.Diagnostics.AddWarning(
							"Conflicting Attribute Combination",
							fmt.Sprintf("Both `secret_key` and `secret_key_variable` are set in `tacacs_groups` element %d, `servers` element %d. `secret_key_variable` takes precedence, so the value of `secret_key` is not sent to the device - but it is still stored in Terraform state. Set only one of them.", i, j),
						)
					}
					if !el.SecretKeyWo.IsUnknown() && !el.SecretKeyWoVersion.IsUnknown() && !el.SecretKeyWo.IsNull() && el.SecretKeyWoVersion.IsNull() {
						resp.Diagnostics.AddError(
							"Missing Required Attribute",
							fmt.Sprintf("`secret_key_wo_version` must be set when `secret_key_wo` is used in `tacacs_groups` element %d, `servers` element %d. The write-only value is not stored in state, so Terraform can only detect a change to it through the version.", i, j),
						)
					}
					if !el.SecretKeyWoVersion.IsUnknown() && !el.SecretKeyWo.IsUnknown() && !el.SecretKeyWoVersion.IsNull() && el.SecretKeyWo.IsNull() {
						resp.Diagnostics.AddError(
							"Missing Required Attribute",
							fmt.Sprintf("`secret_key_wo` must be set when `secret_key_wo_version` is used in `tacacs_groups` element %d, `servers` element %d.", i, j),
						)
					}
				}
			}
		}
	}
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin create
func (r *SystemAAAProfileParcelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SystemAAA

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Write-only values in list "users" are not stored in plan or state; read the
	// parent list from the configuration and copy them into the plan element by element.
	// The positional join is sound because the parent is an ordered List - write_only_tf
	// is rejected at generate time anywhere under a Set.
	{
		var cfgUsers []SystemAAAUsers
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("users"), &cfgUsers)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.Users {
			if i < len(cfgUsers) {
				plan.Users[i].PasswordWo = cfgUsers[i].PasswordWo
			}
		}
	}

	// Write-only values nested two list levels under "radius_groups" are not stored in plan
	// or state; read the list from the configuration and copy them in element by element.
	// Both joins are positional, which is sound only for ordered Lists - write_only_tf is
	// rejected at generate time anywhere under a Set.
	{
		var cfgRadiusGroups []SystemAAARadiusGroups
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("radius_groups"), &cfgRadiusGroups)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.RadiusGroups {
			if i < len(cfgRadiusGroups) {
				for j := range plan.RadiusGroups[i].Servers {
					if j < len(cfgRadiusGroups[i].Servers) {
						plan.RadiusGroups[i].Servers[j].KeyWo = cfgRadiusGroups[i].Servers[j].KeyWo
						plan.RadiusGroups[i].Servers[j].SecretKeyWo = cfgRadiusGroups[i].Servers[j].SecretKeyWo
					}
				}
			}
		}
	}

	// Write-only values nested two list levels under "tacacs_groups" are not stored in plan
	// or state; read the list from the configuration and copy them in element by element.
	// Both joins are positional, which is sound only for ordered Lists - write_only_tf is
	// rejected at generate time anywhere under a Set.
	{
		var cfgTacacsGroups []SystemAAATacacsGroups
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("tacacs_groups"), &cfgTacacsGroups)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.TacacsGroups {
			if i < len(cfgTacacsGroups) {
				for j := range plan.TacacsGroups[i].Servers {
					if j < len(cfgTacacsGroups[i].Servers) {
						plan.TacacsGroups[i].Servers[j].KeyWo = cfgTacacsGroups[i].Servers[j].KeyWo
						plan.TacacsGroups[i].Servers[j].SecretKeyWo = cfgTacacsGroups[i].Servers[j].SecretKeyWo
					}
				}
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
func (r *SystemAAAProfileParcelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SystemAAA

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
func (r *SystemAAAProfileParcelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state SystemAAA

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Write-only values in list "users" are not stored in plan or state; read the
	// parent list from the configuration and copy them into the plan element by element.
	// The positional join is sound because the parent is an ordered List - write_only_tf
	// is rejected at generate time anywhere under a Set.
	{
		var cfgUsers []SystemAAAUsers
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("users"), &cfgUsers)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.Users {
			if i < len(cfgUsers) {
				plan.Users[i].PasswordWo = cfgUsers[i].PasswordWo
			}
		}
	}

	// Write-only values nested two list levels under "radius_groups" are not stored in plan
	// or state; read the list from the configuration and copy them in element by element.
	// Both joins are positional, which is sound only for ordered Lists - write_only_tf is
	// rejected at generate time anywhere under a Set.
	{
		var cfgRadiusGroups []SystemAAARadiusGroups
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("radius_groups"), &cfgRadiusGroups)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.RadiusGroups {
			if i < len(cfgRadiusGroups) {
				for j := range plan.RadiusGroups[i].Servers {
					if j < len(cfgRadiusGroups[i].Servers) {
						plan.RadiusGroups[i].Servers[j].KeyWo = cfgRadiusGroups[i].Servers[j].KeyWo
						plan.RadiusGroups[i].Servers[j].SecretKeyWo = cfgRadiusGroups[i].Servers[j].SecretKeyWo
					}
				}
			}
		}
	}

	// Write-only values nested two list levels under "tacacs_groups" are not stored in plan
	// or state; read the list from the configuration and copy them in element by element.
	// Both joins are positional, which is sound only for ordered Lists - write_only_tf is
	// rejected at generate time anywhere under a Set.
	{
		var cfgTacacsGroups []SystemAAATacacsGroups
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("tacacs_groups"), &cfgTacacsGroups)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.TacacsGroups {
			if i < len(cfgTacacsGroups) {
				for j := range plan.TacacsGroups[i].Servers {
					if j < len(cfgTacacsGroups[i].Servers) {
						plan.TacacsGroups[i].Servers[j].KeyWo = cfgTacacsGroups[i].Servers[j].KeyWo
						plan.TacacsGroups[i].Servers[j].SecretKeyWo = cfgTacacsGroups[i].Servers[j].SecretKeyWo
					}
				}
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
func (r *SystemAAAProfileParcelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SystemAAA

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
func (r *SystemAAAProfileParcelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	count := 1
	parts := strings.SplitN(req.ID, ",", (count + 1))

	pattern := "system_aaa_feature_id" + ",feature_profile_id"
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
