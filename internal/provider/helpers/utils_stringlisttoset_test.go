package helpers

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netascode/xmldot"
)

func TestStringListToSet(t *testing.T) {
	body := `<c><v>4259840300</v><v>65000:5</v><v>no-export</v></c>`
	got := StringListToSet(GetNormalizedCommunityListXML(GetFromXPath(xmldot.Get(body, "c"), "v").Array()))
	want := types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue("65000:300"), types.StringValue("65000:5"), types.StringValue("no-export"),
	})
	if !got.Equal(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if !StringListToSet(types.ListValueMust(types.StringType, []attr.Value{})).Equal(types.SetValueMust(types.StringType, []attr.Value{})) {
		t.Fatal("empty list should convert to an empty set")
	}
}
