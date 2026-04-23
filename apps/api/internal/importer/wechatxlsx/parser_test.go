package wechatxlsx

import (
	"path/filepath"
	"testing"
)

func TestParseFileExtractsMetadataAndMixedTransactionRows(t *testing.T) {
	statement, err := ParseFile(filepath.Join("..", "..", "..", "testdata", "wechat-pay-statement-sample.xlsx"))
	if err != nil {
		t.Fatalf("parse file: %v", err)
	}

	if statement.Bank != "wechat" {
		t.Fatalf("expected bank wechat, got %q", statement.Bank)
	}
	if statement.PeriodStart != "2026-01-18" || statement.PeriodEnd != "2026-04-18" {
		t.Fatalf("unexpected statement period: %s - %s", statement.PeriodStart, statement.PeriodEnd)
	}
	if len(statement.Items) < 200 {
		t.Fatalf("expected at least 200 statement items, got %d", len(statement.Items))
	}

	var hasExpense bool
	var hasIncome bool
	var hasNeutral bool

	for _, item := range statement.Items {
		switch item.Direction {
		case "支出":
			hasExpense = true
		case "收入":
			hasIncome = true
		case "中性交易":
			hasNeutral = true
		}
		if item.TransactionID == "" {
			t.Fatalf("expected transaction id for row %+v", item)
		}
	}

	if !hasExpense || !hasIncome || !hasNeutral {
		t.Fatalf("expected mixed direction rows, got expense=%v income=%v neutral=%v", hasExpense, hasIncome, hasNeutral)
	}

	first := statement.Items[0]
	if first.Date != "2026-04-18" {
		t.Fatalf("expected first parsed item date 2026-04-18, got %q", first.Date)
	}
	if first.Type != "商户消费" {
		t.Fatalf("expected first parsed item type 商户消费, got %q", first.Type)
	}
	if first.Counterparty != "美团" {
		t.Fatalf("expected first parsed item counterparty 美团, got %q", first.Counterparty)
	}
}

func TestParseWorksheetRowsRejectsUnexpectedHeaderLayout(t *testing.T) {
	if _, err := parseWorksheetRows([][]string{
		{"不是", "微信", "账单"},
		{"1", "2", "3"},
	}); err == nil {
		t.Fatal("expected unsupported header error")
	}
}
