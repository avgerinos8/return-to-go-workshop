package workshopPoll

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// Place stores a Zone01 username and the seat number from the form.
type Place struct {
	Name     string `json:"name"`
	Location int    `json:"location"`
}

// Answers holds votes and places in submission order.
type Answers struct {
	Votes  []string `json:"votes"`
	Places []Place  `json:"places"`
}

// Poll keeps the answers in memory and saves them to one JSON file.
type Poll struct {
	mu      sync.Mutex
	path    string
	answers Answers
	result  string
}

var errAlreadyVoted = errors.New("this Zone01 username already voted")

// Load reads past answers or starts with empty slices.
func Load(path string) (*Poll, error) {
	poll := &Poll{path: path, answers: Answers{Votes: []string{}, Places: []Place{}}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return poll, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read votes: %w", err)
	}
	if err := json.Unmarshal(data, &poll.answers); err != nil {
		return nil, fmt.Errorf("read vote data: %w", err)
	}
	if len(poll.answers.Votes) != len(poll.answers.Places) {
		return nil, errors.New("votes and places must have the same number of entries")
	}
	return poll, nil
}

// Snapshot returns copies of both slices for the workshop examples.
func (p *Poll) Snapshot() Answers {
	p.mu.Lock()
	defer p.mu.Unlock()

	return Answers{
		Votes:  slices.Clone(p.answers.Votes),
		Places: slices.Clone(p.answers.Places),
	}
}

// add appends one answer and saves both slices before it accepts the vote.
func (p *Poll) add(vote string, place Place) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	for i, saved := range p.answers.Places {
		if strings.EqualFold(saved.Name, place.Name) {
			if p.answers.Votes[i] == vote && saved.Location == place.Location {
				return nil // Keep retries safe if the reply was lost.
			}
			return errAlreadyVoted
		}
	}

	next := Answers{
		Votes:  append(slices.Clone(p.answers.Votes), vote),
		Places: append(slices.Clone(p.answers.Places), place),
	}
	if err := save(p.path, next); err != nil {
		return err
	}
	p.answers = next
	return nil
}

// save writes a full copy before it replaces the previous JSON file.
func save(path string, answers Answers) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".votes-*.tmp")
	if err != nil {
		return fmt.Errorf("open temporary vote file: %w", err)
	}
	defer os.Remove(file.Name())
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(answers); err != nil {
		return fmt.Errorf("write vote data: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("flush vote data: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close vote file: %w", err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("replace vote file: %w", err)
	}
	return nil
}
