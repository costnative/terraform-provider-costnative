package resources

import (
	"context"
	"net/http"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// An object whose last answer carried no version is still written, without a condition.
func TestAWriteWithoutAKnownVersionSendsNoCondition(t *testing.T) {
	t.Parallel()

	api := fakeapi.New(t)
	api.Handle("DELETE /v1/folders/{folderId}", func(fakeapi.Request) fakeapi.Response { return fakeapi.NoContent() })
	client, err := costnative.New("cf_org_test", costnative.WithBaseURL(api.URL))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	var diags diag.Diagnostics

	for _, condition := range []costnative.RequestOption{ifMatch(ctx, nil, &diags), conditionOn(`"7"`)} {
		if err := client.DeleteFolder(ctx, "fld_1", condition); err != nil {
			t.Fatal(err)
		}
	}

	sent := api.Requests(http.MethodDelete, "/v1/folders/fld_1")
	if diags.HasError() || len(sent) != 2 || sent[0].Header.Get("If-Match") != "" || sent[1].Header.Get("If-Match") != `"7"` {
		t.Errorf("sent %+v with %v, want no condition and then the version", sent, diags)
	}
}
