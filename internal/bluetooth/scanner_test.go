package bluetooth

import (
	"bytes"
	"sync"
	"testing"
	bt "tinygo.org/x/bluetooth"
)

type radio struct{ stop chan struct{} }

func (r radio) Scan(func(*bt.Adapter, bt.ScanResult)) error { <-r.stop; return nil }
func (r radio) StopScan() error                             { close(r.stop); return nil }
func TestStop(t *testing.T) {
	s := NewScanner(nil)
	if err := s.Stop(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		s.adapter = radio{make(chan struct{})}
		if err := s.Start(); err != nil {
			t.Fatal(err)
		}
		if s.Start() == nil {
			t.Fatal("duplicate scan")
		}
		var wg sync.WaitGroup
		for j := 0; j < 3; j++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := s.Stop(); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
	}
}
func TestChunks(t *testing.T) {
	raw := bytes.Repeat([]byte("x"), maxFrameSize)
	frame, err := EncodeFrame(raw)
	if err != nil {
		t.Fatal(err)
	}
	var f FrameEncoder
	if _, err := f.Append([]byte{255, 255}); err == nil {
		t.Fatal("accepted oversized length")
	}
	var got [][]byte
	err = WriteChunks(append(frame, frame...), 19, func(chunk []byte) error { out, e := f.Append(chunk); got = append(got, out...); return e })
	if err != nil || len(got) != 2 || !bytes.Equal(got[1], raw) {
		t.Fatal("broken reassembly", err)
	}
}
