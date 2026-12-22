package webrunner_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/gosom/scrapemate"
	"github.com/gosom/scrapemate/adapters/providers/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The web runner ends a search after a while without a finished scrapemate job
// (scrapemateapp.WithExitOnInactivity). The first job of a search scrolls the whole
// Google Maps list and often takes more than a minute. These tests guard the fix in
// third_party/scrapemate: until a job finishes, inactivity is counted from the start.

// slowFetcher answers every job after delay, or when the run ends.
type slowFetcher struct {
	delay time.Duration
}

func (f slowFetcher) Fetch(ctx context.Context, _ scrapemate.IJob) scrapemate.Response {
	select {
	case <-time.After(f.delay):
		return scrapemate.Response{StatusCode: http.StatusOK}
	case <-ctx.Done():
		return scrapemate.Response{Error: ctx.Err()}
	}
}

func (slowFetcher) Close() error { return nil }

// listJob stands for the search page: it gives one result.
type listJob struct {
	scrapemate.Job
}

func (*listJob) Process(context.Context, *scrapemate.Response) (any, []scrapemate.IJob, error) {
	return "list", nil, nil
}

// runOneJob runs scrapemate with one job whose page takes delay to load. It returns how
// many results came out, how long the run took and why it ended.
func runOneJob(t *testing.T, delay, inactivity time.Duration) (results int, took time.Duration, cause error) {
	t.Helper()

	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)

	provider := memory.New()

	mate, err := scrapemate.New(
		scrapemate.WithContext(ctx, cancel),
		scrapemate.WithJobProvider(provider),
		scrapemate.WithHTTPFetcher(slowFetcher{delay: delay}),
		scrapemate.WithExitBecauseOfInactivity(inactivity),
	)
	require.NoError(t, err)

	counted := make(chan int, 1)

	go func() {
		n := 0
		for range mate.Results() {
			n++
		}

		counted <- n
	}()

	require.NoError(t, provider.Push(ctx, &listJob{Job: scrapemate.Job{ID: "list"}}))

	start := time.Now()

	require.NoError(t, mate.Start())

	return <-counted, time.Since(start), context.Cause(ctx)
}

func Test_inactivity_aFirstJobLongerThanACheckIsKept(t *testing.T) {
	// With 2s of allowed inactivity the check runs every second. Before the fix, the first
	// check saw no finished job yet, took it as inactivity and dropped the page that was
	// still loading.
	results, took, cause := runOneJob(t, 1250*time.Millisecond, 2*time.Second)

	assert.Equal(t, 1, results)
	assert.GreaterOrEqual(t, took, 1250*time.Millisecond)
	require.ErrorIs(t, cause, scrapemate.ErrInactivityTimeout, "the run still ends once idle")
}

func Test_inactivity_aFirstJobThatNeverEndsStillStopsTheRun(t *testing.T) {
	results, took, cause := runOneJob(t, time.Hour, 2*time.Second)

	assert.Zero(t, results)
	assert.Less(t, took, 5*time.Second)
	require.ErrorIs(t, cause, scrapemate.ErrInactivityTimeout)
}
