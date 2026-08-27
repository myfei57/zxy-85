package temp

import (
	"kilnfiring/internal/event"
	"kilnfiring/internal/kiln"
)

func (c *Controller) RefreshZoneMap(k *kiln.Registry) {
	revision := k.Revision()
	c.mu.Lock()
	unchanged := revision == c.mapRev
	c.mu.Unlock()
	if unchanged {
		return
	}
	zoneMap := make(map[string]string)
	for _, section := range k.Sections() {
		if !section.Active {
			continue
		}
		if _, exists := zoneMap[section.Zone]; !exists {
			zoneMap[section.Zone] = "burner-" + section.ID
		}
	}
	c.mu.Lock()
	c.zoneMap = zoneMap
	c.mapRev = revision
	c.mu.Unlock()
	c.bus.Publish(event.TopicZoneMapChanged, zoneMap)
}

func (c *Controller) ZoneMap() map[string]string {
	c.mu.Lock()
	defer c.mu.Unlock()
	copied := make(map[string]string, len(c.zoneMap))
	for zone, burnerID := range c.zoneMap {
		copied[zone] = burnerID
	}
	return copied
}

func (c *Controller) BurnerForZone(zone string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.zoneMap[zone]
}
