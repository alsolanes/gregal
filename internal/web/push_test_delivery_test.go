package web

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"gregal/internal/push"
)

const probePushID = "9aa7ad5254524de7961dec87804a98ff"

func TestPushTestOnlyToRequestingPhone(t *testing.T) {
	rig := sharedTestRig(t)
	server := rig.aleix
	fake := &fakePush{}
	withFakePush(t, fake)
	postJSON(t, server.handlePush, `{"token":"phone-a"}`)
	postJSON(t, server.handlePush, `{"token":"phone-b"}`)
	postJSON(t, rig.carla.handlePush, `{"token":"other-account"}`)
	for _, tc := range []struct {
		token string
		id    string
		want  int
	}{
		{"phone-a", "not a challenge", http.StatusBadRequest},
		{"other-account", probePushID, http.StatusNotFound},
		{"unknown", probePushID, http.StatusNotFound},
		{"phone-b", probePushID, http.StatusOK},
		{"phone-b", probePushID, http.StatusTooManyRequests},
	} {
		payload := fmt.Sprintf(`{"token":%q,"id":%q,"text":"not forwarded"}`, tc.token, tc.id)
		rec := postJSON(t, server.handlePushTest, payload)
		if rec.Code != tc.want || strings.Contains(rec.Body.String(), tc.token) {
			t.Errorf("push test: status %d, want %d, or sensitive response", rec.Code, tc.want)
		}
	}
	if !slices.Equal(fake.to, []string{"phone-b"}) || len(fake.sent) != 1 {
		t.Fatal("sent test to an unexpected device")
	}
	msg := fake.sent[0]
	if len(msg) != 2 || msg["k"] != "push_test" || msg["id"] != probePushID {
		t.Fatal("expected only the test kind and challenge")
	}
}

func TestPushTestDoesNotClaimDeliveryOnFailure(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{
		{push.ErrUnregistered, http.StatusGone},
		{errors.New("upstream private message"), http.StatusBadGateway},
		{nil, http.StatusServiceUnavailable},
	} {
		t.Run(http.StatusText(tc.want), func(t *testing.T) {
			s := sharedTestRig(t).aleix
			var sender *fakePush
			if tc.err != nil {
				sender = &fakePush{fail: map[string]error{"phone": tc.err}}
			}
			withFakePush(t, sender)
			postJSON(t, s.handlePush, `{"token":"phone"}`)
			rec := postJSON(t, s.handlePushTest, fmt.Sprintf(`{"token":"phone","id":%q}`, probePushID))
			if rec.Code != tc.want || strings.Contains(rec.Body.String(), "private") || strings.Contains(rec.Body.String(), "accepted") {
				t.Errorf("response status %d, want %d, or invalid acknowledgement", rec.Code, tc.want)
			}
		})
	}
}
