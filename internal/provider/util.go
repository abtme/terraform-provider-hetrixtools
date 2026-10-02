package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/abtme/terraform-provider-hetrixtools/internal/client"
)

func sprintf(f string, a ...any) string { return fmt.Sprintf(f, a...) }

// clientFrom extracts the configured client in Configure methods.
func clientFrom(data any, diags *diag.Diagnostics) *client.Client {
	if data == nil {
		return nil // provider not configured yet (e.g. during validation)
	}
	c, ok := data.(*client.Client)
	if !ok {
		diags.AddError("Unexpected provider data", fmt.Sprintf("expected *client.Client, got %T", data))
		return nil
	}
	return c
}

func strOrNull(p *string) types.String {
	if p == nil {
		return types.StringNull()
	}
	return types.StringValue(*p)
}

func intOrNull(p *int64) types.Int64 {
	if p == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*p)
}

func ptrInt(v types.Int64) *int64 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	x := v.ValueInt64()
	return &x
}

func known(v attr.Value) bool { return !v.IsNull() && !v.IsUnknown() }

func stringSet(ctx context.Context, in []string, diags *diag.Diagnostics) types.Set {
	sort.Strings(in)
	s, d := types.SetValueFrom(ctx, types.StringType, in)
	diags.Append(d...)
	return s
}

func setStrings(ctx context.Context, s types.Set, diags *diag.Diagnostics) []string {
	if !known(s) {
		return nil
	}
	var out []string
	diags.Append(s.ElementsAs(ctx, &out, false)...)
	sort.Strings(out)
	return out
}

func importID(id string) path.Path { return path.Root(id) }

// diagSink lets model helpers report conversion problems without importing diag everywhere.
type diagSink struct{ d *diag.Diagnostics }

func (s *diagSink) set(ctx context.Context, in []string) types.Set { return stringSet(ctx, in, s.d) }

func (s *diagSink) int64Set(ctx context.Context, in []int64) types.Set {
	l, dd := types.SetValueFrom(ctx, types.Int64Type, in)
	s.d.Append(dd...)
	return l
}

// stale handles the result of a wait-for-API poll. A timeout is downgraded to a warning
// (the write succeeded; the read side is just slow) so state is still recorded and the
// next refresh converges; any other error aborts. It reports whether to continue.
func stale(d *diag.Diagnostics, what string, err error) bool {
	if err == nil {
		return true
	}
	if errors.Is(err, client.ErrPollTimeout) {
		d.AddWarning("HetrixTools is slow to reflect the change",
			fmt.Sprintf("Waiting for %s: %s. The change was accepted; state was recorded from the latest read and may be stale until the next refresh.", what, err))
		return true
	}
	d.AddError("Waiting for "+what, err.Error())
	return false
}
