package workshopPoll

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/skip2/go-qrcode"
)

// ShowPresentation serves the deck and its read-only feed on the presenter laptop.
func ShowPresentation(poll *Poll, online bool, publicURL string) error {
	var qr string
	if !online {
		publicURL = ""
	}
	if publicURL != "" {
		link, err := url.ParseRequestURI(publicURL)
		if err != nil || link.Host == "" || link.User != nil || (link.Scheme != "https" && link.Scheme != "http") {
			return fmt.Errorf("public-url must be a full HTTP or HTTPS URL")
		}
		png, err := qrcode.Encode(publicURL, qrcode.Medium, 512)
		if err != nil {
			return fmt.Errorf("make poll QR: %w", err)
		}
		qr = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, "welcome-to-main-curriculum.html")
	})
	mux.HandleFunc("GET /api/poll", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		data := struct {
			Votes     []string `json:"votes"`
			Online    bool     `json:"online"`
			PublicURL string   `json:"publicURL"`
			QR        string   `json:"qr"`
			Result    string   `json:"result"`
		}{Votes: poll.Snapshot().Votes, Online: online, PublicURL: publicURL, QR: qr, Result: poll.presentationResult()}
		_ = json.NewEncoder(w).Encode(data)
	})

	server := &http.Server{Addr: "127.0.0.1:8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	slog.Info("Presentation", "url", "http://127.0.0.1:8080/?poll=1")
	return server.ListenAndServe()
}

// SetResult sends the output of a workshop example to the local slide.
func (p *Poll) SetResult(value any) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.result = fmt.Sprint(value)
}

// presentationResult reads the latest output for the local slide.
func (p *Poll) presentationResult() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.result
}
