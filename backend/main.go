package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

// Fetch stock price from Finnhub
func getStockPrice(symbol, apiKey string) (map[string]interface{}, error) {
	url := fmt.Sprintf("https://finnhub.io/api/v1/quote?symbol=%s&token=%s", symbol, apiKey)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func main() {
	r := gin.Default()

	// load API key from environment variable
	apiKey := os.Getenv("FINNHUB_API_KEY")
	if apiKey == "" {
		panic("FINNHUB_API_KEY not set")
	}

	r.GET("/stock/:symbol", func(c *gin.Context) {
		symbol := c.Param("symbol")
		data, err := getStockPrice(symbol, apiKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch stock price"})
			return
		}

		// Extract only the current price "c"
		price, ok := data["c"].(float64)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid API response"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"symbol": symbol,
			"price":  price,
		})
	})

	r.Run(":8080")
}
