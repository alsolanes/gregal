package cli

import (
	"strings"
	"testing"
)

func TestPhoneNetwork(t *testing.T) {
	addresses := []string{"127.0.0.1", "0.0.0.0", "203.0.113.1", "bad", "fc00::1", "10.0.0.2", "192.168.3.8"}
	for _, tc := range []struct{ input, want string }{
		{"", ""}, {"\n", ""}, {"0\n", ""}, {"7\n2\n", "192.168.3.8"}, {"1\r\n", "10.0.0.2"},
	} {
		var out strings.Builder
		host, err := choosePhoneNetwork(strings.NewReader(tc.input), &out, "ca", addresses)
		if host != tc.want || err != nil {
			t.Errorf("%q: host=%q err=%v", tc.input, host, err)
		}
		for _, excluded := range addresses[:5] {
			if strings.Contains(out.String(), excluded) {
				t.Errorf("offered %s", excluded)
			}
		}
	}
	var out strings.Builder
	if host, err := choosePhoneNetwork(strings.NewReader("1\n"), &out, "en", addresses[:5]); err == nil || host != "" {
		t.Fatal("missing private network should fail closed")
	}
}
