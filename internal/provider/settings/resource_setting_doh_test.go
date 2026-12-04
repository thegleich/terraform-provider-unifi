package settings

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func TestDohModel_AsUnifiModel(t *testing.T) {
	t.Parallel()

	serverType := types.ObjectType{AttrTypes: (&dohCustomServerModel{}).AttributeTypes()}
	model := dohModel{
		State:       types.StringValue("custom"),
		ServerNames: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("cloudflare")}),
		CustomServers: types.ListValueMust(serverType, []attr.Value{
			types.ObjectValueMust(serverType.AttrTypes, map[string]attr.Value{
				"enabled":     types.BoolValue(true),
				"sdns_stamp":  types.StringValue("sdns://example"),
				"server_name": types.StringValue("example"),
			}),
		}),
	}
	model.ID = types.StringValue("test-id")

	unifiModel, diags := model.AsUnifiModel(context.Background())
	assert.False(t, diags.HasError())

	typed, ok := unifiModel.(*unifi.SettingDoh)
	assert.True(t, ok, "Expected model to be *unifi.SettingDoh")
	assert.Equal(t, "test-id", typed.ID)
	assert.Equal(t, "custom", typed.State)
	assert.Equal(t, []string{"cloudflare"}, typed.ServerNames)
	assert.Equal(t, []unifi.SettingDohCustomServers{{Enabled: true, SdnsStamp: "sdns://example", ServerName: "example"}}, typed.CustomServers)
}

func TestDohModel_AsUnifiModelUnknown(t *testing.T) {
	t.Parallel()

	model := dohModel{
		State:         types.StringValue("auto"),
		ServerNames:   types.SetUnknown(types.StringType),
		CustomServers: types.ListNull(types.ObjectType{AttrTypes: (&dohCustomServerModel{}).AttributeTypes()}),
	}

	unifiModel, diags := model.AsUnifiModel(context.Background())
	assert.False(t, diags.HasError())

	typed := unifiModel.(*unifi.SettingDoh)
	assert.Nil(t, typed.ServerNames)
	assert.Nil(t, typed.CustomServers)
}

func TestDohModel_Merge(t *testing.T) {
	t.Parallel()

	model := dohModel{}
	diags := model.Merge(context.Background(), &unifi.SettingDoh{
		ID:            "test-id",
		State:         "manual",
		ServerNames:   []string{"cloudflare", "google"},
		CustomServers: []unifi.SettingDohCustomServers{{Enabled: false, SdnsStamp: "sdns://example", ServerName: "example"}},
	})
	assert.False(t, diags.HasError())

	assert.Equal(t, "test-id", model.ID.ValueString())
	assert.Equal(t, "manual", model.State.ValueString())
	var names []string
	assert.False(t, model.ServerNames.ElementsAs(context.Background(), &names, false).HasError())
	assert.ElementsMatch(t, []string{"cloudflare", "google"}, names)
	var servers []dohCustomServerModel
	assert.False(t, model.CustomServers.ElementsAs(context.Background(), &servers, false).HasError())
	assert.Len(t, servers, 1)
	assert.False(t, servers[0].Enabled.ValueBool())
	assert.Equal(t, "example", servers[0].ServerName.ValueString())
}
