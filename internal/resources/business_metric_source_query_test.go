package resources

import "testing"

// Only a member the API fills in with nothing, false or its own spelling makes two texts one query.
func TestSameMetricQueryReadsAMemberLeftOutAsItsDefault(t *testing.T) {
	t.Parallel()
	const usage = `{"metronome":{"type":"usage","billableMetricId":"m"}}`
	for _, c := range []struct {
		name, a, b string
		want       bool
	}{
		{"another key order", usage, `{ "metronome": { "billableMetricId": "m", "type": "usage" } }`, true},
		{"no split written out", usage, `{"metronome":{"type":"usage","billableMetricId":"m","groupBy":[]}}`, true},
		{"split by customer", usage, `{"metronome":{"type":"usage","billableMetricId":"m","groupBy":["customer"]}}`, false},
		{"another metric", usage, `{"metronome":{"type":"usage","billableMetricId":"n"}}`, false},
		{"empty filters", `{"aiUsage":{"metric":"ai.tokens"}}`, `{"aiUsage":{"metric":"ai.tokens","filters":{},"groupBy":[]}}`, true},
		{"a filter", `{"aiUsage":{"metric":"ai.tokens"}}`, `{"aiUsage":{"metric":"ai.tokens","filters":{"team":"a"}}}`, false},
		{"another form", usage, `{"aiUsage":{"metric":"ai.tokens"}}`, false},
	} {
		if got := sameMetricQuery(c.a, c.b); got != c.want {
			t.Errorf("%s: sameMetricQuery = %t, want %t", c.name, got, c.want)
		}
	}
}
