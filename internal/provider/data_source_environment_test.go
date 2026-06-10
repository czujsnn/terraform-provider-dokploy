package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccEnvironmentDataSource(t *testing.T) {
	host := os.Getenv("DOKPLOY_HOST")
	apiKey := os.Getenv("DOKPLOY_API_KEY")

	if host == "" || apiKey == "" {
		t.Skip("DOKPLOY_HOST and DOKPLOY_API_KEY must be set for acceptance tests")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Look up the default "production" environment by name
			{
				Config: testAccEnvironmentDataSourceConfigByName(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.dokploy_environment.test", "name", "production"),
					resource.TestCheckResourceAttrSet("data.dokploy_environment.test", "id"),
					resource.TestCheckResourceAttrSet("data.dokploy_environment.test", "project_id"),
				),
			},
			// Look up an explicitly created environment by ID
			{
				Config: testAccEnvironmentDataSourceConfigByID(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.dokploy_environment.test", "name", "staging"),
					resource.TestCheckResourceAttrSet("data.dokploy_environment.test", "id"),
				),
			},
		},
	})
}

func testAccEnvironmentDataSourceConfigByName() string {
	return fmt.Sprintf(`
provider "dokploy" {
  host    = "%s"
  api_key = "%s"
}

resource "dokploy_project" "test" {
  name        = "test-env-ds-project"
  description = "Test project for environment data source"
}

data "dokploy_environment" "test" {
  project_id = dokploy_project.test.id
  name       = "production"
}
`, os.Getenv("DOKPLOY_HOST"), os.Getenv("DOKPLOY_API_KEY"))
}

func testAccEnvironmentDataSourceConfigByID() string {
	return fmt.Sprintf(`
provider "dokploy" {
  host    = "%s"
  api_key = "%s"
}

resource "dokploy_project" "test" {
  name        = "test-env-ds-project"
  description = "Test project for environment data source"
}

resource "dokploy_environment" "staging" {
  project_id = dokploy_project.test.id
  name       = "staging"
}

data "dokploy_environment" "test" {
  project_id = dokploy_project.test.id
  id         = dokploy_environment.staging.id
}
`, os.Getenv("DOKPLOY_HOST"), os.Getenv("DOKPLOY_API_KEY"))
}
