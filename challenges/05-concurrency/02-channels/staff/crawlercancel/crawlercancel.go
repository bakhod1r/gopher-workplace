// Package crawlercancel — Gopher Workplace challenge.
package crawlercancel

// Page is one fetched crawl result.
type Page struct {
	URL   string
	Bytes int
}

// Crawl fetches every URL and streams the results to out, stopping early when
// done is closed. A cancelled crawl must unwind immediately: the consumer stops
// receiving the moment it cancels, so no goroutine may be left holding a value
// nobody will ever take.
//
// Examples:
//
//	Crawl(urls, fetch, done, out) => out receives one Page per URL, then closes
//	close(done) mid-crawl         => Crawl returns and closes out promptly
func Crawl(urls []string, fetch func(string) Page, done <-chan struct{}, out chan<- Page) {
	defer close(out)

	for _, u := range urls {
		select {
		case <-done:
			return
		default:
		}

		p := fetch(u)

		// CHANGE CODE BELOW THIS LINE
		out <- p
		// CHANGE CODE ABOVE THIS LINE
	}
}
