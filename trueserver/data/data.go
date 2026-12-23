package data

import "fmt"

type Member struct {
	Name  string
	Point int
	Coeff float64
}

func Effective(m Member) float64 {
	return float64(m.Point) * m.Coeff
}

func Describe(m Member) string {
	return fmt.Sprintf("%sさんのポイントは%d点、有効ポイントは%.2f点", m.Name, m.Point, Effective(m))
}

func MaxPointMember(members []Member) Member {
	mpm := members[0]
	for _, v := range members {
		if Effective(v) > Effective(mpm) {
			mpm = v
		}
	}
	return mpm
}

func AddPoint(member **Member, p int) {
	(**member).Point += p
}

func CreateFriendMember(member Member, name string) Member {
	member.Name = name
	return member
}

func (member Member) EffectiveM() float64 {
	return float64(member.Point) * member.Coeff
}

func (member Member) DescribeM() string {
	return fmt.Sprintf("%sさんのポイントは%d点、有効ポイントは%.2f点", member.Name, member.Point, member.EffectiveM())
}
