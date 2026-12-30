package resources

import (
	"context"
	"errors"
	"maps"
	"testing"
	"time"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
)

func pending() error {
	return &costnative.CostnativeError{Status: 400, FieldErrors: []costnative.FieldError{
		{Reason: "not shared yet", Code: costnative.CodeGCPAccessPending},
	}}
}

func sameTimeout(timeout time.Duration) map[string]time.Duration {
	return map[string]time.Duration{
		costnative.CodeGCPAccessPending: timeout, costnative.CodeAWSAccessPending: timeout, costnative.CodeAzureAccessPending: timeout,
	}
}

// Azure takes up to ten minutes to apply a role assignment, Google and AWS seconds, so each code is
// waited for as long as its cloud needs and a grant that never comes fails no later than that.
func TestAccessPendingIsRetriedAsLongAsItsCloudNeeds(t *testing.T) {
	t.Parallel()
	want := map[string]time.Duration{
		"gcp_access_pending": 3 * time.Minute, "aws_access_pending": 3 * time.Minute, "azure_access_pending": 10 * time.Minute,
	}
	if !maps.Equal(accessPendingRetryTimeouts, want) {
		t.Fatalf("timeouts = %v, want %v", accessPendingRetryTimeouts, want)
	}

	timeouts := map[string]time.Duration{costnative.CodeGCPAccessPending: 0, costnative.CodeAzureAccessPending: time.Minute}
	for code, retried := range map[string]bool{costnative.CodeGCPAccessPending: false, costnative.CodeAzureAccessPending: true} {
		calls := 0
		_, err := retryingAccessPending(context.Background(), func() (*costnative.Connection, error) {
			calls++
			if calls > 1 {
				return &costnative.Connection{ID: "prv_1"}, nil
			}
			return nil, &costnative.CostnativeError{Status: 400, FieldErrors: []costnative.FieldError{{Code: code}}}
		}, time.Millisecond, timeouts)
		if (err == nil) != retried {
			t.Errorf("%s: err %v after %d calls, want retried %v", code, err, calls, retried)
		}
	}
}

func TestCreateConnectionRetriesGcpAccessPendingUntilItConnects(t *testing.T) {
	t.Parallel()
	calls := 0
	created, err := retryingAccessPending(context.Background(), func() (*costnative.Connection, error) {
		calls++
		if calls < 3 {
			return nil, pending()
		}
		return &costnative.Connection{ID: "prv_1"}, nil
	}, time.Millisecond, sameTimeout(time.Second))

	if err != nil || created.ID != "prv_1" || calls != 3 {
		t.Fatalf("created %+v, err %v, calls %d", created, err, calls)
	}
}

func TestCreateConnectionRetriesAwsAccessPendingUntilItConnects(t *testing.T) {
	t.Parallel()
	calls := 0
	created, err := retryingAccessPending(context.Background(), func() (*costnative.Connection, error) {
		calls++
		if calls < 2 {
			return nil, &costnative.CostnativeError{Status: 400, FieldErrors: []costnative.FieldError{
				{Reason: "role not assumable yet", Code: costnative.CodeAWSAccessPending},
			}}
		}
		return &costnative.Connection{ID: "prv_aws"}, nil
	}, time.Millisecond, sameTimeout(time.Second))

	if err != nil || created.ID != "prv_aws" || calls != 2 {
		t.Fatalf("created %+v, err %v, calls %d", created, err, calls)
	}
}

func TestCreateConnectionDoesNotRetryOtherFailures(t *testing.T) {
	t.Parallel()
	calls := 0
	_, err := retryingAccessPending(context.Background(), func() (*costnative.Connection, error) {
		calls++
		return nil, &costnative.CostnativeError{Status: 400, Detail: "invalid billing account"}
	}, time.Millisecond, sameTimeout(time.Second))

	if err == nil || calls != 1 {
		t.Fatalf("err %v, calls %d", err, calls)
	}
}

func TestCreateConnectionGivesUpAtTheDeadline(t *testing.T) {
	t.Parallel()
	calls := 0
	_, err := retryingAccessPending(context.Background(), func() (*costnative.Connection, error) {
		calls++
		return nil, pending()
	}, 10*time.Millisecond, sameTimeout(35*time.Millisecond))

	if !costnative.HasCode(err, costnative.CodeGCPAccessPending) || calls < 2 || calls > 4 {
		t.Fatalf("err %v, calls %d", err, calls)
	}
}

func TestUpdateConnectionRetriesAwsAccessPendingUntilItIsStored(t *testing.T) {
	t.Parallel()
	calls := 0
	updated, err := retryingAccessPending(context.Background(), func() (*costnative.Connection, error) {
		calls++
		if calls < 2 {
			return nil, &costnative.CostnativeError{Status: 400, FieldErrors: []costnative.FieldError{
				{Reason: "role not assumable yet", Code: costnative.CodeAWSAccessPending},
			}}
		}
		return &costnative.Connection{ID: "prv_aws"}, nil
	}, time.Millisecond, sameTimeout(time.Second))

	if err != nil || updated.ID != "prv_aws" || calls != 2 {
		t.Fatalf("updated %+v, err %v, calls %d", updated, err, calls)
	}
}

func TestCreateConnectionStopsWhenCancelled(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := retryingAccessPending(ctx, func() (*costnative.Connection, error) {
		return nil, pending()
	}, time.Hour, sameTimeout(3*time.Hour))

	var apiErr *costnative.CostnativeError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err %v", err)
	}
}

// The schema default must match the server's, or an apply that omits the attribute plans a change
// on every run.
func TestConnectionSyncIntervalDefaultsToOnceADay(t *testing.T) {
	t.Parallel()
	var resp resource.SchemaResponse
	(&ConnectionResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)

	attribute := resp.Schema.Attributes["sync_interval_minutes"].(schema.Int64Attribute)
	var value defaults.Int64Response
	attribute.Default.DefaultInt64(context.Background(), defaults.Int64Request{}, &value)

	if got := value.PlanValue.ValueInt64(); got != 1440 {
		t.Fatalf("sync_interval_minutes defaults to %d, want 1440", got)
	}
}

// An apply that omits is_automatic_sync_enabled keeps the server's default, on, without planning a
// change on every run.
func TestConnectionAutomaticSyncDefaultsToOn(t *testing.T) {
	t.Parallel()
	var resp resource.SchemaResponse
	(&ConnectionResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)

	attribute := resp.Schema.Attributes["is_automatic_sync_enabled"].(schema.BoolAttribute)
	if !attribute.Optional || !attribute.Computed {
		t.Fatalf("is_automatic_sync_enabled optional %v computed %v, want both", attribute.Optional, attribute.Computed)
	}
	var value defaults.BoolResponse
	attribute.Default.DefaultBool(context.Background(), defaults.BoolRequest{}, &value)

	if !value.PlanValue.ValueBool() {
		t.Fatal("is_automatic_sync_enabled defaults to false, want true")
	}
}

// An apply that omits a switch keeps the server's default, off, without planning a change on every
// run.
func TestConnectionSwitchesDefaultToOff(t *testing.T) {
	t.Parallel()
	var resp resource.SchemaResponse
	(&ConnectionResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)

	for _, name := range []string{"collect_hourly", "repeats_connected_bill"} {
		attribute := resp.Schema.Attributes[name].(schema.BoolAttribute)
		if !attribute.Optional || !attribute.Computed {
			t.Fatalf("%s optional %v computed %v, want both", name, attribute.Optional, attribute.Computed)
		}
		var value defaults.BoolResponse
		attribute.Default.DefaultBool(context.Background(), defaults.BoolRequest{}, &value)

		if value.PlanValue.ValueBool() {
			t.Fatalf("%s defaults to true, want false", name)
		}
	}
}
