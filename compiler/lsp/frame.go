package lsp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
)

// maxBody is the largest message that is read. A larger one is passed over.
const maxBody = 64 << 20

// length is the header that says how many bytes the body has. Other headers
// are ignored.
var length = []byte("content-length:")

// incoming is a message from the client, or why it could not be read.
type incoming struct {
	message
	err *responseError
}

// receive reads messages from in and sends them to out until in ends or ctx
// does, and then closes out.
func receive(ctx context.Context, in io.Reader, out chan<- incoming) {
	defer close(out)
	r := &frames{r: bufio.NewReader(in)}
	for {
		body, err := r.next()
		var bad *responseError
		if err != nil && !errors.As(err, &bad) {
			return
		}
		m := incoming{err: bad}
		if bad == nil {
			m = decode(body)
		}
		select {
		case out <- m:
		case <-ctx.Done():
			return
		}
	}
}

// frames reads messages one after the other.
type frames struct {
	r    *bufio.Reader
	skip int64 // the bytes of a message that is too large, still to pass over
}

// next returns the body of the next message. After an error of type
// *responseError the next call goes on with what follows. Text that is no
// header is passed over, so one broken message does not spoil the ones after.
func (f *frames) next() ([]byte, error) {
	if f.skip > 0 {
		n := f.skip
		f.skip = 0
		if _, err := io.CopyN(io.Discard, f.r, n); err != nil {
			return nil, err
		}
	}
	size, garbage := -1, false
	for {
		line, err := f.r.ReadSlice('\n')
		if err != nil && !errors.Is(err, bufio.ErrBufferFull) {
			return nil, err
		}
		if at := bytes.Index(bytes.ToLower(line), length); at >= 0 {
			n, err := strconv.Atoi(string(bytes.TrimSpace(line[at+len(length):])))
			if err != nil || n < 0 {
				return nil, &responseError{Code: parseError, Message: "the Content-Length is not a number"}
			}
			size = n
			continue
		}
		blank := len(bytes.TrimSpace(line)) == 0
		switch {
		case blank && size > maxBody:
			// Say so at once, as the client may wait for an answer first.
			f.skip = int64(size)
			return nil, &responseError{Code: invalidRequest, Message: fmt.Sprintf("a message of %d bytes is too large", size)}
		case blank && size >= 0:
			return readBody(f.r, size)
		case blank && garbage:
			return nil, &responseError{Code: parseError, Message: "a message has no Content-Length"}
		case !blank:
			garbage = true
		}
	}
}

// readBody returns the next size bytes.
func readBody(r *bufio.Reader, size int) ([]byte, error) {
	// The size is only what the client says, so memory is taken as it comes.
	var body bytes.Buffer
	if _, err := io.CopyN(&body, r, int64(size)); err != nil {
		return nil, err
	}
	return body.Bytes(), nil
}

// decode reads the body of one message.
func decode(body []byte) incoming {
	if !json.Valid(body) {
		return incoming{err: &responseError{Code: parseError, Message: "the message is not valid JSON"}}
	}
	var m message
	if err := json.Unmarshal(body, &m); err != nil {
		return incoming{err: &responseError{Code: invalidRequest, Message: "the message is not a request: " + err.Error()}}
	}
	if len(m.ID) > 0 && m.ID[0] != '"' && m.ID[0] != '-' && (m.ID[0] < '0' || m.ID[0] > '9') {
		return incoming{err: &responseError{Code: invalidRequest, Message: "the id is neither a number nor a string"}}
	}
	if m.Method == "" && len(m.ID) == 0 {
		return incoming{err: &responseError{Code: invalidRequest, Message: "the message has no method"}}
	}
	return incoming{message: m}
}
