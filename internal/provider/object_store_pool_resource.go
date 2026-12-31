package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/boolvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &ObjectStorePoolResource{}
	_ resource.ResourceWithConfigure   = &ObjectStorePoolResource{}
	_ resource.ResourceWithModifyPlan  = &ObjectStorePoolResource{}
	_ resource.ResourceWithImportState = &ObjectStorePoolResource{}
)

func NewObjectStorePoolResource() resource.Resource {
	return &ObjectStorePoolResource{}
}

// ObjectStorePoolResource defines the resource implementation.
type ObjectStorePoolResource struct {
	httpClient    *http.Client
	httpEndpoint  string
	httpAuthToken string
}

type ObjectStorePoolClusterProvisioningModel struct {
	InstanceType     types.String   `tfsdk:"instance_type"`
	ShardCount       types.Int32    `tfsdk:"shard_count"`
	ReplicasPerShard types.Int32    `tfsdk:"replicas_per_shard"`
	Zones            []types.String `tfsdk:"zones"`
}

type ObjectStorePoolProvisioningModel struct {
	Flex    *FlexProvisioningModel                   `tfsdk:"flex"`
	Cluster *ObjectStorePoolClusterProvisioningModel `tfsdk:"cluster"`
}

// ObjectStorePoolResourceModel describes the resource data model.
type ObjectStorePoolResourceModel struct {
	Id           types.String                     `tfsdk:"id"`
	Name         types.String                     `tfsdk:"name"`
	Provisioning ObjectStorePoolProvisioningModel `tfsdk:"provisioning"`
	Timeouts     timeouts.Value                   `tfsdk:"timeouts"`
}

func (r *ObjectStorePoolResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_object_store_pool"
}

func (r *ObjectStorePoolResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "An Object Store Pool.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The ID of the Object Store Pool.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the Object Store Pool.",
				Required:            true,
			},
			"provisioning": schema.SingleNestedAttribute{
				MarkdownDescription: "The provisioning configuration for the Pool's capacity. The mode is fixed when the Pool is created.",
				Required:            true,
				Attributes: map[string]schema.Attribute{
					"flex": schema.SingleNestedAttribute{
						Description: "A provisioning mode where you specify capacity and replication bounds, and Momento sizes the Pool within them. Flex mode is sometimes called \"managed mode\".",
						Optional:    true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("cluster")),
						},
						Attributes: map[string]schema.Attribute{
							"capacity": schema.SingleNestedAttribute{
								MarkdownDescription: "The Pool's available capacity bounds, in GiB.",
								Required:            true,
								Attributes: map[string]schema.Attribute{
									"min_gib": schema.Int32Attribute{
										MarkdownDescription: "The minimum requested available capacity, in GiB. Set equal to the maximum to pin capacity.",
										Required:            true,
									},
									"max_gib": schema.Int32Attribute{
										MarkdownDescription: "The maximum requested available capacity, in GiB.",
										Required:            true,
									},
								},
							},
							"replication": schema.SingleNestedAttribute{
								MarkdownDescription: "The Pool's replication bounds.",
								Required:            true,
								Attributes: map[string]schema.Attribute{
									"min_replicas_per_shard": schema.Int32Attribute{
										MarkdownDescription: "The minimum replicas per shard. Set equal to the maximum to pin replication.",
										Required:            true,
									},
									"max_replicas_per_shard": schema.Int32Attribute{
										MarkdownDescription: "The maximum replicas per shard.",
										Required:            true,
									},
								},
							},
							"family": schema.StringAttribute{
								MarkdownDescription: "The capacity family to use. When omitted, the Pool resolves to the cell's current default and pins it (see `resolved_family`).",
								Optional:            true,
							},
							"resolved_family": schema.StringAttribute{
								MarkdownDescription: "The capacity family the Pool is using: either `family`, or the cell default it resolved at the time `family` was omitted.",
								Computed:            true,
								PlanModifiers: []planmodifier.String{
									stringplanmodifier.UseStateForUnknown(),
								},
							},
							"zones": schema.ListAttribute{
								MarkdownDescription: "The availability zone IDs across which the Pool's nodes are placed. Must contain at least one zone.",
								Required:            true,
								ElementType:         types.StringType,
								Validators: []validator.List{
									listvalidator.SizeAtLeast(1),
								},
							},
						},
					},
					"cluster": schema.SingleNestedAttribute{
						Description: "A provisioning mode where you specify the instance type, shard count, replicas per shard, and AZ placement directly. Cluster mode is sometimes called \"explicit mode\".",
						Optional:    true,
						Attributes: map[string]schema.Attribute{
							"instance_type": schema.StringAttribute{
								MarkdownDescription: "The instance type for the Pool's nodes (for example, r7g.xlarge).",
								Required:            true,
							},
							"shard_count": schema.Int32Attribute{
								MarkdownDescription: "The number of shards in the Pool.",
								Required:            true,
							},
							"replicas_per_shard": schema.Int32Attribute{
								MarkdownDescription: "The number of replicas per shard.",
								Required:            true,
							},
							"zones": schema.ListAttribute{
								MarkdownDescription: "The availability zone IDs across which the Pool's nodes are placed. Must contain at least one zone.",
								Required:            true,
								ElementType:         types.StringType,
								Validators: []validator.List{
									listvalidator.SizeAtLeast(1),
								},
							},
						},
					},
				},
			},
			"metrics_config": schema.SingleNestedAttribute{
				MarkdownDescription: "Optional configuration for exporting CloudWatch metrics. When omitted, the Pool inherits your account-wide metrics config.",
				Optional:            true,
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"disabled": schema.BoolAttribute{
						Description: "Disable delivery of this Pool's metrics to your CloudWatch account.",
						Optional:    true,
						Computed:    true,
						Validators: []validator.Bool{
							boolvalidator.Equals(true),
							boolvalidator.ExactlyOneOf(
								path.MatchRelative().AtParent().AtName("cloud_watch"),
								path.MatchRelative().AtParent().AtName("inherit"),
							),
						},
					},
					"cloud_watch": schema.SingleNestedAttribute{
						Description: "Deliver this Pool's metrics to your CloudWatch account.",
						Optional:    true,
						Attributes: map[string]schema.Attribute{
							"iam_role_arn": schema.StringAttribute{
								MarkdownDescription: "The ARN of the IAM role that Momento will assume to export metrics.",
								Required:            true,
							},
							"region": schema.StringAttribute{
								MarkdownDescription: "The AWS region where the metrics will be exported to. When omitted, defaults to the region this Pool runs in.",
								Optional:            true,
							},
						},
					},
					"inherit": schema.BoolAttribute{
						Description: "Remove this Pool's specific metrics config and inherit your account-wide default.",
						Optional:    true,
						Computed:    true,
						Validators: []validator.Bool{
							boolvalidator.Equals(true),
						},
					},
				},
			},
		},

		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
	}
}

func (r *ObjectStorePoolResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	clients, ok := req.ProviderData.(MomentoClients)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected MomentoClients, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.httpClient = clients.httpClient
	r.httpEndpoint = clients.httpEndpoint
	r.httpAuthToken = clients.httpAuthToken
}

type ObjectStorePoolClusterProvisioningData struct {
	InstanceType     string   `json:"instance_type"`
	ShardCount       uint32   `json:"shard_count"`
	ReplicasPerShard uint32   `json:"replicas_per_shard"`
	Zones            []string `json:"zones"`
}

type ObjectStoreProvisioningData struct {
	Flex    *FlexProvisioningData                   `json:"managed"`  // Must match flexApiFieldKey
	Cluster *ObjectStorePoolClusterProvisioningData `json:"explicit"` // Must match clusterApiFieldKey
}

type ObjectStorePoolData struct {
	Name         string                      `json:"name"`
	Provisioning ObjectStoreProvisioningData `json:"provisioning"`
	Status       string                      `json:"status"`
}

func buildObjectStorePoolProvisioningRequest(provisioning ObjectStorePoolProvisioningModel, family any) any {
	var rawZones []types.String
	if provisioning.Flex != nil {
		rawZones = provisioning.Flex.Zones
	} else if provisioning.Cluster != nil {
		rawZones = provisioning.Cluster.Zones
	}
	zones := make([]string, 0, len(rawZones))
	for _, az := range rawZones {
		zones = append(zones, az.ValueString())
	}

	if provisioning.Flex != nil {
		flex := map[string]any{
			"capacity": map[string]int32{
				"min_gib": provisioning.Flex.Capacity.MinGib.ValueInt32(),
				"max_gib": provisioning.Flex.Capacity.MaxGib.ValueInt32(),
			},
			"replication": map[string]int32{
				"min_replicas_per_shard": provisioning.Flex.Replication.MinReplicasPerShard.ValueInt32(),
				"max_replicas_per_shard": provisioning.Flex.Replication.MaxReplicasPerShard.ValueInt32(),
			},
			"zones": zones,
		}
		if family != nil {
			flex["family"] = family
		}
		return map[string]any{
			flexApiFieldKey: flex,
		}
	} else if provisioning.Cluster != nil {
		return map[string]any{
			clusterApiFieldKey: map[string]any{
				"instance_type":      provisioning.Cluster.InstanceType.ValueString(),
				"shard_count":        provisioning.Cluster.ShardCount.ValueInt32(),
				"replicas_per_shard": provisioning.Cluster.ReplicasPerShard.ValueInt32(),
				"zones":              zones,
			},
		}
	}
	return nil
}

func (r *ObjectStorePoolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ObjectStorePoolResourceModel

	// Retrieve values from the plan
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	createTimeout, diags := plan.Timeouts.Create(ctx, 15*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	client := *r.httpClient
	postUrl := fmt.Sprintf("%s/object_store_pool/%s", r.httpEndpoint, plan.Name.ValueString())

	var family any
	if plan.Provisioning.Flex != nil && !plan.Provisioning.Flex.Family.IsNull() {
		family = plan.Provisioning.Flex.Family.ValueString()
	}
	requestMap := map[string]any{
		"provisioning": buildObjectStorePoolProvisioningRequest(plan.Provisioning, family),
	}

	// Send request
	requestJson, err := json.Marshal(requestMap)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to marshal request body, got error: %s", err))
		return
	}
	requestBody := bytes.NewBuffer(requestJson)
	postRequest, err := http.NewRequest("POST", postUrl, requestBody)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create HTTP request to create Object Store Pool, got error: %s", err))
		return
	}
	postRequest.Header.Set("Content-Type", "application/json")
	postRequest.Header.Set("Authorization", r.httpAuthToken)
	httpResp, err := client.Do(postRequest)
	if httpResp != nil {
		defer func() { _ = httpResp.Body.Close() }()
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create Object Store Pool, got error: %s", err))
		return
	}
	body, readErr := io.ReadAll(httpResp.Body)
	if httpResp.StatusCode >= 300 {
		msg := fmt.Sprintf("Unable to create Object Store Pool, got non-200 response: %s %s", httpResp.Status, string(body))
		resp.Diagnostics.AddError("Client Error", msg)
		return
	}

	// Save what's already known, so the created Pool can still be destroyed if parsing fails.
	plan.Id = types.StringValue(plan.Name.ValueString())
	if plan.Provisioning.Flex != nil && plan.Provisioning.Flex.ResolvedFamily.IsUnknown() {
		// State can't have unknown attribute after apply
		plan.Provisioning.Flex.ResolvedFamily = types.StringNull()
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Map response body to schema and populate computed attribute values
	var pool ObjectStorePoolData
	if readErr == nil {
		readErr = json.Unmarshal(body, &pool)
	}
	if readErr != nil {
		resp.Diagnostics.AddWarning("Client Warning", fmt.Sprintf(
			"Created Object Store Pool \"%s\", but couldn't parse the response: %v. `resolved_family` will be filled in on the next refresh.",
			plan.Name.ValueString(), readErr))
	} else if pool.Provisioning.Flex != nil {
		// API always resolves and returns capacity family:
		plan.Provisioning.Flex.ResolvedFamily = types.StringPointerValue(pool.Provisioning.Flex.Family)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Poll until this pool is fully created
	// (may need it for an object store)
	r.pollUntilPoolReady(ctx, plan.Name.ValueString(), resp)
}

func (r *ObjectStorePoolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ObjectStorePoolResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, diags := state.Timeouts.Delete(ctx, 15*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	client := *r.httpClient
	deleteUrl := fmt.Sprintf("%s/object_store_pool/%s", r.httpEndpoint, state.Name.ValueString())
	deleteRequest, err := http.NewRequest("DELETE", deleteUrl, nil)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create HTTP request to delete Object Store Pool, got error: %s", err))
		return
	}
	deleteRequest.Header.Set("Authorization", r.httpAuthToken)

	httpResp, err := client.Do(deleteRequest)
	if httpResp != nil {
		defer func() { _ = httpResp.Body.Close() }()
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete Object Store Pool, got error: %s", err))
		return
	}
	if httpResp.StatusCode == 404 {
		// Already deleted
		return
	}
	if httpResp.StatusCode >= 300 {
		body, _ := io.ReadAll(httpResp.Body)
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete Object Store Pool, got non-200 response: %s %s", httpResp.Status, string(body)))
		return
	}

	// Poll until this pool is fully deleted
	if err := r.pollUntilPoolGone(ctx, state.Name.ValueString()); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete Object Store Pool, got error: %s", err.Error()))
		return
	}
}

func (r *ObjectStorePoolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ObjectStorePoolResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("name"), &state.Name)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("timeouts"), &state.Timeouts)...)
	// API doesn't know whether its `family` was specifically configured or a resolved cell default,
	// so note that from prior state:
	var family types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("provisioning").AtName("flex").AtName("family"), &family)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Find object store pool
	client := *r.httpClient
	foundPool, err := describeObjectStorePool(ctx, client, state.Name.ValueString(), r.httpEndpoint, r.httpAuthToken)
	if foundPool == nil && err == nil {
		// Object store pool not found, remove from state
		resp.Diagnostics.AddWarning("Object Store Pool Not Found", fmt.Sprintf("The Object Store Pool \"%s\" was not found. It may have been deleted outside of Terraform. Removing from state.", state.Name.ValueString()))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read Object Store, got error: %s", err))
		return
	}
	if foundPool == nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read Object Store, name \"%s\" not found", state.Name.ValueString()))
		return
	}

	state.Id = types.StringValue(foundPool.Name)

	var rawZones []string
	if foundPool.Provisioning.Flex != nil {
		rawZones = foundPool.Provisioning.Flex.Zones
	} else if foundPool.Provisioning.Cluster != nil {
		rawZones = foundPool.Provisioning.Cluster.Zones
	}
	zones := make([]types.String, 0, len(rawZones))
	for _, az := range rawZones {
		zones = append(zones, types.StringValue(az))
	}

	if f := foundPool.Provisioning.Flex; f != nil {
		resolvedFamily := types.StringPointerValue(f.Family)
		if !family.IsNull() {
			// In case family was updated outside Terraform:
			family = resolvedFamily
		}
		state.Provisioning.Flex = &FlexProvisioningModel{
			Capacity: CapacityBoundsModel{
				MinGib: types.Int32Value(int32(f.Capacity.MinGib)),
				MaxGib: types.Int32Value(int32(f.Capacity.MaxGib)),
			},
			Replication: ReplicationBoundsModel{
				MinReplicasPerShard: types.Int32Value(int32(f.Replication.MinReplicasPerShard)),
				MaxReplicasPerShard: types.Int32Value(int32(f.Replication.MaxReplicasPerShard)),
			},
			Family:         family,
			ResolvedFamily: resolvedFamily,
			Zones:          zones,
		}
		// In case the pool was deleted and recreated elsewhere with a different mode:
		// (Pools are identified by name, so there's no other way to know if it's really "our" pool)
		state.Provisioning.Cluster = nil
	} else if c := foundPool.Provisioning.Cluster; c != nil {
		state.Provisioning.Cluster = &ObjectStorePoolClusterProvisioningModel{
			InstanceType:     types.StringValue(c.InstanceType),
			ShardCount:       types.Int32Value(int32(c.ShardCount)),
			ReplicasPerShard: types.Int32Value(int32(c.ReplicasPerShard)),
			Zones:            zones,
		}
		// In case the pool was deleted and recreated elsewhere with a different mode:
		state.Provisioning.Flex = nil
	}

	// Set refreshed state
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

const objectStorePoolUpdateTip = "Instead, please create a new Pool, recreate your Object Stores and data, and destroy the old Pool when you're ready."

func (r *ObjectStorePoolResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Skip Delete or unconfigured provider.
	if req.Plan.Raw.IsNull() || r.httpClient == nil {
		return
	}

	var plan ObjectStorePoolResourceModel
	resp.Diagnostics.Append(resp.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if req.State.Raw.IsNull() { // on Create:
		if plan.Provisioning.Flex != nil {
			planFamily := plan.Provisioning.Flex.Family
			if !planFamily.IsNull() {
				plan.Provisioning.Flex.ResolvedFamily = planFamily
				resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
			}
		}
	} else { // on Update:
		var state ObjectStorePoolResourceModel
		resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
		if resp.Diagnostics.HasError() {
			return
		}

		if !plan.Name.IsUnknown() && !plan.Name.Equal(state.Name) {
			resp.Diagnostics.AddWarning(
				"Object Store Pool Cannot Be Renamed",
				fmt.Sprintf(
					"Object Store Pool resource does not support renaming, so applying this plan will fail for Pool %s. %s",
					state.Name.ValueString(), objectStorePoolUpdateTip))
		}

		if (plan.Provisioning.Flex != nil && state.Provisioning.Flex == nil) || (plan.Provisioning.Cluster != nil && state.Provisioning.Cluster == nil) {
			resp.Diagnostics.AddWarning(
				"Object Store Pool Mode Cannot Be Changed",
				fmt.Sprintf(
					"Object Store Pool resource does not support changing its provisioning mode, so applying this plan will fail for Pool %s. %s",
					state.Name.ValueString(), objectStorePoolUpdateTip))
		}

		if plan.Provisioning.Flex != nil && state.Provisioning.Flex != nil {
			planFamily := plan.Provisioning.Flex.Family
			if planFamily.IsNull() && !state.Provisioning.Flex.Family.IsNull() {
				// When `family` is newly removed from config, API will resolve and pin the current cell default on apply.
				plan.Provisioning.Flex.ResolvedFamily = types.StringUnknown()
			}
			if !planFamily.IsNull() && !planFamily.Equal(state.Provisioning.Flex.ResolvedFamily) {
				plan.Provisioning.Flex.ResolvedFamily = planFamily
			}
			resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
		}
	}
}

func (r *ObjectStorePoolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ObjectStorePoolResourceModel

	// Retrieve values from the plan and current state
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}
	if !plan.Name.Equal(state.Name) {
		resp.Diagnostics.AddError(
			"Object Store Pool Cannot Be Renamed",
			fmt.Sprintf("Object Store Pool resource does not support renaming. %s", objectStorePoolUpdateTip))
		return
	}
	if (plan.Provisioning.Flex != nil && state.Provisioning.Flex == nil) || (plan.Provisioning.Cluster != nil && state.Provisioning.Cluster == nil) {
		resp.Diagnostics.AddError(
			"Object Store Pool Mode Cannot Be Changed",
			fmt.Sprintf("Object Store Pool resource does not support changing its provisioning mode. %s", objectStorePoolUpdateTip))
		return
	}

	client := *r.httpClient
	patchUrl := fmt.Sprintf("%s/object_store_pool/%s", r.httpEndpoint, plan.Name.ValueString())

	// The object store pool API treats `family` differently during create vs update,
	// but the Terraform provider accepts the same config for both and must translate updates for the API:
	// - create: nil -> null for cell default. Otherwise, pass along "specified-family-name"
	// - update: newly nil -> "cell_default". Still nil -> omitted (no change).
	//   Otherwise, "specified-family-name" -> {"name": "specified-family-name"}
	var family any
	if plan.Provisioning.Flex != nil {
		if plan.Provisioning.Flex.Family.IsNull() && plan.Provisioning.Flex.ResolvedFamily.IsUnknown() {
			family = "cell_default"
		} else if !plan.Provisioning.Flex.Family.IsNull() {
			family = map[string]string{
				"name": plan.Provisioning.Flex.Family.ValueString(),
			}
		}
	}
	requestMap := map[string]any{
		"provisioning": buildObjectStorePoolProvisioningRequest(plan.Provisioning, family),
	}

	requestJson, err := json.Marshal(requestMap)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to marshal request body, got error: %s", err))
		return
	}
	requestBody := bytes.NewBuffer(requestJson)
	patchRequest, err := http.NewRequest("PATCH", patchUrl, requestBody)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create HTTP request to update Object Store Pool, got error: %s", err))
		return
	}
	patchRequest.Header.Set("Content-Type", "application/json")
	patchRequest.Header.Set("Authorization", r.httpAuthToken)
	httpResp, err := client.Do(patchRequest)
	if httpResp != nil {
		defer func() { _ = httpResp.Body.Close() }()
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update Object Store Pool, got error: %s", err))
		return
	}
	body, readErr := io.ReadAll(httpResp.Body)
	if httpResp.StatusCode >= 300 {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update Object Store Pool, got non-200 response: %s %s", httpResp.Status, string(body)))
		return
	}

	// Save what's already known, in case parsing fails.
	plan.Id = types.StringValue(plan.Name.ValueString())
	if plan.Provisioning.Flex != nil && plan.Provisioning.Flex.ResolvedFamily.IsUnknown() {
		// State can't have unknown attribute after apply
		plan.Provisioning.Flex.ResolvedFamily = types.StringNull()
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Map response body to schema and populate computed attribute values
	var pool ObjectStorePoolData
	if readErr == nil {
		readErr = json.Unmarshal(body, &pool)
	}
	if readErr != nil {
		resp.Diagnostics.AddWarning("Client Warning", fmt.Sprintf(
			"Updated Object Store Pool \"%s\", but couldn't parse the response: %v. `resolved_family` will be filled in on the next refresh.",
			plan.Name.ValueString(), readErr))
	} else if pool.Provisioning.Flex != nil {
		plan.Provisioning.Flex.ResolvedFamily = types.StringPointerValue(pool.Provisioning.Flex.Family)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}

func (r *ObjectStorePoolResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Read leaves `family` null, so an imported Pool's family counts as a resolved/pinned cell default,
	// which is preserved (not re-resolved) if left unconfigured in the next config.
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

func describeObjectStorePool(ctx context.Context, client http.Client, name string, httpEndpoint string, httpAuthToken string) (*ObjectStorePoolData, error) {
	getRequest, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/object_store_pool/%s", httpEndpoint, name), nil)
	if err != nil {
		return nil, err
	}
	getRequest.Header.Set("Authorization", httpAuthToken)
	getResp, err := client.Do(getRequest)
	if getResp != nil {
		defer func() { _ = getResp.Body.Close() }()
	}
	if err != nil {
		return nil, err
	}
	// Do not error if 404 not found
	if getResp.StatusCode == 404 {
		return nil, nil
	}
	if getResp.StatusCode >= 300 {
		body, _ := io.ReadAll(getResp.Body)
		return nil, fmt.Errorf("unable to describe Object Store Pool, got non-200 response: %s %s", getResp.Status, string(body))
	}

	bodyBytes, err := io.ReadAll(getResp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %v", err)
	}

	var pool ObjectStorePoolData
	err = json.Unmarshal(bodyBytes, &pool)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling JSON: %v", err)
	}
	return &pool, nil
}

func (r *ObjectStorePoolResource) pollUntilPoolReady(ctx context.Context, poolName string, resp *resource.CreateResponse) {
	// Poll until pool status is "active", log any errors but do not stop polling
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			resp.Diagnostics.AddWarning(
				"Object Store Pool Creation",
				fmt.Sprintf(
					"Timed out waiting for Object Store Pool \"%[1]s\" to become active: %v. The Pool may still be creating."+
						" If your other resources need this Pool, poll its status with `momento pool get-status -n \"%[1]s\"` (Momento CLI),"+
						" then run `terraform apply` again when it's active.", poolName, ctx.Err()),
			)
			return
		case <-ticker.C:
			foundPool, err := describeObjectStorePool(ctx, *r.httpClient, poolName, r.httpEndpoint, r.httpAuthToken)
			if foundPool != nil && foundPool.Status == "active" {
				return
			} else if err == nil && foundPool == nil {
				// pool not found, which could be a transient state during creation before the pool is fully registered, keep polling
			} else if err != nil || foundPool == nil {
				resp.Diagnostics.AddWarning("Describe after create error", fmt.Sprintf("Error: %s. Continuing to poll until Pool status is Active", err))
			}
		}
	}
}

func (r *ObjectStorePoolResource) pollUntilPoolGone(ctx context.Context, poolName string) error {
	// Poll until pool status is confirmed deleted (404), ignore any other errors and do not stop polling
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			foundPool, err := describeObjectStorePool(ctx, *r.httpClient, poolName, r.httpEndpoint, r.httpAuthToken)
			if foundPool == nil && err == nil {
				// Successfully confirmed deleted
				return nil
			}
		}
	}
}
