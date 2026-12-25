package garden

import (
	"fmt"
	"time"
)

func (v *village) notice(b *bloom) {
	f := b.flower
	color, place := colors[f.Palette], area(f.X, f.Y)
	text := [...]string{
		"桃桃在%s发现了新开的%s花，赶紧摊开画册。",
		"团子闻了闻%s新开的%s花，想到了新口味。",
		"小露绕着%s的%s新花飞了一圈，想写封信。",
	}[b.owner]
	thought := [...]string{"这一笔，就用%s。", "%s的小饼，试试看！", "%s，像一枚邮票。"}[b.owner]
	v.remember("flower-"+f.ID, b.at, fmt.Sprintf(text, place, color), fmt.Sprintf(thought, color), b, b.owner)
}

type exchange struct {
	reply, thought   string
	ending, familiar string
}

// Each friendship has a different outcome depending on who initiated it.
// A familiar pair can pick up an old habit instead of meeting as strangers.
var exchanges = [3][3]exchange{
	momo: {
		tuan: {
			"团子把桃桃的画摊在案板上，照着花瓣捏面团。", "花瓣要捏得薄一点。",
			"桃桃和团子把画和花饼摆在一起，蝴蝶猜错了。",
			"不用桃桃开口，团子又给画里的花配了一块小饼。",
		},
		lu: {
			"小露把桃桃的画翻到背面，发现了一对小翅膀。", "这是给我画的吗？",
			"小露衔起画在风里跑，桃桃画的翅膀真的动了。",
			"小露一展翅，桃桃就知道该把下一张画折成飞机。",
		},
	},
	tuan: {
		momo: {
			"桃桃舍不得咬团子的小饼，先给它画了张像。", "让我再画两粒芝麻。",
			"小饼吃完了。桃桃把画送给团子，盘子又满了。",
			"团子照例多烤了一块，桃桃终于能边画边吃。",
		},
		lu: {
			"小露把团子的点心藏进邮袋，香味却跑了出来。", "邮袋也香喷喷了。",
			"团子顺着饼干屑找到了小露，两人在草丛里野餐。",
			"小露又带来两张叶子餐垫，团子把点心分得刚刚好。",
		},
	},
	lu: {
		momo: {
			"桃桃拆开小露的信，信纸上只有一行小脚印。", "原来脚印也能写信。",
			"桃桃把脚印连成一幅星图，给小露带回了家。",
			"桃桃一眼认出小露的脚印，画了串兔爪印回信。",
		},
		tuan: {
			"团子读完小露的信，把回信揉进了面团里。", "让回信再发一会儿。",
			"小露收到一只面包信封，里面是团子的草莓酱。",
			"团子刚打开烤箱，小露已带着果酱在窗边等了。",
		},
	},
}

func (v *village) turn(step int64, plants []bloom, latest *bloom) {
	at := v.garden.born.Add(time.Duration(step) * lifeStep)
	if step == 0 {
		v.remember("move-in-momo", at, "桃桃在露珠坡摊开画册，给风留了一页。", "第一笔画什么呢？", nil, momo)
		v.remember("move-in-tuan", at, "团子带来一团面，分成了三只小兔子。", "一人一只，刚刚好。", nil, tuan)
		v.remember("move-in-lu", at, "小露在花园中央挂起一只叶子信箱。", "等一封花香味的信。", nil, lu)
		return
	}

	// A fresh planting takes priority on the next turn. The same flower,
	// initiator and recipient persist through the reply and the payoff.
	first := int64(1)
	if latest != nil {
		first = latest.tick + 1
	}
	scene := (step - first) / 3
	start := first + scene*3
	stage := step - start
	seed := mix(v.seed + uint64(start))
	who := (int(scene%3) + int(v.seed%3)) % 3
	var selected *bloom
	if latest != nil && scene == 0 {
		who, selected = latest.owner, latest
	} else {
		selected = v.choose(plants, who, start, seed)
	}
	friend := (who + 1 + int(seed%2)) % 3
	if selected != nil && favorites[selected.flower.Palette] != who {
		friend = favorites[selected.flower.Palette]
	}
	storyID := fmt.Sprintf("turn-%d", step)
	if stage == 0 {
		inspiration := [...]string{"晨露", "云朵", "晚霞", "星星"}[phaseAt(start)]
		if selected != nil {
			f := selected.flower
			inspiration = area(f.X, f.Y) + "的" + colors[f.Palette] + "花"
		}
		invite := [...]string{
			"桃桃画下%s，把画送给了%s。",
			"团子照着%s烤了两块小饼，请%s尝尝。",
			"小露在信里写下%s，捎给了%s。",
		}[who]
		thought := [...]string{"画里还藏了个秘密。", "小心，刚出炉！", "信送到了！"}[who]
		v.remember(storyID, at, fmt.Sprintf(invite, inspiration, neighbors[friend].name), thought, selected, who, friend)
		v.meetings[step%bondWindow] = [2]int{who, friend}
		return
	}
	pair := exchanges[who][friend]
	if stage == 1 {
		v.remember(storyID, at, pair.reply, pair.thought, selected, friend, who)
		return
	}
	text := pair.ending
	if v.bond(who, friend) >= 4 {
		text = pair.familiar
	}
	if seed%7 == 0 {
		surprise := [...]string{"一滴露珠映出了两张笑脸。", "蝴蝶也来凑热闹。", "晚霞把影子拉成了好朋友。", "一只萤火虫替他们点亮了路。"}
		text += surprise[phaseAt(step)]
	}
	v.remember(storyID, at, text, "明天还想和"+neighbors[friend].name+"一起玩。", selected, who, friend)
	v.meetings[step%bondWindow] = [2]int{who, friend}
}
