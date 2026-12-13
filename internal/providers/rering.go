package providers

import "time"

// ReRingAfter is how long an announced ID may stay unreceived before it is announced
// once more (AMQ re_ring_after, default three minutes). Tests shorten it.
var ReRingAfter = 3 * time.Minute

// ReRing remembers when each pending ID was first announced on this connection and
// whether it was announced again, so an ID rings at most twice per connection.
type ReRing struct {
	first map[string]time.Time
	again map[string]bool
}

// Announced records ids as announced at now (the first time only).
func (r *ReRing) Announced(ids []string, now time.Time) {
	if r.first == nil {
		r.first, r.again = map[string]time.Time{}, map[string]bool{}
	}
	for _, id := range ids {
		if _, ok := r.first[id]; !ok {
			r.first[id] = now
		}
	}
}

// Due returns the pending IDs announced at least ReRingAfter ago and not yet announced
// again, and marks them as announced again. IDs no longer pending are forgotten.
func (r *ReRing) Due(pending []string, now time.Time) []string {
	if r.first == nil || ReRingAfter <= 0 {
		return nil
	}
	still := map[string]bool{}
	for _, id := range pending {
		still[id] = true
	}
	for id := range r.first {
		if !still[id] {
			delete(r.first, id)
			delete(r.again, id)
		}
	}
	var due []string
	for _, id := range pending {
		if at, ok := r.first[id]; ok && !r.again[id] && now.Sub(at) >= ReRingAfter {
			r.again[id] = true
			due = append(due, id)
		}
	}
	return due
}
