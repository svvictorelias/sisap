package match

import (
	"sort"
	"testing"
)

func TestMatcher(t *testing.T) {
	tests := []struct {
		name     string
		keywords []string
		cn       string
		sans     []string
		want     []Result
	}{
		{
			name:     "no keywords returns nil",
			keywords: nil,
			cn:       "paypal.com",
			sans:     []string{"www.paypal.com"},
			want:     nil,
		},
		{
			name:     "match in CN only",
			keywords: []string{"paypal"},
			cn:       "pay-paypal-login.com",
			sans:     nil,
			want:     []Result{{Domain: "pay-paypal-login.com", Keyword: "paypal"}},
		},
		{
			name:     "match in SAN only",
			keywords: []string{"google"},
			cn:       "example.com",
			sans:     []string{"google-verify.example.com"},
			want:     []Result{{Domain: "google-verify.example.com", Keyword: "google"}},
		},
		{
			name:     "case insensitive",
			keywords: []string{"Bank"},
			cn:       "SECURE-BANK.example",
			sans:     nil,
			want:     []Result{{Domain: "SECURE-BANK.example", Keyword: "Bank"}},
		},
		{
			name:     "multiple keywords and sans dedup per pair",
			keywords: []string{"paypal", "login"},
			cn:       "paypal-login.example",
			sans:     []string{"paypal-login.example", "signin.example"},
			want: []Result{
				{Domain: "paypal-login.example", Keyword: "paypal"},
				{Domain: "paypal-login.example", Keyword: "login"},
			},
		},
		{
			name:     "empty keyword is ignored",
			keywords: []string{"", "  "},
			cn:       "example.com",
			sans:     nil,
			want:     nil,
		},
		{
			name:     "no match returns nil",
			keywords: []string{"paypal"},
			cn:       "example.com",
			sans:     []string{"foo.example.com"},
			want:     nil,
		},
		{
			name:     "unicode keyword",
			keywords: []string{"münchen"},
			cn:       "Stadt-München.de",
			sans:     nil,
			want:     []Result{{Domain: "Stadt-München.de", Keyword: "münchen"}},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := New(tc.keywords).Match(tc.cn, tc.sans)
			sortResults(got)
			sortResults(tc.want)
			if len(got) != len(tc.want) {
				t.Fatalf("got %d results, want %d: got=%v", len(got), len(tc.want), got)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("result[%d] = %+v, want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func sortResults(r []Result) {
	sort.Slice(r, func(i, j int) bool {
		if r[i].Domain == r[j].Domain {
			return r[i].Keyword < r[j].Keyword
		}
		return r[i].Domain < r[j].Domain
	})
}

func TestMatcher_Empty(t *testing.T) {
	if !New(nil).Empty() {
		t.Error("nil keywords should be empty")
	}
	if !New([]string{"  ", ""}).Empty() {
		t.Error("blank keywords should be empty")
	}
	if New([]string{"x"}).Empty() {
		t.Error("one keyword should not be empty")
	}
}
