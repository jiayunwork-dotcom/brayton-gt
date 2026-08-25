package report

import (
	"fmt"
	"strings"
)

type Line struct {
	Key   string
	Value string
}

type Builder struct {
	lines []Line
}

func (b *Builder) Add(key string, v float64, prec int) {
	b.lines = append(b.lines, Line{Key: key, Value: fmt.Sprintf("%.*f", prec, v)})
}

func (b *Builder) AddBool(key string, v bool) {
	b.lines = append(b.lines, Line{Key: key, Value: fmt.Sprintf("%v", v)})
}

func (b *Builder) String() string {
	var sb strings.Builder
	for _, l := range b.lines {
		sb.WriteString(fmt.Sprintf("%s = %s\n", l.Key, l.Value))
	}
	return sb.String()
}

func RenderTemps(t1, t2, t3, t4 float64) string {
	return fmt.Sprintf("T1=%.2f T2=%.2f T3=%.2f T4=%.2f (K)", t1, t2, t3, t4)
}
