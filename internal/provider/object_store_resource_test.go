package provider

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestCreateObjectStoreResource(t *testing.T) {
	storeName1 := "terraform-provider-momento-test-" + acctest.RandString(8)
	storeName2 := "terraform-provider-momento-test-" + acctest.RandString(8)
	poolName1 := "terraform-provider-momento-test-" + acctest.RandString(8)
	poolName2 := "terraform-provider-momento-test-" + acctest.RandString(8)
	allPoolNames := []string{poolName1, poolName2}

	iamRole := "arn:aws:iam::123456789012:role/MomentoMetricsRole"
	region := "us-east-1"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// Each TestStep represents one `terraform apply`
		Steps: []resource.TestStep{
			// Create an object store
			{
				Config: testAccObjectStoreConfig(storeName1, poolName1, allPoolNames),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("momento_object_store.test", "Create"),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("momento_object_store.test", "name", storeName1),
					resource.TestCheckResourceAttr("momento_object_store.test", "pool_name", poolName1),
				),
			},
			// Renaming an object store should be rejected
			{
				Config:      testAccObjectStoreConfig(storeName2, poolName1, allPoolNames),
				ExpectError: regexp.MustCompile("Object Store Cannot Be Renamed"),
			},
			// Moving an object store should be rejected, even to an existing pool
			{
				Config:      testAccObjectStoreConfig(storeName1, poolName2, allPoolNames),
				ExpectError: regexp.MustCompile("Object Store Cannot Be Moved"),
			},
			// Enabling persistence should be allowed
			// No role
			// Disable persistence
			// Test ImportState method (imports existing resources)
			{
				ResourceName:      "momento_object_store.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Destroying should still work with a renamed object store
			{
				Config:  testAccObjectStoreConfig(storeName2, poolName1, allPoolNames),
				Destroy: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("momento_object_store.test", "Destroy"),
					},
				},
			},
		},
	})
}

func objectStorePoolsAsString(poolNames []string) string {
	var pools strings.Builder
	for _, poolName := range poolNames {
		fmt.Fprintf(&pools, `
resource "momento_capacity_pool" "%[2]s" {
  timeouts { create = "3m" }

  name = %[1]q
  provisioning = {
    cluster = {
      instance_type      = "t4g.small",
      shard_count        = 1,
      replicas_per_shard = 0,
      zones = [
	    "usw2-az3",
		"usw2-az1"
	  ]
    }
  }
}
`, poolName, resourceName(poolName))
	}
	return pools.String()
}

func testAccObjectStoreConfig(storeName string, poolNameForObjectStore string, poolNames []string) string {
	return fmt.Sprintf(`
resource "momento_object_store" "test" {
  name = %[1]q
  pool_name = momento_capacity_pool.%[2]s.name
}

%[3]s
`, storeName, resourceName(poolNameForObjectStore), objectStorePoolsAsString(poolNames))
}

func testAccObjectStoreConfigWithPersistence(
	storeName string, poolNameForObjectStore string, poolNames []string,
	s3IamRole string, region *string,
) string {
	var regionString string
	if region != nil {
		regionString = fmt.Sprintf(`region = %q`, *region)
	}
	return fmt.Sprintf(`
resource "momento_object_store" "test" {
  name = %[1]q
  pool_name = momento_capacity_pool.%[2]s.name
  persistence = {
    s3 = {
      iam_role_arn = %[4]q
      %[5]s
    }
  }
}

%[3]s
`, storeName, resourceName(poolNameForObjectStore), objectStorePoolsAsString(poolNames), s3IamRole, regionString)
}
