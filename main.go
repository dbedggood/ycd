package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

func main() {
	const ADDRESS_SEARCH_ENDPOINT = "https://www.aucklandcouncil.govt.nz/_vti_bin/ACWeb/ACservices.svc/GetMatchingPropertyAddresses"
	input := strings.Join(os.Args[1:], " ")
	addressSearchRequest := struct {
		RateKeyRequired string `json:"RateKeyRequired"`
		ResultCount     string `json:"ResultCount"`
		SearchText      string `json:"SearchText"`
	}{
		RateKeyRequired: "true",
		ResultCount:     "1",
		SearchText:      input,
	}

	reqBody, err := json.Marshal(&addressSearchRequest)
	if err != nil {
		log.Fatalf("Error marshalling request: %s", err)
		return
	}

	bodyReader := bytes.NewReader(reqBody)
	req, err := http.NewRequest("POST", ADDRESS_SEARCH_ENDPOINT, bodyReader)
	if err != nil {
		log.Fatalf("Error creating request: %s", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error sending request: %s", err)
		return
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatalf("Error reading response body: %s", err)
		return
	}

	type Address struct {
		Id   string `json:"ACRateAccountKey"`
		Name string `json:"Address"`
	}
	addressSearchResponse := []Address{}
	if err := json.Unmarshal(resBody, &addressSearchResponse); err != nil {
		log.Fatalf("Error unmarshalling response: %s", err)
		return
	}

	fmt.Printf("Your collection dates at %s\n\n", addressSearchResponse[0].Name)

	COLLECTION_DAYS_ENDPOINT := "https://www.aucklandcouncil.govt.nz/rubbish-recycling/rubbish-recycling-collections/Pages/collection-day-detail.aspx"
	url := fmt.Sprintf("%s?an=%s", COLLECTION_DAYS_ENDPOINT, addressSearchResponse[0].Id)

	res, err = http.Get(url)
	if err != nil {
		log.Fatalf("Error sending request: %s", err)
		return
	}
	defer res.Body.Close()

	doc, err := html.Parse(res.Body)
	cardHeader := findHouseholdCollection(doc)
	printCollectionDayDates(cardHeader)
	fmt.Println()
}

func hasClass(n *html.Node, class string) bool {
	for _, attr := range n.Attr {
		if attr.Key == "class" {
			classes := strings.Fields(attr.Val)
			if slices.Contains(classes, class) {
				return true
			}
		}
	}
	return false
}

func getText(n *html.Node) string {
	var buf strings.Builder
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.TextNode {
			buf.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(n)
	return buf.String()
}

func findHouseholdCollection(n *html.Node) *html.Node {
	if n.Type == html.ElementNode && n.Data == "div" && hasClass(n, "card-header") {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && c.Data == "h4" && hasClass(c, "card-title") && hasClass(c, "h2") {
				title := strings.TrimSpace(getText(c))
				if title == "Household collection" {
					return n
				}
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := findHouseholdCollection(c); found != nil {
			return found
		}
	}
	return nil
}

func printCollectionDayDates(n *html.Node) {
	if n.Type == html.ElementNode && n.Data == "h5" && hasClass(n, "collectionDayDate") {
		var label, date string
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.TextNode {
				label += strings.TrimSpace(c.Data)
			}
			if c.Type == html.ElementNode && c.Data == "strong" {
				date = strings.TrimSpace(getText(c))
			}
		}
		// Pad label to 12 characters for alignment
		fmt.Printf("%-12s %s\n", label, date)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		printCollectionDayDates(c)
	}
}
