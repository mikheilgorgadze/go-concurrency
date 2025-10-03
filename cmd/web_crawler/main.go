package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var client = &http.Client{
	Transport: &http.Transport{
		MaxIdleConns: 10,
		IdleConnTimeout: 30 * time.Second,
		MaxIdleConnsPerHost: 10,
	},
	Timeout: 10 * time.Second,
}

type Task struct {
	URL string
	Depth int
}

type Tracker struct {
	VisitedUrls map[string]bool
	sync.Mutex
}

func newTracker() *Tracker {
	return &Tracker{VisitedUrls: make(map[string]bool)}
}

func (t *Tracker) checkAndAdd(url string) bool {
	t.Mutex.Lock()
	var wasAdded bool
	if !t.VisitedUrls[url] {
		t.VisitedUrls[url] = true
		wasAdded = true
	} else {
		wasAdded = false
	}
	t.Mutex.Unlock()
	return wasAdded
}

func logErr(err error) {
	if err!=nil {
		log.Fatalf("error: %v\n", err)
	}
}

func fetch(url string) (io.ReadCloser, error) {
	resp, err := client.Get(url)
	if err!=nil {
		fmt.Println("error while fetching url: ", err.Error())
		return nil, err
	}

	if	resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Unsuccessful request for url: %s with staus code: %s\n", url, resp.Status)
	}

	return resp.Body, nil
}

func parseLinks(body io.ReadCloser, baseUrl *url.URL) []string {
	var links []string
	doc, err := html.Parse(body)
	logErr(err)
	defer body.Close()

	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && n.DataAtom == atom.A {
			for _, a := range n.Attr {
				if a.Key == "href" {
					resolvedUrl, err := baseUrl.Parse(a.Val)
					logErr(err)
					links = append(links, resolvedUrl.String())
				}
			}
		}
	}

	return links
}


func worker(jobs chan Task, results chan Task, taskWg *sync.WaitGroup, visitedTracker *Tracker, printMutex *sync.Mutex) {

	for job := range jobs {

		//time.Sleep(250 * time.Millisecond)

		if visitedTracker.checkAndAdd(job.URL) {
			printMutex.Lock()
			fmt.Printf("\n[Depth %d] Crawling: %s\n", job.Depth, job.URL)

			content, _ := fetch(job.URL)
			parsedUrl, _ := url.Parse(job.URL)
			links := parseLinks(content, parsedUrl)

			fmt.Printf("  -> Found %d links\n", len(links))
			for _, link := range links {
				fmt.Printf("    > %s\n", link)

				task := Task{link, job.Depth - 1,}
				if task.Depth >= 0 {
					taskWg.Add(1)
				}
				results <- task
			}
			printMutex.Unlock()
		}
		taskWg.Done()
	}
}

func main() {
	//const BASE_URL = "https://quotes.toscrape.com/"
	const BASE_URL = "http://localhost:8080/quotes.toscrape.com/"
	const NUM_WORKERS = 100

	parsedBaseUrl, _ := url.Parse(BASE_URL)
	baseHost := parsedBaseUrl.Host

	fmt.Println("Base url: ", BASE_URL)

	visited := newTracker();
	var printMutex sync.Mutex;

	jobs := make(chan Task, 100)
	results := make(chan Task, 100)

	var wg sync.WaitGroup
	var taskWg sync.WaitGroup

	for range NUM_WORKERS {
		wg.Go(func() {
			worker(jobs, results, &taskWg, visited, &printMutex)
		})
	}

	wg.Go(func(){
		for result := range results {
			resultUrl, err := url.Parse(result.URL)
			if err!=nil {
				continue
			}
			if resultUrl.Host == baseHost {
				if result.Depth > 0 {
					jobs <- result
				} else {
					taskWg.Done()
				}
			} else {
				taskWg.Done()
			}
		}
	}) 

	taskWg.Add(1)
	jobs <- Task{URL: BASE_URL, Depth: 2}

	go func() {
		taskWg.Wait()
		close(jobs)
		close(results)
	}()

	wg.Wait()

}
