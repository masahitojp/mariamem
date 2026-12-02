package p1

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZSt14set_unexpectedPFvvE(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	if l0 != 0 {
		v4 = l0
	} else {
		v4 = int32(11)
	}
	v6 = base.AtomicRmwXchg32(m, int32(0), int32(18126552), v4)
	return v6
}
