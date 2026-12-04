package settings

import (
	"context"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
	ut "github.com/filipowm/terraform-provider-unifi/internal/provider/types"
	"github.com/filipowm/terraform-provider-unifi/internal/provider/validators"
)

type dohCustomServerModel struct {
	Enabled    types.Bool   `tfsdk:"enabled"`
	SdnsStamp  types.String `tfsdk:"sdns_stamp"`
	ServerName types.String `tfsdk:"server_name"`
}

func (m *dohCustomServerModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled":     types.BoolType,
		"sdns_stamp":  types.StringType,
		"server_name": types.StringType,
	}
}

type dohModel struct {
	base.Model
	State         types.String `tfsdk:"state"`
	ServerNames   types.Set    `tfsdk:"server_names"`
	CustomServers types.List   `tfsdk:"custom_servers"`
}

func (d *dohModel) AsUnifiModel(ctx context.Context) (interface{}, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	model := &unifi.SettingDoh{
		ID:    d.ID.ValueString(),
		State: d.State.ValueString(),
	}
	if !d.ServerNames.IsNull() && !d.ServerNames.IsUnknown() {
		diags.Append(d.ServerNames.ElementsAs(ctx, &model.ServerNames, false)...)
	}
	if !d.CustomServers.IsNull() && !d.CustomServers.IsUnknown() {
		var servers []dohCustomServerModel
		diags.Append(d.CustomServers.ElementsAs(ctx, &servers, false)...)
		for _, s := range servers {
			model.CustomServers = append(model.CustomServers, unifi.SettingDohCustomServers{
				Enabled:    s.Enabled.ValueBool(),
				SdnsStamp:  s.SdnsStamp.ValueString(),
				ServerName: s.ServerName.ValueString(),
			})
		}
	}

	return model, diags
}

func (d *dohModel) Merge(ctx context.Context, other interface{}) diag.Diagnostics {
	diags := diag.Diagnostics{}

	model, ok := other.(*unifi.SettingDoh)
	if !ok {
		diags.AddError("Cannot merge", "Cannot merge type that is not *unifi.SettingDoh")
		return diags
	}

	d.ID = types.StringValue(model.ID)
	d.State = types.StringValue(model.State)

	serverNames, setDiags := types.SetValueFrom(ctx, types.StringType, model.ServerNames)
	diags.Append(setDiags...)
	d.ServerNames = serverNames

	servers := make([]dohCustomServerModel, 0, len(model.CustomServers))
	for _, s := range model.CustomServers {
		servers = append(servers, dohCustomServerModel{
			Enabled:    types.BoolValue(s.Enabled),
			SdnsStamp:  types.StringValue(s.SdnsStamp),
			ServerName: types.StringValue(s.ServerName),
		})
	}
	customServers, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: (&dohCustomServerModel{}).AttributeTypes()}, servers)
	diags.Append(listDiags...)
	d.CustomServers = customServers

	return diags
}

var (
	_ base.ResourceModel                    = &dohModel{}
	_ resource.Resource                     = &dohResource{}
	_ resource.ResourceWithConfigure        = &dohResource{}
	_ resource.ResourceWithImportState      = &dohResource{}
	_ resource.ResourceWithConfigValidators = &dohResource{}
)

type dohResource struct {
	*base.GenericResource[*dohModel]
}

func (r *dohResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		validators.RequiredTogetherIf(path.MatchRoot("state"), types.StringValue("manual"), path.MatchRoot("server_names")),
		validators.RequiredTogetherIf(path.MatchRoot("state"), types.StringValue("custom"), path.MatchRoot("custom_servers")),
	}
}

func (r *dohResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the gateway's encrypted DNS setting, which sends the gateway's upstream DNS queries " +
			"over DNS-over-HTTPS (DoH).",
		Attributes: map[string]schema.Attribute{
			"id":   ut.ID(),
			"site": ut.SiteAttribute(),
			"state": schema.StringAttribute{
				MarkdownDescription: "Encrypted DNS mode. Valid values are:\n" +
					"* `off` - plain DNS\n" +
					"* `auto` - providers chosen by the controller\n" +
					"* `manual` - the predefined providers in `server_names`\n" +
					"* `custom` - the servers in `custom_servers`",
				Required: true,
				Validators: []validator.String{
					stringvalidator.OneOf("off", "auto", "manual", "custom"),
				},
			},
			"server_names": schema.SetAttribute{
				MarkdownDescription: "Names of predefined DoH providers, e.g. `cloudflare` or `google`. Required when `state` is `manual`.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
			},
			"custom_servers": schema.ListNestedAttribute{
				MarkdownDescription: "Custom DoH servers. Required when `state` is `custom`.",
				Optional:            true,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"enabled": schema.BoolAttribute{
							MarkdownDescription: "Whether the server is used. Defaults to `true`.",
							Optional:            true,
							Computed:            true,
							Default:             booldefault.StaticBool(true),
						},
						"sdns_stamp": schema.StringAttribute{
							MarkdownDescription: "DNS stamp (`sdns://...`) describing the server.",
							Required:            true,
						},
						"server_name": schema.StringAttribute{
							MarkdownDescription: "Display name of the server.",
							Required:            true,
						},
					},
				},
			},
		},
	}
}

func NewDohResource() resource.Resource {
	r := &dohResource{}
	r.GenericResource = NewSettingResource(
		"unifi_setting_doh",
		func() *dohModel { return &dohModel{} },
		func(ctx context.Context, client *base.Client, site string) (interface{}, error) {
			return client.GetSettingDoh(ctx, site)
		},
		func(ctx context.Context, client *base.Client, site string, body interface{}) (interface{}, error) {
			b, _ := body.(*unifi.SettingDoh)
			return client.UpdateSettingDoh(ctx, site, b)
		},
	)
	return r
}
