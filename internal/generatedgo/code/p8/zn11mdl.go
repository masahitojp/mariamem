package p8

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZN11MDL_context23release_statement_locksEv(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = int32(0)
	F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket(m, l0, v2, v2)
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		return
	}
}
