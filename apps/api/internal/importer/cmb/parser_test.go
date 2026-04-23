package cmb

import (
	"path/filepath"
	"testing"
)

func TestParseFileExtractsMetadataAndTransactions(t *testing.T) {
	statement, err := ParseFile(filepath.Join("..", "..", "..", "testdata", "cmb-statement-sample.pdf"))
	if err != nil {
		t.Fatalf("parse file: %v", err)
	}

	if statement.Bank != "cmb" {
		t.Fatalf("expected bank cmb, got %q", statement.Bank)
	}
	if statement.AccountMask != "6214********5823" {
		t.Fatalf("expected masked account number, got %q", statement.AccountMask)
	}
	if statement.PeriodStart != "2026-03-01" || statement.PeriodEnd != "2026-03-31" {
		t.Fatalf("unexpected statement period: %s - %s", statement.PeriodStart, statement.PeriodEnd)
	}
	if len(statement.Items) < 30 {
		t.Fatalf("expected at least 30 statement items, got %d", len(statement.Items))
	}

	first := statement.Items[1]
	if first.Date != "2026-03-01" {
		t.Fatalf("expected first parsed item date 2026-03-01, got %q", first.Date)
	}
	if first.Summary != "快捷支付" {
		t.Fatalf("expected first parsed item summary 快捷支付, got %q", first.Summary)
	}
	if first.Counterparty != "深圳市福田区莲花街道叶客八刀汤客" {
		t.Fatalf("expected merged counterparty, got %q", first.Counterparty)
	}
}

func TestParseStatementLinesRetainsUnsupportedCreditCardTransactionTypes(t *testing.T) {
	statement, err := parseStatementLines([]string{
		"招商银行信用卡对账单（个人消费卡账户 2026年03月）（补）",
		"账单日",
		"2026年03月18日",
		"本期账务明细 Transaction Details",
		"人民币账户 RMB A/C",
		"交易日 记账日 交易摘要 人民币金额 卡号末四位 交易地金额",
		"还款",
		"03/04  手机银行还款 -8,059.67 7783 -8,059.67",
		"退款",
		"03/09  03/10  支付宝-耐克商业（中国）有限公司 -1,871.40 7783 -1,871.40(CN)",
		"消费",
		"03/09  03/10  支付宝-杭州星界品牌运营管理有限公司 303.00 7783 303.00(CN)",
		"03/10  03/11  支付宝-浙江天猫供应链管理有限公司 13.94 7783 13.94(CN)",
	})
	if err != nil {
		t.Fatalf("parse statement lines: %v", err)
	}

	if statement.AccountMask != "****7783" {
		t.Fatalf("expected masked card number ****7783, got %q", statement.AccountMask)
	}
	if statement.PeriodStart != "2026-03-01" || statement.PeriodEnd != "2026-03-31" {
		t.Fatalf("unexpected statement period: %s - %s", statement.PeriodStart, statement.PeriodEnd)
	}
	if len(statement.Items) != 4 {
		t.Fatalf("expected 4 parsed credit card items including unsupported types, got %d", len(statement.Items))
	}

	if statement.Items[0].Summary != "还款" {
		t.Fatalf("expected first retained item summary 还款, got %q", statement.Items[0].Summary)
	}
	if statement.Items[0].Counterparty != "手机银行还款" {
		t.Fatalf("expected repayment counterparty to be preserved, got %q", statement.Items[0].Counterparty)
	}
	if statement.Items[1].Summary != "退款" {
		t.Fatalf("expected refund item summary 退款, got %q", statement.Items[1].Summary)
	}
	if statement.Items[2].Summary != "消费" {
		t.Fatalf("expected expense item summary 消费, got %q", statement.Items[2].Summary)
	}
	if statement.Items[2].Date != "2026-03-09" {
		t.Fatalf("expected normalized transaction date 2026-03-09, got %q", statement.Items[2].Date)
	}
}
