package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func getUsers(url string) ([]User, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("GET Request failed: %v\n", err)
	}
	defer resp.Body.Close()

	var users []User
	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&users)
	if err != nil {
		return nil, fmt.Errorf("Invalid json response: %v\n", err)
	}

	return users, nil
}

