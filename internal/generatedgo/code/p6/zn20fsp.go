package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20fsp_binlog_page_fifo17create_tablespaceEyjjPh(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v14 int64
	_ = v14
	var v17 int64
	_ = v17
	var v24 int64
	_ = v24
	var v32 int32
	_ = v32
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	v11 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	v14 = v12 + int64(2)
	if l1 == v14 {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8660084), int32(8704502), int32(613))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L14
	} else {
		goto L43
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825047), int32(8704502), int32(594))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L14
	} else {
		goto L42
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 20, 4))) = l2
	v82 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 24, 4))) = v82
	if l3 != v82 {
		goto L25
	} else {
		goto L26
	}
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v76
	v78 = v73
	goto L3
L5:
	;
	if v12 == v61 {
		v73 = v60
		v76 = l1
		goto L4
	} else {
		goto L17
	}
L6:
	;
	v55 = l0 + base.I32_wrap_i64(l1)&int32(1)*int32(28) + int32(88)
	if v12 == int64(-1) {
		v73 = v55
		v76 = l1
		goto L4
	} else {
		goto L16
	}
L7:
	;
	v17 = v12 + int64(1)
	if v17 == int64(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	if l1 == v17 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	if l3 == int32(-1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8892071), int32(8704502), int32(583))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v24 = l1 + int64(1)
	if v24 != v12 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+base.I32_wrap_i64(v12)&int32(1)*int32(28))), 96, 4)))
	if v32 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v60 = l0 + base.I32_wrap_i64(l1)&int32(1)*int32(28) + int32(88)
	v61 = v24
	goto L5
L14:
	;
	return
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	v60 = v55
	v61 = l1 + int64(1)
	goto L5
L17:
	;
	if l1 != v14 {
		v78 = v60
		goto L3
	} else {
		goto L18
	}
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	if v64 != 0 {
		goto L2
	} else {
		goto L19
	}
L19:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
	if v65 != int32(-1) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v69 = F_my_close(m, v65, int32(0))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L14
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v73 = v60
	v76 = l1 - int64(1)
	goto L4
L23:
	;
	goto L22
L24:
	;
	v108 = l0 + int32(28)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	if v110 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = l3
	if l4 == int32(0) {
		goto L24
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = int32(0)
	goto L24
L28:
	;
	v92 = F__ZN20fsp_binlog_page_fifo9get_entryEyyjbb(m, l0, l1, base.I64_extend_i32_u(l3), int32(0), int32(1))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L14
	} else {
		goto L29
	}
L29:
	;
	if v92 == int32(0) {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	if v97 == int32(0) {
		goto L24
	} else {
		goto L31
	}
L31:
	;
	base.MemoryCopy(m, v92+int32(8), l4, v97)
	goto L24
L32:
	;
	v134 = F___pthread_mutex_unlock(m, l0)
	mBase = m.M
	return
L33:
	;
	v114 = F___private_cond_signal(m, v108, int32(-1))
	mBase = m.M
	goto L32
L34:
	;
	goto L35
L35:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 12, 4)))
	if v115 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v117 = l0 + int32(36)
	goto L39
L37:
	;
	goto L38
L38:
	;
	goto L32
L39:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v124 = base.AtomicRmwCmpxchg32(m, v117, int32(0), v120, v120+int32(1))
	if v120 != v124 {
		goto L39
	} else {
		goto L41
	}
L40:
	;
	F___wasilibc_futex_wake_wasix(m, v117, int32(2147483647))
	mBase = m.M
	goto L38
L41:
	;
	goto L40
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN20fsp_binlog_page_fifo9get_entryEyyjbb(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15 int64
	_ = v15
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int64
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	v5 = l4
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	if base.B2i32(v15 != l1)&base.B2i32(l1 != v15+int64(1)) == int32(0) {
		v25 = base.I32_wrap_i64(l1) & int32(1)
		v28 = l0 + v25*int32(28)
		v30 = v28 + int32(88)
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 88, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 96, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4)))
		if v32 != v33 {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
			v66 = v33
			v67 = v32
			v68 = v31
			v69 = v35 + v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v67 + int32(1)
			v75 = int32(0)
			if base.Ui32(v66) <= base.Ui32(v69) {
				v78 = v66
			} else {
				v78 = v75
			}
			v82 = v68 + (v69-v78)<<(uint(int32(2))%32)
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			if v83 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v83
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v86
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v88 - int32(1)
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
				v102 = v92
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = l3
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
				v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v25*int32(28))), 108, 4))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 1))) = uint8(base.B2i32(v108 == l2+int64(1)))
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
				v114 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 5, 1))) = uint8(v114)
				v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 6, 1))) = uint8(v5)
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7, 1))) = uint8(v114)
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
				v123 = v121
				return v123
			} else {
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
				v97 = F___wrap_malloc(m, v94+int32(8))
				mBase = m.M
				v98 = m.ExcPending
				if v98 != 0 {
					return int32(0)
				} else {
					if v97 == int32(0) {
						v123 = v75
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v97
						v102 = v97
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = l3
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
						v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v25*int32(28))), 108, 4))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 1))) = uint8(base.B2i32(v108 == l2+int64(1)))
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
						v114 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 5, 1))) = uint8(v114)
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 6, 1))) = uint8(v5)
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7, 1))) = uint8(v114)
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
						v123 = v121
					}
					return v123
				}
			}
		} else {
			v39 = F___wrap_realloc(m, v31, v32<<(uint(int32(3))%32))
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				if v39 == int32(0) {
					return int32(0)
				} else {
					v48 = v32 << (uint(int32(1)) % 32)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
					v51 = v49 + v50
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
					if base.Ui32(v51) <= base.Ui32(v52) {
					} else {
						v56 = (v51 - v52) << (uint(int32(2)) % 32)
						if v56 == int32(0) {
						} else {
							base.MemoryCopy(m, v39+v52<<(uint(int32(2))%32), v39, v56)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v48
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v39
					v66 = v48
					v67 = v49
					v68 = v39
					v69 = v51
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v67 + int32(1)
					v75 = int32(0)
					if base.Ui32(v66) <= base.Ui32(v69) {
						v78 = v66
					} else {
						v78 = v75
					}
					v82 = v68 + (v69-v78)<<(uint(int32(2))%32)
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					if v83 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v83
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v86
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v88 - int32(1)
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
						v102 = v92
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = l3
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
						v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v25*int32(28))), 108, 4))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 1))) = uint8(base.B2i32(v108 == l2+int64(1)))
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
						v114 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 5, 1))) = uint8(v114)
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 6, 1))) = uint8(v5)
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7, 1))) = uint8(v114)
						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
						v123 = v121
						return v123
					} else {
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
						v97 = F___wrap_malloc(m, v94+int32(8))
						mBase = m.M
						v98 = m.ExcPending
						if v98 != 0 {
							return int32(0)
						} else {
							if v97 == int32(0) {
								v123 = v75
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v97
								v102 = v97
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = l3
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
								v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v25*int32(28))), 108, 4))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 1))) = uint8(base.B2i32(v108 == l2+int64(1)))
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
								v114 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 5, 1))) = uint8(v114)
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 6, 1))) = uint8(v5)
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 7, 1))) = uint8(v114)
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
								v123 = v121
							}
							return v123
						}
					}
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8821179), int32(8704502), int32(128))
		mBase = m.M
		v129 = m.ExcPending
		if v129 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
