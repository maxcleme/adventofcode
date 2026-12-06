package _05

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type microwave struct {
	cmds commands
}

type command interface {
	apply(n int) int
}

type octalCmd struct {
}

func (octal octalCmd) apply(n int) int {
	v := strconv.Itoa(n)
	v = fmt.Sprintf("%o", n)
	n, _ = strconv.Atoi(v)
	return n
}

type backspaceCmd struct{}

func (backspace backspaceCmd) apply(n int) int {
	v := strconv.Itoa(n)
	v = v[:len(v)-1]
	if v == "" {
		return 0
	}
	n, _ = strconv.Atoi(v)
	return n
}

type appendCmd struct {
	value int
}

func (append appendCmd) apply(n int) int {
	v := strconv.Itoa(n) + strconv.Itoa(append.value)
	n, _ = strconv.Atoi(v)
	return n
}

type multiplyCmd struct {
	value int
}

func (m multiplyCmd) apply(n int) int {
	return n * m.value
}

type divideCmd struct {
	value int
}

func (divide divideCmd) apply(n int) int {
	return n / divide.value
}

type replaceCmd struct {
	from int
	to   int
}

func (replace replaceCmd) apply(n int) int {
	v := strconv.Itoa(n)
	v = strings.ReplaceAll(v, strconv.Itoa(replace.from), strconv.Itoa(replace.to))
	n, _ = strconv.Atoi(v)
	return n
}

func newMicrowave(input string) (microwave, error) {
	var m microwave
	cmds := strings.Split(input, " ")
	for _, i := range cmds {
		cmd, err := parseCommand(strings.TrimSpace(i))
		if err != nil {
			return microwave{}, err
		}
		m.cmds = append(m.cmds, cmd)
	}
	return m, nil
}

func parseCommand(input string) (command, error) {
	if ok, _ := regexp.MatchString(`^\[oct]$`, input); ok {
		return &octalCmd{}, nil
	}
	if ok, _ := regexp.MatchString(`^\[bksp]$`, input); ok {
		return &backspaceCmd{}, nil
	}
	if groups := regexp.MustCompile(`^\[(\d+)]$`).FindAllStringSubmatch(input, -1); len(groups) > 0 {
		g := groups[0][1]
		v, err := strconv.Atoi(g)
		if err != nil {
			return nil, err
		}
		return &appendCmd{value: v}, nil
	}
	if groups := regexp.MustCompile(`^\[/(\d+)]$`).FindAllStringSubmatch(input, -1); len(groups) > 0 {
		g := groups[0][1]
		v, err := strconv.Atoi(g)
		if err != nil {
			return nil, err
		}
		return &divideCmd{value: v}, nil
	}
	if groups := regexp.MustCompile(`^\[\*(\d+)]$`).FindAllStringSubmatch(input, -1); len(groups) > 0 {
		g := groups[0][1]
		v, err := strconv.Atoi(g)
		if err != nil {
			return nil, err
		}
		return &multiplyCmd{value: v}, nil
	}
	if groups := regexp.MustCompile(`^\[(\d+)->(\d+)]$`).FindAllStringSubmatch(input, -1); len(groups) > 0 {
		g1 := groups[0][1]
		g2 := groups[0][2]
		v1, err := strconv.Atoi(g1)
		if err != nil {
			return nil, err
		}
		v2, err := strconv.Atoi(g2)
		if err != nil {
			return nil, err
		}
		return &replaceCmd{from: v1, to: v2}, nil
	}
	return nil, fmt.Errorf("invalid command: %s", input)
}

func (m microwave) sumCombinations(maxPress int) int {
	s := 0
	seen := map[int]struct{}{}
	for i := range m.combinations(maxPress) {
		if _, ok := seen[i]; ok {
			continue
		}
		s += i
		seen[i] = struct{}{}
	}
	return s
}

func (m microwave) combinations(maxPress int) <-chan int {
	c := make(chan int)
	go func() {
		for _, cmds := range m.cmds.combinations(nil, maxPress) {
			c <- cmds.apply(0)
		}
		close(c)
	}()
	return c
}

func (m microwave) sumUniqueNumber() int {
	seen := map[int]struct{}{}
	candidates := []int{0}
	for {
		var next []int
		for _, c := range candidates {
			for _, cmd := range m.cmds {
				n := cmd.apply(c)
				if v := strconv.Itoa(n); len(v) > 4 {
					n = c
				}
				if _, ok := seen[n]; !ok {
					next = append(next, n)
				}
				seen[n] = struct{}{}
			}
		}
		if len(next) == 0 {
			break
		}
		candidates = next
	}
	sum := 0
	for i := range seen {
		sum += i
	}
	return sum
}

type commands []command

func (cmds commands) combinations(from []commands, maxPress int) []commands {
	if maxPress == 0 {
		return from
	}
	if len(from) == 0 {
		var results []commands
		for _, cmd := range cmds {
			results = append(results, []command{cmd})
		}
		return cmds.combinations(results, maxPress-1)
	}
	var results []commands
	for _, head := range from {
		for _, cmd := range cmds {
			results = append(results, append(head, cmd))
		}
	}
	return cmds.combinations(results, maxPress-1)
}

func (cmds commands) apply(n int) int {
	for _, cmd := range cmds {
		n = cmd.apply(n)
	}
	return n
}
