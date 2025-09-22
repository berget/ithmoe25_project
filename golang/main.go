package main // 宣告 main 套件，Go 程式的執行進入點所在的套件

import (
	"fmt"      // 用於格式化輸出
	"net/http" // 提供建立 HTTP 伺服器的標準函式庫
	"time"     // 提供時間與日期操作
)

// helloHandler 處理根路徑的 HTTP 請求
func helloHandler(w http.ResponseWriter, r *http.Request) {
	// 將 HTML 內容寫入回應，並插入目前時間（RFC1123 格式）
	fmt.Fprintf(w, "<h1>Golang net/http Server</h1><p>Hello from Go at %s</p>", time.Now().Format(time.RFC1123))
}

func main() {
	http.HandleFunc("/", helloHandler)                             // 將路由 '/' 綁定到 helloHandler 函式
	addr := ":8080"                                                // 設定監聽埠為 8080
	fmt.Printf("Starting Go server at http://localhost%s\n", addr) // 印出啟動訊息
	if err := http.ListenAndServe(addr, nil); err != nil {         // 啟動 HTTP 伺服器並開始監聽
		panic(err) // 若伺服器啟動失敗，崩潰並輸出錯誤
	}
}
