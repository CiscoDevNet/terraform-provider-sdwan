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
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"

	"github.com/CiscoDevNet/terraform-provider-sdwan/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tidwall/gjson"
)

// referenceLookupError is a failure to read the Manager while resolving reference variables, as
// opposed to a variable value that can't be resolved.
type referenceLookupError struct{ err error }

func (e referenceLookupError) Error() string { return e.err.Error() }
func (e referenceLookupError) Unwrap() error { return e.err }

// referenceResolver reads the profiles of the configuration group, the parcels that can hold
// reference variables (helpers.ReferenceVariableSources) and the parcels those variables reference.
func (r *ConfigurationGroupDevicesResource) referenceResolver(ctx context.Context, configGroupId string) (*helpers.ReferenceResolver, error) {
	res, err := r.client.Get("/v1/config-group/" + url.QueryEscape(configGroupId))
	if err != nil {
		return nil, referenceLookupError{fmt.Errorf("failed to retrieve configuration group: %s, %s", err, res.String())}
	}
	resolver := helpers.NewReferenceResolver()
	var sources []helpers.ReferenceSource
	for _, profile := range res.Get("profiles").Array() {
		profileType, profileId, profileName := profile.Get("type").String(), profile.Get("id").String(), profile.Get("name").String()
		endpoints := helpers.ReferenceVariableSources[profileType]
		for _, endpoint := range slices.Sorted(maps.Keys(endpoints)) {
			path := fmt.Sprintf("/v1/feature-profile/sdwan/%s/%s/%s", profileType, url.QueryEscape(profileId), endpoint)
			list, err := r.client.Get(path)
			if helpers.IsNotFound(err) {
				// A feature this Manager version doesn't have holds no references.
				tflog.Debug(ctx, fmt.Sprintf("%s: %s not found, skipped for reference variables", configGroupId, path))
				continue
			} else if err != nil {
				return nil, referenceLookupError{fmt.Errorf("failed to retrieve %s: %s, %s", path, err, list.String())}
			}
			keys := endpoints[endpoint]
			list.Get("data").ForEach(func(_, parcel gjson.Result) bool {
				for _, source := range resolver.AddVariables(profileType, profileId, profileName, keys, parcel.Get("payload")) {
					if !slices.Contains(sources, source) {
						sources = append(sources, source)
					}
				}
				return true
			})
		}
	}
	for _, source := range sources {
		path := fmt.Sprintf("/v1/feature-profile/sdwan/%s/%s/%s", source.ProfileType, url.QueryEscape(source.ProfileId), source.Target)
		list, err := r.client.Get(path)
		if err != nil {
			return nil, referenceLookupError{fmt.Errorf("failed to retrieve %s: %s, %s", path, err, list.String())}
		}
		resolver.AddParcels(source, list)
	}
	tflog.Debug(ctx, fmt.Sprintf("%s: reference variables resolved in %d profile parcel lists", configGroupId, len(sources)))
	return resolver, nil
}

// withReferenceIDs returns a copy of data where the values of reference variables, the names of
// the referenced parcels, are replaced by their IDs, as the Manager requires. Managers before
// SD-WAN Manager 20.18.5 have no reference variables, so nothing is read and data is returned as is.
func (r *ConfigurationGroupDevicesResource) withReferenceIDs(ctx context.Context, data ConfigurationGroupDevices) (ConfigurationGroupDevices, error) {
	if !helpers.SupportsReferenceVariables(r.client.ManagerVersion) {
		return data, nil
	}
	resolver, err := r.referenceResolver(ctx, data.ConfigurationGroupId.ValueString())
	if err != nil {
		return data, err
	}
	out := data
	out.Devices = make([]ConfigurationGroupDevicesDevices, len(data.Devices))
	var errs []error
	for i, device := range data.Devices {
		device.Variables = slices.Clone(device.Variables)
		for j, variable := range device.Variables {
			if variable.Value.IsNull() || variable.Value.IsUnknown() {
				continue
			}
			id, err := resolver.ToID(variable.Name.ValueString(), variable.Value.ValueString())
			if err != nil {
				errs = append(errs, fmt.Errorf("device %s: %w", device.Id.ValueString(), err))
				continue
			}
			device.Variables[j].Value = types.StringValue(id)
		}
		out.Devices[i] = device
	}
	return out, errors.Join(errs...)
}

// withReferenceNames replaces in data, read from the Manager, the IDs of reference variables by
// the names of the referenced parcels. A value is replaced only when it differs from the value in
// original, so a configured ID is kept.
func (r *ConfigurationGroupDevicesResource) withReferenceNames(ctx context.Context, data *ConfigurationGroupDevices, original *ConfigurationGroupDevices) error {
	originalValue := func(deviceId, name string) string {
		if original == nil {
			return ""
		}
		for _, device := range original.Devices {
			if device.Id.ValueString() == deviceId {
				for _, variable := range device.Variables {
					if variable.Name.ValueString() == name {
						return variable.Value.ValueString()
					}
				}
			}
		}
		return ""
	}
	needsName := func(device ConfigurationGroupDevicesDevices, variable ConfigurationGroupDevicesDevicesVariables) bool {
		value := variable.Value.ValueString()
		return helpers.IsUUID(value) && value != originalValue(device.Id.ValueString(), variable.Name.ValueString())
	}

	if !helpers.SupportsReferenceVariables(r.client.ManagerVersion) {
		return nil
	}
	// Only build the resolver when a value can be an ID to convert.
	found := false
	for _, device := range data.Devices {
		for _, variable := range device.Variables {
			if needsName(device, variable) {
				found = true
			}
		}
	}
	if !found {
		return nil
	}
	resolver, err := r.referenceResolver(ctx, data.ConfigurationGroupId.ValueString())
	if err != nil {
		return err
	}
	for i, device := range data.Devices {
		for j, variable := range device.Variables {
			if needsName(device, variable) {
				data.Devices[i].Variables[j].Value = types.StringValue(resolver.ToName(variable.Name.ValueString(), variable.Value.ValueString()))
			}
		}
	}
	return nil
}

// addReferenceVariablesError reports a failure of withReferenceIDs: a Manager read failure as a
// client error, a value that can't be resolved as invalid device variables.
func addReferenceVariablesError(diags *diag.Diagnostics, err error) {
	var lookup referenceLookupError
	if errors.As(err, &lookup) {
		diags.AddError("Client Error", fmt.Sprintf("Failed to read the route policies referenced by device variables: %s", err))
		return
	}
	diags.AddError("Invalid Device Variables", fmt.Sprintf("Failed to resolve reference device variables: %s", err))
}
