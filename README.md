# 各語言啟動伺服器示範

這個專案提供四個簡單範例，示範如何在 PHP、Python、Golang 和 Node.js 下啟動一個最小 HTTP 伺服器。每個範例都放在對應的子目錄中，並附上簡單的執行說明。

目錄結構概覽:

- php/
- python/
- golang/
- nodejs/

如何執行 (macOS / zsh 範例):

1) PHP (內建開發伺服器)

在專案根目錄下或進入 `php/`:

```bash
cd php
php -S localhost:8000 -t .
# 然後在瀏覽器打開 http://localhost:8000/
```

2) Python (Flask)

建議使用虛擬環境：

```bash
cd python
python3 -m venv venv
source venv/bin/activate
pip install -r requirements.txt
python app.py
# Flask 會在 http://127.0.0.1:5000/
```

3) Golang (標準庫 net/http)

確保有安裝 Go，然後：

```bash
cd golang
go run main.go
# 伺服器監聽 http://localhost:8080/
```

4) Node.js (內建 http 模組)

```bash
cd nodejs
node server.js
# 或使用 npm start
npm start
# 然後在 http://127.0.0.1:3000/ 查看
```

簡單說明:
- 這些範例只適合學習與開發。生產環境請使用適當的伺服器、反向代理（如 nginx）與安全設定。
- 若要將其中一個語言升級為更完整的專案，可以依此範例開始，加入路由、靜態檔案、日誌與錯誤處理。
