package p7

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZNSt3__217__assoc_sub_state9__executeEv(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m, int32(3))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
