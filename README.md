# Concurrent Web Scraper using Go & Colly

A high-performance web scraper built with **Go** and **Colly** that extracts quotes, authors, and tags from the website *Quotes to Scrape*. The scraper uses **asynchronous requests**, **parallel processing**, and **rate limiting** to efficiently collect data and save it in CSV format.

## Features

* Scrapes quote text, author names, and tags.
* Supports automatic pagination across multiple pages.
* Uses asynchronous scraping for faster execution.
* Implements rate limiting to avoid overwhelming the target server.
* Ensures thread-safe data collection using mutex synchronization.
* Exports scraped data into a structured CSV file.
* Provides request and error logging for monitoring scraping progress.

## Tech Stack

* **Language:** Go
* **Web Scraping Framework:** Colly
* **Concurrency:** Goroutines, Mutex
* **Data Storage:** CSV

## Project Structure

```
.
├── scraper.go
├── quotes.csv
├── go.mod
├── go.sum
└── README.md
```

## Installation

### Clone the Repository

```bash
git clone https://github.com/yourusername/concurrent-web-scraper.git
cd concurrent-web-scraper
```

### Install Dependencies

```bash
go mod tidy
```

## Running the Project

```bash
go run scraper.go
```

## Output

The scraper generates a CSV file named:

```bash
quotes.csv
```

### Sample Output

| Text                                 | Author          | Tags    |
| ------------------------------------ | --------------- | ------- |
| "The world as we have created it..." | Albert Einstein | change  |
| "It is our choices..."               | J.K. Rowling    | choices |

## How It Works

1. Creates a Colly collector with asynchronous mode enabled.
2. Configures rate limiting and parallel request handling.
3. Extracts quote details from each page.
4. Automatically follows pagination links.
5. Stores scraped data in memory using a mutex-protected shared slice.
6. Waits for all requests to complete.
7. Writes collected data to a CSV file.

## Key Concepts Demonstrated

* Concurrent Programming in Go
* Goroutines and Mutex Synchronization
* Web Scraping with Colly
* Asynchronous Request Handling
* Rate Limiting
* Data Export to CSV
* Pagination Crawling


## Future Improvements

* Support JSON and database exports.
* Add command-line arguments for target URLs.
* Implement retry mechanisms for failed requests.
* Enable distributed scraping for larger datasets.
* Integrate proxy rotation and user-agent management.

