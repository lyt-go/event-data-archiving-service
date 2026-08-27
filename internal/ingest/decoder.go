package ingest

import (
	"bytes"
	"unsafe"
)

type Decoder struct {
	scratch []byte
}

func (d *Decoder) Decode(raw string) []string {
	d.scratch = append(d.scratch[:0], raw...)
	parts := bytes.Split(d.scratch, []byte(","))
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = bytes.TrimSpace(part)
		if len(part) != 0 {
			out = append(out, unsafe.String(unsafe.SliceData(part), len(part)))
		}
	}
	return out
}
