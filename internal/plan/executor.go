package plan

import (
	"fmt"
	"sync"
)

type StepResult struct {
	Step   string
	OK     bool
	Detail string
}

type FiringComponents struct {
	Dryer  DryerRunner
	Glaze  GlazeRunner
	Feed   FeedRunner
	Roller RollerRunner
	Burner BurnerRunner
}

type DryerRunner interface {
	MarkDone()
}

type GlazeRunner interface {
	Start() error
}

type FeedRunner interface {
	Feed(gapMeters float64) error
}

type RollerRunner interface {
	Start() error
}

type BurnerRunner interface {
	AirOpen() error
	Ignite() error
}

type Executor struct {
	mu         sync.Mutex
	registry   *Registry
	components FiringComponents
	history    []StepResult
}

func NewExecutor(registry *Registry, components FiringComponents) *Executor {
	return &Executor{
		registry:   registry,
		components: components,
		history:    make([]StepResult, 0, 16),
	}
}

func (e *Executor) Execute(steps []string) error {
	for _, step := range steps {
		result := e.run(step)
		e.record(result)
		if !result.OK {
			return fmt.Errorf("%s failed: %s", step, result.Detail)
		}
	}
	return nil
}

func (e *Executor) run(step string) StepResult {
	switch step {
	case StepDry:
		e.components.Dryer.MarkDone()
		return StepResult{Step: step, OK: true, Detail: "drying marked complete"}
	case StepGlaze:
		if err := e.components.Glaze.Start(); err != nil {
			return StepResult{Step: step, OK: false, Detail: err.Error()}
		}
		return StepResult{Step: step, OK: true, Detail: "glazing started"}
	case StepFeed:
		if err := e.components.Feed.Feed(0.25); err != nil {
			return StepResult{Step: step, OK: false, Detail: err.Error()}
		}
		return StepResult{Step: step, OK: true, Detail: "ware fed into the kiln"}
	case StepRoll:
		if err := e.components.Roller.Start(); err != nil {
			return StepResult{Step: step, OK: false, Detail: err.Error()}
		}
		return StepResult{Step: step, OK: true, Detail: "roller line started"}
	case StepFire:
		if err := e.components.Burner.AirOpen(); err != nil {
			return StepResult{Step: step, OK: false, Detail: err.Error()}
		}
		if err := e.components.Burner.Ignite(); err != nil {
			return StepResult{Step: step, OK: false, Detail: err.Error()}
		}
		return StepResult{Step: step, OK: true, Detail: "burner ignited"}
	}
	return StepResult{Step: step, OK: false, Detail: "unknown step"}
}

func (e *Executor) record(result StepResult) {
	e.mu.Lock()
	e.history = append(e.history, result)
	e.registry.Mark(result.Step, result.OK)
	e.mu.Unlock()
}

func (e *Executor) History() []StepResult {
	e.mu.Lock()
	defer e.mu.Unlock()
	copied := make([]StepResult, len(e.history))
	copy(copied, e.history)
	return copied
}
