//nolint:testpackage // we need to test unexported functions in the same package
package gmaps

import (
	"context"
	"testing"
	"time"

	"github.com/gosom/scrapemate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// feedPage is a results feed that holds counts[i] places after the i-th scroll, and the
// last count from then on. It panics on any method that scroll should not use.
type feedPage struct {
	scrapemate.BrowserPage

	counts  []any
	scrolls int
	nudges  int
	onEval  func()
}

func (p *feedPage) Eval(_ string, args ...any) (any, error) {
	if p.onEval != nil {
		p.onEval()
	}

	if nudge, _ := args[0].([]any)[2].(bool); nudge {
		p.nudges++
	}

	count := p.counts[min(p.scrolls, len(p.counts)-1)]
	p.scrolls++

	return count, nil
}

func (p *feedPage) WaitForTimeout(time.Duration) {}

func Test_scroll(t *testing.T) {
	tests := []struct {
		name       string
		counts     []any
		maxDepth   int
		wantPlaces int
		wantScroll int
	}{
		{
			"a slow batch is not the end of the list",
			[]any{20, 20, 20, 32, 40, 40, 40, 40, 60, 120},
			10, 120, 10 + maxStalledScrolls,
		},
		{
			"gives up when no place arrives",
			[]any{20},
			10, 20, 1 + maxStalledScrolls,
		},
		{
			"an empty feed ends",
			[]any{0},
			10, 0, maxStalledScrolls,
		},
		{
			"stops at the asked depth",
			[]any{20, 40, 60, 80},
			2, 40, 2,
		},
		{
			"a feed that shrinks keeps the largest count",
			[]any{40, 38},
			10, 40, 1 + maxStalledScrolls,
		},
		{
			"float numbers",
			[]any{20.0, 40.0},
			2, 40, 2,
		},
	}

	for i := range tests {
		tt := tests[i]
		t.Run(tt.name, func(t *testing.T) {
			page := &feedPage{counts: tt.counts}

			got, err := scroll(context.Background(), page, tt.maxDepth, "div")
			require.NoError(t, err)
			assert.Equal(t, tt.wantPlaces, got)
			assert.Equal(t, tt.wantScroll, page.scrolls)
		})
	}
}

func Test_scroll_nudgesOnlyAStalledFeed(t *testing.T) {
	page := &feedPage{counts: []any{20, 20, 40, 60, 60, 80}}

	_, err := scroll(context.Background(), page, 4, "div")
	require.NoError(t, err)
	assert.Equal(t, 2, page.nudges)
}

func Test_scroll_stopsWhenTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	page := &feedPage{counts: []any{20, 40, 60}, onEval: cancel}

	got, err := scroll(ctx, page, 10, "div")
	require.NoError(t, err)
	assert.Equal(t, 20, got)
	assert.Equal(t, 1, page.scrolls)
}

func Test_scroll_unexpectedResult(t *testing.T) {
	_, err := scroll(context.Background(), &feedPage{counts: []any{"20"}}, 10, "div")
	require.Error(t, err)
}
