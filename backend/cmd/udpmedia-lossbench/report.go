package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

var header = []string{"loss_pct", "frames_sent", "frames_delivered", "delivered_pct", "lost_packets", "nack_items", "recovered_packets", "median_ms", "p95_ms", "proxy_dropped"}

func row(r Result) []string {
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }
	u := func(v uint64) string { return strconv.FormatUint(v, 10) }
	return []string{f(r.LossPct), strconv.Itoa(r.FramesSent), strconv.Itoa(r.FramesDelivered), f(r.DeliveredPct), u(r.LostPackets), u(r.NackItems), u(r.Recovered), f(r.MedianMs), f(r.P95Ms), u(r.ProxyDropped)}
}

// WriteCSV writes one line per result.
func WriteCSV(w io.Writer, results []Result) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, r := range results {
		if err := cw.Write(row(r)); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// WriteMarkdown writes the results as a table under a short description of how they were produced.
func WriteMarkdown(w io.Writer, sc Scenario, results []Result) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# UDP media loss sweep\n\n")
	fmt.Fprintf(&b, "Publisher to in-process router to impaired downlink to subscriber, all on 127.0.0.1.\n")
	fmt.Fprintf(&b, "%d frames of %d bytes at %d fps, keyframe every %d, delay %s, jitter %s, reorder %.0f%%, seed %d.\n\n",
		sc.Frames, sc.FrameBytes, sc.FPS, sc.KeyEvery, sc.Imp.Delay, sc.Imp.Jitter, sc.Imp.Reorder*100, sc.Seed)
	b.WriteString("| " + strings.Join(header, " | ") + " |\n")
	b.WriteString("|" + strings.Repeat(" --- |", len(header)) + "\n")
	for _, r := range results {
		b.WriteString("| " + strings.Join(row(r), " | ") + " |\n")
	}
	b.WriteString("\nLost packets are sequence gaps on the downlink (a retransmission has a new sequence number, so each dropped retransmission also counts). Recovered packets arrived after a NACK asked for them. Latency is send to delivery on one machine.\n")
	_, err := io.WriteString(w, b.String())
	return err
}
