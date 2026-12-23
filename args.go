package cli

type Args interface {
	// Get returns the zero-based nth argument, or an empty string if out of
	// range.
	Get(n int) string
	// First returns the first argument, or an empty string if none exist.
	First() string
	// Tail returns a copy of every argument after the first, or an empty slice
	// if fewer than two arguments are present.
	Tail() []string
	// Len returns the number of positional arguments.
	Len() int
	// Present reports whether at least one positional argument is present.
	Present() bool
	// Slice returns a copy of all positional arguments.
	Slice() []string
}

type args []string

func (a *args) Get(n int) string {
	if len(*a) > n {
		return (*a)[n]
	}
	return ""
}

func (a *args) First() string {
	return a.Get(0)
}

func (a *args) Tail() []string {
	if a.Len() >= 2 {
		tail := []string((*a)[1:])
		ret := make([]string, len(tail))
		copy(ret, tail)
		return ret
	}
	return []string{}
}

func (a *args) Len() int {
	return len(*a)
}

func (a *args) Present() bool {
	return a.Len() != 0
}

func (a *args) Slice() []string {
	ret := make([]string, len(*a))
	copy(ret, *a)
	return ret
}
