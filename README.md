# Zimpler Candy Store Assignment

This solution retrieves and processes the customer candy consumption data directly from the live Zimpler Candy Store webpage, using the [Colly](https://github.com/gocolly/colly) library and a modular project structure.

## Features

- Fetches the latest data from https://candystore.zimpler.net every time it runs (no local files required).
- Uses Colly for efficient and reliable web scraping.
- Aggregates the total snacks consumed per customer and determines each customer's favourite snack.
- Outputs a JSON array sorted by total snacks consumed in descending order.

## Project Structure

zimpler-assignment/
├── collector/
│   └── scraper.go
├── main.go
├── go.mod
├── go.sum
└── README.md


## How to Run

1. Make sure [Go](https://go.dev/dl/) (version 1.18 or higher) is installed on your system.
2. Download or clone this project folder.
3. In the project directory, run:

    ```
    go run main.go
    ```

The program will fetch the data from the Zimpler Candy Store site, process it, and print the result as a formatted JSON array to your terminal.

## Files

- `main.go`: The main program file (data processing, output).
- `collector/scraper.go`: The module responsible for scraping the candy store website using Colly.
- `go.mod` and `go.sum`: Dependency management files.

## Notes

- No manual intervention is needed; the solution will always use the current data from the webpage.
- The JSON output is sorted in descending order by total snacks consumed.

## Contact

If you have any questions or feedback, please feel free to reach out!

- [LinkedIn](https://www.linkedin.com/in/paulino-leticia/)
- [GitHub](https://github.com/letpaulino)

---
