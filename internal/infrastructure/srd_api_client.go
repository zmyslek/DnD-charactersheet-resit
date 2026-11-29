package infrastructure

import (
	//carries cancellation and deadlines through API requests
	"context"
	//decodes API's JSON response
	"encoding/json"
	"fmt"

	//creates and sends HTTP requests and checks responses
	"net/http"
	//safely puts a value into a URL path
	//line 71
	"net/url"
	//trims the base URL and builds notmalized slugs
	"strings"
	//usses a mutex to coordinate concurrent requests
	"sync"
	//sets durations and wait between requests
	//f.ex. look at lines 51 and 53
	"time"
	//identifies letters and digits while converting names to API slugs
	//recognizes letters and digits beyond English
	//f.ex. makes accented letters still count as letters
	"unicode"

	"mpp-zmyslek/internal/domain"
)

// externam API link
// serves the 2012 (SDR 5.1) rules used by the assignment
// client sends at most one request per 200ms (5/sec) cause it's tun by volunteers
const DefaultSRDAPIURL = "https://www.dnd5eapi.co/api/2014"

type SRDAPIClient struct {
	baseURL  string
	interval time.Duration
	//http.Client sends HTTP requests and receives responses
	client *http.Client
	//mutex protects the shared "last request" time
	//concurrent lookups queue up and are started one interval apart
	mu          sync.Mutex
	lastRequest time.Time
}

// NewSRDAPIClient creates a client for the API at baseURL.
func NewSRDAPIClient(baseURL string) *SRDAPIClient {
	return &SRDAPIClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		//200 * time.Millisecond sets the minimum gap between requests. That means requests start at least 0.2 seconds apart—about 5 per second.
		//The code uses a timer to wait for that gap. If the caller cancels while it’s waiting, the wait ends early.
		interval: 200 * time.Millisecond,
		//10 * time.Second sets the HTTP request timeout: if the API takes too long, the request stops.
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// Lookup asks the external D&D API for one resource (f.ex spell or equipment) by name
// Returns the response as a flexible Go map if successful
// Returns an error if the request fails, the API can’t find it, or the response isn’t valid JSON
// wait → build request → send it → check the response → decode JSON → return the data
func (c *SRDAPIClient) Lookup(ctx context.Context, resource, name string) (map[string]any, error) {
	//waits until it's okay to make another API request, so the requests are spaced out
	//if caller cancels while waiting -> error
	//nil -> no result to return
	if err := c.waitForTurn(ctx); err != nil {
		return nil, err
	}
	//f.ex. the name "Fire Bolt" becomes the slug "fire-bolt", then gets added as one path segment:
	//https://.../spells/fire-bolt
	//PathEscape encodes the characters to have special meaning in URLs, so they won't accidentally change the URL's structure
	//safety step for the value being added after /
	prettyURL := c.baseURL + "/" + resource + "/" + url.PathEscape(Slug(name))
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, prettyURL, nil)
	if err != nil {
		return nil, err
	}
	//Sends the request using the configured HTTP client and waits for the response.
	response, err := c.client.Do(request)
	//If sending the request failed, returns an error with extra context. %w preserves the original error so other code can still inspect it
	if err != nil {
		return nil, fmt.Errorf("external API request failed: %w", err)
	}
	//schedules response body to be closed when Lookup finishes
	//releases network resources, whether the function succeeds or encounters an error
	defer response.Body.Close()
	//404 management
	if response.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("%s %q %w in the external API", resource, name, domain.ErrNotFound)
	}
	//non-200 management
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("external API returned %s", response.Status)
	}
	//Declares a map to hold the decoded JSON
	//each value can have a different type (any)
	var document map[string]any
	//Reads the response body and decodes its JSON into document.
	//If the body isn’t valid JSON or doesn’t fit the expected map shape, returns an error.
	if err := json.NewDecoder(response.Body).Decode(&document); err != nil {
		return nil, fmt.Errorf("external API returned invalid JSON: %w", err)
	}
	//Returns the decoded API data and nil error, meaning the lookup succeeded.
	return document, nil
}

// Slug converts a name into the lowercase, hyphen-separated format the API expects
// f.ex. "Crossbow, light" becomes "crossbow-light"
// Also handles a special API naming difference: "half plate" becomes "half-plate-armor
func Slug(name string) string {
	//Creates a builder to assemble the result piece by piece. It’s more efficient than repeatedly adding strings together.
	//collects characters using slug.WriteRune(r) (adding a leter or digit) or slug.WriteByte('-') (adding a hyphen)
	//f.ex. while processing "Crossbow, light", the builder gradually collects:
	//c → cr → cro → ... → crossbow → crossbow- → crossbow-l → ... → crossbow-light
	var slug strings.Builder
	//Tracks whether the function has encountered a separator (" " or ",") that should become a hyphen
	// Delays writing the hyphen until it finds the next letter or digit
	dash := false
	//goes one by one through the normalized character name
	//r is a Unicode character (also called a rune)
	for _, r := range domain.Normalize(name) {
		switch {
		// if the character is a \ skip it
		case r == '\'':
			continue
		//if the character is a letter or digit it is kept
		//The Unicode checks include letters and digits beyond basic English characters
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			//If a separator was encountered and the slug already has content, adds one hyphen before this letter or digit
			// Checking slug.Len() > 0 prevents a leading hyphen (basically so that -- doesnt happen)
			if dash && slug.Len() > 0 {
				slug.WriteByte('-')
			}
			//adds letter or digit to the slug
			slug.WriteRune(r)
			//clears the separator flag
			dash = false
		//Any other character—such as a space, comma, or punctuation—marks a separator.
		//Multiple separators in a row still produce only one hyphen, because the hyphen is added later when the next letter or digit appears
		default:
			dash = true
		}
	}
	//Handles a special case: the API uses "half-plate-armor" for an item whose name becomes "half-plate" after the normal conversion.
	if slug.String() == "half-plate" {
		return "half-plate-armor"
	}
	//returns a completed slug
	return slug.String()
}

// makes sure API requests are spaced at least c.interval apart (even if multiple gorutines call Lookup at the same time)
// returns error if caller cancels while waiting
func (c *SRDAPIClient) waitForTurn(ctx context.Context) error {
	//Locks the mutex so only one goroutine at a time can check or update the request timing
	c.mu.Lock()
	//unlock runs when the function returns, including if it returns an error
	defer c.mu.Unlock()
	//Calculates how much longer to wait
	//the required interval minus the time since the previous turn
	// If that amount is zero or less, enough time has already passed
	if wait := c.interval - time.Since(c.lastRequest); wait > 0 {
		//Starts a timer for the remaining wait.
		timer := time.NewTimer(wait)
		//cleans the timer up when the function returns
		defer timer.Stop()
		//waits until at least one of its channel operations is ready, then runs that case
		select {
		//Waits for the timer to finish. When it does, the required delay has passed and the function can continue.
		//case <-sth is used inside a Go select to wait for something to happen on a channel named sth.
		case <-timer.C:
		//if the caller cancels the context first, returns the cancellation error instead of continuing to wait.
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	//Records the time this turn is granted
	// The next goroutine will use this timestamp to calculate how long it needs to wait
	c.lastRequest = time.Now()
	return nil
}
