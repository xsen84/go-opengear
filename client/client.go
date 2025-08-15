package client

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"

	"github.com/xsen84/go-opengear/models"
)

type Client struct {
	httpClient *http.Client
	host       string
	authToken  string
}

type Body struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewClient(host, username string, password string) (*Client, error) {
	customTransport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	// Create a new HTTP client
	client := &http.Client{Transport: customTransport}

	// Create a new GET request with ignored SSL certificate errors
	token, err := getAuthToken(host, username, password)
	if err != nil {
		log.Fatalf("Error getting auth token: %v", err)
	}

	return &Client{
		httpClient: client,
		host:       host, // You may want to parse apiURL and assign here
		authToken:  token,
	}, nil
}

func getAuthToken(host, username, password string) (string, error) {

	url := fmt.Sprintf("https://%s/api/v2/sessions", host)

	// Create a map for the JSON payload
	payload := map[string]string{
		"username": username,
		"password": password,
	}

	// Marshal the map to JSON
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		fmt.Printf("Error marshalling JSON: %v\n", err)
		return "", err
	}

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{
		Transport: tr,
		// Disable automatic redirect following
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse // Tell Go not to follow redirects
		},
	}

	// Create a new POST request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return "", err
	}

	// Set the Content-Type header
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	resp, err := client.Do(req)
	if err != nil {
		// http.ErrUseLastResponse will show up here if you try to follow it
		if err == http.ErrUseLastResponse {
			// This is expected if the server returns a redirect and CheckRedirect prevents it
			fmt.Println("Server returned a redirect, but we prevented following it.")
		} else {
			fmt.Printf("Error sending request: %v\n", err)
			return "", err
		}
	}
	defer resp.Body.Close() // Ensure the response body is closed

	// Read the response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response body: %v\n", err)
		return "", err
	}

	// Define a struct that matches the JSON structure
	type SessionResponse struct {
		Message string `json:"message"`
		SID     string `json:"sid"`
	}

	var sessionResponse SessionResponse
	err = json.Unmarshal(body, &sessionResponse)
	if err != nil {
		fmt.Printf("Error unmarshalling JSON response: %v\n", err)
		return "", err
	}

	// Now you can access the sid
	sessionID := sessionResponse.SID
	return sessionID, nil
}

func (c *Client) GetFirmwareVersion() (*models.SystemVersionResponse, error) {

	// Use the client to make API calls
	apiURL := fmt.Sprintf("https://%s/api/v2/system/version", c.host)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		log.Fatalf("Error creating request: %v", err)
		return nil, err
	}

	req.Header.Add("Authorization", "Token "+c.authToken)

	// Send the request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Fatalf("Error sending request: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Error reading response body: %v", err)
		return nil, err
	}
	var response models.SystemVersionResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		log.Fatalf("Error unmarshalling JSON response: %v", err)
	}
	return &response, nil
}

func (c *Client) GetPorts() (*models.PortsResponse, error) {

	// Use the client to make API calls
	apiURL := fmt.Sprintf("https://%s/api/v2/ports", c.host)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		log.Fatalf("Error creating request: %v", err)
		return nil, err
	}

	req.Header.Add("Authorization", "Token "+c.authToken)

	// Send the request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Fatalf("Error sending request: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Error reading response body: %v", err)
		return nil, err
	}
	var response models.PortsResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		log.Fatalf("Error unmarshalling JSON response: %v", err)
		return nil, err
	}
	return &response, nil
}

func (c *Client) GetConnections() (*models.ConnsResponse, error) {

	// Use the client to make API calls
	apiURL := fmt.Sprintf("https://%s/api/v2/conns", c.host)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		log.Fatalf("Error creating request: %v", err)
		return nil, err
	}

	req.Header.Add("Authorization", "Token "+c.authToken)

	// Send the request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Fatalf("Error sending request: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Error reading response body: %v", err)
		return nil, err
	}
	var response models.ConnsResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		log.Fatalf("Error unmarshalling JSON response: %v", err)
		return nil, err
	}
	return &response, nil
}

func (c *Client) GetCellular() (*models.CellModemStatus, error) {

	// Use the client to make API calls
	apiURL := fmt.Sprintf("https://%s/api/v2/cellmodem", c.host)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		log.Fatalf("Error creating request: %v", err)
		return nil, err
	}

	req.Header.Add("Authorization", "Token "+c.authToken)

	// Send the request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Fatalf("Error sending request: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Error reading response body: %v", err)
		return nil, err
	}
	var response models.CellModemStatus
	err = json.Unmarshal(body, &response)
	if err != nil {
		log.Fatalf("Error unmarshalling JSON response: %v", err)
		return nil, err
	}
	return &response, nil
}
