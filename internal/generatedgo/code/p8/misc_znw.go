package p8

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZnwmSt11align_val_tRKSt9nothrow_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	v4 = m.G0
	v5 = F__ZnwmSt11align_val_t(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		v7 = int32(m.ExcTag)
		v8 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v7 == int32(1) {
			m.G0 = v4
			v14 = F___cxa_begin_catch(m, int32(v8))
			v15 = m.ExcPending
			if v15 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				F___cxa_end_catch(m)
				v17 = m.ExcPending
				if v17 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v20 = int32(0)
					return v20
				}
			}
		} else {
			m.ExcPending = 1
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		v20 = v5
		return v20
	}
}
