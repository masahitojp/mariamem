package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___cxa_current_exception_type(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	v1 = int32(0)
	v3 = m.G1
	v5 = v3 + int32(348)
	if v5 == int32(0) {
		v18 = v1
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		if v8 == int32(0) {
			v18 = v1
		} else {
			v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 8)))
			if v11&int64(-256) != int64(4849336966747728640) {
				v18 = v1
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				v18 = v16
			}
		}
	}
	return v18
}
func F___cxa_end_catch(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	v5 = m.G0
	v6 = m.G1
	v8 = v6 + int32(348)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v9 == int32(0) {
		return
	} else {
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 8)))
		if v12&int64(-256) == int64(4849336966747728640) {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
			if v17 < int32(0) {
				v21 = v17 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v21
				if v21 != 0 {
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
					v64 = v23
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v64
				}
				return
			} else {
				v25 = v17 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v25
				if v25 != 0 {
					return
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v27
					v29 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 1))))
					if v29 == int64(1) {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
						F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, v9)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return
						} else {
							v37 = v32 - int32(80)
							v41 = base.AtomicRmwAdd32(m, v37, int32(44), int32(-1))
							if v41 != int32(1) {
								return
							} else {
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
								if v44 == int32(0) {
									F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, v37)
									mBase = m.M
									v67 = m.ExcPending
									if v67 != 0 {
										m.ExcPending = 0
										m.G0 = v5
										F__ZSt9terminatev(m)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										return
									}
								} else {
									v49 = m.T0[v44].(func(*base.Module, int32) int32)(m, v37+int32(80))
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										m.ExcPending = 0
										m.G0 = v5
										F__ZSt9terminatev(m)
										mBase = m.M
										v56 = m.ExcPending
										if v56 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, v37)
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											m.ExcPending = 0
											m.G0 = v5
											F__ZSt9terminatev(m)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											return
										}
									}
								}
							}
						}
					} else {
						v37 = v9
						v41 = base.AtomicRmwAdd32(m, v37, int32(44), int32(-1))
						if v41 != int32(1) {
							return
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
							if v44 == int32(0) {
								F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, v37)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									m.ExcPending = 0
									m.G0 = v5
									F__ZSt9terminatev(m)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return
								}
							} else {
								v49 = m.T0[v44].(func(*base.Module, int32) int32)(m, v37+int32(80))
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									m.ExcPending = 0
									m.G0 = v5
									F__ZSt9terminatev(m)
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, v37)
									mBase = m.M
									v67 = m.ExcPending
									if v67 != 0 {
										m.ExcPending = 0
										m.G0 = v5
										F__ZSt9terminatev(m)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										return
									}
								}
							}
						}
					}
				}
			}
		} else {
			F__Unwind_DeleteException(m, v9+int32(48))
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return
			} else {
				v64 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v64
				return
			}
		}
	}
}
func F___cxa_get_exception_ptr(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(8))), 0, 4)))
	return v4
}
