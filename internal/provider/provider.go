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

// Section below is generated&owned by "gen/generator.go". //template:begin provider
import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/go-sdwan"
)

// SdwanProvider defines the provider implementation.
type SdwanProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// SdwanProviderModel describes the provider data model.
type SdwanProviderModel struct {
	Username          types.String `tfsdk:"username"`
	Password          types.String `tfsdk:"password"`
	URL               types.String `tfsdk:"url"`
	APIToken          types.String `tfsdk:"api_token"`
	Insecure          types.Bool   `tfsdk:"insecure"`
	Retries           types.Int64  `tfsdk:"retries"`
	TaskTimeout       types.Int64  `tfsdk:"task_timeout"`
	DeployOnOutOfDate types.Bool   `tfsdk:"deploy_on_out_of_date"`
}

// SdwanProviderData describes the data maintained by the provider.
type SdwanProviderData struct {
	Client            *sdwan.Client
	UpdateMutex       *sync.Mutex
	TaskTimeout       *int64
	DeployOnOutOfDate bool
}

// Metadata returns the provider type name.
func (p *SdwanProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "sdwan"
	resp.Version = p.version
}

func (p *SdwanProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"username": schema.StringAttribute{
				MarkdownDescription: "Username for the SD-WAN Manager account. This can also be set as the `SDWAN_USERNAME` environment variable.",
				Optional:            true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "Password for the SD-WAN Manager account. This can also be set as the `SDWAN_PASSWORD` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "URL of the Cisco SD-WAN Manager device. This can also be set as the `SDWAN_URL` environment variable.",
				Optional:            true,
			},
			"api_token": schema.StringAttribute{
				MarkdownDescription: "API Token for the SD-WAN Manager. Can be used instead of username and password. This can also be set as the `SDWAN_API_TOKEN` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"insecure": schema.BoolAttribute{
				MarkdownDescription: "Allow insecure HTTPS client. This can also be set as the `SDWAN_INSECURE` environment variable. Defaults to `true`.",
				Optional:            true,
			},
			"retries": schema.Int64Attribute{
				MarkdownDescription: "Number of retries for REST API calls. This can also be set as the `SDWAN_RETRIES` environment variable. Defaults to `3`.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(0, 9),
				},
			},
			"task_timeout": schema.Int64Attribute{
				MarkdownDescription: "Timeout in seconds for asynchronous tasks. This can also be set as the `SDWAN_TASK_TIMEOUT` environment variable. Defaults to `1500`.",
				Optional:            true,
			},
			"deploy_on_out_of_date": schema.BoolAttribute{
				MarkdownDescription: "When enabled, Terraform will detect when a configuration group or policy group device is out of date during refresh and trigger a re-deploy on next apply. This can also be set as the `SDWAN_DEPLOY_ON_OUT_OF_DATE` environment variable. Defaults to `true`.",
				Optional:            true,
			},
		},
	}
}

func (p *SdwanProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// Set the default log level to debug
	slog.SetLogLoggerLevel(slog.LevelDebug)

	// Retrieve provider data from configuration
	var config SdwanProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Resolve API token
	var apiToken string
	if config.APIToken.IsUnknown() {
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as api_token",
		)
		return
	}

	if config.APIToken.IsNull() {
		apiToken = os.Getenv("SDWAN_API_TOKEN")
	} else {
		apiToken = config.APIToken.ValueString()
	}

	// Resolve username
	var username string
	if config.Username.IsUnknown() {
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as username",
		)
		return
	}

	if config.Username.IsNull() {
		username = os.Getenv("SDWAN_USERNAME")
	} else {
		username = config.Username.ValueString()
	}

	// Resolve password
	var password string
	if config.Password.IsUnknown() {
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as password",
		)
		return
	}

	if config.Password.IsNull() {
		password = os.Getenv("SDWAN_PASSWORD")
	} else {
		password = config.Password.ValueString()
	}

	// Validate that either api_token or username+password is provided
	if apiToken == "" && (username == "" || password == "") {
		resp.Diagnostics.AddError(
			"Unable to create client",
			"Either 'api_token' or both 'username' and 'password' must be provided.",
		)
		return
	}

	// User must provide a URL to the provider
	var url string
	if config.URL.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as url",
		)
		return
	}

	if config.URL.IsNull() {
		url = os.Getenv("SDWAN_URL")
	} else {
		url = config.URL.ValueString()
	}

	if url == "" {
		// Error vs warning - empty value must stop execution
		resp.Diagnostics.AddError(
			"Unable to find url",
			"URL cannot be an empty string",
		)
		return
	}

	// Validate that the URL is in proper format without a "/" at the end
	if strings.HasSuffix(url, "/") {
		resp.Diagnostics.AddError(
			"Invalid URL format",
			"URL '"+url+"' cannot end with a trailing slash ('/')",
		)
		return
	}

	var insecure bool
	if config.Insecure.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as insecure",
		)
		return
	}

	if config.Insecure.IsNull() {
		insecureStr := os.Getenv("SDWAN_INSECURE")
		if insecureStr == "" {
			insecure = true
		} else {
			insecure, _ = strconv.ParseBool(insecureStr)
		}
	} else {
		insecure = config.Insecure.ValueBool()
	}

	var retries int64
	if config.Retries.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as retries",
		)
		return
	}

	if config.Retries.IsNull() {
		retriesStr := os.Getenv("SDWAN_RETRIES")
		if retriesStr == "" {
			retries = 3
		} else {
			retries, _ = strconv.ParseInt(retriesStr, 0, 64)
		}
	} else {
		retries = config.Retries.ValueInt64()
	}

	var taskTimeout int64
	if config.TaskTimeout.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as task_timeout",
		)
		return
	}

	if config.TaskTimeout.IsNull() {
		taskTimeoutStr := os.Getenv("SDWAN_TASK_TIMEOUT")
		if taskTimeoutStr == "" {
			taskTimeout = 1500
		} else {
			taskTimeout, _ = strconv.ParseInt(taskTimeoutStr, 0, 64)
		}
	} else {
		taskTimeout = config.TaskTimeout.ValueInt64()
	}

	deployOnOutOfDate := true
	if config.DeployOnOutOfDate.IsUnknown() {
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as deploy_on_out_of_date",
		)
		return
	}
	if config.DeployOnOutOfDate.IsNull() {
		deployOnOutOfDateStr := os.Getenv("SDWAN_DEPLOY_ON_OUT_OF_DATE")
		if deployOnOutOfDateStr != "" {
			deployOnOutOfDate, _ = strconv.ParseBool(deployOnOutOfDateStr)
		}
	} else {
		deployOnOutOfDate = config.DeployOnOutOfDate.ValueBool()
	}

	// Create a new SDWAN client and set it to the provider client
	var authMod func(*sdwan.Client)
	if apiToken != "" {
		authMod = sdwan.WithToken(apiToken)
	} else {
		authMod = sdwan.WithLogin(username, password)
	}
	c, err := sdwan.NewClient(url, insecure, authMod, sdwan.MaxRetries(int(retries)))
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to create client",
			"Unable to create sdwan client:\n\n"+err.Error(),
		)
		return
	}

	err = c.Authenticate()
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to create client",
			"Failed to Authenticate with SDWAN Manager:"+err.Error(),
		)
		return
	}

	data := SdwanProviderData{Client: &c, UpdateMutex: &sync.Mutex{}, TaskTimeout: &taskTimeout, DeployOnOutOfDate: deployOnOutOfDate}
	resp.DataSourceData = &data
	resp.ResourceData = &data
}

func (p *SdwanProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewCEdgeAAAFeatureTemplateResource,
		NewCEdgeGlobalFeatureTemplateResource,
		NewCEdgeIGMPFeatureTemplateResource,
		NewCEdgeMulticastFeatureTemplateResource,
		NewCEdgePIMFeatureTemplateResource,
		NewCellularCEdgeProfileFeatureTemplateResource,
		NewCellularControllerFeatureTemplateResource,
		NewCellularProfileFeatureTemplateResource,
		NewCiscoBannerFeatureTemplateResource,
		NewCiscoBFDFeatureTemplateResource,
		NewCiscoBGPFeatureTemplateResource,
		NewCiscoDHCPServerFeatureTemplateResource,
		NewCiscoLoggingFeatureTemplateResource,
		NewCiscoNTPFeatureTemplateResource,
		NewCiscoOMPFeatureTemplateResource,
		NewCiscoOSPFFeatureTemplateResource,
		NewCiscoOSPFv3FeatureTemplateResource,
		NewCiscoSecureInternetGatewayFeatureTemplateResource,
		NewCiscoSecurityFeatureTemplateResource,
		NewCiscoSIGCredentialsFeatureTemplateResource,
		NewCiscoSNMPFeatureTemplateResource,
		NewCiscoSystemFeatureTemplateResource,
		NewCiscoThousandEyesFeatureTemplateResource,
		NewCiscoTrustSecFeatureTemplateResource,
		NewCiscoVPNFeatureTemplateResource,
		NewCiscoVPNInterfaceFeatureTemplateResource,
		NewCiscoVPNInterfaceGREFeatureTemplateResource,
		NewCiscoVPNInterfaceIPSecFeatureTemplateResource,
		NewCiscoWirelessLANFeatureTemplateResource,
		NewCLITemplateFeatureTemplateResource,
		NewEigrpFeatureTemplateResource,
		NewGpsFeatureTemplateResource,
		NewSwitchportFeatureTemplateResource,
		NewSecurityAppHostingFeatureTemplateResource,
		NewVPNInterfaceCellularFeatureTemplateResource,
		NewVPNInterfaceEthernetPPPoEFeatureTemplateResource,
		NewVPNInterfaceDSLIPoEFeatureTemplateResource,
		NewVPNInterfaceMultilinkFeatureTemplateResource,
		NewVPNInterfaceDSLPPPoAFeatureTemplateResource,
		NewVPNInterfaceDSLPPPoEFeatureTemplateResource,
		NewVPNInterfaceSVIFeatureTemplateResource,
		NewVPNInterfaceT1E1SerialFeatureTemplateResource,
		NewApplicationPriorityPolicySettingsProfileParcelResource,
		NewApplicationPriorityQoSProfileParcelResource,
		NewApplicationPriorityTrafficPolicyProfileParcelResource,
		NewDNSSecurityProfileParcelResource,
		NewEmbeddedSecurityProfileParcelResource,
		NewEmbeddedSecurityNGFWProfileParcelResource,
		NewOtherThousandEyesProfileParcelResource,
		NewOtherTrustSecProfileParcelResource,
		NewOtherUCSEProfileParcelResource,
		NewPolicyObjectAppProbeClassProfileParcelResource,
		NewPolicyObjectApplicationListProfileParcelResource,
		NewPolicyObjectASPathListProfileParcelResource,
		NewPolicyObjectClassMapProfileParcelResource,
		NewPolicyObjectColorListProfileParcelResource,
		NewPolicyObjectDataIPv4PrefixListProfileParcelResource,
		NewPolicyObjectDataIPv6PrefixListProfileParcelResource,
		NewPolicyObjectExpandedCommunityListProfileParcelResource,
		NewPolicyObjectExtendedCommunityListProfileParcelResource,
		NewPolicyObjectIPv4PrefixListProfileParcelResource,
		NewPolicyObjectIPv6PrefixListProfileParcelResource,
		NewPolicyObjectMirrorProfileParcelResource,
		NewPolicyObjectPolicerProfileParcelResource,
		NewPolicyObjectPreferredColorGroupProfileParcelResource,
		NewPolicyObjectSecurityDataIPv4PrefixListProfileParcelResource,
		NewPolicyObjectSecurityDataIPv6PrefixListProfileParcelResource,
		NewPolicyObjectSecurityFQDNListProfileParcelResource,
		NewPolicyObjectSecurityGeolocationListProfileParcelResource,
		NewPolicyObjectSecurityIdentityListProfileParcelResource,
		NewPolicyObjectSecurityIPSSignatureProfileParcelResource,
		NewPolicyObjectSecurityIPSSignatureSetProfileParcelResource,
		NewPolicyObjectSecurityLocalApplicationListProfileParcelResource,
		NewPolicyObjectSecurityLocalDomainListProfileParcelResource,
		NewPolicyObjectSecurityObjectGroupProfileParcelResource,
		NewPolicyObjectSecurityPortListProfileParcelResource,
		NewPolicyObjectSecurityProtocolListProfileParcelResource,
		NewPolicyObjectSecurityRuleSetProfileParcelResource,
		NewPolicyObjectSecurityScalableGroupTagListProfileParcelResource,
		NewPolicyObjectSecurityURLAllowListProfileParcelResource,
		NewPolicyObjectSecurityURLBlockListProfileParcelResource,
		NewPolicyObjectSecurityZoneProfileParcelResource,
		NewPolicyObjectSLAClassListProfileParcelResource,
		NewPolicyObjectStandardCommunityListProfileParcelResource,
		NewPolicyObjectTLOCListProfileParcelResource,
		NewPolicyObjectUnifiedAdvancedInspectionProfileProfileParcelResource,
		NewPolicyObjectUnifiedAdvancedMalwareProtectionProfileParcelResource,
		NewPolicyObjectUnifiedIntrusionPreventionProfileParcelResource,
		NewPolicyObjectUnifiedTLSSSLDecryptionProfileParcelResource,
		NewPolicyObjectUnifiedTLSSSLProfileProfileParcelResource,
		NewPolicyObjectUnifiedURLFilteringProfileParcelResource,
		NewPolicyObjectVPNGroupProfileParcelResource,
		NewServiceAppQoEProfileParcelResource,
		NewServiceDHCPServerProfileParcelResource,
		NewServiceDualRouterHAProfileParcelResource,
		NewServiceIPv4ACLProfileParcelResource,
		NewServiceIPv6ACLProfileParcelResource,
		NewServiceLANVPNProfileParcelResource,
		NewServiceLANVPNInterfaceEthernetProfileParcelResource,
		NewServiceLANVPNInterfaceGREProfileParcelResource,
		NewServiceLANVPNInterfaceIPSecProfileParcelResource,
		NewServiceLANVPNInterfaceSVIProfileParcelResource,
		NewServiceMulticastProfileParcelResource,
		NewServiceObjectTrackerProfileParcelResource,
		NewServiceObjectTrackerGroupProfileParcelResource,
		NewServiceRoutePolicyProfileParcelResource,
		NewServiceRoutingBGPProfileParcelResource,
		NewServiceRoutingEIGRPProfileParcelResource,
		NewServiceRoutingOSPFProfileParcelResource,
		NewServiceRoutingOSPFv3IPv4ProfileParcelResource,
		NewServiceRoutingOSPFv3IPv6ProfileParcelResource,
		NewServiceSwitchportProfileParcelResource,
		NewServiceTrackerProfileParcelResource,
		NewServiceTrackerGroupProfileParcelResource,
		NewServiceWirelessLANProfileParcelResource,
		NewSigProfileParcelResource,
		NewSSECiscoProfileParcelResource,
		NewSSEZscalerProfileParcelResource,
		NewSystemAAAProfileParcelResource,
		NewSystemBannerProfileParcelResource,
		NewSystemBasicProfileParcelResource,
		NewSystemBFDProfileParcelResource,
		NewSystemCACertificateProfileParcelResource,
		NewSystemFlexiblePortSpeedProfileParcelResource,
		NewSystemGlobalProfileParcelResource,
		NewSystemIPv4DeviceAccessProfileParcelResource,
		NewSystemIPv6DeviceAccessProfileParcelResource,
		NewSystemLoggingProfileParcelResource,
		NewSystemMRFProfileParcelResource,
		NewSystemNTPProfileParcelResource,
		NewSystemOMPProfileParcelResource,
		NewSystemPerformanceMonitoringProfileParcelResource,
		NewSystemRemoteAccessProfileParcelResource,
		NewSystemSecurityProfileParcelResource,
		NewSystemSNMPProfileParcelResource,
		NewTopologyCustomControlProfileParcelResource,
		NewTopologyHubSpokeProfileParcelResource,
		NewTopologyMeshProfileParcelResource,
		NewTransportCellularControllerProfileParcelResource,
		NewTransportCellularProfileProfileParcelResource,
		NewTransportGPSProfileParcelResource,
		NewTransportIPv4ACLProfileParcelResource,
		NewTransportIPv6ACLProfileParcelResource,
		NewTransportIPv6TrackerProfileParcelResource,
		NewTransportIPv6TrackerGroupProfileParcelResource,
		NewTransportManagementVPNProfileParcelResource,
		NewTransportManagementVPNInterfaceEthernetProfileParcelResource,
		NewTransportRoutePolicyProfileParcelResource,
		NewTransportRoutingBGPProfileParcelResource,
		NewTransportRoutingOSPFProfileParcelResource,
		NewTransportRoutingOSPFv3IPv4ProfileParcelResource,
		NewTransportRoutingOSPFv3IPv6ProfileParcelResource,
		NewTransportT1E1ControllerProfileParcelResource,
		NewTransportTrackerProfileParcelResource,
		NewTransportTrackerGroupProfileParcelResource,
		NewTransportWANVPNProfileParcelResource,
		NewTransportWANVPNInterfaceCellularProfileParcelResource,
		NewTransportWANVPNInterfaceDSLIPoEProfileParcelResource,
		NewTransportWANVPNInterfaceEthernetProfileParcelResource,
		NewTransportWANVPNInterfaceGREProfileParcelResource,
		NewTransportWANVPNInterfaceIPSECProfileParcelResource,
		NewTransportWANVPNInterfaceT1E1SerialProfileParcelResource,
		NewAdvancedInspectionProfilePolicyDefinitionResource,
		NewAdvancedMalwareProtectionPolicyDefinitionResource,
		NewAllowURLListPolicyObjectResource,
		NewAppProbeClassPolicyObjectResource,
		NewApplicationAwareRoutingPolicyDefinitionResource,
		NewApplicationListPolicyObjectResource,
		NewApplicationPriorityFeatureProfileResource,
		NewASPathListPolicyObjectResource,
		NewBlockURLListPolicyObjectResource,
		NewCentralizedPolicyResource,
		NewCflowdPolicyDefinitionResource,
		NewClassMapPolicyObjectResource,
		NewCLIConfigFeatureResource,
		NewCLIDeviceTemplateResource,
		NewCLIFeatureProfileResource,
		NewCloudProviderSettingsResource,
		NewColorListPolicyObjectResource,
		NewConfigurationGroupResource,
		NewConfigurationGroupDevicesResource,
		NewCustomApplicationResource,
		NewCustomControlTopologyPolicyDefinitionResource,
		NewDataFQDNPrefixListPolicyObjectResource,
		NewDataIPv4PrefixListPolicyObjectResource,
		NewDataIPv6PrefixListPolicyObjectResource,
		NewDNSSecurityFeatureProfileResource,
		NewDNSSecurityPolicyDefinitionResource,
		NewDomainListPolicyObjectResource,
		NewEmbeddedSecurityFeatureProfileResource,
		NewExpandedCommunityListPolicyObjectResource,
		NewExtendedCommunityListPolicyObjectResource,
		NewFeatureDeviceTemplateResource,
		NewGeoLocationListPolicyObjectResource,
		NewHubAndSpokeTopologyPolicyDefinitionResource,
		NewIntrusionPreventionPolicyDefinitionResource,
		NewIPSSignatureListPolicyObjectResource,
		NewIPv4ACLPolicyDefinitionResource,
		NewIPv4DeviceACLPolicyDefinitionResource,
		NewIPv4PrefixListPolicyObjectResource,
		NewIPv6ACLPolicyDefinitionResource,
		NewIPv6DeviceACLPolicyDefinitionResource,
		NewIPv6PrefixListPolicyObjectResource,
		NewLocalApplicationListPolicyObjectResource,
		NewLocalizedPolicyResource,
		NewMeshTopologyPolicyDefinitionResource,
		NewMirrorPolicyObjectResource,
		NewObjectGroupPolicyDefinitionResource,
		NewOtherFeatureProfileResource,
		NewPolicerPolicyObjectResource,
		NewPolicyGroupResource,
		NewPolicyGroupDevicesResource,
		NewPolicyObjectFeatureProfileResource,
		NewPortListPolicyObjectResource,
		NewPreferredColorGroupPolicyObjectResource,
		NewProtocolListPolicyObjectResource,
		NewQoSMapPolicyDefinitionResource,
		NewRegionListPolicyObjectResource,
		NewRewriteRulePolicyDefinitionResource,
		NewRoutePolicyDefinitionResource,
		NewRuleSetPolicyDefinitionResource,
		NewScopeResource,
		NewSecurityPolicyResource,
		NewServiceFeatureProfileResource,
		NewServiceLANVPNInterfaceEthernetFeatureAssociateDHCPServerFeatureResource,
		NewServiceLANVPNInterfaceEthernetFeatureAssociateTrackerFeatureResource,
		NewServiceLANVPNInterfaceEthernetFeatureAssociateTrackerGroupFeatureResource,
		NewServiceLANVPNInterfaceIPSecFeatureAssociateDHCPServerFeatureResource,
		NewServiceLANVPNInterfaceSVIFeatureAssociateDHCPServerFeatureResource,
		NewServiceLANVPNFeatureAssociateMulticastFeatureResource,
		NewServiceLANVPNFeatureAssociateRoutingBGPFeatureResource,
		NewServiceLANVPNFeatureAssociateRoutingEIGRPFeatureResource,
		NewServiceLANVPNFeatureAssociateRoutingOSPFFeatureResource,
		NewServiceLANVPNFeatureAssociateRoutingOSPFv3IPv4FeatureResource,
		NewServiceLANVPNFeatureAssociateRoutingOSPFv3IPv6FeatureResource,
		NewServiceLANVPNInterfaceIPSECFeatureAssociateTrackerFeatureResource,
		NewSIGSecurityFeatureProfileResource,
		NewSiteListPolicyObjectResource,
		NewSLAClassPolicyObjectResource,
		NewSSEFeatureProfileResource,
		NewStandardCommunityListPolicyObjectResource,
		NewSystemFeatureProfileResource,
		NewTagResource,
		NewTLOCListPolicyObjectResource,
		NewTLSSSLDecryptionPolicyDefinitionResource,
		NewTLSSSLProfilePolicyDefinitionResource,
		NewTopologyFeatureProfileResource,
		NewTopologyGroupResource,
		NewTrafficDataPolicyDefinitionResource,
		NewTransportCellularControllerFeatureAssociateCellularProfileFeatureResource,
		NewTransportCellularControllerFeatureAssociateGPSFeatureResource,
		NewTransportFeatureProfileResource,
		NewTransportWANVPNFeatureAssociateRoutingBGPFeatureResource,
		NewTransportWANVPNFeatureAssociateRoutingOSPFFeatureResource,
		NewTransportWANVPNFeatureAssociateRoutingOSPFv3IPv4FeatureResource,
		NewTransportWANVPNFeatureAssociateRoutingOSPFv3IPv6FeatureResource,
		NewTransportWANVPNInterfaceCellularFeatureAssociateTrackerFeatureResource,
		NewTransportWANVPNInterfaceCellularFeatureAssociateTrackerGroupFeatureResource,
		NewTransportWANVPNInterfaceEthernetFeatureAssociateIPv6TrackerFeatureResource,
		NewTransportWANVPNInterfaceEthernetFeatureAssociateIPv6TrackerGroupFeatureResource,
		NewTransportWANVPNInterfaceEthernetFeatureAssociateTrackerFeatureResource,
		NewTransportWANVPNInterfaceEthernetFeatureAssociateTrackerGroupFeatureResource,
		NewTransportWANVPNInterfaceGREFeatureAssociateTrackerFeatureResource,
		NewTransportWANVPNInterfaceIPSECFeatureAssociateTrackerFeatureResource,
		NewURLFilteringPolicyDefinitionResource,
		NewVPNListPolicyObjectResource,
		NewVPNMembershipPolicyDefinitionResource,
		NewZoneBasedFirewallPolicyDefinitionResource,
		NewZoneListPolicyObjectResource,
		NewAttachFeatureDeviceTemplateResource,
		NewActivateCentralizedPolicyResource,
		NewActivateTopologyGroupResource,
		NewNetworkHierarchyNodeResource,
		NewNetworkHierarchyCflowdResource,
		NewNetworkHierarchySecurityLoggingResource,
		NewWANEdgeCertificateValidateResource,
		NewWANEdgeCertificateSendResource,
	}
}

func (p *SdwanProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewCEdgeAAAFeatureTemplateDataSource,
		NewCEdgeGlobalFeatureTemplateDataSource,
		NewCEdgeIGMPFeatureTemplateDataSource,
		NewCEdgeMulticastFeatureTemplateDataSource,
		NewCEdgePIMFeatureTemplateDataSource,
		NewCellularCEdgeProfileFeatureTemplateDataSource,
		NewCellularControllerFeatureTemplateDataSource,
		NewCellularProfileFeatureTemplateDataSource,
		NewCiscoBannerFeatureTemplateDataSource,
		NewCiscoBFDFeatureTemplateDataSource,
		NewCiscoBGPFeatureTemplateDataSource,
		NewCiscoDHCPServerFeatureTemplateDataSource,
		NewCiscoLoggingFeatureTemplateDataSource,
		NewCiscoNTPFeatureTemplateDataSource,
		NewCiscoOMPFeatureTemplateDataSource,
		NewCiscoOSPFFeatureTemplateDataSource,
		NewCiscoOSPFv3FeatureTemplateDataSource,
		NewCiscoSecureInternetGatewayFeatureTemplateDataSource,
		NewCiscoSecurityFeatureTemplateDataSource,
		NewCiscoSIGCredentialsFeatureTemplateDataSource,
		NewCiscoSNMPFeatureTemplateDataSource,
		NewCiscoSystemFeatureTemplateDataSource,
		NewCiscoThousandEyesFeatureTemplateDataSource,
		NewCiscoTrustSecFeatureTemplateDataSource,
		NewCiscoVPNFeatureTemplateDataSource,
		NewCiscoVPNInterfaceFeatureTemplateDataSource,
		NewCiscoVPNInterfaceGREFeatureTemplateDataSource,
		NewCiscoVPNInterfaceIPSecFeatureTemplateDataSource,
		NewCiscoWirelessLANFeatureTemplateDataSource,
		NewCLITemplateFeatureTemplateDataSource,
		NewEigrpFeatureTemplateDataSource,
		NewGpsFeatureTemplateDataSource,
		NewSwitchportFeatureTemplateDataSource,
		NewSecurityAppHostingFeatureTemplateDataSource,
		NewVPNInterfaceCellularFeatureTemplateDataSource,
		NewVPNInterfaceEthernetPPPoEFeatureTemplateDataSource,
		NewVPNInterfaceDSLIPoEFeatureTemplateDataSource,
		NewVPNInterfaceMultilinkFeatureTemplateDataSource,
		NewVPNInterfaceDSLPPPoAFeatureTemplateDataSource,
		NewVPNInterfaceDSLPPPoEFeatureTemplateDataSource,
		NewVPNInterfaceSVIFeatureTemplateDataSource,
		NewVPNInterfaceT1E1SerialFeatureTemplateDataSource,
		NewApplicationPriorityPolicySettingsProfileParcelDataSource,
		NewApplicationPriorityQoSProfileParcelDataSource,
		NewApplicationPriorityTrafficPolicyProfileParcelDataSource,
		NewDNSSecurityProfileParcelDataSource,
		NewEmbeddedSecurityProfileParcelDataSource,
		NewEmbeddedSecurityNGFWProfileParcelDataSource,
		NewOtherThousandEyesProfileParcelDataSource,
		NewOtherTrustSecProfileParcelDataSource,
		NewOtherUCSEProfileParcelDataSource,
		NewPolicyObjectAppProbeClassProfileParcelDataSource,
		NewPolicyObjectApplicationListProfileParcelDataSource,
		NewPolicyObjectASPathListProfileParcelDataSource,
		NewPolicyObjectClassMapProfileParcelDataSource,
		NewPolicyObjectColorListProfileParcelDataSource,
		NewPolicyObjectDataIPv4PrefixListProfileParcelDataSource,
		NewPolicyObjectDataIPv6PrefixListProfileParcelDataSource,
		NewPolicyObjectExpandedCommunityListProfileParcelDataSource,
		NewPolicyObjectExtendedCommunityListProfileParcelDataSource,
		NewPolicyObjectIPv4PrefixListProfileParcelDataSource,
		NewPolicyObjectIPv6PrefixListProfileParcelDataSource,
		NewPolicyObjectMirrorProfileParcelDataSource,
		NewPolicyObjectPolicerProfileParcelDataSource,
		NewPolicyObjectPreferredColorGroupProfileParcelDataSource,
		NewPolicyObjectSecurityDataIPv4PrefixListProfileParcelDataSource,
		NewPolicyObjectSecurityDataIPv6PrefixListProfileParcelDataSource,
		NewPolicyObjectSecurityFQDNListProfileParcelDataSource,
		NewPolicyObjectSecurityGeolocationListProfileParcelDataSource,
		NewPolicyObjectSecurityIdentityListProfileParcelDataSource,
		NewPolicyObjectSecurityIPSSignatureProfileParcelDataSource,
		NewPolicyObjectSecurityIPSSignatureSetProfileParcelDataSource,
		NewPolicyObjectSecurityLocalApplicationListProfileParcelDataSource,
		NewPolicyObjectSecurityLocalDomainListProfileParcelDataSource,
		NewPolicyObjectSecurityObjectGroupProfileParcelDataSource,
		NewPolicyObjectSecurityPortListProfileParcelDataSource,
		NewPolicyObjectSecurityProtocolListProfileParcelDataSource,
		NewPolicyObjectSecurityRuleSetProfileParcelDataSource,
		NewPolicyObjectSecurityScalableGroupTagListProfileParcelDataSource,
		NewPolicyObjectSecurityURLAllowListProfileParcelDataSource,
		NewPolicyObjectSecurityURLBlockListProfileParcelDataSource,
		NewPolicyObjectSecurityZoneProfileParcelDataSource,
		NewPolicyObjectSLAClassListProfileParcelDataSource,
		NewPolicyObjectStandardCommunityListProfileParcelDataSource,
		NewPolicyObjectTLOCListProfileParcelDataSource,
		NewPolicyObjectUnifiedAdvancedInspectionProfileProfileParcelDataSource,
		NewPolicyObjectUnifiedAdvancedMalwareProtectionProfileParcelDataSource,
		NewPolicyObjectUnifiedIntrusionPreventionProfileParcelDataSource,
		NewPolicyObjectUnifiedTLSSSLDecryptionProfileParcelDataSource,
		NewPolicyObjectUnifiedTLSSSLProfileProfileParcelDataSource,
		NewPolicyObjectUnifiedURLFilteringProfileParcelDataSource,
		NewPolicyObjectVPNGroupProfileParcelDataSource,
		NewServiceAppQoEProfileParcelDataSource,
		NewServiceDHCPServerProfileParcelDataSource,
		NewServiceDualRouterHAProfileParcelDataSource,
		NewServiceIPv4ACLProfileParcelDataSource,
		NewServiceIPv6ACLProfileParcelDataSource,
		NewServiceLANVPNProfileParcelDataSource,
		NewServiceLANVPNInterfaceEthernetProfileParcelDataSource,
		NewServiceLANVPNInterfaceGREProfileParcelDataSource,
		NewServiceLANVPNInterfaceIPSecProfileParcelDataSource,
		NewServiceLANVPNInterfaceSVIProfileParcelDataSource,
		NewServiceMulticastProfileParcelDataSource,
		NewServiceObjectTrackerProfileParcelDataSource,
		NewServiceObjectTrackerGroupProfileParcelDataSource,
		NewServiceRoutePolicyProfileParcelDataSource,
		NewServiceRoutingBGPProfileParcelDataSource,
		NewServiceRoutingEIGRPProfileParcelDataSource,
		NewServiceRoutingOSPFProfileParcelDataSource,
		NewServiceRoutingOSPFv3IPv4ProfileParcelDataSource,
		NewServiceRoutingOSPFv3IPv6ProfileParcelDataSource,
		NewServiceSwitchportProfileParcelDataSource,
		NewServiceTrackerProfileParcelDataSource,
		NewServiceTrackerGroupProfileParcelDataSource,
		NewServiceWirelessLANProfileParcelDataSource,
		NewSigProfileParcelDataSource,
		NewSSECiscoProfileParcelDataSource,
		NewSSEZscalerProfileParcelDataSource,
		NewSystemAAAProfileParcelDataSource,
		NewSystemBannerProfileParcelDataSource,
		NewSystemBasicProfileParcelDataSource,
		NewSystemBFDProfileParcelDataSource,
		NewSystemCACertificateProfileParcelDataSource,
		NewSystemFlexiblePortSpeedProfileParcelDataSource,
		NewSystemGlobalProfileParcelDataSource,
		NewSystemIPv4DeviceAccessProfileParcelDataSource,
		NewSystemIPv6DeviceAccessProfileParcelDataSource,
		NewSystemLoggingProfileParcelDataSource,
		NewSystemMRFProfileParcelDataSource,
		NewSystemNTPProfileParcelDataSource,
		NewSystemOMPProfileParcelDataSource,
		NewSystemPerformanceMonitoringProfileParcelDataSource,
		NewSystemRemoteAccessProfileParcelDataSource,
		NewSystemSecurityProfileParcelDataSource,
		NewSystemSNMPProfileParcelDataSource,
		NewTopologyCustomControlProfileParcelDataSource,
		NewTopologyHubSpokeProfileParcelDataSource,
		NewTopologyMeshProfileParcelDataSource,
		NewTransportCellularControllerProfileParcelDataSource,
		NewTransportCellularProfileProfileParcelDataSource,
		NewTransportGPSProfileParcelDataSource,
		NewTransportIPv4ACLProfileParcelDataSource,
		NewTransportIPv6ACLProfileParcelDataSource,
		NewTransportIPv6TrackerProfileParcelDataSource,
		NewTransportIPv6TrackerGroupProfileParcelDataSource,
		NewTransportManagementVPNProfileParcelDataSource,
		NewTransportManagementVPNInterfaceEthernetProfileParcelDataSource,
		NewTransportRoutePolicyProfileParcelDataSource,
		NewTransportRoutingBGPProfileParcelDataSource,
		NewTransportRoutingOSPFProfileParcelDataSource,
		NewTransportRoutingOSPFv3IPv4ProfileParcelDataSource,
		NewTransportRoutingOSPFv3IPv6ProfileParcelDataSource,
		NewTransportT1E1ControllerProfileParcelDataSource,
		NewTransportTrackerProfileParcelDataSource,
		NewTransportTrackerGroupProfileParcelDataSource,
		NewTransportWANVPNProfileParcelDataSource,
		NewTransportWANVPNInterfaceCellularProfileParcelDataSource,
		NewTransportWANVPNInterfaceDSLIPoEProfileParcelDataSource,
		NewTransportWANVPNInterfaceEthernetProfileParcelDataSource,
		NewTransportWANVPNInterfaceGREProfileParcelDataSource,
		NewTransportWANVPNInterfaceIPSECProfileParcelDataSource,
		NewTransportWANVPNInterfaceT1E1SerialProfileParcelDataSource,
		NewAdvancedInspectionProfilePolicyDefinitionDataSource,
		NewAdvancedMalwareProtectionPolicyDefinitionDataSource,
		NewAllowURLListPolicyObjectDataSource,
		NewAppProbeClassPolicyObjectDataSource,
		NewApplicationAwareRoutingPolicyDefinitionDataSource,
		NewApplicationListPolicyObjectDataSource,
		NewApplicationPriorityFeatureProfileDataSource,
		NewASPathListPolicyObjectDataSource,
		NewBlockURLListPolicyObjectDataSource,
		NewCentralizedPolicyDataSource,
		NewCflowdPolicyDefinitionDataSource,
		NewClassMapPolicyObjectDataSource,
		NewCLIConfigFeatureDataSource,
		NewCLIDeviceTemplateDataSource,
		NewCLIFeatureProfileDataSource,
		NewCloudProviderSettingsDataSource,
		NewColorListPolicyObjectDataSource,
		NewConfigurationGroupDataSource,
		NewCustomApplicationDataSource,
		NewCustomControlTopologyPolicyDefinitionDataSource,
		NewDataFQDNPrefixListPolicyObjectDataSource,
		NewDataIPv4PrefixListPolicyObjectDataSource,
		NewDataIPv6PrefixListPolicyObjectDataSource,
		NewDeviceDataSource,
		NewDNSSecurityFeatureProfileDataSource,
		NewDNSSecurityPolicyDefinitionDataSource,
		NewDomainListPolicyObjectDataSource,
		NewEmbeddedSecurityFeatureProfileDataSource,
		NewExpandedCommunityListPolicyObjectDataSource,
		NewExtendedCommunityListPolicyObjectDataSource,
		NewFeatureDeviceTemplateDataSource,
		NewGeoLocationListPolicyObjectDataSource,
		NewHubAndSpokeTopologyPolicyDefinitionDataSource,
		NewIntrusionPreventionPolicyDefinitionDataSource,
		NewIPSSignatureListPolicyObjectDataSource,
		NewIPv4ACLPolicyDefinitionDataSource,
		NewIPv4DeviceACLPolicyDefinitionDataSource,
		NewIPv4PrefixListPolicyObjectDataSource,
		NewIPv6ACLPolicyDefinitionDataSource,
		NewIPv6DeviceACLPolicyDefinitionDataSource,
		NewIPv6PrefixListPolicyObjectDataSource,
		NewLocalApplicationListPolicyObjectDataSource,
		NewLocalizedPolicyDataSource,
		NewMeshTopologyPolicyDefinitionDataSource,
		NewMirrorPolicyObjectDataSource,
		NewNetworkHierarchyCflowdDataSource,
		NewNetworkHierarchyNodeDataSource,
		NewNetworkHierarchyNodesDataSource,
		NewNetworkHierarchySecurityLoggingDataSource,
		NewObjectGroupPolicyDefinitionDataSource,
		NewOtherFeatureProfileDataSource,
		NewPolicerPolicyObjectDataSource,
		NewPolicyGroupDataSource,
		NewPolicyObjectFeatureProfileDataSource,
		NewPolicyObjectFeatureProfileParcelsDataSource,
		NewPortListPolicyObjectDataSource,
		NewPreferredColorGroupPolicyObjectDataSource,
		NewProtocolListPolicyObjectDataSource,
		NewQoSMapPolicyDefinitionDataSource,
		NewRegionListPolicyObjectDataSource,
		NewRewriteRulePolicyDefinitionDataSource,
		NewRoutePolicyDefinitionDataSource,
		NewRuleSetPolicyDefinitionDataSource,
		NewScopeDataSource,
		NewSecurityPolicyDataSource,
		NewServiceFeatureProfileDataSource,
		NewServiceLANVPNInterfaceEthernetFeatureAssociateDHCPServerFeatureDataSource,
		NewServiceLANVPNInterfaceEthernetFeatureAssociateTrackerFeatureDataSource,
		NewServiceLANVPNInterfaceEthernetFeatureAssociateTrackerGroupFeatureDataSource,
		NewServiceLANVPNInterfaceIPSecFeatureAssociateDHCPServerFeatureDataSource,
		NewServiceLANVPNInterfaceSVIFeatureAssociateDHCPServerFeatureDataSource,
		NewServiceLANVPNFeatureAssociateMulticastFeatureDataSource,
		NewServiceLANVPNFeatureAssociateRoutingBGPFeatureDataSource,
		NewServiceLANVPNFeatureAssociateRoutingEIGRPFeatureDataSource,
		NewServiceLANVPNFeatureAssociateRoutingOSPFFeatureDataSource,
		NewServiceLANVPNFeatureAssociateRoutingOSPFv3IPv4FeatureDataSource,
		NewServiceLANVPNFeatureAssociateRoutingOSPFv3IPv6FeatureDataSource,
		NewServiceLANVPNInterfaceIPSECFeatureAssociateTrackerFeatureDataSource,
		NewSIGSecurityFeatureProfileDataSource,
		NewSiteListPolicyObjectDataSource,
		NewSLAClassPolicyObjectDataSource,
		NewSSEFeatureProfileDataSource,
		NewStandardCommunityListPolicyObjectDataSource,
		NewSystemFeatureProfileDataSource,
		NewTagDataSource,
		NewTLOCListPolicyObjectDataSource,
		NewTLSSSLDecryptionPolicyDefinitionDataSource,
		NewTLSSSLProfilePolicyDefinitionDataSource,
		NewTopologyFeatureProfileDataSource,
		NewTopologyGroupDataSource,
		NewTrafficDataPolicyDefinitionDataSource,
		NewTransportCellularControllerFeatureAssociateCellularProfileFeatureDataSource,
		NewTransportCellularControllerFeatureAssociateGPSFeatureDataSource,
		NewTransportFeatureProfileDataSource,
		NewTransportWANVPNFeatureAssociateRoutingBGPFeatureDataSource,
		NewTransportWANVPNFeatureAssociateRoutingOSPFFeatureDataSource,
		NewTransportWANVPNFeatureAssociateRoutingOSPFv3IPv4FeatureDataSource,
		NewTransportWANVPNFeatureAssociateRoutingOSPFv3IPv6FeatureDataSource,
		NewTransportWANVPNInterfaceCellularFeatureAssociateTrackerFeatureDataSource,
		NewTransportWANVPNInterfaceCellularFeatureAssociateTrackerGroupFeatureDataSource,
		NewTransportWANVPNInterfaceEthernetFeatureAssociateIPv6TrackerFeatureDataSource,
		NewTransportWANVPNInterfaceEthernetFeatureAssociateIPv6TrackerGroupFeatureDataSource,
		NewTransportWANVPNInterfaceEthernetFeatureAssociateTrackerFeatureDataSource,
		NewTransportWANVPNInterfaceEthernetFeatureAssociateTrackerGroupFeatureDataSource,
		NewTransportWANVPNInterfaceGREFeatureAssociateTrackerFeatureDataSource,
		NewTransportWANVPNInterfaceIPSECFeatureAssociateTrackerFeatureDataSource,
		NewURLFilteringPolicyDefinitionDataSource,
		NewVEdgeInventoryDataSource,
		NewVPNListPolicyObjectDataSource,
		NewVPNMembershipPolicyDefinitionDataSource,
		NewZoneBasedFirewallPolicyDefinitionDataSource,
		NewZoneListPolicyObjectDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &SdwanProvider{
			version: version,
		}
	}
}

// End of section. //template:end provider
