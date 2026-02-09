package ticker

import "time"

type Ticker struct {
	*time.Ticker
}

func New(d time.Duration) *Ticker {
	return &Ticker{time.NewTicker(d)}
}

func (t *Ticker) Chan() <-chan time.Time {
	return t.C
}
