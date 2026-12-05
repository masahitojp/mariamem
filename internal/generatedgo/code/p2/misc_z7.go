package p2

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__Z7yyerrorPKc(m *base.Module) {
	var v1 int32
	_ = v1
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v1 = int32(0)
	v3 = m.G0
	v5 = v3 - int32(144)
	m.G0 = v5
	base.MemoryFill(m, v5+int32(4), v1, int32(140))
	v14 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v5+int32(4))
	v15 = m.ExcPending
	if v15 != 0 {
		v19 = v1
		m.ExcPending = 0
		m.G0 = v5
		F__ZN2ib5fatalD2Ev(m, v19)
		v25 = m.ExcPending
		if v25 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m, v14, int32(8602757))
		v18 = m.ExcPending
		if v18 != 0 {
			v19 = v14
			m.ExcPending = 0
			m.G0 = v5
			F__ZN2ib5fatalD2Ev(m, v19)
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			F__ZN2ib5fatalD2Ev(m, v14)
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
