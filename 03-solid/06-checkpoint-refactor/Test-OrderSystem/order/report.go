package order

import "fmt"

type OrderReader interface {
	GetAllOrders() []Order
}

type reportService struct {
	orderReader OrderReader
}

func NewReportService(orderReader OrderReader) *reportService {
	return &reportService{
		orderReader: orderReader,
	}
}

func (s *reportService) GenerateReport(reportType ReportType) (string, error) {
	orders := s.orderReader.GetAllOrders()

	switch reportType {
	case ReportSummary:
		return getSummaryReport(orders), nil
	case ReportItems:
		return getItemsReport(orders), nil
	default:
		return "", fmt.Errorf("unknown report type: %s", reportType)
	}
}

// Helpers

func getSummaryReport(orders []Order) string {
	var totalRevenue float64
	var totalOrders int

	for _, order := range orders {
		if order.Status != StatusCancelled {
			totalRevenue += order.FinalTotal
			totalOrders++
		}
	}

	return fmt.Sprintf("Total Orders: %d, Revenue: $%.2f", totalOrders, totalRevenue)
}

func getItemsReport(orders []Order) string {
	itemCount := make(map[string]int)
	for _, order := range orders {
		if order.Status != StatusCancelled {
			for _, item := range order.Items {
				itemCount[item.Name] += item.Quantity
			}
		}
	}

	result := "Item Sales:\n"
	for name, count := range itemCount {
		result += fmt.Sprintf("  %s: %d\n", name, count)
	}
	return result
}
