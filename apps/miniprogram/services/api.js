function getBaseUrl() {
  const app = getApp();
  return app.globalData.apiBaseUrl;
}

function request(path, options = {}) {
  return new Promise((resolve, reject) => {
    wx.request({
      url: `${getBaseUrl()}${path}`,
      method: options.method || "GET",
      data: options.data,
      header: {
        "Content-Type": "application/json",
        ...(options.header || {})
      },
      success(response) {
        if (response.statusCode >= 200 && response.statusCode < 300) {
          resolve(response.data);
          return;
        }
        reject(new Error(`API request failed: ${response.statusCode}`));
      },
      fail(error) {
        reject(error);
      }
    });
  });
}

function getCategories() {
  return request("/api/categories");
}

function getTransactions() {
  return request("/api/transactions");
}

function createTransaction(payload) {
  return request("/api/transactions", {
    method: "POST",
    data: payload
  });
}

function deleteTransaction(transactionId) {
  return request(`/api/transactions/${transactionId}`, {
    method: "DELETE"
  });
}

module.exports = {
  getCategories,
  getTransactions,
  createTransaction,
  deleteTransaction
};
