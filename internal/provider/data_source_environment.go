package provider

import (
	"context"
	"fmt"

	"github.com/ahmedali6/terraform-provider-dokploy/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &EnvironmentDataSource{}
var _ datasource.DataSourceWithConfigValidators = &EnvironmentDataSource{}

func NewEnvironmentDataSource() datasource.DataSource {
	return &EnvironmentDataSource{}
}

type EnvironmentDataSource struct {
	client *client.DokployClient
}

type EnvironmentDataSourceModel struct {
	ID          types.String `tfsdk:"id"`
	ProjectID   types.String `tfsdk:"project_id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
}

func (d *EnvironmentDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_environment"
}

func (d *EnvironmentDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a single Dokploy environment within a project, by name or by ID. " +
			"Useful for referencing the default 'production' environment that Dokploy creates automatically with every project.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The unique identifier of the environment. Exactly one of `id` or `name` must be set.",
			},
			"project_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the project the environment belongs to.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The name of the environment (e.g. 'production'). Exactly one of `id` or `name` must be set.",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "Description of the environment.",
			},
		},
	}
}

func (d *EnvironmentDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
		),
	}
}

func (d *EnvironmentDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*client.DokployClient)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", fmt.Sprintf("Expected *client.DokployClient, got: %T", req.ProviderData))
		return
	}
	d.client = client
}

func (d *EnvironmentDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data EnvironmentDataSourceModel
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Environments are read via their parent project
	project, err := d.client.GetProject(data.ProjectID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to Read Project", err.Error())
		return
	}

	var found *client.Environment
	for i, env := range project.Environments {
		if !data.ID.IsNull() && env.ID == data.ID.ValueString() {
			found = &project.Environments[i]
			break
		}
		if !data.Name.IsNull() && env.Name == data.Name.ValueString() {
			found = &project.Environments[i]
			break
		}
	}

	if found == nil {
		if !data.ID.IsNull() {
			resp.Diagnostics.AddError(
				"Environment Not Found",
				fmt.Sprintf("No environment with ID '%s' exists in project '%s'.", data.ID.ValueString(), data.ProjectID.ValueString()),
			)
		} else {
			resp.Diagnostics.AddError(
				"Environment Not Found",
				fmt.Sprintf("No environment with name '%s' exists in project '%s'.", data.Name.ValueString(), data.ProjectID.ValueString()),
			)
		}
		return
	}

	data.ID = types.StringValue(found.ID)
	data.Name = types.StringValue(found.Name)
	data.Description = types.StringValue(found.Description)

	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}
