package client

import (
	"encoding/json"
	"fast-stock-checker/internal/model"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	apiKey     string
	httpClient *http.Client
	baseURL    string
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		baseURL: finnhubBaseURL,
	}
}

const (
	finnhubBaseURL = "https://finnhub.io/api/v1"
)

func (c *Client) MakeRequest(symbol string, getPrice bool, getInfo bool) {
	if getInfo {
		infoResult, err := fetch[model.Profile](c, "/stock/profile2", symbol)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(infoResult.String())
	}
	if getPrice {
		priceResult, err := fetch[model.Quote](c, "/quote", symbol)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(priceResult.String())
	}
}

func fetch[T any](c *Client, endpoint, symbol string) (T, error) {
	var zero T
	shortUrl := c.baseURL + endpoint

	params := url.Values{}
	params.Add("symbol", symbol)
	params.Add("token", c.apiKey)

	fullURL := shortUrl + "?" + params.Encode()
	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	if err != nil {
		return zero, fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return zero, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return zero, fmt.Errorf("reading response: %w", err)
	}

	var result T
	if err := json.Unmarshal(body, &result); err != nil {
		return zero, fmt.Errorf("parsing response: %w", err)
	}

	return result, nil
}
