package p5

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F___cxa_allocate_dependent_exception(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	v3 = F__ZN10__cxxabiv130__aligned_malloc_with_fallbackEm(m, int32(80))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			base.MemoryFill(m, v3, int32(0), int32(80))
			return v3
		} else {
			F__ZSt9terminatev(m)
			v12 = m.ExcPending
			if v12 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
