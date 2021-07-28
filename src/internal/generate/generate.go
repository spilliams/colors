package generate

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math"

	"github.com/spilliams/colors/src/pkg/color"
)

func Generator(ruleFileName string) (*RuleFile, error) {
	// read the file
	ruleData, err := ioutil.ReadFile(ruleFileName)
	if err != nil {
		return nil, err
	}
	var ruleFile *RuleFile

	if err = json.Unmarshal(ruleData, &ruleFile); err != nil {
		return nil, err
	}

	return ruleFile, nil
}

type RuleFile struct {
	ColorMap map[string]string `json:"colorMap"`
	Unknowns []string          `json:"generate"`
	Rules    []*Rule

	generated []*color.Color
}

type Rule struct {
	FG string  `json:"fg"`
	BG string  `json:"bg"`
	CR float64 `json:"cr"`
}

func (rf *RuleFile) String() string {
	m, err := json.MarshalIndent(rf, "", "  ")
	var s string
	if err != nil {
		s = fmt.Sprintf("error marshaling color map: %v", err)
	} else {
		s = string(m)
	}
	return s
}

func (rf *RuleFile) Generate() error {
	rf.generated = []*color.Color{}

	// fill in colorMap
	colorMap := map[string]*color.Color{}
	for name, hex := range rf.ColorMap {
		c, err := color.NewFromHex(name, hex)
		if err != nil {
			return err
		}
		colorMap[name] = c
	}

	// start with a list of empty colors
	unknowns := make([]*color.Color, len(rf.Unknowns))
	for i, name := range rf.Unknowns {
		unknowns[i] = color.NewFromRGB(name, 0, 0, 0)
	}

	success := false
	for {
		// check if unknowns are valid
		valid, err := assertRulesValid(merge(colorMap, unknowns), rf.Rules)
		if err != nil {
			return err
		}
		if valid {
			success = true
			break
		}

		// check if we can try another iteration
		if !canIterate(unknowns) {
			break
		}
		unknowns = iterate(unknowns)
	}

	if !success {
		return fmt.Errorf("No valid iterations were found")
	}

	rf.generated = unknowns

	return nil
}

func (rf *RuleFile) Generated() []*color.Color {
	return rf.generated
}

func merge(colorMap map[string]*color.Color, add []*color.Color) map[string]*color.Color {
	for _, c := range add {
		colorMap[c.Name()] = c
	}
	return colorMap
}

func assertRulesValid(colorMap map[string]*color.Color, rules []*Rule) (bool, error) {
	// fmt.Println(colorMap)
	for _, r := range rules {
		fg, ok := colorMap[r.FG]
		if !ok {
			return false, fmt.Errorf("Rule uses %s as foreground, but that wasn't in the color map", r.FG)
		}
		bg, ok := colorMap[r.BG]
		if !ok {
			return false, fmt.Errorf("Rule uses %s as background, but that wasn't in the color map", r.BG)
		}
		if fg.ContrastRatio(bg) < r.CR {
			return false, nil
		}
	}
	return true, nil
}

const delta = 32 / 255.0

func canIterate(colors []*color.Color) bool {
	for _, c := range colors {
		if r := c.RedDecimal(); r < 1 {
			return true
		}
		if g := c.GreenDecimal(); g < 1 {
			return true
		}
		if b := c.BlueDecimal(); b < 1 {
			return true
		}
	}
	return false
}

func iterate(colors []*color.Color) []*color.Color {
	incrementNext := true
	index := 0
	for incrementNext {
		if index >= len(colors) {
			return colors
		}
		colors[index], incrementNext = increment(colors[index])
		index++
	}
	return colors
}

func increment(c *color.Color) (*color.Color, bool) {
	r := c.RedDecimal()
	g := c.GreenDecimal()
	b := c.BlueDecimal()

	if r == 1.0 && g == 1.0 && b == 1.0 {
		return color.NewFromRGB(c.Name(), 0, 0, 0), true
	}

	if b < 1.0 {
		b = math.Min(b+delta, 1.0)
		return color.NewFromRGBDecimal(c.Name(), r, g, b), false
	}

	b = 0
	if g < 1.0 {
		g = math.Min(g+delta, 1.0)
		return color.NewFromRGBDecimal(c.Name(), r, g, b), false
	}

	g = 0
	r = math.Min(r+delta, 1.0)
	return color.NewFromRGBDecimal(c.Name(), r, g, b), false
}
