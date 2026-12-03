# udpmedia-lossbench

Measures how the encrypted UDP media path (`docs/udp-media.md`) behaves under packet loss, delay, jitter and
reordering. It runs the media router in-process, puts an impairing UDP proxy on one subscriber's downlink, publishes
synthetic video frames with `backend/pkg/udpmedia` and reports, per loss rate:

- frames delivered (of frames sent),
- packets lost on the downlink (sequence gaps, retransmissions included) and NACK items sent,
- packets recovered through NACK (arrived after a NACK asked for them),
- median and 95th percentile frame latency (publisher send to subscriber delivery, same machine).

Everything listens on `127.0.0.1`, so nothing leaves the machine and Windows Firewall does not prompt.

## Run

```sh
cd backend
go run ./cmd/udpmedia-lossbench                      # 0, 2, 5 and 10 % loss, table on stdout
go run ./cmd/udpmedia-lossbench -out /tmp/lossbench  # also results.md and results.csv there
go run ./cmd/udpmedia-lossbench -loss 0,1,3 -delay 40ms -jitter 15ms -reorder 0.05 -frames 600
go run ./cmd/udpmedia-lossbench -quick               # 2 short runs, a smoke check
```

Flags: `-loss`, `-frames`, `-fps`, `-frame-bytes`, `-key-every`, `-delay`, `-jitter`, `-reorder`, `-seed`, `-out`, `-quick`.
The loss pattern is seeded, so a run can be repeated. Results are never written unless `-out` is given and are not
committed to the repository.

`go test ./cmd/udpmedia-lossbench` runs the quick mode as a test so CI keeps the harness working. It checks that the
plumbing works (clean run delivers everything, lossy run drops packets and triggers NACKs), not any performance number.

## What the numbers mean

- The proxy impairs only the router-to-subscriber direction. The uplink and the publisher are clean.
- Frames use one keyframe every `-key-every` frames. After a frame is given up on, video waits for the next keyframe, so
  delivered frames at high loss depend on that interval and on how fast keyframe requests are answered.
- The numbers come from one machine on loopback. They show the protocol's recovery behaviour, not Wi-Fi or mobile
  network behaviour; use the next section for that.

## Real devices (Linux, tc netem)

`netem.sh` wraps `tc qdisc ... netem`. It shapes traffic leaving an interface, so run it on the machine that sends toward
the device you test (the Cove server, or a Linux router or access point in between):

```sh
sudo ./netem.sh start eth0 5               # 5 % loss
sudo UDP_PORT=9090 ./netem.sh start eth0 10 40 15 5   # only the media port: 10 % loss, 40 ms +/- 15, 5 % reordering
./netem.sh show eth0
sudo ./netem.sh stop eth0
```

Then place a call between two devices and open the call statistics (info button in the desktop and Android call
screens) to watch packets lost, NACKs and packets recovered. Remove the impairment with `stop` when done.
