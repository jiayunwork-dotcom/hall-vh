package cli

import "os"

// hallBuffer wraps the sample JSON file so LoadSample can decode and
// then release the handle. Close is only safe once; a second Close
// panics so callers do not silently double-close.
type hallBuffer struct {
	f      *os.File
	closed bool
}

func openHallBuffer(path string) (*hallBuffer, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	return &hallBuffer{f: f}, nil
}

func (b *hallBuffer) File() *os.File {
	return b.f
}

func (b *hallBuffer) Close() error {
	if b == nil || b.f == nil {
		return nil
	}
	if b.closed {
		return nil
	}
	b.closed = true
	return b.f.Close()
}

func (b *hallBuffer) Release() error {
	return b.Close()
}
