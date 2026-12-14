// Copyright 2026 The go-ethereum Authors
// This file is part of the go-ethereum library, licensed under the LGPLv3.

// Package webacy provides an opt-in wallet screening JSON-RPC API.
package webacy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

const maxResponseSize = 4 << 20

// API screens BSC addresses using Webacy. It does not affect node consensus or
// transaction processing.
type API struct {
	key    string
	base   string
	client *http.Client
}

// New creates an API using the production Webacy endpoint.
func New(key string) *API {
	return &API{
		key:  key,
		base: "https://api.webacy.com",
		client: &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// ScreenWallet returns Webacy's complete risk assessment for a BSC address.
// A pending or failed assessment is returned as an error, never as a safe result.
func (api *API) ScreenWallet(ctx context.Context, address string) (json.RawMessage, error) {
	if !common.IsHexAddress(address) {
		return nil, errors.New("invalid EVM address")
	}
	if !strings.HasPrefix(address, "0x") && !strings.HasPrefix(address, "0X") {
		address = "0x" + address
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api.base+"/addresses/"+address+"?chain=bsc", nil)
	if err != nil {
		return nil, errors.New("could not create Webacy request")
	}
	req.Header.Set("x-api-key", api.key)
	req.Header.Set("Accept", "application/json")
	resp, err := api.client.Do(req)
	if err != nil {
		return nil, errors.New("Webacy request failed or timed out")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusAccepted {
		return nil, errors.New("Webacy assessment is pending; retry later")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Webacy request failed with HTTP status %d", resp.StatusCode)
	}
	body, err := ioutil.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil || len(body) > maxResponseSize {
		return nil, errors.New("could not read Webacy response or response too large")
	}
	var result map[string]json.RawMessage
	if err := json.Unmarshal(body, &result); err != nil || result == nil {
		return nil, errors.New("invalid Webacy response")
	}
	return json.RawMessage(body), nil
}
