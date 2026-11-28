package workshopPoll

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"
)

//go:embed vote.html
var votePage []byte

// StartCollection opens the port that the public tunnel can reach.
func StartCollection(poll *Poll) (*http.Server, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:8081")
	if err != nil {
		return nil, fmt.Errorf("open vote server: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", serveVotePage)
	mux.HandleFunc("POST /vote", poll.collectVote)
	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	slog.Info("Vote form", "url", "http://127.0.0.1:8081/")
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Vote server stopped", "err", err)
		}
	}()
	return server, nil
}

// serveVotePage sends the two-step form.
func serveVotePage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(votePage)
}

// collectVote checks a complete answer and saves it before it replies.
func (p *Poll) collectVote(w http.ResponseWriter, r *http.Request) {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		http.Error(w, "Η φόρμα δέχεται απαντήσεις JSON.", http.StatusUnsupportedMediaType)
		return
	}

	var answer struct {
		Vote     string `json:"vote"`
		Name     string `json:"name"`
		Location *int   `json:"location"`
	}

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&answer); err != nil {
		http.Error(w, "Μη έγκυρη απάντηση.", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(answer.Name)
	if !validVote(answer.Vote) || name == "" || len(name) > 160 ||
		answer.Location == nil || *answer.Location < 0 || *answer.Location > 3 {
		http.Error(w, "Έλεγξε την επιλογή, το username και τη θέση σου.", http.StatusBadRequest)
		return
	}

	if err := p.add(answer.Vote, Place{Name: name, Location: *answer.Location}); err != nil {
		if errors.Is(err, errAlreadyVoted) {
			http.Error(w, "Αυτό το Zone01 username έχει ήδη ψηφίσει.", http.StatusConflict)
			return
		}
		slog.Error("Cannot save vote", "err", err)
		http.Error(w, "Η ψήφος δεν αποθηκεύτηκε. Δοκίμασε ξανά.", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// validVote checks the four choices shown in the form.
func validVote(vote string) bool {
	switch vote {
	case "pointers", "reloaded", "both", "none":
		return true
	default:
		return false
	}
}
