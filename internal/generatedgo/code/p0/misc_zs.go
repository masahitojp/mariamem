package p0

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZSt12__unexpectedPFvvE(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	m.T0[l0].(func(*base.Module))(m)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		F___abort_message(m, int32(8681499), int32(0))
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
