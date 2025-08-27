package exapunksgo

import (
	"fmt"
	"os"
	"strings"

	"github.com/voidwyrm-2/parbyte"
)

func Parse(path string) (*Solution, error) {
	fr, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer fr.Close()

	s := &Solution{}

	decoder := parbyte.NewDecoder(fr, nil)

	err = decoder.Decode(&s)
	if err != nil {
		return nil, err
	}

	return s, nil
}

type Solution struct {
	Magic               [4]byte
	ID, Name            string
	Wins                int32
	RedshiftProgramSize int32
	Stats               []Win
	Exas                []Exa
}

func (s *Solution) String() string {
	sb := &strings.Builder{}

	fmt.Fprintf(sb, `ID: %s
Name: %s
Wins: %d
RedshiftProgramSize: %d

Stats:`+"\n",
		s.ID,
		s.Name,
		s.Wins,
		s.RedshiftProgramSize,
	)

	for _, stat := range s.Stats {
		for line := range strings.SplitSeq(stat.String(), "\n") {
			sb.WriteString(" ")
			sb.WriteString(line)
			sb.WriteByte('\n')
		}
	}

	sb.WriteString("\nExas:\n")

	for _, exa := range s.Exas {
		sb.WriteString(exa.String())
		sb.WriteString("\n\n")
	}

	return strings.TrimSpace(sb.String())
}

type WinType int32

const (
	WinCycle WinType = iota
	WinSize
	WinActivity
)

func (wt WinType) String() string {
	switch wt {
	case WinCycle:
		return "Cycle"
	case WinSize:
		return "Size"
	case WinActivity:
		return "Activity"
	default:
		panic(fmt.Sprintf("Invalid WinType %d", wt))
	}
}

type Win struct {
	Type  WinType
	Value int32
}

func (w Win) String() string {
	return fmt.Sprintf("%s: %d", w.Type, w.Value)
}

type Exa struct {
	Lead          byte
	Name, Source  string
	DisplayStatus bool
	MMode         bool
	Bitmap        [100]bool
}

func (e Exa) String() string {
	sb := &strings.Builder{}

	fmt.Fprintf(sb, "Name: %s\n", e.Name)

	sb.WriteString("Display as ")

	if e.DisplayStatus {
		sb.WriteString("collapsed")
	} else {
		sb.WriteString("unrolled")
	}

	sb.WriteByte('\n')

	if e.MMode {
		sb.WriteString("Local")
	} else {
		sb.WriteString("Global")
	}

	sb.WriteString(" M\n")

	sb.WriteString("Bitmap:\n")

	i := 1
	for _, pixel := range e.Bitmap {
		if pixel {
			sb.WriteByte('*')
		} else {
			sb.WriteByte(' ')
		}

		if i == 10 {
			sb.WriteByte('\n')
			i = 0
		}

		i++
	}

	sb.WriteString("Source:\n")
	sb.WriteString(e.Source)
	sb.WriteString("\n:End")

	return sb.String()
}
