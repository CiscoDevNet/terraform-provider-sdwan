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
	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types
type OtherThousandEyes struct {
	Id                 types.String                          `tfsdk:"id"`
	Version            types.Int64                           `tfsdk:"version"`
	Name               types.String                          `tfsdk:"name"`
	Description        types.String                          `tfsdk:"description"`
	FeatureProfileId   types.String                          `tfsdk:"feature_profile_id"`
	VirtualApplication []OtherThousandEyesVirtualApplication `tfsdk:"virtual_application"`
}

type OtherThousandEyesVirtualApplication struct {
	AccountGroupToken             types.String `tfsdk:"account_group_token"`
	AccountGroupTokenVariable     types.String `tfsdk:"account_group_token_variable"`
	AccountGroupTokenWo           types.String `tfsdk:"account_group_token_wo"`
	AccountGroupTokenWoVersion    types.Int64  `tfsdk:"account_group_token_wo_version"`
	Vpn                           types.Int64  `tfsdk:"vpn"`
	VpnVariable                   types.String `tfsdk:"vpn_variable"`
	ManagementIp                  types.String `tfsdk:"management_ip"`
	ManagementIpVariable          types.String `tfsdk:"management_ip_variable"`
	ManagementSubnetMask          types.String `tfsdk:"management_subnet_mask"`
	ManagementSubnetMaskVariable  types.String `tfsdk:"management_subnet_mask_variable"`
	AgentDefaultGateway           types.String `tfsdk:"agent_default_gateway"`
	AgentDefaultGatewayVariable   types.String `tfsdk:"agent_default_gateway_variable"`
	NameServerIp                  types.String `tfsdk:"name_server_ip"`
	NameServerIpVariable          types.String `tfsdk:"name_server_ip_variable"`
	SecondaryNameServerIp         types.String `tfsdk:"secondary_name_server_ip"`
	SecondaryNameServerIpVariable types.String `tfsdk:"secondary_name_server_ip_variable"`
	Hostname                      types.String `tfsdk:"hostname"`
	HostnameVariable              types.String `tfsdk:"hostname_variable"`
	ProxyType                     types.String `tfsdk:"proxy_type"`
	ProxyHost                     types.String `tfsdk:"proxy_host"`
	ProxyHostVariable             types.String `tfsdk:"proxy_host_variable"`
	ProxyPort                     types.Int64  `tfsdk:"proxy_port"`
	ProxyPortVariable             types.String `tfsdk:"proxy_port_variable"`
	PacUrl                        types.String `tfsdk:"pac_url"`
	PacUrlVariable                types.String `tfsdk:"pac_url_variable"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getModel
func (data OtherThousandEyes) getModel() string {
	return "other_thousandeyes"
}

// End of section. //template:end getModel

// Section below is generated&owned by "gen/generator.go". //template:begin getPath
func (data OtherThousandEyes) getPath() string {
	return fmt.Sprintf("/v1/feature-profile/sdwan/other/%v/thousandeyes", url.QueryEscape(data.FeatureProfileId.ValueString()))
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody
func (data OtherThousandEyes) toBody(ctx context.Context, ver *version.Version) string {
	body := ""
	body, _ = sjson.Set(body, "name", data.Name.ValueString())
	body, _ = sjson.Set(body, "description", data.Description.ValueString())
	path := "data."
	if true {

		for _, item := range data.VirtualApplication {
			itemBody := ""

			if !item.AccountGroupTokenVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "token.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "token.value", item.AccountGroupTokenVariable.ValueString())
				}
			} else if !item.AccountGroupToken.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "token.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "token.value", item.AccountGroupToken.ValueString())
				}
			}
			if !item.AccountGroupTokenWo.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "token.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "token.value", item.AccountGroupTokenWo.ValueString())
				}
			}

			if !item.VpnVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "vpn.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "vpn.value", item.VpnVariable.ValueString())
				}
			} else if !item.Vpn.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "vpn.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "vpn.value", item.Vpn.ValueInt64())
				}
			}

			if !item.ManagementIpVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "teMgmtIp.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "teMgmtIp.value", item.ManagementIpVariable.ValueString())
				}
			} else if !item.ManagementIp.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "teMgmtIp.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "teMgmtIp.value", item.ManagementIp.ValueString())
				}
			}

			if !item.ManagementSubnetMaskVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "teMgmtSubnetMask.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "teMgmtSubnetMask.value", item.ManagementSubnetMaskVariable.ValueString())
				}
			} else if !item.ManagementSubnetMask.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "teMgmtSubnetMask.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "teMgmtSubnetMask.value", item.ManagementSubnetMask.ValueString())
				}
			}

			if !item.AgentDefaultGatewayVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "teVpgIp.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "teVpgIp.value", item.AgentDefaultGatewayVariable.ValueString())
				}
			} else if !item.AgentDefaultGateway.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "teVpgIp.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "teVpgIp.value", item.AgentDefaultGateway.ValueString())
				}
			}

			if !item.NameServerIpVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "nameServer.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "nameServer.value", item.NameServerIpVariable.ValueString())
				}
			} else if item.NameServerIp.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "nameServer.optionType", "default")

				}
			} else {
				if true {
					itemBody, _ = sjson.Set(itemBody, "nameServer.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "nameServer.value", item.NameServerIp.ValueString())
				}
			}

			if !item.SecondaryNameServerIpVariable.IsNull() {
				if true && ver.GreaterThanOrEqual(version.Must(version.NewVersion("20.18.5"))) {
					itemBody, _ = sjson.Set(itemBody, "nameServer1.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "nameServer1.value", item.SecondaryNameServerIpVariable.ValueString())
				}
			} else if item.SecondaryNameServerIp.IsNull() {
				if true && ver.GreaterThanOrEqual(version.Must(version.NewVersion("20.18.5"))) {
					itemBody, _ = sjson.Set(itemBody, "nameServer1.optionType", "default")

				}
			} else {
				if true && ver.GreaterThanOrEqual(version.Must(version.NewVersion("20.18.5"))) {
					itemBody, _ = sjson.Set(itemBody, "nameServer1.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "nameServer1.value", item.SecondaryNameServerIp.ValueString())
				}
			}

			if !item.HostnameVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "hostname.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "hostname.value", item.HostnameVariable.ValueString())
				}
			} else if item.Hostname.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "hostname.optionType", "default")

				}
			} else {
				if true {
					itemBody, _ = sjson.Set(itemBody, "hostname.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "hostname.value", item.Hostname.ValueString())
				}
			}
			if !item.ProxyType.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.proxyType.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.proxyType.value", item.ProxyType.ValueString())
				}
			}

			if !item.ProxyHostVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.proxyHost.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.proxyHost.value", item.ProxyHostVariable.ValueString())
				}
			} else if !item.ProxyHost.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.proxyHost.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.proxyHost.value", item.ProxyHost.ValueString())
				}
			}

			if !item.ProxyPortVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.proxyPort.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.proxyPort.value", item.ProxyPortVariable.ValueString())
				}
			} else if !item.ProxyPort.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.proxyPort.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.proxyPort.value", item.ProxyPort.ValueInt64())
				}
			}

			if !item.PacUrlVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.pacUrl.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.pacUrl.value", item.PacUrlVariable.ValueString())
				}
			} else if !item.PacUrl.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.pacUrl.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "proxyConfig.pacUrl.value", item.PacUrl.ValueString())
				}
			}
			body, _ = sjson.SetRaw(body, path+"virtualApplication.-1", itemBody)
		}
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody
func (data *OtherThousandEyes) fromBody(ctx context.Context, res gjson.Result, fullRead bool) {
	data.Name = types.StringValue(res.Get("payload.name").String())
	if value := res.Get("payload.description"); value.Exists() && value.String() != "" {
		data.Description = types.StringValue(value.String())
	} else {
		data.Description = types.StringNull()
	}
	path := "payload.data."
	oldVirtualApplication := data.VirtualApplication
	if value := res.Get(path + "virtualApplication"); value.Exists() && len(value.Array()) > 0 {
		data.VirtualApplication = make([]OtherThousandEyesVirtualApplication, 0)
		value.ForEach(func(k, v gjson.Result) bool {
			item := OtherThousandEyesVirtualApplication{}
			item.AccountGroupToken = types.StringNull()
			item.AccountGroupTokenVariable = types.StringNull()
			if t := v.Get("token.optionType"); t.Exists() {
				va := v.Get("token.value")
				if t.String() == "variable" {
					item.AccountGroupTokenVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					// Masked secrets returned by the Manager must never be written into state.
					if fullRead || !helpers.IsEncryptedValue(va.String()) {
						item.AccountGroupToken = types.StringValue(va.String())
					}
				}
			}
			item.Vpn = types.Int64Null()
			item.VpnVariable = types.StringNull()
			if t := v.Get("vpn.optionType"); t.Exists() {
				va := v.Get("vpn.value")
				if t.String() == "variable" {
					item.VpnVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.Vpn = types.Int64Value(va.Int())
				}
			}
			item.ManagementIp = types.StringNull()
			item.ManagementIpVariable = types.StringNull()
			if t := v.Get("teMgmtIp.optionType"); t.Exists() {
				va := v.Get("teMgmtIp.value")
				if t.String() == "variable" {
					item.ManagementIpVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.ManagementIp = types.StringValue(va.String())
				}
			}
			item.ManagementSubnetMask = types.StringNull()
			item.ManagementSubnetMaskVariable = types.StringNull()
			if t := v.Get("teMgmtSubnetMask.optionType"); t.Exists() {
				va := v.Get("teMgmtSubnetMask.value")
				if t.String() == "variable" {
					item.ManagementSubnetMaskVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.ManagementSubnetMask = types.StringValue(va.String())
				}
			}
			item.AgentDefaultGateway = types.StringNull()
			item.AgentDefaultGatewayVariable = types.StringNull()
			if t := v.Get("teVpgIp.optionType"); t.Exists() {
				va := v.Get("teVpgIp.value")
				if t.String() == "variable" {
					item.AgentDefaultGatewayVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.AgentDefaultGateway = types.StringValue(va.String())
				}
			}
			item.NameServerIp = types.StringNull()
			item.NameServerIpVariable = types.StringNull()
			if t := v.Get("nameServer.optionType"); t.Exists() {
				va := v.Get("nameServer.value")
				if t.String() == "variable" {
					item.NameServerIpVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.NameServerIp = types.StringValue(va.String())
				}
			}
			item.SecondaryNameServerIp = types.StringNull()
			item.SecondaryNameServerIpVariable = types.StringNull()
			if t := v.Get("nameServer1.optionType"); t.Exists() {
				va := v.Get("nameServer1.value")
				if t.String() == "variable" {
					item.SecondaryNameServerIpVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.SecondaryNameServerIp = types.StringValue(va.String())
				}
			}
			item.Hostname = types.StringNull()
			item.HostnameVariable = types.StringNull()
			if t := v.Get("hostname.optionType"); t.Exists() {
				va := v.Get("hostname.value")
				if t.String() == "variable" {
					item.HostnameVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.Hostname = types.StringValue(va.String())
				}
			}
			item.ProxyType = types.StringNull()

			if t := v.Get("proxyConfig.proxyType.optionType"); t.Exists() {
				va := v.Get("proxyConfig.proxyType.value")
				if t.String() == "global" {
					item.ProxyType = types.StringValue(va.String())
				}
			}
			item.ProxyHost = types.StringNull()
			item.ProxyHostVariable = types.StringNull()
			if t := v.Get("proxyConfig.proxyHost.optionType"); t.Exists() {
				va := v.Get("proxyConfig.proxyHost.value")
				if t.String() == "variable" {
					item.ProxyHostVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.ProxyHost = types.StringValue(va.String())
				}
			}
			item.ProxyPort = types.Int64Null()
			item.ProxyPortVariable = types.StringNull()
			if t := v.Get("proxyConfig.proxyPort.optionType"); t.Exists() {
				va := v.Get("proxyConfig.proxyPort.value")
				if t.String() == "variable" {
					item.ProxyPortVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.ProxyPort = types.Int64Value(va.Int())
				}
			}
			item.PacUrl = types.StringNull()
			item.PacUrlVariable = types.StringNull()
			if t := v.Get("proxyConfig.pacUrl.optionType"); t.Exists() {
				va := v.Get("proxyConfig.pacUrl.value")
				if t.String() == "variable" {
					item.PacUrlVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.PacUrl = types.StringValue(va.String())
				}
			}
			data.VirtualApplication = append(data.VirtualApplication, item)
			return true
		})
	} else {
		data.VirtualApplication = nil
	}
	if !fullRead && data.VirtualApplication != nil {
		resultVirtualApplication := make([]OtherThousandEyesVirtualApplication, 0, len(data.VirtualApplication))
		matchedVirtualApplication := make([]bool, len(data.VirtualApplication))
		for _, oldItem := range oldVirtualApplication {
			for ni := range data.VirtualApplication {
				if matchedVirtualApplication[ni] {
					continue
				}
				keyMatch := true
				if keyMatch && (oldItem.ManagementIpVariable.ValueString() != "" || data.VirtualApplication[ni].ManagementIpVariable.ValueString() != "") {
					if oldItem.ManagementIpVariable.ValueString() != data.VirtualApplication[ni].ManagementIpVariable.ValueString() {
						keyMatch = false
					}
				} else if keyMatch {
					if oldItem.ManagementIp.ValueString() != data.VirtualApplication[ni].ManagementIp.ValueString() {
						keyMatch = false
					}
				}
				if keyMatch {
					matchedVirtualApplication[ni] = true
					data.VirtualApplication[ni].AccountGroupToken = oldItem.AccountGroupToken
					data.VirtualApplication[ni].AccountGroupTokenVariable = oldItem.AccountGroupTokenVariable

					data.VirtualApplication[ni].AccountGroupTokenWoVersion = oldItem.AccountGroupTokenWoVersion
					resultVirtualApplication = append(resultVirtualApplication, data.VirtualApplication[ni])
					break
				}
			}
		}
		for ni := range data.VirtualApplication {
			if !matchedVirtualApplication[ni] {
				resultVirtualApplication = append(resultVirtualApplication, data.VirtualApplication[ni])
			}
		}
		data.VirtualApplication = resultVirtualApplication
	}
}

// End of section. //template:end fromBody
