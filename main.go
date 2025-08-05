package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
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

	fmt.Println("Your address details:")
	fmt.Println(addressSearchResponse[0].Id)
	fmt.Println(addressSearchResponse[0].Name)
}
