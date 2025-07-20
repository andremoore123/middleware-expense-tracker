package expense

import (
	"encoding/json"
	"expanse-tracker/response"
	"expanse-tracker/utils"
	"fmt"
	"log"
)

func GetExpenseConfigFromNotion(token, dbID string) (response.StandardResponse[ExpenseTypeProperty], error) {
	var dbResp response.NotionDatabaseResponse

	raw, err := utils.FetchNotionDatabase(token, dbID)
	if err != nil {
		return response.StandardResponse[ExpenseTypeProperty]{}, fmt.Errorf("failed to fetch Notion database: %w", err)
	}

	err = json.Unmarshal(raw, &dbResp)
	if err != nil {
		return response.StandardResponse[ExpenseTypeProperty]{}, fmt.Errorf("failed to parse Notion response: %w", err)
	}

	result := TransformResponseTypePropertyToExpenseTypeProperty(dbResp.Properties)

	return response.Success(result), nil
}

func GetExpenseTypeFromNotion(token, dbID string) (response.StandardResponse[[]ExpenseTypeItem], error) {
	var dbResp response.NotionDatabaseResponse

	raw, err := utils.FetchNotionDatabase(token, dbID)
	if err != nil {
		return response.StandardResponse[[]ExpenseTypeItem]{}, fmt.Errorf("failed to fetch Notion database: %w", err)
	}

	err = json.Unmarshal(raw, &dbResp)
	if err != nil {
		return response.StandardResponse[[]ExpenseTypeItem]{}, fmt.Errorf("failed to parse Notion response: %w", err)
	}

	result := TransformExpenseTypeToItemList(dbResp.Properties.ExpenseType)
	return response.Success(result), nil
}

func GetExpensesFromNotion(token, dbID string) ([]Expense, error) {
	raw, err := utils.FetchNotionDatabase(token, dbID)

	if err != nil {
		return nil, err
	}

	log.Println("Raw Notion Response:")
	log.Println(string(raw))

	var notionResp map[string]interface{}
	json.Unmarshal(raw, &notionResp)

	return TransformNotionToExpenses(notionResp)
}
