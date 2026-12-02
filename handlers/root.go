package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"staryes-reports/env"
	"staryes-reports/models"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const apiURL = "https://www.staryes.it/webanagrafica/services/getstatistichepvr.jsp"

// The external API only accepts one day per request, so a date range is
// fetched one day at a time with at most maxConcurrentRequests in flight
const maxConcurrentRequests = 5

var client = &http.Client{
	Timeout: 60 * time.Second,
}

// Define the external API request format
type APIRequest struct {
	User string `json:"user"`
	Data string `json:"data"` // YYYYMMDD
	IdPv int    `json:"id_pv"`
}

// Define the external API response format, every value comes as a string
// and the amounts are in cents
type APIResult struct {
	Data                  string `json:"data"` // YYYYMMDD
	CodPunto              string `json:"cod_punto"`
	IdContoPadre          string `json:"id_conto_padre"`
	ContiCreati           string `json:"conti_creati"`
	ContiValidati         string `json:"conti_validati"`
	PrimoDeposito         string `json:"primo_deposito"`
	Depositi              string `json:"depositi"`
	ImpDepositi           string `json:"imp_depositi"`
	PrelieviProcessati    string `json:"prelievi_processati"`
	ImpPrelieviProcessati string `json:"imp_prelievi_processati"`
	BetSport              string `json:"bet_sport"`
	WonSport              string `json:"won_sport"`
	BetBonusSport         string `json:"bet_bonus_sport"`
	BetCasino             string `json:"bet_casino"`
	WonCasino             string `json:"won_casino"`
	BetBonusCasino        string `json:"bet_bonus_casino"`
}

func RootGet(c *gin.Context) {
	startDateStr := c.Query("startdate")
	endDateStr := c.Query("enddate")

	log.Printf("Received request with startdate: %s, enddate: %s", startDateStr, endDateStr)

	if startDateStr == "" || endDateStr == "" {
		log.Println("Error: Missing startdate or enddate in query parameters")
		c.JSON(http.StatusBadRequest, gin.H{"error": "startdate and enddate query parameters are required"})
		return
	}

	const layout = "2006-01-02"
	startDate, err := time.Parse(layout, startDateStr)
	if err != nil {
		log.Printf("Error parsing startdate: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid format for startdate, expected YYYY-MM-DD"})
		return
	}

	endDate, err := time.Parse(layout, endDateStr)
	if err != nil {
		log.Printf("Error parsing enddate: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid format for enddate, expected YYYY-MM-DD"})
		return
	}

	if startDate.After(endDate) {
		log.Println("Error: startdate cannot be after enddate")
		c.JSON(http.StatusBadRequest, gin.H{"error": "startdate cannot be after enddate"})
		return
	}

	var days []time.Time
	for day := startDate; !day.After(endDate); day = day.AddDate(0, 0, 1) {
		days = append(days, day)
	}

	// Fetch every day of the range, keeping the results in date order
	results := make([][]APIResult, len(days))
	errs := make([]error, len(days))
	sem := make(chan struct{}, maxConcurrentRequests)
	var wg sync.WaitGroup
	for i, day := range days {
		wg.Add(1)
		go func(i int, day time.Time) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i], errs[i] = fetchDay(day)
		}(i, day)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			log.Printf("Error fetching stats for %s: %v", days[i].Format(layout), err)
			c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("External API request failed for %s", days[i].Format(layout))})
			return
		}
	}

	// Transform the APIResult into Campaign struct
	campaigns := []models.Campaign{}
	for _, dayResults := range results {
		for _, result := range dayResults {
			bet := parseToCents(result.BetSport) + parseToCents(result.BetCasino)
			win := parseToCents(result.WonSport) + parseToCents(result.WonCasino)
			bonus := parseToCents(result.BetBonusSport) + parseToCents(result.BetBonusCasino)
			ggr := bet - win

			campaign := models.Campaign{
				ID:                 result.CodPunto,
				Date:               formatDate(result.Data),
				Campaign:           result.CodPunto,
				SignUps:            parseToInt(result.ContiCreati),
				Ftd:                parseToInt(result.PrimoDeposito),
				Cpa:                0, // Not provided in the API response
				Deposits:           convertToEuros(result.ImpDepositi),
				Clicks:             0,   // Not provided in the API response
				CpaCommission:      0.0, // Not provided in the API response
				RevShareCommission: 0.0, // Not provided in the API response
				TotalCommission:    0.0, // Not provided in the API response
				Ggr:                ggr,
				Bet:                bet,
				Win:                win,
				Bonus:              bonus,
				Depo:               parseToInt(result.Depositi),
				Withd:              parseToCents(result.ImpPrelieviProcessati),
				Netrev:             ggr - bonus,
			}
			campaigns = append(campaigns, campaign)
		}
	}

	// Return the transformed data as JSON with the "data" field
	c.JSON(http.StatusOK, gin.H{"data": campaigns})
}

// Fetches the stats of a single day from the external API
func fetchDay(day time.Time) ([]APIResult, error) {
	payload, err := json.Marshal(APIRequest{
		User: env.Env.StaryesUser,
		Data: day.Format("20060102"),
		IdPv: env.Env.IdPv,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create request body: %v", err)
	}

	log.Printf("Making POST request to external API: %s (data: %s)", apiURL, day.Format("20060102"))

	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "*/*")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make external API request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("external API returned status %d: %.500s", resp.StatusCode, body)
	}

	// The API wraps the rows in an outer array: [[{...}, {...}]], or [] when there is no data
	var apiResponse [][]APIResult
	err = json.Unmarshal(body, &apiResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to parse external API response: %v", err)
	}

	var dayResults []APIResult
	for _, rows := range apiResponse {
		dayResults = append(dayResults, rows...)
	}
	return dayResults, nil
}

// Helper function to convert a YYYYMMDD date into YYYY-MM-DD
func formatDate(value string) string {
	date, err := time.Parse("20060102", value)
	if err != nil {
		log.Printf("Error parsing date: %v", err)
		return value
	}
	return date.Format("2006-01-02")
}

// Helper function to parse a string into an int
func parseToInt(value string) int {
	intValue, err := strconv.Atoi(value)
	if err != nil {
		log.Printf("Error parsing string to int: %v", err)
		return 0
	}
	return intValue
}

// Helper function to parse a string amount (already in cents) into a float
func parseToCents(value string) float64 {
	floatValue, err := strconv.ParseFloat(value, 64)
	if err != nil {
		log.Printf("Error parsing string to float: %v", err)
		return 0.0
	}
	return floatValue
}

// Helper function to convert cents to euros (xx.dd format)
func convertToEuros(cents string) float64 {
	// Convert cents to euros by dividing by 100
	return parseToCents(cents) / 100
}
