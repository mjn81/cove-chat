// Command gifmock serves a local fake of the GIPHY API with generated sample GIFs, for developing the GIF picker
// without a provider key. Point the server at it with [gifs] dev_base_url = "http://127.0.0.1:PORT" and
// dev_allow_loopback = true. It binds to 127.0.0.1 only.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"cove/backend/internal/gifs/gifstest"
)

func main() {
	port := flag.Int("port", 4690, "port to listen on (127.0.0.1)")
	key := flag.String("key", "", "required api_key (empty accepts any)")
	flag.Parse()
	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	log.Printf("gifmock listening on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, &gifstest.Mock{APIKey: *key}))
}
