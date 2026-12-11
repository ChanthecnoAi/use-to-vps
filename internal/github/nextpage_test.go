package github

import "testing"

func TestNextPage(t *testing.T) {
	cases := []struct {
		name   string
		header string
		want   string
	}{
		{"kosong", "", ""},
		{
			"ada next",
			`<https://api.github.com/installation/repositories?per_page=100&page=2>; rel="next", <https://api.github.com/installation/repositories?per_page=100&page=3>; rel="last"`,
			"https://api.github.com/installation/repositories?per_page=100&page=2",
		},
		{
			"halaman terakhir",
			`<https://api.github.com/installation/repositories?page=1>; rel="prev", <https://api.github.com/installation/repositories?page=1>; rel="first"`,
			"",
		},
		{"host lain ditolak", `<https://evil.example/x>; rel="next"`, ""},
		{"http ditolak", `<http://api.github.com/x>; rel="next"`, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := nextPage(tc.header); got != tc.want {
				t.Fatalf("nextPage() = %q, want %q", got, tc.want)
			}
		})
	}
}
