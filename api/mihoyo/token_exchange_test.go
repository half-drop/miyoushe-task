package mihoyo

import (
	"encoding/json"
	"testing"
)

func TestPassportExchangeBody(t *testing.T) {
	body, err := buildPassportExchangeBody("v2_test", "12345", passportCookieTokenType)
	if err != nil {
		t.Fatalf("build exchange body: %v", err)
	}
	want := `{"dst_token_type":4,"src_token":{"token":"v2_test","token_type":1},"mid":"12345"}`
	if string(body) != want {
		t.Fatalf("unexpected exchange body:\n got: %s\nwant: %s", body, want)
	}
}

func TestPassportDS(t *testing.T) {
	body := []byte(`{"dst_token_type":4,"src_token":{"token":"v2_test","token_type":1},"mid":"12345"}`)
	got := passportDS(body, 1700000000, "abc123")
	want := "1700000000,abc123,8e2ff53160f53098857a2a1aefd39372"
	if got != want {
		t.Fatalf("unexpected passport DS:\n got: %s\nwant: %s", got, want)
	}
}

func TestUserInfoUnmarshalNumericIdentifiers(t *testing.T) {
	var user UserInfo
	if err := json.Unmarshal([]byte(`{"aid":12345,"mid":67890}`), &user); err != nil {
		t.Fatalf("unmarshal numeric user identifiers: %v", err)
	}
	if user.Aid != "12345" || user.Mid != "67890" {
		t.Fatalf("unexpected user info: %+v", user)
	}
}
