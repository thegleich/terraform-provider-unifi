package settings

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func TestMdnsModel_AsUnifiModel(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		enabledFor  string
		networkIDs  types.Set
		expectedIDs []string
	}{
		{
			name:        "some networks",
			enabledFor:  "some",
			networkIDs:  types.SetValueMust(types.StringType, []attr.Value{types.StringValue("a"), types.StringValue("b")}),
			expectedIDs: []string{"a", "b"},
		},
		{
			name:        "all networks",
			enabledFor:  "all",
			networkIDs:  types.SetNull(types.StringType),
			expectedIDs: nil,
		},
		{
			name:        "unknown network IDs",
			enabledFor:  "none",
			networkIDs:  types.SetUnknown(types.StringType),
			expectedIDs: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			model := mdnsModel{
				EnabledFor:           types.StringValue(tc.enabledFor),
				EnabledForNetworkIDs: tc.networkIDs,
			}
			model.ID = types.StringValue("test-id")

			unifiModel, diags := model.AsUnifiModel(context.Background())
			assert.False(t, diags.HasError())

			typed, ok := unifiModel.(*unifi.SettingMdns)
			assert.True(t, ok, "Expected model to be *unifi.SettingMdns")
			assert.Equal(t, "test-id", typed.ID)
			assert.Equal(t, tc.enabledFor, typed.EnabledFor)
			assert.ElementsMatch(t, tc.expectedIDs, typed.EnabledForNetworkIDs)
		})
	}
}

func TestMdnsModel_Merge(t *testing.T) {
	t.Parallel()

	model := mdnsModel{}
	diags := model.Merge(context.Background(), &unifi.SettingMdns{
		ID:                   "test-id",
		EnabledFor:           "some",
		EnabledForNetworkIDs: []string{"a", "b"},
	})
	assert.False(t, diags.HasError())

	assert.Equal(t, "test-id", model.ID.ValueString())
	assert.Equal(t, "some", model.EnabledFor.ValueString())
	var ids []string
	assert.False(t, model.EnabledForNetworkIDs.ElementsAs(context.Background(), &ids, false).HasError())
	assert.ElementsMatch(t, []string{"a", "b"}, ids)
}
