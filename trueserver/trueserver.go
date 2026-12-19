package main

import (
	"fmt"
	"net/http"

	//あとで自作モジュールを追加
	"trueserver/functions"
)

func add(writer http.ResponseWriter, req *http.Request) {
	fmt.Fprintln(writer, "***はじめての関数***")
	//あとでモジュールを使った処理結果を出力
	result := functions.Add(5, 7)
	fmt.Fprintf(writer, "5+7=%d", result)
}

func sub(writer http.ResponseWriter, req *http.Request) {
	a, b := 5, 7
	output, result := functions.Sub(a, b)
	fmt.Fprintln(writer, "***複数の値を戻す関数***")
	fmt.Fprintf(writer, output, a, b, result)
}

func main() {
	http.HandleFunc("/add", add)
	http.HandleFunc("/sub", sub)

	http.ListenAndServe(":8090", nil)
}
