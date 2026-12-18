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

// func (fe FileEngine) ProcessFiles(files []string, channel chan domain.SalesTransactionsReport) {
// 	report := domain.NewSalesTransactionsReport()

// 	for _, file := range files {
// 		fe.processFile(file, &report)
// 	}

// 	channel <- report
// }

func (fe FileEngine) ProcessFile(reportsChannel chan domain.SalesTransactionsReport, filesChannel chan string) {
	for file := range filesChannel {
		report := domain.NewSalesTransactionsReport()
		lineCount := 0
		fp, err := os.Open(file)
		if err != nil {
			log.Fatal("Error reading the csv file.")
		}

		csvReader := csv.NewReader(fp)
		report.FilesProcessed = 1

		for {
			line, err := csvReader.Read()
			lineCount++

			if lineCount == 1 {
				continue
			}

			if err != nil {
				fp.Close()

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

		reportsChannel <- report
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

func (fe FileEngine) AggregateResults(reportsChannel <-chan domain.SalesTransactionsReport) domain.SalesTransactionsReport {
	aggregatedResult := domain.NewSalesTransactionsReport()

	for report := range reportsChannel {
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
