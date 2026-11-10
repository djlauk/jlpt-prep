package content

import "fmt"

// Problem is a load error with location. Line is 1-based; 0 means the
// whole file.
type Problem struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

func (p Problem) String() string {
	if p.Line == 0 {
		return fmt.Sprintf("%s: %s", p.File, p.Message)
	}
	return fmt.Sprintf("%s:%d: %s", p.File, p.Line, p.Message)
}

// reporter collects problems for one file.
type reporter struct {
	file     string
	problems []Problem
}

func (r *reporter) add(line int, format string, args ...any) {
	r.problems = append(r.problems, Problem{File: r.file, Line: line, Message: fmt.Sprintf(format, args...)})
}

// mark returns the current problem count; failedSince reports whether
// problems were added after mark.
func (r *reporter) mark() int { return len(r.problems) }

func (r *reporter) failedSince(mark int) bool { return len(r.problems) > mark }
