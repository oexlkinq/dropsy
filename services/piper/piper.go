package piper

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

type piperStage int

const (
	buffering piperStage = iota
	flushing
	passing
	stopped
)

// maximum buffer size = 1MiB
const MaxBufferSize = 1 << 20

var (
	ErrPipingDone         = errors.New("piping done")
	ErrBufferSizeExceeded = errors.New("maximum buffer size exceeded")
)

type Ticker struct {
	*time.Ticker
	skip chan struct{}
}

type Piper struct {
	stage piperStage

	ticker *Ticker

	buf    *bytes.Buffer
	output io.Writer

	ctx    context.Context
	cancel context.CancelCauseFunc
}

func New(ctx context.Context, throttlingDuration time.Duration) *Piper {
	piperCtx, cancel := context.WithCancelCause(ctx)

	return &Piper{
		stage: buffering,
		ticker: &Ticker{
			Ticker: time.NewTicker(throttlingDuration),
			skip:   make(chan struct{}, 1),
		},
		output: nil,
		buf:    &bytes.Buffer{},
		ctx:    piperCtx,
		cancel: cancel,
	}
}

func (p *Piper) Write(b []byte) (n int, err error) {
	switch p.stage {
	case buffering:
		// Check if adding this data would exceed the maximum buffer size
		if p.buf.Len()+len(b) > MaxBufferSize {
			return 0, ErrBufferSizeExceeded
		}

		n, err = p.buf.Write(b)

		select {
		case <-p.ticker.C:
		case <-p.ticker.skip:
		case <-p.ctx.Done():
		}

		return n, err

	case flushing:
		mustBeWritten := p.buf.Len()

		// записать накопившееся в буфере
		written, err := io.Copy(p.output, p.buf)
		if err != nil {
			return 0, err
		}

		if int(written) != mustBeWritten {
			panic(fmt.Errorf("written %d, buf has %d", written, mustBeWritten))
		}

		// записать новую порцию
		n, err = p.output.Write(b)

		// меняем стадию только если запись успешна
		if err == nil {
			p.stage = passing
		}

		// возврат результата записи при любом из исходов
		return n, err

	case passing:
		return p.output.Write(b)

	default:
		panic("stage doesnt allow writing")
	}
}

// завершить пайпинг. вызывать только после завершения записи в пайпер
func (p *Piper) Done() {
	p.cancel(ErrPipingDone)
}

func (p *Piper) Flush(out io.Writer) error {
	if p.stage != buffering {
		return nil
	}

	p.output = out
	p.stage = flushing

	p.ticker.Stop()
	p.ticker.skip <- struct{}{}

	<-p.ctx.Done()

	if !errors.Is(p.ctx.Err(), ErrPipingDone) {
		return p.ctx.Err()
	}

	return nil
}
