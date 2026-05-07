# Accounting Miniprogram

微信小程序 C 端工程，承接账本、记一笔、日历、统计和资产首发页面。

## 本地开发

1. 用微信开发者工具打开 `apps/miniprogram`
2. 启动 Go API，默认地址为 `http://127.0.0.1:8080`
3. 如果 API 地址不同，修改 `app.js` 中的 `globalData.apiBaseUrl`

当前请求层复用既有后端接口：

- `GET /api/categories`
- `GET /api/transactions`
- `POST /api/transactions`
- `DELETE /api/transactions/:id`

首期登录、移动端聚合接口和线上 HTTPS 域名仍需后端继续补齐。
