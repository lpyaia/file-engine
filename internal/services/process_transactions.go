package services

import (
	"encoding/csv"
	"io"
	"log"
	"os"
	"strconv"

	"github.com/lpyaia/file-engine/internal/domain"
)

type FileEngine struct{}

func (fe FileEngine) ProcessFiles(files []string, channel chan domain.SalesTransactionsReport) {
	report := domain.NewSalesTransactionsReport()

	for _, file := range files {
		fe.processFile(file, &report)
	}

	channel <- report
}

func (fe FileEngine) processFile(file string, report *domain.SalesTransactionsReport) {
	lineCount := 0
	fp, err := os.Open(file)
	if err != nil {
		log.Fatal("Error reading the csv file.")
	}

	defer fp.Close()

	csvReader := csv.NewReader(fp)

	report.FilesProcessed++

	for {
		line, err := csvReader.Read()
		lineCount++

		if lineCount == 1 {
			continue
		}

		if err != nil {
			if err == io.EOF {
				break
			}

			log.Fatal("Error reading the csv file.")
		}

		saleTransaction := convertCsvLineToSaleTransaction(line)

		report.TotalTransactions++
		report.TotalRevenueCents += saleTransaction.AmountCents
		report.RevenueByCategory[saleTransaction.Category] += saleTransaction.AmountCents
	}
}

func convertCsvLineToSaleTransaction(line []string) domain.SaleTransaction {
	id, _ := strconv.ParseInt(line[0], 10, 64)
	amountInCents, _ := strconv.ParseInt(line[2], 10, 64)

	return domain.SaleTransaction{
		TransactionID: id,
		Category:      domain.SalesTransactionCategory(line[1]),
		AmountCents:   amountInCents,
	}
}

func (fe FileEngine) AggregateResults(reports []domain.SalesTransactionsReport) domain.SalesTransactionsReport {
	aggregatedResult := domain.NewSalesTransactionsReport()

	for _, report := range reports {
		aggregatedResult.FilesProcessed += report.FilesProcessed
		aggregatedResult.TotalTransactions += report.TotalTransactions
		aggregatedResult.TotalRevenueCents += report.TotalRevenueCents

		for key, value := range report.RevenueByCategory {
			if _, ok := aggregatedResult.RevenueByCategory[key]; !ok {
				aggregatedResult.RevenueByCategory[key] = value
			} else {
				aggregatedResult.RevenueByCategory[key] += value
			}
		}
	}

	return aggregatedResult
}
