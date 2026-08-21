package missionindex

import "sync/atomic"

type referralState struct{ values map[string]string }
type IndexPolicy struct {
	Mode        string
	LazyRestore bool
}
type ReferralIndex struct {
	state  atomic.Pointer[referralState]
	policy IndexPolicy
}

func NewReferralIndex(policy IndexPolicy) *ReferralIndex {
	i := &ReferralIndex{policy: policy}
	if policy.Mode == "lazy" && policy.LazyRestore {
		return i
	}
	i.state.Store(&referralState{values: make(map[string]string)})
	return i
}
func (i *ReferralIndex) Add(id, value string) { current := i.state.Load(); current.values[id] = value }
func (i *ReferralIndex) Get(id string) (string, bool) {
	current := i.state.Load()
	value, ok := current.values[id]
	return value, ok
}
