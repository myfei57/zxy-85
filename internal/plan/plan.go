package plan

import (
	"errors"
	"sync"
)

const (
	StepDry   = "dry"
	StepGlaze = "glaze"
	StepFeed  = "feed"
	StepRoll  = "roll"
	StepFire  = "fire"
)

var errInvalidStep = errors.New("plan contains an unknown step")

type Registry struct {
	mu      sync.Mutex
	steps   []string
	results map[string]bool
}

func NewRegistry() *Registry {
	return &Registry{results: make(map[string]bool)}
}

func Valid(step string) bool {
	switch step {
	case StepDry, StepGlaze, StepFeed, StepRoll, StepFire:
		return true
	}
	return false
}

func (r *Registry) SetSteps(steps []string) error {
	for _, step := range steps {
		if !Valid(step) {
			return errInvalidStep
		}
	}
	r.mu.Lock()
	r.steps = append([]string(nil), steps...)
	r.results = make(map[string]bool)
	r.mu.Unlock()
	return nil
}

func (r *Registry) Steps() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.steps...)
}

func (r *Registry) Mark(step string, ok bool) {
	r.mu.Lock()
	r.results[step] = ok
	r.mu.Unlock()
}

func (r *Registry) Results() map[string]bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	copied := make(map[string]bool, len(r.results))
	for step, ok := range r.results {
		copied[step] = ok
	}
	return copied
}
