package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func createUser(url, apiKey string, data User) (User, error) {
	userData, err := json.Marshal(data)
	if err != nil {
		return User{}, fmt.Errorf("Error marshaling user data: %s\n", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(userData))
	if err != nil {
		return User{}, fmt.Errorf("Error creating a request: %s\n", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return User{}, fmt.Errorf("Error creating a request: %s\n", err)
	}
	defer resp.Body.Close()

	var createdUser User
	decocder := json.NewDecoder(resp.Body)
	err = decocder.Decode(&createdUser)
	if err != nil {
		return User{}, fmt.Errorf("Error in decoding the response: %s\n", err)
	}

	return createdUser, nil
}

