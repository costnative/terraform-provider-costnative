package session

import (
	"context"
	"sync"
	"time"
)

// maxFiltersAsked is how many cost filters one provider block has the API check in a run. Terraform starts
// a process for each block, so blocks with one token do not know of each other. A token may send 100
// requests in a minute, and terraform apply plans twice, so two blocks leave requests for what they create.
const maxFiltersAsked = 20

// How long a run waits for the API to check one filter, and to check all of them. The client would wait out a
// rate limit for a minute, and the write checks each filter in any case.
const (
	maxAnswerWait  = 3 * time.Second
	maxAnswersWait = 10 * time.Second
)

// FilterAnswer is what the API said about one cost filter: the document it stores for it, or why it refuses it.
// Both are empty for a filter it was not asked about.
type FilterAnswer struct {
	Document string
	Refusal  error
}

// FilterAnswers is what the API said about the cost filters of one provider block in one run, shared by its
// resources, so a text that several of them use is asked about once. Its zero value is ready to use.
type FilterAnswers struct {
	mu     sync.Mutex
	given  map[string]FilterAnswer
	asked  int
	waited time.Duration
	isOver bool
}

// About is the API's answer about the filter text. ask reports it and whether the API answered about the filter
// at all, before its context ends. After an answer that says nothing about the filter, after maxAnswersWait,
// and once maxFiltersAsked texts were asked about, it asks no further. One text is asked about at a time, so
// the wait of a run is the sum of its answers'.
func (a *FilterAnswers) About(
	ctx context.Context, text string, ask func(ctx context.Context) (answer FilterAnswer, answered bool),
) FilterAnswer {
	a.mu.Lock()
	defer a.mu.Unlock()
	if answer, known := a.given[text]; known {
		return answer
	}
	if a.isOver || a.asked >= maxFiltersAsked {
		return FilterAnswer{}
	}
	ctx, cancel := context.WithTimeout(ctx, min(maxAnswerWait, maxAnswersWait-a.waited))
	defer cancel()
	start := time.Now()
	answer, answered := ask(ctx)
	a.waited += time.Since(start)
	if !answered {
		a.isOver = true
		return FilterAnswer{}
	}
	a.asked++
	a.keep(text, answer)
	return answer
}

// Needed is About for a filter whose answer decides what is planned. No limit of a run holds for it: Terraform
// plans each changed object again in the apply, with answers of its own, and an answer the first plan went without
// would make the second another one, which Terraform refuses. It reports whether the API answered.
func (a *FilterAnswers) Needed(
	ctx context.Context, text string, ask func(ctx context.Context) (answer FilterAnswer, answered bool),
) (FilterAnswer, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if answer, known := a.given[text]; known {
		return answer, true
	}
	answer, answered := ask(ctx)
	if !answered {
		return FilterAnswer{}, false
	}
	a.keep(text, answer)
	return answer, true
}

func (a *FilterAnswers) keep(text string, answer FilterAnswer) {
	if a.given == nil {
		a.given = map[string]FilterAnswer{}
	}
	a.given[text] = answer
}
