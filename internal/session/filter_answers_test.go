package session

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"
)

func TestFilterAnswersAskOnceForATextAndKeepItsRefusal(t *testing.T) {
	t.Parallel()
	var answers FilterAnswers
	refused, asked := errors.New("refused"), 0
	for range 3 {
		if got := answers.About(t.Context(), "wrong", func(context.Context) (FilterAnswer, bool) { asked++; return FilterAnswer{Refusal: refused}, true }).Refusal; !errors.Is(got, refused) {
			t.Errorf("Refusal = %v, want %v", got, refused)
		}
	}
	if asked != 1 {
		t.Errorf("asked %d times, want once", asked)
	}
}

func TestFilterAnswersStopAtTheirMostAndKeepWhatTheyKnow(t *testing.T) {
	t.Parallel()
	var answers FilterAnswers
	refused, asked := errors.New("refused"), 0
	ask := func(context.Context) (FilterAnswer, bool) { asked++; return FilterAnswer{Refusal: refused}, true }
	for i := range maxFiltersAsked + 10 {
		got := answers.About(t.Context(), fmt.Sprint(i), ask).Refusal
		if isAsked := i < maxFiltersAsked; (got != nil) != isAsked {
			t.Errorf("text %d: Refusal = %v, want a refusal: %t", i, got, isAsked)
		}
	}
	if asked != maxFiltersAsked {
		t.Errorf("asked about %d texts, want %d", asked, maxFiltersAsked)
	}
	if got := answers.About(t.Context(), "0", ask).Refusal; !errors.Is(got, refused) {
		t.Errorf("a text asked about before: Refusal = %v, want %v", got, refused)
	}
}

func TestFilterAnswersStopAfterAnAnswerThatIsNotAboutTheFilter(t *testing.T) {
	t.Parallel()
	var answers FilterAnswers
	asked := 0
	ask := func(context.Context) (FilterAnswer, bool) { asked++; return FilterAnswer{Document: "[]"}, false }
	for _, text := range []string{"a", "a", "b"} {
		if got := answers.About(t.Context(), text, ask); got != (FilterAnswer{}) {
			t.Errorf("%s: an answer %v, want none", text, got)
		}
	}
	if asked != 1 {
		t.Errorf("asked %d times, want once", asked)
	}
}

func TestFilterAnswersKeepTheDocumentAFilterMeans(t *testing.T) {
	t.Parallel()
	var answers FilterAnswers
	asked := 0
	for range 2 {
		got := answers.About(t.Context(), "costs.provider = 'aws'", func(context.Context) (FilterAnswer, bool) { asked++; return FilterAnswer{Document: "[aws]"}, true })
		if got.Document != "[aws]" || got.Refusal != nil {
			t.Errorf("About = %v, want the document", got)
		}
	}
	if asked != 1 {
		t.Errorf("asked %d times, want once", asked)
	}
}

// The resources of a plan wait for each other's answers, so the wait of one is no bound for the plan.
func TestFilterAnswersEndTheirWaitForAllTexts(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name         string
		answersAfter time.Duration
		wantAsked    int
		wantWait     time.Duration
	}{
		{"an answer that never comes", time.Hour, 1, maxAnswerWait},
		{"slow answers, the last cut short", 2900 * time.Millisecond, 4, maxAnswersWait},
		{"quick answers", 10 * time.Millisecond, maxFiltersAsked, maxFiltersAsked * 10 * time.Millisecond},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				var answers FilterAnswers
				asked, started := 0, time.Now()
				for i := range maxFiltersAsked + 10 {
					_ = answers.About(t.Context(), fmt.Sprint(i), func(ctx context.Context) (FilterAnswer, bool) {
						asked++
						select {
						case <-time.After(test.answersAfter):
							return FilterAnswer{}, true
						case <-ctx.Done():
							return FilterAnswer{Refusal: ctx.Err()}, false
						}
					})
				}
				if asked != test.wantAsked {
					t.Errorf("asked about %d texts, want %d", asked, test.wantAsked)
				}
				if waited := time.Since(started); waited != test.wantWait {
					t.Errorf("waited %s, want %s", waited, test.wantWait)
				}
			})
		})
	}
}

// An answer that decides the plan is asked for past every limit, and one the API did not give is not taken for one.
func TestANeededFilterAnswerHasNoLimit(t *testing.T) {
	t.Parallel()
	var answers FilterAnswers
	silent := func(context.Context) (FilterAnswer, bool) { return FilterAnswer{Document: "[]"}, false }
	answers.About(t.Context(), "unanswered", silent)
	asked := 0
	ask := func(context.Context) (FilterAnswer, bool) { asked++; return FilterAnswer{Document: "[aws]"}, true }
	for i := range 2 * (maxFiltersAsked + 5) {
		text := fmt.Sprint(i % (maxFiltersAsked + 5))
		if got, answered := answers.Needed(t.Context(), text, ask); !answered || got.Document != "[aws]" {
			t.Fatalf("text %s: %v, %t, want the API's answer", text, got, answered)
		}
	}
	if asked != maxFiltersAsked+5 {
		t.Errorf("asked %d times, want once for each text", asked)
	}
	if got, answered := answers.Needed(t.Context(), "unanswered", silent); answered || got != (FilterAnswer{}) {
		t.Errorf("no answer reads as %v, %t", got, answered)
	}
}

func TestNeededFilterAnswersLeaveTheChecksTheirOwn(t *testing.T) {
	t.Parallel()
	var answers FilterAnswers
	ask := func(context.Context) (FilterAnswer, bool) { return FilterAnswer{Document: "[aws]"}, true }
	for i := range maxFiltersAsked {
		answers.Needed(t.Context(), fmt.Sprint("needed", i), ask)
	}
	if got := answers.About(t.Context(), "checked", ask); got.Document != "[aws]" {
		t.Errorf("a check after them answers %v, want the API's", got)
	}
}
