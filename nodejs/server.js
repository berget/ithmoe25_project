const http = require('http'); // 載入 Node 內建的 http 模組，用來建立 HTTP 伺服器

const hostname = '0.0.0.0'; // 伺服器綁定的主機位址，容器內應綁定 0.0.0.0
const port = 3000; // 伺服器監聽的埠號

const server = http.createServer((req, res) => { // 建立一個 HTTP 伺服器並指定請求處理函式
  res.statusCode = 200; // 設定回應的 HTTP 狀態碼為 200（OK）
  res.setHeader('Content-Type', 'text/html; charset=utf-8'); // 設定回應的 Content-Type 與字元編碼
  res.end(`<h1>Node.js HTTP Server</h1><p>Hello from Node at ${new Date()}</p>`); // 結束回應並傳回 HTML 內容
});

server.listen(port, hostname, () => { // 讓伺服器開始監聽指定的主機與埠
  console.log(`Server running at http://${hostname}:${port}/`); // 在伺服器啟動後印出提示訊息
});
