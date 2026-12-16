package validate

import "testing"

func TestToken(t *testing.T) {
	for _, raw := range []string{"pg_01JABC", "rev-1", "a/b", "id.with.dots"} {
		if !Token(raw) {
			t.Errorf("Token(%q) = false, want true", raw)
		}
	}
	for _, raw := range []string{"", " ", " pg", "pg ", "pg 1", "pg_1\n", "pg\u00a01", "pg\x00"} {
		if Token(raw) {
			t.Errorf("Token(%q) = true, want false", raw)
		}
	}
}
