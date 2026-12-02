package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int64
	_ = v81
	var v83 int32
	_ = v83
	var v84, v84__h uint64
	_, _ = v84, v84__h
	var v87 int32
	_ = v87
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v95 int32
	_ = v95
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v6 == int32(0) {
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		if v68 == int32(-1) {
			v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
			v83 = int32(16)
			v87 = int32(0)
			v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
			return
		} else {
			v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			if v71 == v72 {
				v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
				v83 = int32(16)
				v87 = int32(0)
				v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
				return
			} else {
				v75 = F_my_close(m, v68, int32(0))
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					return
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(-1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(-1)
					v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
					v83 = int32(16)
					v87 = int32(0)
					v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
					return
				}
			}
		}
	} else {
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		if v9 == v10 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v12 == v13 {
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				if v68 == int32(-1) {
					v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
					v83 = int32(16)
					v87 = int32(0)
					v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
					return
				} else {
					v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					if v71 == v72 {
						v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
						v83 = int32(16)
						v87 = int32(0)
						v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
						return
					} else {
						v75 = F_my_close(m, v68, int32(0))
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(-1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(-1)
							v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
							v83 = int32(16)
							v87 = int32(0)
							v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
							return
						}
					}
				}
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
				if v15 != 0 {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
					v18 = F___pthread_mutex_lock(m, v17)
					mBase = m.M
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
					if v19 == int32(0) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822893), int32(8704347), int32(277))
						mBase = m.M
						v95 = m.ExcPending
						if v95 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v23 = v19 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v23
						if v23 != 0 {
						} else {
							v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 5, 1))))
							if v25 == int32(0) {
								v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 7, 1))))
								if v28 != int32(1) {
								} else {
									v32 = v17 + int32(28)
									v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
									if v34 == int32(0) {
										v38 = F___private_cond_signal(m, v32, int32(-1))
										mBase = m.M
									} else {
										v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
										if v39 != 0 {
											v41 = v17 + int32(36)
											for {
												v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
												v48 = base.AtomicRmwCmpxchg32(m, v41, int32(0), v44, v44+int32(1))
												if v44 != v48 {
													continue
												} else {
													break
												}
												break
											}
											F___wasilibc_futex_wake_wasix(m, v41, int32(2147483647))
											mBase = m.M
										} else {
										}
									}
								}
							} else {
								v32 = v17 + int32(28)
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
								if v34 == int32(0) {
									v38 = F___private_cond_signal(m, v32, int32(-1))
									mBase = m.M
								} else {
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
									if v39 != 0 {
										v41 = v17 + int32(36)
										for {
											v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
											v48 = base.AtomicRmwCmpxchg32(m, v41, int32(0), v44, v44+int32(1))
											if v44 != v48 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v41, int32(2147483647))
										mBase = m.M
									} else {
									}
								}
							}
						}
						v58 = F___pthread_mutex_unlock(m, v17)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						if v68 == int32(-1) {
							v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
							v83 = int32(16)
							v87 = int32(0)
							v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
							return
						} else {
							v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
							v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							if v71 == v72 {
								v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
								v83 = int32(16)
								v87 = int32(0)
								v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
								return
							} else {
								v75 = F_my_close(m, v68, int32(0))
								mBase = m.M
								v76 = m.ExcPending
								if v76 != 0 {
									return
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(-1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(-1)
									v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
									v83 = int32(16)
									v87 = int32(0)
									v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
									return
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
					if v68 == int32(-1) {
						v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
						v83 = int32(16)
						v87 = int32(0)
						v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
						return
					} else {
						v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
						v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						if v71 == v72 {
							v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
							v83 = int32(16)
							v87 = int32(0)
							v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
							return
						} else {
							v75 = F_my_close(m, v68, int32(0))
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								return
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(-1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(-1)
								v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
								v83 = int32(16)
								v87 = int32(0)
								v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
								return
							}
						}
					}
				}
			}
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			if v15 != 0 {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
				v18 = F___pthread_mutex_lock(m, v17)
				mBase = m.M
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				if v19 == int32(0) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822893), int32(8704347), int32(277))
					mBase = m.M
					v95 = m.ExcPending
					if v95 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v23 = v19 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v23
					if v23 != 0 {
					} else {
						v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 5, 1))))
						if v25 == int32(0) {
							v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 7, 1))))
							if v28 != int32(1) {
							} else {
								v32 = v17 + int32(28)
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
								if v34 == int32(0) {
									v38 = F___private_cond_signal(m, v32, int32(-1))
									mBase = m.M
								} else {
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
									if v39 != 0 {
										v41 = v17 + int32(36)
										for {
											v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
											v48 = base.AtomicRmwCmpxchg32(m, v41, int32(0), v44, v44+int32(1))
											if v44 != v48 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v41, int32(2147483647))
										mBase = m.M
									} else {
									}
								}
							}
						} else {
							v32 = v17 + int32(28)
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
							if v34 == int32(0) {
								v38 = F___private_cond_signal(m, v32, int32(-1))
								mBase = m.M
							} else {
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
								if v39 != 0 {
									v41 = v17 + int32(36)
									for {
										v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
										v48 = base.AtomicRmwCmpxchg32(m, v41, int32(0), v44, v44+int32(1))
										if v44 != v48 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v41, int32(2147483647))
									mBase = m.M
								} else {
								}
							}
						}
					}
					v58 = F___pthread_mutex_unlock(m, v17)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
					if v68 == int32(-1) {
						v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
						v83 = int32(16)
						v87 = int32(0)
						v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
						return
					} else {
						v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
						v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						if v71 == v72 {
							v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
							v83 = int32(16)
							v87 = int32(0)
							v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
							return
						} else {
							v75 = F_my_close(m, v68, int32(0))
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								return
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(-1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(-1)
								v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
								v83 = int32(16)
								v87 = int32(0)
								v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
								return
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(0)
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				if v68 == int32(-1) {
					v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
					v83 = int32(16)
					v87 = int32(0)
					v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
					return
				} else {
					v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					if v71 == v72 {
						v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
						v83 = int32(16)
						v87 = int32(0)
						v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
						return
					} else {
						v75 = F_my_close(m, v68, int32(0))
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(-1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(-1)
							v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v81
							v83 = int32(16)
							v87 = int32(0)
							v84, v84__h, v88, v88__h = base.Simd_p_fx51(m, l1, v83, l0, v87)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN19binlog_chunk_reader18fetch_current_pageEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int64
	_ = v68
	var v69 int32
	_ = v69
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v78 int64
	_ = v78
	var v82 int64
	_ = v82
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v136 int64
	_ = v136
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int64
	_ = v149
	var v152 int32
	_ = v152
	var v160 int64
	_ = v160
	var v163 int64
	_ = v163
	var v164 int64
	_ = v164
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int64
	_ = v219
	var v221 int64
	_ = v221
	var v222 int64
	_ = v222
	var v228 int64
	_ = v228
	var v229 int64
	_ = v229
	var v231 int64
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v244 int64
	_ = v244
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v265 int64
	_ = v265
	var v267 int64
	_ = v267
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int64
	_ = v279
	var v280 int64
	_ = v280
	var v290 int32
	_ = v290
	v16 = m.G0
	v18 = v16 - int32(4176)
	m.G0 = v18
	v22 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	v24 = v22
	goto L1
L1:
	;
	goto L3
L2:
	;
	m.G0 = v18 + int32(4176)
	return v290
L3:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v56 = int32(0)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v62 = int32(3)
	v68 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v60+v61&v62<<(uint(v62)%32), int32(0), 8)))))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v75 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v69&v62<<(uint(v62)%32), int32(27587392), 8)))))
	if v24 == int64(-1) {
		v290 = v56
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	goto L4
L6:
	;
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(v24) < base.Ui64(v76) {
		v290 = v56
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	if base.Ui64(v78) < base.Ui64(v76) {
		v290 = v56
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v82 = base.I64_extend_i32_u(v59<<(uint(v58)%32) | v55)
	if base.Ui64(v24) <= base.Ui64(v76+int64(1)) {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v267 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	if base.Ui64(v267) <= base.Ui64(v265) {
		v290 = v56
		goto L5
	} else {
		goto L64
	}
L10:
	;
	v290 = int32(1)
	goto L5
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v152
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v152 + int32(8)
	goto L10
L12:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8819506), int32(8704347), int32(256))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L30
	} else {
		goto L63
	}
L13:
	;
	if v68 == int64(-1) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v164 = v76
	goto L15
L15:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v171 < int32(0) {
		goto L39
	} else {
		goto L40
	}
L16:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v68
	if base.Ui64(v68) <= base.Ui64(v82) {
		goto L33
	} else {
		goto L34
	}
L17:
	;
	v146 = int32(0)
	v149 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	if v149 != v24 {
		v24 = v149
		goto L1
	} else {
		goto L32
	}
L18:
	;
	if base.Ui64(v68) <= base.Ui64(v82) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	v92 = F___pthread_mutex_lock(m, v91)
	mBase = m.M
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 80, 8)))
	if base.Ui64(v93+int64(1)) < base.Ui64(v76) {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	v97 = int32(0)
	if base.Ui64(v76) < base.Ui64(v93) {
		v129 = v97
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v133 = F___pthread_mutex_unlock(m, v91)
	mBase = m.M
	v136 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	if v136 == v24 {
		v152 = v129
		goto L16
	} else {
		goto L28
	}
L22:
	;
	v104 = v91 + base.I32_wrap_i64(v76)&int32(1)*int32(28)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 104, 4)))
	if base.Ui32(v89) < base.Ui32(v105) {
		v129 = v97
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v108 = v104 + int32(88)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 4)))
	if base.Ui32(v109+v105) <= base.Ui32(v89) {
		v129 = v97
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 12, 4)))
	v115 = v113 + (v89 - v105)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	if base.Ui32(v116) <= base.Ui32(v115) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v119 = v116
	goto L27
L26:
	;
	v119 = int32(0)
	goto L27
L27:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+(v115-v119)<<(uint(int32(2))%32))), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = v125 + int32(1)
	v129 = v124
	goto L21
L28:
	;
	if v129 == int32(0) {
		v24 = v136
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry(m, v141, v129)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	return int32(0)
L31:
	;
	v24 = v136
	goto L1
L32:
	;
	v152 = v146
	goto L16
L33:
	;
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v160 == v24 {
		v290 = v56
		goto L5
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if v152 != 0 {
		goto L11
	} else {
		goto L38
	}
L36:
	;
	if base.Ui64(v82) < base.Ui64(v75) {
		v290 = v56
		goto L5
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v164 = v163
	goto L15
L39:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8))) = v164
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612236, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v176
	v184 = F_snprintf(m, v18+int32(176), int32(4000), int32(8708570), v18+int32(16))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L30
	} else {
		goto L42
	}
L40:
	;
	v222 = v164
	goto L41
L41:
	;
	if base.Ui64(v24) <= base.Ui64(v222+int64(1)) {
		goto L52
	} else {
		goto L53
	}
L42:
	;
	v190 = F_my_open(m, v18+int32(176), int32(67108864), int32(16))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L30
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v190
	if int32(0) <= v190 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v219
	v221 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v222 = v221
	goto L41
L45:
	;
	v197 = F_fstat(m, v190, v18+int32(32))
	mBase = m.M
	if v197 == int32(0) {
		goto L44
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(-1)
	v216 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v216
	v290 = v216
	goto L5
L48:
	;
	v200 = m.G1
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v18 + int32(176)
	F_my_error(m, int32(1013), int32(0), v18)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L30
	} else {
		goto L49
	}
L49:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v212 = F_my_close(m, v210, int32(0))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L30
	} else {
		goto L50
	}
L50:
	;
	goto L47
L51:
	;
	if base.Ui64(v231) <= base.Ui64(v82) {
		v265 = v222
		goto L9
	} else {
		goto L55
	}
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v68
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v231 = v228
	goto L51
L53:
	;
	goto L54
L54:
	;
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v229
	v231 = v229
	goto L51
L55:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v237 = F__Z16crc32_pread_pageiPhjm(m, v233, v234, v235, int32(16))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L30
	} else {
		goto L56
	}
L56:
	;
	if v237 < int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v290 = int32(-1)
	goto L5
L58:
	;
	goto L59
L59:
	;
	if v237 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v265 = v244
	goto L9
L61:
	;
	goto L62
L62:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v245
	goto L10
L63:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L64:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if int32(0) <= v269 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v273 = F_my_close(m, v269, int32(0))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L30
	} else {
		goto L68
	}
L66:
	;
	v280 = v265
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v280 + int64(1)
	goto L3
L68:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(-1)
	v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v280 = v279
	goto L67
}
