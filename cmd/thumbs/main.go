// Command thumbs downloads the smallest srcset variant (330px) of every model photo
// into a local, gitignored cache for the one-off embedding batch (ADR-012). The cache
// is a build input on the owner's machine only; nothing in it is published (ADR-020).
//
// Models whose only variant is the original file are skipped: original downloads
// from upload.wikimedia.org are rate-limited hard. Existing files are kept, so an
// interrupted run resumes where it stopped. Requests are sequential (ADR-010).
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/7nolikov/fleet-flow/internal/snapshot"
	"github.com/7nolikov/fleet-flow/internal/wikimedia"
)

func main() {
	in := flag.String("models", "data/models.json", "snapshot")
	dir := flag.String("dir", ".cache/thumbs", "output directory")
	pause := flag.Duration("pause", 50*time.Millisecond, "pause between requests")
	ua := flag.String("user-agent", "", "User-Agent (default: wikimedia.DefaultUA, see ADR-010)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	models, err := snapshot.ReadModels(*in)
	check(err)
	check(os.MkdirAll(*dir, 0o755))
	c := wikimedia.New(*ua)
	c.Pause = *pause
	start := time.Now()
	var got, have, skipped, failed int
	for i, m := range models {
		if ctx.Err() != nil {
			log.Printf("interrupted; rerun to resume")
			os.Exit(130)
		}
		path := filepath.Join(*dir, m.ID+".img")
		if _, err := os.Stat(path); err == nil {
			have++
			continue
		}
		if len(m.Image.Sources) == 0 {
			skipped++
			continue
		}
		u := m.Image.Sources[0].URL
		if strings.HasPrefix(u, "https://upload.wikimedia.org/") && !strings.Contains(u, "/thumb/") {
			skipped++ // original file; see package comment
			continue
		}
		resp, err := c.Fetch(ctx, http.MethodGet, u, "image/*")
		if err != nil || resp.Status != http.StatusOK {
			failed++
			log.Printf("%s: %v %v", m.ID, err, statusOf(resp))
			continue
		}
		check(os.WriteFile(path+".tmp", resp.Body, 0o644))
		check(os.Rename(path+".tmp", path))
		got++
		if (i+1)%500 == 0 {
			log.Printf("%d/%d models, %d requests, %s", i+1, len(models), c.Requests, time.Since(start).Round(time.Second))
		}
	}
	log.Printf("downloaded %d, already present %d, skipped %d (original only), failed %d; %d requests; %s",
		got, have, skipped, failed, c.Requests, time.Since(start).Round(time.Second))
	if failed > 0 {
		os.Exit(1)
	}
}

func statusOf(r *wikimedia.Response) any {
	if r == nil {
		return nil
	}
	return r.Status
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "thumbs:", err)
		os.Exit(1)
	}
}
