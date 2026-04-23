# 记账应用首版设计（Go 后端）

## 1. 目标

构建一个支持移动端和 H5 展示的记账应用首版，满足以下核心需求：

- 手动记录收入、支出、退款
- 维护大分类和子分类
- 按时间查看流水和报表
- 导入 PDF 流水账单
- 自动识别疑似退款/退货记录
- 在导入后提供人工校对和修正能力
- 支持多设备同步，但首版不做登录

首版目标是先把核心业务闭环做通，不追求复杂账户体系、权限体系和 OCR 能力。

## 2. 范围定义

### 2.1 本次实现范围

首版交付一个单共享账本应用：

- 所有客户端连接同一个后端服务
- 后端维护一个默认账本
- 前端通过 API 读写账本数据
- 数据持久化到数据库
- PDF 导入经过解析后进入人工确认流程

### 2.2 暂不实现

- 用户注册、登录、权限控制
- 多账本协作
- 扫描件 OCR 识别
- 自动去重和复杂对账
- 预算、资产、负债、账户余额体系
- 原生移动端 App

## 3. 产品形态

### 3.1 前端

使用 Next.js 构建 H5 前端：

- 以手机竖屏为优先设计目标
- 在平板和桌面 H5 下自适应扩展
- 提供单页应用式交互体验
- 通过 API 与 Go 后端通信

### 3.2 后端

使用 Go 构建独立 API 服务：

- 负责分类管理、流水记录、报表聚合
- 负责 PDF 上传、文本提取、规则识别、人工确认导入
- 提供后续扩展登录和多账本能力的基础结构

## 4. 技术方案

### 4.1 推荐技术栈

前端：

- Next.js
- TypeScript
- Tailwind CSS
- Recharts

后端：

- Go 1.24+
- Chi 或 Gin 之一作为 HTTP 框架
- 标准库 `database/sql` + SQLite 驱动
- 分层结构：handler / service / repository / domain
- PDF 文本提取库用于解析文本型流水 PDF

数据库：

- SQLite

原因：

- Next.js 适合快速完成移动端/H5 页面
- Go 后端便于练习服务端设计、接口分层、导入处理和报表聚合
- SQLite 适合首版快速落地，后续可迁移到 Postgres

### 4.2 架构边界

前端负责：

- 记账页面与交互
- 分类选择
- 时间筛选
- 报表展示
- PDF 文件上传
- 导入结果人工修正

后端负责：

- 分类与流水的 CRUD
- 报表统计和聚合
- 导入批次管理
- PDF 文本提取和规则识别
- 导入确认写入

## 5. 页面信息架构

首版采用 4 个主页面和 1 个全局快速入口。

### 5.1 首页

展示：

- 当前时间范围的收入、支出、退款、净额
- 最近流水
- 分类概览
- 快速切换本周、本月、自定义时间范围

交互：

- 顶部时间切换
- 点击卡片进入流水或报表页
- 底部悬浮 `记一笔` 按钮

### 5.2 流水页

展示：

- 按时间倒序的流水列表
- 每条记录的金额、类型、分类、备注、时间、来源、状态

筛选条件：

- 日期范围
- 大分类
- 子分类
- 类型
- 来源

交互：

- 点击流水进入详情页或侧边抽屉
- 可直接修改金额、分类、交易类型、备注、时间

### 5.3 报表页

展示：

- 收支趋势
- 分类占比
- 子分类拆分
- 退款统计

时间粒度：

- 周
- 月
- 年
- 自定义区间

### 5.4 导入页

流程：

1. 上传 PDF
2. 展示解析结果
3. 标记已确认、待确认、疑似退款
4. 逐条修正
5. 批量确认导入

交互要求：

- 解析结果不能直接落库
- 所有待确认记录需要人工复核后才导入
- 未识别分类默认进入 `未分类`

### 5.5 分类管理页

支持：

- 新增大分类
- 在大分类下新增子分类
- 排序
- 编辑名称
- 停用不再使用的分类

## 6. 核心交互规则

### 6.1 手动记账

表单最少字段：

- 类型
- 金额
- 大分类
- 子分类
- 时间
- 备注

规则：

- 先选大分类，再联动子分类
- 金额统一输入正数，业务类型决定统计方向
- 退款作为独立类型，不使用负数支出替代

### 6.2 流水编辑

允许修改：

- 金额
- 类型
- 大分类
- 子分类
- 发生时间
- 备注

要求：

- 导入记录也必须允许人工修正
- 修正后保留 `source=pdf_import`
- 修正后状态改为 `corrected`

### 6.3 报表统计

统计口径：

- 支出总额：`type=expense`
- 收入总额：`type=income`
- 退款总额：`type=refund`
- 净额：`income + refund - expense`

这样可以单独看到退款规模，而不是把退款混入收入。

## 7. 数据模型设计

### 7.1 Ledger

表示账本。

字段建议：

- `id`
- `name`
- `created_at`
- `updated_at`

首版只有一条默认记录，例如 `默认共享账本`。

### 7.2 Category

表示分类，支持两级结构。

字段建议：

- `id`
- `ledger_id`
- `name`
- `type`
- `parent_id`
- `sort_order`
- `is_active`
- `created_at`
- `updated_at`

约束：

- 大分类 `parent_id` 为空
- 子分类 `parent_id` 指向所属大分类
- `type` 取值为 `expense`、`income`、`refund`

### 7.3 Transaction

表示记账流水。

字段建议：

- `id`
- `ledger_id`
- `amount`
- `type`
- `category_id`
- `subcategory_id`
- `occurred_at`
- `note`
- `merchant`
- `source`
- `status`
- `import_batch_id`
- `raw_text`
- `created_at`
- `updated_at`

约束：

- `type` 取值为 `expense`、`income`、`refund`
- `source` 取值为 `manual`、`pdf_import`
- `status` 取值为 `confirmed`、`corrected`

### 7.4 ImportBatch

表示一次导入任务。

字段建议：

- `id`
- `ledger_id`
- `file_name`
- `file_path`
- `parse_status`
- `total_count`
- `confirmed_count`
- `created_at`
- `updated_at`

`parse_status` 可取值：

- `uploaded`
- `parsed`
- `needs_review`
- `confirmed`
- `failed`

### 7.5 ImportCandidate

表示解析出来但尚未确认入账的候选记录。

字段建议：

- `id`
- `import_batch_id`
- `amount`
- `type`
- `occurred_at`
- `merchant`
- `note`
- `raw_line`
- `suggested_category_id`
- `suggested_subcategory_id`
- `review_status`
- `created_at`
- `updated_at`

`review_status` 可取值：

- `pending`
- `accepted`
- `edited`
- `rejected`

增加 `ImportCandidate` 的原因是避免未确认数据直接写入正式流水表。

## 8. API 设计

接口以 REST 风格为主。

### 8.1 分类接口

- `GET /api/categories`
- `POST /api/categories`
- `PATCH /api/categories/{id}`

### 8.2 流水接口

- `GET /api/transactions`
- `POST /api/transactions`
- `GET /api/transactions/{id}`
- `PATCH /api/transactions/{id}`
- `DELETE /api/transactions/{id}`

`GET /api/transactions` 支持查询参数：

- `start`
- `end`
- `type`
- `categoryId`
- `subcategoryId`
- `source`

### 8.3 报表接口

- `GET /api/reports/summary`
- `GET /api/reports/trend`
- `GET /api/reports/categories`

### 8.4 导入接口

- `POST /api/imports`
- `GET /api/imports/{id}`
- `GET /api/imports/{id}/candidates`
- `PATCH /api/imports/{id}/candidates/{candidateId}`
- `POST /api/imports/{id}/confirm`

导入确认规则：

- 只将 `accepted` 和 `edited` 状态的候选记录写入 `Transaction`
- `rejected` 记录不入账

## 9. PDF 导入设计

### 9.1 首版支持能力

首版仅支持文本型流水 PDF：

- 支持能直接提取文本的 PDF
- 不支持扫描图片型 PDF

如果检测不到有效文本，前端提示该文件暂不支持，并建议后续使用可复制文本的账单版本。

### 9.2 处理流程

1. 用户上传 PDF
2. 后端保存文件并创建导入批次
3. 后端提取 PDF 文本
4. 按行拆分和清洗文本
5. 根据金额、日期、关键词组合生成候选流水
6. 基于规则推断交易类型和建议分类
7. 返回候选结果给前端
8. 用户人工修正并确认
9. 后端批量写入正式流水

### 9.3 退款识别规则

首版采用可解释规则，不使用模型：

- 命中关键词 `退款`、`退货`、`退回`、`售后`、`冲退`，标记为疑似退款
- 交易行出现正向金额且上下文指向消费回退，优先标记为 `refund`
- 无法确定类型时，标为 `pending` 并要求人工确认

### 9.4 分类建议规则

首版采用基础映射：

- 根据商户关键词匹配常见分类
- 无匹配时归入 `未分类`
- 允许用户在校对页修改

### 9.5 人工校对页要求

每条候选记录支持修改：

- 金额
- 类型
- 时间
- 商户
- 大分类
- 子分类
- 备注

支持操作：

- 单条接受
- 单条编辑后接受
- 单条拒绝
- 批量确认所有已处理记录

## 10. 前端展示原则

### 10.1 移动端优先

- 默认单列布局
- 主要交互区域适合手指点击
- 表单和筛选抽屉适合移动端

### 10.2 H5 扩展

- 桌面宽屏下首页和报表页可切成双栏
- 流水页左侧列表、右侧详情
- 导入页左侧候选列表、右侧编辑面板

### 10.3 视觉方向

首版建议采用清晰、轻量但不平庸的风格：

- 明亮底色
- 高对比金额颜色
- 稍有层次感的卡片和图表
- 避免复杂装饰影响录入效率

## 11. 后端结构建议

建议 Go 后端按如下目录拆分：

- `cmd/server`：程序入口
- `internal/handler`：HTTP 处理层
- `internal/service`：业务逻辑层
- `internal/repository`：数据库访问
- `internal/domain`：实体和类型
- `internal/importer`：PDF 导入解析逻辑
- `internal/report`：报表聚合逻辑

目标是让记账、报表、导入三块职责清晰，便于你后续继续学习服务端分层。

## 12. 演进路线

首版完成后，后续可继续演进：

1. 增加登录和用户体系
2. 从单共享账本升级为多账本
3. SQLite 迁移到 Postgres
4. 增加 OCR 扫描件识别
5. 增加自动去重和导入映射规则

## 13. 最终结论

首版采用：

- Next.js 负责移动端和 H5 前端
- Go 负责 API、报表和导入逻辑
- SQLite 负责数据持久化

这个方案兼顾两件事：

- 产品上，足够快地交付一个可用首版
- 学习上，能让你真正练到 Go 服务端开发，而不是只停留在页面层
