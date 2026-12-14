package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

// The toBody and fromBody functions of this resource are maintained by hand, so the
// version gates of the ACL variables added for SD-WAN Manager 20.18.5 are covered here.
func TestTransportWANVPNInterfaceEthernetVersion(t *testing.T) {
	const aclID = "1b270f6d-479b-47e3-ab0b-51bc6811a303"
	tests := []struct {
		name       string
		manager    string
		global     types.String
		variable   types.String
		wantOption string
		wantValue  string
	}{
		{"old-global", "20.15.4", types.StringValue(aclID), types.StringNull(), "global", aclID},
		{"new-global", "20.18.5", types.StringValue(aclID), types.StringNull(), "global", aclID},
		{"old-variable", "20.15.4", types.StringNull(), types.StringValue("{{acl}}"), "", ""},
		{"new-variable", "20.18.5", types.StringNull(), types.StringValue("{{acl}}"), "variable", "{{acl}}"},
		{"old-unset", "20.15.4", types.StringNull(), types.StringNull(), "", ""},
		{"new-unset", "20.18.5", types.StringNull(), types.StringNull(), "", ""},
	}

	acls := []string{"ipv4AclEgress", "ipv4AclIngress", "ipv6AclEgress", "ipv6AclIngress"}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ver := version.Must(version.NewVersion(tt.manager))
			data := TransportWANVPNInterfaceEthernet{
				AclIpv4EgressFeatureId: tt.global, AclIpv4EgressFeatureIdVariable: tt.variable,
				AclIpv4IngressFeatureId: tt.global, AclIpv4IngressFeatureIdVariable: tt.variable,
				AclIpv6EgressFeatureId: tt.global, AclIpv6EgressFeatureIdVariable: tt.variable,
				AclIpv6IngressFeatureId: tt.global, AclIpv6IngressFeatureIdVariable: tt.variable,
			}
			body := data.toBody(context.Background(), ver)

			for _, acl := range acls {
				ref := gjson.Get(body, "data.aclQos."+acl+".refId")
				if got := ref.Get("optionType").String(); got != tt.wantOption {
					t.Errorf("%s optionType = %q, want %q", acl, got, tt.wantOption)
				}
				if got := ref.Get("value").String(); got != tt.wantValue {
					t.Errorf("%s value = %q, want %q", acl, got, tt.wantValue)
				}
			}
		})
	}
}

func TestTransportWANVPNInterfaceEthernetVariablesFromBody(t *testing.T) {
	res := gjson.Parse(`{"payload":{"data":{
		"aclQos":{
			"ipv4AclEgress":{"refId":{"optionType":"variable","value":"{{acl_v4_eg}}"}},
			"ipv4AclIngress":{"refId":{"optionType":"global","value":"1b270f6d-479b-47e3-ab0b-51bc6811a303"}},
			"ipv6AclEgress":{"refId":{"optionType":"variable","value":"{{acl_v6_eg}}"}}
		}
	}}}`)

	var data TransportWANVPNInterfaceEthernet
	data.fromBody(context.Background(), res, true)

	checks := []struct {
		name string
		got  types.String
		want types.String
	}{
		{"acl_ipv4_egress_feature_id_variable", data.AclIpv4EgressFeatureIdVariable, types.StringValue("{{acl_v4_eg}}")},
		{"acl_ipv4_egress_feature_id", data.AclIpv4EgressFeatureId, types.StringNull()},
		{"acl_ipv4_ingress_feature_id", data.AclIpv4IngressFeatureId, types.StringValue("1b270f6d-479b-47e3-ab0b-51bc6811a303")},
		{"acl_ipv4_ingress_feature_id_variable", data.AclIpv4IngressFeatureIdVariable, types.StringNull()},
		{"acl_ipv6_egress_feature_id_variable", data.AclIpv6EgressFeatureIdVariable, types.StringValue("{{acl_v6_eg}}")},
		{"acl_ipv6_ingress_feature_id", data.AclIpv6IngressFeatureId, types.StringNull()},
		{"acl_ipv6_ingress_feature_id_variable", data.AclIpv6IngressFeatureIdVariable, types.StringNull()},
	}
	for _, c := range checks {
		if !c.got.Equal(c.want) {
			t.Errorf("%s = %s, want %s", c.name, c.got, c.want)
		}
	}
}
