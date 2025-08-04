package collector

import (
    "strconv"

    "github.com/gocolly/colly/v2"
)

type SnackData struct {
    Name  string
    Candy string
    Eaten int
}

func ScrapeCandyStore(url string) ([]SnackData, error) {
    var snacks []SnackData

    c := colly.NewCollector()

    c.OnHTML("table tbody tr", func(e *colly.HTMLElement) {
        name := e.ChildText("td:nth-child(1)")
        candy := e.ChildText("td:nth-child(2)")
        eatenStr := e.ChildText("td:nth-child(3)")
        eaten, _ := strconv.Atoi(eatenStr)
        snacks = append(snacks, SnackData{
            Name:  name,
            Candy: candy,
            Eaten: eaten,
        })
    })

    err := c.Visit(url)
    if err != nil {
        return nil, err
    }
    return snacks, nil
}
