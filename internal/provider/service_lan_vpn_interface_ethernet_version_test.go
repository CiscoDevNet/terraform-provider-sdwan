package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

// The toBody and fromBody functions of this resource are maintained by hand, so the
// version gates of the variables added for SD-WAN Manager 20.18.5 are covered here.
func TestServiceLANVPNInterfaceEthernetVersion(t *testing.T) {
	const aclID = "1b270f6d-479b-47e3-ab0b-51bc6811a303"
	tests := []struct {
		name          string
		manager       string
		aclGlobal     types.String
		aclVariable   types.String
		tlocGlobal    types.Int64
		tlocVariable  types.String
		wantACLOption string
		wantACLValue  string
		wantTlocOpt   string
		wantTlocValue string
	}{
		{"old-global", "20.15.4", types.StringValue(aclID), types.StringNull(), types.Int64Value(100), types.StringNull(), "global", aclID, "global", "100"},
		{"new-global", "20.18.5", types.StringValue(aclID), types.StringNull(), types.Int64Value(100), types.StringNull(), "global", aclID, "global", "100"},
		{"old-variable", "20.15.4", types.StringNull(), types.StringValue("{{acl}}"), types.Int64Null(), types.StringValue("{{tloc}}"), "", "", "", ""},
		{"new-variable", "20.18.5", types.StringNull(), types.StringValue("{{acl}}"), types.Int64Null(), types.StringValue("{{tloc}}"), "variable", "{{acl}}", "variable", "{{tloc}}"},
		{"old-unset", "20.15.4", types.StringNull(), types.StringNull(), types.Int64Null(), types.StringNull(), "", "", "default", ""},
		{"new-unset", "20.18.5", types.StringNull(), types.StringNull(), types.Int64Null(), types.StringNull(), "", "", "default", ""},
	}

	acls := []string{"ipv4AclEgress", "ipv4AclIngress", "ipv6AclEgress", "ipv6AclIngress"}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ver := version.Must(version.NewVersion(tt.manager))
			data := ServiceLANVPNInterfaceEthernet{
				AclIpv4EgressPolicyId: tt.aclGlobal, AclIpv4EgressPolicyIdVariable: tt.aclVariable,
				AclIpv4IngressPolicyId: tt.aclGlobal, AclIpv4IngressPolicyIdVariable: tt.aclVariable,
				AclIpv6EgressPolicyId: tt.aclGlobal, AclIpv6EgressPolicyIdVariable: tt.aclVariable,
				AclIpv6IngressPolicyId: tt.aclGlobal, AclIpv6IngressPolicyIdVariable: tt.aclVariable,
				Ipv4Vrrps: []ServiceLANVPNInterfaceEthernetIpv4Vrrps{
					{TlocPrefChangeValue: tt.tlocGlobal, TlocPrefChangeValueVariable: tt.tlocVariable},
				},
			}
			body := data.toBody(context.Background(), ver)

			for _, acl := range acls {
				ref := gjson.Get(body, "data.aclQos."+acl+".refId")
				if got := ref.Get("optionType").String(); got != tt.wantACLOption {
					t.Errorf("%s optionType = %q, want %q", acl, got, tt.wantACLOption)
				}
				if got := ref.Get("value").String(); got != tt.wantACLValue {
					t.Errorf("%s value = %q, want %q", acl, got, tt.wantACLValue)
				}
			}

			tloc := gjson.Get(body, "data.vrrp.0.tlocPrefChangeValue")
			if got := tloc.Get("optionType").String(); got != tt.wantTlocOpt {
				t.Errorf("tlocPrefChangeValue optionType = %q, want %q", got, tt.wantTlocOpt)
			}
			if got := tloc.Get("value").String(); got != tt.wantTlocValue {
				t.Errorf("tlocPrefChangeValue value = %q, want %q", got, tt.wantTlocValue)
			}
		})
	}
}

func TestServiceLANVPNInterfaceEthernetVariablesFromBody(t *testing.T) {
	res := gjson.Parse(`{"payload":{"data":{
		"aclQos":{
			"ipv4AclEgress":{"refId":{"optionType":"variable","value":"{{acl_v4_eg}}"}},
			"ipv4AclIngress":{"refId":{"optionType":"global","value":"1b270f6d-479b-47e3-ab0b-51bc6811a303"}},
			"ipv6AclEgress":{"refId":{"optionType":"variable","value":"{{acl_v6_eg}}"}}
		},
		"vrrp":[{"tlocPrefChangeValue":{"optionType":"variable","value":"{{tloc}}"}}]
	}}}`)

	var data ServiceLANVPNInterfaceEthernet
	data.fromBody(context.Background(), res, true)

	checks := []struct {
		name string
		got  types.String
		want types.String
	}{
		{"acl_ipv4_egress_policy_id_variable", data.AclIpv4EgressPolicyIdVariable, types.StringValue("{{acl_v4_eg}}")},
		{"acl_ipv4_egress_policy_id", data.AclIpv4EgressPolicyId, types.StringNull()},
		{"acl_ipv4_ingress_policy_id", data.AclIpv4IngressPolicyId, types.StringValue("1b270f6d-479b-47e3-ab0b-51bc6811a303")},
		{"acl_ipv4_ingress_policy_id_variable", data.AclIpv4IngressPolicyIdVariable, types.StringNull()},
		{"acl_ipv6_egress_policy_id_variable", data.AclIpv6EgressPolicyIdVariable, types.StringValue("{{acl_v6_eg}}")},
		{"acl_ipv6_ingress_policy_id", data.AclIpv6IngressPolicyId, types.StringNull()},
		{"acl_ipv6_ingress_policy_id_variable", data.AclIpv6IngressPolicyIdVariable, types.StringNull()},
	}
	for _, c := range checks {
		if !c.got.Equal(c.want) {
			t.Errorf("%s = %s, want %s", c.name, c.got, c.want)
		}
	}

	if len(data.Ipv4Vrrps) != 1 {
		t.Fatalf("ipv4_vrrps has %d items, want 1", len(data.Ipv4Vrrps))
	}
	if got := data.Ipv4Vrrps[0].TlocPrefChangeValueVariable; !got.Equal(types.StringValue("{{tloc}}")) {
		t.Errorf("tloc_pref_change_value_variable = %s, want \"{{tloc}}\"", got)
	}
	if got := data.Ipv4Vrrps[0].TlocPrefChangeValue; !got.IsNull() {
		t.Errorf("tloc_pref_change_value = %s, want null", got)
	}
}
