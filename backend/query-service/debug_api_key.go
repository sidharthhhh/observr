package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	// 1. Login
	loginReq := map[string]string{
		"email":    "admin@gmail.com",
		"password": "admin@123",
	}
	jsonData, _ := json.Marshal(loginReq)
	resp, err := http.Post("http://localhost:8081/api/v1/auth/login", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Login failed:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		fmt.Println("Login error:", resp.Status, string(body))
		return
	}

	var loginResp struct {
		Token string `json:"token"`
	}
	json.NewDecoder(resp.Body).Decode(&loginResp)
	fmt.Println("Got Token")

	// 2. Get Organization
	client := &http.Client{}
	req, _ := http.NewRequest("GET", "http://localhost:8081/api/v1/admin/organization", nil)
	req.Header.Set("Authorization", "Bearer "+loginResp.Token)

	resp, err = client.Do(req)
	if err != nil {
		fmt.Println("Request failed:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("Organization Response:", string(body))
}
