package federation

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// While federation is off the federation routes say so, with a reason a peer can act on; everything else is untouched.
func TestWrap_FederationOffAnswersFederationDisabled(t *testing.T) {
	s := &Service{}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	h := s.Wrap(next)

	for _, path := range []string{"/fed/v1/events", "/fed/v1/users/aya", "/fed/v1/files/x", wellKnownPath} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s: status %d", path, rec.Code)
		}
		var body struct {
			Error string `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Error != "federation_disabled" {
			t.Fatalf("%s: body %q (%v)", path, rec.Body.String(), err)
		}
		if !permanentAnswer(rec.Code, peerReason(rec.Body)) {
			t.Fatalf("%s: the answer is not read as final", path)
		}
	}

	// Any other 404 is the router's own, and no 404 without the reason is final.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/nothing", nil))
	if rec.Code != http.StatusNotFound || rec.Body.String() != "404 page not found\n" {
		t.Fatalf("unrelated 404 changed: %d %q", rec.Code, rec.Body.String())
	}
	if permanentAnswer(http.StatusNotFound, "") || permanentAnswer(http.StatusNotFound, "not_found") {
		t.Fatal("a bare 404 must stay retryable")
	}
	if !permanentAnswer(http.StatusNotFound, "federation_disabled") || !permanentAnswer(http.StatusForbidden, "not_allowed") {
		t.Fatal("final answers not recognised")
	}
}
