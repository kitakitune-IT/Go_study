package main

import (
	"fmt"
	"math"
	"net/http"
)

func hello(writer http.ResponseWriter, req *http.Request) {
	fmt.Fprintln(writer, "レッツゴー\n")
	//Fprintlnとは、File+printlnらしく、引数1に指定したものに引数2を受け渡すようだ。
}

func main() {
	http.HandleFunc("/hello", hello)
	http.HandleFunc("/algebra", algebra)
	http.HandleFunc("/math", mathfuncs)
	http.HandleFunc("/arrays", arrays)
	http.ListenAndServe(":8090", nil)
	//http.HandleFunc("/math", mathfuncs) ここに書いた場合はmathが404になった、そりゃそうだけど上から順番に処理するから、下に置くとHandleFuncが定義されていないらしい
}

func algebra(writer http.ResponseWriter, req *http.Request) {
	a, b := 7, 8
	result := "%d+%d=%d\n"
	fmt.Fprintln(writer, "***整数の足し算***")
	fmt.Fprintf(writer, result, a, b, a+b)
	//ここのresultは単なるstringであり、特別な意味はない。ただし、それをprintfに入れることにより、%dが意味を持ち、後ろに指定した数値が入る。
	c := 15.0
	d := float64(a)
	// a = float64(a)
	//↑はダメだった、静的型付けというのは後から決まるってわけじゃなく、生成時点で型を決定するのだろう。ファイルの下の方でfloat64って言ってるからそれで作る、とはならない。
	result = "%.1f/%.1f=%.3f\n"
	fmt.Fprintln(writer, "***小数の割り算***")
	fmt.Fprintf(writer, result, c, d, c/d)
}

func mathfuncs(writer http.ResponseWriter, req *http.Request) {
	pow28 := int(math.Pow(2, 8))
	fmt.Fprintf(writer, "%dの%d乗は%d\n", 2, 8, pow28)
	rad30 := 30.0 * math.Pi / 180.0 //これ180にしたらダメなん？処理順序的に、int*intで整数になっちゃう奴ってなさそうだけど…
	fmt.Fprintf(writer, "\nsin%d°は %.3f\n", 30, math.Sin(rad30))
}

func arrays(writer http.ResponseWriter, req *http.Request) {
	fmt.Fprintln(writer, "***要素が5個の配列を定義***")
	arr1 := [5]int{2, 4, 6, 8, 10}
	fmt.Fprintln(writer, arr1)
}
