package tests

import (
	"net/http"
	"sort"
	"testing"
	"time"

	"cove/backend/internal/crypto"
)

// An unknown username must cost as much as a wrong password (a dummy Argon2id verify), otherwise response time
// tells an attacker which usernames exist.
//
// The guarantee is asserted structurally: both paths must run exactly one Argon2id verification. Wall-clock time is
// only a loose sanity check (a loaded CI runner makes any tight ratio flaky). The test is deliberately NOT parallel:
// the verification counter is process-wide, and a parallel test logging in at the same moment would skew it; Go runs
// non-parallel tests before it releases the parallel ones.
func TestLogin_UnknownUserCostsAsMuchAsWrongPassword(t *testing.T) {
	srv := testServer(t)
	registerAndLogin(t, srv, "timing_user", testPassword)

	login := func(user string) time.Duration {
		start := time.Now()
		resp := mustDo(t, newJSONReq(t, http.MethodPost, srv.URL+"/api/login", "", jsonBody(t, map[string]string{"username": user, "password": "wrong-password"})))
		resp.Body.Close()
		d := time.Since(start)
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("login %s = %d, want 401", user, resp.StatusCode)
		}
		return d
	}
	verifies := func(user string) int64 {
		before := crypto.PasswordVerifyCount()
		login(user)
		return crypto.PasswordVerifyCount() - before
	}

	login("no_such_user_zz") // the throwaway hash is built on first use; keep that one-off out of the comparison
	if k, u := verifies("timing_user"), verifies("no_such_user_zz"); k != 1 || u != 1 {
		t.Fatalf("Argon2id verifications per failed login: wrong password = %d, unknown user = %d, want 1 each: "+
			"usernames could be enumerated by timing", k, u)
	}

	// Loose timing sanity check: medians over several samples, with a wide margin.
	median := func(user string) time.Duration {
		var ds []time.Duration
		for i := 0; i < 7; i++ {
			ds = append(ds, login(user))
		}
		sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
		return ds[len(ds)/2]
	}
	known, unknown := median("timing_user"), median("no_such_user_zz")
	if unknown < known/5 {
		t.Fatalf("unknown user answered in %v vs %v for a wrong password: usernames can be enumerated by timing", unknown, known)
	}
}
