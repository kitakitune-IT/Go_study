package functions

import (
	"fmt"
	"trueserver/data"
)

func Add(a int, b int) int {
	return a + b
}

func Sub(a, b int) (string, int) {
	return "%d-%dは%dなのだ", a - b
}

func AddAll(sl []int, a int) {
	for i := 0; i < len(sl); i++ {
		sl[i] += a
	}
}

func AddAndCopy(sl []int, a int) []int {
	sl_cp := []int{}
	for i := 0; i < len(sl); i++ {
		sl_cp = append(sl_cp, sl[i]+a)
	}
	return sl_cp
}

func Describe(member data.Member) string {
	s_string := fmt.Sprintf(data.Describe(member))
	s_string += "\n"
	return s_string
}

func DescribeAll(members []data.Member) string {
	s_string := ""
	for _, v := range members {
		s_string += Describe(v)
	}
	return s_string
}

func DescribeMaxPointMember(members []data.Member) string {
	s_string := "有効ポイント最大の方は\n"
	mpm := data.MaxPointMember(members)
	s_string += fmt.Sprintf("%sさん", mpm.Name)
	s_string += "\n"

	return s_string
}

func DescribeMockStrict(
	mockmemory []int, mockaddress int,
) string {
	s_string := fmt.Sprintf("名前は%dさん、", mockmemory[mockaddress])
	s_string += fmt.Sprintf("年齢%d歳、", mockmemory[mockaddress+1])
	s_string += fmt.Sprintf("身長は%dcm", mockmemory[mockaddress+2])
	return s_string
}

func UpdateOrCopy(a int, b *int) int {
	a += 3
	*b += 3
	return a
}

func AddPointAndReport(member **data.Member, p int) string {
	data.AddPoint(member, p)
	s_string := "<<得点アップサービス>>\n"
	s_string += fmt.Sprintf("%sさんのポイント%d点アップ\n", (**member).Name, p)
	s_string += "\n"
	return s_string
}

func CreateFriendAndReport(member data.Member, friend_name string) (data.Member, string) {
	friend := data.CreateFriendMember(member, friend_name)
	s_string := fmt.Sprintf("%sさんの紹介で、お友達%sさんが加わりました", member.Name, friend_name)
	s_string += "\n"
	return friend, s_string
	//処理内容を考えるに、名前だけが指定になって、ポイントや係数が同じMemberを作ることになるな
	//正解。
}

func DescribeM_AllMembers(members []data.Member) string {
	s_string := "メソッドを使って書き出しても\n"
	for _, v := range members {
		s_string += v.DescribeM()
		s_string += "\n"
	}
	return s_string
}

func AddPointMAndReport(member *data.Member, p int) string {
	member.AddPointM(p)
	s_string := "<<メソッドによる得点アップサービス>>\n"
	s_string += fmt.Sprintf("%sさんのポイント%d点アップ", member.Name, p)
	return s_string
}
