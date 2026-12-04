package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11ha_innobase10table_typeEv(m *base.Module, l0 int32) int32 {
	return int32(16880260)
}
func F__ZNK11ha_innobase12get_row_typeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v78 int32
	_ = v78
	v4 = int32(-1)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	if v5 == int32(0) {
		v66 = v4
		return v66
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
		if v8 == int32(0) {
			v66 = v4
			return v66
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
			if v11&int32(1) == int32(0) {
				v16 = int32(4)
				v18 = v11 & int32(16318)
				if v18 == int32(0) {
					v66 = v16
					return v66
				} else {
					if v18 != int32(12288) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v66 = v16
						return v66
					}
				}
			} else {
				v26 = int32(base.Ui32(v11)>>(uint(int32(1))%32)) & int32(15)
				if v26 != 0 {
					if v11&int32(32) == int32(0) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if base.Ui32(int32(5)) < base.Ui32(v26) {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
							if base.Ui32(v34) < base.Ui32(v26) {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if base.Ui32(int32(14)) < base.Ui32(v34) {
									F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v42 = int32(base.Ui32(v11)>>(uint(int32(8))%32)) & int32(15)
									if base.Ui32(int32(9)) <= base.Ui32(v42-int32(1)) {
										if v42 != 0 {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
											mBase = m.M
											v78 = m.ExcPending
											if v78 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v11&int32(128) == int32(0) {
												if v11&int32(32) == int32(0) {
													v66 = int32(5)
												} else {
													if v11&int32(30) != 0 {
														v64 = int32(3)
													} else {
														v64 = int32(2)
													}
													v66 = v64
												}
												return v66
											} else {
												F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
												mBase = m.M
												v78 = m.ExcPending
												if v78 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											}
										}
									} else {
										if v11&int32(128) == int32(0) {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
											mBase = m.M
											v78 = m.ExcPending
											if v78 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v26 != 0 {
												F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
												mBase = m.M
												v78 = m.ExcPending
												if v78 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v11&int32(32) == int32(0) {
													v66 = int32(5)
												} else {
													if v11&int32(30) != 0 {
														v64 = int32(3)
													} else {
														v64 = int32(2)
													}
													v66 = v64
												}
												return v66
											}
										}
									}
								}
							}
						}
					}
				} else {
					v42 = int32(base.Ui32(v11)>>(uint(int32(8))%32)) & int32(15)
					if base.Ui32(int32(9)) <= base.Ui32(v42-int32(1)) {
						if v42 != 0 {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v11&int32(128) == int32(0) {
								if v11&int32(32) == int32(0) {
									v66 = int32(5)
								} else {
									if v11&int32(30) != 0 {
										v64 = int32(3)
									} else {
										v64 = int32(2)
									}
									v66 = v64
								}
								return v66
							} else {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						}
					} else {
						if v11&int32(128) == int32(0) {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v26 != 0 {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8872344), int32(8574644), int32(489))
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v11&int32(32) == int32(0) {
									v66 = int32(5)
								} else {
									if v11&int32(30) != 0 {
										v64 = int32(3)
									} else {
										v64 = int32(2)
									}
									v66 = v64
								}
								return v66
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK11ha_sequence11table_flagsEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 700, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int64)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int64(0)
	} else {
		return v5&int64(-281509340667905) | int64(281474976718848)
	}
}
