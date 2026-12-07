package common

import (
	"testing"

	"github.com/starudream/miyoushe-task/config"
)

func TestCTokenCookies(t *testing.T) {
	tests := []struct {
		name    string
		account config.Account
		want    map[string]string
	}{
		{
			name: "passport v2",
			account: config.Account{Uid: "12345", Mid: "mid-1", CToken: "v2_cookie"},
			want: map[string]string{
				"account_id": "12345",
				"cookie_token": "v2_cookie",
				"account_id_v2": "12345",
				"account_mid_v2": "mid-1",
				"cookie_token_v2": "v2_cookie",
			},
		},
		{
			name: "legacy",
			account: config.Account{Uid: "12345", CToken: "legacy_cookie"},
			want: map[string]string{
				"account_id": "12345",
				"cookie_token": "legacy_cookie",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := make(map[string]string)
			for _, cookie := range CToken(tt.account) {
				got[cookie.Name] = cookie.Value
			}
			if len(got) != len(tt.want) {
				t.Fatalf("unexpected cookie count: got %d, want %d (%v)", len(got), len(tt.want), got)
			}
			for name, want := range tt.want {
				if got[name] != want {
					t.Errorf("%s: got %q, want %q", name, got[name], want)
				}
			}
		})
	}
}
