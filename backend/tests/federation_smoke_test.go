package tests

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"cove/backend/internal/api"
	"cove/backend/internal/crypto"
)

// smokeAccount is a person on one of the two running servers.
type smokeAccount struct {
	t           *testing.T
	node        *testNode
	token, name string
	id, domain  string
	ws          *client
}

func newSmokeAccount(t *testing.T, node *testNode, name string) *smokeAccount {
	t.Helper()
	token := registerAndLogin(t, node.srv, name, clusterPassword)
	me := getUser(t, node.srv, token)
	return &smokeAccount{t: t, node: node, token: token, name: name, id: me.ID, domain: me.Domain, ws: node.connect(t, token)}
}

func (a *smokeAccount) get(path string, out any) {
	a.t.Helper()
	resp := mustDo(a.t, newJSONReq(a.t, "GET", a.node.srv.URL+path, a.token, nil))
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		a.t.Fatalf("GET %s: %d %s", path, resp.StatusCode, raw)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		a.t.Fatalf("GET %s: %v", path, err)
	}
}

// key waits for the conversation key the server sends over the socket.
func (a *smokeAccount) key(channelID string) []byte {
	a.t.Helper()
	frame := a.ws.waitFor("channel_key", channelID)
	var payload struct {
		Key []byte `json:"aes_key"`
	}
	if err := json.Unmarshal(frame.Payload, &payload); err != nil || len(payload.Key) != 32 {
		a.t.Fatalf("channel key: %v", err)
	}
	return payload.Key
}

// send seals text and sends it; it returns the message ID once the other server took it.
func (a *smokeAccount) send(channelID string, key []byte, kind, text string) (id, ciphertext string) {
	a.t.Helper()
	nonce, sealed, err := crypto.SealGCM(key, []byte(text))
	if err != nil {
		a.t.Fatal(err)
	}
	ciphertext = base64.StdEncoding.EncodeToString(sealed)
	a.ws.send("message", map[string]any{"channel_id": channelID, "type": kind, "ciphertext": sealed, "nonce": nonce, "compression": "none"})
	frame := a.ws.waitFor("message", ciphertext)
	var m struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(frame.Payload, &m); err != nil {
		a.t.Fatal(err)
	}
	a.ws.waitFor("message_delivery", m.ID, `"delivery":"delivered"`)
	return m.ID, ciphertext
}

// TestSmokeFederation talks to two running servers that allow each other (examples/docker-compose/federation, started
// by its smoke.sh). It is a client only and skips unless both addresses are given in COVE_SMOKE_FED_A and
// COVE_SMOKE_FED_B.
func TestSmokeFederation(t *testing.T) {
	t.Parallel()
	urlA, urlB := os.Getenv("COVE_SMOKE_FED_A"), os.Getenv("COVE_SMOKE_FED_B")
	if urlA == "" || urlB == "" {
		t.Skip("needs two running servers: see examples/docker-compose/federation/smoke.sh")
	}
	suffix := strconv.FormatInt(time.Now().Unix()%1_000_000, 10)
	alice := newSmokeAccount(t, &testNode{srv: &httptest.Server{URL: urlA}}, "smoke_alice_"+suffix)
	bob := newSmokeAccount(t, &testNode{srv: &httptest.Server{URL: urlB}}, "smoke_bob_"+suffix)

	var info struct {
		Domain string `json:"federation_domain"`
	}
	bob.get("/api/server-info", &info)
	if info.Domain == "" {
		t.Fatal("server b does not federate")
	}
	var found api.UserResponse
	alice.get("/api/federation/lookup?address="+bob.name+"@"+info.Domain, &found)

	resp := mustDo(t, newJSONReq(t, "POST", urlA+"/api/channels", alice.token,
		jsonBody(t, map[string]any{"name": "", "members": []string{found.ID}, "is_private": true})))
	var channel api.ChannelResponse
	if err := json.NewDecoder(resp.Body).Decode(&channel); err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("open the conversation: %d %v", resp.StatusCode, err)
	}
	_ = resp.Body.Close()
	keyA := alice.key(channel.ID)

	// a to b, across real TLS between the servers.
	first, ciphertext := alice.send(channel.ID, keyA, "text", "hello from a")
	bob.ws.waitFor("message", first, ciphertext)
	var page struct {
		Items []api.ChannelResponse `json:"items"`
	}
	bob.get("/api/channels", &page)
	var remote string
	for _, ch := range page.Items {
		if ch.FederatedDomain != "" {
			remote = ch.ID
		}
	}
	keyB := bob.key(remote)

	// b to a.
	reply, ciphertext := bob.send(remote, keyB, "text", "hello from b")
	alice.ws.waitFor("message", reply, ciphertext)

	// A file.
	const content = "bytes of a sealed file"
	fileID := uploadFile(t, alice.node.srv, alice.token, channel.ID, content)
	withFile, _ := alice.send(channel.ID, keyA, "file", `{"file_id":"`+fileID+`","name":"smoke.bin","size":1}`)
	frame := bob.ws.waitFor("message", withFile)
	var m struct {
		Ciphertext []byte `json:"ciphertext"`
		Nonce      []byte `json:"nonce"`
	}
	if err := json.Unmarshal(frame.Payload, &m); err != nil {
		t.Fatal(err)
	}
	plain, err := crypto.OpenGCM(keyB, m.Nonce, m.Ciphertext)
	if err != nil {
		t.Fatal(err)
	}
	var body struct {
		FileID string `json:"file_id"`
	}
	if err := json.Unmarshal(plain, &body); err != nil {
		t.Fatal(err)
	}
	resp = mustDo(t, newJSONReq(t, "GET", urlB+"/api/files/"+body.FileID, bob.token, nil))
	got, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(got) != content {
		t.Fatalf("the copied file: %d %q", resp.StatusCode, got)
	}

	// Edit and delete.
	nonce, sealed, err := crypto.SealGCM(keyA, []byte("hello again from a"))
	if err != nil {
		t.Fatal(err)
	}
	alice.ws.send("message_edit", map[string]any{"channel_id": channel.ID, "message_id": first, "ciphertext": sealed, "nonce": nonce})
	bob.ws.waitFor("message_update", first, base64.StdEncoding.EncodeToString(sealed))
	alice.ws.send("message_delete", map[string]any{"channel_id": channel.ID, "message_id": first})
	bob.ws.waitFor("message_delete", first)

	// A shared channel: created with bob in it, posted to from both sides, then left.
	name := "smoke_channel_" + suffix
	resp = mustDo(t, newJSONReq(t, "POST", urlA+"/api/channels", alice.token,
		jsonBody(t, map[string]any{"name": name, "members": []string{found.ID}, "is_private": true})))
	var shared api.ChannelResponse
	if err := json.NewDecoder(resp.Body).Decode(&shared); err != nil || resp.StatusCode != http.StatusCreated || len(shared.FederatedDomains) != 1 {
		t.Fatalf("create the shared channel: %d %v %+v", resp.StatusCode, err, shared)
	}
	_ = resp.Body.Close()
	sharedKey := alice.key(shared.ID)
	var mirrorID string
	eventually(t, "the mirror on b", func() bool {
		bob.get("/api/channels", &page)
		for _, ch := range page.Items {
			if ch.Name == name {
				mirrorID = ch.ID
			}
		}
		return mirrorID != ""
	})
	mirrorKey := bob.key(mirrorID)
	posted, ciphertext := alice.send(shared.ID, sharedKey, "text", "welcome to the channel")
	bob.ws.waitFor("message", posted, ciphertext)
	answer, ciphertext := bob.send(mirrorID, mirrorKey, "text", "glad to be here")
	alice.ws.waitFor("message", answer, ciphertext)

	resp = mustDo(t, newJSONReq(t, "DELETE", urlB+"/api/channels/"+mirrorID, bob.token, nil))
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("leave the mirror: %d", resp.StatusCode)
	}
	eventually(t, "a to forget bob", func() bool {
		var channels struct {
			Items []api.ChannelResponse `json:"items"`
		}
		alice.get("/api/channels", &channels)
		for _, ch := range channels.Items {
			if ch.ID == shared.ID {
				return len(ch.FederatedDomains) == 0 && len(ch.Members) == 1
			}
		}
		return false
	})
}
