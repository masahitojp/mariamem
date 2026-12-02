package p3

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZnwmRKSt9nothrow_t(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	v3 = m.G0
	v4 = F__Znwm(m, l0)
	v5 = m.ExcPending
	if v5 != 0 {
		v6 = int32(m.ExcTag)
		v7 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v6 == int32(1) {
			m.G0 = v3
			v13 = F___cxa_begin_catch(m, int32(v7))
			v14 = m.ExcPending
			if v14 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				F___cxa_end_catch(m)
				v16 = m.ExcPending
				if v16 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v19 = int32(0)
					return v19
				}
			}
		} else {
			m.ExcPending = 1
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		v19 = v4
		return v19
	}
}
