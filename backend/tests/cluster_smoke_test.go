package tests

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"cove/backend/internal/models"

	"github.com/pion/webrtc/v4"
)

// TestSmokeCluster talks to a running two-node deployment (examples/docker-compose/cluster, started by its smoke.sh).
// It is a client only: it opens no listening socket and skips unless the deployment's addresses are given:
//
//	COVE_SMOKE_NODE1, COVE_SMOKE_NODE2  the two servers, reached directly
//	COVE_SMOKE_PROXY                    the load balancer in front of them
//	COVE_SMOKE_NODE1_PORTS              node 1's WebRTC UDP port range, e.g. "50000-50049"
func TestSmokeCluster(t *testing.T) {
	t.Parallel()
	node1 := &testNode{srv: &httptest.Server{URL: os.Getenv("COVE_SMOKE_NODE1")}}
	node2 := &testNode{srv: &httptest.Server{URL: os.Getenv("COVE_SMOKE_NODE2")}}
	proxy := &testNode{srv: &httptest.Server{URL: os.Getenv("COVE_SMOKE_PROXY")}}
	if node1.srv.URL == "" || node2.srv.URL == "" || proxy.srv.URL == "" {
		t.Skip("needs a running cluster: see examples/docker-compose/cluster/smoke.sh")
	}
	low, high, ok := strings.Cut(os.Getenv("COVE_SMOKE_NODE1_PORTS"), "-")
	portMin, err1 := strconv.Atoi(low)
	portMax, err2 := strconv.Atoi(high)
	if !ok || err1 != nil || err2 != nil {
		t.Fatal("COVE_SMOKE_NODE1_PORTS must look like 50000-50049")
	}

	suffix := strconv.FormatInt(time.Now().Unix()%1_000_000, 10)
	// Both accounts sign in on node 1; bob then uses his session on node 2.
	alice := registerAndLogin(t, node1.srv, "smoke_alice_"+suffix, clusterPassword)
	bob := registerAndLogin(t, node1.srv, "smoke_bob_"+suffix, clusterPassword)
	aliceID, bobID := getUser(t, node1.srv, alice).ID, getUser(t, node2.srv, bob).ID
	channel := createGroupChannel(t, node1.srv, alice, "smoke-"+suffix, bobID)

	aliceWS, bobWS := node1.connect(t, alice), node2.connect(t, bob)
	aliceWS.waitFor("presence", bobID, "online")
	aliceWS.send("message", map[string]any{"channel_id": channel, "ciphertext": []byte("from node one"), "nonce": []byte("123456789012")})
	bobWS.waitFor("message", base64.StdEncoding.EncodeToString([]byte("from node one")))
	bobWS.send("message", map[string]any{"channel_id": channel, "ciphertext": []byte("from node two"), "nonce": []byte("123456789012")})
	aliceWS.waitFor("message", base64.StdEncoding.EncodeToString([]byte("from node two")))

	// The load balancer passes the API and WebSocket upgrades through to either node.
	if got := status(t, proxy, http.MethodGet, "/api/me", alice, nil); got != http.StatusOK {
		t.Fatalf("API through the proxy: %d", got)
	}
	proxied := proxy.connect(t, alice)
	_ = proxied.conn.CloseNow()

	// Alice's join places the call on node 1. Bob joins through node 2 and must be answered with node 1's media address.
	join := map[string]any{"channel_id": channel}
	aliceWS.send("call_join", join)
	aliceWS.waitFor("call_joined", channel)
	bobWS.send("call_join", join)
	bobWS.waitFor("call_joined", channel, aliceID)

	// An offer that is never applied locally: no ICE gathering, so this test opens no UDP socket.
	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pc.Close() })
	if _, err := pc.AddTransceiverFromKind(webrtc.RTPCodecTypeAudio); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	offer, err := pc.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}
	wsSend(t, ctx, bobWS.conn, "call_publish_offer", map[string]any{"channel_id": channel, "sdp": offer})
	bobWS.waitFor("call_publish_answer", channel)

	var port int
	candidate := bobWS.waitFor("call_ice_candidate", `"publish"`, "typ host")
	port = candidatePort(t, candidate)
	if port < portMin || port > portMax {
		t.Fatalf("bob (on node 2) was sent media port %d, outside node 1's range %d-%d", port, portMin, portMax)
	}
	bobWS.send("call_leave", join)
	aliceWS.waitFor("call_participant_left", bobID)
	aliceWS.send("call_leave", join)

	// Signing out on one node ends the socket on the other.
	if got := status(t, node1, http.MethodPost, "/api/logout", bob, nil); got >= 300 {
		t.Fatalf("logout: %d", got)
	}
	eventually(t, "bob's socket on node 2 to close", bobWS.closed.Load)
}

// candidatePort reads the port of an ICE candidate frame ("candidate:<f> <c> udp <prio> <addr> <port> typ host").
func candidatePort(t *testing.T, m models.WSMessage) int {
	t.Helper()
	var p struct {
		Candidate webrtc.ICECandidateInit `json:"candidate"`
	}
	if err := json.Unmarshal(m.Payload, &p); err != nil {
		t.Fatal(err)
	}
	fields := strings.Fields(p.Candidate.Candidate)
	if len(fields) < 6 {
		t.Fatalf("unexpected candidate %q", p.Candidate.Candidate)
	}
	port, err := strconv.Atoi(fields[5])
	if err != nil {
		t.Fatalf("unexpected candidate %q", p.Candidate.Candidate)
	}
	return port
}
