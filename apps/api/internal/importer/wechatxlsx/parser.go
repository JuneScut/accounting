package wechatxlsx

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Statement struct {
	Bank        string
	PeriodStart string
	PeriodEnd   string
	Items       []Item
}

type Item struct {
	Sequence      int
	OccurredAt    time.Time
	Date          string
	Type          string
	Counterparty  string
	Product       string
	Direction     string
	Amount        float64
	PaymentMethod string
	Status        string
	TransactionID string
	MerchantID    string
	Remark        string
}

var (
	expectedHeaders = []string{
		"交易时间",
		"交易类型",
		"交易对方",
		"商品",
		"收/支",
		"金额(元)",
		"支付方式",
		"当前状态",
		"交易单号",
		"商户单号",
		"备注",
	}
	periodPattern = regexp.MustCompile(`起始时间：\[(\d{4}-\d{2}-\d{2}) [^\]]+\] 终止时间：\[(\d{4}-\d{2}-\d{2}) [^\]]+\]`)
)

func ParseFile(path string) (Statement, error) {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return Statement{}, err
	}
	defer reader.Close()

	sharedStrings, err := readSharedStrings(reader.File)
	if err != nil {
		return Statement{}, err
	}

	rows, err := readSheetRows(reader.File, "xl/worksheets/sheet1.xml", sharedStrings)
	if err != nil {
		return Statement{}, err
	}

	return parseWorksheetRows(rows)
}

func parseWorksheetRows(rows [][]string) (Statement, error) {
	headerIndex := findHeaderRow(rows)
	if headerIndex == -1 {
		return Statement{}, errors.New("unsupported wechat statement layout")
	}

	statement := Statement{Bank: "wechat"}
	if start, end, ok := extractPeriod(rows[:headerIndex]); ok {
		statement.PeriodStart = start
		statement.PeriodEnd = end
	}

	columns := buildColumnIndex(rows[headerIndex])
	for _, row := range rows[headerIndex+1:] {
		item, ok, err := parseItemRow(row, columns)
		if err != nil {
			return Statement{}, err
		}
		if !ok {
			continue
		}
		item.Sequence = len(statement.Items) + 1
		statement.Items = append(statement.Items, item)
	}

	if statement.PeriodStart == "" || statement.PeriodEnd == "" || len(statement.Items) == 0 {
		return Statement{}, errors.New("unsupported wechat statement layout")
	}

	return statement, nil
}

func parseItemRow(row []string, columns map[string]int) (Item, bool, error) {
	transactionTime := valueAt(row, columns, "交易时间")
	transactionType := valueAt(row, columns, "交易类型")
	transactionID := valueAt(row, columns, "交易单号")
	if transactionTime == "" || transactionType == "" || transactionID == "" {
		return Item{}, false, nil
	}

	occurredAt, err := parseExcelDateTime(transactionTime)
	if err != nil {
		return Item{}, false, fmt.Errorf("parse transaction time %q: %w", transactionTime, err)
	}

	amount, err := strconv.ParseFloat(strings.ReplaceAll(valueAt(row, columns, "金额(元)"), ",", ""), 64)
	if err != nil {
		return Item{}, false, fmt.Errorf("parse amount: %w", err)
	}

	direction := normalizeSlashValue(valueAt(row, columns, "收/支"))
	if direction == "" {
		direction = inferDirection(transactionType)
	}

	return Item{
		OccurredAt:    occurredAt,
		Date:          occurredAt.Format("2006-01-02"),
		Type:          transactionType,
		Counterparty:  normalizeSlashValue(valueAt(row, columns, "交易对方")),
		Product:       normalizeSlashValue(valueAt(row, columns, "商品")),
		Direction:     direction,
		Amount:        amount,
		PaymentMethod: normalizeSlashValue(valueAt(row, columns, "支付方式")),
		Status:        normalizeSlashValue(valueAt(row, columns, "当前状态")),
		TransactionID: transactionID,
		MerchantID:    normalizeSlashValue(valueAt(row, columns, "商户单号")),
		Remark:        normalizeSlashValue(valueAt(row, columns, "备注")),
	}, true, nil
}

func findHeaderRow(rows [][]string) int {
	for rowIndex, row := range rows {
		columns := buildColumnIndex(row)
		matched := true
		for _, header := range expectedHeaders {
			if _, ok := columns[header]; !ok {
				matched = false
				break
			}
		}
		if matched {
			return rowIndex
		}
	}
	return -1
}

func extractPeriod(rows [][]string) (string, string, bool) {
	for _, row := range rows {
		for _, cell := range row {
			match := periodPattern.FindStringSubmatch(cell)
			if len(match) == 3 {
				return match[1], match[2], true
			}
		}
	}
	return "", "", false
}

func buildColumnIndex(row []string) map[string]int {
	columns := make(map[string]int, len(row))
	for index, value := range row {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		columns[trimmed] = index
	}
	return columns
}

func valueAt(row []string, columns map[string]int, key string) string {
	index, ok := columns[key]
	if !ok || index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}

func normalizeSlashValue(value string) string {
	if strings.TrimSpace(value) == "/" {
		return ""
	}
	return strings.TrimSpace(value)
}

func inferDirection(transactionType string) string {
	switch {
	case strings.Contains(transactionType, "零钱通"):
		return "中性交易"
	case strings.Contains(transactionType, "信用卡还款"):
		return "中性交易"
	case strings.Contains(transactionType, "提现"):
		return "中性交易"
	case strings.Contains(transactionType, "充值"):
		return "中性交易"
	default:
		return ""
	}
}

func parseExcelDateTime(raw string) (time.Time, error) {
	serial, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return time.Time{}, err
	}

	base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	days := int(math.Floor(serial))
	fraction := serial - float64(days)
	return base.AddDate(0, 0, days).Add(time.Duration(fraction * float64(24*time.Hour))), nil
}

func readSharedStrings(files []*zip.File) ([]string, error) {
	file, err := openZipFile(files, "xl/sharedStrings.xml")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var sst sharedStringTable
	if err := xml.NewDecoder(file).Decode(&sst); err != nil {
		return nil, err
	}

	stringsTable := make([]string, 0, len(sst.Items))
	for _, item := range sst.Items {
		if len(item.Runs) == 0 {
			stringsTable = append(stringsTable, item.Text)
			continue
		}

		var builder strings.Builder
		for _, run := range item.Runs {
			builder.WriteString(run.Text)
		}
		stringsTable = append(stringsTable, builder.String())
	}

	return stringsTable, nil
}

func readSheetRows(files []*zip.File, path string, sharedStrings []string) ([][]string, error) {
	file, err := openZipFile(files, path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var sheet worksheet
	if err := xml.NewDecoder(file).Decode(&sheet); err != nil {
		return nil, err
	}

	rows := make([][]string, 0, len(sheet.SheetData.Rows))
	for _, row := range sheet.SheetData.Rows {
		parsed := make([]string, 0, len(row.Cells))
		for _, cell := range row.Cells {
			index := cellRefToIndex(cell.Ref)
			for len(parsed) <= index {
				parsed = append(parsed, "")
			}

			value, err := cellValue(cell, sharedStrings)
			if err != nil {
				return nil, err
			}
			parsed[index] = value
		}
		rows = append(rows, parsed)
	}

	return rows, nil
}

func cellValue(cell sheetCell, sharedStrings []string) (string, error) {
	if cell.Type == "s" {
		if cell.Value == "" {
			return "", nil
		}
		index, err := strconv.Atoi(strings.TrimSpace(cell.Value))
		if err != nil {
			return "", err
		}
		if index < 0 || index >= len(sharedStrings) {
			return "", fmt.Errorf("shared string index out of range: %d", index)
		}
		return sharedStrings[index], nil
	}

	if cell.Type == "inlineStr" {
		return cell.InlineString.Text, nil
	}

	return strings.TrimSpace(cell.Value), nil
}

func cellRefToIndex(ref string) int {
	ref = strings.TrimSpace(ref)
	column := 0
	for _, char := range ref {
		if char < 'A' || char > 'Z' {
			break
		}
		column = column*26 + int(char-'A'+1)
	}
	if column == 0 {
		return 0
	}
	return column - 1
}

func openZipFile(files []*zip.File, path string) (io.ReadCloser, error) {
	for _, file := range files {
		if file.Name == path {
			return file.Open()
		}
	}
	return nil, fmt.Errorf("missing xlsx entry %q", path)
}

type sharedStringTable struct {
	Items []sharedStringItem `xml:"si"`
}

type sharedStringItem struct {
	Text string            `xml:"t"`
	Runs []sharedStringRun `xml:"r"`
}

type sharedStringRun struct {
	Text string `xml:"t"`
}

type worksheet struct {
	SheetData worksheetSheetData `xml:"sheetData"`
}

type worksheetSheetData struct {
	Rows []worksheetRow `xml:"row"`
}

type worksheetRow struct {
	Cells []sheetCell `xml:"c"`
}

type sheetCell struct {
	Ref          string           `xml:"r,attr"`
	Type         string           `xml:"t,attr"`
	Value        string           `xml:"v"`
	InlineString cellInlineString `xml:"is"`
}

type cellInlineString struct {
	Text string `xml:"t"`
}
