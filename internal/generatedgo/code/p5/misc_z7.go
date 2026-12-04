package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
	if l0 != 0 {
		if l3 == int32(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825763), int32(8706166), int32(21470))
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = l4
			v18 = F_vasprintf(m, v9+int32(12), l3, l4)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				if v18 == int32(-1) {
					v23 = F___wrap_malloc(m, int32(1024))
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v23
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
						v28 = F_vsnprintf(m, v23, int32(1024), l3, v27)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return
						} else {
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v31
							F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l0, l1, l2, v9)
							mBase = m.M
							v34 = m.ExcPending
							if v34 != 0 {
								return
							} else {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								if v35 == int32(0) {
								} else {
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v39 == int32(0) {
									} else {
										v43 = F_malloc_usable_size(m, v35)
										mBase = m.M
										v46 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v43))
									}
								}
								F_dlfree(m, v35)
								mBase = m.M
								m.G0 = v9 + int32(16)
								return
							}
						}
					}
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v31
					F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l0, l1, l2, v9)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						if v35 == int32(0) {
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v39 == int32(0) {
							} else {
								v43 = F_malloc_usable_size(m, v35)
								mBase = m.M
								v46 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v43))
							}
						}
						F_dlfree(m, v35)
						mBase = m.M
						m.G0 = v9 + int32(16)
						return
					}
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825881), int32(8706166), int32(21469))
		mBase = m.M
		v55 = m.ExcPending
		if v55 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
