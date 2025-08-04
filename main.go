package main

import (
	"fmt"
	"log"
	"net/http"
	"encoding/json"
	"sort"

	"github.com/PuerkitoBio/goquery"
)

// Struct to store each row of the table
type SnackData struct {
	Name  string
	Candy string
	Eaten int
}

// Struct to aggregate data per customer
type CustomerInfo struct {
	TotalSnacks int
	SnacksCount map[string]int // snack name -> total eaten
}

// Struct for the final JSON output
type CustomerResult struct {
	Name           string `json:"name"`
	FavouriteSnack string `json:"favouriteSnack"`
	TotalSnacks    int    `json:"totalSnacks"`
}

func main() {
	// Fetch the webpage directly (always get the latest data)
	resp, err := http.Get("https://candystore.zimpler.net")
	if err != nil {
		log.Fatal("Error fetching the webpage:", err)
	}
	defer resp.Body.Close()

	// Load the HTML into goquery
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		log.Fatal("Error loading the HTML with goquery:", err)
	}

	var snacks []SnackData

	// Extract all rows from the table
	doc.Find("table tbody tr").Each(func(i int, s *goquery.Selection) {
		cols := s.Find("td")
		name := cols.Eq(0).Text()
		candy := cols.Eq(1).Text()
		var eaten int
		fmt.Sscanf(cols.Eq(2).Text(), "%d", &eaten)

		snacks = append(snacks, SnackData{
			Name:  name,
			Candy: candy,
			Eaten: eaten,
		})
	})

	// Aggregate data by customer
	customers := make(map[string]*CustomerInfo)
	for _, s := range snacks {
		if _, exists := customers[s.Name]; !exists {
			customers[s.Name] = &CustomerInfo{SnacksCount: make(map[string]int)}
		}
		customers[s.Name].TotalSnacks += s.Eaten
		customers[s.Name].SnacksCount[s.Candy] += s.Eaten
	}

	// Prepare the final result
	var results []CustomerResult
	for name, info := range customers {
		favourite := ""
		maxCount := 0
		// Find the snack with the highest count (favourite snack)
		for snack, count := range info.SnacksCount {
			if count > maxCount {
				favourite = snack
				maxCount = count
			}
		}
		results = append(results, CustomerResult{
			Name:           name,
			FavouriteSnack: favourite,
			TotalSnacks:    info.TotalSnacks,
		})
	}

	// Sort the results by TotalSnacks in descending order
	sort.Slice(results, func(i, j int) bool {
		return results[i].TotalSnacks > results[j].TotalSnacks
	})

	// Marshal and print the final JSON
	jsonBytes, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		log.Fatal("Error converting to JSON:", err)
	}
	fmt.Println(string(jsonBytes))
}
