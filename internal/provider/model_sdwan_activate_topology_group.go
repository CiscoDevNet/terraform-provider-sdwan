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
	"net/url"

	"github.com/CiscoDevNet/terraform-provider-sdwan/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-sdwan"
)

type ActivateTopologyGroup struct {
	Id              types.String `tfsdk:"id"`
	FeatureVersions types.List   `tfsdk:"feature_versions"`
	DeployedVersion types.Int64  `tfsdk:"deployed_version"`
}

func (data ActivateTopologyGroup) getPath() string {
	return "/v1/topology-group/"
}

func (data *ActivateTopologyGroup) activateTopologyGroup(ctx context.Context, client *sdwan.Client, taskTimeout *int64) error {
	res, err := client.Post("/v1/topology-group/"+data.Id.ValueString()+"/device/deploy", "{}")
	if err != nil {
		return err
	}
	actionId := res.Get("parentTaskId").String()
	err, _ = helpers.WaitForActionToComplete(ctx, client, actionId, taskTimeout)
	if err != nil {
		return err
	}

	// Re-GET the group to capture the settled server-side version for drift detection.
	getRes, err := client.Get(data.getPath() + url.QueryEscape(data.Id.ValueString()))
	if err != nil {
		return err
	}
	data.DeployedVersion = types.Int64Value(getRes.Get("version").Int())
	return nil
}

func (data ActivateTopologyGroup) deactivateTopologyGroup(ctx context.Context, client *sdwan.Client, taskTimeout *int64) error {
	res, err := client.Post("/v1/topology-group/"+data.Id.ValueString()+"/device/deploy", `{"deactivateTopology":true}`)
	if err != nil {
		return err
	}
	actionId := res.Get("parentTaskId").String()
	err, _ = helpers.WaitForActionToComplete(ctx, client, actionId, taskTimeout)
	if err != nil {
		return err
	}
	return nil
}

func (data *ActivateTopologyGroup) processImport(ctx context.Context, serverVersion types.Int64) {
	// Keep feature_versions null on import (cosmetic diff, like config/policy groups).
	// Set deployed_version to the live server version so the Update gate can detect
	// the group is already in sync and skip a needless re-activation.
	data.FeatureVersions = types.ListNull(types.StringType)
	data.DeployedVersion = serverVersion
}

func (data ActivateTopologyGroup) hasFeatureVersionChanges(ctx context.Context, state *ActivateTopologyGroup) bool {
	// Compare the elements as framework values: an entry is null while a resource has no recorded
	// version (e.g. imported, not updated yet). Converting to []string fails on a null entry and
	// returns an empty slice, which made two lists with nulls look equal and hid a real change.
	var planValues, stateValues []types.String
	if data.FeatureVersions.ElementsAs(ctx, &planValues, false).HasError() || state.FeatureVersions.ElementsAs(ctx, &stateValues, false).HasError() {
		return true
	}
	if len(planValues) != len(stateValues) {
		return true
	}
	for i := range planValues {
		if !planValues[i].Equal(stateValues[i]) {
			return true
		}
	}
	return false
}
