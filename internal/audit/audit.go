package audit

import (
	"time"

	"github.com/google/uuid"

	"kilnfiring/internal/store"
)

type Entry struct {
	ID     string
	At     time.Time
	Action string
	Target string
	Detail string
}

type Controller struct {
	store *store.Store
}

func NewController(st *store.Store) *Controller {
	return &Controller{store: st}
}

func (c *Controller) Record(action, target, detail string) (string, error) {
	id := uuid.NewString()
	entry := Entry{ID: id, At: time.Now(), Action: action, Target: target, Detail: detail}
	if err := c.store.Write("audit/"+id, entry); err != nil {
		return "", err
	}
	return id, nil
}

func (c *Controller) List() ([]Entry, error) {
	names, err := c.store.List("audit")
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(names))
	for _, name := range names {
		var entry Entry
		if err := c.store.Read("audit/"+name, &entry); err != nil {
			continue
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func (c *Controller) Count() (int, error) {
	names, err := c.store.List("audit")
	if err != nil {
		return 0, err
	}
	return len(names), nil
}

func (c *Controller) Recent(n int) ([]Entry, error) {
	entries, err := c.List()
	if err != nil {
		return nil, err
	}
	if len(entries) > n {
		entries = entries[len(entries)-n:]
	}
	return entries, nil
}

func (c *Controller) Compact(keep int) (int, error) {
	return c.store.Compact("audit", keep)
}
