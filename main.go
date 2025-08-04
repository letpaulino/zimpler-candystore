package main

import (
    "encoding/json"
    "fmt"
    "log"
    "sort"

    "zimpler-candystore/collector"
)

type CustomerInfo struct {
    TotalSnacks int
    SnacksCount map[string]int
}

type CustomerResult struct {
    Name           string `json:"name"`
    FavouriteSnack string `json:"favouriteSnack"`
    TotalSnacks    int    `json:"totalSnacks"`
}

func main() {
    snacks, err := collector.ScrapeCandyStore("https://candystore.zimpler.net")
    if err != nil {
        log.Fatal("Error fetching data:", err)
    }

    customers := make(map[string]*CustomerInfo)
    for _, s := range snacks {
        if _, exists := customers[s.Name]; !exists {
            customers[s.Name] = &CustomerInfo{SnacksCount: make(map[string]int)}
        }
        customers[s.Name].TotalSnacks += s.Eaten
        customers[s.Name].SnacksCount[s.Candy] += s.Eaten
    }

    var results []CustomerResult
    for name, info := range customers {
        favourite := ""
        maxCount := 0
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

    sort.Slice(results, func(i, j int) bool {
        return results[i].TotalSnacks > results[j].TotalSnacks
    })

    jsonBytes, err := json.MarshalIndent(results, "", "  ")
    if err != nil {
        log.Fatal("Error converting to JSON:", err)
    }
    fmt.Println(string(jsonBytes))
}
