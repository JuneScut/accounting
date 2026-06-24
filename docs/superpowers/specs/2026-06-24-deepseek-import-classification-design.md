# DeepSeek 导入分类设计

## 1. 目标

将当前导入草稿中的硬编码商户分类规则升级为 DeepSeek LLM 分类能力，用于提升 PDF/XLSX 账单录入后的默认分类准确度。

本次设计要求：

- 保留退款、工资、汇入汇款、利息、还款、零钱通、收款、红包、理财跳过、重复检测等强语义确定性逻辑。
- 对确定性逻辑无法明确分类，或原本只能落到通用支出兜底的记录，调用 DeepSeek 做小批量分类。
- 每次 LLM 调用必须带入当前数据库中的 active 分类列表，模型只能从这些分类 ID 中选择。
- LLM 可以返回一级分类和二级分类；低置信度时允许只返回一级分类或 unknown。
- DeepSeek 调用失败、未配置、超时、响应不可解析、结果校验失败时，不再使用旧硬编码商户规则兜底，而是保持待手动选择。
- 删除原有 `拼多多 -> 购物`、`美团 -> 餐饮` 等硬编码商户关键词分类规则。

## 2. 非目标

本次不做以下内容：

- 不新增前端页面或交互。
- 不把 DeepSeek 返回的 reason 展示到前端。
- 不把 LLM 分类原因、置信度或原始响应入库。
- 不让模型创建、改名或推断数据库外的新分类。
- 不让模型覆盖已命中的强语义确定性规则。
- 不做异步后台任务队列；导入接口仍同步返回草稿批次。

## 3. 现状

当前导入流程位于后端导入服务：

- PDF 解析走招商银行导入器。
- XLSX 解析走微信账单导入器。
- 默认分类集中在 `ImportService` 的 `resolveCMBCategoryTarget`、`resolveWeChatCategoryTarget` 和 `resolveMerchantKeywordExpenseTarget`。
- 商户关键词分类目前是硬编码规则，例如对手方包含 `拼多多` 时建议 `购物`，包含 `美团` 时建议 `餐饮`。

现有问题：

- 商户和摘要变化多，硬编码规则维护成本高。
- 通用摘要如 `快捷支付`、`消费`、`付款` 需要结合对手方和分类列表理解。
- 继续追加商户关键词会让导入服务承担越来越多模糊语义判断。

## 4. 采用方案

采用“强语义确定性规则 + DeepSeek 小批量分类”的方案。

导入服务先运行本地确定性规则。只有未命中强语义规则，或将要进入通用支出兜底的记录，才进入 LLM 分类队列。LLM 只负责从当前数据库 active 分类列表里选择分类 ID，后端继续负责结果校验和落库。

选择该方案的原因：

- 强语义交易仍保持可预测，例如退款、转账、还款和理财跳过。
- LLM 专注处理模糊消费场景，不接管所有账务语义。
- 分类候选来自数据库，能适配用户后续调整分类树。
- 失败时保持待手动选择，避免把错误分类悄悄写入账本。

不采用“LLM 替换全部规则”的方案，因为它会让退款、转账、收入等高风险账务语义变得不可预测。

不采用“只替换商户关键词规则”的方案，因为提升范围太窄，很多通用摘要仍会被旧兜底规则提前消费掉。

## 5. 模块设计

新增独立分类边界，避免将 DeepSeek HTTP 细节直接揉进导入服务。

### 5.1 `internal/classifier`

定义分类器接口和领域结构：

- `Classifier`
- `ClassifyRequest`
- `ClassifyItem`
- `CategoryCandidate`
- `ClassifyResult`
- `ClassifyError`

接口语义：

- 输入一批待分类交易和当前 active 分类候选。
- 输出按 `itemKey` 关联的分类建议。
- 调用失败返回 error，由导入服务决定所有待分类项进入待手动选择。

### 5.2 `internal/classifier/deepseek`

实现 DeepSeek Chat Completions client：

- 构造系统提示词和用户 JSON payload。
- 调用 `POST {baseURL}/chat/completions`。
- 使用 `response_format: {"type":"json_object"}`。
- 使用非流式响应。
- 设置较低 temperature，优先稳定输出。
- 解析 `choices[0].message.content` 中的 JSON。

DeepSeek 官方文档说明其 API 兼容 OpenAI 格式，OpenAI base URL 为 `https://api.deepseek.com`，Chat Completions 路径为 `/chat/completions`，JSON 模式通过 `response_format: {"type":"json_object"}` 启用，并且仍需要在消息中明确要求输出 JSON。

### 5.3 `internal/config`

新增配置：

- `DEEPSEEK_API_KEY`
- `DEEPSEEK_BASE_URL`，默认 `https://api.deepseek.com`
- `DEEPSEEK_MODEL`，默认 `deepseek-v4-flash`
- `DEEPSEEK_BATCH_SIZE`，默认 `20`
- `DEEPSEEK_TIMEOUT_SECONDS`，默认 `15`
- `DEEPSEEK_MIN_CONFIDENCE`，默认 `0.65`

未配置 `DEEPSEEK_API_KEY` 时，LLM 分类器视为不可用，待分类记录保持待手动选择。

## 6. LLM 输入输出协议

### 6.1 输入

每次请求必须带入当前数据库 active 分类候选。候选包含 ID、名称、类型和父级 ID。

示例：

```json
{
  "categories": [
    {"id": 1, "name": "餐饮", "type": "expense", "parentId": null},
    {"id": 2, "name": "餐饮-咖啡", "type": "expense", "parentId": 1}
  ],
  "items": [
    {
      "itemKey": "item-1",
      "source": "cmb",
      "date": "2026-03-02",
      "amount": 26.5,
      "summary": "快捷支付",
      "counterparty": "星巴克",
      "direction": ""
    }
  ]
}
```

提示词要求：

- 只返回 JSON，不返回 Markdown。
- 只能使用输入中的分类 ID。
- 不确定时返回 `type = "unknown"`，`categoryId = null`，`subcategoryId = null`。
- 二级分类不确定时可以只返回一级分类。
- 不要为退款、转账、还款等强语义规则做额外推断；这些记录正常不会被送入 LLM。

### 6.2 输出

DeepSeek 返回 JSON object，根字段为 `items`。

示例：

```json
{
  "items": [
    {
      "itemKey": "item-1",
      "type": "expense",
      "categoryId": 1,
      "subcategoryId": 2,
      "confidence": 0.86,
      "reason": "咖啡消费"
    }
  ]
}
```

字段约束：

- `itemKey` 必须对应请求中的待分类项。
- `type` 只能是 `expense`、`income`、`transfer` 或 `unknown`。
- `categoryId` 必须是 active 一级分类 ID，unknown 时为 null。
- `subcategoryId` 可为 null；非 null 时必须是 active 二级分类 ID。
- `confidence` 范围为 0 到 1。
- `reason` 仅用于调试日志或未来展示，首版不入库、不返回前端。

## 7. 导入数据流

1. 上传 PDF/XLSX。
2. 解析器生成 `parsedImportStatement` 和 `parsedImportItem`。
3. 导入服务加载 active 分类列表，构建：
   - `categoryLookup`，供确定性规则使用。
   - `categoriesByID`，供 LLM 结果校验使用。
   - `CategoryCandidate` 列表，供 DeepSeek prompt 使用。
4. 每条记录先运行确定性规则：
   - 强语义规则命中时直接设置 `categoryId` 和 `subcategoryId`。
   - 财富/理财类继续跳过。
   - 重复记录继续跳过。
   - 原本将进入通用支出兜底或无法分类的记录加入 LLM 待分类队列。
5. 按 `DEEPSEEK_BATCH_SIZE` 将待分类队列切片。
6. 逐批调用 DeepSeek。
7. 后端校验每个返回结果。
8. 校验通过的记录写入草稿分类。
9. 校验失败或调用失败的记录保持 `skipped_unmapped`，并设置原因。
10. 用户仍可在 `/imports` 页面手动选择分类并提交。

## 8. 分类优先级

优先级从高到低：

1. 退款、工资、汇入汇款、账户结息等强语义收入规则。
2. 信用卡还款、零钱通、二维码收款、转账、群收款、红包等强语义规则。
3. 财富/理财类跳过规则。
4. 重复检测。
5. DeepSeek LLM 分类。
6. 待手动选择。

原有商户关键词硬编码规则删除，不再作为 LLM 失败兜底。

## 9. 结果校验

后端只采用通过全部校验的 LLM 结果：

- `itemKey` 存在且唯一。
- `confidence >= DEEPSEEK_MIN_CONFIDENCE`。
- `type` 不是 `unknown`。
- `categoryId` 指向 active 一级分类。
- 一级分类的 `type` 等于返回的 `type`。
- `subcategoryId` 为空时采用一级分类。
- `subcategoryId` 非空时必须指向 active 二级分类。
- 二级分类的 `parentId` 必须等于 `categoryId`。
- 二级分类的 `type` 必须等于一级分类的 `type`。

任一校验失败则不采用该 LLM 结果，草稿项保持待手动选择。

## 10. 错误处理

DeepSeek 错误不导致整个导入批次失败。以下情况都将该批待分类项标为待手动选择：

- 未配置 `DEEPSEEK_API_KEY`。
- HTTP 超时。
- DeepSeek 返回 400、401、402、422、429、500、503 或其它非 2xx 状态。
- 响应中没有 choices。
- `finish_reason = "length"`、`content_filter` 或 `insufficient_system_resource`。
- message content 为空。
- JSON 解析失败。
- 返回项缺失、重复、包含未知 `itemKey`。
- 分类 ID 校验失败。
- 置信度低于阈值。

待手动选择原因使用稳定内部字符串，例如：

- `llm category unavailable`
- `llm category request failed`
- `llm category invalid response`
- `llm category low confidence`
- `llm category invalid selection`

## 11. 安全与隐私

LLM 请求只发送分类所需字段：

- 来源
- 日期
- 金额
- 摘要
- 对手方
- 方向
- 当前 active 分类列表

不发送用户邮箱、认证 token、数据库路径或其它账户信息。DeepSeek `user_id` 如需使用，应使用内部不可逆或非敏感 ID，不包含用户隐私。

## 12. 测试设计

### 12.1 DeepSeek Client 单测

使用 `httptest.Server` 覆盖：

- 成功返回 JSON。
- 非 2xx 状态。
- 超时。
- 空 choices。
- `finish_reason = "length"`。
- 非法 JSON。
- 返回 unknown。

### 12.2 校验器单测

覆盖：

- 合法一级分类。
- 合法一级 + 二级分类。
- 低置信度。
- 一级分类不存在。
- 一级分类不是 root。
- 二级分类不存在。
- 二级分类不属于一级分类。
- type 不匹配。
- unknown 分类。
- 重复 `itemKey`。

### 12.3 Import Service 测试

覆盖：

- 强语义规则命中时不调用 LLM。
- 通用支出进入 LLM，并采用合法分类 ID。
- LLM 失败时记录为 `skipped_unmapped`。
- 当前数据库 active 分类列表出现在 LLM 请求中。
- 原有硬编码商户关键词规则删除后，`拼多多`、`美团` 不再通过本地规则自动分类；只有 LLM 返回合法结果才采用。
- PDF 导入、草稿编辑、提交、重复跳过、用户隔离等现有行为不回归。

## 13. 验收标准

实现完成后应满足：

- 未配置 DeepSeek API key 时，待 LLM 分类记录进入待手动选择，导入接口不崩溃。
- 配置 DeepSeek 或测试替身时，普通消费可由 LLM 返回合法分类 ID 并写入草稿。
- LLM 请求包含当前数据库 active 分类候选列表。
- 非法或低置信度 LLM 结果不会写入草稿分类。
- 原硬编码商户关键词规则从导入分类逻辑中删除。
- 所有后端测试通过。
- 本地通过浏览器或 Computer Use 验证 `/imports` 导入交互无明显逻辑问题。

## 14. 参考

- DeepSeek API 文档：首次调用 API，https://api-docs.deepseek.com/zh-cn/
- DeepSeek API 文档：对话补全，https://api-docs.deepseek.com/zh-cn/api/create-chat-completion
- DeepSeek API 文档：错误码，https://api-docs.deepseek.com/zh-cn/quick_start/error_codes
- DeepSeek API 文档：限速与隔离，https://api-docs.deepseek.com/zh-cn/quick_start/rate_limit
