package main

import (
	"fmt"
	"net/http"

	//あとで自作モジュールを追加
	"trueserver/data"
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

func with_slices(writer http.ResponseWriter, req *http.Request) {
	sl_1 := []int{1, 2, 3, 4}
	fmt.Fprintln(writer, "***スライスそのものを書き換える***")
	fmt.Fprintln(writer, "\nsl_1は")
	fmt.Fprintln(writer, sl_1)

	functions.AddAll(sl_1, 9)
	fmt.Fprintln(writer, "\n今のsl_1の値は")
	fmt.Fprintln(writer, sl_1)

	fmt.Fprintln(writer, "\n***スライスのコピーを書き換える***")
	sl_2 := functions.AddAndCopy(sl_1, 100)
	fmt.Fprintln(writer, "\nsl_2は")
	fmt.Fprintln(writer, sl_2)

	fmt.Fprintln(writer, "\nそれはさておき、sl_1は")
	fmt.Fprintln(writer, sl_1)
}

func with_structs(writer http.ResponseWriter, req *http.Request) {
	members := []data.Member{
		data.Member{"アヤベ", 10, 1.50},
		data.Member{"カレン", 15, 2.00},
		data.Member{"トプロ", 20, 2.50},
	}
	fmt.Fprintln(writer, "***構造体を用いた関数***")
	fmt.Fprintln(writer, functions.DescribeAll(members))

	fmt.Fprintln(writer, "***構造体を戻す関数***")
	fmt.Fprintln(writer, functions.DescribeMaxPointMember(members))

	fmt.Fprintln(writer, "***構造体のポインタを用いる関数***")
	member_add := &members[0]
	fmt.Fprintln(writer, functions.AddPointAndReport(&member_add, 12))
	//ここ書籍だとfだったけど、Add...が返すのはstringで、fの処理は向こうで終わってるからlnでええやろ
	fmt.Fprintln(writer, functions.Describe(members[0]))
	//ここ疑問がでかすぎてしばらく悩んで深掘りしたけど、別に二重ポインタを使う意味はない。
	//*T→特定のアドレスを見ており、そこにはその型の値が入っている、変更すると、実際にその場所に入っている値が変わる
	//**T→その型の値が入っているアドレスを示すアドレス情報、これを変更すると、参照する先が変わり、元のアドレスに入っている値は変更しないまま、表示される内容が別の構造体のものにできたりする
	//こういう感じ。例えば、その構造体の中で最も大きい値を持つ一つを示すポインタ変数を作ったとしたら、それを操作する時に使ったりできる。その変数が持つ値の置き換えじゃなく、参照先を変更する形で、コピーを作らずに最大の値を持たせて表示できる。
	friend, s_string := functions.CreateFriendAndReport(members[1], "アドベ")
	fmt.Fprintln(writer, s_string)
	fmt.Fprintln(writer, functions.Describe(friend))

	members = append(members, friend)
	fmt.Fprintln(writer, "\n***メソッドの使用***")
	fmt.Fprintln(writer, functions.DescribeM_AllMembers(members))

	fmt.Fprintln(writer, "\n<<お友達紹介得点>>")
	fmt.Fprintln(writer, functions.AddPointMAndReport(&members[1], 20))
	fmt.Fprintln(writer, functions.Describe(members[1]))
}

func with_pointers(writer http.ResponseWriter, req *http.Request) {
	mockmemory := []int{
		325, 14, 160, 440, 16, 175,
	}

	fmt.Fprintln(writer, "***メモリアドレス指定の模倣***")
	fmt.Fprintln(writer, "\nでも俺これが何の学習になるかわかんないよ")
	fmt.Fprintln(writer, "\n<<アドレス「0」もどき")
	fmt.Fprintln(writer, functions.DescribeMockStrict(mockmemory, 0))
	fmt.Fprintln(writer, "\n<<アドレス「3」もどき")
	fmt.Fprintln(writer, functions.DescribeMockStrict(mockmemory, 3))

	fmt.Fprintln(writer, "\n***ポインタを使う意味***")
	a, b := 10, 10
	aa := functions.UpdateOrCopy(a, &b)
	//予想だが、この渡し方をした場合、aはただコピーして、bは内部の値が書き換わると思う。まぁ、javaで似たような事したからね、参照渡しと値渡し。goは明示的にできる言語なんだな。
	fmt.Fprintf(writer, "a=%d, b=%d, aa=%d", a, b, aa)
	//うん、出力を見るとその通り。要するに、&Tで渡したものは内部の値を直接変更することになり、Tで渡すと値で渡す。ただし、変更後をreturnで返せば、当然ながら変更した内容が帰る…って感じだな。
}

func with_methods(writer http.ResponseWriter, req *http.Request) {
	fmt.Fprintln(writer, "***連続処理***")
	stego := data.CreateTraveller("ステゴ", 0, 0)
	stego = stego.Travel(2, 3). //なぜかここに)が書いてるし、参照先の番号が違うし、ミスなのか仕様の変更なのかわっかんねぇなこの本…
					Travel(12, 24).
					Travel(45, 78).
					Goal()
	//!!!! なるほど、そういやメソッドチェーンはjavaの授業でもやった！だから戻り値を返すといいのか。
	fmt.Fprintln(writer, stego.Record)
}

func main() {
	http.HandleFunc("/add", add)
	http.HandleFunc("/sub", sub)
	http.HandleFunc("/with_slices", with_slices)
	http.HandleFunc("/with_structs", with_structs)
	http.HandleFunc("/with_pointers", with_pointers)
	http.HandleFunc("/with_method", with_methods)

	http.ListenAndServe(":8090", nil)
}
