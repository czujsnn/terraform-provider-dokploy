resource "dokploy_project" "main" {
  name        = "my-project"
  description = "My project"
}

# Reference the default "production" environment that Dokploy
# creates automatically with every project.
data "dokploy_environment" "production" {
  project_id = dokploy_project.main.id
  name       = "production"
}

resource "dokploy_application" "app" {
  name           = "my-app"
  app_name       = "my-app"
  environment_id = data.dokploy_environment.production.id

  source_type = "git"
}
