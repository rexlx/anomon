package main

import (
	"log"
	"net"
	"net/url"
	"time"
)

// --- Configuration ---
// Add the URLs you want to monitor to this slice.
// Make sure to include the scheme (http:// or https://).
var targets = []string{
	"https://www.google.com",
	"https://github.com",
	"https://some-non-existent-domain.xyz", // A failing example
	"http://127.0.0.1:8080",              // Example for a local service
}

// How often to run the checks.
const checkInterval = 1 * time.Minute
// --- End Configuration ---


func main() {
	log.Println("Starting URL monitor...")

	// Create a ticker that fires at the specified interval.
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop() // Clean up the ticker when main exits.

	// Run a check immediately on startup, then wait for the ticker.
	runChecks()

	// This loop will run forever, waiting for the ticker to fire.
	for range ticker.C {
		runChecks()
	}
}

// runChecks iterates over the target list and launches a goroutine for each check.
func runChecks() {
	log.Println("--------------------")
	log.Println("Running health checks...")
	for _, target := range targets {
		// Launching each check in its own goroutine so that a slow
		// or unresponsive site doesn't block the others.
		go checkURL(target)
	}
}

// checkURL performs the actual connection test for a single URL.
func checkURL(rawURL string) {
	// 1. Parse the URL to extract the host and scheme.
	u, err := url.Parse(rawURL)
	if err != nil {
		log.Printf("❌ ERROR: Could not parse URL '%s': %v", rawURL, err)
		return
	}

	// 2. Determine the port. Default to 80 for http and 443 for https if not specified.
	port := u.Port()
	if port == "" {
		switch u.Scheme {
		case "https":
			port = "443"
		case "http":
			port = "80"
		default:
			log.Printf("❌ ERROR: Cannot determine port for scheme '%s' in URL '%s'", u.Scheme, rawURL)
			return
		}
	}

	// 3. Create the address string (e.g., "google.com:443").
	address := net.JoinHostPort(u.Hostname(), port)

	// 4. Attempt to establish a TCP connection with a timeout.
	// net.DialTimeout is crucial to prevent the program from hanging on an unresponsive host.
	conn, err := net.DialTimeout("tcp", address, 5*time.Second)
	if err != nil {
		// This is the failure case! A notification happens here.
		log.Printf("🔴 FAILED: %s (%s) - %v", u.Hostname(), address, err)
		return
	}
	defer conn.Close() // Important to close the connection if it succeeds.

	// This is the success case.
	log.Printf("✅ SUCCESS: %s (%s)", u.Hostname(), address)
}
