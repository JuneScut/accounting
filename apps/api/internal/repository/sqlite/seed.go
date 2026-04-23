package sqlite

import (
	"database/sql"
	"strings"
)

type seedCategory struct {
	Name     string
	Type     string
	Children []string
}

var defaultCategorySeeds = []seedCategory{
	{
		Name: "餐饮",
		Type: "expense",
		Children: []string{
			"餐饮",
			"餐饮-三餐",
			"餐饮-零食",
			"餐饮-水果",
			"餐饮-买菜",
			"餐饮-奶茶",
			"餐饮-咖啡",
		},
	},
	{
		Name: "购物",
		Type: "expense",
		Children: []string{
			"购物-日常",
			"购物-家居",
			"购物-网购",
		},
	},
	{
		Name:     "服饰",
		Type:     "expense",
		Children: []string{"服饰-上衣", "服饰-鞋靴", "服饰-配件"},
	},
	{
		Name:     "日用",
		Type:     "expense",
		Children: []string{"日用-清洁", "日用-纸品", "日用-收纳"},
	},
	{
		Name:     "数码",
		Type:     "expense",
		Children: []string{"数码-配件", "数码-设备"},
	},
	{
		Name:     "美妆",
		Type:     "expense",
		Children: []string{"美妆-护肤", "美妆-彩妆"},
	},
	{
		Name:     "交通",
		Type:     "expense",
		Children: []string{"交通-地铁", "交通-打车", "交通-油费"},
	},
	{
		Name:     "人情",
		Type:     "expense",
		Children: []string{"人情-礼物", "人情-请客", "人情-红包"},
	},
	{
		Name:     "医疗",
		Type:     "expense",
		Children: []string{"医疗-门诊", "医疗-药品"},
	},
	{
		Name:     "运动",
		Type:     "expense",
		Children: []string{"运动-健身", "运动-装备"},
	},
	{
		Name:     "学习",
		Type:     "expense",
		Children: []string{"学习-书籍", "学习-课程"},
	},
	{
		Name:     "办公",
		Type:     "expense",
		Children: []string{"办公-文具", "办公-服务"},
	},
	{
		Name:     "工资",
		Type:     "income",
		Children: []string{"工资-基本工资", "工资-绩效", "工资-补贴"},
	},
	{
		Name:     "奖金",
		Type:     "income",
		Children: []string{"奖金-年终奖", "奖金-项目奖", "奖金-提成"},
	},
	{
		Name:     "红包",
		Type:     "income",
		Children: []string{"红包-微信红包", "红包-支付宝红包", "红包-礼金"},
	},
	{
		Name:     "报销入账",
		Type:     "income",
		Children: []string{"报销入账-差旅报销", "报销入账-办公报销", "报销入账-餐饮报销"},
	},
	{
		Name:     "转账收入",
		Type:     "income",
		Children: []string{"转账收入-他人转入", "转账收入-收款到账"},
	},
	{
		Name:     "理财收益",
		Type:     "income",
		Children: []string{"理财收益-利息", "理财收益-基金收益", "理财收益-分红"},
	},
	{
		Name:     "副业",
		Type:     "income",
		Children: []string{"副业-接单", "副业-兼职"},
	},
	{
		Name:     "其他收入",
		Type:     "income",
		Children: []string{"其他收入-奖励", "其他收入-退款返还", "其他收入-意外收入"},
	},
	{
		Name:     "账户互转",
		Type:     "transfer",
		Children: []string{"账户互转-银行卡", "账户互转-钱包", "账户互转-平台账户"},
	},
	{
		Name:     "还款",
		Type:     "transfer",
		Children: []string{"还款-信用卡", "还款-花呗", "还款-借款"},
	},
	{
		Name:     "收款",
		Type:     "transfer",
		Children: []string{"收款-个人往来", "收款-业务回款"},
	},
	{
		Name:     "备用金",
		Type:     "transfer",
		Children: []string{"备用金-公司垫付", "备用金-个人垫付"},
	},
}

func SeedDefaults(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	for rootIndex, root := range append(defaultCategorySeeds, importCategorySeeds...) {
		parentID, ensureErr := ensureCategory(tx, root.Name, root.Type, nil, rootIndex+1)
		if ensureErr != nil {
			err = ensureErr
			return err
		}

		for childIndex, child := range root.Children {
			if _, ensureErr = ensureCategory(tx, child, root.Type, &parentID, childIndex+1); ensureErr != nil {
				err = ensureErr
				return err
			}
		}
	}

	err = tx.Commit()
	return err
}

var importCategorySeeds = []seedCategory{
	{
		Name:     "银行账单收入",
		Type:     "income",
		Children: []string{"代发工资", "汇入汇款", "快捷退款", "退款", "账户结息"},
	},
	{
		Name:     "银行账单支出",
		Type:     "expense",
		Children: []string{"快捷支付", "消费", "一网通支付", "转账汇款", "信用卡还款"},
	},
}

func ensureCategory(tx *sql.Tx, name string, categoryType string, parentID *int64, sortOrder int) (int64, error) {
	var id int64
	var parent sql.NullInt64
	if parentID != nil {
		parent = sql.NullInt64{Int64: *parentID, Valid: true}
	}

	row := tx.QueryRow(`
		SELECT id
		FROM categories
		WHERE name = ? AND type = ? AND (
			(parent_id IS NULL AND ? IS NULL) OR parent_id = ?
		)
		LIMIT 1
	`, name, categoryType, nullableIntArg(parentID), nullableIntArg(parentID))
	switch err := row.Scan(&id); err {
	case nil:
		return id, nil
	case sql.ErrNoRows:
	default:
		return 0, err
	}

	result, err := tx.Exec(`
		INSERT INTO categories (name, type, parent_id, sort_order, is_active)
		VALUES (?, ?, ?, ?, 1)
	`, strings.TrimSpace(name), categoryType, parent, sortOrder)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func nullableIntArg(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}
