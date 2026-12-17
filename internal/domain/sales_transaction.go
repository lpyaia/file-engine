package domain

type SalesTransactionCategory string

const (
	Electronics SalesTransactionCategory = "electronics"
	Clothing    SalesTransactionCategory = "clothing"
	Books       SalesTransactionCategory = "books"
	Food        SalesTransactionCategory = "food"
	Groceries   SalesTransactionCategory = "groceries"
	Home        SalesTransactionCategory = "home"
	Sports      SalesTransactionCategory = "sports"
)

type SaleTransaction struct {
	TransactionID int64
	Category      SalesTransactionCategory
	AmountCents   int64
}

func NewSaleTransaction(
	transactionID int64,
	category SalesTransactionCategory,
	amountCents int64,
) SaleTransaction {
	return SaleTransaction{
		TransactionID: transactionID,
		Category:      category,
		AmountCents:   amountCents,
	}
}

type SalesTransactionsReport struct {
	FilesProcessed    int                                `json:"filesProcessed"`
	TotalTransactions int                                `json:"totalTransactions"`
	TotalRevenueCents int64                              `json:"totalRevenueCents"`
	RevenueByCategory map[SalesTransactionCategory]int64 `json:"revenueByCategory"`
}

func NewSalesTransactionsReport() SalesTransactionsReport {
	return SalesTransactionsReport{
		FilesProcessed:    0,
		TotalTransactions: 0,
		TotalRevenueCents: 0,
		RevenueByCategory: make(map[SalesTransactionCategory]int64),
	}
}
