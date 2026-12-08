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
type ServiceRoutingEIGRP struct {
	Id                             types.String                       `tfsdk:"id"`
	Version                        types.Int64                        `tfsdk:"version"`
	Name                           types.String                       `tfsdk:"name"`
	Description                    types.String                       `tfsdk:"description"`
	FeatureProfileId               types.String                       `tfsdk:"feature_profile_id"`
	AutonomousSystemId             types.Int64                        `tfsdk:"autonomous_system_id"`
	AutonomousSystemIdVariable     types.String                       `tfsdk:"autonomous_system_id_variable"`
	Redistributes                  []ServiceRoutingEIGRPRedistributes `tfsdk:"redistributes"`
	Networks                       []ServiceRoutingEIGRPNetworks      `tfsdk:"networks"`
	HelloInterval                  types.Int64                        `tfsdk:"hello_interval"`
	HelloIntervalVariable          types.String                       `tfsdk:"hello_interval_variable"`
	HoldTime                       types.Int64                        `tfsdk:"hold_time"`
	HoldTimeVariable               types.String                       `tfsdk:"hold_time_variable"`
	AuthenticationType             types.String                       `tfsdk:"authentication_type"`
	AuthenticationTypeVariable     types.String                       `tfsdk:"authentication_type_variable"`
	HmacAuthenticationKey          types.String                       `tfsdk:"hmac_authentication_key"`
	HmacAuthenticationKeyVariable  types.String                       `tfsdk:"hmac_authentication_key_variable"`
	HmacAuthenticationKeyWo        types.String                       `tfsdk:"hmac_authentication_key_wo"`
	HmacAuthenticationKeyWoVersion types.Int64                        `tfsdk:"hmac_authentication_key_wo_version"`
	Md5Keys                        []ServiceRoutingEIGRPMd5Keys       `tfsdk:"md5_keys"`
	Interfaces                     []ServiceRoutingEIGRPInterfaces    `tfsdk:"interfaces"`
	RoutePolicyId                  types.String                       `tfsdk:"route_policy_id"`
	RoutePolicyIdVariable          types.String                       `tfsdk:"route_policy_id_variable"`
	Filter                         types.Bool                         `tfsdk:"filter"`
	FilterVariable                 types.String                       `tfsdk:"filter_variable"`
}

type ServiceRoutingEIGRPRedistributes struct {
	Protocol              types.String `tfsdk:"protocol"`
	ProtocolVariable      types.String `tfsdk:"protocol_variable"`
	RoutePolicyId         types.String `tfsdk:"route_policy_id"`
	RoutePolicyIdVariable types.String `tfsdk:"route_policy_id_variable"`
}

type ServiceRoutingEIGRPNetworks struct {
	IpAddress         types.String `tfsdk:"ip_address"`
	IpAddressVariable types.String `tfsdk:"ip_address_variable"`
	Mask              types.String `tfsdk:"mask"`
	MaskVariable      types.String `tfsdk:"mask_variable"`
}

type ServiceRoutingEIGRPMd5Keys struct {
	KeyId              types.Int64  `tfsdk:"key_id"`
	KeyIdVariable      types.String `tfsdk:"key_id_variable"`
	KeyString          types.String `tfsdk:"key_string"`
	KeyStringVariable  types.String `tfsdk:"key_string_variable"`
	KeyStringWo        types.String `tfsdk:"key_string_wo"`
	KeyStringWoVersion types.Int64  `tfsdk:"key_string_wo_version"`
}

type ServiceRoutingEIGRPInterfaces struct {
	Name             types.String                                    `tfsdk:"name"`
	NameVariable     types.String                                    `tfsdk:"name_variable"`
	Shutdown         types.Bool                                      `tfsdk:"shutdown"`
	ShutdownVariable types.String                                    `tfsdk:"shutdown_variable"`
	SummaryAddresses []ServiceRoutingEIGRPInterfacesSummaryAddresses `tfsdk:"summary_addresses"`
}

type ServiceRoutingEIGRPInterfacesSummaryAddresses struct {
	Address         types.String `tfsdk:"address"`
	AddressVariable types.String `tfsdk:"address_variable"`
	Mask            types.String `tfsdk:"mask"`
	MaskVariable    types.String `tfsdk:"mask_variable"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getModel
func (data ServiceRoutingEIGRP) getModel() string {
	return "service_routing_eigrp"
}

// End of section. //template:end getModel

// Section below is generated&owned by "gen/generator.go". //template:begin getPath
func (data ServiceRoutingEIGRP) getPath() string {
	return fmt.Sprintf("/v1/feature-profile/sdwan/service/%v/routing/eigrp", url.QueryEscape(data.FeatureProfileId.ValueString()))
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody
func (data ServiceRoutingEIGRP) toBody(ctx context.Context, ver *version.Version) string {
	body := ""
	body, _ = sjson.Set(body, "name", data.Name.ValueString())
	body, _ = sjson.Set(body, "description", data.Description.ValueString())
	path := "data."

	if !data.AutonomousSystemIdVariable.IsNull() {
		if true {
			body, _ = sjson.Set(body, path+"asNum.optionType", "variable")
			body, _ = sjson.Set(body, path+"asNum.value", data.AutonomousSystemIdVariable.ValueString())
		}
	} else if !data.AutonomousSystemId.IsNull() {
		if true {
			body, _ = sjson.Set(body, path+"asNum.optionType", "global")
			body, _ = sjson.Set(body, path+"asNum.value", data.AutonomousSystemId.ValueInt64())
		}
	}
	if true {
		body, _ = sjson.Set(body, path+"addressFamily.redistribute", []interface{}{})
		for _, item := range data.Redistributes {
			itemBody := ""

			if !item.ProtocolVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "protocol.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "protocol.value", item.ProtocolVariable.ValueString())
				}
			} else if !item.Protocol.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "protocol.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "protocol.value", item.Protocol.ValueString())
				}
			}

			if !item.RoutePolicyIdVariable.IsNull() {
				if true && (ver.GreaterThanOrEqual(version.Must(version.NewVersion("20.18.5"))) || !(item.RoutePolicyId.IsNull())) {
					itemBody, _ = sjson.Set(itemBody, "routePolicy.refId.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "routePolicy.refId.value", item.RoutePolicyIdVariable.ValueString())
				}
			} else if item.RoutePolicyId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "routePolicy.optionType", "default")
			} else {
				if true && (ver.GreaterThanOrEqual(version.Must(version.NewVersion("20.18.5"))) || !(item.RoutePolicyId.IsNull())) {
					itemBody, _ = sjson.Set(itemBody, "routePolicy.refId.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "routePolicy.refId.value", item.RoutePolicyId.ValueString())
				}
			}
			body, _ = sjson.SetRaw(body, path+"addressFamily.redistribute.-1", itemBody)
		}
	}
	if true {

		for _, item := range data.Networks {
			itemBody := ""

			if !item.IpAddressVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "prefix.address.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "prefix.address.value", item.IpAddressVariable.ValueString())
				}
			} else if !item.IpAddress.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "prefix.address.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "prefix.address.value", item.IpAddress.ValueString())
				}
			}

			if !item.MaskVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "prefix.mask.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "prefix.mask.value", item.MaskVariable.ValueString())
				}
			} else if !item.Mask.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "prefix.mask.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "prefix.mask.value", item.Mask.ValueString())
				}
			}
			body, _ = sjson.SetRaw(body, path+"addressFamily.network.-1", itemBody)
		}
	}

	if !data.HelloIntervalVariable.IsNull() {
		if true {
			body, _ = sjson.Set(body, path+"helloInterval.optionType", "variable")
			body, _ = sjson.Set(body, path+"helloInterval.value", data.HelloIntervalVariable.ValueString())
		}
	} else if data.HelloInterval.IsNull() {
		if true {
			body, _ = sjson.Set(body, path+"helloInterval.optionType", "default")
			body, _ = sjson.Set(body, path+"helloInterval.value", 5)
		}
	} else {
		if true {
			body, _ = sjson.Set(body, path+"helloInterval.optionType", "global")
			body, _ = sjson.Set(body, path+"helloInterval.value", data.HelloInterval.ValueInt64())
		}
	}

	if !data.HoldTimeVariable.IsNull() {
		if true {
			body, _ = sjson.Set(body, path+"holdTime.optionType", "variable")
			body, _ = sjson.Set(body, path+"holdTime.value", data.HoldTimeVariable.ValueString())
		}
	} else if data.HoldTime.IsNull() {
		if true {
			body, _ = sjson.Set(body, path+"holdTime.optionType", "default")
			body, _ = sjson.Set(body, path+"holdTime.value", 15)
		}
	} else {
		if true {
			body, _ = sjson.Set(body, path+"holdTime.optionType", "global")
			body, _ = sjson.Set(body, path+"holdTime.value", data.HoldTime.ValueInt64())
		}
	}

	if !data.AuthenticationTypeVariable.IsNull() {
		if true {
			body, _ = sjson.Set(body, path+"authentication.type.optionType", "variable")
			body, _ = sjson.Set(body, path+"authentication.type.value", data.AuthenticationTypeVariable.ValueString())
		}
	} else if data.AuthenticationType.IsNull() {
		if true {
			body, _ = sjson.Set(body, path+"authentication.type.optionType", "default")

		}
	} else {
		if true {
			body, _ = sjson.Set(body, path+"authentication.type.optionType", "global")
			body, _ = sjson.Set(body, path+"authentication.type.value", data.AuthenticationType.ValueString())
		}
	}

	if !data.HmacAuthenticationKeyVariable.IsNull() {
		if true && data.AuthenticationType.ValueString() == "hmac-sha-256" {
			body, _ = sjson.Set(body, path+"authentication.authKey.optionType", "variable")
			body, _ = sjson.Set(body, path+"authentication.authKey.value", data.HmacAuthenticationKeyVariable.ValueString())
		}
	} else if data.HmacAuthenticationKey.IsNull() {
		if true && data.AuthenticationType.ValueString() == "hmac-sha-256" {
			body, _ = sjson.Set(body, path+"authentication.authKey.optionType", "default")

		}
	} else {
		if true && data.AuthenticationType.ValueString() == "hmac-sha-256" {
			body, _ = sjson.Set(body, path+"authentication.authKey.optionType", "global")
			body, _ = sjson.Set(body, path+"authentication.authKey.value", data.HmacAuthenticationKey.ValueString())
		}
	}
	if !data.HmacAuthenticationKeyWo.IsNull() {
		if true && data.AuthenticationType.ValueString() == "hmac-sha-256" {
			body, _ = sjson.Set(body, path+"authentication.authKey.optionType", "global")
			body, _ = sjson.Set(body, path+"authentication.authKey.value", data.HmacAuthenticationKeyWo.ValueString())
		}
	}
	if true && data.AuthenticationType.ValueString() == "md5" {
		body, _ = sjson.Set(body, path+"authentication.key", []interface{}{})
		for _, item := range data.Md5Keys {
			itemBody := ""

			if !item.KeyIdVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "keyId.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "keyId.value", item.KeyIdVariable.ValueString())
				}
			} else if item.KeyId.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "keyId.optionType", "default")

				}
			} else {
				if true {
					itemBody, _ = sjson.Set(itemBody, "keyId.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "keyId.value", item.KeyId.ValueInt64())
				}
			}

			if !item.KeyStringVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "keystring.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "keystring.value", item.KeyStringVariable.ValueString())
				}
			} else if item.KeyString.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "keystring.optionType", "default")

				}
			} else {
				if true {
					itemBody, _ = sjson.Set(itemBody, "keystring.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "keystring.value", item.KeyString.ValueString())
				}
			}
			if !item.KeyStringWo.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "keystring.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "keystring.value", item.KeyStringWo.ValueString())
				}
			}
			body, _ = sjson.SetRaw(body, path+"authentication.key.-1", itemBody)
		}
	}
	if true {
		body, _ = sjson.Set(body, path+"afInterface", []interface{}{})
		for _, item := range data.Interfaces {
			itemBody := ""

			if !item.NameVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "name.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "name.value", item.NameVariable.ValueString())
				}
			} else if !item.Name.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "name.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "name.value", item.Name.ValueString())
				}
			}

			if !item.ShutdownVariable.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "shutdown.optionType", "variable")
					itemBody, _ = sjson.Set(itemBody, "shutdown.value", item.ShutdownVariable.ValueString())
				}
			} else if item.Shutdown.IsNull() {
				if true {
					itemBody, _ = sjson.Set(itemBody, "shutdown.optionType", "default")
					itemBody, _ = sjson.Set(itemBody, "shutdown.value", false)
				}
			} else {
				if true {
					itemBody, _ = sjson.Set(itemBody, "shutdown.optionType", "global")
					itemBody, _ = sjson.Set(itemBody, "shutdown.value", item.Shutdown.ValueBool())
				}
			}
			if true {
				itemBody, _ = sjson.Set(itemBody, "summaryAddress", []interface{}{})
				for _, childItem := range item.SummaryAddresses {
					itemChildBody := ""

					if !childItem.AddressVariable.IsNull() {
						if true {
							itemChildBody, _ = sjson.Set(itemChildBody, "prefix.address.optionType", "variable")
							itemChildBody, _ = sjson.Set(itemChildBody, "prefix.address.value", childItem.AddressVariable.ValueString())
						}
					} else if !childItem.Address.IsNull() {
						if true {
							itemChildBody, _ = sjson.Set(itemChildBody, "prefix.address.optionType", "global")
							itemChildBody, _ = sjson.Set(itemChildBody, "prefix.address.value", childItem.Address.ValueString())
						}
					}

					if !childItem.MaskVariable.IsNull() {
						if true {
							itemChildBody, _ = sjson.Set(itemChildBody, "prefix.mask.optionType", "variable")
							itemChildBody, _ = sjson.Set(itemChildBody, "prefix.mask.value", childItem.MaskVariable.ValueString())
						}
					} else if !childItem.Mask.IsNull() {
						if true {
							itemChildBody, _ = sjson.Set(itemChildBody, "prefix.mask.optionType", "global")
							itemChildBody, _ = sjson.Set(itemChildBody, "prefix.mask.value", childItem.Mask.ValueString())
						}
					}
					itemBody, _ = sjson.SetRaw(itemBody, "summaryAddress.-1", itemChildBody)
				}
			}
			body, _ = sjson.SetRaw(body, path+"afInterface.-1", itemBody)
		}
	}

	if !data.RoutePolicyIdVariable.IsNull() {
		if true && (ver.GreaterThanOrEqual(version.Must(version.NewVersion("20.18.5"))) || !(data.RoutePolicyId.IsNull())) {
			body, _ = sjson.Set(body, path+"tableMap.name.refId.optionType", "variable")
			body, _ = sjson.Set(body, path+"tableMap.name.refId.value", data.RoutePolicyIdVariable.ValueString())
		}
	} else if data.RoutePolicyId.IsNull() {
		body, _ = sjson.Set(body, path+"tableMap.name.optionType", "default")
	} else {
		if true && (ver.GreaterThanOrEqual(version.Must(version.NewVersion("20.18.5"))) || !(data.RoutePolicyId.IsNull())) {
			body, _ = sjson.Set(body, path+"tableMap.name.refId.optionType", "global")
			body, _ = sjson.Set(body, path+"tableMap.name.refId.value", data.RoutePolicyId.ValueString())
		}
	}

	if !data.FilterVariable.IsNull() {
		if true {
			body, _ = sjson.Set(body, path+"tableMap.filter.optionType", "variable")
			body, _ = sjson.Set(body, path+"tableMap.filter.value", data.FilterVariable.ValueString())
		}
	} else if data.Filter.IsNull() {
		if true {
			body, _ = sjson.Set(body, path+"tableMap.filter.optionType", "default")
			body, _ = sjson.Set(body, path+"tableMap.filter.value", false)
		}
	} else {
		if true {
			body, _ = sjson.Set(body, path+"tableMap.filter.optionType", "global")
			body, _ = sjson.Set(body, path+"tableMap.filter.value", data.Filter.ValueBool())
		}
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody
func (data *ServiceRoutingEIGRP) fromBody(ctx context.Context, res gjson.Result, fullRead bool) {
	data.Name = types.StringValue(res.Get("payload.name").String())
	if value := res.Get("payload.description"); value.Exists() && value.String() != "" {
		data.Description = types.StringValue(value.String())
	} else {
		data.Description = types.StringNull()
	}
	path := "payload.data."
	data.AutonomousSystemId = types.Int64Null()
	data.AutonomousSystemIdVariable = types.StringNull()
	if t := res.Get(path + "asNum.optionType"); t.Exists() {
		va := res.Get(path + "asNum.value")
		if t.String() == "variable" {
			data.AutonomousSystemIdVariable = types.StringValue(va.String())
		} else if t.String() == "global" {
			data.AutonomousSystemId = types.Int64Value(va.Int())
		}
	}
	oldRedistributes := data.Redistributes
	if value := res.Get(path + "addressFamily.redistribute"); value.Exists() && len(value.Array()) > 0 {
		data.Redistributes = make([]ServiceRoutingEIGRPRedistributes, 0)
		value.ForEach(func(k, v gjson.Result) bool {
			item := ServiceRoutingEIGRPRedistributes{}
			item.Protocol = types.StringNull()
			item.ProtocolVariable = types.StringNull()
			if t := v.Get("protocol.optionType"); t.Exists() {
				va := v.Get("protocol.value")
				if t.String() == "variable" {
					item.ProtocolVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.Protocol = types.StringValue(va.String())
				}
			}
			item.RoutePolicyId = types.StringNull()
			item.RoutePolicyIdVariable = types.StringNull()
			if t := v.Get("routePolicy.refId.optionType"); t.Exists() {
				va := v.Get("routePolicy.refId.value")
				if t.String() == "variable" {
					item.RoutePolicyIdVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.RoutePolicyId = types.StringValue(va.String())
				}
			}
			data.Redistributes = append(data.Redistributes, item)
			return true
		})
	} else {
		data.Redistributes = nil
	}
	if !fullRead && data.Redistributes != nil {
		resultRedistributes := make([]ServiceRoutingEIGRPRedistributes, 0, len(data.Redistributes))
		matchedRedistributes := make([]bool, len(data.Redistributes))
		for _, oldItem := range oldRedistributes {
			for ni := range data.Redistributes {
				if matchedRedistributes[ni] {
					continue
				}
				keyMatch := true
				if keyMatch && (oldItem.ProtocolVariable.ValueString() != "" || data.Redistributes[ni].ProtocolVariable.ValueString() != "") {
					if oldItem.ProtocolVariable.ValueString() != data.Redistributes[ni].ProtocolVariable.ValueString() {
						keyMatch = false
					}
				} else if keyMatch {
					if oldItem.Protocol.ValueString() != data.Redistributes[ni].Protocol.ValueString() {
						keyMatch = false
					}
				}
				if keyMatch && (oldItem.RoutePolicyIdVariable.ValueString() != "" || data.Redistributes[ni].RoutePolicyIdVariable.ValueString() != "") {
					if oldItem.RoutePolicyIdVariable.ValueString() != data.Redistributes[ni].RoutePolicyIdVariable.ValueString() {
						keyMatch = false
					}
				} else if keyMatch {
					if oldItem.RoutePolicyId.ValueString() != data.Redistributes[ni].RoutePolicyId.ValueString() {
						keyMatch = false
					}
				}
				if keyMatch {
					matchedRedistributes[ni] = true
					resultRedistributes = append(resultRedistributes, data.Redistributes[ni])
					break
				}
			}
		}
		for ni := range data.Redistributes {
			if !matchedRedistributes[ni] {
				resultRedistributes = append(resultRedistributes, data.Redistributes[ni])
			}
		}
		data.Redistributes = resultRedistributes
	}
	oldNetworks := data.Networks
	if value := res.Get(path + "addressFamily.network"); value.Exists() && len(value.Array()) > 0 {
		data.Networks = make([]ServiceRoutingEIGRPNetworks, 0)
		value.ForEach(func(k, v gjson.Result) bool {
			item := ServiceRoutingEIGRPNetworks{}
			item.IpAddress = types.StringNull()
			item.IpAddressVariable = types.StringNull()
			if t := v.Get("prefix.address.optionType"); t.Exists() {
				va := v.Get("prefix.address.value")
				if t.String() == "variable" {
					item.IpAddressVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.IpAddress = types.StringValue(va.String())
				}
			}
			item.Mask = types.StringNull()
			item.MaskVariable = types.StringNull()
			if t := v.Get("prefix.mask.optionType"); t.Exists() {
				va := v.Get("prefix.mask.value")
				if t.String() == "variable" {
					item.MaskVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.Mask = types.StringValue(va.String())
				}
			}
			data.Networks = append(data.Networks, item)
			return true
		})
	} else {
		data.Networks = nil
	}
	if !fullRead && data.Networks != nil {
		resultNetworks := make([]ServiceRoutingEIGRPNetworks, 0, len(data.Networks))
		matchedNetworks := make([]bool, len(data.Networks))
		for _, oldItem := range oldNetworks {
			for ni := range data.Networks {
				if matchedNetworks[ni] {
					continue
				}
				keyMatch := true
				if keyMatch && (oldItem.IpAddressVariable.ValueString() != "" || data.Networks[ni].IpAddressVariable.ValueString() != "") {
					if oldItem.IpAddressVariable.ValueString() != data.Networks[ni].IpAddressVariable.ValueString() {
						keyMatch = false
					}
				} else if keyMatch {
					if oldItem.IpAddress.ValueString() != data.Networks[ni].IpAddress.ValueString() {
						keyMatch = false
					}
				}
				if keyMatch && (oldItem.MaskVariable.ValueString() != "" || data.Networks[ni].MaskVariable.ValueString() != "") {
					if oldItem.MaskVariable.ValueString() != data.Networks[ni].MaskVariable.ValueString() {
						keyMatch = false
					}
				} else if keyMatch {
					if oldItem.Mask.ValueString() != data.Networks[ni].Mask.ValueString() {
						keyMatch = false
					}
				}
				if keyMatch {
					matchedNetworks[ni] = true
					resultNetworks = append(resultNetworks, data.Networks[ni])
					break
				}
			}
		}
		for ni := range data.Networks {
			if !matchedNetworks[ni] {
				resultNetworks = append(resultNetworks, data.Networks[ni])
			}
		}
		data.Networks = resultNetworks
	}
	data.HelloInterval = types.Int64Null()
	data.HelloIntervalVariable = types.StringNull()
	if t := res.Get(path + "helloInterval.optionType"); t.Exists() {
		va := res.Get(path + "helloInterval.value")
		if t.String() == "variable" {
			data.HelloIntervalVariable = types.StringValue(va.String())
		} else if t.String() == "global" {
			data.HelloInterval = types.Int64Value(va.Int())
		}
	}
	data.HoldTime = types.Int64Null()
	data.HoldTimeVariable = types.StringNull()
	if t := res.Get(path + "holdTime.optionType"); t.Exists() {
		va := res.Get(path + "holdTime.value")
		if t.String() == "variable" {
			data.HoldTimeVariable = types.StringValue(va.String())
		} else if t.String() == "global" {
			data.HoldTime = types.Int64Value(va.Int())
		}
	}
	data.AuthenticationType = types.StringNull()
	data.AuthenticationTypeVariable = types.StringNull()
	if t := res.Get(path + "authentication.type.optionType"); t.Exists() {
		va := res.Get(path + "authentication.type.value")
		if t.String() == "variable" {
			data.AuthenticationTypeVariable = types.StringValue(va.String())
		} else if t.String() == "global" {
			data.AuthenticationType = types.StringValue(va.String())
		}
	}
	// Encrypted top-level attribute: read only on full read (import); on refresh the prior state value is preserved.
	if fullRead {
		data.HmacAuthenticationKey = types.StringNull()
		data.HmacAuthenticationKeyVariable = types.StringNull()
		if t := res.Get(path + "authentication.authKey.optionType"); t.Exists() {
			va := res.Get(path + "authentication.authKey.value")
			if t.String() == "variable" {
				data.HmacAuthenticationKeyVariable = types.StringValue(va.String())
			} else if t.String() == "global" {
				// Masked secrets returned by the Manager must never be written into state.
				if fullRead || !helpers.IsEncryptedValue(va.String()) {
					data.HmacAuthenticationKey = types.StringValue(va.String())
				}
			}
		}
	}
	oldMd5Keys := data.Md5Keys
	if value := res.Get(path + "authentication.key"); value.Exists() && len(value.Array()) > 0 {
		data.Md5Keys = make([]ServiceRoutingEIGRPMd5Keys, 0)
		value.ForEach(func(k, v gjson.Result) bool {
			item := ServiceRoutingEIGRPMd5Keys{}
			item.KeyId = types.Int64Null()
			item.KeyIdVariable = types.StringNull()
			if t := v.Get("keyId.optionType"); t.Exists() {
				va := v.Get("keyId.value")
				if t.String() == "variable" {
					item.KeyIdVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.KeyId = types.Int64Value(va.Int())
				}
			}
			item.KeyString = types.StringNull()
			item.KeyStringVariable = types.StringNull()
			if t := v.Get("keystring.optionType"); t.Exists() {
				va := v.Get("keystring.value")
				if t.String() == "variable" {
					item.KeyStringVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					// Masked secrets returned by the Manager must never be written into state.
					if fullRead || !helpers.IsEncryptedValue(va.String()) {
						item.KeyString = types.StringValue(va.String())
					}
				}
			}
			data.Md5Keys = append(data.Md5Keys, item)
			return true
		})
	} else {
		data.Md5Keys = nil
	}
	if !fullRead && data.Md5Keys != nil {
		resultMd5Keys := make([]ServiceRoutingEIGRPMd5Keys, 0, len(data.Md5Keys))
		matchedMd5Keys := make([]bool, len(data.Md5Keys))
		for _, oldItem := range oldMd5Keys {
			for ni := range data.Md5Keys {
				if matchedMd5Keys[ni] {
					continue
				}
				keyMatch := true
				if keyMatch && (oldItem.KeyIdVariable.ValueString() != "" || data.Md5Keys[ni].KeyIdVariable.ValueString() != "") {
					if oldItem.KeyIdVariable.ValueString() != data.Md5Keys[ni].KeyIdVariable.ValueString() {
						keyMatch = false
					}
				} else if keyMatch {
					if oldItem.KeyId.ValueInt64() != data.Md5Keys[ni].KeyId.ValueInt64() {
						keyMatch = false
					}
				}
				if keyMatch {
					matchedMd5Keys[ni] = true
					data.Md5Keys[ni].KeyString = oldItem.KeyString
					data.Md5Keys[ni].KeyStringVariable = oldItem.KeyStringVariable

					data.Md5Keys[ni].KeyStringWoVersion = oldItem.KeyStringWoVersion
					resultMd5Keys = append(resultMd5Keys, data.Md5Keys[ni])
					break
				}
			}
		}
		for ni := range data.Md5Keys {
			if !matchedMd5Keys[ni] {
				resultMd5Keys = append(resultMd5Keys, data.Md5Keys[ni])
			}
		}
		data.Md5Keys = resultMd5Keys
	}
	oldInterfaces := data.Interfaces
	if value := res.Get(path + "afInterface"); value.Exists() && len(value.Array()) > 0 {
		data.Interfaces = make([]ServiceRoutingEIGRPInterfaces, 0)
		value.ForEach(func(k, v gjson.Result) bool {
			item := ServiceRoutingEIGRPInterfaces{}
			item.Name = types.StringNull()
			item.NameVariable = types.StringNull()
			if t := v.Get("name.optionType"); t.Exists() {
				va := v.Get("name.value")
				if t.String() == "variable" {
					item.NameVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.Name = types.StringValue(va.String())
				}
			}
			item.Shutdown = types.BoolNull()
			item.ShutdownVariable = types.StringNull()
			if t := v.Get("shutdown.optionType"); t.Exists() {
				va := v.Get("shutdown.value")
				if t.String() == "variable" {
					item.ShutdownVariable = types.StringValue(va.String())
				} else if t.String() == "global" {
					item.Shutdown = types.BoolValue(va.Bool())
				}
			}
			if cValue := v.Get("summaryAddress"); cValue.Exists() && len(cValue.Array()) > 0 {
				item.SummaryAddresses = make([]ServiceRoutingEIGRPInterfacesSummaryAddresses, 0)
				cValue.ForEach(func(ck, cv gjson.Result) bool {
					cItem := ServiceRoutingEIGRPInterfacesSummaryAddresses{}
					cItem.Address = types.StringNull()
					cItem.AddressVariable = types.StringNull()
					if t := cv.Get("prefix.address.optionType"); t.Exists() {
						va := cv.Get("prefix.address.value")
						if t.String() == "variable" {
							cItem.AddressVariable = types.StringValue(va.String())
						} else if t.String() == "global" {
							cItem.Address = types.StringValue(va.String())
						}
					}
					cItem.Mask = types.StringNull()
					cItem.MaskVariable = types.StringNull()
					if t := cv.Get("prefix.mask.optionType"); t.Exists() {
						va := cv.Get("prefix.mask.value")
						if t.String() == "variable" {
							cItem.MaskVariable = types.StringValue(va.String())
						} else if t.String() == "global" {
							cItem.Mask = types.StringValue(va.String())
						}
					}
					item.SummaryAddresses = append(item.SummaryAddresses, cItem)
					return true
				})
			}
			data.Interfaces = append(data.Interfaces, item)
			return true
		})
	} else {
		data.Interfaces = nil
	}
	if !fullRead && data.Interfaces != nil {
		resultInterfaces := make([]ServiceRoutingEIGRPInterfaces, 0, len(data.Interfaces))
		matchedInterfaces := make([]bool, len(data.Interfaces))
		for _, oldItem := range oldInterfaces {
			for ni := range data.Interfaces {
				if matchedInterfaces[ni] {
					continue
				}
				keyMatch := true
				if keyMatch && (oldItem.NameVariable.ValueString() != "" || data.Interfaces[ni].NameVariable.ValueString() != "") {
					if oldItem.NameVariable.ValueString() != data.Interfaces[ni].NameVariable.ValueString() {
						keyMatch = false
					}
				} else if keyMatch {
					if oldItem.Name.ValueString() != data.Interfaces[ni].Name.ValueString() {
						keyMatch = false
					}
				}
				if keyMatch && (oldItem.ShutdownVariable.ValueString() != "" || data.Interfaces[ni].ShutdownVariable.ValueString() != "") {
					if oldItem.ShutdownVariable.ValueString() != data.Interfaces[ni].ShutdownVariable.ValueString() {
						keyMatch = false
					}
				} else if keyMatch {
					if oldItem.Shutdown.ValueBool() != data.Interfaces[ni].Shutdown.ValueBool() {
						keyMatch = false
					}
				}
				if keyMatch {
					matchedInterfaces[ni] = true
					if data.Interfaces[ni].SummaryAddresses != nil {
						resultC := make([]ServiceRoutingEIGRPInterfacesSummaryAddresses, 0, len(data.Interfaces[ni].SummaryAddresses))
						matchedC := make([]bool, len(data.Interfaces[ni].SummaryAddresses))
						for _, oldCItem := range oldItem.SummaryAddresses {
							for nci := range data.Interfaces[ni].SummaryAddresses {
								if matchedC[nci] {
									continue
								}
								keyMatchC := true
								if keyMatchC && (oldCItem.AddressVariable.ValueString() != "" || data.Interfaces[ni].SummaryAddresses[nci].AddressVariable.ValueString() != "") {
									if oldCItem.AddressVariable.ValueString() != data.Interfaces[ni].SummaryAddresses[nci].AddressVariable.ValueString() {
										keyMatchC = false
									}
								} else if keyMatchC {
									if oldCItem.Address.ValueString() != data.Interfaces[ni].SummaryAddresses[nci].Address.ValueString() {
										keyMatchC = false
									}
								}
								if keyMatchC && (oldCItem.MaskVariable.ValueString() != "" || data.Interfaces[ni].SummaryAddresses[nci].MaskVariable.ValueString() != "") {
									if oldCItem.MaskVariable.ValueString() != data.Interfaces[ni].SummaryAddresses[nci].MaskVariable.ValueString() {
										keyMatchC = false
									}
								} else if keyMatchC {
									if oldCItem.Mask.ValueString() != data.Interfaces[ni].SummaryAddresses[nci].Mask.ValueString() {
										keyMatchC = false
									}
								}
								if keyMatchC {
									matchedC[nci] = true
									resultC = append(resultC, data.Interfaces[ni].SummaryAddresses[nci])
									break
								}
							}
						}
						for nci := range data.Interfaces[ni].SummaryAddresses {
							if !matchedC[nci] {
								resultC = append(resultC, data.Interfaces[ni].SummaryAddresses[nci])
							}
						}
						data.Interfaces[ni].SummaryAddresses = resultC
					}
					resultInterfaces = append(resultInterfaces, data.Interfaces[ni])
					break
				}
			}
		}
		for ni := range data.Interfaces {
			if !matchedInterfaces[ni] {
				resultInterfaces = append(resultInterfaces, data.Interfaces[ni])
			}
		}
		data.Interfaces = resultInterfaces
	}
	data.RoutePolicyId = types.StringNull()
	data.RoutePolicyIdVariable = types.StringNull()
	if t := res.Get(path + "tableMap.name.refId.optionType"); t.Exists() {
		va := res.Get(path + "tableMap.name.refId.value")
		if t.String() == "variable" {
			data.RoutePolicyIdVariable = types.StringValue(va.String())
		} else if t.String() == "global" {
			data.RoutePolicyId = types.StringValue(va.String())
		}
	}
	data.Filter = types.BoolNull()
	data.FilterVariable = types.StringNull()
	if t := res.Get(path + "tableMap.filter.optionType"); t.Exists() {
		va := res.Get(path + "tableMap.filter.value")
		if t.String() == "variable" {
			data.FilterVariable = types.StringValue(va.String())
		} else if t.String() == "global" {
			data.Filter = types.BoolValue(va.Bool())
		}
	}
}

// End of section. //template:end fromBody
