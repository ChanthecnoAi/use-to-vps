package deploy

import (
	"bytes"
	"strings"
	"testing"
)

func TestRedactorHidesSecretSplitAcrossWrites(t *testing.T) {
	var out bytes.Buffer
	r := newRedactor(&out, "ghs_SECRET123")

	r.Write([]byte("clone dengan ghs_SEC"))
	r.Write([]byte("RET123 selesai\nbaris kedua ghs_SECRET123"))
	r.Flush()

	if strings.Contains(out.String(), "SECRET123") {
		t.Fatalf("rahasia bocor: %q", out.String())
	}
	if !strings.Contains(out.String(), "***") {
		t.Fatalf("seharusnya disamarkan: %q", out.String())
	}
}

func TestRequestValidation(t *testing.T) {
	ok := Request{
		ProjectID: "abcdef12", DeployID: "12345678", Repository: "owner/repo",
		Branch: "main", Token: "t", ContainerPort: 3000, HostPort: 20000,
	}
	if err := ok.validate(); err != nil {
		t.Fatal(err)
	}

	cases := map[string]func(*Request){
		"repo injeksi":     func(r *Request) { r.Repository = "a/b;rm -rf /" },
		"repo traversal":   func(r *Request) { r.Repository = "../etc" },
		"branch opsi git":  func(r *Request) { r.Branch = "--upload-pack=x" },
		"branch dotdot":    func(r *Request) { r.Branch = "a..b" },
		"project id":       func(r *Request) { r.ProjectID = "../../x" },
		"port 0":           func(r *Request) { r.ContainerPort = 0 },
		"host port rendah": func(r *Request) { r.HostPort = 80 },
	}

	for name, mutate := range cases {
		r := ok
		mutate(&r)
		if r.validate() == nil {
			t.Errorf("%s seharusnya ditolak", name)
		}
	}
}
