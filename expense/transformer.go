package expense

import (
	"expanse-tracker/response"
)

func TransformResponseTypePropertyToExpenseTypeProperty(prop response.NotionDatabaseProperties) ExpenseTypeProperty {
	return ExpenseTypeProperty{
		PaymentMethod: TransformExpenssePaymentMethodToItemList(prop.PaymentMethod),
		ExpenseType:   TransformExpenseTypeToItemList(prop.ExpenseType),
	}
}

func TransformExpenseTypeToItemList(prop response.ExpenseTypeProperty) []ExpenseTypeItem {
	result := make([]ExpenseTypeItem, 0)
	for _, option := range prop.Select.Options {
		result = append(result, ExpenseTypeItem{
			ID:   option.ID,
			Name: option.Name,
			Type: prop.Name, // biasanya "Expense Type"
		})
	}

	return result
}

func TransformExpenssePaymentMethodToItemList(prop response.SelectPropertyWrapper) []ExpensePaymentMethodItem {
	result := make([]ExpensePaymentMethodItem, 0)
	for _, option := range prop.Select.Options {
		result = append(result, ExpensePaymentMethodItem{
			ID:   option.ID,
			Name: option.Name,
			Type: prop.Name, // biasanya "Payment Method"
		})
	}

	return result
}

func TransformNotionToExpenses(raw map[string]interface{}) ([]Expense, error) {
	var result []Expense

	items := raw["results"].([]interface{})
	for _, item := range items {
		prop := item.(map[string]interface{})["properties"].(map[string]interface{})

		title := ""
		if titles, ok := prop["Name"].(map[string]interface{})["title"].([]interface{}); ok && len(titles) > 0 {
			title = titles[0].(map[string]interface{})["text"].(map[string]interface{})["content"].(string)
		}

		amount := 0
		if num, ok := prop["Amount"].(map[string]interface{})["number"].(float64); ok {
			amount = int(num)
		}

		date := ""
		if dateMap, ok := prop["Date"].(map[string]interface{})["date"].(map[string]interface{}); ok {
			date = dateMap["start"].(string)
		}

		result = append(result, Expense{
			Title:  title,
			Amount: amount,
			Date:   date,
		})
	}

	return result, nil
}
