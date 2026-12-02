package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20fsp_binlog_page_fifo11create_pageEyj(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	v6 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	if base.B2i32(v7 != l1)&base.B2i32(l1 != v7+int64(1)) == int32(0) {
		v20 = l0 + base.I32_wrap_i64(l1)&int32(1)*int32(28)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 96, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 4)))
		if l2 != v21+v22 {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8493797), int32(8704347), int32(237))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v28 = F__ZN20fsp_binlog_page_fifo9get_entryEyyjbb(m, l0, l1, base.I64_extend_i32_u(l2), int32(1), int32(0))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				if v28 == int32(0) {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8660065), int32(8704347), int32(239))
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v34 = F___pthread_mutex_unlock(m, l0)
					mBase = m.M
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
					if v36 != 0 {
						base.MemoryFill(m, v28+int32(8), int32(0), v36)
					} else {
					}
					return v28
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8819449), int32(8704347), int32(234))
		mBase = m.M
		v46 = m.ExcPending
		if v46 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZN20fsp_binlog_page_fifo11flush_up_toEyj(m *base.Module, l0 int32, l1 int64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v33 int64
	_ = v33
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int64
	_ = v96
	v10 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	if base.Ui64(l1) < base.Ui64(v11) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = int32(0)
	v75 = F___pthread_mutex_unlock(m, l0)
	mBase = m.M
	if v72 != 0 {
		goto L23
	} else {
		goto L24
	}
L2:
	;
	v14 = l0 + int32(88)
	v16 = int32(1)
	v18 = int32(28)
	v20 = v14 + base.I32_wrap_i64(l1)&v16*v18
	v22 = l1 - int64(1)
	v33 = v11
	goto L3
L3:
	;
	if l1 == v33 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L1
L5:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	if base.Ui32(l2) < base.Ui32(v39) {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v42 = v33 + int64(1)
	if base.Ui64(v42) < base.Ui64(l1) {
		goto L1
	} else {
		goto L9
	}
L8:
	;
	goto L7
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	switch v44 {
	case 0:
		goto L1
	case 1:
		goto L11
	default:
		goto L10
	}
L10:
	;
	if l1 == v42 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v46<<(uint(int32(2))%32))), 0, 4)))
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 5, 1))))
	if v51 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 6, 1))))
	if v52 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	goto L10
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+base.I32_wrap_i64(v22)&v16*v18)), 8, 4)))
	if v55 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v57 = l1
	goto L16
L16:
	;
	F__ZN20fsp_binlog_page_fifo14flush_one_pageEyb(m, l0, v57, int32(1))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	v56 = v22
	goto L19
L18:
	;
	v56 = l1
	goto L19
L19:
	;
	v57 = v56
	goto L16
L20:
	;
	return
L21:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	if base.Ui64(v61) <= base.Ui64(l1) {
		v33 = v61
		goto L3
	} else {
		goto L22
	}
L22:
	;
	goto L4
L23:
	;
	v79 = v72
	goto L26
L24:
	;
	goto L25
L25:
	;
	return
L26:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
	if v79 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L25
L28:
	;
	if v85 != 0 {
		v79 = v85
		goto L26
	} else {
		goto L32
	}
L29:
	;
	F_dlfree(m, v79)
	mBase = m.M
	goto L28
L30:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v89 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v93 = F_malloc_usable_size(m, v79)
	mBase = m.M
	v96 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v93))
	goto L29
L32:
	;
	goto L27
}
