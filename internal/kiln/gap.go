package kiln

import (
	"fmt"
)

type EntryGap struct {
	SectionA string
	SectionB string
	Meters   float64
}

func (r *Registry) SetEntryGap(sectionA, sectionB string, meters float64) error {
	if sectionA == "" || sectionB == "" {
		return fmt.Errorf("gap needs two section names")
	}
	if meters <= 0 {
		return fmt.Errorf("gap distance must be positive")
	}
	r.mu.Lock()
	r.gap = EntryGap{SectionA: sectionA, SectionB: sectionB, Meters: meters}
	r.mu.Unlock()
	return nil
}

func (r *Registry) EntryGap() EntryGap {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.gap
}
