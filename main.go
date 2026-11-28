package main

import (
	"flag"
	"log"

	"github.com/avgerinos8/return-to-go-workshop/internal/workshopPoll"
)

// main runs the workshop and reports startup errors.
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run loads past answers, starts collection when requested, and shows the deck.
func run() error {
	online := flag.Bool("online", false, "accept new votes on port 8081")
	publicURL := flag.String("public-url", "", "public link to put in the QR code")
	flag.Parse()

	poll, err := workshopPoll.Load("votes.json")
	if err != nil {
		return err
	}

	// Add the map example here, then call poll.SetResult(result).
	if *online {
		server, err := workshopPoll.StartCollection(poll)
		if err != nil {
			return err
		}
		defer server.Close()
	}

	return workshopPoll.ShowPresentation(poll, *online, *publicURL)
}
