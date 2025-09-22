from flask import Flask  # 從 flask 套件匯入 Flask 類別，用於建立 Flask 應用程式

app = Flask(__name__)  # 建立一個 Flask 應用程式實例，__name__ 用來決定應用程式根目錄

@app.route('/')  # 註冊路由 '/'，當瀏覽器要求根路徑時會執行下方的函式
def hello():
    # 回傳一段 HTML 字串，包含目前時間；這裡使用 f-string 來插入時間
    return f"<h1>Python Flask Server</h1><p>Hello from Flask at {__import__('datetime').datetime.now()}</p>"

if __name__ == '__main__':
    # 當直接執行此檔案時啟動開發用的內建伺服器
    # 注意：此內建伺服器僅供開發測試，生產環境應該使用 Gunicorn 或 uWSGI 等 WSGI 伺服器
         # Bind to 0.0.0.0 so the Flask dev server is reachable from outside the container
         app.run(host='0.0.0.0', port=5000, debug=True)
