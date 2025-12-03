package main

import (
    "fmt"
    "net/http"
    "strconv"
    "strings"
)

func main() {
    http.HandleFunc("/dist", distHandler)
    fmt.Println("Launch server on :8080")
    http.ListenAndServe(":8080", nil)
}

func distHandler(w http.ResponseWriter, r *http.Request) {
    scoresStr := r.URL.Query().Get("scores")
    if scoresStr == "" {
        fmt.Fprintln(w, "得点が入力されていません")
        return
    }

    parts := strings.Fields(scoresStr)

    var total float64
    var count int
    dist := make([]int, 11)

    for _, s := range parts {
        v, err := strconv.Atoi(s)
        if err != nil || v < 0 || v > 100 {
            fmt.Fprintf(w, "不正な得点があります: %s<br>", s)
            return
        }

        total += float64(v)
        count++

        idx := v / 10
        if idx > 10 {
            idx = 10
        }
        dist[idx]++
    }

    if count == 0 {
        fmt.Fprintln(w, "有効な得点がありません")
        return
    }

    avg := total / float64(count)

    fmt.Fprintf(w, "<h3>平均値：%.2f</h3>", avg)
    fmt.Fprintf(w, "<h3>得点分布（10点ごと）</h3>")

    // ＊で棒グラフ
    star := func(n int) string {
        s := ""
        for i := 0; i < n; i++ {
            s += "＊"
        }
        return s
    }

    for i := 0; i < 10; i++ {
        fmt.Fprintf(w, "%2d〜%2d 点 : %s（%d個）<br>", i*10, i*10+9, star(dist[i]), dist[i])
    }
    fmt.Fprintf(w, "90〜100 点 : %s（%d個）<br>", star(dist[10]), dist[10])
}
