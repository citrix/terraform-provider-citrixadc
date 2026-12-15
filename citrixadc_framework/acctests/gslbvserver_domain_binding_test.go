/*
Copyright 2016 Citrix Systems, Inc

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package citrixadc

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/citrix/adc-nitro-go/resource/config/gslb"
	"github.com/citrix/adc-nitro-go/service"
	"github.com/citrix/terraform-provider-citrixadc/citrixadc_framework/utils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const testAccGslbvserver_domain_binding_basic = `

resource "citrixadc_gslbvserver_domain_binding" "tf_gslbvserver_domain_binding"{
	name = citrixadc_gslbvserver.tf_gslbvserver.name
	domainname = "www.exampledomain.com"
	backupipflag = false
	}
  resource "citrixadc_gslbvserver" "tf_gslbvserver" {
	dnsrecordtype = "A"
	name          = "GSLB-East-Coast-Vserver"
	servicetype   = "HTTP"
	}
`

const testAccGslbvserver_domain_binding_basic_step2 = `
  resource "citrixadc_gslbvserver" "tf_gslbvserver" {
	dnsrecordtype = "A"
	name          = "GSLB-East-Coast-Vserver"
	servicetype   = "HTTP"
	}
`

const testAccGslbvserver_domain_bindingDataSource_basic = `

resource "citrixadc_gslbvserver_domain_binding" "tf_gslbvserver_domain_binding"{
	name = citrixadc_gslbvserver.tf_gslbvserver.name
	domainname = "www.exampledomain.com"
	backupipflag = false
}
resource "citrixadc_gslbvserver" "tf_gslbvserver" {
	dnsrecordtype = "A"
	name          = "GSLB-East-Coast-Vserver"
	servicetype   = "HTTP"
}

data "citrixadc_gslbvserver_domain_binding" "tf_gslbvserver_domain_binding" {
	name = citrixadc_gslbvserver_domain_binding.tf_gslbvserver_domain_binding.name
	domainname = citrixadc_gslbvserver_domain_binding.tf_gslbvserver_domain_binding.domainname
	depends_on = [citrixadc_gslbvserver_domain_binding.tf_gslbvserver_domain_binding]
}
`

func TestAccGslbvserver_domain_binding_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGslbvserver_domain_bindingDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccGslbvserver_domain_binding_basic,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckGslbvserver_domain_bindingExist("citrixadc_gslbvserver_domain_binding.tf_gslbvserver_domain_binding", nil),
				),
			},
			{
				Config: testAccGslbvserver_domain_binding_basic_step2,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckGslbvserver_domain_bindingNotExist("citrixadc_gslbvserver_domain_binding.tf_gslbvserver_domain_binding", "GSLB-East-Coast-Vserver,www.exampledomain.com"),
				),
			},
		},
	})
}

func testAccCheckGslbvserver_domain_bindingExist(n string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No gslbvserver_domain_binding id is set")
		}

		if id != nil {
			if *id != "" && *id != rs.Primary.ID {
				return fmt.Errorf("Resource ID has changed!")
			}

			*id = rs.Primary.ID
		}

		// Use the shared utility function to get a configured client
		client, err := testAccGetFrameworkClient()
		if err != nil {
			return fmt.Errorf("Failed to get test client: %v", err)
		}

		bindingId := rs.Primary.ID

		idMap, _, err := utils.ParseIdString(bindingId, []string{"name", "domainname"}, nil)
		if err != nil {
			return err
		}
		name := idMap["name"]
		domainname := idMap["domainname"]

		findParams := service.FindParams{
			ResourceType:             "gslbvserver_domain_binding",
			ResourceName:             name,
			ResourceMissingErrorCode: 258,
		}
		dataArr, err := client.FindResourceArrayWithParams(findParams)

		// Unexpected error
		if err != nil {
			return err
		}

		// Iterate through results to find the one with the matching domainname
		found := false
		for _, v := range dataArr {
			if v["domainname"].(string) == domainname {
				found = true
				break
			}
		}

		if !found {
			return fmt.Errorf("gslbvserver_domain_binding %s not found", n)
		}

		return nil
	}
}

func testAccCheckGslbvserver_domain_bindingNotExist(n string, id string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		// Use the shared utility function to get a configured client
		client, err := testAccGetFrameworkClient()
		if err != nil {
			return fmt.Errorf("Failed to get test client: %v", err)
		}

		idMap, _, err := utils.ParseIdString(id, []string{"name", "domainname"}, nil)
		if err != nil {
			return err
		}
		name := idMap["name"]
		domainname := idMap["domainname"]

		findParams := service.FindParams{
			ResourceType:             "gslbvserver_domain_binding",
			ResourceName:             name,
			ResourceMissingErrorCode: 258,
		}
		dataArr, err := client.FindResourceArrayWithParams(findParams)

		// Unexpected error
		if err != nil {
			return err
		}

		// Iterate through results to hopefully not find the one with the matching domainname
		found := false
		for _, v := range dataArr {
			if v["domainname"].(string) == domainname {
				found = true
				break
			}
		}

		if found {
			return fmt.Errorf("gslbvserver_domain_binding %s was found, but it should have been destroyed", n)
		}

		return nil
	}
}

func testAccCheckGslbvserver_domain_bindingDestroy(s *terraform.State) error {
	// Use the shared utility function to get a configured client
	client, err := testAccGetFrameworkClient()
	if err != nil {
		return fmt.Errorf("Failed to get test client: %v", err)
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "citrixadc_gslbvserver_domain_binding" {
			continue
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No name is set")
		}

		_, err := client.FindResource(service.Gslbvserver_domain_binding.Type(), rs.Primary.ID)
		if err == nil {
			return fmt.Errorf("gslbvserver_domain_binding %s still exists", rs.Primary.ID)
		}

	}

	return nil
}

func TestAccGslbvserver_domain_bindingDataSource_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccGslbvserver_domain_bindingDataSource_basic,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.citrixadc_gslbvserver_domain_binding.tf_gslbvserver_domain_binding", "name", "GSLB-East-Coast-Vserver"),
					resource.TestCheckResourceAttr("data.citrixadc_gslbvserver_domain_binding.tf_gslbvserver_domain_binding", "domainname", "www.exampledomain.com"),
				),
			},
		},
	})
}

// testAccgslbvserver_domain_binding_upgrade_basic mirrors testAccGslbvserver_domain_binding_basic
// using only SDK v2 attribute names, so it is valid under BOTH the last SDK v2 release (2.2.0)
// schema and the current framework schema. The resource label is kept identical so the Exist /
// Destroy helpers and the state address match.
const testAccgslbvserver_domain_binding_upgrade_basic = `

resource "citrixadc_gslbvserver_domain_binding" "tf_gslbvserver_domain_binding"{
	name = citrixadc_gslbvserver.tf_gslbvserver.name
	domainname = "www.exampledomain.com"
	backupipflag = false
	}
  resource "citrixadc_gslbvserver" "tf_gslbvserver" {
	dnsrecordtype = "A"
	name          = "GSLB-East-Coast-Vserver"
	servicetype   = "HTTP"
	}
`

// TestAccGslbvserver_domain_binding_sdkv2StateUpgrade verifies that state written by the last
// SDK v2 release (with the legacy comma-joined ID) is refreshed and re-applied cleanly by the
// current framework provider.
//
//	Step 1: create the binding with citrix/citrixadc 2.2.0 (SDK v2). State carries the legacy
//	        ID "name,domainname".
//	Step 2: the SAME config served by the current framework provider. Terraform refreshes the
//	        legacy-id state through the framework Read (exercising utils.ParseIdString on the
//	        legacy id) then plans/applies. The framework Read does NOT recompute the ID
//	        (gslbvserver_domain_bindingSetAttrFromGet leaves data.Id untouched), so the legacy
//	        ID is retained after the upgrade.
func TestAccGslbvserver_domain_binding_sdkv2StateUpgrade(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		CheckDestroy: testAccCheckGslbvserver_domain_bindingDestroy,
		Steps: []resource.TestStep{
			{
				// Create with the last SDK v2 release from the registry.
				ExternalProviders: map[string]resource.ExternalProvider{
					"citrixadc": {
						Source:            "citrix/citrixadc",
						VersionConstraint: "2.0.0",
					},
				},
				Config: testAccgslbvserver_domain_binding_upgrade_basic,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckGslbvserver_domain_bindingExist("citrixadc_gslbvserver_domain_binding.tf_gslbvserver_domain_binding", nil),
					resource.TestCheckResourceAttr("citrixadc_gslbvserver_domain_binding.tf_gslbvserver_domain_binding", "id", "GSLB-East-Coast-Vserver,www.exampledomain.com"),
				),
			},
			{
				// Refresh/plan/apply the legacy-id state through the current framework provider.
				// The framework Read re-derives the canonical new-format id from name+domainname,
				// so after the upgrade the id is the key:value form (legacy->new-format only).
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{expectNoReplace()},
				},
				Config: testAccgslbvserver_domain_binding_upgrade_basic,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckGslbvserver_domain_bindingExist("citrixadc_gslbvserver_domain_binding.tf_gslbvserver_domain_binding", nil),
					resource.TestCheckResourceAttr("citrixadc_gslbvserver_domain_binding.tf_gslbvserver_domain_binding", "id", "name:GSLB-East-Coast-Vserver,domainname:www.exampledomain.com"),
				),
			},
		},
	})
}

func TestAccGslbvserver_domain_binding_import(t *testing.T) {
	const resAddr = "citrixadc_gslbvserver_domain_binding.tf_gslbvserver_domain_binding"

	// Backward-compat: import via the LEGACY SDK v2 id. Rebuild the legacy positional id from
	// the current canonical key:value id (raw values, only the keys actually set, in legacy
	// order: name,domainname) so it matches exactly what SDK v2 wrote.
	legacyID := func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resAddr]
		if !ok {
			return "", fmt.Errorf("resource not found in state: %s", resAddr)
		}
		kv := map[string]string{}
		for _, p := range strings.Split(rs.Primary.ID, ",") {
			if i := strings.Index(p, ":"); i >= 0 {
				v, _ := url.QueryUnescape(p[i+1:])
				kv[p[:i]] = v
			}
		}
		ordr := []string{"name", "domainname"}
		parts := make([]string, 0, len(ordr))
		for _, k := range ordr {
			if v, ok := kv[k]; ok {
				parts = append(parts, v)
			}
		}
		// Fallback: a positional (non key:value) id has no key:value parts to reorder; import it as-is.
		if len(parts) == 0 {
			return rs.Primary.ID, nil
		}
		return strings.Join(parts, ","), nil
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGslbvserver_domain_bindingDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccGslbvserver_domain_binding_basic,
			},
			{
				Config:                  testAccGslbvserver_domain_binding_basic,
				ResourceName:            resAddr,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"backupipflag"},
			},
			{Config: testAccGslbvserver_domain_binding_basic, ResourceName: resAddr, ImportState: true, ImportStateIdFunc: legacyID, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"backupipflag"}},
		},
	})
}

func TestAccGslbvserver_domain_binding_selfHealing(t *testing.T) {
	const resAddr = "citrixadc_gslbvserver_domain_binding.tf_gslbvserver_domain_binding"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGslbvserver_domain_bindingDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccGslbvserver_domain_binding_basic,
				Check:  resource.ComposeTestCheckFunc(testAccCheckGslbvserver_domain_bindingExist(resAddr, nil)),
			},
			{
				PreConfig: func() {
					client, err := testAccGetFrameworkClient()
					if err != nil {
						t.Fatalf("self-healing: client: %v", err)
					}
					if err := client.DeleteResourceWithArgs(service.Gslbvserver_domain_binding.Type(), "GSLB-East-Coast-Vserver", []string{"domainname:www.exampledomain.com"}); err != nil {
						t.Fatalf("self-healing: out-of-band delete failed: %v", err)
					}
				},
				Config: testAccGslbvserver_domain_binding_basic,
				Check:  resource.ComposeTestCheckFunc(testAccCheckGslbvserver_domain_bindingExist(resAddr, nil)),
			},
		},
	})
}

// --- GH #1493: SDK v2 upgrade and in-place edits ---

const testAccGslbvserver_domain_binding_gh1493 = `
resource "citrixadc_gslbvserver_domain_binding" "tf_gh1493" {
	name       = "tf_gh1493_gslb"
	domainname = "gh1493.example.com"
	ttl        = %d
}
`

// testAccGslbvserverDomainBindingGh1493Parent creates the parent GSLB vserver out of band,
// so the config holds only the binding (as in the issue), and deletes it afterwards.
func testAccGslbvserverDomainBindingGh1493Parent(t *testing.T) {
	client, err := testAccGetFrameworkClient()
	if err != nil {
		t.Fatalf("Failed to get test client: %v", err)
	}
	vs := gslb.Gslbvserver{Name: "tf_gh1493_gslb", Servicetype: "HTTP", Dnsrecordtype: "A"}
	if _, err := client.AddResource(service.Gslbvserver.Type(), vs.Name, &vs); err != nil {
		t.Fatalf("Failed to create parent gslbvserver: %v", err)
	}
	t.Cleanup(func() { _ = client.DeleteResource(service.Gslbvserver.Type(), vs.Name) })
}

// Upgrading from 2.3.2 with backupipflag omitted must plan no change.
func TestAccGslbvserver_domain_binding_gh1493_sdkv2UpgradeOmittedBackupipflag(t *testing.T) {
	cfg := fmt.Sprintf(testAccGslbvserver_domain_binding_gh1493, 5)
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t); testAccGslbvserverDomainBindingGh1493Parent(t) },
		CheckDestroy: testAccCheckGslbvserver_domain_bindingDestroy,
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"citrixadc": {Source: "citrix/citrixadc", VersionConstraint: "2.3.2"},
				},
				Config: cfg,
			},
			{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Config:                   cfg,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// A ttl change must replace the binding (a bound domain cannot be re-bound).
func TestAccGslbvserver_domain_binding_gh1493_ttlChangeReplaces(t *testing.T) {
	const res = "citrixadc_gslbvserver_domain_binding.tf_gh1493"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t); testAccGslbvserverDomainBindingGh1493Parent(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGslbvserver_domain_bindingDestroy,
		Steps: []resource.TestStep{
			{Config: fmt.Sprintf(testAccGslbvserver_domain_binding_gh1493, 5)},
			{
				Config: fmt.Sprintf(testAccGslbvserver_domain_binding_gh1493, 10),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(res, plancheck.ResourceActionReplace)},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckGslbvserver_domain_bindingExist(res, nil),
					resource.TestCheckResourceAttr(res, "ttl", "10"),
				),
			},
		},
	})
}
