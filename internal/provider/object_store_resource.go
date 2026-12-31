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

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource               = &ObjectStoreResource{}
	_ resource.ResourceWithConfigure  = &ObjectStoreResource{}
	_ resource.ResourceWithModifyPlan = &ObjectStoreResource{}
)

func NewObjectStoreResource() resource.Resource {
	return &ObjectStoreResource{}
}

// ObjectStoreResource defines the resource implementation.
type ObjectStoreResource struct {
	httpClient    *http.Client
	httpEndpoint  string
	httpAuthToken string
}

// ObjectStoreResourceModel describes the resource data model.
type ObjectStoreResourceModel struct {
	Id           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	PoolName     types.String `tfsdk:"pool_name"`
	S3BucketName types.String `tfsdk:"s3_bucket_name"`
	S3Prefix     types.String `tfsdk:"s3_prefix"`
	S3IamRoleArn types.String `tfsdk:"s3_iam_role_arn"`
}

func (r *ObjectStoreResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_object_store"
}

func (r *ObjectStoreResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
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
			"pool_name": schema.StringAttribute{
				MarkdownDescription: "The name of the Object Store Pool that this Object Store is pinned to.",
				Required:            true,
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
		},
	}
}

func (r *ObjectStoreResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

type AttributeError struct {
	AttributePath path.Path
	Summary       string
	Detail        string
}

func validateObjectStorePlan(plan *ObjectStoreResourceModel) *AttributeError {
	if plan.Name.IsNull() || plan.Name.IsUnknown() || plan.Name.ValueString() == "" {
		return &AttributeError{
			AttributePath: path.Root("name"),
			Summary:       "Missing required value",
			Detail:        "The Object Store name is required.",
		}
	}
	if plan.S3BucketName.IsNull() || plan.S3BucketName.IsUnknown() || plan.S3BucketName.ValueString() == "" {
		return &AttributeError{
			AttributePath: path.Root("s3_bucket_name"),
			Summary:       "Missing required value",
			Detail:        "The S3 bucket name is required.",
		}
	}
	if plan.S3IamRoleArn.IsNull() || plan.S3IamRoleArn.IsUnknown() || plan.S3IamRoleArn.ValueString() == "" || len(plan.S3IamRoleArn.ValueString()) < 20 || !strings.HasPrefix(plan.S3IamRoleArn.ValueString(), "arn:aws:") {
		return &AttributeError{
			AttributePath: path.Root("s3_iam_role_arn"),
			Summary:       "Missing required value",
			Detail:        "The S3 IAM Role ARN is required.",
		}
	}
	return nil
}

func marshalObjectStoreRequest(plan *ObjectStoreResourceModel) (*bytes.Buffer, error) {
	requestData := ObjectStoreData{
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
	}
	requestJson, err := json.Marshal(requestData)
	if err != nil {
		return nil, err
	}
	requestBody := bytes.NewBuffer(requestJson)
	return requestBody, nil
}

func sendObjectStoreRequest(plan *ObjectStoreResourceModel, r *ObjectStoreResource, requestBody *bytes.Buffer) error {
	client := *r.httpClient
	patchUrl := fmt.Sprintf("%s/v2/objectstore/%s", r.httpEndpoint, plan.Name.ValueString())
	patchRequest, err := http.NewRequest("PATCH", patchUrl, requestBody)
	if err != nil {
		return err
	}
	patchRequest.Header.Set("Content-Type", "application/json")
	patchRequest.Header.Set("Authorization", r.httpAuthToken)
	httpResp, err := client.Do(patchRequest)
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

func (r *ObjectStoreResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Only run during updates: skip Create (state null), Delete (plan null), or unconfigured provider.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() || r.httpClient == nil {
		return
	}

	var state ObjectStoreResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var plan ObjectStoreResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func (r *ObjectStoreResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ObjectStoreResourceModel

	// Retrieve values from the plan
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	validationErr := validateObjectStorePlan(&plan)
	if validationErr != nil {
		resp.Diagnostics.AddAttributeError(validationErr.AttributePath, validationErr.Summary, validationErr.Detail)
		return
	}

	client := *r.httpClient
	postUrl := fmt.Sprintf("%s/v2/objectstore/%s", r.httpEndpoint, plan.Name.ValueString())

	requestMap := map[string]any{
		"name":      plan.Name.ValueString(),
		"pool_name": plan.PoolName.ValueString(),
	}

	requestJson, err := json.Marshal(requestMap)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to marshal request body, got error: %s", err))
		return
	}
	requestBody := bytes.NewBuffer(requestJson)
	postRequest, err := http.NewRequest("POST", postUrl, requestBody)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create HTTP request to create Object Store, got error: %s", err))
		return
	}
	postRequest.Header.Set("Content-Type", "application/json")
	postRequest.Header.Set("Authorization", r.httpAuthToken)
	httpResp, err := client.Do(postRequest)
	if httpResp != nil {
		defer func() { _ = httpResp.Body.Close() }()
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create Object Store, got error: %s", err))
		return
	}
	if httpResp.StatusCode >= 300 {
		body, _ := io.ReadAll(httpResp.Body)
		msg := fmt.Sprintf("Unable to create Object Store, got non-200 response: %s %s", httpResp.Status, string(body))
		resp.Diagnostics.AddError("Client Error", msg)
		return
	}

	plan.Id = types.StringValue(plan.Name.ValueString())

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ObjectStoreResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ObjectStoreResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	client := *r.httpClient
	deleteUrl := fmt.Sprintf("%s/v2/objectstore/%s", r.httpEndpoint, state.Name.ValueString())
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

func (r *ObjectStoreResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ObjectStoreResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Find object store
	client := *r.httpClient
	foundObjectStore, err := describeObjectStore(client, state.Name.ValueString(), r.httpEndpoint, r.httpAuthToken)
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

	// Set refreshed state
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *ObjectStoreResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ObjectStoreResourceModel

	// Retrieve values from the plan
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	validationErr := validateObjectStorePlan(&plan)
	if validationErr != nil {
		resp.Diagnostics.AddAttributeError(validationErr.AttributePath, validationErr.Summary, validationErr.Detail)
		return
	}

	// Update and allow retrying up to 3 times in case of transient errors.
	if err := r.applyObjectStoreWithRetry(ctx, &plan); err != nil {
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

func (r *ObjectStoreResource) applyObjectStoreWithRetry(ctx context.Context, plan *ObjectStoreResourceModel) error {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	attempt := 0
	var lastErr error
	for attempt < 4 {
		requestBody, err := marshalObjectStoreRequest(plan)
		if err != nil {
			return fmt.Errorf("unable to marshal object store request to JSON: %w", err)
		}
		if err = sendObjectStoreRequest(plan, r, requestBody); err != nil {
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

func (r *ObjectStoreResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), req, resp)
}

type ObjectStoreData struct {
	Name          string `json:"name"`
	StorageConfig struct {
		S3 struct {
			BucketName string `json:"bucket_name"`
			Prefix     string `json:"prefix"`
			IamRoleArn string `json:"iam_role_arn"`
		} `json:"s3"`
	} `json:"storage_config"`
}

func describeObjectStore(client http.Client, name string, httpEndpoint string, httpAuthToken string) (*ObjectStoreData, error) {
	getRequest, err := http.NewRequest("GET", fmt.Sprintf("%s/v2/objectstore/%s", httpEndpoint, name), nil)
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

	var objectStore ObjectStoreData
	err = json.Unmarshal(bodyBytes, &objectStore)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling JSON: %v", err)
	}
	return &objectStore, nil
}
