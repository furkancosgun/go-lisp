package strlib

import (
	"go-lisp/pkg/core"
	"strings"
	"unicode/utf8"
)

type StringLengthFunction struct{}

func (f *StringLengthFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for str-length")
	}

	str, ok := args[0].(*core.StringValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected string for str-length")
	}

	return &core.NumberValue{Val: float64(utf8.RuneCountInString(str.Val))}, nil
}

type StringConcatFunction struct{}

func (f *StringConcatFunction) Apply(args []core.Value) (core.Value, error) {
	var sb strings.Builder
	for _, arg := range args {
		str, ok := arg.(*core.StringValue)
		if !ok {
			return nil, core.NewRuntimeError("Expected string for str-concat")
		}
		sb.WriteString(str.Val)
	}
	return &core.StringValue{Val: sb.String()}, nil
}

// --- New String Functions ---

type SubstringFunction struct{}

func (f *SubstringFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 3 {
		return nil, core.NewRuntimeError("Expected 3 arguments for substring (string, start, end)")
	}

	str, ok := args[0].(*core.StringValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected string for first argument")
	}

	start, ok1 := args[1].(*core.NumberValue)
	end, ok2 := args[2].(*core.NumberValue)

	if !ok1 || !ok2 {
		return nil, core.NewRuntimeError("Expected numbers for start and end indices")
	}

	runes := []rune(str.Val)
	s := int(start.Val)
	e := int(end.Val)

	if s < 0 || e > len(runes) || s > e {
		return nil, core.NewRuntimeError("Invalid substring indices")
	}

	return &core.StringValue{Val: string(runes[s:e])}, nil
}

type ToUpperFunction struct{}

func (f *ToUpperFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for to-upper")
	}

	str, ok := args[0].(*core.StringValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected string for to-upper")
	}

	return &core.StringValue{Val: strings.ToUpper(str.Val)}, nil
}

type ToLowerFunction struct{}

func (f *ToLowerFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for to-lower")
	}

	str, ok := args[0].(*core.StringValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected string for to-lower")
	}

	return &core.StringValue{Val: strings.ToLower(str.Val)}, nil
}

// --- Extended String Functions (Phase 5) ---

type SplitFunction struct{}

func (f *SplitFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for str-split (string sep)")
	}
	str, ok1 := args[0].(*core.StringValue)
	sep, ok2 := args[1].(*core.StringValue)
	if !ok1 || !ok2 {
		return nil, core.NewRuntimeError("Expected strings for str-split")
	}

	parts := strings.Split(str.Val, sep.Val)
	var elems []core.Value
	for _, p := range parts {
		elems = append(elems, &core.StringValue{Val: p})
	}
	return &core.ListValue{Elements: elems}, nil
}

type JoinFunction struct{}

func (f *JoinFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for str-join (list sep)")
	}
	list, ok1 := args[0].(*core.ListValue)
	sep, ok2 := args[1].(*core.StringValue)
	if !ok1 || !ok2 {
		return nil, core.NewRuntimeError("Expected list and separator for str-join")
	}

	var strParts []string
	for _, el := range list.Elements {
		s, ok := el.(*core.StringValue)
		if !ok {
			return nil, core.NewRuntimeError("List for str-join must contain strings")
		}
		strParts = append(strParts, s.Val)
	}
	return &core.StringValue{Val: strings.Join(strParts, sep.Val)}, nil
}

type ReplaceFunction struct{}

func (f *ReplaceFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 3 {
		return nil, core.NewRuntimeError("Expected 3 arguments for str-replace (s old new)")
	}
	s, ok1 := args[0].(*core.StringValue)
	oldS, ok2 := args[1].(*core.StringValue)
	newS, ok3 := args[2].(*core.StringValue)
	if !ok1 || !ok2 || !ok3 {
		return nil, core.NewRuntimeError("Expected strings for str-replace")
	}
	return &core.StringValue{Val: strings.ReplaceAll(s.Val, oldS.Val, newS.Val)}, nil
}

type TrimFunction struct{}

func (f *TrimFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for str-trim")
	}
	s, ok := args[0].(*core.StringValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected string for str-trim")
	}
	return &core.StringValue{Val: strings.TrimSpace(s.Val)}, nil
}

type IndexFunction struct{}

func (f *IndexFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for str-index (s substr)")
	}
	s, ok1 := args[0].(*core.StringValue)
	sub, ok2 := args[1].(*core.StringValue)
	if !ok1 || !ok2 {
		return nil, core.NewRuntimeError("Expected strings for str-index")
	}
	return &core.NumberValue{Val: float64(strings.Index(s.Val, sub.Val))}, nil
}

type ContainsFunction struct{}

func (f *ContainsFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for str-contains? (s substr)")
	}
	s, ok1 := args[0].(*core.StringValue)
	sub, ok2 := args[1].(*core.StringValue)
	if !ok1 || !ok2 {
		return nil, core.NewRuntimeError("Expected strings for str-contains?")
	}
	return &core.BooleanValue{Val: strings.Contains(s.Val, sub.Val)}, nil
}

type HasPrefixFunction struct{}

func (f *HasPrefixFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for str-prefix? (s prefix)")
	}
	s, ok1 := args[0].(*core.StringValue)
	pre, ok2 := args[1].(*core.StringValue)
	if !ok1 || !ok2 {
		return nil, core.NewRuntimeError("Expected strings for str-prefix?")
	}
	return &core.BooleanValue{Val: strings.HasPrefix(s.Val, pre.Val)}, nil
}

type HasSuffixFunction struct{}

func (f *HasSuffixFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for str-suffix? (s suffix)")
	}
	s, ok1 := args[0].(*core.StringValue)
	suf, ok2 := args[1].(*core.StringValue)
	if !ok1 || !ok2 {
		return nil, core.NewRuntimeError("Expected strings for str-suffix?")
	}
	return &core.BooleanValue{Val: strings.HasSuffix(s.Val, suf.Val)}, nil
}

type CompareFunction struct{}

func (f *CompareFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for str-compare")
	}
	a, ok1 := args[0].(*core.StringValue)
	b, ok2 := args[1].(*core.StringValue)
	if !ok1 || !ok2 {
		return nil, core.NewRuntimeError("Expected strings for str-compare")
	}
	return &core.NumberValue{Val: float64(strings.Compare(a.Val, b.Val))}, nil
}

type EqualFunction struct{}

func (f *EqualFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for str-equal?")
	}
	a, ok1 := args[0].(*core.StringValue)
	b, ok2 := args[1].(*core.StringValue)
	if !ok1 || !ok2 {
		return nil, core.NewRuntimeError("Expected strings for str-equal?")
	}
	return &core.BooleanValue{Val: a.Val == b.Val}, nil
}
