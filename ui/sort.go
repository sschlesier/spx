package ui

import (
	"slices"
	"time"

	"spx/store"
)

// sortOrder is how the list is ordered: the default, or by date, newest first.
type sortOrder uint8

const (
	orderDefault sortOrder = iota
	orderModified
	orderCreated
)

// next is the order `o` switches to.
func (o sortOrder) next() sortOrder { return (o + 1) % 3 }

// label is the name shown while the order is not the default.
func (o sortOrder) label() string {
	switch o {
	case orderModified:
		return "sort: modified"
	case orderCreated:
		return "sort: created"
	}
	return ""
}

// date is the date the order sorts by; zero when it is unknown.
func (o sortOrder) date(s store.Spec) time.Time {
	if o == orderCreated {
		return s.Created
	}
	return s.Modified
}

// sortByDate keeps rows grouped by status, as in the default order, and puts the later date first
// within each group. Ties and undated specs keep their order in rows, undated after dated.
func (m Model) sortByDate(rows []store.Spec) []store.Spec {
	out := slices.Clone(rows)
	slices.SortStableFunc(out, func(a, b store.Spec) int {
		if ra, rb := statusRank(a.Status), statusRank(b.Status); ra != rb {
			return ra - rb
		}
		da, db := m.order.date(a), m.order.date(b)
		switch {
		case da.IsZero() && db.IsZero():
			return 0
		case da.IsZero():
			return 1
		case db.IsZero():
			return -1
		}
		return db.Compare(da)
	})
	return out
}

func statusRank(status string) int {
	if i := slices.Index(store.Statuses, status); i >= 0 {
		return i
	}
	return len(store.Statuses)
}

// cycleOrder switches to the next order, keeping the selected spec selected.
func (m *Model) cycleOrder() {
	m.order = m.order.next()
	m.show(m.visible(), m.cursor)
}
