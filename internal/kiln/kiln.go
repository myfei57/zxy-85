package kiln

import (
	"fmt"
	"sort"
	"sync"
)

type Section struct {
	ID     string
	Zone   string
	Length float64
	Active bool
}

type Registry struct {
	mu       sync.Mutex
	sections map[string]Section
	order    []string
	rev      int
	gap      EntryGap
}

func NewRegistry() *Registry {
	return &Registry{sections: make(map[string]Section)}
}

func (r *Registry) Upsert(section Section) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.sections[section.ID]; !exists {
		r.order = append(r.order, section.ID)
	}
	r.sections[section.ID] = section
	r.rev++
}

func (r *Registry) Extend(sectionID string, zone string, length float64) (Section, error) {
	if sectionID == "" || zone == "" {
		return Section{}, fmt.Errorf("section id and zone are required")
	}
	if length <= 0 {
		return Section{}, fmt.Errorf("section length must be positive")
	}
	section := Section{ID: sectionID, Zone: zone, Length: length, Active: true}
	r.Upsert(section)
	return section, nil
}

func (r *Registry) Sections() []Section {
	r.mu.Lock()
	defer r.mu.Unlock()
	sections := make([]Section, 0, len(r.order))
	for _, id := range r.order {
		sections = append(sections, r.sections[id])
	}
	return sections
}

func (r *Registry) Section(sectionID string) (Section, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	section, ok := r.sections[sectionID]
	return section, ok
}

func (r *Registry) ZoneSections(zone string) []Section {
	r.mu.Lock()
	defer r.mu.Unlock()
	sections := make([]Section, 0)
	for _, id := range r.order {
		section := r.sections[id]
		if section.Zone == zone && section.Active {
			sections = append(sections, section)
		}
	}
	return sections
}

func (r *Registry) Revision() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rev
}

func (r *Registry) ZoneForSection(sectionID string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	section, ok := r.sections[sectionID]
	return section.Zone, ok
}

func (r *Registry) PositionOf(sectionID string) (int, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for index, id := range r.order {
		if id == sectionID {
			return index, true
		}
	}
	return 0, false
}

func (r *Registry) SortedZones() []string {
	zones := make(map[string]bool)
	r.mu.Lock()
	for _, id := range r.order {
		zones[r.sections[id].Zone] = true
	}
	r.mu.Unlock()
	names := make([]string, 0, len(zones))
	for zone := range zones {
		names = append(names, zone)
	}
	sort.Strings(names)
	return names
}
