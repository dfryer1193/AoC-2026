// https://adventofcode.com/2026/day/5
package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dfryer1193/AoC-2026/internal/runner"
	"github.com/dfryer1193/mjolnir/utils/set"
)

type operation string

const (
	NONE operation = "none"
	MULT operation = "mult"
	DIV  operation = "div"
	OCT  operation = "oct"
	CONV operation = "conv"
	BKSP operation = "bksp"
)

type button struct {
	v1       *val
	v2       *val
	op       operation
	hasValue bool
}

func (b *button) String() string {
	out := "["
	switch b.op {
	case NONE:
		out += b.v1.str
	case MULT:
		out += "*" + b.v1.str
	case DIV:
		out += "/" + b.v1.str
	case OCT:
		out += "oct"
	case CONV:
		out += b.v1.str + "->" + b.v2.str
	case BKSP:
		out += "bksp"
	}
	return out + "]"
}

func valInt(n int) *val {
	return &val{
		num: n,
		str: strconv.Itoa(n),
	}
}

func valStr(s string) *val {
	n, _ := strconv.Atoi(s)
	return &val{
		num: n,
		str: s,
	}
}

type val struct {
	num int
	str string
}

func (v *val) append(v2 val) {
	if v.num == 0 {
		v.num = v2.num
		v.str = v2.str
		return
	}
	v.str += v2.str
	v.num = (v.num * 10) + v2.num
}

func (v *val) bksp() {
	if v.num == 0 {
		return
	}

	v.str = v.str[:len(v.str)-1]
	v.num, _ = strconv.Atoi(v.str)
}

func (v *val) mult(v2 val) {
	v.num *= v2.num
	v.str = strconv.Itoa(v.num)
}

func (v *val) div(v2 val) {
	v.num /= v2.num
	v.str = strconv.Itoa(v.num)
}

func (v *val) octal() {
	v.str = strconv.FormatInt(int64(v.num), 8)
	v.num, _ = strconv.Atoi(v.str)
}

func (v *val) conv(prev val, repl val) {
	v.str = strings.ReplaceAll(v.str, prev.str, repl.str)
	v.num, _ = strconv.Atoi(v.str)
}

func (v *val) String() string {
	return v.str
}

func main() {
	runner.Main(part1, part2)
}

func part1(input string) any {
	buttonTxt := strings.Split(input, " ")
	buttons := parseButtons(buttonTxt)
	counted := set.New[int]()
	out := 0
	for _, button := range buttons {
		val1 := valInt(0)
		val1 = eval(val1, button)
		if !counted.Contains(val1.num) {
			out += val1.num
			counted.Add(val1.num)
		}
		fmt.Println(val1.String(), ":", button.String())
		for _, button2 := range buttons {
			val2 := valInt(val1.num)
			val2 = eval(val2, button2)
			if !counted.Contains(val2.num) {
				out += val2.num
				counted.Add(val2.num)
			}
			fmt.Println(val2.String(), ": ", button.String(), button2.String())
			for _, button3 := range buttons {
				val3 := valInt(val2.num)
				val3 = eval(val3, button3)
				if !counted.Contains(val3.num) {
					out += val3.num
					counted.Add(val3.num)
				}
				fmt.Println(val3.String(), ": ", button.String(), button2.String(), button3.String())
			}
		}
	}

	return out
}

func part2(input string) any {
	buttonTxt := strings.Split(input, " ")
	buttons := parseButtons(buttonTxt)
	counted := set.New[int]()
	return recurse(buttons, *valInt(0), counted)
}

func recurse(buttons []button, baseVal val, visited set.Set[int]) int {
	sum := 0
	for _, b := range buttons {
		newVal := valInt(baseVal.num)
		newVal = eval(newVal, b)
		if len(newVal.str) > 4 {
			continue
		}
		if visited.Contains(newVal.num) {
			continue
		}
		visited.Add(newVal.num)
		sum += newVal.num
		sum += recurse(buttons, *newVal, visited)
	}

	return sum
}

func parseButtons(buttonsTxt []string) []button {
	buttons := make([]button, 0, len(buttonsTxt))

	for _, txt := range buttonsTxt {
		buttons = append(buttons, parseButton(txt))
	}

	return buttons
}

func parseButton(btnTxt string) button {
	if strings.Contains(btnTxt, "oct") {
		return button{op: OCT}
	}

	if strings.Contains(btnTxt, "bksp") {
		return button{op: BKSP}
	}

	if strings.Contains(btnTxt, "->") {
		i := strings.Index(btnTxt, "->")
		v1 := valStr(btnTxt[1:i])
		v2 := valStr(btnTxt[i+2 : len(btnTxt)-1])
		return button{
			v1:       v1,
			v2:       v2,
			op:       CONV,
			hasValue: true,
		}
	}

	if strings.Contains(btnTxt, "*") {
		v1 := valStr(btnTxt[2 : len(btnTxt)-1])
		return button{
			v1:       v1,
			op:       MULT,
			hasValue: true,
		}
	}

	if strings.Contains(btnTxt, "/") {
		v1 := valStr(btnTxt[2 : len(btnTxt)-1])
		return button{
			v1:       v1,
			op:       DIV,
			hasValue: true,
		}
	}

	v1 := valStr(btnTxt[1 : len(btnTxt)-1])
	return button{
		v1:       v1,
		op:       NONE,
		hasValue: true,
	}
}

func eval(init *val, b button) *val {
	switch b.op {
	case NONE:
		init.append(*b.v1)
	case MULT:
		init.mult(*b.v1)
	case DIV:
		init.div(*b.v1)
	case OCT:
		init.octal()
	case CONV:
		init.conv(*b.v1, *b.v2)
	case BKSP:
		init.bksp()
	}

	return init
}
