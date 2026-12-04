package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZSt11__terminatePFvvE(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	v3 = m.G0
	m.T0[l0].(func(*base.Module))(m)
	v5 = m.ExcPending
	if v5 != 0 {
		v10 = int32(m.ExcTag)
		v11 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v10 == int32(1) {
			m.G0 = v3
			v17 = F___cxa_begin_catch(m, int32(v11))
			v18 = m.ExcPending
			if v18 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				v30 = m.ExcPending
				if v30 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				F___abort_message(m, int32(8548043), int32(0))
				v22 = m.ExcPending
				if v22 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					v30 = m.ExcPending
					if v30 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			m.ExcPending = 1
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			v30 = m.ExcPending
			if v30 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		F___abort_message(m, int32(8681459), int32(0))
		v9 = m.ExcPending
		if v9 != 0 {
			v10 = int32(m.ExcTag)
			v11 = int64(m.ExcVals[0])
			m.ExcPending = 0
			if v10 == int32(1) {
				m.G0 = v3
				v17 = F___cxa_begin_catch(m, int32(v11))
				v18 = m.ExcPending
				if v18 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					v30 = m.ExcPending
					if v30 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					F___abort_message(m, int32(8548043), int32(0))
					v22 = m.ExcPending
					if v22 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						v30 = m.ExcPending
						if v30 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				m.ExcPending = 1
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				v30 = m.ExcPending
				if v30 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZSt17rethrow_exceptionSt13exception_ptr(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F___cxa_rethrow_primary_exception(m, v2)
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		F__ZSt9terminatev(m)
		mBase = m.M
		v6 = m.ExcPending
		if v6 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
