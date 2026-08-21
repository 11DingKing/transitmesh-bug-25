package missionindex

type Coordinator struct{ index *ReferralIndex }

func NewCoordinator() *Coordinator {
	return &Coordinator{index: NewReferralIndex(IndexPolicy{Mode: "lazy", LazyRestore: true})}
}
func (c *Coordinator) RestoreFirst(id, value string) (string, bool) {
	c.index.Add(id, value)
	return c.index.Get(id)
}
