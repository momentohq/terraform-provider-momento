package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource               = &ObjectStoreLegacyResource{}
	_ resource.ResourceWithConfigure  = &ObjectStoreLegacyResource{}
	_ resource.ResourceWithModifyPlan = &ObjectStoreLegacyResource{}
)

func NewObjectStoreLegacyResource() resource.Resource {
	return &ObjectStoreLegacyResource{}
}

// ObjectStoreLegacyResource defines the resource implementation.
type ObjectStoreLegacyResource struct {
	httpClient    *http.Client
	httpEndpoint  string
	httpAuthToken string
}

type ObjectStoreLegacyAccessLoggingConfig struct {
	Region       types.String `tfsdk:"region"`
	IamRoleArn   types.String `tfsdk:"iam_role_arn"`
	LogGroupName types.String `tfsdk:"log_group_name"`
}

type ObjectStoreLegacyMetricsConfig struct {
	Region     types.String `tfsdk:"region"`
	IamRoleArn types.String `tfsdk:"iam_role_arn"`
}

type ObjectStoreLegacyThrottlingLimitsConfig struct {
	ReadOperationsPerSecond  types.Int64 `tfsdk:"read_operations_per_second"`
	WriteOperationsPerSecond types.Int64 `tfsdk:"write_operations_per_second"`
	ReadBytesPerSecond       types.Int64 `tfsdk:"read_bytes_per_second"`
	WriteBytesPerSecond      types.Int64 `tfsdk:"write_bytes_per_second"`
}

var perRouterThrottlingLimitsAttrTypes = map[string]attr.Type{
	"read_operations_per_second":  types.Int64Type,
	"write_operations_per_second": types.Int64Type,
	"read_bytes_per_second":       types.Int64Type,
	"write_bytes_per_second":      types.Int64Type,
}

// ObjectStoreLegacyResourceModel describes the resource data model.
type ObjectStoreLegacyResourceModel struct {
	Id                        types.String                             `tfsdk:"id"`
	Name                      types.String                             `tfsdk:"name"`
	S3BucketName              types.String                             `tfsdk:"s3_bucket_name"`
	S3Prefix                  types.String                             `tfsdk:"s3_prefix"`
	S3IamRoleArn              types.String                             `tfsdk:"s3_iam_role_arn"`
	ValkeyClusterName         types.String                             `tfsdk:"valkey_cluster_name"`
	AccessLoggingConfig       *ObjectStoreLegacyAccessLoggingConfig    `tfsdk:"access_logging_config"`
	MetricsConfig             *ObjectStoreLegacyMetricsConfig          `tfsdk:"metrics_config"`
	ThrottlingLimits          *ObjectStoreLegacyThrottlingLimitsConfig `tfsdk:"throttling_limits"`
	PerRouterThrottlingLimits types.Object                             `tfsdk:"per_router_throttling_limits"`
	RouterCount               types.Int64                              `tfsdk:"router_count"`
}

func (r *ObjectStoreLegacyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_object_store"
}

func (r *ObjectStoreLegacyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "An Object Store.",

		Attributes: map[string]schema.Attribute{
			// The testing framework requires an id attribute to be present in every data source and resource
			"id": schema.StringAttribute{
				MarkdownDescription: "The ID of the Object Store.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the Object Store.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"s3_bucket_name": schema.StringAttribute{
				MarkdownDescription: "Name of the S3 bucket for the Object Store.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"s3_prefix": schema.StringAttribute{
				MarkdownDescription: "Optional prefix path within the S3 bucket.",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"s3_iam_role_arn": schema.StringAttribute{
				MarkdownDescription: "The ARN of the IAM role that Momento will assume to access your S3 bucket.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"valkey_cluster_name": schema.StringAttribute{
				MarkdownDescription: "The name of the Momento Valkey Cluster to use for automatic caching.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"access_logging_config": schema.SingleNestedAttribute{
				MarkdownDescription: "Optional configuration for access logging through CloudWatch.",
				Optional:            true,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
				Attributes: map[string]schema.Attribute{
					"region": schema.StringAttribute{
						MarkdownDescription: "The AWS region where the CloudWatch log group is located.",
						Required:            true,
					},
					"iam_role_arn": schema.StringAttribute{
						MarkdownDescription: "The ARN of the IAM role that Momento will assume to write logs.",
						Required:            true,
					},
					"log_group_name": schema.StringAttribute{
						MarkdownDescription: "The CloudWatch Log Group name where access logs will be delivered. The log group must already exist.",
						Required:            true,
					},
				},
			},
			"metrics_config": schema.SingleNestedAttribute{
				MarkdownDescription: "Optional configuration for exporting CloudWatch metrics.",
				Optional:            true,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
				Attributes: map[string]schema.Attribute{
					"region": schema.StringAttribute{
						MarkdownDescription: "The AWS region where the metrics will be exported to.",
						Required:            true,
					},
					"iam_role_arn": schema.StringAttribute{
						MarkdownDescription: "The ARN of the IAM role that Momento will assume to export metrics.",
						Required:            true,
					},
				},
			},
			"throttling_limits": schema.SingleNestedAttribute{
				MarkdownDescription: "Optional configuration for request throttling limits.",
				Optional:            true,
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
				Attributes: map[string]schema.Attribute{
					"read_operations_per_second": schema.Int64Attribute{
						MarkdownDescription: "The maximum number of read requests per second that Momento will accept for this object store across all routers. This is used to prevent overwhelming the Object Store with requests. If not set, Momento will use a default limit.",
						Optional:            true,
					},
					"write_operations_per_second": schema.Int64Attribute{
						MarkdownDescription: "The maximum number of write requests per second that Momento will accept for this object store across all routers. This is used to prevent overwhelming the Object Store with requests. If not set, Momento will use a default limit.",
						Optional:            true,
					},
					"read_bytes_per_second": schema.Int64Attribute{
						MarkdownDescription: "The maximum read throughput (bytes per second) that Momento will accept for this object store across all routers. This is used to prevent overwhelming the Object Store with requests. If not set, Momento will use a default limit.",
						Optional:            true,
					},
					"write_bytes_per_second": schema.Int64Attribute{
						MarkdownDescription: "The maximum write throughput (bytes per second) that Momento will accept for this object store across all routers. This is used to prevent overwhelming the Object Store with requests. If not set, Momento will use a default limit.",
						Optional:            true,
					},
				},
			},
			"per_router_throttling_limits": schema.SingleNestedAttribute{
				MarkdownDescription: "The per-router-node throttling limits (ceiling of aggregate limits divided by router_count) sent to the Momento API.",
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"read_operations_per_second": schema.Int64Attribute{
						Computed: true,
					},
					"write_operations_per_second": schema.Int64Attribute{
						Computed: true,
					},
					"read_bytes_per_second": schema.Int64Attribute{
						Computed: true,
					},
					"write_bytes_per_second": schema.Int64Attribute{
						Computed: true,
					},
				},
			},
			"router_count": schema.Int64Attribute{
				MarkdownDescription: "The number of Momento router nodes backing this object store, computed from the /endpoints API.",
				Computed:            true,
			},
		},
	}
}

func (r *ObjectStoreLegacyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

type ObjectStoreLegacyAttributeError struct {
	AttributePath path.Path
	Summary       string
	Detail        string
}

func validateObjectStoreLegacyPlan(plan *ObjectStoreLegacyResourceModel) *ObjectStoreLegacyAttributeError {
	if plan.Name.IsNull() || plan.Name.IsUnknown() || plan.Name.ValueString() == "" {
		return &ObjectStoreLegacyAttributeError{
			AttributePath: path.Root("name"),
			Summary:       "Missing required value",
			Detail:        "The Object Store name is required.",
		}
	}
	if plan.S3BucketName.IsNull() || plan.S3BucketName.IsUnknown() || plan.S3BucketName.ValueString() == "" {
		return &ObjectStoreLegacyAttributeError{
			AttributePath: path.Root("s3_bucket_name"),
			Summary:       "Missing required value",
			Detail:        "The S3 bucket name is required.",
		}
	}
	if plan.S3IamRoleArn.IsNull() || plan.S3IamRoleArn.IsUnknown() || plan.S3IamRoleArn.ValueString() == "" || len(plan.S3IamRoleArn.ValueString()) < 20 || !strings.HasPrefix(plan.S3IamRoleArn.ValueString(), "arn:aws:") {
		return &ObjectStoreLegacyAttributeError{
			AttributePath: path.Root("s3_iam_role_arn"),
			Summary:       "Missing required value",
			Detail:        "The S3 IAM Role ARN is required.",
		}
	}
	if plan.ValkeyClusterName.IsNull() || plan.ValkeyClusterName.IsUnknown() || plan.ValkeyClusterName.ValueString() == "" {
		return &ObjectStoreLegacyAttributeError{
			AttributePath: path.Root("valkey_cluster_name"),
			Summary:       "Missing required value",
			Detail:        "The Valkey Cluster name is required.",
		}
	}
	if plan.AccessLoggingConfig != nil {
		if plan.AccessLoggingConfig.LogGroupName.IsNull() || plan.AccessLoggingConfig.LogGroupName.IsUnknown() || plan.AccessLoggingConfig.LogGroupName.ValueString() == "" {
			return &ObjectStoreLegacyAttributeError{
				AttributePath: path.Root("access_logging_config").AtName("log_group_name"),
				Summary:       "Missing required value",
				Detail:        "The CloudWatch Log Group name is required when access logging config is set.",
			}
		}
		if plan.AccessLoggingConfig.IamRoleArn.IsNull() || plan.AccessLoggingConfig.IamRoleArn.IsUnknown() || plan.AccessLoggingConfig.IamRoleArn.ValueString() == "" || len(plan.AccessLoggingConfig.IamRoleArn.ValueString()) < 20 || !strings.HasPrefix(plan.AccessLoggingConfig.IamRoleArn.ValueString(), "arn:aws:") {
			return &ObjectStoreLegacyAttributeError{
				AttributePath: path.Root("access_logging_config").AtName("iam_role_arn"),
				Summary:       "Missing required value",
				Detail:        "The IAM Role ARN is required when access logging config is set.",
			}
		}
		if plan.AccessLoggingConfig.Region.IsNull() || plan.AccessLoggingConfig.Region.IsUnknown() || plan.AccessLoggingConfig.Region.ValueString() == "" {
			return &ObjectStoreLegacyAttributeError{
				AttributePath: path.Root("access_logging_config").AtName("region"),
				Summary:       "Missing required value",
				Detail:        "The AWS region is required when access logging config is set.",
			}
		}
	}
	if plan.MetricsConfig != nil {
		if plan.MetricsConfig.IamRoleArn.IsNull() || plan.MetricsConfig.IamRoleArn.IsUnknown() || plan.MetricsConfig.IamRoleArn.ValueString() == "" || len(plan.MetricsConfig.IamRoleArn.ValueString()) < 20 || !strings.HasPrefix(plan.MetricsConfig.IamRoleArn.ValueString(), "arn:aws:") {
			return &ObjectStoreLegacyAttributeError{
				AttributePath: path.Root("metrics_config").AtName("iam_role_arn"),
				Summary:       "Missing required value",
				Detail:        "The IAM Role ARN is required when metrics config is set.",
			}
		}
		if plan.MetricsConfig.Region.IsNull() || plan.MetricsConfig.Region.IsUnknown() || plan.MetricsConfig.Region.ValueString() == "" {
			return &ObjectStoreLegacyAttributeError{
				AttributePath: path.Root("metrics_config").AtName("region"),
				Summary:       "Missing required value",
				Detail:        "The AWS region is required when metrics config is set.",
			}
		}
	}
	if plan.ThrottlingLimits != nil {
		if !plan.ThrottlingLimits.ReadOperationsPerSecond.IsNull() && plan.ThrottlingLimits.ReadOperationsPerSecond.ValueInt64() <= 0 {
			return &ObjectStoreLegacyAttributeError{
				AttributePath: path.Root("throttling_limits").AtName("read_operations_per_second"),
				Summary:       "Invalid value",
				Detail:        "Read operations per second must be a positive integer.",
			}
		}
		if !plan.ThrottlingLimits.WriteOperationsPerSecond.IsNull() && plan.ThrottlingLimits.WriteOperationsPerSecond.ValueInt64() <= 0 {
			return &ObjectStoreLegacyAttributeError{
				AttributePath: path.Root("throttling_limits").AtName("write_operations_per_second"),
				Summary:       "Invalid value",
				Detail:        "Write operations per second must be a positive integer.",
			}
		}
		if !plan.ThrottlingLimits.ReadBytesPerSecond.IsNull() && plan.ThrottlingLimits.ReadBytesPerSecond.ValueInt64() <= 0 {
			return &ObjectStoreLegacyAttributeError{
				AttributePath: path.Root("throttling_limits").AtName("read_bytes_per_second"),
				Summary:       "Invalid value",
				Detail:        "Read bytes per second must be a positive integer.",
			}
		}
		if !plan.ThrottlingLimits.WriteBytesPerSecond.IsNull() && plan.ThrottlingLimits.WriteBytesPerSecond.ValueInt64() <= 0 {
			return &ObjectStoreLegacyAttributeError{
				AttributePath: path.Root("throttling_limits").AtName("write_bytes_per_second"),
				Summary:       "Invalid value",
				Detail:        "Write bytes per second must be a positive integer.",
			}
		}
	}
	return nil
}

func ceilDiv(a, b int64) int64 {
	return (a + b - 1) / b
}

func computePerRouterLimits(ctx context.Context, aggregate *ObjectStoreLegacyThrottlingLimitsConfig, routerCount int64) (*ObjectStoreLegacyThrottlingLimitsConfig, types.Object, error) {
	if aggregate == nil {
		return nil, types.ObjectNull(perRouterThrottlingLimitsAttrTypes), nil
	}
	if routerCount <= 0 {
		return nil, types.ObjectNull(perRouterThrottlingLimitsAttrTypes), fmt.Errorf("invalid router count %d for configured throttling limits; expected at least 1 router", routerCount)
	}
	perRouter := ObjectStoreLegacyThrottlingLimitsConfig{
		ReadOperationsPerSecond:  types.Int64Null(),
		WriteOperationsPerSecond: types.Int64Null(),
		ReadBytesPerSecond:       types.Int64Null(),
		WriteBytesPerSecond:      types.Int64Null(),
	}
	if aggregate.ReadOperationsPerSecond.IsUnknown() {
		perRouter.ReadOperationsPerSecond = types.Int64Unknown()
	} else if !aggregate.ReadOperationsPerSecond.IsNull() {
		perRouter.ReadOperationsPerSecond = types.Int64Value(ceilDiv(aggregate.ReadOperationsPerSecond.ValueInt64(), routerCount))
	}
	if aggregate.WriteOperationsPerSecond.IsUnknown() {
		perRouter.WriteOperationsPerSecond = types.Int64Unknown()
	} else if !aggregate.WriteOperationsPerSecond.IsNull() {
		perRouter.WriteOperationsPerSecond = types.Int64Value(ceilDiv(aggregate.WriteOperationsPerSecond.ValueInt64(), routerCount))
	}
	if aggregate.ReadBytesPerSecond.IsUnknown() {
		perRouter.ReadBytesPerSecond = types.Int64Unknown()
	} else if !aggregate.ReadBytesPerSecond.IsNull() {
		perRouter.ReadBytesPerSecond = types.Int64Value(ceilDiv(aggregate.ReadBytesPerSecond.ValueInt64(), routerCount))
	}
	if aggregate.WriteBytesPerSecond.IsUnknown() {
		perRouter.WriteBytesPerSecond = types.Int64Unknown()
	} else if !aggregate.WriteBytesPerSecond.IsNull() {
		perRouter.WriteBytesPerSecond = types.Int64Value(ceilDiv(aggregate.WriteBytesPerSecond.ValueInt64(), routerCount))
	}
	obj, diags := types.ObjectValueFrom(ctx, perRouterThrottlingLimitsAttrTypes, perRouter)
	if diags.HasError() {
		return nil, types.ObjectNull(perRouterThrottlingLimitsAttrTypes), fmt.Errorf("error building per-router throttling limits object: %s", diags)
	}
	return &perRouter, obj, nil
}

func marshalObjectStoreLegacyRequest(plan *ObjectStoreLegacyResourceModel, perRouterLimits *ObjectStoreLegacyThrottlingLimitsConfig) (*bytes.Buffer, error) {
	requestData := ObjectStoreLegacyData{
		Name: plan.Name.ValueString(),
		StorageConfig: struct {
			S3 struct {
				BucketName string `json:"bucket_name"`
				Prefix     string `json:"prefix"`
				IamRoleArn string `json:"iam_role_arn"`
			} `json:"s3"`
		}{
			S3: struct {
				BucketName string `json:"bucket_name"`
				Prefix     string `json:"prefix"`
				IamRoleArn string `json:"iam_role_arn"`
			}{
				BucketName: plan.S3BucketName.ValueString(),
				Prefix:     plan.S3Prefix.ValueString(),
				IamRoleArn: plan.S3IamRoleArn.ValueString(),
			},
		},
		CacheConfig: struct {
			ValkeyCluster struct {
				ClusterName string `json:"cluster_name"`
			} `json:"valkey_cluster"`
		}{
			ValkeyCluster: struct {
				ClusterName string `json:"cluster_name"`
			}{
				ClusterName: plan.ValkeyClusterName.ValueString(),
			},
		},
	}
	if plan.AccessLoggingConfig != nil {
		requestData.AccessLoggingConfig = &ObjectStoreLegacyAccessLoggingConfigData{
			Cloudwatch: &ObjectStoreLegacyCloudwatchAccessLoggingConfigData{
				LogGroupName: plan.AccessLoggingConfig.LogGroupName.ValueString(),
				IamRoleArn:   plan.AccessLoggingConfig.IamRoleArn.ValueString(),
				Region:       plan.AccessLoggingConfig.Region.ValueString(),
			},
		}
	}
	if plan.MetricsConfig != nil {
		requestData.MetricsConfig = &ObjectStoreLegacyMetricsConfigData{
			Cloudwatch: &ObjectStoreLegacyCloudwatchMetricsConfigData{
				IamRoleArn: plan.MetricsConfig.IamRoleArn.ValueString(),
				Region:     plan.MetricsConfig.Region.ValueString(),
			},
		}
	}
	if perRouterLimits != nil {
		limits := &ObjectStoreLegacyThrottlingLimitsData{}
		if !perRouterLimits.ReadOperationsPerSecond.IsNull() && !perRouterLimits.ReadOperationsPerSecond.IsUnknown() {
			v := perRouterLimits.ReadOperationsPerSecond.ValueInt64()
			limits.ReadOperationsPerSecond = &v
		}
		if !perRouterLimits.WriteOperationsPerSecond.IsNull() && !perRouterLimits.WriteOperationsPerSecond.IsUnknown() {
			v := perRouterLimits.WriteOperationsPerSecond.ValueInt64()
			limits.WriteOperationsPerSecond = &v
		}
		if !perRouterLimits.ReadBytesPerSecond.IsNull() && !perRouterLimits.ReadBytesPerSecond.IsUnknown() {
			v := perRouterLimits.ReadBytesPerSecond.ValueInt64()
			limits.ReadBytesPerSecond = &v
		}
		if !perRouterLimits.WriteBytesPerSecond.IsNull() && !perRouterLimits.WriteBytesPerSecond.IsUnknown() {
			v := perRouterLimits.WriteBytesPerSecond.ValueInt64()
			limits.WriteBytesPerSecond = &v
		}
		if limits.ReadOperationsPerSecond != nil || limits.WriteOperationsPerSecond != nil ||
			limits.ReadBytesPerSecond != nil || limits.WriteBytesPerSecond != nil {
			requestData.ThrottlingLimits = limits
		}
	}
	requestJson, err := json.Marshal(requestData)
	if err != nil {
		return nil, err
	}
	requestBody := bytes.NewBuffer(requestJson)
	return requestBody, nil
}

func sendObjectStoreLegacyRequest(plan *ObjectStoreLegacyResourceModel, r *ObjectStoreLegacyResource, requestBody *bytes.Buffer) error {
	client := *r.httpClient
	putUrl := fmt.Sprintf("%s/objectstore/%s", r.httpEndpoint, plan.Name.ValueString())
	putRequest, err := http.NewRequest("PUT", putUrl, requestBody)
	if err != nil {
		return err
	}
	putRequest.Header.Set("Content-Type", "application/json")
	putRequest.Header.Set("Authorization", r.httpAuthToken)
	httpResp, err := client.Do(putRequest)
	if httpResp != nil {
		defer func() { _ = httpResp.Body.Close() }()
	}
	if err != nil {
		return err
	}
	if httpResp.StatusCode >= 300 {
		body, _ := io.ReadAll(httpResp.Body)
		return fmt.Errorf("unable to create or update object store, got non-2xx response: %s %s", httpResp.Status, string(body))
	}
	return nil
}

// Will detect if router count has changed and produce a diff so that next terraform apply
// will update the object store with new per-router throttling limits.
func (r *ObjectStoreLegacyResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Only run during updates: skip Create (state null), Delete (plan null), or unconfigured provider.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() || r.httpClient == nil {
		return
	}

	var state ObjectStoreLegacyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var plan ObjectStoreLegacyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// If throttling limits are being removed, clear the computed fields so they don't
	// linger as stale non-null values in state.
	if plan.ThrottlingLimits == nil {
		if !state.RouterCount.IsNull() || !state.PerRouterThrottlingLimits.IsNull() {
			plan.RouterCount = types.Int64Null()
			plan.PerRouterThrottlingLimits = types.ObjectNull(perRouterThrottlingLimitsAttrTypes)
			resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
		}
		return
	}

	routerCount, err := fetchRouterCount(*r.httpClient, r.httpEndpoint, r.httpAuthToken)
	if err != nil {
		// Don't fail the plan on a transient error fetching router count, but surface a warning.
		resp.Diagnostics.AddWarning(
			"Unable to fetch router count",
			fmt.Sprintf("Failed to fetch router count from %q: %v.", r.httpEndpoint, err),
		)
		return
	}

	// Always compute and set per_router_throttling_limits so that the plan accurately reflects
	// the post-apply values whenever throttling limits or router count change. The framework
	// will suppress a diff when the computed values are identical to the current state.
	plan.RouterCount = types.Int64Value(routerCount)
	_, perRouterLimitsObj, err := computePerRouterLimits(ctx, plan.ThrottlingLimits, routerCount)
	if err != nil {
		resp.Diagnostics.AddError("ModifyPlan Error", fmt.Sprintf("Unable to compute per-router throttling limits: %s", err))
		return
	}
	plan.PerRouterThrottlingLimits = perRouterLimitsObj
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func (r *ObjectStoreLegacyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ObjectStoreLegacyResourceModel

	// Retrieve values from the plan
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	validationErr := validateObjectStoreLegacyPlan(&plan)
	if validationErr != nil {
		resp.Diagnostics.AddAttributeError(validationErr.AttributePath, validationErr.Summary, validationErr.Detail)
		return
	}

	routerCount, err := fetchRouterCount(*r.httpClient, r.httpEndpoint, r.httpAuthToken)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to fetch router node count: %s", err))
		return
	}
	perRouterLimits, perRouterLimitsObj, err := computePerRouterLimits(ctx, plan.ThrottlingLimits, routerCount)
	if err != nil {
		resp.Diagnostics.AddError("Create Error", err.Error())
		return
	}
	if plan.ThrottlingLimits != nil {
		plan.RouterCount = types.Int64Value(routerCount)
	} else {
		plan.RouterCount = types.Int64Null()
	}
	plan.PerRouterThrottlingLimits = perRouterLimitsObj

	// Create and allow retrying up to 3 times in case of eventual consistency issues
	// with the Valkey Cluster or IAM roles coming online.
	if err = r.applyObjectStoreWithRetry(ctx, &plan, perRouterLimits); err != nil {
		resp.Diagnostics.AddError("Unable to Create Object Store",
			fmt.Sprintf("An unexpected error occurred when creating the object store. "+
				"If the error is not clear, please contact the provider developers.\n\nError: %s", err))
		return
	}

	// Map response body to schema and populate computed attribute values
	plan.Id = types.StringValue(plan.Name.ValueString())

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ObjectStoreLegacyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ObjectStoreLegacyResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	client := *r.httpClient
	deleteUrl := fmt.Sprintf("%s/objectstore/%s", r.httpEndpoint, state.Name.ValueString())
	deleteRequest, err := http.NewRequest("DELETE", deleteUrl, nil)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create HTTP request to delete object store, got error: %s", err))
		return
	}
	deleteRequest.Header.Set("Authorization", r.httpAuthToken)

	httpResp, err := client.Do(deleteRequest)
	if httpResp != nil {
		defer func() { _ = httpResp.Body.Close() }()
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete object store, got error: %s", err))
		return
	}
	if httpResp.StatusCode >= 300 {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete object store, got non-200 response: %d", httpResp.StatusCode))
		return
	}
}

func (r *ObjectStoreLegacyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ObjectStoreLegacyResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Find object store
	client := *r.httpClient
	foundObjectStore, err := describeObjectStoreLegacy(client, state.Name.ValueString(), r.httpEndpoint, r.httpAuthToken)
	if foundObjectStore == nil && err == nil {
		// Object store not found, remove from state
		resp.Diagnostics.AddWarning("Object Store Not Found", fmt.Sprintf("The object store with name \"%s\" was not found. It may have been deleted outside of Terraform. Removing from state.", state.Name.ValueString()))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read object store, got error: %s", err))
		return
	}

	state.Id = types.StringValue(foundObjectStore.Name)
	state.S3BucketName = types.StringValue(foundObjectStore.StorageConfig.S3.BucketName)
	if foundObjectStore.StorageConfig.S3.Prefix != "" {
		state.S3Prefix = types.StringValue(foundObjectStore.StorageConfig.S3.Prefix)
	}
	state.S3IamRoleArn = types.StringValue(foundObjectStore.StorageConfig.S3.IamRoleArn)
	state.ValkeyClusterName = types.StringValue(foundObjectStore.CacheConfig.ValkeyCluster.ClusterName)
	if foundObjectStore.AccessLoggingConfig != nil && foundObjectStore.AccessLoggingConfig.Cloudwatch != nil {
		state.AccessLoggingConfig = &ObjectStoreLegacyAccessLoggingConfig{
			LogGroupName: types.StringValue(foundObjectStore.AccessLoggingConfig.Cloudwatch.LogGroupName),
			IamRoleArn:   types.StringValue(foundObjectStore.AccessLoggingConfig.Cloudwatch.IamRoleArn),
			Region:       types.StringValue(foundObjectStore.AccessLoggingConfig.Cloudwatch.Region),
		}
	}
	if foundObjectStore.MetricsConfig != nil && foundObjectStore.MetricsConfig.Cloudwatch != nil {
		state.MetricsConfig = &ObjectStoreLegacyMetricsConfig{
			IamRoleArn: types.StringValue(foundObjectStore.MetricsConfig.Cloudwatch.IamRoleArn),
			Region:     types.StringValue(foundObjectStore.MetricsConfig.Cloudwatch.Region),
		}
	}
	// throttling_limits is intentionally not updated from the API response. The API stores
	// per-router limits (what was sent on the last apply), not the user-supplied aggregate limits.
	// Since the aggregate→per-router division uses ceiling arithmetic, the original values cannot
	// be recovered from the API. The last-applied Terraform config is authoritative; drift
	// detection for throttling_limits is not supported via refresh.

	// When throttling limits are configured, update router count and per_router_throttling_limits
	// from the live API state so that ModifyPlan accurately computes the diff from the actual API values.
	if state.ThrottlingLimits != nil {
		routerCount, err := fetchRouterCount(client, r.httpEndpoint, r.httpAuthToken)
		if err != nil {
			resp.Diagnostics.AddWarning("Unable to fetch router count during read", fmt.Sprintf("Failed to fetch router count from %q: %v.", r.httpEndpoint, err))
		} else {
			state.RouterCount = types.Int64Value(routerCount)
		}

		if foundObjectStore.ThrottlingLimits != nil {
			perRouter := ObjectStoreLegacyThrottlingLimitsConfig{
				ReadOperationsPerSecond:  types.Int64Null(),
				WriteOperationsPerSecond: types.Int64Null(),
				ReadBytesPerSecond:       types.Int64Null(),
				WriteBytesPerSecond:      types.Int64Null(),
			}
			if foundObjectStore.ThrottlingLimits.ReadOperationsPerSecond != nil {
				perRouter.ReadOperationsPerSecond = types.Int64Value(*foundObjectStore.ThrottlingLimits.ReadOperationsPerSecond)
			}
			if foundObjectStore.ThrottlingLimits.WriteOperationsPerSecond != nil {
				perRouter.WriteOperationsPerSecond = types.Int64Value(*foundObjectStore.ThrottlingLimits.WriteOperationsPerSecond)
			}
			if foundObjectStore.ThrottlingLimits.ReadBytesPerSecond != nil {
				perRouter.ReadBytesPerSecond = types.Int64Value(*foundObjectStore.ThrottlingLimits.ReadBytesPerSecond)
			}
			if foundObjectStore.ThrottlingLimits.WriteBytesPerSecond != nil {
				perRouter.WriteBytesPerSecond = types.Int64Value(*foundObjectStore.ThrottlingLimits.WriteBytesPerSecond)
			}

			obj, diags := types.ObjectValueFrom(ctx, perRouterThrottlingLimitsAttrTypes, perRouter)
			if diags.HasError() {
				resp.Diagnostics.AddWarning("Error building per-router throttling limits object", fmt.Sprintf("%v", diags))
				state.PerRouterThrottlingLimits = types.ObjectNull(perRouterThrottlingLimitsAttrTypes)
			} else {
				state.PerRouterThrottlingLimits = obj
			}
		} else {
			state.PerRouterThrottlingLimits = types.ObjectNull(perRouterThrottlingLimitsAttrTypes)
		}
	} else {
		state.RouterCount = types.Int64Null()
		state.PerRouterThrottlingLimits = types.ObjectNull(perRouterThrottlingLimitsAttrTypes)
	}

	// Set refreshed state
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *ObjectStoreLegacyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ObjectStoreLegacyResourceModel

	// Retrieve values from the plan
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	validationErr := validateObjectStoreLegacyPlan(&plan)
	if validationErr != nil {
		resp.Diagnostics.AddAttributeError(validationErr.AttributePath, validationErr.Summary, validationErr.Detail)
		return
	}

	routerCount, err := fetchRouterCount(*r.httpClient, r.httpEndpoint, r.httpAuthToken)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to fetch router node count: %s", err))
		return
	}
	perRouterLimits, perRouterLimitsObj, err := computePerRouterLimits(ctx, plan.ThrottlingLimits, routerCount)
	if err != nil {
		resp.Diagnostics.AddError("Update Error", err.Error())
		return
	}
	if plan.ThrottlingLimits != nil {
		plan.RouterCount = types.Int64Value(routerCount)
	} else {
		plan.RouterCount = types.Int64Null()
	}
	plan.PerRouterThrottlingLimits = perRouterLimitsObj

	// Update and allow retrying up to 3 times in case of transient errors.
	if err = r.applyObjectStoreWithRetry(ctx, &plan, perRouterLimits); err != nil {
		resp.Diagnostics.AddError("Unable to Update Object Store",
			fmt.Sprintf("An unexpected error occurred when updating the object store. "+
				"If the error is not clear, please contact the provider developers.\n\nError: %s", err))
		return
	}

	// Map response body to schema and populate computed attribute values
	plan.Id = types.StringValue(plan.Name.ValueString())

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ObjectStoreLegacyResource) applyObjectStoreWithRetry(ctx context.Context, plan *ObjectStoreLegacyResourceModel, perRouterLimits *ObjectStoreLegacyThrottlingLimitsConfig) error {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	attempt := 0
	var lastErr error
	for attempt < 4 {
		requestBody, err := marshalObjectStoreLegacyRequest(plan, perRouterLimits)
		if err != nil {
			return fmt.Errorf("unable to marshal object store request to JSON: %w", err)
		}
		if err = sendObjectStoreLegacyRequest(plan, r, requestBody); err != nil {
			lastErr = err
		} else {
			return nil
		}
		attempt++
		select {
		case <-ctx.Done():
			return fmt.Errorf("context cancelled while waiting to retry: %w", ctx.Err())
		case <-ticker.C:
		}
	}
	return lastErr
}

func (r *ObjectStoreLegacyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

type ObjectStoreLegacyCloudwatchMetricsConfigData struct {
	IamRoleArn string `json:"iam_role_arn"`
	Region     string `json:"region"`
}

type ObjectStoreLegacyMetricsConfigData struct {
	Cloudwatch *ObjectStoreLegacyCloudwatchMetricsConfigData `json:"cloudwatch,omitempty"`
}

type ObjectStoreLegacyCloudwatchAccessLoggingConfigData struct {
	LogGroupName string `json:"log_group_name"`
	IamRoleArn   string `json:"iam_role_arn"`
	Region       string `json:"region"`
}

type ObjectStoreLegacyAccessLoggingConfigData struct {
	Cloudwatch *ObjectStoreLegacyCloudwatchAccessLoggingConfigData `json:"cloudwatch,omitempty"`
}

type ObjectStoreLegacyThrottlingLimitsData struct {
	ReadOperationsPerSecond  *int64 `json:"read_operations_per_second,omitempty"`
	WriteOperationsPerSecond *int64 `json:"write_operations_per_second,omitempty"`
	ReadBytesPerSecond       *int64 `json:"read_bytes_per_second,omitempty"`
	WriteBytesPerSecond      *int64 `json:"write_bytes_per_second,omitempty"`
}

type ObjectStoreLegacyData struct {
	Name          string `json:"name"`
	StorageConfig struct {
		S3 struct {
			BucketName string `json:"bucket_name"`
			Prefix     string `json:"prefix"`
			IamRoleArn string `json:"iam_role_arn"`
		} `json:"s3"`
	} `json:"storage_config"`
	CacheConfig struct {
		ValkeyCluster struct {
			ClusterName string `json:"cluster_name"`
		} `json:"valkey_cluster"`
	} `json:"cache_config"`
	AccessLoggingConfig *ObjectStoreLegacyAccessLoggingConfigData `json:"access_logging_config,omitempty"`
	MetricsConfig       *ObjectStoreLegacyMetricsConfigData       `json:"metrics_config,omitempty"`
	ThrottlingLimits    *ObjectStoreLegacyThrottlingLimitsData    `json:"object_store_limits,omitempty"`
}

func fetchRouterCount(client http.Client, httpEndpoint string, httpAuthToken string) (int64, error) {
	getRequest, err := http.NewRequest("GET", fmt.Sprintf("%s/endpoints", httpEndpoint), nil)
	if err != nil {
		return 0, err
	}
	getRequest.Header.Set("Authorization", httpAuthToken)
	getResp, err := client.Do(getRequest)
	if getResp != nil {
		defer func() { _ = getResp.Body.Close() }()
	}
	if err != nil {
		return 0, err
	}
	if getResp.StatusCode >= 300 {
		body, _ := io.ReadAll(getResp.Body)
		return 0, fmt.Errorf("unable to fetch endpoints, got non-2xx response: %s %s", getResp.Status, string(body))
	}
	bodyBytes, err := io.ReadAll(getResp.Body)
	if err != nil {
		return 0, fmt.Errorf("error reading endpoints response body: %v", err)
	}
	// Response is a map of AZ name -> list of socket addresses
	var endpoints map[string][]struct {
		SocketAddress string `json:"socket_address"`
	}
	if err = json.Unmarshal(bodyBytes, &endpoints); err != nil {
		return 0, fmt.Errorf("error unmarshalling endpoints response: %v", err)
	}
	var count int64
	for _, nodes := range endpoints {
		count += int64(len(nodes))
	}
	return count, nil
}

func describeObjectStoreLegacy(client http.Client, name string, httpEndpoint string, httpAuthToken string) (*ObjectStoreLegacyData, error) {
	getRequest, err := http.NewRequest("GET", fmt.Sprintf("%s/objectstore/%s", httpEndpoint, name), nil)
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
	if getResp.StatusCode == 404 {
		return nil, nil
	}
	if getResp.StatusCode >= 300 {
		body, _ := io.ReadAll(getResp.Body)
		return nil, fmt.Errorf("unable to describe object store, got non-2xx response: %s %s", getResp.Status, string(body))
	}

	bodyBytes, err := io.ReadAll(getResp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %v", err)
	}

	var objectStore ObjectStoreLegacyData
	err = json.Unmarshal(bodyBytes, &objectStore)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling JSON: %v", err)
	}
	return &objectStore, nil
}
