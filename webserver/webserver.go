package main

import (
	"fmt"
	"math"
	"net/http"
)

type member struct {
	name  string
	point int
	coeff float64
}

type vip struct {
	member
	vip_point int
}

func hello(writer http.ResponseWriter, req *http.Request) {
	fmt.Fprintln(writer, "レッツゴー\n")
	//Fprintlnとは、File+printlnらしく、引数1に指定したものに引数2を受け渡すようだ。
}

func main() {
	http.HandleFunc("/hello", hello)
	http.HandleFunc("/algebra", algebra)
	http.HandleFunc("/math", mathfuncs)
	http.HandleFunc("/arrays", arrays)
	http.HandleFunc("/slices", slices)
	http.HandleFunc("/struct_members", struct_members)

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
	fmt.Fprintln(writer, "\n***要素5個で定義した配列に3つの要素しか定義しないとどうなる?***")
	arr2 := [5]int{1, 3, 5}
	fmt.Fprintln(writer, arr2) //これは0が入る、まぁ想像通りだ。stringなら""かな。
	//要素の値を変更するのがあったけど、そこはスキップ
	fmt.Fprintln(writer, "\n***配列の一部を参照するスライス***")
	sl1 := arr1[1:3]
	sl2 := arr2[3:]
	fmt.Fprintln(writer, sl1)
	fmt.Fprintln(writer, sl2)
	//まだ実行していないが、おそらくこれはポインタだろう。sl1の場合はarr1の1~3までを示し、sl2のように:だけあって指定しなかったら、0...*みたく端の値からスタート・終了するんだろうね。そもそも配列が、指定した位置を基準として、定義した要素数分を扱うものなわけで、その中の特定の位置をスタート地点として、終了地点を決めてやればそれもまた配列として扱える。多分、スライスを変えたら大本も変わるんだろうな。
	// というか、n:nが記法として存在するってことは、その中で元配列のサイズを参照し、それを越える範囲は指定できない、みたいなことが実装されているんだろうか。
	//sl3 := arr1[:8] うん、out of boundsが出る。
	//いや待て、公式資料見ると、goの配列は値であってポインタじゃないって書いてる。
	//調べた感じ、スライスには型と、length、capacityという値があり、前者は既に入っている数、後者は入る最大の要素数だ。
	//んで、スライスはポインタだ。型は違うけどね。
}

func slices(writer http.ResponseWriter, req *http.Request) {
	sl := []int{30, 45, 60, 90, 180}
	fmt.Fprintln(writer, sl)
	var rad_v float64
	for _, v := range sl {
		rad_v = float64(v) * math.Pi / 180.0
		fmt.Fprintf(writer, "sin%d°は%.3f\n\n", v, math.Sin(rad_v))
	}
	//_は、その値を受け取らない、という宣言になる。goは使用しない変数の宣言を許可しないから、そうしないとコンパイルエラーが起こる
	fmt.Fprintln(writer, "\n***スライスなら要素を増やせる!***")
	sl = append(sl, 225, 275, 360) //なんだこれ!?スライス名.appendじゃなく=なのキモいな！多分あれか、後ろの引数は、第一引数と一致する型の配列もしくはスライスとして受け取って、その要素数+lenがcap以下ならそのまま代入、越えた場合は新しくスライスを作成して、そのスライスそのものをslに代入してるのか？前者の場合、自分自身を返してるんだろうか。
	//調べたが、...intと書くと、可変長引数といって、複数個の引数を受け取れるそうだ。受取先ではやっぱりスライスとして扱われているみたい。俺賢いね。
	fmt.Fprintln(writer, sl)

	fmt.Fprintln(writer, "\n***スライスの部分スライス***")
	sl_sl := sl[2:5]
	fmt.Fprintln(writer, sl_sl)
}

func struct_members(writer http.ResponseWriter, req *http.Request) {
	fmt.Fprintln(writer, "***構造体memberのインスタンス***")
	sum := member{"サム", 84, 1.57}
	bob := member{}
	bob.name = "ボブ"
	bob.point = 189
	bob.coeff = 1.55
	//.フィールド=と書いた場合でも、使用した扱いでコンパイルエラーにならないらしい。うーん…
	members := []member{sum, bob}

	effective := "%sさんの有効ポイントは%.2f\n"
	for _, v := range members {
		fmt.Fprintf(writer, effective, v.name, float64(v.point)*v.coeff)
	}
	//書籍の方記述間違えてるが…
	fmt.Fprintln(writer, "\n***構造体を埋め込んだ構造体***")
	vip_sum := vip{sum, 500}
	vip_point := vip_sum.member.point + vip_sum.vip_point
	fmt.Fprintf(writer, "%sさんはVIPなのでポイントは%d点", vip_sum.member.name, vip_point)
	//なんかわざと紛らわしくしてるから本来はわかりやすくしろよ、と
	//そりゃそうだ。めっちゃ冗長だし。
	vip_effective_point := float64(vip_point) * vip_sum.member.coeff
	fmt.Fprintf(writer, "\n有効ポイントは%.2f点", vip_effective_point)
}
