package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/PuerkitoBio/goquery"
)

type Item struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

func main() {
	// Create a new Chrome browser context with headless mode enabled
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),        // Run headless (no visible window)
		chromedp.Flag("disable-gpu", true),     // Disable GPU for headless compatibility
		chromedp.Flag("no-sandbox", true),      // Disable sandbox (helps with headless on some systems)
	)

	allocatorCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	// Create a new context
	ctx, cancel := chromedp.NewContext(allocatorCtx)
	defer cancel()

	// Set a timeout
	ctx, cancel = context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	var res string

	// Run tasks to navigate to the page and extract the body HTML after it's fully loaded
	err := chromedp.Run(ctx,
		chromedp.Navigate("https://www.mymarket.ge/ka/search/52/teqnika/kompiuteruli-teqnika/desktop-kompiuteri/?CatID=52"),
		chromedp.WaitVisible(".card-col", chromedp.ByQuery), // Wait until the items are visible
		chromedp.OuterHTML("body", &res, chromedp.ByQuery),  // Extract the page's HTML
	)
	if err != nil {
		log.Fatal(err)
	}

	// Load the HTML into goquery
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(res))
	if err != nil {
		log.Fatal(err)
	}

	var items []Item

	// Find each card and extract titles and links
	doc.Find(".card-col").Each(func(i int, s *goquery.Selection) {
		title := s.Find("h4").Text()
		url, _ := s.Find("a").Attr("href")
		items = append(items, Item{Title: title, URL: url})
	})

	// Save data to JSON file
	file, err := os.Create("data.json")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ") // Format JSON output
	if err := encoder.Encode(items); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Data saved to data.json")
}
