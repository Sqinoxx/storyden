package gdrive

import (
	"context"
	"io"
)

const maxStalledAttempts = 3

type opener func(offset int64) (io.ReadCloser, error)

type resumingReader struct {
	ctx     context.Context
	open    opener
	body    io.ReadCloser
	offset  int64
	stalled int
}

func newResumingReader(ctx context.Context, open opener) (*resumingReader, error) {
	body, err := open(0)
	if err != nil {
		return nil, err
	}

	return &resumingReader{ctx: ctx, open: open, body: body}, nil
}

func (r *resumingReader) Read(p []byte) (int, error) {
	n, err := r.body.Read(p)
	r.offset += int64(n)

	if n > 0 {
		r.stalled = 0
	}

	if err == nil || err == io.EOF || r.ctx.Err() != nil {
		return n, err
	}

	for r.stalled < maxStalledAttempts {
		r.stalled++

		body, openErr := r.open(r.offset)
		if openErr != nil {
			continue
		}

		r.body.Close()
		r.body = body

		return n, nil
	}

	return n, err
}

func (r *resumingReader) Close() error {
	return r.body.Close()
}

func readAllRetrying(ctx context.Context, open func() (io.ReadCloser, error)) ([]byte, error) {
	var err error

	for attempt := 0; attempt < maxStalledAttempts && ctx.Err() == nil; attempt++ {
		var body io.ReadCloser

		body, err = open()
		if err != nil {
			return nil, err
		}

		var data []byte

		data, err = io.ReadAll(body)
		body.Close()

		if err == nil {
			return data, nil
		}
	}

	if err == nil {
		err = ctx.Err()
	}

	return nil, err
}
