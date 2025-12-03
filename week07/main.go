package main

import (
	"fmt"
	"net/http"
	"strconv"
)
func main() {
	http.Handle("/", http.FileServer(http.Dir("public")))
	http.HandleFunc("/cal01", calpmhandler)
	http.HandleFunc("/cal02", calpmhandler2)
	fmt.Println("server start :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("サーバ起動エラー:", err)
	}
}

func calpmhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	switch r.FormValue("cal0") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	}
}
func calpmhandler2(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}

	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	op := r.FormValue("cal0")

	switch op {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	case "*":
		fmt.Fprintln(w, x*y)
	case "/":
		if y == 0 {
			fmt.Fprintln(w, "0で割れません")
		} else {
			fmt.Fprintln(w, float64(x)/float64(y))
		}
	}
}
