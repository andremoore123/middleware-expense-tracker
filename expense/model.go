package expense

type Expense struct {
	Title  string `json:"title"`
	Amount int    `json:"amount"`
	Date   string `json:"date"`
}

type ExpenseTypeProperty struct {
	PaymentMethod []ExpensePaymentMethodItem `json:"payment_method"`
	ExpenseType   []ExpenseTypeItem          `json:"expense_type"`
}

type ExpenseTypeItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type ExpensePaymentMethodItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}
