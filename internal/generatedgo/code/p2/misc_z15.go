package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z15close_log_tableP3THDP18Open_tables_backup(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = v5
	goto L4
L2:
	;
	goto L3
L3:
	;
	v21 = F__Z19close_thread_tablesP3THD(m, l0)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L6
	} else {
		goto L9
	}
L4:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 340, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32) int32)(m, v10, int32(48))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	if v16 != 0 {
		v8 = v16
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup(m, l0, l1)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	return
}
func F__Z15collect_decimalPvjS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(176)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 8))) = int64(356482285651)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 2))) = uint16(v4)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v10 + int32(80)
	goto L1
L1:
	;
	if v20 == int32(1) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 1))))
	if v140 == int32(1) {
		goto L39
	} else {
		goto L40
	}
L3:
	;
	v119 = int32(m.ExcTag)
	v120 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 1))))
	if v123 == int32(1) {
		goto L30
	} else {
		goto L31
	}
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 2))))
	v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v10 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(9)
	v43 = F_bin2decimal(m, l0, v10, v37, v36)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L3
	} else {
		goto L9
	}
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v27 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))) = uint8(v27)
	v30 = F__ZN6String6appendEPKcm(m, v26, v10, int32(1))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v32 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v32)
	goto L4
L8:
	;
	goto L4
L9:
	;
	if v43&int32(30) != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v49 = F__Z25decimal_operation_resultsiPKcS0_(m, v43, int32(8953159), int32(8763149))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L3
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v52 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))) = uint8(v52)
	v57 = F__ZN6String6appendEPKcm(m, v51, v10+int32(175), int32(1))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L3
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	v61 = int32(0)
	v64 = F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m, v10, v10+int32(56), v61, v61, int32(48))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4)))
	if v66 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v106 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))) = uint8(v106)
	v111 = F__ZN6String6appendEPKcm(m, v105, v10+int32(175), int32(1))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L3
	} else {
		goto L29
	}
L17:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	v72 = v71 + v66
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	if base.Ui32(v73) <= base.Ui32(v72) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if base.Ui32(v75) <= base.Ui32(int32(4095)) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	v92 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v72)), 0, 1))) = uint8(v92)
	if v66 != 0 {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	v81 = v75<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4))) = v81
	v83 = v81
	goto L23
L22:
	;
	v83 = v75
	goto L23
L23:
	;
	v87 = F__ZN13Binary_string11realloc_rawEm(m, v70+int32(4), v72+v83)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L3
	} else {
		goto L24
	}
L24:
	;
	if v87 != 0 {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	goto L20
L26:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	base.MemoryCopy(m, v94+v95, v69, v66)
	goto L28
L27:
	;
	goto L28
L28:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v98 + v66
	goto L16
L29:
	;
	goto L2
L30:
	;
	v126 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 1))) = uint8(v126)
	goto L33
L31:
	;
	goto L32
L32:
	;
	{
		m.ExcTag = uint32(v119)
		m.ExcVals[0] = uint64(v120)
		m.ExcPending = 1
	}
	goto L37
L33:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
	F_my_free(m, v128)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L32
L35:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L34
L37:
	;
	return int32(0)
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	v143 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 1))) = uint8(v143)
	goto L42
L40:
	;
	goto L41
L41:
	;
	m.G0 = v10 + int32(176)
	return int32(0)
L42:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4)))
	F_my_free(m, v145)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L41
L44:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L37
	} else {
		goto L46
	}
L45:
	;
	goto L43
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z15end_read_recordP11READ_RECORD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v4 != 0 {
		F_my_free(m, v4)
		mBase = m.M
		v6 = m.ExcPending
		if v6 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v9 != 0 {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 476, 4)))
				if v10 != 0 {
					v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
					v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 340, 4)))
					v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, v11, int32(4))
					mBase = m.M
					v16 = m.ExcPending
					if v16 != 0 {
						return
					} else {
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v18 == int32(9893) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
							return
						} else {
							v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 404, 4)))
							switch v23 - int32(1) {
							case 0:
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 388, 4))) = int32(64)
								v28 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 404, 4))) = v28
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 352, 4))) = v28
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 332, 4))) = v28
								v40 = int32(636)
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v40)), 0, 4)))
								v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, v22)
								mBase = m.M
								v45 = m.ExcPending
								if v45 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
									return
								}
							case 1:
								v35 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 352, 4))) = v35
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 404, 4))) = v35
								v40 = int32(644)
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v40)), 0, 4)))
								v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, v22)
								mBase = m.M
								v45 = m.ExcPending
								if v45 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
									return
								}
							default:
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
								return
							}
						}
					}
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v18 == int32(9893) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
						return
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 404, 4)))
						switch v23 - int32(1) {
						case 0:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 388, 4))) = int32(64)
							v28 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 404, 4))) = v28
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 352, 4))) = v28
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 332, 4))) = v28
							v40 = int32(636)
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v40)), 0, 4)))
							v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, v22)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
								return
							}
						case 1:
							v35 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 352, 4))) = v35
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 404, 4))) = v35
							v40 = int32(644)
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v40)), 0, 4)))
							v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, v22)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
								return
							}
						default:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
							return
						}
					}
				}
			} else {
				return
			}
		}
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 476, 4)))
			if v10 != 0 {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 340, 4)))
				v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, v11, int32(4))
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v18 == int32(9893) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
						return
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 404, 4)))
						switch v23 - int32(1) {
						case 0:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 388, 4))) = int32(64)
							v28 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 404, 4))) = v28
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 352, 4))) = v28
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 332, 4))) = v28
							v40 = int32(636)
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v40)), 0, 4)))
							v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, v22)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
								return
							}
						case 1:
							v35 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 352, 4))) = v35
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 404, 4))) = v35
							v40 = int32(644)
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v40)), 0, 4)))
							v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, v22)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
								return
							}
						default:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
							return
						}
					}
				}
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v18 == int32(9893) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
					return
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 404, 4)))
					switch v23 - int32(1) {
					case 0:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 388, 4))) = int32(64)
						v28 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 404, 4))) = v28
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 352, 4))) = v28
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 332, 4))) = v28
						v40 = int32(636)
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v40)), 0, 4)))
						v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, v22)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
							return
						}
					case 1:
						v35 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 352, 4))) = v35
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 404, 4))) = v35
						v40 = int32(644)
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v40)), 0, 4)))
						v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, v22)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
							return
						}
					default:
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
						return
					}
				}
			}
		} else {
			return
		}
	}
}
func F__Z15fts_check_tokenPK12fts_string_tPK8ib_rbt_tPK15charset_info_st(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570332, 0, 4)))
	if base.Ui32(v10) < base.Ui32(v12) {
		v28 = v3
		m.G0 = v8 + int32(16)
		return v28
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570328, 0, 4)))
		if base.Ui32(v15) < base.Ui32(v10) {
			v28 = v3
			m.G0 = v8 + int32(16)
			return v28
		} else {
			if l1 == int32(0) {
				v28 = int32(1)
				m.G0 = v8 + int32(16)
				return v28
			} else {
				v22 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, l1, v8+int32(8), l0)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					v28 = base.B2i32(v22 != int32(0))
					m.G0 = v8 + int32(16)
					return v28
				}
			}
		}
	}
}
func F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v219 int32
	_ = v219
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v284 int64
	_ = v284
	var v286 int64
	_ = v286
	var v288 int64
	_ = v288
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int64
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int64
	_ = v378
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v438 int32
	_ = v438
	v7 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(2096)
	m.G0 = v18
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1576, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2092, 4))) = v7
	if base.Ui32(l1) < base.Ui32(int32(2)) {
		v438 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v18 + int32(2096)
	return v438
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 556, 4)))
	if l1 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v59 = l1
	goto L10
L4:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v30&int32(1) == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	if v35 == int32(0) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))))
	if v38&int32(64) == int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(8747624)
	F_my_error(m, int32(4168), int32(1024), v18)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	v438 = v7
	goto L1
L10:
	;
	if v59 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 700, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32) int64)(m, v73)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L8
	} else {
		goto L27
	}
L12:
	;
	goto L11
L13:
	;
	v86 = m.G1
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(372))), 0, 4)))
	goto L22
L14:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 104, 4)))
	if v69 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v73 = m.T0[v69].(func(*base.Module, int32, int32, int32) int32)(m, v59, int32(0), v51)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	if v73 != 0 {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v77 = m.G1
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+int32(368))), 0, 4)))
	goto L18
L18:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	if v81 == int32(48) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v84 = int32(48)
	goto L21
L20:
	;
	v84 = int32(44)
	goto L21
L21:
	;
	v438 = v84
	goto L1
L22:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 2468, 4)))
	if v90 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v95 = v90
	goto L25
L24:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403524, 0, 4)))
	v93 = F__Z11plugin_lockP3THDP13st_plugin_int(m, v89, v92)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L8
	} else {
		goto L26
	}
L25:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(36))), 0, 4)))
	v59 = v98
	goto L10
L26:
	;
	v95 = v93
	goto L25
L27:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 8))) = v101
	if l2 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v104 = F_strlen(m, l2)
	mBase = m.M
	v105 = v104
	goto L30
L29:
	;
	v105 = v7
	goto L30
L30:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v107 != int32(2) {
		v219 = l2
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v227 = int32(1)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v229 = m.T0[v228].(func(*base.Module, int32, int32) int32)(m, l1, v219)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L8
	} else {
		goto L61
	}
L32:
	;
	if v101&int64(67108864) != int64(0) {
		v219 = l2
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v114 = int32(0)
	v123 = v114
	v124 = v114
	goto L35
L34:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18547124, 0, 4)))
	if base.Ui32(v105) < base.Ui32(v169) {
		goto L47
	} else {
		goto L48
	}
L35:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406012, 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v123)), 0, 4)))
	v139 = l2
	v140 = v134
	goto L39
L36:
	;
	v219 = l2
	goto L31
L37:
	;
	if v156 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	goto L37
L39:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
	if v144 == int32(0) {
		v156 = int32(1)
		goto L38
	} else {
		goto L41
	}
L40:
	;
	v156 = int32(0)
	goto L38
L41:
	;
	v147 = int32(1)
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	if v144 == v149 {
		v139 = v139 + v147
		v140 = v140 + v147
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v163 = v124 + int32(1)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406020, 0, 4)))
	if base.Ui32(v163) <= base.Ui32(v165) {
		v123 = v123 + int32(4)
		v124 = v163
		goto L35
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	goto L36
L46:
	;
	goto L34
L47:
	;
	v171 = v105
	goto L49
L48:
	;
	v171 = v169
	goto L49
L49:
	;
	if base.Ui32(int32(512)) <= base.Ui32(v171) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v174 = int32(512)
	goto L52
L51:
	;
	v174 = v171
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2092, 4))) = v174
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406124, 0, 4)))
	if v174 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	base.MemoryCopy(m, v18+int32(1576), l2, v174)
	goto L55
L54:
	;
	goto L55
L55:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2092, 4)))
	v185 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+(v18+int32(1576)))), 0, 1))) = uint8(v185)
	v188 = v105 - v169
	if base.Ui32(v188) <= base.Ui32(v105) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v191 = v188
	goto L58
L57:
	;
	v191 = v185
	goto L58
L58:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2092, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 104, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 36, 4)))
	v200 = m.T0[v199].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v177, l2+v171, v191, v192+(v18+int32(1576)), int32(512)-v192)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L8
	} else {
		goto L59
	}
L59:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2092, 4)))
	v203 = v200 + v202
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2092, 4))) = v203
	v206 = v18 + int32(1576)
	v208 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v203)), 0, 1))) = uint8(v208)
	v219 = v206
	goto L31
L60:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 16, 4)))
	m.T0[v428].(func(*base.Module, int32))(m, v73)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L8
	} else {
		goto L131
	}
L61:
	;
	if v229 <= int32(0) {
		v423 = v229
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v233 = int32(0)
	if v229 <= int32(1145) {
		goto L72
	} else {
		goto L73
	}
L63:
	;
	v423 = int32(-1)
	goto L60
L64:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 556, 4)))
	if v375 == int32(5) {
		goto L116
	} else {
		goto L117
	}
L65:
	;
	if v365&int32(1) != 0 {
		v423 = v229
		goto L60
	} else {
		goto L115
	}
L66:
	;
	if v359&int32(1) == int32(0) {
		goto L64
	} else {
		goto L114
	}
L67:
	;
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1048, 1))))
	if v340 == int32(1) {
		goto L105
	} else {
		goto L106
	}
L68:
	;
	if v27 != int32(5) {
		goto L64
	} else {
		goto L104
	}
L69:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 556, 4)))
	if v268 != int32(5) {
		goto L87
	} else {
		goto L88
	}
L70:
	;
	if v229 != int32(6) {
		v264 = v233
		v265 = v227
		goto L69
	} else {
		goto L80
	}
L71:
	;
	if l5 == int32(0) {
		goto L68
	} else {
		goto L79
	}
L72:
	;
	switch v229 - int32(29) {
	case 0, 15:
		goto L71
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		v264 = v233
		v265 = v227
		goto L69
	default:
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	if v229 == int32(1146) {
		goto L71
	} else {
		goto L76
	}
L75:
	;
	switch v229 - int32(138) {
	case 0, 17:
		goto L71
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		v264 = v233
		v265 = v227
		goto L69
	default:
		goto L70
	}
L76:
	;
	if v229 == int32(1347) {
		goto L71
	} else {
		goto L77
	}
L77:
	;
	if v229 != int32(1932) {
		v264 = v233
		v265 = v227
		goto L69
	} else {
		goto L78
	}
L78:
	;
	goto L71
L79:
	;
	v264 = int32(2048)
	v265 = int32(0)
	goto L69
L80:
	;
	v254 = m.G1
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+int32(368))), 0, 4)))
	goto L81
L81:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	v260 = base.B2i32(v258 != int32(44))
	if v258 != int32(44) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v261 = int32(0)
	goto L84
L83:
	;
	v261 = int32(2048)
	goto L84
L84:
	;
	if l5 != 0 {
		v264 = v261
		v265 = v260
		goto L69
	} else {
		goto L85
	}
L85:
	;
	if v258 == int32(44) {
		goto L68
	} else {
		goto L86
	}
L86:
	;
	v264 = v261
	v265 = v260
	goto L69
L87:
	;
	v273 = int32(0)
	base.MemoryFill(m, v18+int32(864), v273, int32(712))
	v277 = v18 + int32(16)
	base.MemoryFill(m, v277, v273, int32(848))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 376, 4))) = l2
	v282 = F_strlen(m, l2)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 380, 4))) = v282
	v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 368, 8))) = v284
	v286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 360, 8))) = v286
	v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 376, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 384, 8))) = v288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 864, 4))) = v277
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1032, 8))) = v284
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1028, 4))) = v296
	goto L90
L88:
	;
	goto L89
L89:
	;
	v330 = base.B2i32(v27 == int32(5)) | v265
	if v265&int32(1) == int32(0) {
		v359 = v330
		goto L66
	} else {
		goto L103
	}
L90:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 56, 4)))
	m.T0[v302].(func(*base.Module, int32, int32, int32))(m, v73, v18+int32(864), v18+int32(16))
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v309 = int32(m.ExcTag)
	v310 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1048, 1))))
	if v313 == int32(1) {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 40, 4)))
	m.T0[v306].(func(*base.Module, int32, int32, int32))(m, v73, v229, v264)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	goto L67
L95:
	;
	v316 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1048, 1))) = uint8(v316)
	goto L98
L96:
	;
	goto L97
L97:
	;
	{
		m.ExcTag = uint32(v309)
		m.ExcVals[0] = uint64(v310)
		m.ExcPending = 1
	}
	goto L8
L98:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1032, 4)))
	F_my_free(m, v318)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	goto L97
L100:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L8
	} else {
		goto L102
	}
L101:
	;
	goto L99
L102:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L103:
	;
	v365 = v330
	goto L65
L104:
	;
	goto L63
L105:
	;
	v343 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1048, 1))) = uint8(v343)
	goto L108
L106:
	;
	goto L107
L107:
	;
	v356 = base.B2i32(v27 == int32(5)) | v265
	if v265&int32(1) != 0 {
		v365 = v356
		goto L65
	} else {
		goto L113
	}
L108:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1032, 4)))
	F_my_free(m, v345)
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	goto L107
L110:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L8
	} else {
		goto L112
	}
L111:
	;
	goto L109
L112:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L113:
	;
	v359 = v356
	goto L66
L114:
	;
	goto L63
L115:
	;
	goto L64
L116:
	;
	v378 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 544, 8))) = v378
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 8, 8))) = v378
	v382 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 17, 2))) = uint16(v382)
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 564, 1))))
	if v384 == v382 {
		goto L120
	} else {
		goto L121
	}
L117:
	;
	goto L118
L118:
	;
	v401 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v401)
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v403 == int32(2) {
		goto L126
	} else {
		goto L127
	}
L119:
	;
	goto L118
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 536, 8))) = int64(0)
	goto L122
L121:
	;
	goto L122
L122:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 688, 4)))
	v392 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 80, 4))) = v392
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 1))) = uint8(v392)
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 560, 4)))
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 564, 1))))
	if v398 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v399 = v396
	goto L125
L124:
	;
	v399 = v392
	goto L125
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 556, 4))) = v399
	goto L119
L126:
	;
	F__ZN3THD12reset_killedEv(m, l0)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L8
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v408 = m.G1
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+int32(368))), 0, 4)))
	goto L130
L129:
	;
	goto L128
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4))) = int32(0)
	goto L63
L131:
	;
	v438 = v423
	goto L1
}
func F__Z15innodb_free_oobPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v36 int64
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v4 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = int32(0)
	} else {
	}
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v7 != 0 {
		v10 = v7
		for {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			if v10 == int32(0) {
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v15 == int32(0) {
				} else {
					v19 = F_malloc_usable_size(m, v10)
					mBase = m.M
					v22 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v19))
				}
			}
			F_dlfree(m, v10)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v11
			if v11 != 0 {
				v10 = v11
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(-1)
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v30 == int32(1) {
		v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v36 = F__ZN17ibb_file_oob_refs11oob_ref_decEyP7LF_PINSb(m, v33, v34, int32(0))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return
		} else {
			v38 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))) = uint8(v38)
			v40 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 1))) = uint8(v40)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = int64(0)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			if v44 == v40 {
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v48 == int32(0) {
				} else {
					v52 = F_malloc_usable_size(m, v44)
					mBase = m.M
					v55 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v52))
				}
			}
			F_dlfree(m, v44)
			mBase = m.M
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			F_lf_pinbox_put_pins(m, v57)
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return
			} else {
				if l0 == int32(0) {
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v63 == int32(0) {
					} else {
						v67 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v70 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v67))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				return
			}
		}
	} else {
		v40 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 1))) = uint8(v40)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = int64(0)
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		if v44 == v40 {
		} else {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v48 == int32(0) {
			} else {
				v52 = F_malloc_usable_size(m, v44)
				mBase = m.M
				v55 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v52))
			}
		}
		F_dlfree(m, v44)
		mBase = m.M
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		F_lf_pinbox_put_pins(m, v57)
		mBase = m.M
		v59 = m.ExcPending
		if v59 != 0 {
			return
		} else {
			if l0 == int32(0) {
			} else {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v63 == int32(0) {
				} else {
					v67 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v70 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v67))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			return
		}
	}
}
func F__Z15lock_sys_tablesP5trx_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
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
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741872, 0, 4)))
	v8 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v5, l0, int32(3), int32(0))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			v56 = v8
			return v56
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741876, 0, 4)))
			v16 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v13, l0, int32(3), int32(0))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v16 != 0 {
					v56 = v16
					return v56
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741880, 0, 4)))
					v22 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v19, l0, int32(3), int32(0))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						if v22 != 0 {
							v56 = v22
							return v56
						} else {
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741884, 0, 4)))
							v28 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v25, l0, int32(3), int32(0))
							mBase = m.M
							v29 = m.ExcPending
							if v29 != 0 {
								return int32(0)
							} else {
								if v28 != 0 {
									v56 = v28
									return v56
								} else {
									v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741888, 0, 4)))
									if v31 != 0 {
										v34 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v31, l0, int32(3), int32(0))
										mBase = m.M
										v35 = m.ExcPending
										if v35 != 0 {
											return int32(0)
										} else {
											v37 = v34
											if v37 != 0 {
												v46 = v37
												if v46 != 0 {
													v56 = v46
													return v56
												} else {
													v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741896, 0, 4)))
													if v49 == int32(0) {
														v56 = v46
														return v56
													} else {
														v54 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v49, l0, int32(3), int32(0))
														mBase = m.M
														v55 = m.ExcPending
														if v55 != 0 {
															return int32(0)
														} else {
															v56 = v54
															return v56
														}
													}
												}
											} else {
												v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741892, 0, 4)))
												if v39 == int32(0) {
													v46 = v37
													if v46 != 0 {
														v56 = v46
														return v56
													} else {
														v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741896, 0, 4)))
														if v49 == int32(0) {
															v56 = v46
															return v56
														} else {
															v54 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v49, l0, int32(3), int32(0))
															mBase = m.M
															v55 = m.ExcPending
															if v55 != 0 {
																return int32(0)
															} else {
																v56 = v54
																return v56
															}
														}
													}
												} else {
													v44 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v39, l0, int32(3), int32(0))
													mBase = m.M
													v45 = m.ExcPending
													if v45 != 0 {
														return int32(0)
													} else {
														v46 = v44
														if v46 != 0 {
															v56 = v46
															return v56
														} else {
															v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741896, 0, 4)))
															if v49 == int32(0) {
																v56 = v46
																return v56
															} else {
																v54 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v49, l0, int32(3), int32(0))
																mBase = m.M
																v55 = m.ExcPending
																if v55 != 0 {
																	return int32(0)
																} else {
																	v56 = v54
																	return v56
																}
															}
														}
													}
												}
											}
										}
									} else {
										v37 = int32(0)
										if v37 != 0 {
											v46 = v37
											if v46 != 0 {
												v56 = v46
												return v56
											} else {
												v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741896, 0, 4)))
												if v49 == int32(0) {
													v56 = v46
													return v56
												} else {
													v54 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v49, l0, int32(3), int32(0))
													mBase = m.M
													v55 = m.ExcPending
													if v55 != 0 {
														return int32(0)
													} else {
														v56 = v54
														return v56
													}
												}
											}
										} else {
											v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741892, 0, 4)))
											if v39 == int32(0) {
												v46 = v37
												if v46 != 0 {
													v56 = v46
													return v56
												} else {
													v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741896, 0, 4)))
													if v49 == int32(0) {
														v56 = v46
														return v56
													} else {
														v54 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v49, l0, int32(3), int32(0))
														mBase = m.M
														v55 = m.ExcPending
														if v55 != 0 {
															return int32(0)
														} else {
															v56 = v54
															return v56
														}
													}
												}
											} else {
												v44 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v39, l0, int32(3), int32(0))
												mBase = m.M
												v45 = m.ExcPending
												if v45 != 0 {
													return int32(0)
												} else {
													v46 = v44
													if v46 != 0 {
														v56 = v46
														return v56
													} else {
														v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741896, 0, 4)))
														if v49 == int32(0) {
															v56 = v46
															return v56
														} else {
															v54 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v49, l0, int32(3), int32(0))
															mBase = m.M
															v55 = m.ExcPending
															if v55 != 0 {
																return int32(0)
															} else {
																v56 = v54
																return v56
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v94 int64
	_ = v94
	var v97 int64
	_ = v97
	var v99 int64
	_ = v99
	var v101 int64
	_ = v101
	var v103 int64
	_ = v103
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v11 = v9 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v11
	if v11 == int32(0) {
		v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))))
		v17 = v15 + int32(1)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))) = uint16(v17)
	} else {
	}
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 38, 8))) = int64(0)
	v22, v22__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v19, int32(46), v22, v22__h)
	v25 = int32(48965)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 2))) = uint16(v25)
	v27 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 62, 2))) = uint16(v27)
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16876512, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 94, 8))) = v30
	base.Simd_p_fx187(m, v19)
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 16876536, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 118, 2))) = uint16(v38)
	v40 = int32(120)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 41, 1))) = uint8(v40)
	v42 = int32(640)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 42, 2))) = uint16(v42)
	v44 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 39, 1))) = uint8(v44)
	v46 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 51, 1))) = uint8(v46)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v51 = v49 - int32(128)
	if v51 != 0 {
		base.MemoryFill(m, v19+int32(120), int32(0), v51)
	} else {
	}
	v59 = int32(112)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v49-int32(11))), 0, 1))) = uint8(v59)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v66 = int32(99)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v62-int32(9))), 0, 1))) = uint8(v66)
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v68&int32(16) != 0 {
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		v72 = int32(48709)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 24, 2))) = uint16(v72)
		v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		v75 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 26, 8))) = v75
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 26, 8))) = v75
	} else {
	}
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v81 = int32(8)
	v87 = l2<<(uint(v81)%32) | int32(base.Ui32(l2&int32(65280))>>(uint(v81)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 64, 2))) = uint16(v87)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v90 = int64(56)
	v92 = int64(65280)
	v94 = int64(40)
	v97 = int64(16711680)
	v99 = int64(24)
	v101 = int64(4278190080)
	v103 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 56, 8))) = l3<<(uint(v90)%64) | l3&v92<<(uint(v94)%64) | (l3&v97<<(uint(v99)%64) | l3&v101<<(uint(v103)%64)) | (int64(base.Ui64(l3)>>(uint(v103)%64))&v101 | int64(base.Ui64(l3)>>(uint(v99)%64))&v97 | (int64(base.Ui64(l3)>>(uint(v94)%64))&v92 | int64(base.Ui64(l3)>>(uint(v90)%64))))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619276, 0, 4)))
	v128 = F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t(m, l0, l1, v127, l4)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		return
	} else {
		if v128 == int32(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8705428), int32(365))
			mBase = m.M
			v136 = m.ExcPending
			if v136 != 0 {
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
func F__Z15row_check_indexP14row_prebuilt_tPm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int64
	_ = v128
	var v131 int64
	_ = v131
	var v133 int32
	_ = v133
	var v134 int64
	_ = v134
	var v136 int64
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int64
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v190 int64
	_ = v190
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int64
	_ = v239
	var v242 int32
	_ = v242
	var v247 int64
	_ = v247
	var v251 int64
	_ = v251
	var v255 int64
	_ = v255
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v285 int64
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v336 int32
	_ = v336
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v359, v359__h uint64
	_, _ = v359, v359__h
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int64
	_ = v372
	var v375 int32
	_ = v375
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v413 int64
	_ = v413
	var v415 int32
	_ = v415
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v549 int32
	_ = v549
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v591 int32
	_ = v591
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v617 int32
	_ = v617
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v642 int32
	_ = v642
	var v654 int64
	_ = v654
	var v655 int64
	_ = v655
	var v659 int64
	_ = v659
	var v661 int64
	_ = v661
	var v663 int64
	_ = v663
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int64
	_ = v668
	var v669 int64
	_ = v669
	var v671 int64
	_ = v671
	var v673 int64
	_ = v673
	var v676 int64
	_ = v676
	var v678 int64
	_ = v678
	var v680 int64
	_ = v680
	var v682 int64
	_ = v682
	var v703 int64
	_ = v703
	var v708 int64
	_ = v708
	var v710 int32
	_ = v710
	var v715 int32
	_ = v715
	var v720 int64
	_ = v720
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v748 int32
	_ = v748
	var v756 int32
	_ = v756
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v799 int32
	_ = v799
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v818 int32
	_ = v818
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v837 int32
	_ = v837
	var v849 int64
	_ = v849
	var v850 int32
	_ = v850
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v860 int32
	_ = v860
	var v867 int32
	_ = v867
	var v868 int64
	_ = v868
	var v870 int64
	_ = v870
	var v873 int64
	_ = v873
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v881 int32
	_ = v881
	var v883 int32
	_ = v883
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v894 int64
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v900 int32
	_ = v900
	var v903 int64
	_ = v903
	var v908 int32
	_ = v908
	var v917 int32
	_ = v917
	var v918 int64
	_ = v918
	var v922 int64
	_ = v922
	var v929 int32
	_ = v929
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v947 int32
	_ = v947
	var v952 int32
	_ = v952
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v970 int32
	_ = v970
	var v973 int32
	_ = v973
	var v978 int64
	_ = v978
	var v981 int32
	_ = v981
	var v982 int64
	_ = v982
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v997 int32
	_ = v997
	var v1000 int32
	_ = v1000
	var v1003 int64
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1009 int32
	_ = v1009
	var v1012 int64
	_ = v1012
	var v1017 int32
	_ = v1017
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1031 int64
	_ = v1031
	var v1035 int32
	_ = v1035
	var v1038 int32
	_ = v1038
	var v1043 int32
	_ = v1043
	var v1044 int64
	_ = v1044
	var v1046 int64
	_ = v1046
	var v1049 int64
	_ = v1049
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1057 int32
	_ = v1057
	var v1059 int32
	_ = v1059
	var v1064 int32
	_ = v1064
	var v1067 int32
	_ = v1067
	var v1070 int64
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1076 int32
	_ = v1076
	var v1079 int64
	_ = v1079
	var v1084 int32
	_ = v1084
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1105 int32
	_ = v1105
	var v1111 int32
	_ = v1111
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1124 int32
	_ = v1124
	var v1130 int32
	_ = v1130
	var v1131 int64
	_ = v1131
	var v1133 int64
	_ = v1133
	var v1136 int64
	_ = v1136
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1151 int32
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1157 int64
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1163 int32
	_ = v1163
	var v1166 int64
	_ = v1166
	var v1171 int32
	_ = v1171
	var v1180 int32
	_ = v1180
	var v1181 int64
	_ = v1181
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1190 int32
	_ = v1190
	var v1191 int32
	_ = v1191
	var v1197 int32
	_ = v1197
	var v1202 int32
	_ = v1202
	var v1203 int64
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1205 int64
	_ = v1205
	var v1209 int64
	_ = v1209
	var v1214 int32
	_ = v1214
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1226 int32
	_ = v1226
	var v1230 int32
	_ = v1230
	var v1237 int32
	_ = v1237
	var v1238 int32
	_ = v1238
	var v1242 int64
	_ = v1242
	var v1247 int64
	_ = v1247
	var v1252 int32
	_ = v1252
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1264 int32
	_ = v1264
	var v1267 int32
	_ = v1267
	var v1268 int32
	_ = v1268
	var v1271 int32
	_ = v1271
	var v1276 int32
	_ = v1276
	var v1305 int32
	_ = v1305
	var v1307 int32
	_ = v1307
	var v1339 int32
	_ = v1339
	var v1342 int32
	_ = v1342
	var v1345 int32
	_ = v1345
	var v1374 int32
	_ = v1374
	var v1376 int32
	_ = v1376
	var v1414 int32
	_ = v1414
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1425 int32
	_ = v1425
	var v1429 int32
	_ = v1429
	var v1432 int32
	_ = v1432
	var v1436 int32
	_ = v1436
	var v1443 int32
	_ = v1443
	var v1447 int32
	_ = v1447
	var v1448 int32
	_ = v1448
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1462 int32
	_ = v1462
	var v1474 int64
	_ = v1474
	var v1475 int64
	_ = v1475
	var v1479 int64
	_ = v1479
	var v1481 int32
	_ = v1481
	var v1486 int32
	_ = v1486
	var v1515 int32
	_ = v1515
	var v1517 int32
	_ = v1517
	var v1522 int32
	_ = v1522
	var v1523 int64
	_ = v1523
	var v1525 int64
	_ = v1525
	var v1528 int64
	_ = v1528
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1536 int32
	_ = v1536
	var v1538 int32
	_ = v1538
	var v1543 int32
	_ = v1543
	var v1546 int32
	_ = v1546
	var v1549 int64
	_ = v1549
	var v1550 int32
	_ = v1550
	var v1551 int32
	_ = v1551
	var v1555 int32
	_ = v1555
	var v1558 int64
	_ = v1558
	var v1563 int32
	_ = v1563
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1580 int32
	_ = v1580
	var v1582 int32
	_ = v1582
	var v1584 int32
	_ = v1584
	var v1593 int32
	_ = v1593
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1596 int32
	_ = v1596
	var v1597 int32
	_ = v1597
	var v1602 int32
	_ = v1602
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1607 int32
	_ = v1607
	var v1612 int64
	_ = v1612
	var v1615 int32
	_ = v1615
	var v1616 int64
	_ = v1616
	var v1618 int32
	_ = v1618
	var v1619 int32
	_ = v1619
	var v1624 int32
	_ = v1624
	var v1626 int32
	_ = v1626
	var v1631 int32
	_ = v1631
	var v1634 int32
	_ = v1634
	var v1637 int64
	_ = v1637
	var v1638 int32
	_ = v1638
	var v1639 int32
	_ = v1639
	var v1643 int32
	_ = v1643
	var v1646 int64
	_ = v1646
	var v1651 int32
	_ = v1651
	var v1660 int32
	_ = v1660
	var v1667 int32
	_ = v1667
	var v1670 int32
	_ = v1670
	var v1675 int64
	_ = v1675
	var v1678 int32
	_ = v1678
	var v1679 int64
	_ = v1679
	var v1681 int32
	_ = v1681
	var v1682 int32
	_ = v1682
	var v1687 int32
	_ = v1687
	var v1689 int32
	_ = v1689
	var v1694 int32
	_ = v1694
	var v1697 int32
	_ = v1697
	var v1700 int64
	_ = v1700
	var v1701 int32
	_ = v1701
	var v1702 int32
	_ = v1702
	var v1706 int32
	_ = v1706
	var v1709 int64
	_ = v1709
	var v1714 int32
	_ = v1714
	var v1723 int32
	_ = v1723
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1731 int32
	_ = v1731
	var v1733 int32
	_ = v1733
	var v1734 int64
	_ = v1734
	var v1738 int32
	_ = v1738
	var v1744 int32
	_ = v1744
	var v1745 int32
	_ = v1745
	var v1749 int32
	_ = v1749
	var v1750 int32
	_ = v1750
	var v1754 int32
	_ = v1754
	var v1758 int32
	_ = v1758
	var v1759 int32
	_ = v1759
	var v1760 int32
	_ = v1760
	var v1764 int32
	_ = v1764
	var v1767 int32
	_ = v1767
	var v1769 int32
	_ = v1769
	var v1770 int32
	_ = v1770
	var v1774 int32
	_ = v1774
	var v1778 int32
	_ = v1778
	var v1783 int32
	_ = v1783
	var v1810 int32
	_ = v1810
	var v1812 int32
	_ = v1812
	var v1847 int32
	_ = v1847
	var v1849 int32
	_ = v1849
	var v1852 int32
	_ = v1852
	var v1853 int32
	_ = v1853
	var v1865 int64
	_ = v1865
	var v1866 int64
	_ = v1866
	var v1880 int32
	_ = v1880
	var v1881 int32
	_ = v1881
	var v1884 int32
	_ = v1884
	var v1913 int32
	_ = v1913
	var v1915 int32
	_ = v1915
	var v1949 int32
	_ = v1949
	var v1956 int32
	_ = v1956
	var v1978 int32
	_ = v1978
	var v1979 int32
	_ = v1979
	var v1980 int32
	_ = v1980
	var v2012 int32
	_ = v2012
	var v2014 int32
	_ = v2014
	var v2017 int32
	_ = v2017
	var v2023 int32
	_ = v2023
	var v2026 int32
	_ = v2026
	var v2055 int32
	_ = v2055
	var v2057 int32
	_ = v2057
	var v2107 int64
	_ = v2107
	var v2124 int32
	_ = v2124
	var v2125 int32
	_ = v2125
	var v2133 int32
	_ = v2133
	var v2165 int32
	_ = v2165
	var v2167 int32
	_ = v2167
	var v2203 int32
	_ = v2203
	var v2204 int64
	_ = v2204
	var v2206 int64
	_ = v2206
	var v2209 int64
	_ = v2209
	var v2211 int32
	_ = v2211
	var v2212 int32
	_ = v2212
	var v2217 int32
	_ = v2217
	var v2219 int32
	_ = v2219
	var v2224 int32
	_ = v2224
	var v2227 int32
	_ = v2227
	var v2230 int64
	_ = v2230
	var v2231 int32
	_ = v2231
	var v2232 int32
	_ = v2232
	var v2236 int32
	_ = v2236
	var v2239 int64
	_ = v2239
	var v2244 int32
	_ = v2244
	var v2253 int32
	_ = v2253
	var v2289 int32
	_ = v2289
	var v2323 int32
	_ = v2323
	var v2324 int32
	_ = v2324
	var v2332 int32
	_ = v2332
	var v2333 int32
	_ = v2333
	var v2334 int32
	_ = v2334
	var v2335 int32
	_ = v2335
	var v2340 int32
	_ = v2340
	var v2341 int32
	_ = v2341
	var v2342 int32
	_ = v2342
	var v2345 int32
	_ = v2345
	var v2346 int32
	_ = v2346
	var v2351 int32
	_ = v2351
	var v2352 int32
	_ = v2352
	var v2353 int32
	_ = v2353
	var v2358 int32
	_ = v2358
	var v2359 int32
	_ = v2359
	var v2360 int32
	_ = v2360
	var v2364 int32
	_ = v2364
	var v2365 int32
	_ = v2365
	var v2368 int32
	_ = v2368
	var v2371 int32
	_ = v2371
	var v2379 int32
	_ = v2379
	var v2380 int32
	_ = v2380
	var v2381 int64
	_ = v2381
	var v2384 int32
	_ = v2384
	var v2387 int32
	_ = v2387
	var v2388 int32
	_ = v2388
	var v2392 int32
	_ = v2392
	var v2396 int32
	_ = v2396
	var v2399 int64
	_ = v2399
	var v2403 int32
	_ = v2403
	var v2404 int64
	_ = v2404
	var v2408 int32
	_ = v2408
	var v2410 int32
	_ = v2410
	var v2413 int32
	_ = v2413
	var v2414 int32
	_ = v2414
	var v2418 int32
	_ = v2418
	var v2422 int32
	_ = v2422
	var v2425 int64
	_ = v2425
	var v2428 int32
	_ = v2428
	var v2429 int32
	_ = v2429
	var v2432 int32
	_ = v2432
	var v2465 int32
	_ = v2465
	var v2467 int32
	_ = v2467
	var v2468 int64
	_ = v2468
	var v2470 int32
	_ = v2470
	var v2471 int32
	_ = v2471
	var v2478 int32
	_ = v2478
	var v2480 int32
	_ = v2480
	var v2508 int32
	_ = v2508
	var v2511 int32
	_ = v2511
	var v2514 int64
	_ = v2514
	var v2515 int32
	_ = v2515
	var v2516 int32
	_ = v2516
	var v2520 int32
	_ = v2520
	var v2522 int64
	_ = v2522
	var v2556 int32
	_ = v2556
	var v2559 int32
	_ = v2559
	var v2564 int32
	_ = v2564
	var v2568 int32
	_ = v2568
	var v2569 int32
	_ = v2569
	var v2570 int32
	_ = v2570
	var v2571 int32
	_ = v2571
	var v2572 int32
	_ = v2572
	var v2576 int32
	_ = v2576
	var v2577 int32
	_ = v2577
	var v2580 int32
	_ = v2580
	var v2584 int32
	_ = v2584
	var v2590 int32
	_ = v2590
	var v2593 int32
	_ = v2593
	var v2595 int32
	_ = v2595
	var v2596 int32
	_ = v2596
	var v2597 int32
	_ = v2597
	var v2609 int32
	_ = v2609
	var v2621 int64
	_ = v2621
	var v2622 int64
	_ = v2622
	var v2626 int64
	_ = v2626
	var v2628 int32
	_ = v2628
	var v2629 int32
	_ = v2629
	var v2635 int32
	_ = v2635
	var v2640 int32
	_ = v2640
	var v2648 int32
	_ = v2648
	var v2649 int32
	_ = v2649
	var v2684 int64
	_ = v2684
	var v2686 int64
	_ = v2686
	var v2688 int64
	_ = v2688
	var v2690 int32
	_ = v2690
	var v2691 int32
	_ = v2691
	var v2698 int32
	_ = v2698
	var v2700 int32
	_ = v2700
	var v2728 int32
	_ = v2728
	var v2731 int32
	_ = v2731
	var v2734 int64
	_ = v2734
	var v2735 int32
	_ = v2735
	var v2736 int32
	_ = v2736
	var v2740 int32
	_ = v2740
	var v2742 int64
	_ = v2742
	var v2775 int32
	_ = v2775
	var v2778 int32
	_ = v2778
	var v2779 int32
	_ = v2779
	var v2784 int32
	_ = v2784
	var v2785 int32
	_ = v2785
	var v2786 int32
	_ = v2786
	var v2789 int32
	_ = v2789
	var v2790 int32
	_ = v2790
	var v2795 int32
	_ = v2795
	var v2796 int32
	_ = v2796
	var v2797 int32
	_ = v2797
	var v2802 int32
	_ = v2802
	var v2803 int32
	_ = v2803
	var v2806 int32
	_ = v2806
	var v2810 int32
	_ = v2810
	var v2811 int32
	_ = v2811
	var v2814 int32
	_ = v2814
	var v2817 int32
	_ = v2817
	var v2825 int32
	_ = v2825
	var v2826 int32
	_ = v2826
	var v2827 int64
	_ = v2827
	var v2830 int32
	_ = v2830
	var v2833 int32
	_ = v2833
	var v2834 int32
	_ = v2834
	var v2838 int32
	_ = v2838
	var v2842 int32
	_ = v2842
	var v2845 int64
	_ = v2845
	var v2849 int32
	_ = v2849
	var v2850 int64
	_ = v2850
	var v2853 int32
	_ = v2853
	var v2854 int32
	_ = v2854
	var v2856 int32
	_ = v2856
	var v2859 int32
	_ = v2859
	var v2860 int32
	_ = v2860
	var v2864 int32
	_ = v2864
	var v2868 int32
	_ = v2868
	var v2871 int64
	_ = v2871
	var v2873 int32
	_ = v2873
	var v2874 int32
	_ = v2874
	var v2882 int64
	_ = v2882
	var v2883 int32
	_ = v2883
	var v2906 int32
	_ = v2906
	var v2909 int32
	_ = v2909
	var v2917 int32
	_ = v2917
	var v2930 int32
	_ = v2930
	var v2953 int32
	_ = v2953
	var v2959 int32
	_ = v2959
	var v2961 int32
	_ = v2961
	var v2964 int32
	_ = v2964
	var v2967 int32
	_ = v2967
	var v2968 int32
	_ = v2968
	var v2975 int32
	_ = v2975
	var v2982 int32
	_ = v2982
	var v2984 int32
	_ = v2984
	var v2985 int32
	_ = v2985
	var v2987 int32
	_ = v2987
	var v2992 int32
	_ = v2992
	var v2994 int32
	_ = v2994
	var v3021 int32
	_ = v3021
	var v3027 int32
	_ = v3027
	var v3059 int32
	_ = v3059
	var v3061 int32
	_ = v3061
	var v3066 int32
	_ = v3066
	var v3068 int32
	_ = v3068
	var v3098 int32
	_ = v3098
	var v3127 int32
	_ = v3127
	var v3133 int32
	_ = v3133
	var v3134 int32
	_ = v3134
	var v3137 int32
	_ = v3137
	var v3138 int32
	_ = v3138
	var v3139 int32
	_ = v3139
	var v3140 int32
	_ = v3140
	var v3145 int32
	_ = v3145
	var v3146 int32
	_ = v3146
	var v3147 int32
	_ = v3147
	var v3150 int32
	_ = v3150
	var v3151 int32
	_ = v3151
	var v3156 int32
	_ = v3156
	var v3157 int32
	_ = v3157
	var v3158 int32
	_ = v3158
	var v3159 int32
	_ = v3159
	var v3164 int32
	_ = v3164
	var v3165 int32
	_ = v3165
	var v3166 int32
	_ = v3166
	var v3171 int32
	_ = v3171
	var v3172 int32
	_ = v3172
	var v3174 int32
	_ = v3174
	var v3175 int64
	_ = v3175
	var v3179 int32
	_ = v3179
	var v3182 int32
	_ = v3182
	var v3191 int32
	_ = v3191
	var v3215 int32
	_ = v3215
	var v3219 int32
	_ = v3219
	var v3221 int32
	_ = v3221
	var v3222 int32
	_ = v3222
	var v3223 int32
	_ = v3223
	var v3224 int32
	_ = v3224
	var v3225 int32
	_ = v3225
	var v3226 int32
	_ = v3226
	var v3229 int32
	_ = v3229
	var v3230 int32
	_ = v3230
	var v3233 int32
	_ = v3233
	var v3234 int32
	_ = v3234
	var v3235 int32
	_ = v3235
	var v3238 int32
	_ = v3238
	var v3270 int32
	_ = v3270
	var v3275 int32
	_ = v3275
	var v3277 int32
	_ = v3277
	var v3279 int32
	_ = v3279
	var v3316 int32
	_ = v3316
	var v3320 int32
	_ = v3320
	var v3348 int32
	_ = v3348
	var v3351 int32
	_ = v3351
	var v3352 int32
	_ = v3352
	var v3353 int32
	_ = v3353
	var v3354 int32
	_ = v3354
	var v3355 int32
	_ = v3355
	var v3358 int32
	_ = v3358
	var v3363 int32
	_ = v3363
	var v3392 int32
	_ = v3392
	var v3394 int32
	_ = v3394
	var v3426 int32
	_ = v3426
	var v3429 int32
	_ = v3429
	var v3431 int32
	_ = v3431
	var v3439 int32
	_ = v3439
	var v3440 int32
	_ = v3440
	var v3441 int32
	_ = v3441
	var v3442 int32
	_ = v3442
	var v3443 int32
	_ = v3443
	var v3447 int32
	_ = v3447
	var v3450 int32
	_ = v3450
	var v3451 int32
	_ = v3451
	var v3452 int32
	_ = v3452
	var v3454 int32
	_ = v3454
	var v3456 int32
	_ = v3456
	var v3457 int32
	_ = v3457
	var v3459 int32
	_ = v3459
	var v3461 int32
	_ = v3461
	var v3464 int32
	_ = v3464
	var v3466 int32
	_ = v3466
	var v3467 int32
	_ = v3467
	var v3468 int32
	_ = v3468
	var v3470 int32
	_ = v3470
	var v3471 int32
	_ = v3471
	var v3472 int32
	_ = v3472
	var v3484 int32
	_ = v3484
	var v3485 int32
	_ = v3485
	var v3486 int32
	_ = v3486
	var v3487 int32
	_ = v3487
	var v3491 int32
	_ = v3491
	var v3503 int32
	_ = v3503
	var v3519 int32
	_ = v3519
	var v3520 int64
	_ = v3520
	var v3525 int32
	_ = v3525
	var v3530 int32
	_ = v3530
	var v3537 int32
	_ = v3537
	var v3542 int32
	_ = v3542
	var v3546 int32
	_ = v3546
	var v3549 int64
	_ = v3549
	var v3569 int32
	_ = v3569
	var v3571 int32
	_ = v3571
	var v3581 int32
	_ = v3581
	var v3594 int32
	_ = v3594
	var v3599 int32
	_ = v3599
	var v3606 int32
	_ = v3606
	var v3613 int32
	_ = v3613
	var v3617 int32
	_ = v3617
	var v3620 int64
	_ = v3620
	var v3625 int32
	_ = v3625
	var v3627 int32
	_ = v3627
	var v3637 int32
	_ = v3637
	var v3654 int32
	_ = v3654
	var v3655 int32
	_ = v3655
	var v3656 int32
	_ = v3656
	var v3659 int32
	_ = v3659
	var v3688 int32
	_ = v3688
	var v3690 int32
	_ = v3690
	var v3723 int32
	_ = v3723
	var v3727 int32
	_ = v3727
	var v3729 int32
	_ = v3729
	var v3762 int32
	_ = v3762
	var v3774 int32
	_ = v3774
	var v3790 int32
	_ = v3790
	var v3791 int64
	_ = v3791
	var v3797 int32
	_ = v3797
	v3 = int32(0)
	v32 = m.G0
	v34 = v32 - int32(1664)
	m.G0 = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v3
	v38 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1056, 2))) = uint16(v38)
	goto L1
L1:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 25, 1))))
	if v42&int32(28) == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v3790 = int32(m.ExcTag)
	v3791 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3762
	F__ZN5mtr_tD2Ev(m, v3774)
	mBase = m.M
	v3797 = m.ExcPending
	if v3797 != 0 {
		goto L769
	} else {
		goto L770
	}
L4:
	;
	goto L7
L5:
	;
	v3727 = v34
	v3729 = int32(37)
	goto L6
L6:
	;
	m.G0 = v3727 + int32(1664)
	return v3729
L7:
	;
	v47 = int32(0)
	v50 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v47, int32(100), v47)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v50 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v3762 = v34
	v3774 = v3
	goto L3
L10:
	;
	goto L8
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = v50
	goto L13
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1052, 4))) = v50
	goto L14
L14:
	;
	v62 = v34 + int32(328)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v64 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 688, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 160, 4))) = v64
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4))) = v63
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 20, 4))) = v34 + int32(360)
	v78 = v34 + int32(492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 176, 4))) = v78
	v81 = v34 + int32(500)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 168, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 164, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 172, 4))) = v78
	goto L17
L15:
	;
	v85 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 688, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 160, 4))) = v85
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 2))) = uint16(v85)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v85
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 712, 4))) = v85
	v102 = v34 + int32(492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 176, 4))) = v102
	v105 = v34 + int32(500)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 168, 4))) = v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 164, 4))) = v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 172, 4))) = v102
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 6, 1))))
	v111 = v109 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 6, 1))) = uint8(v111)
	goto L18
L17:
	;
	goto L15
L18:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 44, 8))) = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 80, 8))) = int64(4294967299)
	v122 = int32(1)
	v124 = F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m, v117, v122, v41, v122, v62)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		v3762 = v34
		v3774 = v62
		goto L3
	} else {
		goto L20
	}
L19:
	;
	F__ZN5mtr_t6commitEv(m, v3637)
	mBase = m.M
	v3654 = m.ExcPending
	if v3654 != 0 {
		v3762 = v3625
		v3774 = v3637
		goto L3
	} else {
		goto L760
	}
L20:
	;
	if v124 != 0 {
		v3625 = v34
		v3627 = v124
		v3637 = v62
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
	v128 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v126, int32(168), 8)))))
	if v128 == int64(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	base.MemoryFill(m, v34+int32(248), int32(0), int32(80))
	goto L39
L23:
	;
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1416, 8)))
	if v128 == v131 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v133 = int32(0)
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1344, 8)))
	if base.Ui64(v134) <= base.Ui64(v128) {
		v3625 = v34
		v3627 = v133
		v3637 = v62
		goto L19
	} else {
		goto L25
	}
L25:
	;
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1352, 8)))
	if base.Ui64(v128) < base.Ui64(v136) {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1360, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1364, 4)))
	if v138 == v139 {
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v146 = v138
	v148 = (v139 - v138) >> (uint(int32(3)) % 32)
	goto L28
L28:
	;
	v176 = int32(base.Ui32(v148) >> (uint(int32(1)) % 32))
	v179 = v146 + v176<<(uint(int32(3))%32)
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 8)))
	v183 = base.B2i32(base.Ui64(v182) < base.Ui64(v128))
	if base.Ui64(v182) < base.Ui64(v128) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v184 == v139 {
		goto L22
	} else {
		goto L37
	}
L30:
	;
	v184 = v179 + int32(8)
	goto L32
L31:
	;
	v184 = v146
	goto L32
L32:
	;
	if base.Ui64(v182) < base.Ui64(v128) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v188 = v148 + (v176 ^ int32(-1))
	goto L35
L34:
	;
	v188 = v176
	goto L35
L35:
	;
	if v188 != 0 {
		v146 = v184
		v148 = v188
		goto L28
	} else {
		goto L36
	}
L36:
	;
	goto L29
L37:
	;
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 8)))
	if base.Ui64(v190) <= base.Ui64(v128) {
		v3625 = v34
		v3627 = v133
		v3637 = v62
		goto L19
	} else {
		goto L38
	}
L38:
	;
	goto L22
L39:
	;
	v229 = v34 + int32(292)
	v234 = m.G0
	v236 = v234 - int32(32)
	v238 = v236 + int32(16)
	v239 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 8))) = v239
	v242 = v236 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 8))) = v239
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 8, 8))) = v239
	v247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 8))) = v247
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(300))), 0, 8))) = v251
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(308))), 0, 8))) = v255
	goto L44
L40:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
	if v263&int32(8) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L42:
	;
	goto L40
L44:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	v298 = l0
	v299 = l1
	v301 = v34
	v309 = v41
	v310 = v63
	v311 = v115
	v313 = v62
	v315 = v288
	v316 = v63 + int32(1344)
	v318 = v289
	v320 = v3
	v323 = v41 + int32(12)
	v325 = v34 + int32(92)
	v326 = v229
	v327 = v34 + int32(264)
	goto L55
L47:
	;
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 320, 8))) = v285
	v288 = v284
	v289 = int32(1)
	goto L46
L48:
	;
	v280 = v63 + int32(1344)
	if v280 != v34+int32(248) {
		v288 = v280
		v289 = int32(0)
		goto L46
	} else {
		goto L52
	}
L49:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 37, 1))))
	if v269&int32(64) != 0 {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1432, 1))))
	if v274&int32(3) != 0 {
		v284 = v34 + int32(248)
		goto L47
	} else {
		goto L51
	}
L51:
	;
	goto L48
L52:
	;
	v284 = v280
	goto L47
L53:
	;
	goto L748
L54:
	;
	v3569 = v456
	v3571 = int32(37)
	v3581 = v468
	v3594 = v481
	goto L53
L55:
	;
	goto L57
L56:
	;
	v3569 = v3442
	v3571 = int32(12)
	v3581 = v3454
	v3594 = v3467
	goto L53
L57:
	;
	if v318 != 0 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	if v3486 == int32(0) {
		v298 = v3439
		v299 = v3440
		v301 = v3442
		v309 = v3450
		v310 = v3451
		v311 = v3452
		v313 = v3454
		v315 = v3456
		v316 = v3457
		v318 = v3459
		v320 = v3461
		v323 = v3464
		v325 = v3466
		v326 = v3467
		v327 = v3468
		goto L55
	} else {
		goto L747
	}
L59:
	;
	v3519 = int32(m.ExcTag)
	v3520 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3491
	goto L733
L60:
	;
	goto L63
L61:
	;
	goto L62
L62:
	;
	v453 = v298
	v454 = v299
	v456 = v301
	v464 = v309
	v465 = v310
	v466 = v311
	v468 = v313
	v470 = v315
	v471 = v316
	v473 = v318
	v475 = v320
	v478 = v323
	v480 = v325
	v481 = v326
	v482 = v327
	goto L113
L63:
	;
	v329 = int32(27587136)
	goto L69
L64:
	;
	if v350 != 0 {
		goto L73
	} else {
		goto L74
	}
L66:
	;
	goto L64
L67:
	;
	v350 = v348
	goto L66
L68:
	;
	v348 = int32(10)
	goto L67
L69:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587136, 0, 4)))
	switch v336&int32(2147483647) - int32(2147483646) {
	case 0:
		v348 = int32(6)
		goto L67
	case 1:
		goto L68
	default:
		goto L71
	}
L70:
	;
	v350 = int32(0)
	goto L66
L71:
	;
	v344 = base.AtomicRmwCmpxchg32(m, v329, int32(0), v336, v336+int32(1))
	if v344 != v336 {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(27587136))
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		v3491 = v301
		v3503 = v313
		goto L59
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	base.Simd_p_fx460(m, v301)
	goto L77
L76:
	;
	goto L75
L77:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587184, 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587188, 0, 4)))
	F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE18__assign_with_sizeB8ne200100IPyS5_EEvT_T0_l(m, v327, v363, v365, (v365-v363)>>(uint(int32(3))%32))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v413 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587200, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 280, 8))) = v413
	goto L97
L79:
	;
	v371 = int32(m.ExcTag)
	v372 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v301
	goto L81
L80:
	;
	goto L78
L81:
	;
	v375 = int32(27587136)
	goto L85
L82:
	;
	{
		m.ExcTag = uint32(v371)
		m.ExcVals[0] = uint64(v372)
		m.ExcPending = 1
	}
	v3491 = v301
	v3503 = v313
	goto L59
L84:
	;
	goto L82
L85:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587136, 4, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587136, 0, 4)))
	v387 = int32(1)
	v391 = v386 & int32(2147483647)
	if v391 != v387 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v398 != 0 {
		goto L94
	} else {
		goto L95
	}
L87:
	;
	v394 = v386 - v387
	goto L89
L88:
	;
	v394 = int32(0)
	goto L89
L89:
	;
	if v391 != int32(2147483647) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v398 = v394
	goto L92
L91:
	;
	v398 = int32(0)
	goto L92
L92:
	;
	v400 = base.AtomicRmwCmpxchg32(m, v375, int32(0), v386, v398)
	if v400 != v386 {
		goto L85
	} else {
		goto L93
	}
L93:
	;
	goto L86
L94:
	;
	goto L84
L95:
	;
	v402 = int32(0)
	if base.B2i32(v385 == v402)&base.B2i32(v402 <= v386) != 0 {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	F___wasilibc_futex_wake_wasix(m, v375, v391)
	mBase = m.M
	goto L94
L97:
	;
	v415 = int32(27587136)
	goto L101
L98:
	;
	goto L62
L100:
	;
	goto L98
L101:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587136, 4, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587136, 0, 4)))
	v427 = int32(1)
	v431 = v426 & int32(2147483647)
	if v431 != v427 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	if v438 != 0 {
		goto L110
	} else {
		goto L111
	}
L103:
	;
	v434 = v426 - v427
	goto L105
L104:
	;
	v434 = int32(0)
	goto L105
L105:
	;
	if v431 != int32(2147483647) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v438 = v434
	goto L108
L107:
	;
	v438 = int32(0)
	goto L108
L108:
	;
	v440 = base.AtomicRmwCmpxchg32(m, v415, int32(0), v426, v438)
	if v440 != v426 {
		goto L101
	} else {
		goto L109
	}
L109:
	;
	goto L102
L110:
	;
	goto L100
L111:
	;
	v442 = int32(0)
	if base.B2i32(v425 == v442)&base.B2i32(v442 <= v426) != 0 {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	F___wasilibc_futex_wake_wasix(m, v415, v431)
	mBase = m.M
	goto L110
L113:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 64, 4)))
	v485 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 48, 4))) = v485
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 4, 4)))
	v490 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487-int32(2))), 0, 2))))
	v491 = int32(8)
	v497 = (v490<<(uint(v491)%32) | int32(base.Ui32(v490)>>(uint(v491)%32))) & int32(65535)
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v503 = (v485 - v501) & v487
	v504 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 42, 1))))
	if v504 < v485 {
		goto L117
	} else {
		goto L118
	}
L114:
	;
	v3470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3441)), 12, 4)))
	v3471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3470)), 168, 4)))
	v3472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3471)), 12, 4)))
	if v3472 != int32(-1) {
		goto L727
	} else {
		goto L728
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 4, 4))) = v514 + v503
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 64, 4)))
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4))) = v456 + int32(1056)
	if v536&(v501-int32(1))&int32(65531) != int32(112) {
		goto L123
	} else {
		goto L124
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 4, 4))) = int32(0)
	goto L54
L117:
	;
	if v490 == int32(0) {
		goto L116
	} else {
		goto L120
	}
L118:
	;
	v514 = v497
	v515 = int32(116)
	goto L119
L119:
	;
	if base.Ui32(v514) < base.Ui32(v515) {
		goto L116
	} else {
		goto L121
	}
L120:
	;
	v514 = (v501 - int32(1)) & (v497 + v487)
	v515 = int32(112)
	goto L119
L121:
	;
	v519 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503+int32(40))), 0, 2))))
	v520 = int32(8)
	if base.Ui32(v514) <= base.Ui32((v519<<(uint(v520)%32)|int32(base.Ui32(v519)>>(uint(v520)%32)))&int32(65535)) {
		goto L115
	} else {
		goto L122
	}
L122:
	;
	goto L116
L123:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 32, 4)))
	v557 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v536, v464, v456+int32(1056), int32(base.Ui32(v549)>>(uint(int32(20))%32))&int32(1023), int32(-1), v456+int32(1052))
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L126
	}
L124:
	;
	v3439 = v453
	v3440 = v454
	v3441 = v535
	v3442 = v456
	v3443 = v501
	v3447 = v536
	v3450 = v464
	v3451 = v465
	v3452 = v466
	v3454 = v468
	v3456 = v470
	v3457 = v471
	v3459 = v473
	v3461 = v475
	v3464 = v478
	v3466 = v480
	v3467 = v481
	v3468 = v482
	goto L125
L125:
	;
	goto L114
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4))) = v557
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 36, 4)))
	v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+v561&int32(1)-int32(6))), 0, 1))))
	if v567&int32(16) != 0 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v3215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4)))
	if v3215 != v456+int32(1056) {
		goto L698
	} else {
		goto L699
	}
L128:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	if v570 != 0 {
		goto L131
	} else {
		goto L132
	}
L129:
	;
	goto L130
L130:
	;
	v595 = v567 & int32(32)
	if v561&int32(16384) != 0 {
		goto L138
	} else {
		goto L139
	}
L131:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1464, 4)))
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v585, int32(1), int32(1034), int32(8680646), int32(0))
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L136
	}
L132:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 32, 4)))
	if (int32(base.Ui32(v571)>>(uint(int32(20))%32))^v571)&int32(1023) != 0 {
		v3191 = v536
		goto L127
	} else {
		goto L133
	}
L133:
	;
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 24, 1))))
	if v577&int32(64) == int32(0) {
		goto L131
	} else {
		goto L134
	}
L134:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 16, 4)))
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 64, 4)))
	if v583 != 0 {
		v3191 = v536
		goto L127
	} else {
		goto L135
	}
L135:
	;
	goto L131
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 216, 4))) = int32(52)
	v3191 = v536
	goto L127
L137:
	;
	v2953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4))) = v2953 + int32(1)
	if v475 == int32(0) {
		v3191 = v2930
		goto L127
	} else {
		goto L667
	}
L138:
	;
	if v595 != 0 {
		v3191 = v536
		goto L127
	} else {
		goto L666
	}
L139:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 24, 4)))
	if v598&int32(64) != 0 {
		goto L146
	} else {
		goto L147
	}
L140:
	;
	v2906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 216, 4)))
	if v2906 == int32(0) {
		goto L662
	} else {
		goto L663
	}
L141:
	;
	v2856 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 243, 1))))
	if v2856 < int32(0) {
		goto L654
	} else {
		goto L655
	}
L142:
	;
	v2930 = v2571
	goto L137
L143:
	;
	if v595 == int32(0) {
		v2930 = v536
		goto L137
	} else {
		goto L612
	}
L144:
	;
	F__ZL27row_sel_reset_old_vers_heapP14row_prebuilt_t(m, v453)
	mBase = m.M
	v2556 = m.ExcPending
	if v2556 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L596
	}
L145:
	;
	v2468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1352, 8)))
	if base.Ui64(v654) < base.Ui64(v2468) {
		goto L143
	} else {
		goto L583
	}
L146:
	;
	v601 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1432, 1))))
	if v601&int32(3) == int32(0) {
		goto L138
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 64, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 12, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 168, 4)))
	v668 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 56, 8)))
	v669 = int64(56)
	v671 = int64(65280)
	v673 = int64(40)
	v676 = int64(16711680)
	v678 = int64(24)
	v680 = int64(4278190080)
	v682 = int64(8)
	v703 = v668<<(uint(v669)%64) | v668&v671<<(uint(v673)%64) | (v668&v676<<(uint(v678)%64) | v668&v680<<(uint(v682)%64)) | (int64(base.Ui64(v668)>>(uint(v682)%64))&v680 | int64(base.Ui64(v668)>>(uint(v678)%64))&v676 | (int64(base.Ui64(v668)>>(uint(v673)%64))&v671 | int64(base.Ui64(v668)>>(uint(v669)%64))))
	if v668 == int64(0) {
		goto L164
	} else {
		goto L165
	}
L149:
	;
	v609 = int32(base.Ui32(v598)>>(uint(int32(14))%32)) & int32(4095)
	if v609 != 0 {
		v626 = v609
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v628 = v626 + v536
	v629 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 2))))
	v630 = int32(8)
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(2))), 0, 4)))
	v654 = base.I64_extend_i32_u(v629<<(uint(v630)%32)|int32(base.Ui32(v629)>>(uint(v630)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v642^base.I32_rotr(v642, int32(16)))&int32(-16711936))>>(uint(v630)%32))^base.I32_rotr(v642, v630))
	v655 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 8)))
	if base.Ui64(v655) <= base.Ui64(v654) {
		goto L153
	} else {
		goto L154
	}
L151:
	;
	v610 = int32(0)
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464+int32(28))), 0, 4)))
	v617 = int32(base.Ui32(v613)>>(uint(int32(10))%32)) & int32(1023)
	if v617 == v610 {
		v626 = v610
		goto L150
	} else {
		goto L152
	}
L152:
	;
	v623 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v617<<(uint(int32(1))%32))), 4, 2))))
	v626 = v623 & int32(16383)
	goto L150
L153:
	;
	v659 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639744), int32(0), 8)))))
	if base.Ui64(v659) <= base.Ui64(v654) {
		v2882 = v654
		v2883 = v536
		goto L140
	} else {
		goto L156
	}
L154:
	;
	goto L155
L155:
	;
	v663 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1416, 8)))
	if v654 != v663 {
		goto L145
	} else {
		goto L158
	}
L156:
	;
	v661 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1416, 8)))
	if v654 != v661 {
		goto L144
	} else {
		goto L157
	}
L157:
	;
	goto L143
L158:
	;
	goto L143
L159:
	;
	v2465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v468, v722, v2465)
	mBase = m.M
	v2467 = m.ExcPending
	if v2467 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L582
	}
L160:
	;
	v2323 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v456+int32(88))
	mBase = m.M
	v2324 = m.ExcPending
	if v2324 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L544
	}
L161:
	;
	if v595 == int32(0) {
		goto L160
	} else {
		goto L542
	}
L162:
	;
	v2203 = int32(1)
	v2204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 72, 8)))
	if v703 == v2204 {
		v2244 = v2203
		goto L522
	} else {
		goto L523
	}
L163:
	;
	v823 = v739 + v821
	v824 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823)), 0, 2))))
	v825 = int32(8)
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823+int32(2))), 0, 4)))
	v849 = base.I64_extend_i32_u(v824<<(uint(v825)%32)|int32(base.Ui32(v824)>>(uint(v825)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v837^base.I32_rotr(v837, int32(16)))&int32(-16711936))>>(uint(v825)%32))^base.I32_rotr(v837, v825))
	v850 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823)), 6, 1))))
	if int32(0) <= v850 {
		goto L202
	} else {
		goto L203
	}
L164:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
	if base.Ui32(int32(4)) < base.Ui32(v807) {
		v3191 = v536
		goto L127
	} else {
		goto L190
	}
L165:
	;
	v708 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639744), int32(0), 8)))))
	if base.Ui64(v708) <= base.Ui64(v703) {
		goto L164
	} else {
		goto L166
	}
L166:
	;
	v710 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1432, 1))))
	if v710&int32(3) == int32(0) {
		v2930 = v536
		goto L137
	} else {
		goto L167
	}
L167:
	;
	v715 = int32(0)
	if v473|base.B2i32(v595 != v715) == v715 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v720 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 8, 8)))
	if base.Ui64(v703) < base.Ui64(v720) {
		v2930 = v536
		goto L137
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 24, 4)))
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 96, 4)))
	F__Z26row_build_row_ref_in_tupleP8dtuple_tPKhPK12dict_index_tPt(m, v723, v536, v464, v557)
	mBase = m.M
	v725 = m.ExcPending
	if v725 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L172
	}
L171:
	;
	goto L170
L172:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 96, 4)))
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 68, 4)))
	v728 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 44, 4))) = v728
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 88, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 80, 8))) = int64(17179869187)
	v736 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, v727, v726, int32(4), v728, v468)
	mBase = m.M
	v737 = m.ExcPending
	if v737 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L173
	}
L173:
	;
	if v736 != 0 {
		v3569 = v456
		v3571 = v736
		v3581 = v468
		v3594 = v481
		goto L53
	} else {
		goto L174
	}
L174:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 68, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 4, 4)))
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v742 = int32(1)
	v748 = v739&(v741-v742)&int32(65535) - int32(99)
	if v742<<(uint(v748)%32)&int32(139269) != 0 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	v772 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 88, 4))) = v772
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 24, 4)))
	v779 = int32(base.Ui32(v775)>>(uint(int32(14))%32)) & int32(4095)
	if v779 != 0 {
		v821 = v779
		v822 = v772
		goto L163
	} else {
		goto L185
	}
L176:
	;
	v756 = base.B2i32(base.Ui32(v748) <= base.Ui32(int32(17)))
	goto L178
L177:
	;
	v756 = int32(0)
	goto L178
L178:
	;
	if v756 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v761 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738+int32(28))), 0, 2))))
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 28, 4)))
	if base.Ui32(int32(base.Ui32(v762)>>(uint(int32(10))%32))&int32(1023)) <= base.Ui32(v761) {
		goto L175
	} else {
		goto L182
	}
L180:
	;
	goto L181
L181:
	;
	if v595 == int32(0) {
		goto L160
	} else {
		goto L183
	}
L182:
	;
	goto L181
L183:
	;
	if v473 == int32(0) {
		goto L159
	} else {
		goto L184
	}
L184:
	;
	goto L162
L185:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 32, 4)))
	v789 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v739, v466, int32(0), int32(base.Ui32(v781)>>(uint(int32(20))%32))&int32(1023), int32(-1), v456+int32(1052))
	mBase = m.M
	v790 = m.ExcPending
	if v790 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L186
	}
L186:
	;
	v791 = int32(1)
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 28, 4)))
	v796 = int32(base.Ui32(v792)>>(uint(int32(10))%32)) & int32(1023)
	if base.Ui32(v796) <= base.Ui32(v791) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v799 = v791
	goto L189
L188:
	;
	v799 = v796
	goto L189
L189:
	;
	v803 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789+v799<<(uint(int32(1))%32))), 4, 2))))
	v821 = v803 & int32(16383)
	v822 = v789
	goto L163
L190:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1464, 4)))
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 8, 4))) = v811
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 8))) = v703
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v810, int32(1), int32(1034), int32(8903288), v456)
	mBase = m.M
	v818 = m.ExcPending
	if v818 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L191
	}
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 216, 4))) = int32(52)
	v3191 = v536
	goto L127
L192:
	;
	v2165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v468, v722, v2165)
	mBase = m.M
	v2167 = m.ExcPending
	if v2167 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L520
	}
L193:
	;
	v2124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 216, 4)))
	if v2124 != 0 {
		goto L161
	} else {
		goto L518
	}
L194:
	;
	v2023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 8, 4)))
	if v2023 != 0 {
		goto L509
	} else {
		goto L510
	}
L195:
	;
	v2012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, v468, v722, v2012)
	mBase = m.M
	v2014 = m.ExcPending
	if v2014 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L508
	}
L196:
	;
	v1978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4)))
	v1979 = F__ZL21row_check_index_matchP14row_prebuilt_tPKhPK12dict_index_tPKtS2_S5_S7_(m, v453, v1949, v466, v1956, v536, v464, v1978)
	mBase = m.M
	v1980 = m.ExcPending
	if v1980 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L507
	}
L197:
	;
	v1205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 8)))
	if base.Ui64(v1205) <= base.Ui64(v849) {
		goto L330
	} else {
		goto L331
	}
L198:
	;
	switch v1124 {
	case 0, 9:
		goto L304
	default:
		v3569 = v456
		v3571 = v1124
		v3581 = v468
		v3594 = v481
		goto L53
	}
L199:
	;
	F__ZN11purge_sys_t10view_guardD2Ev(m, v964)
	mBase = m.M
	v1122 = m.ExcPending
	if v1122 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L303
	}
L200:
	;
	v1043 = int32(1)
	v1044 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 72, 8)))
	if v849 == v1044 {
		v1084 = v1043
		goto L279
	} else {
		goto L280
	}
L201:
	;
	if v822 == int32(0) {
		goto L232
	} else {
		goto L233
	}
L202:
	;
	if v473 == int32(0) {
		goto L200
	} else {
		goto L231
	}
L203:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 4)))
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 36, 4)))
	v860 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739+v854&int32(1)-int32(6))), 0, 1))))
	if v860&int32(32) != 0 {
		goto L54
	} else {
		goto L204
	}
L204:
	;
	v867 = int32(1)
	v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 72, 8)))
	if v849 == v868 {
		v908 = v867
		goto L206
	} else {
		goto L207
	}
L205:
	;
	if v917 != 0 {
		goto L202
	} else {
		goto L225
	}
L206:
	;
	v917 = v908
	goto L205
L207:
	;
	v870 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 8)))
	if base.Ui64(v870) <= base.Ui64(v849) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v917 = int32(0)
	goto L205
L209:
	;
	goto L210
L210:
	;
	v873 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 8, 8)))
	if base.Ui64(v849) < base.Ui64(v873) {
		v908 = v867
		goto L206
	} else {
		goto L211
	}
L211:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 16, 4)))
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 20, 4)))
	if v875 == v876 {
		v908 = v867
		goto L206
	} else {
		goto L212
	}
L212:
	;
	v881 = (v876 - v875) >> (uint(int32(3)) % 32)
	v883 = v875
	goto L213
L213:
	;
	v888 = int32(base.Ui32(v881) >> (uint(int32(1)) % 32))
	v891 = v883 + v888<<(uint(int32(3))%32)
	v894 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 0, 8)))
	v895 = base.B2i32(base.Ui64(v894) < base.Ui64(v849))
	if base.Ui64(v894) < base.Ui64(v849) {
		goto L215
	} else {
		goto L216
	}
L214:
	;
	if v896 == v876 {
		goto L222
	} else {
		goto L223
	}
L215:
	;
	v896 = v891 + int32(8)
	goto L217
L216:
	;
	v896 = v883
	goto L217
L217:
	;
	if base.Ui64(v894) < base.Ui64(v849) {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v900 = v881 + (v888 ^ int32(-1))
	goto L220
L219:
	;
	v900 = v888
	goto L220
L220:
	;
	if v900 != 0 {
		v881 = v900
		v883 = v896
		goto L213
	} else {
		goto L221
	}
L221:
	;
	goto L214
L222:
	;
	v917 = int32(1)
	goto L205
L223:
	;
	goto L224
L224:
	;
	v903 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896)), 0, 8)))
	v908 = base.B2i32(base.Ui64(v849) < base.Ui64(v903))
	goto L206
L225:
	;
	v918 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 8)))
	if base.Ui64(v918) <= base.Ui64(v849) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v922 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639744), int32(0), 8)))))
	if base.Ui64(v922) <= base.Ui64(v849) {
		v2107 = v849
		goto L193
	} else {
		goto L229
	}
L227:
	;
	goto L228
L228:
	;
	if v473 != 0 {
		goto L201
	} else {
		goto L230
	}
L229:
	;
	goto L228
L230:
	;
	goto L159
L231:
	;
	goto L201
L232:
	;
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 32, 4)))
	v937 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v739, v466, int32(0), int32(base.Ui32(v929)>>(uint(int32(20))%32))&int32(1023), int32(-1), v456+int32(1052))
	mBase = m.M
	v938 = m.ExcPending
	if v938 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L235
	}
L233:
	;
	v939 = v822
	goto L234
L234:
	;
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 4)))
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v940)), 36, 4)))
	v947 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739+v941&int32(1)-int32(6))), 0, 1))))
	if v947&int32(32) == int32(0) {
		goto L237
	} else {
		goto L238
	}
L235:
	;
	v939 = v937
	goto L234
L236:
	;
	v964 = F__ZN11purge_sys_t10view_guardC2ENS0_5guardE(m, v456+int32(232))
	mBase = m.M
	v965 = m.ExcPending
	if v965 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L244
	}
L237:
	;
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4)))
	v960 = F__ZL21row_check_index_matchP14row_prebuilt_tPKhPK12dict_index_tPKtS2_S5_S7_(m, v453, v739, v466, v939, v536, v464, v959)
	mBase = m.M
	v961 = m.ExcPending
	if v961 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L243
	}
L238:
	;
	v952 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 5, 1))))
	if v952&int32(64) != 0 {
		goto L236
	} else {
		goto L239
	}
L239:
	;
	if v849 == int64(0) {
		goto L237
	} else {
		goto L240
	}
L240:
	;
	v957 = F__ZNK11purge_sys_t12is_purgeableEy(m, v849)
	mBase = m.M
	v958 = m.ExcPending
	if v958 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L241
	}
L241:
	;
	if v957 != 0 {
		goto L159
	} else {
		goto L242
	}
L242:
	;
	goto L237
L243:
	;
	v1124 = v960
	goto L198
L244:
	;
	goto L246
L245:
	;
	F__ZN11purge_sys_t10view_guardD2Ev(m, v964)
	mBase = m.M
	v1038 = m.ExcPending
	if v1038 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L277
	}
L246:
	;
	if v849 != int64(0) {
		goto L249
	} else {
		goto L250
	}
L248:
	;
	v1030 = int32(m.ExcTag)
	v1031 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v456
	F__ZN11purge_sys_t10view_guardD2Ev(m, v964)
	mBase = m.M
	v1035 = m.ExcPending
	if v1035 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L276
	}
L249:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964)), 0, 4)))
	if v970 == int32(-1) {
		goto L252
	} else {
		goto L253
	}
L250:
	;
	goto L251
L251:
	;
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4)))
	v1028 = F__ZL21row_check_index_matchP14row_prebuilt_tPKhPK12dict_index_tPKtS2_S5_S7_(m, v453, v739, v466, v939, v536, v464, v1027)
	mBase = m.M
	v1029 = m.ExcPending
	if v1029 != 0 {
		goto L248
	} else {
		goto L275
	}
L252:
	;
	v973 = int32(27587168)
	goto L254
L253:
	;
	v973 = int32(27587040)
	goto L254
L254:
	;
	v978 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 8)))
	if base.Ui64(v978) <= base.Ui64(v849) {
		goto L256
	} else {
		goto L257
	}
L255:
	;
	if v1026 != 0 {
		goto L245
	} else {
		goto L274
	}
L256:
	;
	v1026 = int32(0)
	goto L255
L257:
	;
	goto L258
L258:
	;
	v981 = int32(1)
	v982 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 8, 8)))
	if base.Ui64(v849) < base.Ui64(v982) {
		v1017 = v981
		goto L259
	} else {
		goto L260
	}
L259:
	;
	v1026 = v1017
	goto L255
L260:
	;
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 16, 4)))
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 20, 4)))
	if v984 == v985 {
		v1017 = v981
		goto L259
	} else {
		goto L261
	}
L261:
	;
	v990 = (v985 - v984) >> (uint(int32(3)) % 32)
	v992 = v984
	goto L262
L262:
	;
	v997 = int32(base.Ui32(v990) >> (uint(int32(1)) % 32))
	v1000 = v992 + v997<<(uint(int32(3))%32)
	v1003 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 0, 8)))
	v1004 = base.B2i32(base.Ui64(v1003) < base.Ui64(v849))
	if base.Ui64(v1003) < base.Ui64(v849) {
		goto L264
	} else {
		goto L265
	}
L263:
	;
	if v1005 == v985 {
		goto L271
	} else {
		goto L272
	}
L264:
	;
	v1005 = v1000 + int32(8)
	goto L266
L265:
	;
	v1005 = v992
	goto L266
L266:
	;
	if base.Ui64(v1003) < base.Ui64(v849) {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v1009 = v990 + (v997 ^ int32(-1))
	goto L269
L268:
	;
	v1009 = v997
	goto L269
L269:
	;
	if v1009 != 0 {
		v990 = v1009
		v992 = v1005
		goto L262
	} else {
		goto L270
	}
L270:
	;
	goto L263
L271:
	;
	v1026 = int32(1)
	goto L255
L272:
	;
	goto L273
L273:
	;
	v1012 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 0, 8)))
	v1017 = base.B2i32(base.Ui64(v849) < base.Ui64(v1012))
	goto L259
L274:
	;
	goto L251
L275:
	;
	goto L199
L276:
	;
	{
		m.ExcTag = uint32(v1030)
		m.ExcVals[0] = uint64(v1031)
		m.ExcPending = 1
	}
	v3491 = v456
	v3503 = v468
	goto L59
L277:
	;
	goto L159
L278:
	;
	v1094 = int32(0)
	if v1093 == v1094 {
		v1202 = v822
		v1203 = int64(-1)
		v1204 = v1094
		goto L197
	} else {
		goto L298
	}
L279:
	;
	v1093 = v1084
	goto L278
L280:
	;
	v1046 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 8)))
	if base.Ui64(v1046) <= base.Ui64(v849) {
		goto L281
	} else {
		goto L282
	}
L281:
	;
	v1093 = int32(0)
	goto L278
L282:
	;
	goto L283
L283:
	;
	v1049 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 8, 8)))
	if base.Ui64(v849) < base.Ui64(v1049) {
		v1084 = v1043
		goto L279
	} else {
		goto L284
	}
L284:
	;
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 16, 4)))
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 20, 4)))
	if v1051 == v1052 {
		v1084 = v1043
		goto L279
	} else {
		goto L285
	}
L285:
	;
	v1057 = (v1052 - v1051) >> (uint(int32(3)) % 32)
	v1059 = v1051
	goto L286
L286:
	;
	v1064 = int32(base.Ui32(v1057) >> (uint(int32(1)) % 32))
	v1067 = v1059 + v1064<<(uint(int32(3))%32)
	v1070 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 0, 8)))
	v1071 = base.B2i32(base.Ui64(v1070) < base.Ui64(v849))
	if base.Ui64(v1070) < base.Ui64(v849) {
		goto L288
	} else {
		goto L289
	}
L287:
	;
	if v1072 == v1052 {
		goto L295
	} else {
		goto L296
	}
L288:
	;
	v1072 = v1067 + int32(8)
	goto L290
L289:
	;
	v1072 = v1059
	goto L290
L290:
	;
	if base.Ui64(v1070) < base.Ui64(v849) {
		goto L291
	} else {
		goto L292
	}
L291:
	;
	v1076 = v1057 + (v1064 ^ int32(-1))
	goto L293
L292:
	;
	v1076 = v1064
	goto L293
L293:
	;
	if v1076 != 0 {
		v1057 = v1076
		v1059 = v1072
		goto L286
	} else {
		goto L294
	}
L294:
	;
	goto L287
L295:
	;
	v1093 = int32(1)
	goto L278
L296:
	;
	goto L297
L297:
	;
	v1079 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 0, 8)))
	v1084 = base.B2i32(base.Ui64(v849) < base.Ui64(v1079))
	goto L279
L298:
	;
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 4)))
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 36, 4)))
	v1105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739+v1099&int32(1)-int32(6))), 0, 1))))
	if v1105&int32(32) != 0 {
		goto L159
	} else {
		goto L299
	}
L299:
	;
	if v595 == int32(0) {
		goto L195
	} else {
		goto L300
	}
L300:
	;
	if v822 != 0 {
		v1949 = v739
		v1956 = v822
		goto L196
	} else {
		goto L301
	}
L301:
	;
	v1111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 32, 4)))
	v1119 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v739, v466, int32(0), int32(base.Ui32(v1111)>>(uint(int32(20))%32))&int32(1023), int32(-1), v456+int32(1052))
	mBase = m.M
	v1120 = m.ExcPending
	if v1120 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L302
	}
L302:
	;
	v1949 = v739
	v1956 = v1119
	goto L196
L303:
	;
	v1124 = v1028
	goto L198
L304:
	;
	v1130 = int32(1)
	v1131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 72, 8)))
	if v849 == v1131 {
		v1171 = v1130
		goto L306
	} else {
		goto L307
	}
L305:
	;
	if v1180 != 0 {
		goto L325
	} else {
		goto L326
	}
L306:
	;
	v1180 = v1171
	goto L305
L307:
	;
	v1133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 8)))
	if base.Ui64(v1133) <= base.Ui64(v849) {
		goto L308
	} else {
		goto L309
	}
L308:
	;
	v1180 = int32(0)
	goto L305
L309:
	;
	goto L310
L310:
	;
	v1136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 8, 8)))
	if base.Ui64(v849) < base.Ui64(v1136) {
		v1171 = v1130
		goto L306
	} else {
		goto L311
	}
L311:
	;
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 16, 4)))
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 20, 4)))
	if v1138 == v1139 {
		v1171 = v1130
		goto L306
	} else {
		goto L312
	}
L312:
	;
	v1144 = (v1139 - v1138) >> (uint(int32(3)) % 32)
	v1146 = v1138
	goto L313
L313:
	;
	v1151 = int32(base.Ui32(v1144) >> (uint(int32(1)) % 32))
	v1154 = v1146 + v1151<<(uint(int32(3))%32)
	v1157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 8)))
	v1158 = base.B2i32(base.Ui64(v1157) < base.Ui64(v849))
	if base.Ui64(v1157) < base.Ui64(v849) {
		goto L315
	} else {
		goto L316
	}
L314:
	;
	if v1159 == v1139 {
		goto L322
	} else {
		goto L323
	}
L315:
	;
	v1159 = v1154 + int32(8)
	goto L317
L316:
	;
	v1159 = v1146
	goto L317
L317:
	;
	if base.Ui64(v1157) < base.Ui64(v849) {
		goto L318
	} else {
		goto L319
	}
L318:
	;
	v1163 = v1144 + (v1151 ^ int32(-1))
	goto L320
L319:
	;
	v1163 = v1151
	goto L320
L320:
	;
	if v1163 != 0 {
		v1144 = v1163
		v1146 = v1159
		goto L313
	} else {
		goto L321
	}
L321:
	;
	goto L314
L322:
	;
	v1180 = int32(1)
	goto L305
L323:
	;
	goto L324
L324:
	;
	v1166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1159)), 0, 8)))
	v1171 = base.B2i32(base.Ui64(v849) < base.Ui64(v1166))
	goto L306
L325:
	;
	v1181 = v849
	goto L327
L326:
	;
	v1181 = int64(-1)
	goto L327
L327:
	;
	v1183 = base.B2i32(v1124 == int32(0))
	v1184 = int32(1)
	if v1180&v1183 != v1184 {
		v1202 = v939
		v1203 = v1181
		v1204 = v1183 & (v1180 ^ v1184)
		goto L197
	} else {
		goto L328
	}
L328:
	;
	v1190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 4)))
	v1191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1190)), 36, 4)))
	v1197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739+v1191&int32(1)-int32(6))), 0, 1))))
	if v1197&int32(32) != 0 {
		goto L159
	} else {
		goto L329
	}
L329:
	;
	goto L192
L330:
	;
	v1209 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639744), int32(0), 8)))))
	if base.Ui64(v1209) <= base.Ui64(v849) {
		v2107 = v849
		goto L193
	} else {
		goto L333
	}
L331:
	;
	goto L332
L332:
	;
	if v1202 == int32(0) {
		goto L334
	} else {
		goto L335
	}
L333:
	;
	goto L332
L334:
	;
	v1214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 32, 4)))
	v1222 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v739, v466, int32(0), int32(base.Ui32(v1214)>>(uint(int32(20))%32))&int32(1023), int32(-1), v456+int32(1052))
	mBase = m.M
	v1223 = m.ExcPending
	if v1223 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L337
	}
L335:
	;
	v1224 = v1202
	goto L336
L336:
	;
	F__ZL27row_sel_reset_old_vers_heapP14row_prebuilt_t(m, v453)
	mBase = m.M
	v1226 = m.ExcPending
	if v1226 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L338
	}
L337:
	;
	v1224 = v1222
	goto L336
L338:
	;
	v1230 = v739
	v1237 = v1224
	v1238 = int32(0)
	v1242 = v849
	v1247 = v1203
	v1252 = v1204
	goto L340
L339:
	;
	v1881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 8, 4)))
	if v1881 != 0 {
		goto L499
	} else {
		goto L500
	}
L340:
	;
	v1260 = F__ZL20mem_heap_create_funcmm(m, int32(1024))
	mBase = m.M
	v1261 = m.ExcPending
	if v1261 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L342
	}
L341:
	;
	v1880 = base.B2i32(v1582 == int32(0)) & base.B2i32(v1247 == int64(-1))
	goto L339
L342:
	;
	v1264 = int32(0)
	v1267 = F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t(m, v1230, v466, v1237, v1260, v456+int32(88), v468, v1264, v1264, v1264)
	mBase = m.M
	v1268 = m.ExcPending
	if v1268 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L343
	}
L343:
	;
	if v1238 == int32(0) {
		goto L344
	} else {
		goto L345
	}
L344:
	;
	if v1267 != 0 {
		v2017 = v1267
		goto L194
	} else {
		goto L351
	}
L345:
	;
	v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1238)), 8, 4)))
	if v1271 == int32(0) {
		goto L344
	} else {
		goto L346
	}
L346:
	;
	v1276 = v1271
	goto L347
L347:
	;
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1238, v1276)
	mBase = m.M
	v1307 = m.ExcPending
	if v1307 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L349
	}
L348:
	;
	goto L344
L349:
	;
	if v1305 != 0 {
		v1276 = v1305
		goto L347
	} else {
		goto L350
	}
L350:
	;
	goto L348
L351:
	;
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 88, 4)))
	if v1339 == int32(0) {
		goto L352
	} else {
		goto L353
	}
L352:
	;
	v1342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 8, 4)))
	if v1342 != 0 {
		goto L355
	} else {
		goto L356
	}
L353:
	;
	goto L354
L354:
	;
	v1414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 32, 4)))
	v1422 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v1339, v466, v1237, int32(base.Ui32(v1414)>>(uint(int32(20))%32))&int32(1023), int32(-1), v456+int32(1052))
	mBase = m.M
	v1423 = m.ExcPending
	if v1423 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L364
	}
L355:
	;
	v1345 = v1342
	goto L358
L356:
	;
	goto L357
L357:
	;
	if v1252|base.B2i32(v470 != v456+int32(248)) == int32(0) {
		goto L162
	} else {
		goto L362
	}
L358:
	;
	v1374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1260, v1345)
	mBase = m.M
	v1376 = m.ExcPending
	if v1376 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L360
	}
L359:
	;
	goto L357
L360:
	;
	if v1374 != 0 {
		v1345 = v1374
		goto L358
	} else {
		goto L361
	}
L361:
	;
	goto L359
L362:
	;
	goto L159
L363:
	;
	v1522 = int32(1)
	v1523 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 72, 8)))
	if v1474 == v1523 {
		v1563 = v1522
		goto L381
	} else {
		goto L382
	}
L364:
	;
	v1425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 24, 4)))
	v1429 = int32(base.Ui32(v1425)>>(uint(int32(14))%32)) & int32(4095)
	if v1429 != 0 {
		v1447 = v1429
		goto L366
	} else {
		goto L367
	}
L365:
	;
	v1475 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 8)))
	if base.Ui64(v1474) < base.Ui64(v1475) {
		goto L363
	} else {
		goto L371
	}
L366:
	;
	v1448 = v1339 + v1447
	v1449 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448)), 0, 2))))
	v1450 = int32(8)
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448+int32(2))), 0, 4)))
	v1474 = base.I64_extend_i32_u(v1449<<(uint(v1450)%32)|int32(base.Ui32(v1449)>>(uint(v1450)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v1462^base.I32_rotr(v1462, int32(16)))&int32(-16711936))>>(uint(v1450)%32))^base.I32_rotr(v1462, v1450))
	goto L365
L367:
	;
	v1432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466+int32(28))), 0, 4)))
	v1436 = int32(base.Ui32(v1432)>>(uint(int32(10))%32)) & int32(1023)
	if v1436 == int32(0) {
		goto L368
	} else {
		goto L369
	}
L368:
	;
	v1447 = int32(0)
	goto L366
L369:
	;
	goto L370
L370:
	;
	v1443 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422+v1436<<(uint(int32(1))%32))), 4, 2))))
	v1447 = v1443 & int32(16383)
	goto L366
L371:
	;
	v1479 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639744), int32(0), 8)))))
	if base.Ui64(v1474) < base.Ui64(v1479) {
		goto L363
	} else {
		goto L372
	}
L372:
	;
	v1481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 8, 4)))
	if v1481 == int32(0) {
		goto L373
	} else {
		goto L374
	}
L373:
	;
	v2107 = v1474
	goto L193
L374:
	;
	goto L375
L375:
	;
	v1486 = v1481
	goto L376
L376:
	;
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1260, v1486)
	mBase = m.M
	v1517 = m.ExcPending
	if v1517 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L378
	}
L377:
	;
	v2107 = v1474
	goto L193
L378:
	;
	if v1515 != 0 {
		v1486 = v1515
		goto L376
	} else {
		goto L379
	}
L379:
	;
	goto L377
L380:
	;
	v1573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 4)))
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1573)), 36, 4)))
	v1580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1339+v1574&int32(1)-int32(6))), 0, 1))))
	v1582 = v1580 & int32(32)
	if v470 != v471 {
		goto L405
	} else {
		goto L406
	}
L381:
	;
	v1572 = v1563
	goto L380
L382:
	;
	v1525 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 8)))
	if base.Ui64(v1525) <= base.Ui64(v1474) {
		goto L383
	} else {
		goto L384
	}
L383:
	;
	v1572 = int32(0)
	goto L380
L384:
	;
	goto L385
L385:
	;
	v1528 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 8, 8)))
	if base.Ui64(v1474) < base.Ui64(v1528) {
		v1563 = v1522
		goto L381
	} else {
		goto L386
	}
L386:
	;
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 16, 4)))
	v1531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 20, 4)))
	if v1530 == v1531 {
		v1563 = v1522
		goto L381
	} else {
		goto L387
	}
L387:
	;
	v1536 = (v1531 - v1530) >> (uint(int32(3)) % 32)
	v1538 = v1530
	goto L388
L388:
	;
	v1543 = int32(base.Ui32(v1536) >> (uint(int32(1)) % 32))
	v1546 = v1538 + v1543<<(uint(int32(3))%32)
	v1549 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1546)), 0, 8)))
	v1550 = base.B2i32(base.Ui64(v1549) < base.Ui64(v1474))
	if base.Ui64(v1549) < base.Ui64(v1474) {
		goto L390
	} else {
		goto L391
	}
L389:
	;
	if v1551 == v1531 {
		goto L397
	} else {
		goto L398
	}
L390:
	;
	v1551 = v1546 + int32(8)
	goto L392
L391:
	;
	v1551 = v1538
	goto L392
L392:
	;
	if base.Ui64(v1549) < base.Ui64(v1474) {
		goto L393
	} else {
		goto L394
	}
L393:
	;
	v1555 = v1536 + (v1543 ^ int32(-1))
	goto L395
L394:
	;
	v1555 = v1543
	goto L395
L395:
	;
	if v1555 != 0 {
		v1536 = v1555
		v1538 = v1551
		goto L388
	} else {
		goto L396
	}
L396:
	;
	goto L389
L397:
	;
	v1572 = int32(1)
	goto L380
L398:
	;
	goto L399
L399:
	;
	v1558 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1551)), 0, 8)))
	v1563 = base.B2i32(base.Ui64(v1474) < base.Ui64(v1558))
	goto L381
L400:
	;
	if v1572 == int32(0) {
		v1230 = v1339
		v1237 = v1422
		v1238 = v1260
		v1242 = v1474
		v1252 = int32(1)
		goto L340
	} else {
		goto L498
	}
L401:
	;
	if v1247 == int64(-1) {
		goto L492
	} else {
		goto L493
	}
L402:
	;
	if v1853 == int32(0) {
		goto L400
	} else {
		goto L490
	}
L403:
	;
	F__ZN11purge_sys_t10view_guardD2Ev(m, v1602)
	mBase = m.M
	v1852 = m.ExcPending
	if v1852 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L489
	}
L404:
	;
	F__ZN11purge_sys_t10view_guardD2Ev(m, v1602)
	mBase = m.M
	v1847 = m.ExcPending
	if v1847 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L488
	}
L405:
	;
	v1584 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 5, 1))))
	if v1584&int32(64) == int32(0) {
		goto L408
	} else {
		goto L409
	}
L406:
	;
	goto L407
L407:
	;
	if v1572 == int32(0) {
		v1230 = v1339
		v1237 = v1422
		v1238 = v1260
		v1242 = v1474
		goto L340
	} else {
		goto L472
	}
L408:
	;
	if v1474 == int64(0) {
		goto L411
	} else {
		goto L412
	}
L409:
	;
	goto L410
L410:
	;
	goto L417
L411:
	;
	v1595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4)))
	v1596 = F__ZL21row_check_index_matchP14row_prebuilt_tPKhPK12dict_index_tPKtS2_S5_S7_(m, v453, v1339, v466, v1422, v536, v464, v1595)
	mBase = m.M
	v1597 = m.ExcPending
	if v1597 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L416
	}
L412:
	;
	if v1582 == int32(0) {
		goto L411
	} else {
		goto L413
	}
L413:
	;
	v1593 = F__ZNK11purge_sys_t12is_purgeableEy(m, v1474)
	mBase = m.M
	v1594 = m.ExcPending
	if v1594 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L414
	}
L414:
	;
	if v1593 != 0 {
		goto L401
	} else {
		goto L415
	}
L415:
	;
	goto L411
L416:
	;
	v1853 = v1596
	goto L402
L417:
	;
	v1602 = F__ZN11purge_sys_t10view_guardC2ENS0_5guardE(m, v456+int32(232))
	mBase = m.M
	v1603 = m.ExcPending
	if v1603 != 0 {
		v1731 = v1238
		goto L419
	} else {
		goto L420
	}
L419:
	;
	v1733 = int32(m.ExcTag)
	v1734 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v456
	F__ZN11purge_sys_t10view_guardD2Ev(m, v1731)
	mBase = m.M
	v1738 = m.ExcPending
	if v1738 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L471
	}
L420:
	;
	v1604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602)), 0, 4)))
	if v1604 == int32(-1) {
		goto L421
	} else {
		goto L422
	}
L421:
	;
	v1607 = int32(27587168)
	goto L423
L422:
	;
	v1607 = int32(27587040)
	goto L423
L423:
	;
	v1612 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1607)), 0, 8)))
	if base.Ui64(v1612) <= base.Ui64(v1242) {
		goto L425
	} else {
		goto L426
	}
L424:
	;
	if v1660 != 0 {
		goto L404
	} else {
		goto L443
	}
L425:
	;
	v1660 = int32(0)
	goto L424
L426:
	;
	goto L427
L427:
	;
	v1615 = int32(1)
	v1616 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1607)), 8, 8)))
	if base.Ui64(v1242) < base.Ui64(v1616) {
		v1651 = v1615
		goto L428
	} else {
		goto L429
	}
L428:
	;
	v1660 = v1651
	goto L424
L429:
	;
	v1618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1607)), 16, 4)))
	v1619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1607)), 20, 4)))
	if v1618 == v1619 {
		v1651 = v1615
		goto L428
	} else {
		goto L430
	}
L430:
	;
	v1624 = (v1619 - v1618) >> (uint(int32(3)) % 32)
	v1626 = v1618
	goto L431
L431:
	;
	v1631 = int32(base.Ui32(v1624) >> (uint(int32(1)) % 32))
	v1634 = v1626 + v1631<<(uint(int32(3))%32)
	v1637 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1634)), 0, 8)))
	v1638 = base.B2i32(base.Ui64(v1637) < base.Ui64(v1242))
	if base.Ui64(v1637) < base.Ui64(v1242) {
		goto L433
	} else {
		goto L434
	}
L432:
	;
	if v1639 == v1619 {
		goto L440
	} else {
		goto L441
	}
L433:
	;
	v1639 = v1634 + int32(8)
	goto L435
L434:
	;
	v1639 = v1626
	goto L435
L435:
	;
	if base.Ui64(v1637) < base.Ui64(v1242) {
		goto L436
	} else {
		goto L437
	}
L436:
	;
	v1643 = v1624 + (v1631 ^ int32(-1))
	goto L438
L437:
	;
	v1643 = v1631
	goto L438
L438:
	;
	if v1643 != 0 {
		v1624 = v1643
		v1626 = v1639
		goto L431
	} else {
		goto L439
	}
L439:
	;
	goto L432
L440:
	;
	v1660 = int32(1)
	goto L424
L441:
	;
	goto L442
L442:
	;
	v1646 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1639)), 0, 8)))
	v1651 = base.B2i32(base.Ui64(v1242) < base.Ui64(v1646))
	goto L428
L443:
	;
	if v1474 == int64(0) {
		goto L444
	} else {
		goto L445
	}
L444:
	;
	v1727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4)))
	v1728 = F__ZL21row_check_index_matchP14row_prebuilt_tPKhPK12dict_index_tPKtS2_S5_S7_(m, v453, v1339, v466, v1422, v536, v464, v1727)
	mBase = m.M
	v1729 = m.ExcPending
	if v1729 != 0 {
		v1731 = v1602
		goto L419
	} else {
		goto L470
	}
L445:
	;
	if v1582 == int32(0) {
		goto L444
	} else {
		goto L446
	}
L446:
	;
	v1667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1602)), 0, 4)))
	if v1667 == int32(-1) {
		goto L447
	} else {
		goto L448
	}
L447:
	;
	v1670 = int32(27587168)
	goto L449
L448:
	;
	v1670 = int32(27587040)
	goto L449
L449:
	;
	v1675 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670)), 0, 8)))
	if base.Ui64(v1675) <= base.Ui64(v1474) {
		goto L451
	} else {
		goto L452
	}
L450:
	;
	if v1723 != 0 {
		v1849 = int32(9)
		goto L403
	} else {
		goto L469
	}
L451:
	;
	v1723 = int32(0)
	goto L450
L452:
	;
	goto L453
L453:
	;
	v1678 = int32(1)
	v1679 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670)), 8, 8)))
	if base.Ui64(v1474) < base.Ui64(v1679) {
		v1714 = v1678
		goto L454
	} else {
		goto L455
	}
L454:
	;
	v1723 = v1714
	goto L450
L455:
	;
	v1681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670)), 16, 4)))
	v1682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670)), 20, 4)))
	if v1681 == v1682 {
		v1714 = v1678
		goto L454
	} else {
		goto L456
	}
L456:
	;
	v1687 = (v1682 - v1681) >> (uint(int32(3)) % 32)
	v1689 = v1681
	goto L457
L457:
	;
	v1694 = int32(base.Ui32(v1687) >> (uint(int32(1)) % 32))
	v1697 = v1689 + v1694<<(uint(int32(3))%32)
	v1700 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1697)), 0, 8)))
	v1701 = base.B2i32(base.Ui64(v1700) < base.Ui64(v1474))
	if base.Ui64(v1700) < base.Ui64(v1474) {
		goto L459
	} else {
		goto L460
	}
L458:
	;
	if v1702 == v1682 {
		goto L466
	} else {
		goto L467
	}
L459:
	;
	v1702 = v1697 + int32(8)
	goto L461
L460:
	;
	v1702 = v1689
	goto L461
L461:
	;
	if base.Ui64(v1700) < base.Ui64(v1474) {
		goto L462
	} else {
		goto L463
	}
L462:
	;
	v1706 = v1687 + (v1694 ^ int32(-1))
	goto L464
L463:
	;
	v1706 = v1694
	goto L464
L464:
	;
	if v1706 != 0 {
		v1687 = v1706
		v1689 = v1702
		goto L457
	} else {
		goto L465
	}
L465:
	;
	goto L458
L466:
	;
	v1723 = int32(1)
	goto L450
L467:
	;
	goto L468
L468:
	;
	v1709 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1702)), 0, 8)))
	v1714 = base.B2i32(base.Ui64(v1474) < base.Ui64(v1709))
	goto L454
L469:
	;
	goto L444
L470:
	;
	v1849 = v1728
	goto L403
L471:
	;
	{
		m.ExcTag = uint32(v1733)
		m.ExcVals[0] = uint64(v1734)
		m.ExcPending = 1
	}
	v3491 = v456
	v3503 = v468
	goto L59
L472:
	;
	if v1582 == int32(0) {
		goto L473
	} else {
		goto L474
	}
L473:
	;
	v1744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1052, 4)))
	v1745 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 4, 2))))
	v1749 = v1422 + int32(4)
	v1750 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 2, 2))))
	v1754 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1749+v1750<<(uint(int32(1))%32))), 0, 2))))
	v1758 = F__ZL14mem_heap_allocP16mem_block_info_tm(m, v1744, v1745&int32(8191)+v1754&int32(16383))
	mBase = m.M
	v1759 = m.ExcPending
	if v1759 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L476
	}
L474:
	;
	v1774 = v1339
	goto L475
L475:
	;
	v1778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 8, 4)))
	if v1778 != 0 {
		goto L480
	} else {
		goto L481
	}
L476:
	;
	v1760 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 2, 2))))
	v1764 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1749+v1760<<(uint(int32(1))%32))), 0, 2))))
	v1767 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 4, 2))))
	v1769 = v1767 & int32(8191)
	v1770 = v1764&int32(16383) + v1769
	if v1770 != 0 {
		goto L477
	} else {
		goto L478
	}
L477:
	;
	base.MemoryCopy(m, v1758, v1339-v1769, v1770)
	goto L479
L478:
	;
	goto L479
L479:
	;
	v1774 = v1758 + v1769
	goto L475
L480:
	;
	v1783 = v1778
	goto L483
L481:
	;
	goto L482
L482:
	;
	if v1582 == int32(0) {
		v1949 = v1774
		v1956 = v1422
		goto L196
	} else {
		goto L487
	}
L483:
	;
	v1810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1783)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1260, v1783)
	mBase = m.M
	v1812 = m.ExcPending
	if v1812 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L485
	}
L484:
	;
	goto L482
L485:
	;
	if v1810 != 0 {
		v1783 = v1810
		goto L483
	} else {
		goto L486
	}
L486:
	;
	goto L484
L487:
	;
	goto L159
L488:
	;
	v1880 = int32(0)
	goto L339
L489:
	;
	v1853 = v1849
	goto L402
L490:
	;
	if v1853 != int32(9) {
		v2017 = v1853
		goto L194
	} else {
		goto L491
	}
L491:
	;
	goto L401
L492:
	;
	v1865 = v1474
	goto L494
L493:
	;
	v1865 = v1247
	goto L494
L494:
	;
	if v1572 != 0 {
		goto L495
	} else {
		goto L496
	}
L495:
	;
	v1866 = v1865
	goto L497
L496:
	;
	v1866 = v1247
	goto L497
L497:
	;
	v1230 = v1339
	v1237 = v1422
	v1238 = v1260
	v1242 = v1474
	v1247 = v1866
	goto L340
L498:
	;
	goto L341
L499:
	;
	v1884 = v1881
	goto L502
L500:
	;
	goto L501
L501:
	;
	if v1880 != 0 {
		goto L192
	} else {
		goto L506
	}
L502:
	;
	v1913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1884)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1260, v1884)
	mBase = m.M
	v1915 = m.ExcPending
	if v1915 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L504
	}
L503:
	;
	goto L501
L504:
	;
	if v1913 != 0 {
		v1884 = v1913
		goto L502
	} else {
		goto L505
	}
L505:
	;
	goto L503
L506:
	;
	goto L159
L507:
	;
	switch v1979 {
	case 0:
		goto L195
	default:
		v3569 = v456
		v3571 = v1979
		v3581 = v468
		v3594 = v481
		goto L53
	case 9:
		goto L159
	}
L508:
	;
	v2930 = v536
	goto L137
L509:
	;
	v2026 = v2023
	goto L512
L510:
	;
	goto L511
L511:
	;
	if v2017 != int32(18) {
		v3569 = v456
		v3571 = v2017
		v3581 = v468
		v3594 = v481
		goto L53
	} else {
		goto L516
	}
L512:
	;
	v2055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2026)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1260, v2026)
	mBase = m.M
	v2057 = m.ExcPending
	if v2057 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L514
	}
L513:
	;
	goto L511
L514:
	;
	if v2055 != 0 {
		v2026 = v2055
		goto L512
	} else {
		goto L515
	}
L515:
	;
	goto L513
L516:
	;
	if v1252 == int32(0) {
		goto L161
	} else {
		goto L517
	}
L517:
	;
	goto L159
L518:
	;
	v2125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1464, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 32, 8))) = v2107
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v2125, int32(1), int32(1034), int32(8571062), v456+int32(32))
	mBase = m.M
	v2133 = m.ExcPending
	if v2133 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L519
	}
L519:
	;
	goto L161
L520:
	;
	v2930 = v536
	goto L137
L521:
	;
	if v2253 == int32(0) {
		goto L159
	} else {
		goto L541
	}
L522:
	;
	v2253 = v2244
	goto L521
L523:
	;
	v2206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 8)))
	if base.Ui64(v2206) <= base.Ui64(v703) {
		goto L524
	} else {
		goto L525
	}
L524:
	;
	v2253 = int32(0)
	goto L521
L525:
	;
	goto L526
L526:
	;
	v2209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 8, 8)))
	if base.Ui64(v703) < base.Ui64(v2209) {
		v2244 = v2203
		goto L522
	} else {
		goto L527
	}
L527:
	;
	v2211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 16, 4)))
	v2212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 20, 4)))
	if v2211 == v2212 {
		v2244 = v2203
		goto L522
	} else {
		goto L528
	}
L528:
	;
	v2217 = (v2212 - v2211) >> (uint(int32(3)) % 32)
	v2219 = v2211
	goto L529
L529:
	;
	v2224 = int32(base.Ui32(v2217) >> (uint(int32(1)) % 32))
	v2227 = v2219 + v2224<<(uint(int32(3))%32)
	v2230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2227)), 0, 8)))
	v2231 = base.B2i32(base.Ui64(v2230) < base.Ui64(v703))
	if base.Ui64(v2230) < base.Ui64(v703) {
		goto L531
	} else {
		goto L532
	}
L530:
	;
	if v2232 == v2212 {
		goto L538
	} else {
		goto L539
	}
L531:
	;
	v2232 = v2227 + int32(8)
	goto L533
L532:
	;
	v2232 = v2219
	goto L533
L533:
	;
	if base.Ui64(v2230) < base.Ui64(v703) {
		goto L534
	} else {
		goto L535
	}
L534:
	;
	v2236 = v2217 + (v2224 ^ int32(-1))
	goto L536
L535:
	;
	v2236 = v2224
	goto L536
L536:
	;
	if v2236 != 0 {
		v2217 = v2236
		v2219 = v2232
		goto L529
	} else {
		goto L537
	}
L537:
	;
	goto L530
L538:
	;
	v2253 = int32(1)
	goto L521
L539:
	;
	goto L540
L540:
	;
	v2239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2232)), 0, 8)))
	v2244 = base.B2i32(base.Ui64(v703) < base.Ui64(v2239))
	goto L522
L541:
	;
	goto L161
L542:
	;
	v2289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 216, 4)))
	if v2289 != 0 {
		goto L159
	} else {
		goto L543
	}
L543:
	;
	goto L160
L544:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 228, 1))) = uint8(base.B2i32(v595 == int32(0)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4))) = int32(8917378)
	goto L545
L545:
	;
	v2332 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2323, v456+int32(232))
	mBase = m.M
	v2333 = m.ExcPending
	if v2333 != 0 {
		goto L547
	} else {
		goto L548
	}
L546:
	;
	v2410 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 243, 1))))
	if v2410 < int32(0) {
		goto L570
	} else {
		goto L571
	}
L547:
	;
	v2403 = int32(m.ExcTag)
	v2404 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v456
	F__ZN2ib13error_or_warnD2Ev(m, v2323)
	mBase = m.M
	v2408 = m.ExcPending
	if v2408 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L569
	}
L548:
	;
	v2334 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v2332, v478)
	mBase = m.M
	v2335 = m.ExcPending
	if v2335 != 0 {
		goto L547
	} else {
		goto L549
	}
L549:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4))) = int32(8924826)
	v2340 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2334, v456+int32(232))
	mBase = m.M
	v2341 = m.ExcPending
	if v2341 != 0 {
		goto L547
	} else {
		goto L550
	}
L550:
	;
	v2342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 16, 4)))
	v2345 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v2340, v2342+int32(12))
	mBase = m.M
	v2346 = m.ExcPending
	if v2346 != 0 {
		goto L547
	} else {
		goto L551
	}
L551:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4))) = int32(8929880)
	v2351 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2345, v456+int32(232))
	mBase = m.M
	v2352 = m.ExcPending
	if v2352 != 0 {
		goto L547
	} else {
		goto L552
	}
L552:
	;
	v2353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 236, 4))) = v2353
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4))) = v536
	v2358 = F__ZN2ib6loggerlsI17rec_offsets_printEERS0_RKT_(m, v2351, v456+int32(232))
	mBase = m.M
	v2359 = m.ExcPending
	if v2359 != 0 {
		goto L547
	} else {
		goto L553
	}
L553:
	;
	v2360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1464, 4)))
	F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m, v456+int32(232), v480)
	mBase = m.M
	v2364 = m.ExcPending
	if v2364 != 0 {
		goto L547
	} else {
		goto L554
	}
L554:
	;
	v2365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4)))
	v2368 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 243, 1))))
	if v2368 < int32(0) {
		goto L555
	} else {
		goto L556
	}
L555:
	;
	v2371 = v2365
	goto L557
L556:
	;
	v2371 = v456 + int32(232)
	goto L557
L557:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 16, 4))) = v2371
	goto L558
L558:
	;
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v2360, int32(1), int32(1034), int32(8517140), v456+int32(16))
	mBase = m.M
	v2379 = m.ExcPending
	if v2379 != 0 {
		goto L560
	} else {
		goto L561
	}
L559:
	;
	goto L546
L560:
	;
	v2380 = int32(m.ExcTag)
	v2381 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v456
	v2384 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 243, 1))))
	if v2384 < int32(0) {
		goto L562
	} else {
		goto L563
	}
L561:
	;
	goto L559
L562:
	;
	v2387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 240, 4)))
	v2388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4)))
	if v2388 == int32(0) {
		goto L566
	} else {
		goto L567
	}
L563:
	;
	goto L564
L564:
	;
	{
		m.ExcTag = uint32(v2380)
		m.ExcVals[0] = uint64(v2381)
		m.ExcPending = 1
	}
	goto L547
L565:
	;
	goto L564
L566:
	;
	F_dlfree(m, v2388)
	mBase = m.M
	goto L565
L567:
	;
	v2392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2392 == int32(0) {
		goto L566
	} else {
		goto L568
	}
L568:
	;
	v2396 = F_malloc_usable_size(m, v2388)
	mBase = m.M
	v2399 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2396))
	goto L566
L569:
	;
	{
		m.ExcTag = uint32(v2403)
		m.ExcVals[0] = uint64(v2404)
		m.ExcPending = 1
	}
	v3491 = v456
	v3503 = v468
	goto L59
L570:
	;
	v2413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 240, 4)))
	v2414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4)))
	if v2414 == int32(0) {
		goto L574
	} else {
		goto L575
	}
L571:
	;
	goto L572
L572:
	;
	F__ZN2ib13error_or_warnD2Ev(m, v2323)
	mBase = m.M
	v2428 = m.ExcPending
	if v2428 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L577
	}
L573:
	;
	goto L572
L574:
	;
	F_dlfree(m, v2414)
	mBase = m.M
	goto L573
L575:
	;
	v2418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2418 == int32(0) {
		goto L574
	} else {
		goto L576
	}
L576:
	;
	v2422 = F_malloc_usable_size(m, v2414)
	mBase = m.M
	v2425 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2422))
	goto L574
L577:
	;
	v2429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 216, 4)))
	if v2429 != 0 {
		goto L159
	} else {
		goto L578
	}
L578:
	;
	if v595 != 0 {
		goto L579
	} else {
		goto L580
	}
L579:
	;
	v2432 = int32(18)
	goto L581
L580:
	;
	v2432 = int32(37)
	goto L581
L581:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 216, 4))) = v2432
	goto L159
L582:
	;
	v3191 = v536
	goto L127
L583:
	;
	v2470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1360, 4)))
	v2471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1364, 4)))
	if v2470 == v2471 {
		goto L143
	} else {
		goto L584
	}
L584:
	;
	v2478 = v2470
	v2480 = (v2471 - v2470) >> (uint(int32(3)) % 32)
	goto L585
L585:
	;
	v2508 = int32(base.Ui32(v2480) >> (uint(int32(1)) % 32))
	v2511 = v2478 + v2508<<(uint(int32(3))%32)
	v2514 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2511)), 0, 8)))
	v2515 = base.B2i32(base.Ui64(v2514) < base.Ui64(v654))
	if base.Ui64(v2514) < base.Ui64(v654) {
		goto L587
	} else {
		goto L588
	}
L586:
	;
	if v2516 == v2471 {
		goto L143
	} else {
		goto L594
	}
L587:
	;
	v2516 = v2511 + int32(8)
	goto L589
L588:
	;
	v2516 = v2478
	goto L589
L589:
	;
	if base.Ui64(v2514) < base.Ui64(v654) {
		goto L590
	} else {
		goto L591
	}
L590:
	;
	v2520 = v2480 + (v2508 ^ int32(-1))
	goto L592
L591:
	;
	v2520 = v2508
	goto L592
L592:
	;
	if v2520 != 0 {
		v2478 = v2516
		v2480 = v2520
		goto L585
	} else {
		goto L593
	}
L593:
	;
	goto L586
L594:
	;
	v2522 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2516)), 0, 8)))
	if base.Ui64(v654) < base.Ui64(v2522) {
		goto L143
	} else {
		goto L595
	}
L595:
	;
	goto L144
L596:
	;
	v2559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 12, 4)))
	v2564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 184, 4)))
	v2568 = F__Z34row_vers_build_for_consistent_readPKhP5mtr_tP12dict_index_tPPtP8ReadViewPP16mem_block_info_tSA_PPhPP8dtuple_t(m, v536, v468, v464, v456+int32(244), v2559+int32(1344), v456+int32(1052), v2564, v456+int32(88), int32(0))
	mBase = m.M
	v2569 = m.ExcPending
	if v2569 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L597
	}
L597:
	;
	if v2568 != 0 {
		v3569 = v456
		v3571 = v2568
		v3581 = v468
		v3594 = v481
		goto L53
	} else {
		goto L598
	}
L598:
	;
	v2570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4)))
	v2571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 88, 4)))
	if v2571 != 0 {
		goto L600
	} else {
		goto L601
	}
L599:
	;
	v2882 = v2621
	v2883 = v2571
	goto L140
L600:
	;
	v2572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 24, 4)))
	v2576 = int32(base.Ui32(v2572)>>(uint(int32(14))%32)) & int32(4095)
	if v2576 != 0 {
		v2593 = v2576
		goto L603
	} else {
		goto L604
	}
L601:
	;
	goto L602
L602:
	;
	v2640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 32, 4)))
	v2648 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v536, v464, v2570, int32(base.Ui32(v2640)>>(uint(int32(20))%32))&int32(1023), int32(-1), v456+int32(1052))
	mBase = m.M
	v2649 = m.ExcPending
	if v2649 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L611
	}
L603:
	;
	v2595 = v2571 + v2593
	v2596 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2595)), 0, 2))))
	v2597 = int32(8)
	v2609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2595+int32(2))), 0, 4)))
	v2621 = base.I64_extend_i32_u(v2596<<(uint(v2597)%32)|int32(base.Ui32(v2596)>>(uint(v2597)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v2609^base.I32_rotr(v2609, int32(16)))&int32(-16711936))>>(uint(v2597)%32))^base.I32_rotr(v2609, v2597))
	v2622 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 8)))
	if base.Ui64(v2622) <= base.Ui64(v2621) {
		goto L606
	} else {
		goto L607
	}
L604:
	;
	v2577 = int32(0)
	v2580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464+int32(28))), 0, 4)))
	v2584 = int32(base.Ui32(v2580)>>(uint(int32(10))%32)) & int32(1023)
	if v2584 == v2577 {
		v2593 = v2577
		goto L603
	} else {
		goto L605
	}
L605:
	;
	v2590 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2570+v2584<<(uint(int32(1))%32))), 4, 2))))
	v2593 = v2590 & int32(16383)
	goto L603
L606:
	;
	v2626 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18639744), int32(0), 8)))))
	if base.Ui64(v2626) <= base.Ui64(v2621) {
		goto L599
	} else {
		goto L609
	}
L607:
	;
	goto L608
L608:
	;
	v2628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4, 4)))
	v2629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2628)), 36, 4)))
	v2635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2571+v2629&int32(1)-int32(6))), 0, 1))))
	if v2635&int32(32) == int32(0) {
		goto L142
	} else {
		goto L610
	}
L609:
	;
	goto L608
L610:
	;
	v3191 = v2571
	goto L127
L611:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4))) = v2648
	v3191 = v536
	goto L127
L612:
	;
	v2684 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 320, 8)))
	if v654 == v2684 {
		goto L613
	} else {
		goto L614
	}
L613:
	;
	v2775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 216, 4)))
	if v2775 != 0 {
		v3191 = v536
		goto L127
	} else {
		goto L629
	}
L614:
	;
	v2686 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 248, 8)))
	if base.Ui64(v2686) <= base.Ui64(v654) {
		v3191 = v536
		goto L127
	} else {
		goto L615
	}
L615:
	;
	v2688 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 256, 8)))
	if base.Ui64(v654) < base.Ui64(v2688) {
		goto L613
	} else {
		goto L616
	}
L616:
	;
	v2690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 264, 4)))
	v2691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 268, 4)))
	if v2690 == v2691 {
		goto L613
	} else {
		goto L617
	}
L617:
	;
	v2698 = v2690
	v2700 = (v2691 - v2690) >> (uint(int32(3)) % 32)
	goto L618
L618:
	;
	v2728 = int32(base.Ui32(v2700) >> (uint(int32(1)) % 32))
	v2731 = v2698 + v2728<<(uint(int32(3))%32)
	v2734 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2731)), 0, 8)))
	v2735 = base.B2i32(base.Ui64(v2734) < base.Ui64(v654))
	if base.Ui64(v2734) < base.Ui64(v654) {
		goto L620
	} else {
		goto L621
	}
L619:
	;
	if v2736 == v2691 {
		goto L613
	} else {
		goto L627
	}
L620:
	;
	v2736 = v2731 + int32(8)
	goto L622
L621:
	;
	v2736 = v2698
	goto L622
L622:
	;
	if base.Ui64(v2734) < base.Ui64(v654) {
		goto L623
	} else {
		goto L624
	}
L623:
	;
	v2740 = v2700 + (v2728 ^ int32(-1))
	goto L625
L624:
	;
	v2740 = v2728
	goto L625
L625:
	;
	if v2740 != 0 {
		v2698 = v2736
		v2700 = v2740
		goto L618
	} else {
		goto L626
	}
L626:
	;
	goto L619
L627:
	;
	v2742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2736)), 0, 8)))
	if base.Ui64(v2742) <= base.Ui64(v654) {
		v3191 = v536
		goto L127
	} else {
		goto L628
	}
L628:
	;
	goto L613
L629:
	;
	v2778 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v456+int32(88))
	mBase = m.M
	v2779 = m.ExcPending
	if v2779 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L630
	}
L630:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4))) = int32(8924442)
	goto L631
L631:
	;
	v2784 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2778, v456+int32(232))
	mBase = m.M
	v2785 = m.ExcPending
	if v2785 != 0 {
		goto L633
	} else {
		goto L634
	}
L633:
	;
	v2849 = int32(m.ExcTag)
	v2850 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v456
	v2853 = F__ZN2ib4warnD2Ev(m, v2778)
	mBase = m.M
	v2854 = m.ExcPending
	if v2854 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L653
	}
L634:
	;
	v2786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 16, 4)))
	v2789 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v2784, v2786+int32(12))
	mBase = m.M
	v2790 = m.ExcPending
	if v2790 != 0 {
		goto L633
	} else {
		goto L635
	}
L635:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4))) = int32(8929880)
	v2795 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v2789, v456+int32(232))
	mBase = m.M
	v2796 = m.ExcPending
	if v2796 != 0 {
		goto L633
	} else {
		goto L636
	}
L636:
	;
	v2797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 236, 4))) = v2797
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4))) = v536
	v2802 = F__ZN2ib6loggerlsI17rec_offsets_printEERS0_RKT_(m, v2795, v456+int32(232))
	mBase = m.M
	v2803 = m.ExcPending
	if v2803 != 0 {
		goto L633
	} else {
		goto L637
	}
L637:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 216, 4))) = int32(18)
	v2806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1464, 4)))
	F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m, v456+int32(232), v480)
	mBase = m.M
	v2810 = m.ExcPending
	if v2810 != 0 {
		goto L633
	} else {
		goto L638
	}
L638:
	;
	v2811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4)))
	v2814 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 243, 1))))
	if v2814 < int32(0) {
		goto L639
	} else {
		goto L640
	}
L639:
	;
	v2817 = v2811
	goto L641
L640:
	;
	v2817 = v456 + int32(232)
	goto L641
L641:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 48, 4))) = v2817
	goto L642
L642:
	;
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v2806, int32(1), int32(1034), int32(8517140), v456+int32(48))
	mBase = m.M
	v2825 = m.ExcPending
	if v2825 != 0 {
		goto L644
	} else {
		goto L645
	}
L644:
	;
	v2826 = int32(m.ExcTag)
	v2827 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v456
	v2830 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 243, 1))))
	if v2830 < int32(0) {
		goto L646
	} else {
		goto L647
	}
L645:
	;
	goto L141
L646:
	;
	v2833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 240, 4)))
	v2834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4)))
	if v2834 == int32(0) {
		goto L650
	} else {
		goto L651
	}
L647:
	;
	goto L648
L648:
	;
	{
		m.ExcTag = uint32(v2826)
		m.ExcVals[0] = uint64(v2827)
		m.ExcPending = 1
	}
	goto L633
L649:
	;
	goto L648
L650:
	;
	F_dlfree(m, v2834)
	mBase = m.M
	goto L649
L651:
	;
	v2838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2838 == int32(0) {
		goto L650
	} else {
		goto L652
	}
L652:
	;
	v2842 = F_malloc_usable_size(m, v2834)
	mBase = m.M
	v2845 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2842))
	goto L650
L653:
	;
	{
		m.ExcTag = uint32(v2849)
		m.ExcVals[0] = uint64(v2850)
		m.ExcPending = 1
	}
	v3491 = v456
	v3503 = v468
	goto L59
L654:
	;
	v2859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 240, 4)))
	v2860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4)))
	if v2860 == int32(0) {
		goto L658
	} else {
		goto L659
	}
L655:
	;
	goto L656
L656:
	;
	v2873 = F__ZN2ib4warnD2Ev(m, v2778)
	mBase = m.M
	v2874 = m.ExcPending
	if v2874 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L661
	}
L657:
	;
	goto L656
L658:
	;
	F_dlfree(m, v2860)
	mBase = m.M
	goto L657
L659:
	;
	v2864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2864 == int32(0) {
		goto L658
	} else {
		goto L660
	}
L660:
	;
	v2868 = F_malloc_usable_size(m, v2860)
	mBase = m.M
	v2871 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2868))
	goto L658
L661:
	;
	v3191 = v536
	goto L127
L662:
	;
	v2909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 1464, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 64, 8))) = v2882
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v2909, int32(1), int32(1034), int32(8571062), v456-int32(-64))
	mBase = m.M
	v2917 = m.ExcPending
	if v2917 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L665
	}
L663:
	;
	goto L664
L664:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 216, 4))) = int32(37)
	v3191 = v2883
	goto L127
L665:
	;
	goto L664
L666:
	;
	v2930 = v536
	goto L137
L667:
	;
	v2959 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 86, 2))) = uint16(v2959)
	v2961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4)))
	v2964 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+int32(4))), 0, 2))))
	v2967 = F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt(m, v475, v2930, v464, v2961, v2964, v456+int32(86))
	mBase = m.M
	v2968 = m.ExcPending
	if v2968 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L668
	}
L668:
	;
	if v2967 < int32(0) {
		v3191 = v2930
		goto L127
	} else {
		goto L669
	}
L669:
	;
	if v2967 == int32(0) {
		goto L671
	} else {
		goto L672
	}
L670:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 80, 4))) = v3098
	v3127 = v456 + int32(88)
	base.MemoryFill(m, v3127, int32(0), int32(140))
	v3133 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v3127)
	mBase = m.M
	v3134 = m.ExcPending
	if v3134 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L684
	}
L671:
	;
	v2975 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 24, 1))))
	if v2975&int32(128) == int32(0) {
		v3191 = v2930
		goto L127
	} else {
		goto L674
	}
L672:
	;
	v3066 = int32(8921842)
	v3068 = int32(52)
	goto L673
L673:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 216, 4))) = v3068
	v3098 = v3066
	goto L670
L674:
	;
	v2982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464+int32(28))), 0, 4)))
	v2984 = v2982 & int32(1023)
	v2985 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 86, 2))))
	if base.Ui32(v2985) < base.Ui32(v2984) {
		v3191 = v2930
		goto L127
	} else {
		goto L675
	}
L675:
	;
	if v2984 != 0 {
		goto L676
	} else {
		goto L677
	}
L676:
	;
	v2987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 8, 4)))
	v2992 = v2987 + int32(8)
	v2994 = v2984
	goto L679
L677:
	;
	goto L678
L678:
	;
	v3059 = int32(8921801)
	v3061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 216, 4)))
	if v3061 != 0 {
		v3098 = v3059
		goto L670
	} else {
		goto L683
	}
L679:
	;
	v3021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2992)), 0, 4)))
	if v3021 == int32(-1) {
		v3191 = v2930
		goto L127
	} else {
		goto L681
	}
L680:
	;
	goto L678
L681:
	;
	v3027 = v2994 - int32(1)
	if v3027 != 0 {
		v2992 = v2992 + int32(20)
		v2994 = v3027
		goto L679
	} else {
		goto L682
	}
L682:
	;
	goto L680
L683:
	;
	v3066 = v3059
	v3068 = int32(17)
	goto L673
L684:
	;
	goto L685
L685:
	;
	v3137 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v3133, v456+int32(80))
	mBase = m.M
	v3138 = m.ExcPending
	if v3138 != 0 {
		goto L687
	} else {
		goto L688
	}
L686:
	;
	F__ZN2ib5errorD2Ev(m, v3133)
	mBase = m.M
	v3182 = m.ExcPending
	if v3182 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L697
	}
L687:
	;
	v3174 = int32(m.ExcTag)
	v3175 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v456
	F__ZN2ib5errorD2Ev(m, v3133)
	mBase = m.M
	v3179 = m.ExcPending
	if v3179 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L696
	}
L688:
	;
	v3139 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v3137, v478)
	mBase = m.M
	v3140 = m.ExcPending
	if v3140 != 0 {
		goto L687
	} else {
		goto L689
	}
L689:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4))) = int32(8924826)
	v3145 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v3139, v456+int32(232))
	mBase = m.M
	v3146 = m.ExcPending
	if v3146 != 0 {
		goto L687
	} else {
		goto L690
	}
L690:
	;
	v3147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 16, 4)))
	v3150 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v3145, v3147+int32(12))
	mBase = m.M
	v3151 = m.ExcPending
	if v3151 != 0 {
		goto L687
	} else {
		goto L691
	}
L691:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4))) = int32(8929880)
	v3156 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v3150, v456+int32(232))
	mBase = m.M
	v3157 = m.ExcPending
	if v3157 != 0 {
		goto L687
	} else {
		goto L692
	}
L692:
	;
	v3158 = F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_(m, v3156, v475)
	mBase = m.M
	v3159 = m.ExcPending
	if v3159 != 0 {
		goto L687
	} else {
		goto L693
	}
L693:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4))) = int32(8930938)
	v3164 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v3158, v456+int32(232))
	mBase = m.M
	v3165 = m.ExcPending
	if v3165 != 0 {
		goto L687
	} else {
		goto L694
	}
L694:
	;
	v3166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 236, 4))) = v3166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 232, 4))) = v2930
	v3171 = F__ZN2ib6loggerlsI17rec_offsets_printEERS0_RKT_(m, v3164, v456+int32(232))
	mBase = m.M
	v3172 = m.ExcPending
	if v3172 != 0 {
		goto L687
	} else {
		goto L695
	}
L695:
	;
	goto L686
L696:
	;
	{
		m.ExcTag = uint32(v3174)
		m.ExcVals[0] = uint64(v3175)
		m.ExcPending = 1
	}
	v3491 = v456
	v3503 = v468
	goto L59
L697:
	;
	v3191 = v2930
	goto L127
L698:
	;
	v3219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3215)), 0, 2))))
	v3221 = v3219 << (uint(int32(1)) % 32)
	v3222 = F__ZL20mem_heap_create_funcmm(m, v3221)
	mBase = m.M
	v3223 = m.ExcPending
	if v3223 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L701
	}
L699:
	;
	v3229 = int32(0)
	goto L700
L700:
	;
	v3230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1052, 4)))
	v3233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3230+int32(40))), 0, 4)))
	v3234 = v3230 + v3233
	v3235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3230)), 8, 4)))
	if v3235 != 0 {
		goto L704
	} else {
		goto L705
	}
L701:
	;
	v3224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4)))
	v3225 = F__Z12mem_heap_dupP16mem_block_info_tPKvm(m, v3222, v3224, v3221)
	mBase = m.M
	v3226 = m.ExcPending
	if v3226 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L702
	}
L702:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4))) = v3225
	v3229 = v3222
	goto L700
L703:
	;
	if v3316 == v3230 {
		goto L714
	} else {
		goto L715
	}
L704:
	;
	v3238 = v3235
	goto L707
L705:
	;
	goto L706
L706:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v3234
	v3316 = int32(0)
	v3320 = v3234
	goto L703
L707:
	;
	if base.Ui32(v3234) < base.Ui32(v3238) {
		goto L709
	} else {
		goto L710
	}
L708:
	;
	goto L706
L709:
	;
	v3277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3238)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v3230, v3238)
	mBase = m.M
	v3279 = m.ExcPending
	if v3279 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L712
	}
L710:
	;
	v3270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3238+int32(36))), 0, 4)))
	if base.Ui32(v3238+v3270) < base.Ui32(v3234) {
		goto L709
	} else {
		goto L711
	}
L711:
	;
	v3275 = v3234 - v3238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3238+int32(36))), 0, 4))) = v3275
	v3316 = v3238
	v3320 = v3275
	goto L703
L712:
	;
	if v3277 != 0 {
		v3238 = v3277
		goto L707
	} else {
		goto L713
	}
L713:
	;
	goto L708
L714:
	;
	v3352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 244, 4)))
	v3353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1052, 4)))
	v3354 = F__Z22row_rec_to_index_entryPKhPK12dict_index_tPKtP16mem_block_info_t(m, v3191, v464, v3352, v3353)
	mBase = m.M
	v3355 = m.ExcPending
	if v3355 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L718
	}
L715:
	;
	v3348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3316+int32(40))), 0, 4)))
	if v3320 != v3348 {
		goto L714
	} else {
		goto L716
	}
L716:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v3230, v3316)
	mBase = m.M
	v3351 = m.ExcPending
	if v3351 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L717
	}
L717:
	;
	goto L714
L718:
	;
	if v3229 == int32(0) {
		goto L719
	} else {
		goto L720
	}
L719:
	;
	v3426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 64, 4)))
	v3429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3426+int32(4))), 0, 4)))
	v3431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v3429&(v3431-int32(1))&int32(65531) != int32(112) {
		v475 = v3354
		goto L113
	} else {
		goto L726
	}
L720:
	;
	v3358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3229)), 8, 4)))
	if v3358 == int32(0) {
		goto L719
	} else {
		goto L721
	}
L721:
	;
	v3363 = v3358
	goto L722
L722:
	;
	v3392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3363)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v3229, v3363)
	mBase = m.M
	v3394 = m.ExcPending
	if v3394 != 0 {
		v3491 = v456
		v3503 = v468
		goto L59
	} else {
		goto L724
	}
L723:
	;
	goto L719
L724:
	;
	if v3392 != 0 {
		v3363 = v3392
		goto L722
	} else {
		goto L725
	}
L725:
	;
	goto L723
L726:
	;
	v3439 = v453
	v3440 = v454
	v3441 = v3426
	v3442 = v456
	v3443 = v3431
	v3447 = v3429
	v3450 = v464
	v3451 = v465
	v3452 = v466
	v3454 = v468
	v3456 = v470
	v3457 = v471
	v3459 = v473
	v3461 = v3354
	v3464 = v478
	v3466 = v480
	v3467 = v481
	v3468 = v482
	goto L125
L727:
	;
	v3484 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, v3441, v3454, int32(0))
	mBase = m.M
	v3485 = m.ExcPending
	if v3485 != 0 {
		v3491 = v3442
		v3503 = v3454
		goto L59
	} else {
		goto L730
	}
L728:
	;
	if v3447&(v3443-int32(1))&int32(65531) != int32(112) {
		goto L727
	} else {
		goto L729
	}
L729:
	;
	v3569 = v3442
	v3571 = int32(0)
	v3581 = v3454
	v3594 = v3467
	goto L53
L730:
	;
	if v3484 != 0 {
		v3569 = v3442
		v3571 = v3484
		v3581 = v3454
		v3594 = v3467
		goto L53
	} else {
		goto L731
	}
L731:
	;
	v3486 = F__Z18trx_is_interruptedPK5trx_t(m, v3451)
	mBase = m.M
	v3487 = m.ExcPending
	if v3487 != 0 {
		v3491 = v3442
		v3503 = v3454
		goto L59
	} else {
		goto L732
	}
L732:
	;
	goto L58
L733:
	;
	v3525 = v3491 + int32(248)
	v3530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3491+int32(292))), 0, 4)))
	goto L737
L734:
	;
	v3537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3525)), 16, 4)))
	if v3537 != 0 {
		goto L740
	} else {
		goto L741
	}
L736:
	;
	goto L734
L737:
	;
	goto L739
L739:
	;
	goto L736
L740:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3525)), 20, 4))) = v3537
	if v3537 == int32(0) {
		goto L744
	} else {
		goto L745
	}
L741:
	;
	goto L742
L742:
	;
	{
		m.ExcTag = uint32(v3519)
		m.ExcVals[0] = uint64(v3520)
		m.ExcPending = 1
	}
	v3762 = v3491
	v3774 = v3503
	goto L3
L743:
	;
	goto L742
L744:
	;
	F_dlfree(m, v3537)
	mBase = m.M
	goto L743
L745:
	;
	v3542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3542 == int32(0) {
		goto L744
	} else {
		goto L746
	}
L746:
	;
	v3546 = F_malloc_usable_size(m, v3537)
	mBase = m.M
	v3549 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3546))
	goto L744
L747:
	;
	goto L56
L748:
	;
	v3599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3594)), 0, 4)))
	goto L752
L749:
	;
	v3606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3569)), 264, 4)))
	if v3606 == int32(0) {
		v3625 = v3569
		v3627 = v3571
		v3637 = v3581
		goto L19
	} else {
		goto L755
	}
L751:
	;
	goto L749
L752:
	;
	goto L754
L754:
	;
	goto L751
L755:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3569)), 268, 4))) = v3606
	if v3606 == int32(0) {
		goto L757
	} else {
		goto L758
	}
L756:
	;
	v3625 = v3569
	v3627 = v3571
	v3637 = v3581
	goto L19
L757:
	;
	F_dlfree(m, v3606)
	mBase = m.M
	goto L756
L758:
	;
	v3613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v3613 == int32(0) {
		goto L757
	} else {
		goto L759
	}
L759:
	;
	v3617 = F_malloc_usable_size(m, v3606)
	mBase = m.M
	v3620 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v3617))
	goto L757
L760:
	;
	v3655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3625)), 1052, 4)))
	v3656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3655)), 8, 4)))
	if v3656 != 0 {
		goto L761
	} else {
		goto L762
	}
L761:
	;
	v3659 = v3656
	goto L764
L762:
	;
	goto L763
L763:
	;
	F__ZN5mtr_tD2Ev(m, v3637)
	mBase = m.M
	v3723 = m.ExcPending
	if v3723 != 0 {
		v3762 = v3625
		v3774 = v3637
		goto L3
	} else {
		goto L768
	}
L764:
	;
	v3688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3659)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v3655, v3659)
	mBase = m.M
	v3690 = m.ExcPending
	if v3690 != 0 {
		v3762 = v3625
		v3774 = v3637
		goto L3
	} else {
		goto L766
	}
L765:
	;
	goto L763
L766:
	;
	if v3688 != 0 {
		v3659 = v3688
		goto L764
	} else {
		goto L767
	}
L767:
	;
	goto L765
L768:
	;
	v3727 = v3625
	v3729 = v3627
	goto L6
L769:
	;
	return int32(0)
L770:
	;
	{
		m.ExcTag = uint32(v3790)
		m.ExcVals[0] = uint64(v3791)
		m.ExcPending = 1
	}
	goto L769
}
