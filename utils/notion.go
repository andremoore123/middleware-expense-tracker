package utils

import (
	"io"
	"net/http"
)

func FetchNotionDatabaseExpense(token, databaseID string) ([]byte, error) {
	req, _ := http.NewRequest("GET", "https://api.notion.com/v1/databases/"+databaseID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Notion-Version", "2022-06-28")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func FetchNotionDatabase(token, databaseID string) ([]byte, error) {
	req, _ := http.NewRequest("GET", "https://api.notion.com/v1/databases/"+databaseID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Notion-Version", "2022-06-28")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}
