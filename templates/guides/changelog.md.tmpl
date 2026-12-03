---
subcategory: "Guides"
page_title: "Changelog"
description: |-
    Changelog
---

# Changelog

## 0.12.1 (unreleased)

- Add `sdwan_user_group` resource and data source (SD-WAN Manager Roles, 20.15 and later: `name`, `description`, per-feature `deny`/`read`/`write` permissions in `tasks`, `max_user_sessions` from 20.18)

## 0.12.0

- Fix `sdwan_service_lan_vpn_interface_ipsec_feature` and `sdwan_transport_wan_vpn_interface_ipsec_feature` failing on SD-WAN Manager 20.18.5 when `shutdown` is not set: the default sent is now `false` from 20.18.5 and stays `true` on earlier versions
- Add `sdwan_policy_object_security_ips_signature_set` resource and data source (SD-WAN Manager 20.18.1+)
- Add `parcel_names` filter to `sdwan_policy_object_feature_profile_parcels` data source: returns only the parcels whose name is in the set
- Add `sdwan_sig_feature` resource and data source (SIG feature of the SIG Security feature profile, SD-WAN Manager 20.15 and later, `tunnel_route_via` from 20.18.1: `sig_provider` Umbrella, Zscaler or Generic, GRE and IPsec tunnels, interface pairs and trackers)
- Fix `sdwan_network_hierarchy_security_logging` assigning the same `server1` name to every high speed logging entry on SD-WAN Manager 20.18 and later, causing multiple HSL servers to be rendered inconsistently in the Manager UI. Each entry is now assigned a distinct `server1`-`server4` slot name; Manager versions below 20.18 are unaffected as they do not use this key
- Mark 95 credential attributes as `Sensitive` across profile parcels, feature templates and generic resources, so passwords, passphrases, pre-shared keys, SNMP community strings and API secrets are redacted in Terraform plan output and CI logs. Note that `Sensitive` controls rendering only: the values are still stored in Terraform state. Write-only support, which keeps them out of state, is being introduced separately (see below). **Breaking for outputs:** a root-module `output` that references one of these attributes must now be declared `sensitive = true`, otherwise Terraform fails with "Output refers to sensitive values"
- Add [write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) support for 50 secret attributes across 26 resources: `sdwan_cloud_provider_settings`, `sdwan_other_thousandeyes_feature`, `sdwan_other_trustsec_feature`, `sdwan_service_lan_vpn_interface_gre_feature`, `sdwan_service_lan_vpn_interface_ipsec_feature`, `sdwan_service_multicast_feature`, `sdwan_service_routing_bgp_feature`, `sdwan_service_routing_eigrp_feature`, `sdwan_service_routing_ospf_feature`, `sdwan_service_routing_ospfv3_ipv4_feature`, `sdwan_service_routing_ospfv3_ipv6_feature`, `sdwan_service_wireless_lan_feature`, `sdwan_sig_feature`, `sdwan_sse_zscaler_feature`, `sdwan_system_aaa_feature`, `sdwan_system_ntp_feature`, `sdwan_system_remote_access_feature`, `sdwan_system_security_feature`, `sdwan_system_snmp_feature`, `sdwan_transport_cellular_profile_feature`, `sdwan_transport_routing_bgp_feature`, `sdwan_transport_routing_ospf_feature`, `sdwan_transport_routing_ospfv3_ipv4_feature`, `sdwan_transport_routing_ospfv3_ipv6_feature`, `sdwan_transport_wan_vpn_interface_gre_feature` and `sdwan_transport_wan_vpn_interface_ipsec_feature`. Each secret gains an `<attr>_wo` variant that is never persisted to Terraform state, paired with an `<attr>_wo_version` integer that must be set and incremented to rotate the value. This covers secrets nested up to two levels inside lists, for example `sdwan_system_aaa_feature` `radius_groups[].servers[].key`. The existing attribute keeps working unchanged and is not deprecated; at most one of `<attr>`, `<attr>_variable` and `<attr>_wo` may be set, which is enforced by resource-level validation. Using the `_wo` form requires Terraform or OpenTofu 1.11 or later; configurations that keep the existing attribute are unaffected and continue to work on earlier versions
- Warn when both a secret attribute and its `<attr>_variable` sibling are configured. The variable takes precedence, so the literal value is never sent to the device, but it is still stored in Terraform state
- Fix `sdwan_policy_group` losing device variable values on refresh: variables whose value is returned by SD-WAN Manager as encrypted ciphertext now retain their prior state value, matching the existing `sdwan_configuration_group` behaviour. Previously these were set to null on every read, producing a permanent diff
- Fix encrypted parcel attributes storing SD-WAN Manager's masked ciphertext in Terraform state when refreshing a nested list entry that no longer matches any entry in state. Such an entry has no prior value to restore, so the ciphertext was written to state where it could never match the configured secret, producing a diff that could not converge; the attribute is now left null in that case. Import is unaffected and still captures the Manager's ciphertext, so a collected configuration continues to round-trip without an apply. Both masked forms returned by the Manager are detected, `$CRYPT_CLUSTER$...` and the shorter `$CRYPT$...` used by parcels such as Other TrustSec
- Opting a secret into its write-only spelling no longer sends an update when the value is unchanged. Moving a value from `<attr>` to `<attr>_wo` produces an identical request body, so the provider now skips the request and preserves the parcel version. This prevents a configuration group version bump and an unnecessary redeployment of every device attached to it. Rotating the secret, or changing any other attribute, still sends the update as before
- Note: UX 1.0 feature template resources (`sdwan_*_feature_template`) are not covered by write-only. Their secrets are marked `Sensitive` but remain in Terraform state
- BREAKING CHANGE: `devices` in `sdwan_attach_feature_device_template` is now a map keyed by device ID instead of a list: `devices = { "<device-id>" = { variables = { ... } } }` replaces `devices = [{ id = "<device-id>", variables = { ... } }]`. Adding or removing a device, or changing one of its variables, now shows only that device (and only the changed variable) in the plan. Existing state is migrated automatically; configurations must move to the map syntax.
- Fix `sdwan_transport_cellular_profile_feature` failing to create a profile with `profile_id = 1` on SD-WAN Manager 20.18+ (`Invalid Json Payload`, `networkSlicing`): the `networkSlicing` block is no longer sent when `slice_type` is not configured
- Add `route_policy_id_variable` attribute to `sdwan_service_routing_ospf_feature`, `sdwan_service_routing_ospfv3_ipv4_feature` and `sdwan_service_routing_ospfv3_ipv6_feature` (device-specific route policy, SD-WAN Manager 20.18.5+). Supported on the top-level route policy and on `redistributes[].route_policy_id`; it is only sent to Managers running 20.18.5 or later
- `resource/sdwan_vpn_interface_ethernet_pppoe_feature_template` - Added `service_provider_name` attribute
- `data-source/sdwan_vpn_interface_ethernet_pppoe_feature_template` - Added `service_provider_name` attribute
- Fix generator to honor `minItems`/`maxItems` from the profile parcel JSON schemas: feature/policy resources now generate `listvalidator`/`setvalidator` `SizeAtLeast`/`SizeAtMost` validators for nested lists (e.g. `sequences` in `sdwan_embedded_security_ngfw_policy`) and for string/integer sets (e.g. `source_data_ipv6_prefix_list_ids`, `destination_data_ipv6_prefix_list_ids`, `protocol_name_list_ids`). Configurations that violate these limits, such as an explicitly empty list where the schema requires at least one item, are now rejected at plan time instead of by SD-WAN Manager at apply time
- BREAKING CHANGE: Split `sdwan_configuration_group` into a group-only resource plus a new `sdwan_configuration_group_devices` resource that manages device association, variables and deployment, so a group's devices can be spread across multiple state files (e.g. one state per device) without one state affecting devices managed by another. `sdwan_configuration_group` no longer has a `devices` attribute and gained a computed `version` attribute that increments whenever the group body or `feature_versions` change; `sdwan_configuration_group_devices` references the group via `configuration_group_id`, takes `devices` as a map keyed by device ID with `variables` keyed by variable name, and takes an optional `configuration_group_version` (set to `sdwan_configuration_group.<name>.version`) to trigger redeployment when the group changes. Deleting `sdwan_configuration_group` now fails if devices are still associated with it - `sdwan_configuration_group_devices` must be destroyed first. Existing configurations must migrate their `devices` block to the new resource.
- BREAKING CHANGE: Apply the same group/devices split to `sdwan_policy_group`, adding a new `sdwan_policy_group_devices` resource (using `policy_group_id`, `policy_group_version` and `policy_versions`, with `devices` and `variables` as maps in the same way).
- BREAKING CHANGE: `devices` in `sdwan_attach_feature_device_template` is now a map keyed by device ID instead of a list: `devices = { "<device-id>" = { variables = { ... } } }` replaces `devices = [{ id = "<device-id>", variables = { ... } }]`. Adding or removing a device, or changing one of its variables, now shows only that device (and only the changed variable) in the plan. Existing state is migrated automatically; configurations must move to the map syntax.
- 95 credential attributes (passwords, passphrases, pre-shared keys, SNMP community strings and API secrets) across profile parcels, feature templates and generic resources are now `Sensitive`, so they are redacted in plan output and CI logs. A root-module `output` that references one of them must now be declared `sensitive = true`, otherwise Terraform fails with "Output refers to sensitive values". `Sensitive` controls rendering only: the values are still stored in Terraform state (see write-only support below)
- Add `sdwan_policy_object_security_ips_signature_set` resource and data source (SD-WAN Manager 20.18.1+)
- Add `sdwan_sig_feature` resource and data source (SIG feature of the SIG Security feature profile, SD-WAN Manager 20.15 and later, `tunnel_route_via` from 20.18.1: `sig_provider` Umbrella, Zscaler or Generic, GRE and IPsec tunnels, interface pairs and trackers)
- Add `sdwan_transport_wan_vpn_interface_dsl_ipoe_feature` resource and data source support for both 20.15 and 20.18+
- Add `parcel_names` filter to `sdwan_policy_object_feature_profile_parcels` data source: returns only the parcels whose name is in the set
- Add `route_policy_id_variable` attribute to `sdwan_service_routing_ospf_feature`, `sdwan_service_routing_ospfv3_ipv4_feature` and `sdwan_service_routing_ospfv3_ipv6_feature` (device-specific route policy, SD-WAN Manager 20.18.5+). Supported on the top-level route policy and on `redistributes[].route_policy_id`; it is only sent to Managers running 20.18.5 or later
- Add `service_provider_name` attribute to the `sdwan_vpn_interface_ethernet_pppoe_feature_template` resource and data source
- Add write-only support for 50 secret attributes across 26 resources (every resource whose documentation lists an `<attr>_wo` attribute). Each secret gains an `<attr>_wo` variant that is never persisted to Terraform state, paired with an `<attr>_wo_version` integer that must be set and incremented to rotate the value. This covers secrets nested up to two levels inside lists, for example `sdwan_system_aaa_feature` `radius_groups[].servers[].key`. The existing attribute keeps working unchanged and is not deprecated; at most one of `<attr>`, `<attr>_variable` and `<attr>_wo` may be set, which is enforced by resource-level validation. Using the `_wo` form requires Terraform or OpenTofu 1.11 or later; configurations that keep the existing attribute are unaffected and continue to work on earlier versions. UX 1.0 feature template resources (`sdwan_*_feature_template`) are not covered: their secrets are marked `Sensitive` but remain in Terraform state
- Warn when both a secret attribute and its `<attr>_variable` sibling are configured. The variable takes precedence, so the literal value is never sent to the device, but it is still stored in Terraform state
- Opting a secret into its write-only spelling no longer sends an update when the value is unchanged. Moving a value from `<attr>` to `<attr>_wo` produces an identical request body, so the provider skips the request and preserves the parcel version, which avoids a configuration group version bump and a redeployment of every attached device. Rotating the secret, or changing any other attribute, still sends the update
- Fix `sdwan_policy_group` losing device variable values on refresh: variables returned by SD-WAN Manager as encrypted ciphertext now retain their prior state value, matching `sdwan_configuration_group`. Previously they were set to null on every read, producing a permanent diff
- Fix encrypted parcel attributes storing SD-WAN Manager's masked ciphertext (`$CRYPT_CLUSTER$...` or `$CRYPT$...`) in Terraform state when refreshing a nested list entry that no longer matches any entry in state: the attribute is now left null, so the diff converges. Import is unaffected and still captures the Manager's ciphertext
- Fix `sdwan_service_lan_vpn_interface_ipsec_feature` and `sdwan_transport_wan_vpn_interface_ipsec_feature` failing on SD-WAN Manager 20.18.5 when `shutdown` is not set: the default sent is now `false` from 20.18.5 and stays `true` on earlier versions
- Fix `sdwan_network_hierarchy_security_logging` assigning the same `server1` name to every high speed logging entry on SD-WAN Manager 20.18 and later, causing multiple HSL servers to be rendered inconsistently in the Manager UI. Each entry is now assigned a distinct `server1`-`server4` slot name; Manager versions below 20.18 are unaffected
- Fix `sdwan_transport_cellular_profile_feature` failing to create a profile with `profile_id = 1` on SD-WAN Manager 20.18+ (`Invalid Json Payload`, `networkSlicing`): the `networkSlicing` block is no longer sent when `slice_type` is not configured
- Fix generator to honor `minItems`/`maxItems` from the profile parcel JSON schemas: feature/policy resources now generate `SizeAtLeast`/`SizeAtMost` validators for nested lists (e.g. `sequences` in `sdwan_embedded_security_ngfw_policy`) and for string/integer sets (e.g. `source_data_ipv6_prefix_list_ids`, `protocol_name_list_ids`). Configurations that violate these limits, such as an explicitly empty list where the schema requires at least one item, are now rejected at plan time instead of by SD-WAN Manager at apply time

## 0.11.7

- Add `sdwan_policy_object_security_data_ipv6_prefix_list` resource and data source (SD-WAN Manager 20.18+)
- Add `sdwan_wan_edge_certificate_validate` and `sdwan_send_wan_edge_list_to_controllers` resources to manage WAN edge certificate validity and push the certificate list to the controllers, with drift detection based on the Manager's out-of-sync state
- Add 20.18 Security Object Group and Rule Set policy-object resources and data sources
- Add optional `name`-based lookup to the `sdwan_configuration_group` and `sdwan_policy_group` data sources, and to all feature profile data sources (`sdwan_system_feature_profile`, `sdwan_transport_feature_profile`, `sdwan_service_feature_profile`, `sdwan_cli_feature_profile`, `sdwan_other_feature_profile`, `sdwan_application_priority_feature_profile`, `sdwan_embedded_security_feature_profile`, `sdwan_dns_security_feature_profile`, `sdwan_sig_security_feature_profile`, `sdwan_sse_feature_profile`, `sdwan_topology_feature_profile`, `sdwan_policy_object_feature_profile`). Exactly one of `id` or `name` must be configured; `name` is resolved against the corresponding list endpoint.
- Add `sdwan_network_hierarchy_nodes` data source, resolving a list of Network Hierarchy site, group and region names in a single paginated API call, without requiring the hierarchy to be managed by this provider. `nodes` returns the UUID and type of every named node; `resolved_sites` and `container_sites` are the site view (named sites plus the members of named groups and regions), which `expand_containers = false` leaves empty
- Fix `sdwan_configuration_group` and `sdwan_policy_group` data sources failing with HTTP 500 (`CFGRP0014`/`PLGRP0014`) when the group has no associated devices: the device variables are now only read when devices exist
- Fix `sdwan_service_lan_vpn_feature`: `administrative_distance` on `ip_static_route_interface`/`ipv6_static_route_interface` `next_hop` and on `null0` IPv4 static routes now defaults to `1` when not set, fixing schema validation errors when it is omitted
- Fix generator to extract enum values from different oneOf branches.
- Fix generator to fall back to the attribute description from the definition when the model schema does not provide one.
- Fix `sdwan_sse_cisco_feature` and `sdwan_sse_zscaler_feature`: tracker_source_ip_variable can't be defined, provider insists on tracker_source_ip.
- Bump schema to `20.18.0` for the following application priority resources: `sdwan_application_priority_qos_policy`, `sdwan_application_priority_traffic_policy_policy`
- Add `hierarchy_ids` and `preferred_color_group_restrict` attributes to `sdwan_application_priority_traffic_policy_policy` resource and data source (SD-WAN Manager 20.18+)
- Bump schema to `20.18.0` for all `sdwan_policy_object_*` resources
- Add `signature_set` values `max-detect` and `no-rules-active` to `sdwan_policy_object_unified_intrusion_prevention`. These values are only accepted by SD-WAN Manager 20.18.1+; configuring them against an earlier Manager is rejected by the API at apply time
- Add `signature_set_id` attribute to `sdwan_policy_object_unified_intrusion_prevention` resource and data source, referencing a user-edited signature set parcel (SD-WAN Manager 20.18.1+). `signature_set` is now optional and mutually exclusive with `signature_set_id`; exactly one of the two must be set
- Fix `sdwan_policy_object_security_data_ipv4_prefix_list` accepting malformed `ip_prefix` values: the validation pattern is now anchored
- Note: `pattern` constraints for `sdwan_policy_object_security_url_allow_list`, `sdwan_policy_object_security_url_block_list`, `sdwan_policy_object_security_local_domain_list`, and `sdwan_policy_object_unified_url_filtering` are kept at the 20.15 specification for backward compatibility; Manager 20.18+ enforces narrower patterns server-side
- Note: `application`/`application_family` in `sdwan_policy_object_application_list` and `sdwan_policy_object_security_local_application_list` accept a narrower character set on Manager 20.18+
- Bump `sdwan_embedded_security_ngfw_policy` schema to `20.18.0`
- Bump `sdwan_embedded_security_policy` schema to `20.18.0`
- Deprecate `source_security_group_list_ids` and `destination_security_group_list_ids` in `sdwan_embedded_security_ngfw_policy`, use `source_object_group_list_ids` and `destination_object_group_list_ids` instead (SD-WAN Manager 20.18+)
- Fix generator to detect the `global` and `default` branches of an attribute when a schema branch lists several `optionType` values, e.g. `"enum": ["default", "global"]`

## 0.11.6

- Add `sdwan_scope` resource and data source
- Add `sdwan_service_appqoe_feature` resource and data source
- Add `sdwan_transport_cellular_controller_feature_associate_cellular_profile_feature` resource and data source, associating a `sdwan_transport_cellular_profile_feature` with a `sdwan_transport_cellular_controller_feature`
- Add `sdwan_transport_cellular_controller_feature_associate_gps_feature` resource and data source, associating a `sdwan_transport_gps_feature` with a `sdwan_transport_cellular_controller_feature`
- Add `source_interface` attribute to `collectors` on `sdwan_network_hierarchy_cflowd` resource and data source (SD-WAN Manager 20.18+)
- Bump `sdwan_custom_application` schema to `20.18.0`
- Fix `sdwan_service_lan_vpn_interface_svi_feature`: `track_omp = true` on `ipv4_vrrps`/`ipv6_vrrps` no longer sends an invalid `prefix_list`/`track_prefix_list` stub, fixing SCHVALID0001 errors
- Fix `sdwan_system_security_feature` sending `extended_anti_replay_window` with the SD-WAN Manager default of `256` when the attribute is not declared
- Fix `sdwan_transport_route_policy_feature`: an `accept` sequence with no `actions` no longer sends synthesized `setCommunity` defaults

## 0.11.5

- Update provider documentation: refresh tested platform versions to 20.12/20.15/20.18, restructure guides into "Getting Started - Configuration and Policy Groups" (new, recommended) and "Getting Started - Classic Templates"
- Add `sdwan_service_dual_router_ha_feature` resource and data source
- Bump schema to `20.18.0` for the following service resources: `sdwan_service_lan_vpn_interface_ethernet_feature`, `sdwan_service_routing_bgp_feature`, `sdwan_service_routing_eigrp_feature`, `sdwan_service_lan_vpn_feature`, `sdwan_service_lan_vpn_interface_svi_feature`, `sdwan_service_routing_ospf_feature`, `sdwan_service_route_policy_feature`, `sdwan_service_switchport_feature`, `sdwan_service_wireless_lan_feature`, `sdwan_service_ipv4_acl_feature`, `sdwan_service_lan_vpn_interface_gre_feature`, `sdwan_service_lan_vpn_interface_ipsec_feature`, `sdwan_service_object_tracker_feature`, `sdwan_service_routing_ospfv3_ipv4_feature`, `sdwan_service_routing_ospfv3_ipv6_feature`, `sdwan_service_tracker_feature`, `sdwan_service_ipv6_acl_feature`, `sdwan_service_object_tracker_group_feature`, `sdwan_service_tracker_group_feature`
- Bump `sdwan_service_multicast_feature` schema to `20.18.0`, adding `access_list_id` and `interval` attributes for `auto_rp_announces` (SD-WAN Manager 20.18+)
- Bump schema to `20.18.0` for the following transport resources: `sdwan_transport_cellular_profile_feature`, `sdwan_transport_routing_bgp_feature`, `sdwan_transport_wan_vpn_interface_ethernet_feature`, `sdwan_transport_management_vpn_feature`, `sdwan_transport_routing_ospf_feature`, `sdwan_transport_routing_ospfv3_ipv4_feature`, `sdwan_transport_routing_ospfv3_ipv6_feature`, `sdwan_transport_wan_vpn_feature`, `sdwan_transport_route_policy_feature`, `sdwan_transport_cellular_controller_feature`, `sdwan_transport_gps_feature`, `sdwan_transport_ipv4_acl_feature`, `sdwan_transport_ipv6_acl_feature`, `sdwan_transport_ipv6_tracker_group_feature`, `sdwan_transport_ipv6_tracker_feature`, `sdwan_transport_management_vpn_interface_ethernet_feature`, `sdwan_transport_t1_e1_controller_feature`, `sdwan_transport_tracker_group_feature`, `sdwan_transport_tracker_feature`, `sdwan_transport_wan_vpn_interface_cellular_feature`, `sdwan_transport_wan_vpn_interface_gre_feature`, `sdwan_transport_wan_vpn_interface_ipsec_feature`, `sdwan_transport_wan_vpn_interface_t1_e1_serial_feature`
- Add `tunnel_interface_color_description` and `tunnel_interface_full_port_hop` attributes to `sdwan_transport_wan_vpn_interface_cellular_feature` and `sdwan_transport_wan_vpn_interface_t1_e1_serial_feature` resources and data sources (SD-WAN Manager 20.18+)
- Deprecate `tunnel_interface_port_hop` in `sdwan_transport_wan_vpn_interface_cellular_feature` and `sdwan_transport_wan_vpn_interface_t1_e1_serial_feature`: deprecated in favor of `tunnel_interface_full_port_hop` on Manager 20.18+
- Add network hierarchy UUID support for topology resources (SD-WAN Manager 20.18+):
  - `sdwan_topology_custom_control_feature`: Add `target_inbound_hierarchy_uuids`, `target_outbound_hierarchy_uuids`, and `hierarchy_uuids` (in match entries) attributes
  - `sdwan_topology_hub_spoke_feature`: Add `selected_hierarchy_hubs`, `spoke_hierarchy_uuids`, and `hub_hierarchy_uuids` attributes
  - `sdwan_topology_mesh_feature`: Add `hierarchy_uuids` attribute
  - Site-name-based targeting continues to be supported on Manager 20.18+ alongside the new hierarchy-UUID attributes; site-based match entries have display issue in the GUI.
  - Note: "By Tag Rules" is not yet implemented and will be included in an upcoming release
  - Fix acceptance/data-source tests for these three resources sending both the sites and hierarchy_uuids targeting families at once
- Fix `sdwan_network_hierarchy_node` rejecting a `group` nested under a `region` parent with `Parent group '<name>' not found in network hierarchy`. A `region` can now parent a `group` (as well as a `site`); it still cannot parent another `region`.
- Fix `sdwan_network_hierarchy_node`'s `address` attribute crashing with `Received unknown value, however the target type cannot handle unknown values` when set from a `for_each`-derived expression (e.g. `address = try(each.value.address, null)`). No change to the `address = { street = ..., ... }` syntax.
- Mark `flow_active_timeout`, `flow_inactive_timeout`, `flow_refresh_time`, `flow_sampling_interval`, and `protocol` as `Required` on `sdwan_network_hierarchy_cflowd` to match SD-WAN Manager's API schema, which rejects a request omitting any of them
- Fix `sdwan_network_hierarchy_cflowd` crashing with `Received unknown value, however the target type cannot handle unknown values` when `collectors` is set from a `for_each`-derived expression
- Fix `sdwan_topology_group` and `sdwan_activate_topology_group` producing an unwanted re-activation right after `terraform import`, caused by the internal `feature_versions` bookkeeping attribute
- Fix `sdwan_activate_topology_group` documentation subcategory: now grouped under "Topology Groups" instead of the generic resources section
- Fix non-contiguous integer range validation (anyOf pattern) for `vpnId`
- Fix `sdwan_tag` resource create replaces all existing device tag associations instead of adding membership

## 0.11.4

- Add `sdwan_other_trustsec_feature` resource and data source (SD-WAN Manager 20.18+)
- Add OR-of-AND conditional support via nested `and:` on conditions in `conditional_attribute` (e.g. `operator: or` + conditions each carrying `and:` sub-conditions) with a simpler single-shape approach
- Extend `force_include` (formerly `include_empty_value`) to scalar attributes: `toBody` now emits `{optionType:"global"}` without a value key for scalars (previously List/Set only), and `fromBody` guards scalar reads with `va.Exists()` to prevent phantom zero values on refresh
- Rename definition YAML attribute `include_empty_value` to `force_include` for clarity (the old name implied an empty value was written, which is only true for List/Set; for scalars it simply forces the field into the payload)
- Fix profile parcel resources reporting phantom/stale nested list entries by rebuilding lists from the SD-WAN Manager API response on every read, making the controller the authoritative source for list membership
- Bump `sdwan_system_banner_feature` schema to `20.18.0`
- Bump `sdwan_system_basic_feature` schema to `20.18.0`
- Bump `sdwan_system_bfd_feature` schema to `20.18.0`
- Bump `sdwan_system_global_feature` schema to `20.18.0`
- Bump `sdwan_system_ipv4_device_access_feature` schema to `20.18.0`
- Bump `sdwan_system_logging_feature` schema to `20.18.0`
- Bump `sdwan_system_mrf_feature` schema to `20.18.0`
- Bump `sdwan_system_ntp_feature` schema to `20.18.0`
- Bump `sdwan_system_omp_feature` schema to `20.18.0`
- Bump `sdwan_system_security_feature` schema to `20.18.0`
- Bump `sdwan_system_snmp_feature` schema to `20.18.0`
- Add `deploy_on_out_of_date` provider attribute (env: `SDWAN_DEPLOY_ON_OUT_OF_DATE`, default: `true`) to automatically detect and re-deploy out-of-date devices in `sdwan_configuration_group` and `sdwan_policy_group` resources during refresh
- Fix `sdwan_custom_application` resource/data source failing to read, update, or delete objects created against SD-WAN Manager 20.18, caused by the `POST /template/policy/customapp` endpoint no longer returning the created object's ID synchronously on that version (async task-based creation only)
- Validate acceptance test suite against SD-WAN Manager 20.18 and fix test-data/fixture issues surfaced by tightened API validation on that version
- Add `SDWAN_ISE` acceptance test tag to gate `sdwan_policy_object_security_identity_list` and `sdwan_policy_object_security_scalable_group_tag_list` tests
- Fix import diffs for `omp_tag` and `preference` attributes in the `sdwan_custom_control_topology_policy_definition` resource
- Fix `sdwan_attach_feature_device_template` perpetual diff on "Adaptive QoS" (`qos-adaptive`) variables: Manager returns identical column titles (e.g. `Default Downstream (Kbps)`) for all qos-adaptive fields on VPN-interface feature templates, causing the provider to collapse them all to the same variable name `Kbps`. The provider now resolves the real variable name from the composing feature template's `qos-adaptive.*` `vipVariableName`
- The `sdwan_security_policy` resource now supports multiple high-speed logging entries via `high_speed_logging_entries` block. The `high_speed_logging_server_source_interface` attribute has been moved to `source_interface` within each entry.
- Add `feature_versions` support in the `sdwan_topology_group` and `sdwan_activate_topology_group` resources
- Add convergent drift detection to `sdwan_activate_topology_group`: a new computed `deployed_version` attribute captures the group's server-side version after each activation, so removing a parcel or referenced object (which Terraform cannot signal at plan time) is detected on the next read and the group is automatically re-activated to converge
- Add `sdwan_network_hierarchy_node` resource and data source; controllers assignment for regions is not supported due to solution limitations. After creating a region, assign controllers manually via SD-WAN Manager GUI.
- Add `sdwan_network_hierarchy_cflowd` resource and data source
- Add `sdwan_network_hierarchy_security_logging` resource and data source
- Fix `sdwan_policy_group` device variables being sent with the wrong JSON type by resolving each variable's type from the `device/variables/schema` API (matching existing `sdwan_configuration_group` behavior)

## 0.11.3

- Fix issue where deleting a single device with tag removes this tag across all devices
- Add `sdwan_topology_group` resource and data source
- Add `sdwan_topology_feature_profile` resource and data source
- Add `sdwan_activate_topology_group` resource
- Add `sdwan_topology_custom_control_feature` resource and data source
- Add `sdwan_topology_mesh_feature` resource and data source
- Add `sdwan_topology_hub_spoke_feature` resource and data source
- Add `sdwan_custom_application` resource and data source
- Add `sdwan_sse_feature_profile` resource and data source
- Add `sdwan_sse_cisco_feature` resource and data source
- Add `sdwan_sse_zscaler_feature` resource and data source
- Fix integer validator generation for attributes with only a minimum or maximum bound, including schemas where one side of the bound is 0
- Fix profile parcel default generation to prefer explicit JSON schema defaults over the first enum value. (Note - this impacts the generated default of `sdwan_system_omp_feature.holdtime from 60 to 300` which will be pushed, once changing the sdwan_system_omp_feature configuration after provider upgrade.)
- Fix `sdwan_tag` resource perpetual drift on SD-WAN Manager 20.18 by using individual tag endpoint instead of list endpoint for Read and Update operations.

## 0.11.2

- Fix issue where `sdwan_policy_group` and `sdwan_configuration_group` resources produce unexpected diffs after import
- Fix `sdwan_transport_routing_bgp_feature` and `sdwan_service_routing_bgp_feature` resources to correctly handle BGP ASDOT notation for `local_as`, `remote_as` and `as_number` device variables in configuration groups
- Fix issue where `sdwan_configuration_group` and `sdwan_policy_group` resources trigger a configuration repush to all associated devices when only a single device variable is changed
- Bump `sdwan_service_dhcp_server_feature` schema to `20.18.0`
- Bump `sdwan_system_aaa_feature` schema to `20.18.0`
- Fix issue where `sdwan_cflowd_policy_definition` allows  `all` instead of `both` for `protocol` field
- Add `sdwan_cloud_provider_settings` resource and data source
- Add validation to ensure that the SDWAN_URL is in proper format without a `/` at the end
- Add name-based lookup to profile parcel data sources
- Add `sdwan_policy_object_feature_profile_parcels` data source with `created_by` and `parcel_type` filters

## 0.11.1

- Fix issue where `sdwan_transport_cellular_profile_feature`, `sdwan_system_aaa_feature`, `sdwan_system_ntp_feature`, `sdwan_system_security_feature` and `sdwan_system_snmp_feature` resource produces unexpected changes for the encrypted attributes after the import.
- Fix issue where `per_tunnel_qos_mode` attribute set to spoke in `sdwan_transport_wan_vpn_interface_ethernet_feature` resource fails.
- Fix issue where `sdwan_service_lan_vpn_interface_ethernet_feature` fails to be configured if `port_channel_member_interface` is set to `true`
- Add support for API token authentication

## 0.11.0

- BREAKING CHANGE: Bump the minimum supported version of `sdwan_application_priority_qos_policy` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_dns_security_policy` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_dhcp_server_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_routing_bgp_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_routing_bgp_feature` to `20.15.0`
- Fix `Not Defined in Schema Attributes: data.routerPolicy` error in `sdwan_service_routing_eigrp_feature`
- Add `sdwan_policy_object_security_zone` resource and data source
- Fix issue where `sdwan_attach_feature_device_template` resource shows unexpected version changes after import
- Fix issue where `site_list_versions`, `vpn_list_versions` and `region_list_versions` attributes in `sdwan_centralized_policy` and `sdwan_activate_centralized_policy` resources are updated in-place after import
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_routing_eigrp_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_routing_ospf_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_routing_ospf_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_multicast_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_object_tracker_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_object_tracker_group_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_tracker_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_tracker_group_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_tracker_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_tracker_group_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_ipv6_tracker_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_ipv6_tracker_group_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_ipv4_device_access_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_ipv6_device_access_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_remote_access_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_performance_monitoring_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_flexible_port_speed_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_security_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_omp_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_ntp_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_logging_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_mrf_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_global_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_snmp_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_wireless_lan_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_interface_t1_e1_serial_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_ipv4_acl_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_ipv6_acl_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_ipv4_acl_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_ipv6_acl_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_route_policy_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_route_policy_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_cellular_controller_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_cellular_profile_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_gps_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_management_vpn_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_interface_cellular_feature` to `20.15.0`
- Add `sdwan_embedded_security_ngfw_policy` resource and data source
- Add `sdwan_embedded_security_policy` resource and data source
- Add `sdwan_application_priority_policy_settings` resource and data source
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_t1_e1_controller_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_interface_ethernet_feature_associate_dhcp_server_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_ethernet_interface_feature_associate_tracker_group_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_ethernet_interface_feature_associate_tracker_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_ethernet_ipsec_feature_associate_dhcp_server_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_ethernet_svi_feature_associate_dhcp_server_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_feature_associate_mulitcast_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_feature_associate_routing_bgp_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_feature_associate_routing_eigrp_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_feature_associate_routing_ospf_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_feature_associate_routing_ospfv3_ipv4_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_feature_associate_routing_ospfv3_ipv6_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_feature_associate_routing_bgp` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_feature_associate_routing_ospf` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_feature_associate_routing_ospfv3_ipv4` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_feature_associate_routing_ospfv3_ipv6` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_interface_cellular_feature_associate_tracker` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_interface_cellular_feature_associate_tracker_group` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_interface_ethernet_feature_associate_ipv6_tracker` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_interface_ethernet_feature_associate_ipv6_tracker_group` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_interface_ethernet_feature_associate_tracker` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_interface_ethernet_feature_associate_tracker_group` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_interface_gre_feature_associate_tracker` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_interface_ipsec_feature_associate_tracker` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_tag` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_management_vpn_interface_ethernet_feature` to `20.15.0`
- BREAKING CHANGE: add support for 20.18 and rename `ipv4_configuration_type` and `ipv6_configuration_type` parameters to `ipv4_address_type` and `ipv6_address_type` in `sdwan_transport_management_vpn_interface_ethernet_feature`, `sdwan_transport_wan_vpn_interface_ethernet_feature` and `sdwan_service_lan_vpn_interface_ethernet_feature`

## 0.10.0

- Fix idempotency issue with `sdwan_cisco_ospf_feature_template` properties `areas.stub` and `areas.nssa` causing unexpected updates after UI save operations and brownfield imports
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_other_ucse_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_other_thousandeyes_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_cli_config_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_aaa_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_banner_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_basic_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_bfd_feature` to `20.15.0`
- Fix issue where `qos_adaptive_bandwidth_downstream_variable` and `qos_adaptive_bandwidth_upstream_variable` attributes in `cisco_vpn_interface_feature_template` are updated during import
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_security_local_application_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_security_local_domain_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_security_ips_signature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_security_geolocation_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_security_identity_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_security_scalable_group_tag_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_sla_class_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_data_ipv6_prefix_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_ipv6_prefix_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_ipv4_prefix_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_standard_community_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_vpn_group` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_app_probe_class` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_preferred_color_group` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_unified_advanced_inspection_profile` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_unified_intrusion_prevention` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_unified_url_filtering` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_unified_advanced_malware_protection` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_unified_tls_ssl_decryption` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_unified_tls_ssl_profile` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_interface_ethernet_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_interface_ethernet_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_switchport_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_interface_ipsec` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_interface_ipsec` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_interface_gre` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_interface_svi` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_lan_vpn_interface_gre` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_configuration_group` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_group` to `20.15.0`
- Fix perpetual diff in `sdwan_configuration_group` resource for `topology_label` attribute when not specified in non-dual-edge configurations
- Fix intermittent 400 error when creating multiple `sdwan_security_policy` resources by implementing mutex for CREATE operations 

## 0.9.0

- Begins bumping UX 2.0 resources minimum support version from `20.12` to `20.15`. The process is ongoing and not all resources have been bumped to `20.15` yet so please check the minimum supported version and the changelog until all resources are supported.
- Add `sdwan_system_ca_certificate_feature` resource and data source
- Add `tunnel_bandwidth` attribute, which is automatically included when `tunnel_qos_mode` is set to `hub` in the `sdwan_cisco_vpn_interface_feature_template` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/429)
- Add `service` attribute, which is now automatically included when a `prefix` is configured under `ipv4_static_service_routes` in the `sdwan_cisco_vpn_feature_template` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/429)
- BREAKING CHANGE: Fix typo in `sdwan_application_priority_traffic_policy_policy` resource and data source - rename `source_data_ipv4_prefx_list_id` to `source_data_ipv4_prefix_list_id` and `source_data_ipv6_prefx_list_id` to `source_data_ipv6_prefix_list_id`
- BREAKING CHANGE: Refactor `max_number_of_prefixes`, `restart_interval` and `threshold` parameters under `ipv6_neighbors` section of `sdwan_service_routing_bgp_feature` and `sdwan_transport_routing_bgp_feature` resource
- Add default value for `administrative_distance` in `sdwan_transport_wan_vpn_feature`
- Fix issue where `fallback` in `sdwan_traffic_data_policy_definition` configuration is not applied correctly, causing the GUI to display it as enabled even when disabled in Terraform
- Use `Set` type for `set_parameters` in `sdwan_traffic_data_policy_definition`
- Fix setting `umbrella_api_secret_variable` and `umbrella_api_key_variable` in `sdwan_cisco_sig_credentials_feature_template`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_application_priority_feature_profile` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_cli_feature_profile` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_dns_security_feature_profile` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_embedded_security_feature_profile` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_other_feature_profile` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_feature_profile` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_feature_profile` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_sig_security_feature_profile` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_system_feature_profile` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_feature_profile` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_routing_ospfv3_ipv4_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_routing_ospfv3_ipv6_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_routing_ospfv3_ipv4_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_routing_ospfv3_ipv6_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_service_lan_vpn_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_transport_wan_vpn_feature` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_data_ipv4_prefix_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_security_fqdn_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_security_port_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_security_protocol_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_application_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_as_path_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_class_map` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_color_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_expanded_community_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_extended_community_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_mirror` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_policer` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_tloc_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_application_priority_traffic_policy_policy` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_security_url_allow_list` to `20.15.0`
- BREAKING CHANGE: Bump the minimum supported version of `sdwan_policy_object_security_url_block_list` to `20.15.0`
- Add warning when `sdwan_attach_feature_device_template` operations are skipped due to concurrent API activity
- Add `topology_label` attribute to `sdwan_configuration_group`
- Fix problem where `sdwan_activate_centralized_policy` fails to update when Controllers (vSmarts) are using CLI device template
- Fix problem where `sdwan_configuration_group` resource might fail to deploy configuration when CLI Add-on variable value is an integer value, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/559)
- Add Software Bill of Materials (SBOM) generation in SPDX and CycloneDX formats during releases

## 0.8.1

- Adds `sdwan_policy_object_security_protocol_list` resource and data source
- Change `definitions` attribute of `resource_sdwan_security_policy` resource to a set
- Add `sdwan_policy_object_unified_url_filtering` resource and data source
- Add `sdwan_policy_object_unified_advanced_malware_protection` resource and data source
- Add `sdwan_policy_object_unified_intrusion_prevention` resource and data source
- Add `sdwan_policy_object_unified_tls_ssl_profile` resource and data source
- Add `sdwan_policy_object_unified_tls_ssl_decryption` resource and data source
- Add `sdwan_policy_object_unified_advanced_inspection_profile` resource and data source
- Fix problem where `resource_sdwan_policy_group` deploy might fail if all variables are removed from payload
- Add `ip_type` support to `sdwan_zone_based_firewall_policy_definition` resource and data source
- Add `region_id`, `region_list_id`, and `role` to `sdwan_custom_control_topology_policy_definition` resource and data source
- Add `default_action` support to the `sdwan_application_aware_routing_policy_definition` resource and data source
- Use `Set` type for `qos_schedulers` in `sdwan_qos_map_policy_definition` resource and data source
- Add support for queue 0 in `sdwan_qos_map_policy_definition` resource which contains no class map id

## 0.8.0

- BREAKING CHANGE: Fix type of `port` attribute of `sdwan_port_list_policy_object` to support multiple values, [Link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/460)
- BREAKING CHANGE: Rename `target_interface` attribute of `sdwan_application_priority_qos_policy` resource to `target_interfaces`
- BREAKING CHANGE: Adds `ipv4_configuration_type` and `ipv6_configuration_type` to `sdwan_service_lan_vpn_interface_ethernet_feature` resource
- Add `community` support to the `sdwan_route_policy_definition` resource and data source
- BREAKING CHANGE: Change attribute `ipv4_nat_type` as always included in payload and remove from schema in `sdwan_service_lan_vpn_interface_ethernet_feature` resource
- Fix issue with `administrative_distance` attribute of `ipv4_static_routes` and `ipv6_static_routes` in `sdwan_service_lan_vpn_feature` resource causing errors when not provided with `next_hops` of static route configuration
- Fix issue with `ipv4_dhcp_distance` attribute of `sdwan_service_lan_vpn_interface_ethernet_feature` resource causing errors when not provided with `ipv4_configuration_type` set to `dynamic`
- Fix problem where `sdwan_cisco_secure_internet_gateway` resource fails to be deployed to a device during device template push, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/202)
- Fix problem where `sdwan_cedge_pim_feature_template` resource fails to be deployed to a device during device template push, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/534)
- BREAKING CHANGE: Fix type of `imcp_unreachable_allow`, `session_reclassify_allow`, and `unified_logging` in `sdwan_security_policy` resource and data source
- BREAKING CHANGE: Fix type of `max_incomplete_icmp_limit`, `max_incomplete_tcp_limit`, and `max_incomplete_upd_limit` in `sdwan_security_policy` resource and data source
- BREAKING CHANGE: Converts `source_zone` and `destination_zone` fields to `entries` list containing `source_zone`/`destination_zone` objects to support multiple entries in `sdwan_security_policy` resource and data source

## 0.7.1

- Fix issue, where concurrent update of `localized_policy` resources fails with `Failed to update variables` error
- Fix issue in `sdwan_attach_feature_device_template` resource where manual detachment of template in the UI is not recognized by Terraform, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/340)
- Fix issue with embedded objects in the `transport_acl` and `service_acl` resources and data sources, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/381)
- Adds `translate_rib_metric` support to the `sdwan_service_routing_bgp_feature` resource and data source
- Adds `translate_rib_metric` support to the `sdwan_service_routing_ospf_feature` resource and data source
- Adds `translate_rib_metric` support to the `sdwan_service_routing_ospfv3_ipv4_feature` resource and data source
- Adds `translate_rib_metric` support to the `sdwan_service_routing_ospfv3_ipv6_feature` resource and data source
- Use `Set` type for `match_entries` and `actions` in `sdwan_application_aware_routing_policy_definition`, `sdwan_custom_control_topology_policy_definition`, `sdwan_ipv4_acl_policy_definition`, `sdwan_ipv4_device_acl_policy_definition`, `sdwan_ipv6_acl_policy_definition`, `sdwan_ipv6_device_acl_policy_definition`, `sdwan_route_policy_definition`, `sdwan_traffic_data_policy_definition`, `sdwan_zone_based_firewall_policy_definition`

## 0.7.0

- BREAKING CHANGE: Rename `tls_ssl_profile_version` attribute of `sdwan_tls_ssl_decryption_policy_definition` resource to `tls_ssl_profile_policy_version`
- BREAKING CHANGE: Rename `sla_class_list` attribute of `sdwan_application_aware_routing_policy_definition` resource to `sla_class_list_id`
- BREAKING CHANGE: Rename `preferred_color_group_list` attribute of `sdwan_application_aware_routing_policy_definition` resource to `preferred_color_group_list_id`
- BREAKING CHANGE: Rename `preferred_color_group_list` attribute of `sdwan_traffic_data_policy_definition` resource to `preferred_color_group_list_id`
- Fix issue, where NAT IPv4 and IPv6 is always configured on `sdwan_transport_wan_vpn_interface_ethernet_feature`, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/485)
- Add missing options under `unsupported_features` attribute of `sdwan_configuration_group`, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/478)
- Add `sdwan_policy_group` resource and data source
- Adds `enhanced_app_aware_routing` support to the `sdwan_cisco_system_feature_template` resource and data source
- Add `gateway` attribute for `ipv4_static_routes` and `ipv6_static_routes` in `sdwan_service_lan_vpn_feature` resource
- BREAKING CHANGE: Rename `interface` attribute of `sdwan_cisco_vpn_feature_template` resource to `interfaces`
- Fix type of `interfaces` attribute of `sdwan_cisco_vpn_feature_template` under `ipv4_static_ipsec_routes` & `ipv4_static_gre_routes`, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/474)
- Fix type of `as_path_prepend` attribute of `sdwan_service_route_policy_feature` and `sdwan_transport_route_policy_feature`, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/474)
- Fix issue causing the `sdwan_policy_object_preferred_color_group` resource to fail, [Link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/495)
- BREAKING CHANGE: Refactor `max_number_of_prefixes`, `restart_interval` and `threshold` of `sdwan_service_routing_bgp_feature` resource, [Link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/475)

## 0.6.2

- Fix issue causing changes to applied feature templates to fail, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/417)
- Fix issue with service lan vpn feature when route-policy is not defined, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/450)
- Prevent updates to `sdwan_activate_centralized_policy` resources being reverted, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/452)
- BREAKING CHANGE: Fix type of `dscp` attribute of `sdwan_application_aware_routing_policy_definition` and `sdwan_traffic_data_policy_definition`, [Link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/460)
- Fix issue where required attributes were marked as optional in the documentation
- Fix issue causing `sdwan_transport_route_policy_feature` to fail to apply when `default_action` is set to `reject`, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/439)
- BREAKING CHANGE: Refactor `max_number_of_prefixes`, `restart_interval` and `threshold` of `sdwan_transport_routing_bgp_feature` resource, [Link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/413)

## 0.6.1

- BREAKING CHANGE: Replaces `no_authentication` attribute of `sdwan_transport_cellular_profile_feature` with `requires_authentication`
- Correctly apply default values with `sdwan_transport_route_policy_feature` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/410)
- Change `server_auth_order` attribute of `sdwan_system_aaa_feature` resource to a set, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/430)
- Support changes in `sdwan_system_mrf_feature` resource in version 20.13+, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/427)
- Applying default action with `ipv4_device_access_policy` or other resources can cause idempotency issues, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/412)
- Optimize and fix attachment of device template to multiple devices, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/417)

## 0.6.0

- Delete configuration group when an error is encountered during creation, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/390)
- Refresh devices of a configuration group before deletion, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/391)
- BREAKING CHANGE: Convert `feature_profiles` attribute of `sdwan_configuration_group` to set of strings and rename to `feature_profile_ids`
- Add `sdwan_tag` resource and data source
- Adds `sdwan_dns_security_policy` resource and data source

## 0.5.3

- Fix template rendering issue with `sdwan_cisco_vpn_interface_cellular_feature_template` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/378)
- Fix reading of lists in various features, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/380), [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/381)
- Add `sdwan_transport_wan_vpn_interface_cellular_feature_associate_tracker_feature` resource and data source
- Add `sdwan_transport_wan_vpn_interface_cellular_feature_associate_tracker_group_feature` resource and data source
- Add `sdwan_transport_wan_vpn_interface_gre_feature_associate_tracker_feature` resource and data source
- Add `sdwan_transport_wan_vpn_interface_ipsec_feature_associate_tracker_feature` resource and data source
- Add `sdwan_service_lan_vpn_interface_ethernet_feature_associate_tracker_feature` resource and data source
- Add `sdwan_service_lan_vpn_interface_ethernet_feature_associate_tracker_group_feature` resource and data source

## 0.5.2

- Update documentation categories
- Add `sdwan_service_dhcp_server_feature` resource and data source
- Add `sdwan_service_lan_vpn_interface_ethernet_feature_associate_dhcp_server_feature` resource and data source
- Add `sdwan_service_lan_vpn_interface_ipsec_feature_associate_dhcp_server_feature` resource and data source
- Add `sdwan_service_lan_vpn_interface_svi_feature_associate_dhcp_server_feature` resource and data source
- Add `hub` option to `tunnel_qos_mode` attribute of `sdwan_cisco_vpn_interface_cellular_feature` resource
- Add `cellular` template types to `sdwan_feature_device_template` resource

## 0.5.1

- Enhance update logic of policy objects, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/pull/360)
- Fix issue with `sdwan_other_ucse_feature` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/320)
- BREAKING CHANGE: Adds `gateway` attribute to `sdwan_transport_wan_vpn_feature` resource
- Allow port ranges in ACL feature resources, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/364)
- Add `sdwan_transport_cellular_controller_feature` resource and data source
- Add `sdwan_transport_cellular_profile_feature` resource and data source
- Add `sdwan_transport_wan_vpn_feature_associate_routing_bgp_feature` resource and data source
- Add `sdwan_transport_wan_vpn_feature_associate_routing_ospf_feature` resource and data source
- Add `sdwan_transport_wan_vpn_feature_associate_routing_ospfv3_ipv4_feature` resource and data source
- Add `sdwan_transport_wan_vpn_feature_associate_routing_ospfv3_ipv6_feature` resource and data source
- Add `sdwan_service_lan_vpn_feature_associate_routing_bgp_feature` resource and data source
- Add `sdwan_service_lan_vpn_feature_associate_routing_eigrp_feature` resource and data source
- Add `sdwan_service_lan_vpn_feature_associate_multicast_feature` resource and data source
- Add `sdwan_service_lan_vpn_feature_associate_routing_ospf_feature` resource and data source
- Add `sdwan_service_lan_vpn_feature_associate_routing_ospfv3_ipv4_feature` resource and data source
- Add `sdwan_service_lan_vpn_feature_associate_routing_ospfv3_ipv6_feature` resource and data source
- Add `sdwan_transport_wan_vpn_interface_ethernet_feature_associate_tracker_feature` resource and data source
- Add `sdwan_transport_wan_vpn_interface_ethernet_feature_associate_tracker_group_feature` resource and data source
- Add `sdwan_transport_wan_vpn_interface_ethernet_feature_associate_ipv6_tracker_feature` resource and data source
- Add `sdwan_transport_wan_vpn_interface_ethernet_feature_associate_ipv6_tracker_group_feature` resource and data source

## 0.5.0

- Add `sdwan_policy_object_application_list` resource and data source
- Add `sdwan_policy_object_sla_class_list` resource and data source
- Add `sdwan_policy_object_app_probe_class` resource and data source
- Add `sdwan_policy_object_as_path_list` resource and data source
- Add `sdwan_policy_object_vpn_group` resource and data source
- Add `sdwan_policy_object_security_data_ipv4_prefix_list` resource and data source
- Add `sdwan_policy_object_security_fqdn_list` resource and data source
- Add `sdwan_policy_object_security_geolocation_list` resource and data source
- Add `sdwan_policy_object_security_ips_signature` resource and data source
- Add `sdwan_policy_object_security_local_domain_list` resource and data source
- Add `sdwan_policy_object_security_port_list` resource and data source
- Add `sdwan_policy_object_security_scalable_group_tag_list` resource and data source
- Add `sdwan_policy_object_security_url_allow_list` resource and data source
- Add `sdwan_policy_object_security_url_block_list` resource and data source
- Add `sdwan_policy_object_preferred_color_group` resource and data source
- Add `sdwan_policy_object_security_identity_list` resource and data source
- Add `sdwan_policy_object_security_local_application_list` resource and data source
- Add `sdwan_policy_object_standard_community_list` resource and data source
- Add `sdwan_dns_security_feature_profile` resource and data source
- Add `sdwan_sig_security_feature_profile` resource and data source
- Add `sdwan_embedded_security_feature_profile` resource and data source
- Enhance `sdwan_configuration_group` resource and data source to support device associations, variables and deployment
- Add `sdwan_service_multicast_feature` resource and data source
- Add `sdwan_service_routing_eigrp_feature` resource and data source
- Add `sdwan_service_wireless_lan_feature` resource and data source
- Add `sdwan_transport_t1_e1_controller_feature` resource and data source
- Add import to `sdwan_attach_feature_device_template` and `sdwan_attach_feature_device_template` resources
- Add `sdwan_application_priority_traffic_policy_policy` resource and data source
- Add `sdwan_transport_ipv4_acl_feature` resource and data source
- Add `sdwan_service_ipv4_acl_feature` resource and data source
- Add `sdwan_transport_ipv6_acl_feature` resource and data source
- Add `sdwan_service_ipv6_acl_feature` resource and data source
- Add workaround for issue when deleting security policy objects where the reference count is not updated
- BREAKING CHANGE: Adds `ipv4_configuration_type` and `ipv6_configuration_type` to `sdwan_transport_management_vpn_interface_ethernet_feature` resource
- BREAKING CHANGE: Adds `ipv4_configuration_type` and `ipv6_configuration_type` to `sdwan_transport_wan_vpn_interface_ethernet_feature` resource
- BREAKING CHANGE: Adds `gateway` to `sdwan_transport_management_vpn_feature` resource

## 0.4.1

- Update documentation categories

## 0.4.0

- Fix issue when reading deleted `sdwan_cli_config_profile_parcel` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/291)
- Add `sdwan_transport_tracker_group_feature` resource and data source
- Add `sdwan_transport_tracker_feature` resource and data source
- Add `sdwan_service_tracker_group_feature` resource and data source
- Add `sdwan_transport_ipv6_tracker_group_feature` resource and data source
- Add `sdwan_service_object_tracker_feature` resource and data source
- Add `sdwan_service_object_tracker_group_feature` resource and data source
- BREAKING CHANGE: Rename `enable_crl_check` attribute of `sdwan_system_remote_access_profile_parcel` resource to `enable_certificate_list_check`
- BREAKING CHANGE: Rename `psk_selection` attribute of `sdwan_system_remote_access_profile_parcel` resource to `psk_authentication_type`
- BREAKING CHANGE: Rename `aaa_derive_name_identity` attribute of `sdwan_system_remote_access_profile_parcel` resource to `aaa_derive_name_from_peer_identity`
- BREAKING CHANGE: Rename `aaa_derive_name_domain` attribute of `sdwan_system_remote_access_profile_parcel` resource to `aaa_derive_name_from_peer_domain`
- BREAKING CHANGE: Removes `any_connect_eap_profile_download_status` and `any_connect_eap_profile_file_name` attributes of `sdwan_system_remote_access_profile_parcel`
- Add `sdwan_policy_object_feature_profile` resource and data source
- Add `sdwan_policy_object_class_map` resource and data source
- Add `sdwan_policy_object_color_list` resource and data source
- Add `sdwan_policy_object_data_ipv6_prefix_list` resource and data source
- Add `sdwan_policy_object_data_ipv4_prefix_list` resource and data source
- Add `sdwan_policy_object_tloc_list` resource and data source
- Add `sdwan_policy_object_expanded_community_list` resource and data source
- Add `sdwan_policy_object_extended_community_list` resource and data source
- Add `sdwan_policy_object_mirror` resource and data source
- Add `sdwan_policy_object_policer` resource and data source
- Add `sdwan_policy_object_ipv4_prefix_list` resource and data source
- Add `sdwan_policy_object_ipv6_prefix_list` resource and data source
- Add `sdwan_other_feature_profile` resource and data source
- Add `sdwan_other_ucse_feature` resource and data source
- Add `sdwan_other_thousandeyes_feature` resource and data source
- Add `sdwan_transport_gps_feature` resource and data source
- Add `sdwan_transport_routing_ospf_feature` resource and data source
- Add `sdwan_transport_routing_ospfv3_ipv4_feature` resource and data source
- Add `sdwan_transport_routing_ospfv3_ipv6_feature` resource and data source
- Add `sdwan_service_routing_ospf_feature` resource and data source
- Add `sdwan_service_routing_ospfv3_ipv4_feature` resource and data source
- Add `sdwan_service_routing_ospfv3_ipv6_feature` resource and data source
- Add `sdwan_service_routing_bgp_feature` resource and data source
- Add `sdwan_service_switchport_feature` resource and data source
- Add `sdwan_transport_route_policy_feature` resource and data source
- Add `sdwan_service_route_policy_feature` resource and data source
- BREAKING CHANGE: Rename all profile parcel resources and data sources being used in configuration groups to "Features" with a `_feature` suffix
- BREAKING CHANGE: Rename `sdwan_application_priority_qos_policy_profile_parcel` resource and data source to `sdwan_application_priority_qos_policy`
- Fix issue when reading deleted `sdwan_configuration_group` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/297)
- BREAKING CHANGE: Rename `service_lan_vpn_profile_parcel_id` attribute of `sdwan_service_lan_vpn_interface_ethernet_feature`, `sdwan_service_lan_vpn_interface_gre_feature`, `sdwan_service_lan_vpn_interface_ipsec_feature` and `sdwan_service_lan_vpn_interface_svi_feature` resource to `service_lan_vpn_feature_id`
- BREAKING CHANGE: Rename `transport_management_vpn_profile_parcel_id` attribute of `sdwan_transport_management_vpn_interface_ethernet_feature` resource to `transport_management_vpn_feature_id`
- BREAKING CHANGE: Rename `transport_wan_vpn_profile_parcel_id` attribute of `sdwan_transport_wan_vpn_interface_cellular_feature`, `sdwan_transport_wan_vpn_interface_ethernet_feature`, `sdwan_transport_wan_vpn_interface_gre_feature`, `sdwan_transport_wan_vpn_interface_ipsec_feature` and `sdwan_transport_wan_vpn_interface_t1_e1_serial_feature` resource to `transport_wan_vpn_feature_id`

## 0.3.13

- Add workaround for issue when concurrently deleting security policy objects where the reference count is not updated
- BREAKING CHANGE: Remove default value of `failure_mode` attribute of `sdwan_security_policy` resource

## 0.3.12

- Add `protocol_type` attribute to `sdwan_zone_based_firewall_policy_definition` resource and data source
- Fix payload issue with `sdwan_cisco_sig_credentials_feature_template` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/247)

## 0.3.11

- Add workaround for issue when concurrently deleting localized policy objects where the reference count is not updated

## 0.3.10

- Add `sdwan_transport_management_vpn_interface_ethernet_profile_parcel` resource and data source
- Add `sdwan_service_lan_vpn_interface_ethernet_profile_parcel` resource and data source
- Fix type of `controller_group_list` attribute of `sdwan_cisco_system_feature_template` resource and data source, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/243)
- Add `sdwan_application_priority_feature_profile` resource and data source
- Add `sdwan_application_priority_qos_policy_profile_parcel` resource and data source
- Add `sdwan_transport_wan_vpn_interface_ethernet_profile_parcel` resource and data source
- Add support for `bfd_metrics_exporting` and `exporting_interval` in `sdwan_cflowd_policy_definition` resource and data source, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/122)
- Add `sdwan_zone_based_firewall_policy_definition` resource and data source, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/246)
- BREAKING CHANGE: Rename `basic_configuration_description` attribute of `sdwan_transport_management_vpn_interface_ethernet_profile_parcel` resource to `interface_description`, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/270)
- BREAKING CHANGE: Rename `basic_configuration_description` attribute of `sdwan_transport_management_vpn_profile_parcel` resource to `vpn_description`, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/270)
- BREAKING CHANGE: Rename `ipv4_route_gateway_next_ho` attribute of `sdwan_transport_management_vpn_profile_parcel` resource to `next_hops`, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/266)
- Add workaround for issue when deleting localized policy objects where the reference count is not updated
- Add `sdwan_service_lan_vpn_interface_ipsec_profile_parcel` resource and data source
- Add `sdwan_service_lan_vpn_interface_gre_profile_parcel` resource and data source
- Add `sdwan_service_lan_vpn_interface_svi_profile_parcel` resource and data source
- Add `sdwan_transport_wan_vpn_interface_gre_profile_parcel` resource and data source
- Add `sdwan_transport_wan_vpn_interface_ipsec_profile_parcel` resource and data source
- Add `sdwan_transport_wan_vpn_interface_t1_e1_serial_profile_parcel` resource and data source
- Add `sdwan_transport_wan_vpn_interface_cellular_profile_parcel` resource and data source
- Add `sdwan_system_ipv4_device_access_profile_parcel` resource and data source
- Add `sdwan_system_ipv6_device_access_profile_parcel` resource and data source

## 0.3.9

- Fix issue with rendering feature template payloads
- Add `sdwan_transport_routing_bgp_profile_parcel` resource and data source
- Add `sdwan_service_lan_vpn_profile_parcel` resource and data source
- Add `sdwan_system_ntp_profile_parcel` resource and data source
- Add `sdwan_system_performance_monitoring_profile_parcel` resource and data source
- Handle 429 responses with retry logic
- Add `sdwan_system_remote_access_profile_parcel` resource and data source
- Add `sdwan_transport_ipv6_tracker_profile_parcel` resource and data source
- Add `sdwan_service_tracker_profile_parcel` resource and data source
- Use existing variable values if none are provided with `sdwan_attach_feature_device_template` resource
- Add `sdwan_cli_config_profile_parcel` resource and data source
- Add `sdwan_system_logging_profile_parcel` resource and data source
- Add `sdwan_transport_management_vpn_profile_parcel` resource and data source
- Fix issue when updating certain policy definitions, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/230)

## 0.3.8

- Add `sdwan_system_flexible_port_speed_profile_parcel` resource and data source
- Add `sdwan_system_mrf_profile_parcel` resource and data source
- Add `sdwan_system_snmp_profile_parcel` resource and data source
- Add `sdwan_system_basic_profile_parcel` resource and data source
- Fix issue with deleted feature profile resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/204)
- Add `sdwan_transport_wan_vpn_profile_parcel` resource and data source
- Add `advertise_hub_tlocs`, `all_hubs_are_equal`, `tloc_list_id`, `ipv4_prefix_list_ids`, `ipv6_prefix_list_ids` and `preference` to `sdwan_hub_and_spoke_topology_policy_definition` resource and data source
- Fix issue with deleted profile parcel resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/204)
- Fix issue with incorrect feature template payloads, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/213)
- Add warning and continue if there are no changes to deploy with `sdwan_attach_feature_device_template` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/220)
- Add `sdwan_system_security_profile_parcel` resource and data source
- Fix issue with `dot1x_enable` attribute of `sdwan_switchport_feature_template` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/219)
- Add possible types to `sdwan_localized_policy` and `sdwan_feature_device_template` resource
- Add `type` read-only attribute to localized policy definitions
- Add `type` read-only attribute to centralized policy definitions
- Add `sdwan_configuration_group` resource and data source

## 0.3.7

- Add `tracker`, `interval`, `interval_variable` and `zscaler_surrogate_refresh_time` to `sdwan_cisco_secure_internet_gateway_feature_template` resource and data source
- Add `sdwan_cisco_trustsec_feature_template` resource and data source
- Add `sdwan_cisco_vpn_interface_gre_feature_template` resource and data source
- Add `sdwan_cellular_profile_feature_template` resource and data source
- Add `sdwan_cedge_igmp_feature_template` resource and data source
- Add `sdwan_cedge_multicast_feature_template` resource and data source
- Add `sdwan_cisco_wireless_lan_feature_template` resource and data source
- Add `sdwan_gps_feature_template` resource and data source
- Add `sdwan_eigrp_feature_template` resource and data source
- Add `sdwan_cedge_pim_feature_template` resource and data source
- Add `sdwan_cisco_ospfv3_feature_template` resource and data source
- Add `sdwan_security_app_hosting_feature_template` resource and data source
- Add `sdwan_cellular_cedge_profile_feature_template` resource and data source
- Add `sdwan_vpn_interface_cellular_feature_template` resource and data source
- Add `sdwan_vpn_interface_dsl_pppoa_feature_template` resource and data source
- Add `sdwan_vpn_interface_dsl_pppoe_feature_template` resource and data source
- Add `sdwan_vpn_interface_ethernet_pppoe_feature_template` resource and data source
- Add `sdwan_vpn_interface_dsl_ipoe_feature_template` resource and data source
- Add `sdwan_vpn_interface_multilink_feature_template` resource and data source
- Add `sdwan_vpn_interface_t1_e1_serial_feature_template` resource and data source
- Add `sdwan_cellular_controller_feature_template` resource and data source
- BREAKING CHANGE: Increases the minimum version for all profile parcel resource and data sources to 20.12.0
- Fix issue when changing multiple already deployed templates including device templates
- Fix error when refreshing state of `sdwan_attach_feature_device_template` resource and device template does no longer exist
- Fix refreshing state of empty lists in responses
- Fix issue with empty `action_entries` list in `sdwan_route_policy_definition` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/186)

## 0.3.6

- Fix issue with address family configuration of `sdwan_cisco_bgp_feature_template` resource
- Fix issue with area configuration of `sdwan_cisco_ospf_feature_template` resource
- BREAKING CHANGE: Rename `send_lifetime` attribute of `sdwan_cisco_security_feature_template` resource to `send_lifetime_local`
- BREAKING CHANGE: Rename `accept_lifetime` attribute of `sdwan_cisco_security_feature_template` resource to `accept_lifetime_local`
- Improve error handling when detaching device templates
- Fix templating issue with `sdwan_cisco_vpn_interface_feature_template` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/165)
- Fix templating issue with `sdwan_cisco_sig_credentials_feature_template` resouce, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/162)
- Enable `global` flag for `sdwan_cisco_sig_credentials_feature_template` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/163)
- Fix templating issue with `sdwan_cisco_secure_internet_gateway_feature_template` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/164)
- Fix templating issue with `sdwan_cisco_secure_internet_gateway_feature_template` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/160)
- BREAKING CHANGE: Rename `aup_enabled` attribute of `sdwan_cisco_secure_internet_gateway_feature_template` resource and data source to `zscaler_aup_enabled`
- BREAKING CHANGE: Rename `aup_block_internet_until_accepted` attribute of `sdwan_cisco_secure_internet_gateway_feature_template` resource and data source to `zscaler_aup_block_internet_until_accepted`
- BREAKING CHANGE: Rename `aup_force_ssl_inspection` attribute of `sdwan_cisco_secure_internet_gateway_feature_template` resource and data source to `zscaler_aup_force_ssl_inspection`
- BREAKING CHANGE: Rename `aup_timeout` attribute of `sdwan_cisco_secure_internet_gateway_feature_template` resource and data source to `zscaler_aup_timeout`
- Fix templating of certain boolean values, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/133), [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/134)
- BREAKING CHANGE: Rename `dot1x_voice_vlan` attribute of `sdwan_switchport_feature_template` resource and data source to `voice_vlan`
- Use `set` type for list attributes with primitive values
- Fix templating issue with `sdwan_cisco_security_feature_template` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/157)
- Fix templating of endpoint and object trackers with `sdwan_cisco_system_feature_template` resource, [link](https://github.com/CiscoDevNet/terraform-provider-sdwan/issues/159)

## 0.3.5

- Fix import operation of profile parcel resources
- BREAKING CHANGE: Convert `protocol`, `source_port`, `destination_port` attribute of `sdwan_application_aware_routing_definition` to strings to support multiple values
- Add `sdwan_system_omp_profile_parcel` resource and data source
- Add `sdwan_security_policy` resource and data source
- BREAKING CHANGE: Rename `von_configurations` attribute of `sdwan_cedge_aaa_feature_template` resource and data source to `vpn_configurations`
- Add `strict` and `fallbackToBestPath` options to SLA class action parameters of `sdwan_application_aware_routing_policy_definition` resource and data source
- BREAKING CHANGE: Rename `radius_dynamic_author_cts_authorization_list` attribute of `sdwan_cedge_aaa_feature_template` resource and data source to `radius_trustsec_cts_authorization_list`
- Add option to configure `ipv6-unicast` address families to `sdwan_cisco_bgp_feature_template` resource and data source
- Add `stub` and `nssa` options to `sdwan_cisco_ospf_feature_template` resource and data source

## 0.3.4

- Add `sdwan_switchport_feature_template` resource and data source
- Add `sdwan_vpn_interface_svi_feature_template` resource and data source

## 0.3.3

- Fix next hop action and match entry of `sdwan_route_policy_definition` resource and data source

## 0.3.2

- BREAKING CHANGE: Rename `source_port` attribute to `source_ports` of `sdwan_ipv4_acl_policy_definition` resource and data source
- BREAKING CHANGE: Rename `destination_port` attribute to `destination_ports` of `sdwan_ipv4_acl_policy_definition` resource and data source
- BREAKING CHANGE: Rename `source_port` attribute to `source_ports` of `sdwan_ipv6_acl_policy_definition` resource and data source
- BREAKING CHANGE: Rename `destination_port` attribute to `destination_ports` of `sdwan_ipv6_acl_policy_definition` resource and data source
- BREAKING CHANGE: Rename `source_port` attribute to `source_ports` of `sdwan_ipv4_device_acl_policy_definition` resource and data source
- BREAKING CHANGE: Rename `source_port` attribute to `source_ports` of `sdwan_ipv6_device_acl_policy_definition` resource and data source
- Add `traffic_class` attribute to `sdwan_ipv6_acl_policy_definition` resource and data source
- Fix next hop action entry of `sdwan_route_policy_definition` resource and data source

## 0.3.1

- Fix idempotency issue with DNS redirect configuration of `sdwan_traffic_data_policy_definition` resource
- Add option to select both `gre` and `ipsec` encaps for local TLOC set action of `sdwan_traffic_data_policy_definition` resource
- Fix issue with `exportTo` action entry of `sdwan_custom_control_topology_policy_definition` resource
- Fix issue with service TLOC lists of `sdwan_traffic_data_policy_definition` resource

## 0.3.0

- Add `sdwan_system_feature_profile` resource and data source
- Add `sdwan_service_feature_profile` resource and data source
- Add `sdwan_transport_feature_profile` resource and data source
- Add `sdwan_cli_feature_profile` resource and data source
- Add `sdwan_system_aaa_profile_parcel` resource and data source
- Add `sdwan_system_banner_profile_parcel` resource and data source
- Add `sdwan_system_bfd_profile_parcel` resource and data source
- Fix issue with `sdwan_centralized_policy` not accepting all valid parameters
- Fix issue with `sdwan_custom_control_topology_policy_definition` not accepting all possible values
- BREAKING CHANGE: Convert `protocol`, `source_port`, `destination_port` attributes of `sdwan_traffic_data_policy_definition` to strings to support multiple values
- Fix issue with `sdwan_traffic_data_policy_definition` not supporting local and restrict options
- Add `sdwan_dns_security_policy_definition` resource and data source
- Add `sdwan_system_global_profile_parcel` resource and data source
- BREAKING CHANGE: Rename `sdwan_acl_policy_definition` resource and data source to `sdwan_ipv4_acl_policy_definition` and update attributes
- BREAKING CHANGE: Rename `sdwan_device_acl_policy_definition` resource and data source to `sdwan_ipv4_device_acl_policy_definition` and update attributes
- Add `sdwan_ipv6_acl_policy_definition` resource and data source
- Add `sdwan_ipv6_device_acl_policy_definition` resource and data source

## 0.2.11

- Fix idempotency issue with various resource and boolean values
- Remove redundant `per_tunnel_qos` and `per_tunnel_qos_aggregator` attributes from `sdwan_cisco_vpn_interface_feature_template` resource and data source
- Add `base_action` attribute to `sdwan_custom_control_topology_policy_definition` resource and data source
- Add `base_action` attribute to `sdwan_traffic_data_policy_definition` resource and data source
- Allow full path variables in `sdwan_attach_feature_device_template` resource `variables` section
- Always include empty lists in payloads to fix various GUI compatibility issues
- Skip `sdwan_attach_feature_device_template` template detachment when device template is no longer attached

## 0.2.10

- Fix issue with `sdwan_cisco_ospf_feature_template` resource when not configuring route policies
- Fix issue with `sdwan_cisco_snmp_feature_template` resource when configuring SNMPv2
- Add `sdwan_device` data source
- Add `sdwan_vedge_inventory` data source
- Fix idempotency issue with `sdwan_cisco_ospf_feature_template` resource when enabling `default_information_originate`

## 0.2.9

- Add `sdwan_advanced_malware_protection_policy_definition` resource and data source
- BREAKING CHANGE: Rename `group` attribute of `sdwan_cedge_aaa_feature_template` resource and data source to `groups` and fix type
- Use type `Set` for `device_types` attributes of feature template resources and data sources
- Add `sdwan_tls_ssl_decryption_policy_definition` resource and data source
- Add `sdwan_advanced_inspection_profile_policy_definition` resource and data source

## 0.2.8

- Correctly populate system-level variables when attaching existing (factory default) feature templates
- Add `sdwan_intrusion_prevention_policy_definition` resource and data source
- Add `sdwan_tls_ssl_profile_policy_definition` resource and data source
- BREAKING CHANGE: Rename `timers_spf_initial_holf` attribute of `sdwan_cisco_ospf_feature_template` resource and data source to `timers_spf_initial_hold`
- Fix issue with setting an `omp_tag` match condition using a `sdwan_route_policy_definition` resource

## 0.2.7

- Add option to feature template data sources to identify templates by its name

## 0.2.6

- Fix deployment of attached device templates without feature template changes

## 0.2.5

- Add `sdwan_local_application_list_policy_object` resource and data source
- Add `sdwan_domain_list_policy_object` resource and data source
- Add `sdwan_ips_signature_list_policy_object` resource and data source
- Add `sdwan_allow_url_list_policy_object` resource and data source
- Add `sdwan_block_url_list_policy_object` resource and data source
- Add `sdwan_zone_list_policy_object` resource and data source
- Add `sdwan_port_list_policy_object` resource and data source
- Add `sdwan_protocol_list_policy_object` resource and data source
- Add `sdwan_geo_location_list_policy_object` resource and data source
- Add `sdwan_data_fqdn_prefix_list_policy_object` resource and data source
- Add `sdwan_object_group_policy_definition` resource and data source
- Add `sdwan_rule_set_policy_definition` resource and data source

## 0.2.4

- BREAKING CHANGE: Rename `ipv6_adresses` attribute of `sdwan_cisco_vpn_interface_feature_template` resource and data source to `ipv6_addresses`

## 0.2.3

- Add `sdwan_centralized_policy` resource and data source
- Add `sdwan_activate_centralized_policy` resource

## 0.2.2

- Add `sdwan_application_aware_routing_policy_definition` resource and data source
- Add `sdwan_cflowd_policy_definition` resource and data source
- Add `sdwan_traffic_data_policy_definition` resource and data source
- Add `set_parameters` attribute to `sdwan_acl_policy_definition` resource and data source
- BREAKING CHANGE: Remove `dscp` and `next_hop` attributes of `sdwan_acl_policy_definition` resource and data source
- BREAKING CHANGE: Rename `layer2cos` attribute of `sdwan_rewrite_rule_policy_definition` resource and data source to `layer2_cos`
- BREAKING CHANGE: Remove `entries` attribute of `sdwan_class_map_policy_object` resource and data source
- BREAKING CHANGE: Remove `entries` attribute of `sdwan_app_probe_class_policy_object` resource and data source
- BREAKING CHANGE: Remove `entries` attribute of `sdwan_mirror_policy_object` resource and data source
- BREAKING CHANGE: Remove `entries` attribute of `sdwan_policer_policy_object` resource and data source
- BREAKING CHANGE: Remove `entries` attribute of `sdwan_preferred_color_group_policy_object` resource and data source
- BREAKING CHANGE: Remove `entries` attribute of `sdwan_sla_class_policy_object` resource and data source
- Add `app_probe_class_version` attribute to `sdwan_sla_class_policy_object` resource and data source

## 0.2.1

- Add `sdwan_cisco_ospf_feature_template` resource and data source
- Add `sdwan_cisco_vpn_interface_ipsec_feature_template` resource and data source
- Add `sdwan_cisco_secure_internet_gateway_feature_template` resource and data source
- Add `sdwan_hub_and_spoke_topology_policy_definition` resource and data source
- Add `sdwan_mesh_topology_policy_definition` resource and data source
- Add `sdwan_custom_control_topology_policy_definition` resource and data source
- Add `sdwan_vpn_membership_policy_definition` resource and data source

## 0.2.0

- BREAKING CHANGE: Completely revamped the provider based on `github.com/netascode/terraform-provider-sdwan` codebase, replacing all existing resources and data sources

## 0.1.0 (July 23, 2021)

- Initial Release


