package main

import (
	"context"
	"fmt"
	"netbox/api"
	"os"

	"github.com/go-resty/resty/v2"
	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
)

// NetboxConfig defines the configuration for the Netbox provider
type NetboxConfig struct {
	URL   string `pulumi:"url"`
	Token string `pulumi:"token"`
}

// Configure implements infer.Config for NetboxConfig
func (c *NetboxConfig) Configure(ctx context.Context) (api.NetboxService, error) {
	restyClient := resty.New().
		SetBaseURL(c.URL).
		SetDebug(true).
		SetHeader("Authorization", fmt.Sprintf("Token %s", c.Token))

	return api.NetboxService{
		Client:    restyClient,
		AuthToken: c.Token,
	}, nil
}

// Annotate implements infer.Annotated for NetboxConfig
func (c *NetboxConfig) Annotate(a infer.Annotator) {
	a.Describe(&c.URL, "The base URL of the Netbox API (e.g., http://netbox.dev.scalyz.cloud:8000)")
	a.Describe(&c.Token, "The API token for authenticating with the Netbox API")
}

func main() {
	// Create config loader for NetboxConfig
	pConfig := infer.Config[*NetboxConfig](&NetboxConfig{})

	provider, err := infer.NewProviderBuilder().
		WithResources(
			infer.Resource(Region{}),
		).
		WithConfig(pConfig).
		WithNamespace("example").
		Build()

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s", err.Error())
		os.Exit(1)
	}

	err = provider.Run(context.Background(), "netbox", "0.1.0")

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s", err.Error())
		os.Exit(1)
	}
}

type Region struct {
	Service api.NetboxService
}

func (f *Region) Annotate(a infer.Annotator) {
	a.Describe(&f, "A file projected into a pulumi resource")
}

type RegionArgs struct {
	Name string `pulumi:"name"`
	Slug string `pulumi:"slug"`
}

func (f *RegionArgs) Annotate(a infer.Annotator) {
	a.Describe(&f.Name, "The content of the file.")
	a.Describe(&f.Slug, "If an already existing file should be deleted if it exists.")
}

type RegionState struct {
	Name     string `pulumi:"name"`
	Slug     string `pulumi:"slug"`
	RegionID int    `pulumi:"region_id"`
}

func (f *RegionState) Annotate(a infer.Annotator) {
	a.Describe(&f.Name, "The content of the file.")
	a.Describe(&f.Slug, "If an already existing file should be deleted if it exists.")
	a.Describe(&f.RegionID, "The path of the file.")
}

func (r Region) Create(ctx context.Context, req infer.CreateRequest[RegionArgs]) (resp infer.CreateResponse[RegionState], err error) {
	if req.DryRun { // Don't do the actual creating if in preview
		return infer.CreateResponse[RegionState]{ID: req.Inputs.Slug}, nil
	}

	netBoxConfig := infer.GetConfig[*NetboxConfig](ctx)

	// fmt.Println(fmt.Sprintf("[DEBUG] NetBox configuration: %+v", *netBoxConfig))

	service, err := netBoxConfig.Configure(ctx)
	if err != nil {
		return resp, fmt.Errorf("Error when calling provider config: %s", err.Error())
	}

	createRequest := api.CreateRegionRequest{
		Name:        req.Inputs.Name,
		Slug:        req.Inputs.Slug,
		Description: fmt.Sprintf("Region for %s", req.Inputs.Name),
	}

	createRegionResp, err := service.CreateRegion(createRequest)
	if err != nil {
		return resp, err
	}

	fmt.Println(fmt.Sprintf("[DEBUG] NetBox Region Create Response: %+v", createRegionResp))

	return infer.CreateResponse[RegionState]{
		ID: req.Inputs.Slug,
		Output: RegionState{
			Name:     req.Inputs.Name,
			Slug:     req.Inputs.Slug,
			RegionID: createRegionResp.ID,
		},
	}, nil
}

func (Region) Delete(ctx context.Context, req infer.DeleteRequest[RegionState]) (resp infer.DeleteResponse, err error) {

	netBoxConfig := infer.GetConfig[*NetboxConfig](ctx)

	service, err := netBoxConfig.Configure(ctx)
	if err != nil {
		return resp, fmt.Errorf("Error when calling provider config: %s", err.Error())
	}

	deleteRequest := []api.DeleteRegionUnit{
		{
			Name: req.State.Name,
			Slug: req.State.Slug,
			ID:   req.State.RegionID,
		},
	}

	err = service.DeleteRegion(deleteRequest)
	if err != nil {
		return resp, err
	}

	return infer.DeleteResponse{}, nil
}

func (Region) Check(ctx context.Context, req infer.CheckRequest) (infer.CheckResponse[RegionArgs], error) {
	args, f, err := infer.DefaultCheck[RegionArgs](ctx, req.NewInputs)

	return infer.CheckResponse[RegionArgs]{
		Inputs:   args,
		Failures: f,
	}, err
}

func (Region) Update(ctx context.Context, req infer.UpdateRequest[RegionArgs, RegionState]) (infer.UpdateResponse[RegionState], error) {
	if req.DryRun { // Don't do the update if in preview
		return infer.UpdateResponse[RegionState]{}, nil
	}

	return infer.UpdateResponse[RegionState]{
		Output: RegionState{
			Name:     req.Inputs.Name,
			Slug:     req.Inputs.Slug,
			RegionID: req.State.RegionID,
		},
	}, nil
}

func (Region) Diff(ctx context.Context, req infer.DiffRequest[RegionArgs, RegionState]) (infer.DiffResponse, error) {
	diff := map[string]p.PropertyDiff{}
	if req.Inputs.Name != req.State.Name {
		diff["name"] = p.PropertyDiff{Kind: p.Update}
	}
	if req.Inputs.Slug != req.State.Slug {
		diff["slug"] = p.PropertyDiff{Kind: p.Update}
	}
	return infer.DiffResponse{
		DeleteBeforeReplace: true,
		HasChanges:          len(diff) > 0,
		DetailedDiff:        diff,
	}, nil
}

func (Region) Read(ctx context.Context, req infer.ReadRequest[RegionArgs, RegionState]) (infer.ReadResponse[RegionArgs, RegionState], error) {
	path := req.ID
	return infer.ReadResponse[RegionArgs, RegionState]{
		ID: path,
		Inputs: RegionArgs{
			Name: req.Inputs.Name,
			Slug: req.Inputs.Slug,
		},
		State: RegionState{
			Name:     req.Inputs.Name,
			Slug:     req.Inputs.Slug,
			RegionID: req.State.RegionID,
		},
	}, nil
}

func (Region) WireDependencies(f infer.FieldSelector, args *RegionArgs, state *RegionState) {
	f.OutputField(&state.Name).DependsOn(f.InputField(&args.Name))
	f.OutputField(&state.Slug).DependsOn(f.InputField(&args.Slug))
}
