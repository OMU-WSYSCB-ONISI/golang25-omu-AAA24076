package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"
)

const saveFile = "public/memo.txt"

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)
	http.HandleFunc("/history", history)
	http.HandleFunc("/search", search)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func memo(w http.ResponseWriter, r *http.Request) {
	text, err := os.ReadFile(saveFile)
	if err != nil {
		text = []byte("ここにメモを記入してください。")
	}

	htmlText := html.EscapeString(string(text))

	s := `
	<html>
	<head>
	<style>
	textarea { width:99%; height:200px; }
	</style>
	</head>
	<body>
	<h2>メモアプリ</h2>

	<form method="get" action="/mwrite">
	<textarea name="text">` + htmlText + `</textarea><br>
	<input type="submit" value="保存">
	</form>

	<p><a href="/history">メモ履歴を見る</a></p>

	<h3>メモ検索</h3>
	<form method="get" action="/search">
	<input type="text" name="word">
	<input type="submit" value="検索">
	</form>

	</body>
	</html>`
	w.Write([]byte(s))
}

func mwrite(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	if len(r.Form["text"]) == 0 {
		w.Write([]byte("フォームから投稿してください。"))
		return
	}

	text := r.Form["text"][0]

	// 日時を付与して追記保存
	now := time.Now().Format("2006-01-02 15:04:05")
	entry := fmt.Sprintf("[%s]\n%s\n\n", now, text)

	f, err := os.OpenFile(saveFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		w.Write([]byte("保存に失敗しました。"))
		return
	}
	defer f.Close()

	f.WriteString(entry)
	fmt.Println("save:", entry)

	http.Redirect(w, r, "/memo", http.StatusSeeOther)
}

func history(w http.ResponseWriter, r *http.Request) {
	text, err := os.ReadFile(saveFile)
	if err != nil {
		text = []byte("まだメモはありません。")
	}

	s := `
	<html>
	<body>
	<h2>メモ履歴</h2>
	<pre>` + html.EscapeString(string(text)) + `</pre>
	<p><a href="/memo">戻る</a></p>
	</body>
	</html>`
	w.Write([]byte(s))
}

func search(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	if len(r.Form["word"]) == 0 {
		w.Write([]byte("検索語を入力してください。"))
		return
	}

	word := r.Form["word"][0]

	data, err := os.ReadFile(saveFile)
	if err != nil {
		w.Write([]byte("メモが存在しません。"))
		return
	}

	lines := strings.Split(string(data), "\n")
	var result []string

	for _, line := range lines {
		if strings.Contains(line, word) {
			result = append(result, line)
		}
	}

	s := `
	<html>
	<body>
	<h2>検索結果</h2>
	<p>検索語：` + html.EscapeString(word) + `</p>
	<pre>`

	if len(result) == 0 {
		s += "該当するメモはありません。"
	} else {
		for _, r := range result {
			s += html.EscapeString(r) + "\n"
		}
	}

	s += `
	</pre>
	<p><a href="/memo">戻る</a></p>
	</body>
	</html>`

	w.Write([]byte(s))
}
