package tests

// File, voice and video bodies are metadata the server reads itself (it links the file to the message, and a peer
// rewrites the file id in its copy). The web and Android clients label some of them "zstd" without compressing
// anything; another client may really compress. Both must be stored readable and reach the other server.

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"

	"cove/backend/internal/crypto"
	"cove/backend/internal/models"
)

// sendCompressedTyped sends a message whose body the client compressed before encryption, exactly like the web
// client's file uploads (compression "zstd"). Returns the message as echoed back to the sender.
func sendCompressedTyped(u *fedUser, channelID, kind, body string) *models.Message {
	t := u.node.t
	t.Helper()
	var buf bytes.Buffer
	w, err := zstd.NewWriter(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	nonce, ciphertext, err := crypto.SealGCM(u.node.key(channelID), buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	// The server stores a file body uncompressed under a fresh nonce, so the echo is not the ciphertext sent: the
	// frame is recognised by its channel and type, among the frames received after the send.
	u.ws.forget()
	u.ws.send("message", map[string]any{"channel_id": channelID, "type": kind, "ciphertext": ciphertext, "nonce": nonce, "compression": "zstd"})
	frame := u.ws.waitFor("message", `"channel_id":"`+channelID+`"`, `"type":"`+kind+`"`)
	var m models.Message
	if err := json.Unmarshal(frame.Payload, &m); err != nil {
		t.Fatal(err)
	}
	return &m
}

func TestFederation_CompressedFileBodyReachesThePeer(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")

	chA := alice.openDM(bob)

	content := "ciphertext bytes of a compressed upload"
	fileID := uploadFile(t, a.web, alice.token, chA.ID, content)
	sent := sendCompressedTyped(alice, chA.ID, "file", `{"file_id":"`+fileID+`","name":"report.txt","size":10}`)

	// The sender's own copy is stored uncompressed, with the same metadata inside and the file linked to the message.
	stored, err := a.st.GetMessage(chA.ID, sent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Compression != "none" {
		t.Fatalf("stored compression of a file message = %q, want none", stored.Compression)
	}
	plain, err := crypto.OpenGCM(a.key(chA.ID), stored.Nonce, stored.Ciphertext)
	if err != nil || !strings.Contains(string(plain), fileID) {
		t.Fatalf("stored body readable: %q (%v)", plain, err)
	}
	linked := a.st.MessageFileID(a.key(chA.ID), stored)
	if linked != fileID {
		t.Fatalf("MessageFileID = %q, want the uploaded %q", linked, fileID)
	}
	if f, err := a.st.GetFile(fileID); err != nil || f.MessageID != sent.ID {
		t.Fatalf("file not linked to the message: %+v (%v)", f, err)
	}

	// The copy arrives on b and points at b's own copy of the file, not at the sender's id. The conversation on b
	// comes into being with this, its first message.
	alice.ws.waitFor("message_delivery", sent.ID, `"delivery":"delivered"`)
	bob.ws.waitFor("message", sent.ID)
	chB := bob.remoteChannel(alice)
	got, err := b.st.GetMessage(chB.ID, sent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Compression != "none" {
		t.Fatalf("compression on b = %q, want none", got.Compression)
	}
	copyID := fileOf(t, b, chB.ID, got)
	if copyID == fileID {
		t.Fatal("the received message still names the sender's file ID")
	}
	code, data := download(t, bob, copyID)
	if code != 200 || string(data) != content {
		t.Fatalf("download of the copy: %d %q", code, data)
	}
	if f, err := b.st.GetFile(copyID); err != nil || f.MessageID != sent.ID {
		t.Fatalf("copied file record: %+v (%v)", f, err)
	}

	// Deleting it takes both copies away, as with an uncompressed upload.
	alice.remove(chA.ID, sent.ID)
	bob.ws.waitFor("message_delete", sent.ID)
	if _, err := b.st.GetFile(copyID); err == nil {
		t.Fatal("the copy survived the delete")
	}
}

// The shape the web and Android clients really send: plain metadata labelled "zstd".
func TestFederation_MislabelledFileBodyReachesThePeer(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	chA := alice.openDM(bob)

	fileID := uploadFile(t, a.web, alice.token, chA.ID, "attachment bytes")
	nonce, ciphertext, err := crypto.SealGCM(a.key(chA.ID), []byte(`{"file_id":"`+fileID+`","name":"report.txt","size":10}`))
	if err != nil {
		t.Fatal(err)
	}
	alice.ws.forget()
	alice.ws.send("message", map[string]any{"channel_id": chA.ID, "type": "file", "ciphertext": ciphertext, "nonce": nonce, "compression": "zstd"})
	frame := alice.ws.waitFor("message", `"channel_id":"`+chA.ID+`"`, `"type":"file"`)
	var sent models.Message
	if err := json.Unmarshal(frame.Payload, &sent); err != nil {
		t.Fatal(err)
	}

	if sent.Compression != "none" || !bytes.Equal(sent.Nonce, nonce) || !bytes.Equal(sent.Ciphertext, ciphertext) {
		t.Fatalf("a plain body must be relabelled and otherwise left alone, got compression %q", sent.Compression)
	}
	if f, err := a.st.GetFile(fileID); err != nil || f.MessageID != sent.ID {
		t.Fatalf("file not linked to the message: %+v (%v)", f, err)
	}
	alice.ws.waitFor("message_delivery", sent.ID, `"delivery":"delivered"`)
	bob.ws.waitFor("message", sent.ID)
}
