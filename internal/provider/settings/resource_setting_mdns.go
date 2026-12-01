package settings

import (
	"context"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
	ut "github.com/filipowm/terraform-provider-unifi/internal/provider/types"
	"github.com/filipowm/terraform-provider-unifi/internal/provider/validators"
)

type mdnsModel struct {
	base.Model
	EnabledFor           types.String `tfsdk:"enabled_for"`
	EnabledForNetworkIDs types.Set    `tfsdk:"enabled_for_network_ids"`
}

func (d *mdnsModel) AsUnifiModel(ctx context.Context) (interface{}, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	model := &unifi.SettingMdns{
		ID:         d.ID.ValueString(),
		EnabledFor: d.EnabledFor.ValueString(),
	}
	if !d.EnabledForNetworkIDs.IsNull() && !d.EnabledForNetworkIDs.IsUnknown() {
		diags.Append(d.EnabledForNetworkIDs.ElementsAs(ctx, &model.EnabledForNetworkIDs, false)...)
	}

	return model, diags
}

func (d *mdnsModel) Merge(ctx context.Context, other interface{}) diag.Diagnostics {
	diags := diag.Diagnostics{}

	model, ok := other.(*unifi.SettingMdns)
	if !ok {
		diags.AddError("Cannot merge", "Cannot merge type that is not *unifi.SettingMdns")
		return diags
	}

	d.ID = types.StringValue(model.ID)
	d.EnabledFor = types.StringValue(model.EnabledFor)
	networkIDs, setDiags := types.SetValueFrom(ctx, types.StringType, model.EnabledForNetworkIDs)
	diags.Append(setDiags...)
	d.EnabledForNetworkIDs = networkIDs

	return diags
}

var (
	_ base.ResourceModel                    = &mdnsModel{}
	_ resource.Resource                     = &mdnsResource{}
	_ resource.ResourceWithConfigure        = &mdnsResource{}
	_ resource.ResourceWithImportState      = &mdnsResource{}
	_ resource.ResourceWithConfigValidators = &mdnsResource{}
)

type mdnsResource struct {
	*base.GenericResource[*mdnsModel]
}

func (r *mdnsResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		validators.RequiredTogetherIf(path.MatchRoot("enabled_for"), types.StringValue("some"), path.MatchRoot("enabled_for_network_ids")),
		validators.RequiredNoneIf(path.MatchRoot("enabled_for"), types.StringValue("all"), path.MatchRoot("enabled_for_network_ids")),
		validators.RequiredNoneIf(path.MatchRoot("enabled_for"), types.StringValue("none"), path.MatchRoot("enabled_for_network_ids")),
	}
}

func (r *mdnsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the site-wide Multicast DNS (mDNS) proxy setting, which decides on which networks the gateway " +
			"forwards mDNS (Bonjour/Avahi) for cross-network service discovery.\n\n" +
			"On controllers that have this setting, it replaces the per-network `multicast_dns` attribute of `unifi_network`: " +
			"the controller derives each network's mDNS state from it.",
		Attributes: map[string]schema.Attribute{
			"id":   ut.ID(),
			"site": ut.SiteAttribute(),
			"enabled_for": schema.StringAttribute{
				MarkdownDescription: "Networks the mDNS proxy is enabled for. Valid values are:\n" +
					"* `all` - every network (shown as *Auto* in the UI)\n" +
					"* `some` - only the networks in `enabled_for_network_ids`\n" +
					"* `none` - mDNS proxy is off",
				Required: true,
				Validators: []validator.String{
					stringvalidator.OneOf("all", "some", "none"),
				},
			},
			"enabled_for_network_ids": schema.SetAttribute{
				MarkdownDescription: "IDs of the networks the mDNS proxy is enabled for. Required when `enabled_for` is `some`, " +
					"and not allowed otherwise.",
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
				},
			},
		},
	}
}

func NewMdnsResource() resource.Resource {
	r := &mdnsResource{}
	r.GenericResource = NewSettingResource(
		"unifi_setting_mdns",
		func() *mdnsModel { return &mdnsModel{} },
		func(ctx context.Context, client *base.Client, site string) (interface{}, error) {
			return client.GetSettingMdns(ctx, site)
		},
		func(ctx context.Context, client *base.Client, site string, body interface{}) (interface{}, error) {
			b, _ := body.(*unifi.SettingMdns)
			return client.UpdateSettingMdns(ctx, site, b)
		},
	)
	return r
}
