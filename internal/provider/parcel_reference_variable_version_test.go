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
	"testing"

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

// Parcel references (refId), such as route policies, accept a device variable from SD-WAN Manager 20.18.5. On older
// Managers the variable must not be sent; the global ID is sent on every version.
func TestParcelReferenceVariableVersion(t *testing.T) {
	tests := []struct {
		name       string
		manager    string
		global     types.String
		variable   types.String
		wantOption string
		wantValue  string
	}{
		{"old-global", "20.15.4", types.StringValue("policy-id"), types.StringNull(), "global", "policy-id"},
		{"new-global", "20.18.5", types.StringValue("policy-id"), types.StringNull(), "global", "policy-id"},
		{"old-variable", "20.15.4", types.StringNull(), types.StringValue("{{policy}}"), "", ""},
		{"new-variable", "20.18.5", types.StringNull(), types.StringValue("{{policy}}"), "variable", "{{policy}}"},
		{"old-unset", "20.15.4", types.StringNull(), types.StringNull(), "", ""},
		{"new-unset", "20.18.5", types.StringNull(), types.StringNull(), "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ver := version.Must(version.NewVersion(tt.manager))
			ctx := context.Background()
			g, v := tt.global, tt.variable
			ospfRedistribute := "data.redistribute.0.routePolicy.refId"
			bgpPaths := []string{
				"data.neighbor.0.addressFamily.0.inRoutePolicy.refId",
				"data.neighbor.0.addressFamily.0.outRoutePolicy.refId",
				"data.ipv6Neighbor.0.addressFamily.0.inRoutePolicy.refId",
				"data.ipv6Neighbor.0.addressFamily.0.outRoutePolicy.refId",
				"data.addressFamily.name.refId",
				"data.addressFamily.redistribute.0.routePolicy.refId",
				"data.ipv6AddressFamily.name.refId",
				"data.ipv6AddressFamily.redistribute.0.routePolicy.refId",
			}
			bodies := []struct {
				name  string
				body  string
				paths []string
			}{
				{"service-ospf", (ServiceRoutingOSPF{
					RoutePolicyId: g, RoutePolicyIdVariable: v,
					Redistributes: []ServiceRoutingOSPFRedistributes{{RoutePolicyId: g, RoutePolicyIdVariable: v}},
				}).toBody(ctx, ver), []string{"data.routePolicy.refId", ospfRedistribute}},
				{"service-ospfv3-ipv4", (ServiceRoutingOSPFv3IPv4{
					RoutePolicyId: g, RoutePolicyIdVariable: v,
					Redistributes: []ServiceRoutingOSPFv3IPv4Redistributes{{RoutePolicyId: g, RoutePolicyIdVariable: v}},
				}).toBody(ctx, ver), []string{"data.advanced.policyName.refId", ospfRedistribute}},
				{"service-ospfv3-ipv6", (ServiceRoutingOSPFv3IPv6{
					RoutePolicyId: g, RoutePolicyIdVariable: v,
					Redistributes: []ServiceRoutingOSPFv3IPv6Redistributes{{RoutePolicyId: g, RoutePolicyIdVariable: v}},
				}).toBody(ctx, ver), []string{"data.advanced.policyName.refId", ospfRedistribute}},
				{"transport-ospf", (TransportRoutingOSPF{
					RoutePolicyId: g, RoutePolicyIdVariable: v,
					Redistributes: []TransportRoutingOSPFRedistributes{{RoutePolicyId: g, RoutePolicyIdVariable: v}},
				}).toBody(ctx, ver), []string{"data.routePolicy.refId", ospfRedistribute}},
				{"transport-ospfv3-ipv4", (TransportRoutingOSPFv3IPv4{
					RoutePolicyId: g, RoutePolicyIdVariable: v,
					Redistributes: []TransportRoutingOSPFv3IPv4Redistributes{{RoutePolicyId: g, RoutePolicyIdVariable: v}},
				}).toBody(ctx, ver), []string{"data.advanced.policyName.refId", ospfRedistribute}},
				{"transport-ospfv3-ipv6", (TransportRoutingOSPFv3IPv6{
					RoutePolicyId: g, RoutePolicyIdVariable: v,
					Redistributes: []TransportRoutingOSPFv3IPv6Redistributes{{RoutePolicyId: g, RoutePolicyIdVariable: v}},
				}).toBody(ctx, ver), []string{"data.advanced.policyName.refId", ospfRedistribute}},
				{"service-bgp", (ServiceRoutingBGP{
					Ipv4Neighbors: []ServiceRoutingBGPIpv4Neighbors{{AddressFamilies: []ServiceRoutingBGPIpv4NeighborsAddressFamilies{{
						InRoutePolicyId: g, InRoutePolicyIdVariable: v, OutRoutePolicyId: g, OutRoutePolicyIdVariable: v}}}},
					Ipv6Neighbors: []ServiceRoutingBGPIpv6Neighbors{{AddressFamilies: []ServiceRoutingBGPIpv6NeighborsAddressFamilies{{
						InRoutePolicyId: g, InRoutePolicyIdVariable: v, OutRoutePolicyId: g, OutRoutePolicyIdVariable: v}}}},
					Ipv4TableMapRoutePolicyId: g, Ipv4TableMapRoutePolicyIdVariable: v,
					Ipv4Redistributes:         []ServiceRoutingBGPIpv4Redistributes{{RoutePolicyId: g, RoutePolicyIdVariable: v}},
					Ipv6TableMapRoutePolicyId: g, Ipv6TableMapRoutePolicyIdVariable: v,
					Ipv6Redistributes: []ServiceRoutingBGPIpv6Redistributes{{RoutePolicyId: g, RoutePolicyIdVariable: v}},
				}).toBody(ctx, ver), bgpPaths},
				{"transport-bgp", (TransportRoutingBGP{
					Ipv4Neighbors: []TransportRoutingBGPIpv4Neighbors{{AddressFamilies: []TransportRoutingBGPIpv4NeighborsAddressFamilies{{
						InRoutePolicyId: g, InRoutePolicyIdVariable: v, OutRoutePolicyId: g, OutRoutePolicyIdVariable: v}}}},
					Ipv6Neighbors: []TransportRoutingBGPIpv6Neighbors{{AddressFamilies: []TransportRoutingBGPIpv6NeighborsAddressFamilies{{
						InRoutePolicyId: g, InRoutePolicyIdVariable: v, OutRoutePolicyId: g, OutRoutePolicyIdVariable: v}}}},
					Ipv4TableMapRoutePolicyId: g, Ipv4TableMapRoutePolicyIdVariable: v,
					Ipv4Redistributes:         []TransportRoutingBGPIpv4Redistributes{{RoutePolicyId: g, RoutePolicyIdVariable: v}},
					Ipv6TableMapRoutePolicyId: g, Ipv6TableMapRoutePolicyIdVariable: v,
					Ipv6Redistributes: []TransportRoutingBGPIpv6Redistributes{{RoutePolicyId: g, RoutePolicyIdVariable: v}},
				}).toBody(ctx, ver), bgpPaths},
				{"service-eigrp", (ServiceRoutingEIGRP{
					RoutePolicyId: g, RoutePolicyIdVariable: v,
					Redistributes: []ServiceRoutingEIGRPRedistributes{{RoutePolicyId: g, RoutePolicyIdVariable: v}},
				}).toBody(ctx, ver), []string{"data.tableMap.name.refId", "data.addressFamily.redistribute.0.routePolicy.refId"}},
				{"service-lan-vpn", (ServiceLANVPN{
					AdvertiseOmpIpv4s: []ServiceLANVPNAdvertiseOmpIpv4s{{RoutePolicyId: g, RoutePolicyIdVariable: v}},
					AdvertiseOmpIpv6s: []ServiceLANVPNAdvertiseOmpIpv6s{{RoutePolicyId: g, RoutePolicyIdVariable: v}},
					RouteLeakFromGlobalVpns: []ServiceLANVPNRouteLeakFromGlobalVpns{{RoutePolicyId: g, RoutePolicyIdVariable: v,
						Redistributions: []ServiceLANVPNRouteLeakFromGlobalVpnsRedistributions{{RedistributionPolicyId: g, RedistributionPolicyIdVariable: v}}}},
					RouteLeakToGlobalVpns: []ServiceLANVPNRouteLeakToGlobalVpns{{RoutePolicyId: g, RoutePolicyIdVariable: v,
						Redistributions: []ServiceLANVPNRouteLeakToGlobalVpnsRedistributions{{RedistributionPolicyId: g, RedistributionPolicyIdVariable: v}}}},
					RouteLeakFromOtherServices: []ServiceLANVPNRouteLeakFromOtherServices{{RoutePolicyId: g, RoutePolicyIdVariable: v,
						Redistributions: []ServiceLANVPNRouteLeakFromOtherServicesRedistributions{{RedistributionPolicyId: g, RedistributionPolicyIdVariable: v}}}},
				}).toBody(ctx, ver), []string{
					"data.ompAdvertiseIp4.0.routePolicy.refId",
					"data.ompAdvertiseIpv6.0.routePolicy.refId",
					"data.routeLeakFromGlobal.0.routePolicy.refId",
					"data.routeLeakFromGlobal.0.redistributeToProtocol.0.policy.refId",
					"data.routeLeakFromService.0.routePolicy.refId",
					"data.routeLeakFromService.0.redistributeToProtocol.0.policy.refId",
					"data.routeLeakBetweenServices.0.routePolicy.refId",
					"data.routeLeakBetweenServices.0.redistributeToProtocol.0.policy.refId",
				}},
			}
			for _, body := range bodies {
				t.Run(body.name, func(t *testing.T) {
					for _, path := range body.paths {
						option := gjson.Get(body.body, path+".optionType")
						value := gjson.Get(body.body, path+".value")
						if tt.wantOption == "" {
							if option.Exists() || value.Exists() {
								t.Errorf("%s unexpectedly present: %s", path, gjson.Get(body.body, path).Raw)
							}
						} else if option.String() != tt.wantOption || value.String() != tt.wantValue {
							t.Errorf("%s: got option %q, value %q; want %q, %q", path, option.String(), value.String(), tt.wantOption, tt.wantValue)
						}
					}
				})
			}
		})
	}
}
