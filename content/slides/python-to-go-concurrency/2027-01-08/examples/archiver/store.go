package main

import (
	"bytes"
	"fmt"
	"net/http"
	"time"
)

// The S3-compatible bucket, set from -s3. Plain PUTs, no auth: local fake only.
var bucket string

// Reuse connections to S3 instead of opening one per upload.
var client = &http.Client{
	Timeout:   5 * time.Second,
	Transport: &http.Transport{MaxIdleConnsPerHost: 256},
}

func upload(key string, body []byte) error {
	resp, err := client.Post(bucket+"/"+key, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("put %s: %s", key, resp.Status)
	}
	return nil
}
