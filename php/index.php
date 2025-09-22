echo "<h1>PHP Built-in Server</h1>\n";
echo "<p>Hello from PHP at " . date('Y-m-d H:i:s') . "</p>\n";
<?php
// 簡單的 PHP 範例，示範如何使用內建伺服器
// 可用指令啟動內建伺服器（在專案根目錄執行）: php -S localhost:8000 -t php

// 當此檔案被請求時，輸出簡單的 HTML 回應，顯示目前時間
echo "<h1>PHP Built-in Server</h1>\n"; // 標題
echo "<p>Hello from PHP at " . date('Y-m-d H:i:s') . "</p>\n"; // 顯示目前時間，使用 date() 函式

?>
