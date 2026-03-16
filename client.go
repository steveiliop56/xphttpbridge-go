package xphttpbridgego

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/go-querystring/query"
)

type Config struct {
	Port    int
	Address string
}

type Client struct {
	config     Config
	apiAddress string
	client     *http.Client
}

// Creates a new client instance with the provided configuration
func NewClient(config Config) *Client {
	client := http.Client{}
	apiAddress := fmt.Sprintf("http://%s:%d", config.Address, config.Port)
	return &Client{config: config, apiAddress: apiAddress, client: &client}
}

// Ping sends a GET request to the health check endpoint and returns an error if the response is not 200 OK
func (c *Client) Ping() error {
	resp, err := c.client.Get(c.apiAddress + "/api/v1/healthz")
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	return nil
}

// Fetch datarefs takkes an optional fetch size and then fetches all the available Data Refs from the server
func (c *Client) GetAllDataRefs(fetchSize int) ([]RefInfo, error) {
	queries := GetAllRefsParams{
		FetchSize: fetchSize,
	}
	values, err := query.Values(queries)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Get(c.apiAddress + "/api/v1/refs/all?" + values.Encode())
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	var res GetAllRefsResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	return res.Refs, nil
}

// Fetch the value of a Data Ref
func (c *Client) GetDataRef(refName string) (any, error) {
	queries := GetRefValueParams{
		RefName: refName,
	}
	values, err := query.Values(queries)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Get(c.apiAddress + "/api/v1/refs/value/get?" + values.Encode())
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	var res GetRefValueResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	return res.RefValue, nil
}

// Set a Data Ref value
func (c *Client) SetDataRef(refName string, value any) error {
	queries := SetRefValueParams{
		RefName: refName,
	}
	values, err := query.Values(queries)
	if err != nil {
		return err
	}
	body := SetRefValueBody{
		RefValue: value,
	}
	bytes, err := json.Marshal(body)
	if err != nil {
		return err
	}
	resp, err := c.client.Post(c.apiAddress+"/api/v1/refs/value/set?"+values.Encode(), "application/json", strings.NewReader(string(bytes)))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	return nil
}

// Get multiple values (slice) from a Data Ref
func (c *Client) GetDataRefSlice(refName string) ([]any, error) {
	queries := GetRefValueParams{
		RefName: refName,
	}
	values, err := query.Values(queries)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Get(c.apiAddress + "/api/v1/refs/values/get?" + values.Encode())
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	var res GetRefValueResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	return res.RefValue.([]any), nil
}

// Set multiple values (slice) to a Data Ref
func (c *Client) SetDataRefSlice(refName string, values []any) error {
	queries := SetRefValueParams{
		RefName: refName,
	}
	queryValues, err := query.Values(queries)
	if err != nil {
		return err
	}
	body := SetRefValueBody{
		RefValue: values,
	}
	bytes, err := json.Marshal(body)
	if err != nil {
		return err
	}
	resp, err := c.client.Post(c.apiAddress+"/api/v1/refs/values/set?"+queryValues.Encode(), "application/json", strings.NewReader(string(bytes)))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	return nil
}
