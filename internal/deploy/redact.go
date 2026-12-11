package deploy

import (
	"bytes"
	"io"
	"sync"
)

// redactor menyamarkan rahasia pada log. Output ditahan per baris supaya
// rahasia yang terpotong di batas buffer tetap tertangkap.
type redactor struct {
	mu      sync.Mutex
	out     io.Writer
	secrets [][]byte
	pending []byte
}

func newRedactor(out io.Writer, secrets ...string) *redactor {
	r := &redactor{out: out}

	for _, secret := range secrets {
		if secret != "" {
			r.secrets = append(r.secrets, []byte(secret))
		}
	}

	return r
}

func (r *redactor) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.pending = append(r.pending, p...)

	for {
		index := bytes.IndexByte(r.pending, '\n')
		if index < 0 {
			break
		}

		line := r.pending[:index+1]
		if _, err := r.out.Write(r.redact(line)); err != nil {
			return len(p), err
		}
		r.pending = r.pending[index+1:]
	}

	// Baris yang sangat panjang tanpa newline ditulis paksa agar memori terbatas.
	if len(r.pending) > 64*1024 {
		if _, err := r.out.Write(r.redact(r.pending)); err != nil {
			return len(p), err
		}
		r.pending = nil
	}

	return len(p), nil
}

// Flush menulis sisa baris terakhir yang belum diakhiri newline.
func (r *redactor) Flush() {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.pending) > 0 {
		_, _ = r.out.Write(r.redact(r.pending))
		r.pending = nil
	}
}

func (r *redactor) redact(line []byte) []byte {
	result := line

	for _, secret := range r.secrets {
		result = bytes.ReplaceAll(result, secret, []byte("***"))
	}

	return result
}
