package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/attribute"

	"github.com/jdotrjs/nonstdlib/ctxkey"
)

// TODO[loom:cleanup]: this was carried over from original impl bc GetCtxAttrs
// was used while recording request metrics. Refresh on what use case this
// solves then determine if it should be kept.

var AttrsCtxKey = ctxkey.New[map[string]attribute.Value]("req_metrics_attr")

// UpdateAttributes will call the provided function and return a new context
// having updated the attribute map to whatever the function returns.
func UpdateCtxAttributes(
	ctx context.Context,
	fn func(map[string]attribute.Value) (map[string]attribute.Value, error),
) (context.Context, error) {
	cur, ok := AttrsCtxKey.Get(ctx)
	if !ok {
		cur = map[string]attribute.Value{}
	}
	newMap, err := fn(cur)
	if err != nil {
		return nil, err
	}
	return AttrsCtxKey.Set(ctx, newMap), nil
}

func GetCtxAttrs(ctx context.Context) []attribute.KeyValue {
	attrs, ok := AttrsCtxKey.Get(ctx)
	if !ok || len(attrs) == 0 {
		return nil
	}
	kvAttrs := make([]attribute.KeyValue, len(attrs))
	i := 0
	for k, v := range attrs {
		kvAttrs[i] = attribute.KeyValue{Key: attribute.Key(k), Value: v}
		i++
	}
	return kvAttrs
}
