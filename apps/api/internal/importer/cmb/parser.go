package cmb

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"rsc.io/pdf"
)

type Statement struct {
	Bank        string
	AccountMask string
	PeriodStart string
	PeriodEnd   string
	Items       []Item
}

type Item struct {
	Sequence     int
	Date         string
	Currency     string
	Amount       float64
	Balance      float64
	Summary      string
	Counterparty string
}

var (
	periodPattern          = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})\s*--\s*(\d{4}-\d{2}-\d{2})`)
	accountPattern         = regexp.MustCompile(`\d{4}\*+\d{4}`)
	entryPattern           = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})\s+CNY\s+(-?[0-9,]+\.\d{2})\s+([0-9,]+\.\d{2})\s+(.+)$`)
	creditCardMonthPattern = regexp.MustCompile(`(\d{4})年(\d{2})月`)
	creditCardDatePattern  = regexp.MustCompile(`^\d{4}年\d{2}月\d{2}日$`)
	creditCardEntryPattern = regexp.MustCompile(`^(\d{2}/\d{2})(?:\s+(\d{2}/\d{2}))?\s+(.+?)\s+(-?[0-9,]+\.\d{2})\s+(\d{4})\s+(-?[0-9,]+\.\d{2})(?:\([A-Z]{2}\))?$`)
)

var knownSummaries = []string{
	"朝朝宝转出待清算",
	"朝朝宝转入",
	"信用卡还款",
	"一网通支付",
	"快捷退款",
	"快捷支付",
	"代发工资",
	"账户结息",
	"汇入汇款",
	"转账汇款",
	"申购",
	"赎回",
}

var supportedCreditCardTransactionTypes = map[string]string{
	"消费": "消费",
	"退款": "退款",
}

func ParseFile(path string) (Statement, error) {
	lines, err := extractLines(path)
	if err != nil {
		return Statement{}, err
	}
	return parseStatementLines(lines)
}

func parseStatementLines(lines []string) (Statement, error) {
	if looksLikeCreditCardStatement(lines) {
		return parseCreditCardStatementLines(lines)
	}
	return parseAccountStatementLines(lines)
}

func looksLikeCreditCardStatement(lines []string) bool {
	for _, line := range lines {
		normalizedLine := strings.TrimSpace(line)
		if strings.Contains(normalizedLine, "本期账务明细 Transaction Details") ||
			strings.Contains(normalizedLine, "招商银行信用卡对账单") {
			return true
		}
	}
	return false
}

func parseAccountStatementLines(lines []string) (Statement, error) {
	statement := Statement{Bank: "cmb"}
	detailSectionStarted := false

	for _, line := range lines {
		normalizedLine := strings.TrimSpace(line)
		if normalizedLine == "" {
			continue
		}

		if statement.PeriodStart == "" {
			if matches := periodPattern.FindStringSubmatch(normalizedLine); len(matches) == 3 {
				statement.PeriodStart = matches[1]
				statement.PeriodEnd = matches[2]
				continue
			}
		}

		if statement.AccountMask == "" {
			if accountMask := accountPattern.FindString(normalizedLine); accountMask != "" {
				statement.AccountMask = accountMask
				continue
			}
		}

		if strings.Contains(normalizedLine, "记账日期") && strings.Contains(normalizedLine, "交易摘要") {
			detailSectionStarted = true
			continue
		}
		if !detailSectionStarted {
			continue
		}
		if strings.HasPrefix(normalizedLine, "温馨提示") {
			break
		}
		if normalizedLine == "投资" || normalizedLine == "Date CurrencyTransaction" || normalizedLine == "AmountBalance Transaction Type Counter Party" {
			appendContinuation(&statement.Items, normalizedLine)
			continue
		}
		if strings.HasPrefix(normalizedLine, "1/") || strings.HasPrefix(normalizedLine, "2/") || strings.HasPrefix(normalizedLine, "3/") {
			continue
		}
		if strings.HasPrefix(normalizedLine, "————————————————") {
			continue
		}

		if matches := entryPattern.FindStringSubmatch(normalizedLine); len(matches) == 5 {
			amount, balance, parseErr := parseMoney(matches[2], matches[3])
			if parseErr != nil {
				return Statement{}, parseErr
			}
			summary, counterparty := splitSummary(matches[4])
			statement.Items = append(statement.Items, Item{
				Sequence:     len(statement.Items) + 1,
				Date:         matches[1],
				Currency:     "CNY",
				Amount:       amount,
				Balance:      balance,
				Summary:      summary,
				Counterparty: counterparty,
			})
			continue
		}

		appendContinuation(&statement.Items, normalizedLine)
	}

	if statement.AccountMask == "" || statement.PeriodStart == "" || len(statement.Items) == 0 {
		return Statement{}, fmt.Errorf("unsupported cmb statement layout")
	}

	return statement, nil
}

func parseCreditCardStatementLines(lines []string) (Statement, error) {
	statement := Statement{Bank: "cmb"}
	var detailSectionStarted bool
	var currentTransactionType string
	var statementYear int
	var statementMonth time.Month
	var accountLast4 string

	for index, line := range lines {
		normalizedLine := strings.TrimSpace(line)
		if normalizedLine == "" {
			continue
		}

		if statementYear == 0 || statementMonth == 0 {
			if matches := creditCardMonthPattern.FindStringSubmatch(normalizedLine); len(matches) == 3 {
				year, err := strconv.Atoi(matches[1])
				if err != nil {
					return Statement{}, err
				}
				month, err := strconv.Atoi(matches[2])
				if err != nil {
					return Statement{}, err
				}
				statementYear = year
				statementMonth = time.Month(month)
				statement.PeriodStart, statement.PeriodEnd = monthBounds(year, statementMonth)
			}
		}

		if normalizedLine == "账单日" && index+1 < len(lines) {
			nextLine := strings.TrimSpace(lines[index+1])
			if creditCardDatePattern.MatchString(nextLine) {
				if statementYear == 0 || statementMonth == 0 {
					parsedDate, err := time.Parse("2006年01月02日", nextLine)
					if err != nil {
						return Statement{}, err
					}
					statementYear = parsedDate.Year()
					statementMonth = parsedDate.Month()
					statement.PeriodStart, statement.PeriodEnd = monthBounds(statementYear, statementMonth)
				}
				continue
			}
		}

		if strings.Contains(normalizedLine, "本期账务明细 Transaction Details") {
			detailSectionStarted = true
			continue
		}
		if !detailSectionStarted {
			continue
		}

		if strings.HasPrefix(normalizedLine, "本期应还金额") ||
			strings.HasPrefix(normalizedLine, "New Balance =") ||
			strings.HasPrefix(normalizedLine, "【招商银行信用卡24小时服务热线") ||
			strings.HasPrefix(normalizedLine, "[END]") {
			break
		}
		if normalizedLine == "人民币账户 RMB A/C" ||
			normalizedLine == "交易日 记账日 交易摘要 人民币金额 卡号末四位 交易地金额" ||
			normalizedLine == "Trans" ||
			normalizedLine == "DatePost" ||
			normalizedLine == "DateDescription RMB AmountCard Number" ||
			normalizedLine == "(last 4 digits)Original Trans" ||
			normalizedLine == "Amount" {
			continue
		}

		if IsCreditCardTransactionType(normalizedLine) {
			currentTransactionType = normalizedLine
			continue
		}

		matches := creditCardEntryPattern.FindStringSubmatch(normalizedLine)
		if len(matches) != 7 {
			continue
		}
		if currentTransactionType == "" {
			continue
		}
		if statementYear == 0 || statementMonth == 0 {
			return Statement{}, fmt.Errorf("unsupported cmb statement layout")
		}

		entryDate, err := normalizeCreditCardDate(statementYear, statementMonth, matches[1])
		if err != nil {
			return Statement{}, err
		}
		amount, _, err := parseMoney(matches[4], matches[6])
		if err != nil {
			return Statement{}, err
		}

		accountLast4 = matches[5]
		statement.Items = append(statement.Items, Item{
			Sequence:     len(statement.Items) + 1,
			Date:         entryDate,
			Currency:     "CNY",
			Amount:       amount,
			Summary:      currentTransactionType,
			Counterparty: strings.TrimSpace(matches[3]),
		})
	}

	if statement.AccountMask == "" && accountLast4 != "" {
		statement.AccountMask = "****" + accountLast4
	}
	if statement.AccountMask == "" || statement.PeriodStart == "" || len(statement.Items) == 0 {
		return Statement{}, fmt.Errorf("unsupported cmb statement layout")
	}

	return statement, nil
}

func extractLines(path string) ([]string, error) {
	reader, err := pdf.Open(path)
	if err == nil {
		if lines, extractErr := extractLinesWithPDFReader(reader); extractErr == nil && len(lines) > 0 {
			return lines, nil
		}
	}

	return extractLinesWithPython(path)
}

func extractLinesWithPDFReader(reader *pdf.Reader) (_ []string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("pdf text extraction failed: %v", recovered)
		}
	}()

	var lines []string

	for pageNumber := 1; pageNumber <= reader.NumPage(); pageNumber++ {
		content := reader.Page(pageNumber).Content()
		groups := groupTextByLine(content.Text)
		for _, group := range groups {
			lines = append(lines, renderLine(group))
		}
	}

	return lines, nil
}

func extractLinesWithPython(path string) ([]string, error) {
	script := `
import json
import sys
from PyPDF2 import PdfReader

reader = PdfReader(sys.argv[1])
pages = []
for page in reader.pages:
    pages.append(page.extract_text() or "")
print(json.dumps(pages, ensure_ascii=False))
`
	pythonPath := resolvePythonPath()
	output, err := exec.Command(pythonPath, "-c", script, path).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("fallback pdf extraction failed: %w: %s", err, strings.TrimSpace(string(output)))
	}

	var pages []string
	if err := json.Unmarshal(output, &pages); err != nil {
		return nil, err
	}

	var lines []string
	for _, page := range pages {
		for _, line := range strings.Split(page, "\n") {
			lines = append(lines, strings.TrimSpace(line))
		}
	}
	return lines, nil
}

func resolvePythonPath() string {
	candidates := []string{
		"/opt/anaconda3/bin/python3",
		"python3",
	}

	for _, candidate := range candidates {
		if strings.Contains(candidate, "/") {
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
			continue
		}

		if resolved, err := exec.LookPath(candidate); err == nil {
			return resolved
		}
	}

	return "python3"
}

func groupTextByLine(texts []pdf.Text) [][]pdf.Text {
	if len(texts) == 0 {
		return nil
	}

	sorted := append([]pdf.Text(nil), texts...)
	sort.Sort(pdf.TextVertical(sorted))

	var groups [][]pdf.Text
	for _, text := range sorted {
		if len(groups) == 0 {
			groups = append(groups, []pdf.Text{text})
			continue
		}

		lastGroup := groups[len(groups)-1]
		if abs(lastGroup[0].Y-text.Y) <= 1.5 {
			groups[len(groups)-1] = append(lastGroup, text)
			continue
		}

		groups = append(groups, []pdf.Text{text})
	}

	return groups
}

func renderLine(line []pdf.Text) string {
	sorted := append([]pdf.Text(nil), line...)
	sort.Sort(pdf.TextHorizontal(sorted))

	var builder strings.Builder
	var previous *pdf.Text
	for index := range sorted {
		current := sorted[index]
		if previous != nil {
			gap := current.X - (previous.X + previous.W)
			if gap > 2.5 {
				builder.WriteByte(' ')
			}
		}
		builder.WriteString(current.S)
		previous = &current
	}

	return strings.TrimSpace(builder.String())
}

func appendContinuation(items *[]Item, value string) {
	if len(*items) == 0 {
		return
	}
	lastIndex := len(*items) - 1
	last := (*items)[lastIndex]
	if last.Counterparty == "" {
		last.Counterparty = strings.TrimSpace(value)
	} else {
		last.Counterparty = strings.TrimSpace(last.Counterparty + value)
	}
	(*items)[lastIndex] = last
}

func splitSummary(value string) (string, string) {
	for _, summary := range knownSummaries {
		if strings.HasPrefix(value, summary) {
			return summary, strings.TrimSpace(strings.TrimPrefix(value, summary))
		}
	}
	return value, ""
}

func parseMoney(amountRaw string, balanceRaw string) (float64, float64, error) {
	var amount float64
	var balance float64
	if _, err := fmt.Sscanf(strings.ReplaceAll(amountRaw, ",", ""), "%f", &amount); err != nil {
		return 0, 0, err
	}
	if _, err := fmt.Sscanf(strings.ReplaceAll(balanceRaw, ",", ""), "%f", &balance); err != nil {
		return 0, 0, err
	}
	return amount, balance, nil
}

func abs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}

func monthBounds(year int, month time.Month) (string, string) {
	start := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, -1)
	return start.Format("2006-01-02"), end.Format("2006-01-02")
}

func normalizeCreditCardDate(statementYear int, statementMonth time.Month, raw string) (string, error) {
	parts := strings.Split(raw, "/")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid credit card date: %s", raw)
	}

	month, err := strconv.Atoi(parts[0])
	if err != nil {
		return "", err
	}
	day, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", err
	}

	year := statementYear
	if time.Month(month) > statementMonth {
		year--
	}

	date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return date.Format("2006-01-02"), nil
}

func IsCreditCardTransactionType(value string) bool {
	if value == "" {
		return false
	}
	if strings.ContainsAny(value, "0123456789/.-") {
		return false
	}
	return len([]rune(value)) <= 6
}

func IsSupportedCreditCardTransactionType(value string) bool {
	_, ok := supportedCreditCardTransactionTypes[value]
	return ok
}
