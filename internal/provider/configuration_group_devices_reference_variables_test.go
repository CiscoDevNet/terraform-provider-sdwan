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
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-sdwan"
)

// Before SD-WAN Manager 20.18.5 there are no reference variables: values are sent as configured and
// the Manager is not read (the client has no URL, so any request would fail).
func TestReferenceVariablesSkippedBefore20185(t *testing.T) {
	r := &ConfigurationGroupDevicesResource{client: &sdwan.Client{ManagerVersion: "20.15.4"}}
	data := ConfigurationGroupDevices{
		ConfigurationGroupId: types.StringValue("cg-id"),
		Devices: []ConfigurationGroupDevicesDevices{{
			Id:        types.StringValue("C8K-1"),
			Variables: []ConfigurationGroupDevicesDevicesVariables{{Name: types.StringValue("rp"), Value: types.StringValue("RP1")}},
		}},
	}
	out, err := r.withReferenceIDs(context.Background(), data)
	if err != nil || out.Devices[0].Variables[0].Value.ValueString() != "RP1" {
		t.Errorf("withReferenceIDs: got %v, %v; want the value unchanged and no error", out.Devices[0].Variables[0].Value, err)
	}
	read := data
	read.Devices[0].Variables[0].Value = types.StringValue("f4db4e1e-093e-4ca9-8faa-df32ec26b384")
	if err := r.withReferenceNames(context.Background(), &read, &data); err != nil {
		t.Errorf("withReferenceNames: got %v, want no error", err)
	}
}

func TestAddReferenceVariablesError(t *testing.T) {
	cases := []struct {
		err   error
		title string
	}{
		{referenceLookupError{errors.New("HTTP Request failed: StatusCode 403")}, "Client Error"},
		{errors.New(`device C8K-1: device variable "rp" has value "X", which is not a route-policy`), "Invalid Device Variables"},
	}
	for _, c := range cases {
		var diags diag.Diagnostics
		addReferenceVariablesError(&diags, c.err)
		if len(diags) != 1 || diags[0].Summary() != c.title {
			t.Errorf("%v: got %v, want one error titled %q", c.err, diags, c.title)
		}
	}
}
