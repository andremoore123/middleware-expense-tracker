package response

type NotionDatabaseResponse struct {
	Object     string                   `json:"object"`
	ID         string                   `json:"id"`
	Properties NotionDatabaseProperties `json:"properties"`
	Title      []RichTextObject         `json:"title"`
}

type NotionDatabaseProperties struct {
	ExpenseType     ExpenseTypeProperty   `json:"Expense Type"`
	TransferStatus  SelectPropertyWrapper `json:"Transfer Status"`
	TransactionType SelectPropertyWrapper `json:"Transaction Type"`
	PaymentMethod   SelectPropertyWrapper `json:"Payment Method"`
	Wallet          SelectPropertyWrapper `json:"Wallet"`
}

type ExpenseTypeProperty struct {
	ID     string        `json:"id"`
	Name   string        `json:"name"` // e.g. "Expense Type"
	Type   string        `json:"type"` // e.g. "select"
	Select SelectOptions `json:"select"`
}

type SelectOptions struct {
	Options []OptionItem `json:"options"`
}

type OptionItem struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Color       string  `json:"color"`
	Description *string `json:"description"` // bisa null
}

type SelectPropertyWrapper struct {
	ID     string        `json:"id"`
	Name   string        `json:"name"`
	Type   string        `json:"type"`   // biasanya "select" atau "multi_select"
	Select SelectOptions `json:"select"` // sama seperti ExpenseType
}

type RichTextObject struct {
	Type        string       `json:"type"`
	Text        *TextContent `json:"text,omitempty"`
	PlainText   string       `json:"plain_text"`
	Href        *string      `json:"href"`
	Annotations Annotations  `json:"annotations"`
}

type TextContent struct {
	Content string  `json:"content"`
	Link    *string `json:"link"`
}

type Annotations struct {
	Bold          bool `json:"bold"`
	Italic        bool `json:"italic"`
	Strikethrough bool `json:"strikethrough"`
	Underline     bool `json:"underline"`
	Code          bool `json:"code"`
}
