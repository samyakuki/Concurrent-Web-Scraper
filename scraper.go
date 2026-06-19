
package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/gocolly/colly/v2"
)

// Quote is the structure we'll save each scraped item into
type Quote struct {
	Text   string
	Author string
	Tags   string
}

func main() {
	// 1. Create a collector with async mode enabled.
	// Async(true) tells Colly it's allowed to run multiple requests in parallel.
	c := colly.NewCollector(
		colly.AllowedDomains("quotes.toscrape.com"),
		colly.Async(true),
	)

	// 2. Set rate-limiting rules so we don't overload the server.
	// - Parallelism: max 4 requests running at the same time
	// - RandomDelay: each worker waits 0–1s before its next request
	// - DomainGlob:  apply this rule to all matching domains
	err := c.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Parallelism: 4,
		RandomDelay: 1 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}

	// 3. Shared slice + mutex.
	// Multiple goroutines will be appending to `quotes` at once,
	// so we need a Mutex (mutual exclusion lock) to prevent data races.
	var (
		quotes []Quote
		mu     sync.Mutex
	)

	// 4. Extract quote data from each <div class="quote"> element.
	// This callback may run concurrently from multiple goroutines.
	c.OnHTML("div.quote", func(e *colly.HTMLElement) {
		quote := Quote{
			Text:   e.ChildText("span.text"),
			Author: e.ChildText("small.author"),
			Tags:   e.ChildText("div.tags a.tag"),
		}

		// Lock before touching the shared slice, unlock right after.
		mu.Lock()
		quotes = append(quotes, quote)
		mu.Unlock()

		fmt.Printf("Found quote by %s\n", quote.Author)
	})

	// 5. Follow pagination links.
	// Visit() in async mode is non-blocking — it just queues the request.
	c.OnHTML("li.next > a", func(e *colly.HTMLElement) {
		nextPage := e.Request.AbsoluteURL(e.Attr("href"))
		fmt.Println("Queued next page:", nextPage)
		e.Request.Visit(nextPage)
	})

	// 6. Logging hooks
	c.OnRequest(func(r *colly.Request) {
		fmt.Println("Visiting:", r.URL.String())
	})

	c.OnError(func(r *colly.Response, err error) {
		log.Println("Error on", r.Request.URL, "->", err)
	})

	// 7. Start scraping. In async mode, Visit() returns immediately —
	// the request is queued, not executed inline.
	if err := c.Visit("https://quotes.toscrape.com/"); err != nil {
		log.Fatal(err)
	}

	// 8. Wait for all queued requests to finish before moving on.
	// Without this, the program would exit before scraping completes.
	c.Wait()

	// 9. Save the results to a CSV file
	saveToCSV(quotes, "quotes.csv")

	fmt.Printf("\nDone! Scraped %d quotes and saved them to quotes.csv\n", len(quotes))
}

// saveToCSV writes the scraped quotes into a CSV file
func saveToCSV(quotes []Quote, filename string) {
	file, err := os.Create(filename)
	if err != nil {
		log.Fatal("Cannot create file:", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{"Text", "Author", "Tags"})
	for _, q := range quotes {
		writer.Write([]string{q.Text, q.Author, q.Tags})
	}
}