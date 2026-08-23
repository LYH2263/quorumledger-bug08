package metrics

import "sync/atomic"

type Counters struct {
    ok   atomic.Int64
    fail atomic.Int64
    drop atomic.Int64
}

func (c *Counters) OKCount() int64    { return c.ok.Load() }
func (c *Counters) FailCount() int64 { return c.fail.Load() }
func (c *Counters) DropCount() int64 { return c.drop.Load() }

func (c *Counters) OK()    { c.ok.Add(1) }
func (c *Counters) Fail()  { c.fail.Add(1) }
func (c *Counters) Drop()  { c.drop.Add(1) }
