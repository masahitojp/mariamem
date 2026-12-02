package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20fsp_binlog_page_fifo12do_fdatasyncEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v94 int32
	_ = v94
	v7 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	if base.Ui64(l1) < base.Ui64(v8) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v94 = F___pthread_mutex_unlock(m, l0)
	mBase = m.M
	return
L2:
	;
	if base.Ui64(v8+int64(1)) < base.Ui64(l1) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = int32(28)
	v14 = l0 + v13
	goto L4
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+base.I32_wrap_i64(l1)&int32(1)*v13)), 112, 4)))
	if v27 < int32(0) {
		goto L1
	} else {
		goto L6
	}
L5:
	;
	goto L1
L6:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
	if v30 == int32(1) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	if base.Ui64(l1) < base.Ui64(v83) {
		goto L1
	} else {
		goto L31
	}
L8:
	;
	goto L11
L9:
	;
	goto L10
L10:
	;
	v42 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v42)
	v44 = F___pthread_mutex_unlock(m, l0)
	mBase = m.M
	v46 = F_my_sync(m, v27, int32(16))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v40 = F___pthread_cond_timedwait(m, v14, l0, int32(0))
	mBase = m.M
	goto L13
L13:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
	if v41 != 0 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L7
L15:
	;
	return
L16:
	;
	if v46 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v50 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	v51 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v51)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v54 == v51 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8487119), int32(8704347), int32(534))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L15
	} else {
		goto L30
	}
L20:
	;
	goto L1
L21:
	;
	v58 = F___private_cond_signal(m, v14, int32(-1))
	mBase = m.M
	goto L20
L22:
	;
	goto L23
L23:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v59 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v61 = l0 + int32(36)
	goto L27
L25:
	;
	goto L26
L26:
	;
	goto L20
L27:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v68 = base.AtomicRmwCmpxchg32(m, v61, int32(0), v64, v64+int32(1))
	if v64 != v68 {
		goto L27
	} else {
		goto L29
	}
L28:
	;
	F___wasilibc_futex_wake_wasix(m, v61, int32(2147483647))
	mBase = m.M
	goto L26
L29:
	;
	goto L28
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L31:
	;
	if base.Ui64(l1) <= base.Ui64(v83+int64(1)) {
		goto L4
	} else {
		goto L32
	}
L32:
	;
	goto L5
}
func F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	if v5 == int32(0) {
		v8 = F___pthread_mutex_lock(m, l0)
		mBase = m.M
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v9 == int32(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822893), int32(8704347), int32(277))
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v13 = v9 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v13
			if v13 != 0 {
			} else {
				v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
				if v15 == int32(0) {
					v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))))
					if v18 != int32(1) {
					} else {
						v22 = l0 + int32(28)
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						if v24 == int32(0) {
							v28 = F___private_cond_signal(m, v22, int32(-1))
							mBase = m.M
						} else {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
							if v29 != 0 {
								v31 = l0 + int32(36)
								for {
									v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
									v38 = base.AtomicRmwCmpxchg32(m, v31, int32(0), v34, v34+int32(1))
									if v34 != v38 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v31, int32(2147483647))
								mBase = m.M
							} else {
							}
						}
					}
				} else {
					v22 = l0 + int32(28)
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					if v24 == int32(0) {
						v28 = F___private_cond_signal(m, v22, int32(-1))
						mBase = m.M
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
						if v29 != 0 {
							v31 = l0 + int32(36)
							for {
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
								v38 = base.AtomicRmwCmpxchg32(m, v31, int32(0), v34, v34+int32(1))
								if v34 != v38 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v31, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
				}
			}
			v48 = F___pthread_mutex_unlock(m, l0)
			mBase = m.M
			return
		}
	} else {
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 712, 4)))
		if v49 != 0 {
			if l1 != v49 {
				F__Z15sql_print_errorPKcz(m, int32(8830094), int32(0))
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return
				} else {
					F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry(m, l0, v49)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 712, 4))) = l1
						return
					}
				}
			} else {
				F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry(m, l0, v49)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 712, 4))) = l1
					return
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 712, 4))) = l1
			return
		}
	}
}
