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

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-sdwan/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// ConfigurationGroupDevicesConfig is the Terraform shape of the resource (plan, state, config).
// devices is a map keyed by device ID, so Terraform matches a device by its ID: adding, removing
// or changing one device shows only that device in the plan. The code works on
// ConfigurationGroupDevices, the same data with the devices as a list sorted by ID; use
// getConfigurationGroupDevices and toConfig to convert.
type ConfigurationGroupDevicesConfig struct {
	Id                        types.String                                     `tfsdk:"id"`
	ConfigurationGroupId      types.String                                     `tfsdk:"configuration_group_id"`
	Solution                  types.String                                     `tfsdk:"solution"`
	ConfigurationGroupVersion types.Int64                                      `tfsdk:"configuration_group_version"`
	RetainDevices             types.Set                                        `tfsdk:"retain_devices"`
	Devices                   map[string]ConfigurationGroupDevicesDeviceConfig `tfsdk:"devices"`
}

// ConfigurationGroupDevicesDeviceConfig is one device in the map; its ID is the map key.
type ConfigurationGroupDevicesDeviceConfig struct {
	TopologyLabel types.String                                       `tfsdk:"topology_label"`
	Deploy        types.Bool                                         `tfsdk:"deploy"`
	Variables     map[string]ConfigurationGroupDevicesVariableConfig `tfsdk:"variables"`
}

// ConfigurationGroupDevicesVariableConfig is one variable in the map; its name is the map key.
type ConfigurationGroupDevicesVariableConfig struct {
	Value     types.String `tfsdk:"value"`
	ListValue types.List   `tfsdk:"list_value"`
}

// ConfigurationGroupDevices is the working model: devices as a list sorted by ID.
type ConfigurationGroupDevices struct {
	Id                        types.String
	ConfigurationGroupId      types.String
	Solution                  types.String
	ConfigurationGroupVersion types.Int64
	RetainDevices             types.Set
	Devices                   []ConfigurationGroupDevicesDevices
}

type ConfigurationGroupDevicesDevices struct {
	Id            types.String
	TopologyLabel types.String
	Deploy        types.Bool
	Variables     []ConfigurationGroupDevicesDevicesVariables
}

type ConfigurationGroupDevicesDevicesVariables struct {
	Name      types.String
	Value     types.String
	ListValue types.List
}

// stateGetter is tfsdk.Plan, tfsdk.State or tfsdk.Config.
type stateGetter interface {
	Get(ctx context.Context, target interface{}) diag.Diagnostics
}

// getConfigurationGroupDevices reads a plan or state into the working model.
func getConfigurationGroupDevices(ctx context.Context, src stateGetter, data *ConfigurationGroupDevices) diag.Diagnostics {
	var config ConfigurationGroupDevicesConfig
	diags := src.Get(ctx, &config)
	*data = config.toModel()
	return diags
}

func (config ConfigurationGroupDevicesConfig) toModel() ConfigurationGroupDevices {
	data := ConfigurationGroupDevices{
		Id:                        config.Id,
		ConfigurationGroupId:      config.ConfigurationGroupId,
		Solution:                  config.Solution,
		ConfigurationGroupVersion: config.ConfigurationGroupVersion,
		RetainDevices:             config.RetainDevices,
	}
	if config.Devices != nil {
		data.Devices = make([]ConfigurationGroupDevicesDevices, 0, len(config.Devices))
		for _, id := range slices.Sorted(maps.Keys(config.Devices)) {
			d := config.Devices[id]
			data.Devices = append(data.Devices, ConfigurationGroupDevicesDevices{
				Id:            types.StringValue(id),
				TopologyLabel: d.TopologyLabel,
				Deploy:        d.Deploy,
				Variables:     variablesToModelConfigurationGroupDevices(d.Variables),
			})
		}
	}
	return data
}

// toConfig returns the Terraform shape, for resp.State.Set.
func (data ConfigurationGroupDevices) toConfig() ConfigurationGroupDevicesConfig {
	config := ConfigurationGroupDevicesConfig{
		Id:                        data.Id,
		ConfigurationGroupId:      data.ConfigurationGroupId,
		Solution:                  data.Solution,
		ConfigurationGroupVersion: data.ConfigurationGroupVersion,
		RetainDevices:             data.RetainDevices,
	}
	if data.Devices != nil {
		config.Devices = make(map[string]ConfigurationGroupDevicesDeviceConfig, len(data.Devices))
		for _, d := range data.Devices {
			config.Devices[d.Id.ValueString()] = ConfigurationGroupDevicesDeviceConfig{
				TopologyLabel: d.TopologyLabel,
				Deploy:        d.Deploy,
				Variables:     variablesToConfigConfigurationGroupDevices(d.Variables),
			}
		}
	}
	return config
}

// variablesToModelConfigurationGroupDevices returns the variables sorted by name; null stays null.
func variablesToModelConfigurationGroupDevices(vars map[string]ConfigurationGroupDevicesVariableConfig) []ConfigurationGroupDevicesDevicesVariables {
	if vars == nil {
		return nil
	}
	out := make([]ConfigurationGroupDevicesDevicesVariables, 0, len(vars))
	for _, name := range slices.Sorted(maps.Keys(vars)) {
		out = append(out, ConfigurationGroupDevicesDevicesVariables{Name: types.StringValue(name), Value: vars[name].Value, ListValue: vars[name].ListValue})
	}
	return out
}

func variablesToConfigConfigurationGroupDevices(vars []ConfigurationGroupDevicesDevicesVariables) map[string]ConfigurationGroupDevicesVariableConfig {
	if vars == nil {
		return nil
	}
	out := make(map[string]ConfigurationGroupDevicesVariableConfig, len(vars))
	for _, v := range vars {
		listValue := v.ListValue
		if listValue.IsNull() {
			listValue = types.ListNull(types.StringType)
		}
		out[v.Name.ValueString()] = ConfigurationGroupDevicesVariableConfig{Value: v.Value, ListValue: listValue}
	}
	return out
}

func (data ConfigurationGroupDevices) getPath() string {
	return "/v1/config-group/"
}

func (data ConfigurationGroupDevices) toBodyConfigGroupDevices(ctx context.Context) string {
	body := ""
	if true {
		body, _ = sjson.Set(body, "devices", []interface{}{})
		for _, item := range data.Devices {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
				if !item.TopologyLabel.IsNull() {
					itemBody, _ = sjson.Set(itemBody, "groupTopologyLabel", item.TopologyLabel.ValueString())
				}
			}
			body, _ = sjson.SetRaw(body, "devices.-1", itemBody)
		}
	}
	return body
}

// isASDOTNotation checks if a string is in ASDOT notation format (e.g., "1.10", "65000.100").
// ASDOT format: <high-order 16-bit>.<low-order 16-bit> where each part is 0-65535.
func isASDOTNotation(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) != 2 {
		return false
	}
	highPart, err1 := strconv.Atoi(parts[0])
	lowPart, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return false
	}
	return highPart >= 0 && highPart <= 65535 && lowPart >= 0 && lowPart <= 65535
}

// convertValueByType converts a string value to the appropriate type based on schema type
func convertValueByType(valueStr, schemaType string) interface{} {
	switch schemaType {
	case "integer":
		if val, err := strconv.Atoi(valueStr); err == nil {
			return val
		}
	case "number":
		if val, err := strconv.ParseFloat(valueStr, 64); err == nil {
			return val
		}
	case "boolean":
		if val, err := strconv.ParseBool(valueStr); err == nil {
			return val
		}
	case "string":
		return valueStr
	default:
		// Auto-detect type for unknown schema types
		if val, err := strconv.Atoi(valueStr); err == nil {
			return val
		} else if strings.Contains(valueStr, ".") {
			if isASDOTNotation(valueStr) {
				return valueStr
			}
			if val, err := strconv.ParseFloat(valueStr, 64); err == nil {
				return val
			}
		} else if val, err := strconv.ParseBool(valueStr); err == nil {
			return val
		}
	}
	// Fallback to string if conversion fails
	return valueStr
}

func (data ConfigurationGroupDevices) toBodyConfigGroupDeviceVariables(ctx context.Context, varTypes map[string]string) string {
	body := ""
	if !data.Solution.IsNull() {
		body, _ = sjson.Set(body, "solution", data.Solution.ValueString())
	}
	if true {
		body, _ = sjson.Set(body, "devices", []interface{}{})
		for _, item := range data.Devices {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "device-id", item.Id.ValueString())
			}
			if true {
				itemBody, _ = sjson.Set(itemBody, "variables", []interface{}{})
				for _, childItem := range item.Variables {
					itemChildBody := ""
					if !childItem.Name.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "name", childItem.Name.ValueString())
					}
					if !childItem.ListValue.IsNull() {
						var values []string
						childItem.ListValue.ElementsAs(ctx, &values, false)

						varName := childItem.Name.ValueString()
						// Convert each element in the list based on schema type
						convertedValues := make([]interface{}, len(values))
						schemaType := varTypes[varName] // empty string if not found
						for i, valueStr := range values {
							convertedValues[i] = convertValueByType(valueStr, schemaType)
						}
						itemChildBody, _ = sjson.Set(itemChildBody, "value", convertedValues)
					} else if !childItem.Value.IsNull() {
						valueStr := childItem.Value.ValueString()
						varName := childItem.Name.ValueString()
						schemaType := varTypes[varName] // empty string if not found
						convertedValue := convertValueByType(valueStr, schemaType)
						itemChildBody, _ = sjson.Set(itemChildBody, "value", convertedValue)
					}
					itemBody, _ = sjson.SetRaw(itemBody, "variables.-1", itemChildBody)
				}
			}
			body, _ = sjson.SetRaw(body, "devices.-1", itemBody)
		}
	}
	return body
}

func (data *ConfigurationGroupDevices) fromBodyConfigGroupDevices(ctx context.Context, res gjson.Result) {
	original := *data
	// Only manage devices already tracked in this resource's state. Devices associated with the same
	// configuration group by other resources or state files are intentionally ignored, so this
	// resource never reports drift for (or disassociates) devices it does not own.
	stateDeviceIds := make(map[string]bool)
	for _, d := range original.Devices {
		stateDeviceIds[d.Id.ValueString()] = true
	}
	if value := res.Get("devices"); value.Exists() && len(value.Array()) > 0 {
		data.Devices = make([]ConfigurationGroupDevicesDevices, 0)
		value.ForEach(func(k, v gjson.Result) bool {
			if id := v.Get("id").String(); !stateDeviceIds[id] {
				return true
			}
			item := ConfigurationGroupDevicesDevices{}
			if cValue := v.Get("id"); cValue.Exists() {
				item.Id = types.StringValue(cValue.String())
			} else {
				item.Id = types.StringNull()
			}
			if cValue := v.Get("groupTopologyLabel"); cValue.Exists() && cValue.String() != "" {
				item.TopologyLabel = types.StringValue(cValue.String())
			} else {
				item.TopologyLabel = types.StringNull()
			}
			data.Devices = append(data.Devices, item)
			return true
		})
	} else {
		if len(data.Devices) > 0 {
			data.Devices = []ConfigurationGroupDevicesDevices{}
		}
	}
	// No reordering: devices are a map in the state, keyed by ID.
}

func (data *ConfigurationGroupDevices) fromBodyConfigGroupDeviceVariables(ctx context.Context, res gjson.Result, original *ConfigurationGroupDevices) {
	if value := res.Get("family"); value.Exists() {
		data.Solution = types.StringValue(value.String())
	} else {
		data.Solution = types.StringNull()
	}

	// Update existing devices with variables instead of recreating the entire array
	// This preserves all other fields (Id, TopologyLabel, Deploy, etc.)
	if value := res.Get("devices"); value.Exists() && len(value.Array()) > 0 {
		value.ForEach(func(k, v gjson.Result) bool {
			deviceId := v.Get("device-id").String()

			// Find matching device in current data and update only its Variables
			for i := range data.Devices {
				if data.Devices[i].Id.ValueString() == deviceId {
					if cValue := v.Get("variables"); cValue.Exists() && len(cValue.Array()) > 0 {
						stateHasVariables := len(data.Devices[i].Variables) > 0
						// A variable without a value is optional. The Manager returns some of them with
						// an empty value instead (e.g. an unset EIGRP route policy), which is skipped too
						// unless original sets it.
						unset := func(cv gjson.Result) bool {
							value := cv.Get("value")
							return !value.Exists() || (value.Type == gjson.String && value.Str == "" && !original.hasDeviceVariable(deviceId, cv.Get("name").String()))
						}

						// First pass: check if API only has system variables
						hasNonSystemVariables := false
						cValue.ForEach(func(ck, cv gjson.Result) bool {
							if unset(cv) {
								return true
							}
							varName := cv.Get("name").String()
							if varName != "ipv6_strict_control" && varName != "pseudo_commit_timer" {
								hasNonSystemVariables = true
								return false // stop iteration early
							}
							return true
						})

						// If state has no variables AND API only has system variables, skip reading them
						if !stateHasVariables && !hasNonSystemVariables {
							break
						}

						// Otherwise, read all variables (including system ones)
						data.Devices[i].Variables = make([]ConfigurationGroupDevicesDevicesVariables, 0)
						cValue.ForEach(func(ck, cv gjson.Result) bool {
							// skip optional variables
							if unset(cv) {
								return true
							}
							cItem := ConfigurationGroupDevicesDevicesVariables{}
							if ccValue := cv.Get("name"); ccValue.Exists() {
								cItem.Name = types.StringValue(ccValue.String())
							} else {
								cItem.Name = types.StringNull()
							}
							if ccValue := cv.Get("value"); ccValue.Exists() {
								if ccValue.IsArray() {
									cItem.ListValue = helpers.GetStringList(ccValue.Array())
									cItem.Value = types.StringNull()
								} else {
									cItem.ListValue = types.ListNull(types.StringType)
									if !strings.Contains(strings.ToLower(ccValue.String()), "$crypt_cluster") {
										cItem.Value = types.StringValue(ccValue.String())
									} else {
										// Preserve original state value for encrypted variables
										cItem.Value = types.StringNull()
										if original != nil {
											varName := cv.Get("name").String()
											for _, origDevice := range original.Devices {
												if origDevice.Id.ValueString() == deviceId {
													for _, origVar := range origDevice.Variables {
														if origVar.Name.ValueString() == varName && !origVar.Value.IsNull() {
															cItem.Value = origVar.Value
															break
														}
													}
													break
												}
											}
										}
									}
								}
							} else {
								cItem.ListValue = types.ListNull(types.StringType)
								cItem.Value = types.StringNull()
							}
							data.Devices[i].Variables = append(data.Devices[i].Variables, cItem)
							return true
						})
					} else {
						if len(data.Devices[i].Variables) > 0 {
							data.Devices[i].Variables = []ConfigurationGroupDevicesDevicesVariables{}
						}
					}
					break
				}
			}
			return true
		})
	}
}

func (data *ConfigurationGroupDevices) updateTfAttributes(ctx context.Context, state *ConfigurationGroupDevices) {
	for i := range data.Devices {
		dataKeys := [...]string{fmt.Sprintf("%v", data.Devices[i].Id.ValueString())}
		stateIndex := -1
		for j := range state.Devices {
			stateKeys := [...]string{fmt.Sprintf("%v", state.Devices[j].Id.ValueString())}
			if dataKeys == stateKeys {
				stateIndex = j
				break
			}
		}
		if stateIndex > -1 {
			data.Devices[i].Deploy = state.Devices[stateIndex].Deploy
		} else {
			data.Devices[i].Deploy = types.BoolNull()
		}
	}
}

func (data ConfigurationGroupDevices) hasConfigGroupDeviceVariables(ctx context.Context) bool {
	for _, device := range data.Devices {
		if len(device.Variables) > 0 {
			return true
		}
	}
	return false
}

func (data ConfigurationGroupDevices) getUpdatedDevices(ctx context.Context, state *ConfigurationGroupDevices) []string {
	updatedDevices := make([]string, 0)
	for _, device := range data.Devices {
		for _, stateDevice := range state.Devices {
			if device.Id.ValueString() == stateDevice.Id.ValueString() {
				for _, variable := range device.Variables {
					found := false
					for _, stateVariable := range stateDevice.Variables {
						if variable.Name.ValueString() == stateVariable.Name.ValueString() {
							found = true
							if variable.Value.ValueString() != stateVariable.Value.ValueString() {
								if !slices.Contains(updatedDevices, device.Id.ValueString()) {
									updatedDevices = append(updatedDevices, device.Id.ValueString())
								}
							}
							if variable.ListValue.String() != stateVariable.ListValue.String() {
								if !slices.Contains(updatedDevices, device.Id.ValueString()) {
									updatedDevices = append(updatedDevices, device.Id.ValueString())
								}
							}
						}
					}
					if !found {
						if !slices.Contains(updatedDevices, device.Id.ValueString()) {
							updatedDevices = append(updatedDevices, device.Id.ValueString())
						}
					}
				}
				for _, stateVariable := range stateDevice.Variables {
					found := false
					for _, variable := range device.Variables {
						if variable.Name.ValueString() == stateVariable.Name.ValueString() {
							found = true
						}
					}
					if !found {
						if !slices.Contains(updatedDevices, device.Id.ValueString()) {
							updatedDevices = append(updatedDevices, device.Id.ValueString())
						}
					}
				}
			}
		}
	}
	return updatedDevices
}

func (data *ConfigurationGroupDevices) processImport(ctx context.Context) {
	for i := range data.Devices {
		data.Devices[i].Deploy = types.BoolValue(true)
	}
}

// hasDeviceVariable reports whether data sets the variable name of device deviceId; data may be nil.
func (data *ConfigurationGroupDevices) hasDeviceVariable(deviceId, name string) bool {
	if data == nil {
		return false
	}
	for _, device := range data.Devices {
		if device.Id.ValueString() == deviceId {
			for _, variable := range device.Variables {
				if variable.Name.ValueString() == name {
					return !variable.Value.IsNull() || !variable.ListValue.IsNull()
				}
			}
		}
	}
	return false
}
