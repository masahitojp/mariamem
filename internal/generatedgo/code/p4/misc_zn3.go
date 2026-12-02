package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN30Create_func_json_contains_path13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v55 int64
	_ = v55
	var v60 int64
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l3 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if int32(2) < v10 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v24 = F_alloc_root(m, v22, int32(384))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v24 == int32(0) {
					v68 = int32(0)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v70 + int32(1)
					m.G0 = v8 + int32(16)
					return v68
				} else {
					v35 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v24, l1, l3)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = int32(18519836)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(16361128)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 164, 4))) = int32(18519724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 128, 4))) = int32(16713112)
						v47, v47__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v35, int32(168), v47, v47__h)
						v50 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 184, 2))) = uint16(v50)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 192, 4))) = v50
						v55 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = int32(16712212)
						v60 = v55 * int64(21)
						if base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(int64(32))%64))) != 0 {
							v65 = int32(-1)
						} else {
							v65 = base.I32_wrap_i64(v60)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v65
						v68 = v35
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v70 + int32(1)
						m.G0 = v8 + int32(16)
						return v68
					}
				}
			}
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v13
			v15 = int32(0)
			F_my_error(m, int32(1582), v15, v8)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v68 = v15
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v70 + int32(1)
				m.G0 = v8 + int32(16)
				return v68
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v13
		v15 = int32(0)
		F_my_error(m, int32(1582), v15, v8)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v68 = v15
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3696, 4))) = v70 + int32(1)
			m.G0 = v8 + int32(16)
			return v68
		}
	}
}
func F__ZN31Write_rows_compressed_log_eventD0Ev(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	v3 = m.G0
	v4 = F__ZN14Rows_log_eventD2Ev(m, l0)
	v5 = m.ExcPending
	if v5 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		F_my_free(m, v4)
		v7 = m.ExcPending
		if v7 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			v13 = m.ExcPending
			if v13 != 0 {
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
func F__ZN31subselect_uniquesubquery_engine4execEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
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
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int64
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 472, 4))) = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 356, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 252, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 796, 1))))
	if v23 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v152 = F__Z12report_errorP5TABLEi(m, v8, v85)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L1
	} else {
		goto L52
	}
L4:
	;
	return v146
L5:
	;
	v26 = F__ZN13st_join_table12preread_initEv(m, v22)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	if v21 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	if v26 != 0 {
		v146 = v9
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 8))) = v28 + int64(1)
	goto L12
L11:
	;
	goto L12
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 228, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 132, 4)))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 104, 1))))
	if v34 == int32(1) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 1))))
	if v37&int32(64) != 0 {
		v146 = v9
		goto L4
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 584, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if v45 != 0 {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v40 = F__ZN31subselect_uniquesubquery_engine10scan_tableEv(m, l0)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	return v40
L18:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 220, 1))) = uint8(v139)
	v146 = v139
	goto L4
L19:
	;
	v139 = int32(0)
	goto L18
L20:
	;
	v47 = v45
	v48 = v44
	goto L23
L21:
	;
	v76 = v43
	goto L22
L22:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 404, 4)))
	if v80 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L23:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L1
	} else {
		goto L25
	}
L24:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v76 = v72
	goto L22
L25:
	;
	if v54 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v60 = F__ZN9store_key4copyEP3THD(m, v58, v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L1
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v70 = v48 + int32(4)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	if v71 != 0 {
		v47 = v71
		v48 = v70
		goto L23
	} else {
		goto L31
	}
L29:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 560, 1))) = uint8(base.B2i32(v60 != int32(0)))
	if v60 == int32(1) {
		goto L19
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	goto L24
L32:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 572, 4)))
	v85 = F__ZN7handler13ha_index_initEjb(m, v79, v83, int32(0))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L1
	} else {
		goto L35
	}
L33:
	;
	v89 = v79
	v90 = v76
	goto L34
L34:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 576, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 564, 4)))
	if v94 != 0 {
		goto L40
	} else {
		goto L41
	}
L35:
	;
	if v85 != 0 {
		goto L3
	} else {
		goto L36
	}
L36:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v89 = v88
	v90 = v87
	goto L34
L37:
	;
	v120 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 506, 1))) = uint8(v120)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 472, 4)))
	if v123 != 0 {
		v139 = v120
		goto L18
	} else {
		goto L46
	}
L38:
	;
	v115 = F__Z12report_errorP5TABLEi(m, v8, v109)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L1
	} else {
		goto L45
	}
L39:
	;
	if v109 == int32(0) {
		goto L37
	} else {
		goto L44
	}
L40:
	;
	v96 = int32(1)
	v107 = (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v94-v96))%64))^int32(-1))<<(uint(v96)%32) | v96
	goto L42
L41:
	;
	v107 = int32(0)
	goto L42
L42:
	;
	v109 = F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m, v89, v92, v93, v107, int32(0))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L1
	} else {
		goto L43
	}
L43:
	;
	switch v109 - int32(120) {
	case 0, 17:
		goto L37
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L38
	default:
		goto L39
	}
L44:
	;
	goto L38
L45:
	;
	return base.B2i32(v115 != int32(0))
L46:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v124 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 132, 4)))
	v127 = m.T0[v126].(func(*base.Module, int32) int64)(m, v124)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L1
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v131 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 220, 1))) = uint8(v131)
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v133)
	return v133
L50:
	;
	if v127 == int64(0) {
		v139 = v120
		goto L18
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	return int32(1)
}
func F__ZN33Item_interval_DDhhmmssff_typecast7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v29 int64
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int64
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int64
	_ = v105
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v115 int64
	_ = v115
	var v120 int32
	_ = v120
	var v126 int64
	_ = v126
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int64
	_ = v217
	var v222 int64
	_ = v222
	var v223 int64
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v358 int32
	_ = v358
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = m.G1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(0)
	v21 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 8))) = v21
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1880, 8)))
	if v29&int64(17179869184) == v21 {
		v34 = int32(32)
	} else {
		v34 = int32(64)
	}
	v35 = F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj(m, v10, v15, v10+int32(36), int32(1), v18, int32(87649415), v34, v16)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		return int32(0)
	} else {
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4)))
		v41 = base.B2i32(v39 != int32(2))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v41)
		if v41 == int32(0) {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if base.Ui32(v48) <= base.Ui32(int32(29)) {
				v54 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), int32(30))
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int32(0)
				} else {
					if v54 != 0 {
					} else {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
						v60 = v56 + v57*int32(24)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 1))))
						if v62 != 0 {
							v63 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))) = uint8(v63)
							v67 = v61 + int32(1)
						} else {
							v67 = v61
						}
						if base.Ui32(int32(24)) <= base.Ui32(v60) {
							v71 = base.I32_div_u_s(v60, int32(24))
							v72 = base.I64_extend_i32_u(v71)
							v78 = m.G0
							v80 = v78 - int32(80)
							if int64(0) <= v72 {
							} else {
							}
							if v72 != int64(0) {
								v99 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 64, 1))) = uint8(v99)
								v102 = v80 - int32(-64)
								if base.Ui64(int64(2147483648)) <= base.Ui64(v72) {
									v105 = v72
									v108 = v102
									for {
										v113 = v108 - int32(1)
										v115 = base.I64_div_u_s(v105, int64(10))
										v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v105+v115*int64(4294967286)))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v120)
										if base.Ui64(int64(21474836479)) < base.Ui64(v105) {
											v105 = v115
											v108 = v113
											continue
										} else {
											break
										}
										break
									}
									if base.Ui64(v105) < base.Ui64(int64(10)) {
										v157 = v113
									} else {
										v126 = v115
										v129 = v113
										v136 = base.I32_wrap_i64(v126)
										v137 = v129
										for {
											v142 = v137 - int32(1)
											v144 = base.I32_div_u_s(v136, int32(10))
											v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v144*int32(246)+v136)&int32(255))), 9690384, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))) = uint8(v150)
											if base.Ui32(int32(9)) < base.Ui32(v136) {
												v136 = v144
												v137 = v142
												continue
											} else {
												break
											}
											break
										}
										v157 = v142
									}
								} else {
									v126 = v72
									v129 = v102
									v136 = base.I32_wrap_i64(v126)
									v137 = v129
									for {
										v142 = v137 - int32(1)
										v144 = base.I32_div_u_s(v136, int32(10))
										v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v144*int32(246)+v136)&int32(255))), 9690384, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))) = uint8(v150)
										if base.Ui32(int32(9)) < base.Ui32(v136) {
											v136 = v144
											v137 = v142
											continue
										} else {
											break
										}
										break
									}
									v157 = v142
								}
								v165 = v67 - int32(1)
								v166 = v157
								for {
									v170 = int32(1)
									v171 = v165 + v170
									v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))) = uint8(v172)
									if v172 != 0 {
										v165 = v171
										v166 = v166 + v170
										continue
									} else {
										break
									}
									break
								}
								v178 = v171
							} else {
								v93 = int32(48)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))) = uint16(v93)
								v178 = v67 + int32(1)
							}
							v183 = int32(32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))) = uint8(v183)
							v187 = v178 + int32(1)
						} else {
							v187 = v67
						}
						v188 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 2, 1))) = uint8(v188)
						v191 = base.I32_rem_u_s(v60, int32(24))
						v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191<<(uint(int32(1))%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 2))) = uint16(v194)
						if v45 == int32(39) {
							v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
							if v200 != 0 {
								v201 = int32(6)
							} else {
								v201 = int32(0)
							}
							v202 = v201
						} else {
							v202 = v45
						}
						v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))))
						v204 = int32(58)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 5, 1))) = uint8(v204)
						v206 = int32(1)
						v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203<<(uint(v206)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 3, 2))) = uint16(v208)
						v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 1))))
						v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210<<(uint(v206)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 6, 2))) = uint16(v213)
						if v202 != 0 {
							v215 = int32(46)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 1))) = uint8(v215)
							v217 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))))
							v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v202)<<(uint(int32(3))%32))), 18548192, 8)))
							v223 = base.I64_div_s(v217, v222)
							v224 = base.I32_wrap_i64(v223)
							v226 = v187 + int32(9)
							switch v202 - int32(1) {
							case 0:
								v229 = int32(10)
								v230 = base.I32_rem_u_s(v224, v229)
								v232 = v230 | int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))) = uint8(v232)
								v343 = v187 + v229
							case 1:
								v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224&int32(255)<<(uint(int32(1))%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 2))) = uint16(v240)
								v343 = v187 + int32(11)
							case 2:
								v244 = int32(100)
								v245 = base.I32_div_u_s(v224, v244)
								v247 = base.I32_rem_u_s(v245, int32(10))
								v249 = v247 | int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))) = uint8(v249)
								v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v224-v245*v244)<<(uint(int32(1))%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 1, 2))) = uint16(v256)
								v343 = v187 + int32(12)
							case 3:
								v260 = int32(65535)
								v262 = int32(100)
								v263 = base.I32_div_u_s(v224&v260, v262)
								v266 = int32(1)
								v268 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263&int32(255)<<(uint(v266)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 2))) = uint16(v268)
								v277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v224-v263*v262)&v260<<(uint(v266)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 2, 2))) = uint16(v277)
								v343 = v187 + int32(13)
							case 4:
								v281 = int32(10000)
								v282 = base.I32_div_u_s(v224, v281)
								v284 = base.I32_rem_u_s(v282, int32(10))
								v286 = v284 | int32(48)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))) = uint8(v286)
								v289 = base.I32_rem_u_s(v224, v281)
								v290 = int32(100)
								v291 = base.I32_div_u_s(v289, v290)
								v292 = int32(1)
								v294 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291<<(uint(v292)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 1, 2))) = uint16(v294)
								v303 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v289-v291*v290)&int32(65535)<<(uint(v292)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 3, 2))) = uint16(v303)
								v343 = v187 + int32(14)
							case 5:
								v307 = int32(10000)
								v308 = base.I32_div_u_s(v224, v307)
								v311 = int32(1)
								v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308&int32(255)<<(uint(v311)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 2))) = uint16(v313)
								v317 = v224 - v308*v307
								v318 = int32(65535)
								v320 = int32(100)
								v321 = base.I32_div_u_s(v317&v318, v320)
								v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321<<(uint(v311)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 2, 2))) = uint16(v324)
								v333 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v317-v321*v320)&v318<<(uint(v311)%32))), 16017632, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 2))) = uint16(v333)
								v338 = v187 + int32(15)
								v343 = v338
							default:
								v338 = v226
								v343 = v338
							}
							v346 = v343
						} else {
							v346 = v187 + int32(8)
						}
						v347 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))) = uint8(v347)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v346 - v61
					}
					v358 = l1
					m.G0 = v10 + int32(48)
					return v358
				}
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
				v60 = v56 + v57*int32(24)
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 1))))
				if v62 != 0 {
					v63 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))) = uint8(v63)
					v67 = v61 + int32(1)
				} else {
					v67 = v61
				}
				if base.Ui32(int32(24)) <= base.Ui32(v60) {
					v71 = base.I32_div_u_s(v60, int32(24))
					v72 = base.I64_extend_i32_u(v71)
					v78 = m.G0
					v80 = v78 - int32(80)
					if int64(0) <= v72 {
					} else {
					}
					if v72 != int64(0) {
						v99 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 64, 1))) = uint8(v99)
						v102 = v80 - int32(-64)
						if base.Ui64(int64(2147483648)) <= base.Ui64(v72) {
							v105 = v72
							v108 = v102
							for {
								v113 = v108 - int32(1)
								v115 = base.I64_div_u_s(v105, int64(10))
								v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v105+v115*int64(4294967286)))), 9690384, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v120)
								if base.Ui64(int64(21474836479)) < base.Ui64(v105) {
									v105 = v115
									v108 = v113
									continue
								} else {
									break
								}
								break
							}
							if base.Ui64(v105) < base.Ui64(int64(10)) {
								v157 = v113
							} else {
								v126 = v115
								v129 = v113
								v136 = base.I32_wrap_i64(v126)
								v137 = v129
								for {
									v142 = v137 - int32(1)
									v144 = base.I32_div_u_s(v136, int32(10))
									v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v144*int32(246)+v136)&int32(255))), 9690384, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))) = uint8(v150)
									if base.Ui32(int32(9)) < base.Ui32(v136) {
										v136 = v144
										v137 = v142
										continue
									} else {
										break
									}
									break
								}
								v157 = v142
							}
						} else {
							v126 = v72
							v129 = v102
							v136 = base.I32_wrap_i64(v126)
							v137 = v129
							for {
								v142 = v137 - int32(1)
								v144 = base.I32_div_u_s(v136, int32(10))
								v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v144*int32(246)+v136)&int32(255))), 9690384, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))) = uint8(v150)
								if base.Ui32(int32(9)) < base.Ui32(v136) {
									v136 = v144
									v137 = v142
									continue
								} else {
									break
								}
								break
							}
							v157 = v142
						}
						v165 = v67 - int32(1)
						v166 = v157
						for {
							v170 = int32(1)
							v171 = v165 + v170
							v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))) = uint8(v172)
							if v172 != 0 {
								v165 = v171
								v166 = v166 + v170
								continue
							} else {
								break
							}
							break
						}
						v178 = v171
					} else {
						v93 = int32(48)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))) = uint16(v93)
						v178 = v67 + int32(1)
					}
					v183 = int32(32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))) = uint8(v183)
					v187 = v178 + int32(1)
				} else {
					v187 = v67
				}
				v188 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 2, 1))) = uint8(v188)
				v191 = base.I32_rem_u_s(v60, int32(24))
				v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191<<(uint(int32(1))%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 2))) = uint16(v194)
				if v45 == int32(39) {
					v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
					if v200 != 0 {
						v201 = int32(6)
					} else {
						v201 = int32(0)
					}
					v202 = v201
				} else {
					v202 = v45
				}
				v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 1))))
				v204 = int32(58)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 5, 1))) = uint8(v204)
				v206 = int32(1)
				v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203<<(uint(v206)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 3, 2))) = uint16(v208)
				v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 1))))
				v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210<<(uint(v206)%32))), 16017632, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 6, 2))) = uint16(v213)
				if v202 != 0 {
					v215 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 1))) = uint8(v215)
					v217 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))))
					v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v202)<<(uint(int32(3))%32))), 18548192, 8)))
					v223 = base.I64_div_s(v217, v222)
					v224 = base.I32_wrap_i64(v223)
					v226 = v187 + int32(9)
					switch v202 - int32(1) {
					case 0:
						v229 = int32(10)
						v230 = base.I32_rem_u_s(v224, v229)
						v232 = v230 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))) = uint8(v232)
						v343 = v187 + v229
					case 1:
						v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224&int32(255)<<(uint(int32(1))%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 2))) = uint16(v240)
						v343 = v187 + int32(11)
					case 2:
						v244 = int32(100)
						v245 = base.I32_div_u_s(v224, v244)
						v247 = base.I32_rem_u_s(v245, int32(10))
						v249 = v247 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))) = uint8(v249)
						v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v224-v245*v244)<<(uint(int32(1))%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 1, 2))) = uint16(v256)
						v343 = v187 + int32(12)
					case 3:
						v260 = int32(65535)
						v262 = int32(100)
						v263 = base.I32_div_u_s(v224&v260, v262)
						v266 = int32(1)
						v268 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263&int32(255)<<(uint(v266)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 2))) = uint16(v268)
						v277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v224-v263*v262)&v260<<(uint(v266)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 2, 2))) = uint16(v277)
						v343 = v187 + int32(13)
					case 4:
						v281 = int32(10000)
						v282 = base.I32_div_u_s(v224, v281)
						v284 = base.I32_rem_u_s(v282, int32(10))
						v286 = v284 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))) = uint8(v286)
						v289 = base.I32_rem_u_s(v224, v281)
						v290 = int32(100)
						v291 = base.I32_div_u_s(v289, v290)
						v292 = int32(1)
						v294 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291<<(uint(v292)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 1, 2))) = uint16(v294)
						v303 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v289-v291*v290)&int32(65535)<<(uint(v292)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 3, 2))) = uint16(v303)
						v343 = v187 + int32(14)
					case 5:
						v307 = int32(10000)
						v308 = base.I32_div_u_s(v224, v307)
						v311 = int32(1)
						v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308&int32(255)<<(uint(v311)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 2))) = uint16(v313)
						v317 = v224 - v308*v307
						v318 = int32(65535)
						v320 = int32(100)
						v321 = base.I32_div_u_s(v317&v318, v320)
						v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321<<(uint(v311)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 2, 2))) = uint16(v324)
						v333 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v317-v321*v320)&v318<<(uint(v311)%32))), 16017632, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 2))) = uint16(v333)
						v338 = v187 + int32(15)
						v343 = v338
					default:
						v338 = v226
						v343 = v338
					}
					v346 = v343
				} else {
					v346 = v187 + int32(8)
				}
				v347 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))) = uint8(v347)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v346 - v61
				v358 = l1
				m.G0 = v10 + int32(48)
				return v358
			}
		} else {
			v358 = int32(0)
			m.G0 = v10 + int32(48)
			return v358
		}
	}
}
func F__ZN33Sql_cmd_discard_import_tablespace7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int64
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v252 int64
	_ = v252
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int64
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v311 int32
	_ = v311
	var v324 int32
	_ = v324
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 324, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	v16 = v13 + int32(504)
	if v16 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v324
L2:
	;
	goto L6
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = int64(1099511627775)
	goto L5
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	v22 = F__Z18check_if_log_tablePK10TABLE_LISTbPKc(m, v13, int32(1), int32(8743035))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	if v22 != 0 {
		v324 = int32(1)
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v27 = int32(0)
	v28 = base.B2i32(v26 == v27)
	v29 = m.G0
	v31 = v29 - int32(16)
	m.G0 = v31
	v33 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10463, 1))) = uint8(v33)
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547380, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7164, 8))) = base.I64_rotl(v36, int64(32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 624, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4))) = int32(13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 756, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))) = int32(16769332)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v55 = F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m, l1, v48+int32(3528), v13, v27, v27, v31+int32(12))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	m.G0 = v31 + int32(16)
	v324 = base.B2i32(v311 != int32(0))
	goto L1
L11:
	;
	v311 = int32(-1)
	goto L10
L12:
	;
	if v55 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v57 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10463, 1))) = uint8(v57)
	goto L11
L14:
	;
	goto L15
L15:
	;
	v59 = int32(-1)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 664, 4)))
	if v61 == int32(0) {
		v75 = v59
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v235 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10463, 1))) = uint8(v235)
	if v235 <= v226 {
		goto L75
	} else {
		goto L76
	}
L17:
	;
	v226 = v64
	v230 = int32(1)
	goto L16
L18:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 644, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 648, 4)))
	if base.Ui32(v78) <= base.Ui32(v77) {
		goto L24
	} else {
		goto L25
	}
L19:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 36, 4)))
	if int32(8) < v64 {
		v75 = v59
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2128, 4)))
	v72 = F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m, l1+int32(296), v61, int32(9), base.F64_convert_i32_u(v70))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L7
	} else {
		goto L21
	}
L21:
	;
	if v72 != 0 {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v75 = v64
	goto L18
L23:
	;
	v226 = v75
	v230 = v220
	goto L16
L24:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v130 = F__ZN7handler31ha_discard_or_import_tablespaceEc(m, v129, v28)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L7
	} else {
		goto L40
	}
L25:
	;
	v80 = v77
	goto L27
L26:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 644, 4)))
	if base.Ui32(v96) <= base.Ui32(v100) {
		goto L24
	} else {
		goto L34
	}
L27:
	;
	v89 = F__ZN5TABLE12hlindex_openEj(m, v60, v80)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L7
	} else {
		goto L29
	}
L28:
	;
	v98 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10463, 1))) = uint8(v98)
	goto L11
L29:
	;
	if v89 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v94 = v80 + int32(1)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 648, 4)))
	if base.Ui32(v94) < base.Ui32(v96) {
		v80 = v94
		goto L27
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L28
L33:
	;
	goto L26
L34:
	;
	v102 = v100
	goto L35
L35:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 156, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
	v113 = F__ZN7handler31ha_discard_or_import_tablespaceEc(m, v112, v28)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L7
	} else {
		goto L37
	}
L36:
	;
	goto L24
L37:
	;
	if v113 != 0 {
		v220 = v113
		goto L23
	} else {
		goto L38
	}
L38:
	;
	v116 = v102 + int32(1)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 648, 4)))
	if base.Ui32(v116) < base.Ui32(v118) {
		v102 = v116
		goto L35
	} else {
		goto L39
	}
L39:
	;
	goto L36
L40:
	;
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547404, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7164, 8))) = base.I64_rotl(v133, int64(32))
	if v130 != 0 {
		v220 = v130
		goto L23
	} else {
		goto L41
	}
L41:
	;
	if v26 == v27 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 232, 4)))
	F__ZN11TDC_element5flushEP3THDb(m, v138, l1, int32(1))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L7
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m, l1, v13, int32(0))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L7
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	v145 = int32(1)
	v146 = F__Z17trans_commit_stmtP3THD(m, l1)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L7
	} else {
		goto L47
	}
L47:
	;
	v148 = F__Z21trans_commit_implicitP3THD(m, l1)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L7
	} else {
		goto L48
	}
L48:
	;
	if v146 != 0 {
		v220 = v145
		goto L23
	} else {
		goto L49
	}
L49:
	;
	if v148 != 0 {
		v220 = v145
		goto L23
	} else {
		goto L50
	}
L50:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v153 == int32(1) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v220 = int32(0)
	goto L23
L52:
	;
	goto L53
L53:
	;
	if l1 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v170 = int32(0)
	goto L62
L55:
	;
	v163 = F__current_thd(m)
	mBase = m.M
	v164 = v163
	goto L57
L56:
	;
	v164 = l1
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 7168, 4))) = int32(0)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 7164, 4))) = int32(8595979)
	goto L54
L58:
	;
	v200 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l1, int32(1), v151, v150, v170, v170, v199)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L7
	} else {
		goto L70
	}
L59:
	;
	v199 = int32(0)
	goto L58
L62:
	;
	goto L63
L63:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 556, 4)))
	if v182 != int32(5) {
		goto L59
	} else {
		goto L65
	}
L65:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 8, 4)))
	if v185 == int32(0) {
		goto L59
	} else {
		goto L66
	}
L66:
	;
	__sv1, __sv1__h = base.Simd_p_fx133(m, v185, 0x5250000041d, 0x787000004a0)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v193 = int32(0)
	goto L69
L68:
	;
	v193 = v185
	goto L69
L69:
	;
	v199 = v193
	goto L58
L70:
	;
	v202 = int32(0)
	if l1 == v202 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v220 = base.B2i32(int32(0) < v200)
	goto L23
L72:
	;
	v208 = F__current_thd(m)
	mBase = m.M
	v209 = v208
	goto L74
L73:
	;
	v209 = l1
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 7168, 4))) = int32(0)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 7164, 4))) = v202
	goto L71
L75:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 664, 4)))
	F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m, v239, v226)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L7
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	if v230 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L77
L79:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10064, 8))) = int64(0)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v247 != 0 {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	goto L81
L81:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 40, 4)))
	m.T0[v295].(func(*base.Module, int32, int32, int32))(m, v292, v230, int32(0))
	mBase = m.M
	v297 = m.ExcPending
	if v297 != 0 {
		goto L7
	} else {
		goto L98
	}
L82:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 564, 1))))
	if v249 != 0 {
		v311 = int32(0)
		goto L10
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v252 = int64(0)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 556, 4)))
	switch v256 - int32(3) {
	case 0:
		goto L90
	default:
		goto L89
	case 2, 3:
		goto L87
	}
L85:
	;
	goto L84
L86:
	;
	v311 = int32(0)
	goto L10
L87:
	;
	goto L86
L88:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 544, 8))) = v252
	goto L96
L89:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 688, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 552, 4))) = v268
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 536, 8))) = v252
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 564, 1))))
	if v273 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 688, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 60, 4)))
	v261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 536, 8))) = v261 + v252
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 552, 4))) = v260 + v264
	goto L88
L91:
	;
	v274 = int32(3)
	goto L93
L92:
	;
	v274 = int32(1)
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 556, 4))) = v274
	if v273 == int32(0) {
		goto L88
	} else {
		goto L94
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 560, 4))) = int32(3)
	goto L88
L96:
	;
	goto L97
L97:
	;
	v286 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+int32(18))), 0, 1))) = uint8(v286)
	goto L87
L98:
	;
	goto L11
}
func F__ZN34Item_nodeset_func_descendantbyname10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4))) = v12 + v14
	v18 = base.I32_div_s(v14, int32(24))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, v21, l1, l0+int32(128))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v30 + v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	if base.Ui32(v37) < base.Ui32(v38) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v48 = v37
	goto L6
L4:
	;
	goto L5
L5:
	;
	return int32(0)
L6:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v54 = v50 + v51*int32(24)
	v55 = int32(0)
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v56 != int32(1) {
		v134 = v55
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v138 = v136 + int32(1)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	if base.Ui32(v139) <= base.Ui32(v138) {
		goto L32
	} else {
		goto L33
	}
L9:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 4)))
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if v60 != int32(42) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4)))
	if v63 != v64-v65 {
		v134 = v55
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v99 = v97 + int32(12)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v100) <= base.Ui32(v99) {
		goto L24
	} else {
		goto L25
	}
L13:
	;
	v68 = int32(0)
	if v63 == v68 {
		v92 = v68
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v92 != 0 {
		v134 = v55
		goto L8
	} else {
		goto L23
	}
L15:
	;
	goto L14
L16:
	;
	v73 = v59
	v74 = v65
	v75 = v63
	goto L17
L17:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	if v79 == v80 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v92 = v79 - v80
	goto L15
L19:
	;
	v82 = int32(1)
	v87 = v75 - v82
	if v87 != 0 {
		v73 = v73 + v82
		v74 = v74 + v82
		v75 = v87
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L18
L22:
	;
	v92 = v68
	goto L15
L23:
	;
	goto L12
L24:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v102) <= base.Ui32(int32(4095)) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v119 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v99)), 0, 1))) = uint8(v119)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v123 = v121 + v122
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = v51
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v127 + int32(12)
	v134 = int32(1)
	goto L8
L27:
	;
	v108 = v102<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v108
	v110 = v108
	goto L29
L28:
	;
	v110 = v102
	goto L29
L29:
	;
	v113 = F__ZN13Binary_string11realloc_rawEm(m, l2, v99+v110)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	if v113 != 0 {
		v134 = int32(1)
		goto L8
	} else {
		goto L31
	}
L31:
	;
	goto L26
L32:
	;
	v263 = v48 + int32(12)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	if base.Ui32(v263) < base.Ui32(v264) {
		v48 = v263
		goto L6
	} else {
		goto L63
	}
L33:
	;
	v146 = v136*int32(24) + int32(40)
	v149 = v138
	v150 = v134
	goto L34
L34:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v156 = v155 + v146
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156-int32(16))), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if base.Ui32(v159) <= base.Ui32(v160) {
		goto L32
	} else {
		goto L36
	}
L35:
	;
	goto L32
L36:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156-int32(12))), 0, 4)))
	if v164 != 0 {
		v243 = v150
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v249 = v149 + int32(1)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	if base.Ui32(v249) < base.Ui32(v250) {
		v146 = v146 + int32(24)
		v149 = v249
		v150 = v243
		goto L34
	} else {
		goto L62
	}
L38:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 4)))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	if v166 != int32(42) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156-int32(4))), 0, 4)))
	if v169 != v170-v173 {
		v243 = v150
		goto L37
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v209 = v207 + int32(12)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v210) <= base.Ui32(v209) {
		goto L54
	} else {
		goto L55
	}
L42:
	;
	v176 = int32(0)
	if v169 == v176 {
		v200 = v176
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v200 != 0 {
		v243 = v150
		goto L37
	} else {
		goto L52
	}
L44:
	;
	goto L43
L45:
	;
	v181 = v165
	v182 = v173
	v183 = v169
	goto L46
L46:
	;
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	if v187 == v188 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v200 = v187 - v188
	goto L44
L48:
	;
	v190 = int32(1)
	v195 = v183 - v190
	if v195 != 0 {
		v181 = v181 + v190
		v182 = v182 + v190
		v183 = v195
		goto L46
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	goto L47
L51:
	;
	v200 = v176
	goto L44
L52:
	;
	goto L41
L53:
	;
	v243 = v150 + int32(1)
	goto L37
L54:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v212) <= base.Ui32(int32(4095)) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v227 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+v209)), 0, 1))) = uint8(v227)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v231 = v229 + v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 8, 4))) = v227
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = v149
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v236 + int32(12)
	goto L53
L57:
	;
	v218 = v212<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v218
	v220 = v218
	goto L59
L58:
	;
	v220 = v212
	goto L59
L59:
	;
	v222 = F__ZN13Binary_string11realloc_rawEm(m, l2, v209+v220)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L1
	} else {
		goto L60
	}
L60:
	;
	if v222 != 0 {
		goto L53
	} else {
		goto L61
	}
L61:
	;
	goto L56
L62:
	;
	goto L35
L63:
	;
	goto L7
}
func F__ZN36sp_instr_set_composite_field_by_name9exec_coreEP3THDPj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(96)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v9 + int32(30)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v22 == int32(0) {
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
		v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
		v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v61, v62)
		mBase = m.M
		v66 = m.ExcPending
		if v66 != 0 {
			v76 = int32(m.ExcTag)
			v77 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
			if v80 == int32(1) {
				v83 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v83)
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				F_my_free(m, v85)
				mBase = m.M
				v87 = m.ExcPending
				if v87 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v95 = m.ExcPending
					if v95 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v76)
						m.ExcVals[0] = uint64(v77)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v76)
					m.ExcVals[0] = uint64(v77)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			v72 = F__ZN11sp_rcontext30set_variable_composite_by_nameEP3THDjRK25st_mysql_const_lex_stringPP4Item(m, v65, l1, v67, l0+int32(120), l0+int32(108))
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				v76 = int32(m.ExcTag)
				v77 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
				if v80 == int32(1) {
					v83 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v83)
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					F_my_free(m, v85)
					mBase = m.M
					v87 = m.ExcPending
					if v87 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v95 = m.ExcPending
						if v95 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v76)
							m.ExcVals[0] = uint64(v77)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v76)
						m.ExcVals[0] = uint64(v77)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v97 + int32(1)
				v101 = v72
				v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
				if v104 == int32(1) {
					v107 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v107)
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					F_my_free(m, v109)
					mBase = m.M
					v111 = m.ExcPending
					if v111 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v117 = m.ExcPending
						if v117 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v9 + int32(96)
						return v101
					}
				} else {
					m.G0 = v9 + int32(96)
					return v101
				}
			}
		}
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
		v29 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, v25, v26)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			v76 = int32(m.ExcTag)
			v77 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
			if v80 == int32(1) {
				v83 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v83)
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				F_my_free(m, v85)
				mBase = m.M
				v87 = m.ExcPending
				if v87 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v95 = m.ExcPending
					if v95 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v76)
						m.ExcVals[0] = uint64(v77)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v76)
					m.ExcVals[0] = uint64(v77)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v32<<(uint(int32(2))%32))), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 92, 4)))
			v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v36)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				v76 = int32(m.ExcTag)
				v77 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
				if v80 == int32(1) {
					v83 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v83)
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
					F_my_free(m, v85)
					mBase = m.M
					v87 = m.ExcPending
					if v87 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v95 = m.ExcPending
						if v95 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v76)
							m.ExcVals[0] = uint64(v77)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v76)
						m.ExcVals[0] = uint64(v77)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 152, 4)))
				v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v39)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					v76 = int32(m.ExcTag)
					v77 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
					if v80 == int32(1) {
						v83 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v83)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						F_my_free(m, v85)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v76)
								m.ExcVals[0] = uint64(v77)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v76)
							m.ExcVals[0] = uint64(v77)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 764, 4)))
					m.T0[v52].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, v9, v43, l1, l0+int32(100), l0+int32(128), v9+int32(8))
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						v76 = int32(m.ExcTag)
						v77 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
						if v80 == int32(1) {
							v83 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v83)
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							F_my_free(m, v85)
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v95 = m.ExcPending
								if v95 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v76)
									m.ExcVals[0] = uint64(v77)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v76)
								m.ExcVals[0] = uint64(v77)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v55
						if base.I32_wrap_i64(v55) != 0 {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
							v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v61, v62)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								v76 = int32(m.ExcTag)
								v77 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v80 == int32(1) {
									v83 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v83)
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									F_my_free(m, v85)
									mBase = m.M
									v87 = m.ExcPending
									if v87 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v76)
											m.ExcVals[0] = uint64(v77)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v76)
										m.ExcVals[0] = uint64(v77)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
								v72 = F__ZN11sp_rcontext30set_variable_composite_by_nameEP3THDjRK25st_mysql_const_lex_stringPP4Item(m, v65, l1, v67, l0+int32(120), l0+int32(108))
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									v76 = int32(m.ExcTag)
									v77 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
									if v80 == int32(1) {
										v83 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v83)
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										F_my_free(m, v85)
										mBase = m.M
										v87 = m.ExcPending
										if v87 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v76)
												m.ExcVals[0] = uint64(v77)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v76)
											m.ExcVals[0] = uint64(v77)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v97 + int32(1)
									v101 = v72
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
									if v104 == int32(1) {
										v107 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v107)
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										F_my_free(m, v109)
										mBase = m.M
										v111 = m.ExcPending
										if v111 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v117 = m.ExcPending
											if v117 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v9 + int32(96)
											return v101
										}
									} else {
										m.G0 = v9 + int32(96)
										return v101
									}
								}
							}
						} else {
							v101 = int32(1)
							v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
							if v104 == int32(1) {
								v107 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v107)
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								F_my_free(m, v109)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v117 = m.ExcPending
									if v117 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(96)
									return v101
								}
							} else {
								m.G0 = v9 + int32(96)
								return v101
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN38Json_schema_additional_and_unevaluated14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	switch v13 - int32(1) {
	case 0:
		v20 = F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m, l1, l2, l3, l0+int32(32), l6)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v32 = v20
			m.G0 = v10 + int32(16)
			return v32
		}
	default:
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v25
		F_my_error(m, int32(4193), int32(0), v10)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v32 = int32(1)
			m.G0 = v10 + int32(16)
			return v32
		}
	case 4:
		v32 = v12
		m.G0 = v10 + int32(16)
		return v32
	case 5:
		v16 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v16)
		v32 = v12
		m.G0 = v10 + int32(16)
		return v32
	}
}
func F__ZN38Lex_exact_charset_opt_extended_collate30merge_exact_collation_overrideERK19Lex_exact_collation(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v6 = m.G0
	v7 = int32(16)
	v8 = v6 - v7
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v7)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v7)), 0, 4)))
	if v13 != v17 {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v13
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v19
		F_my_error(m, int32(1253), int32(0), v8)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			m.G0 = v8 + int32(16)
			return base.B2i32(v13 != v17)
		}
	} else {
		v28 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v28)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v14
		m.G0 = v8 + int32(16)
		return base.B2i32(v13 != v17)
	}
}
func F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v253 int32
	_ = v253
	v12 = m.G0
	v14 = v12 - int32(272)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v16 == int32(18966748) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(272)
	return v253
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 1))))
	if v20&int32(16) != 0 {
		v89 = v19
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if v16 == int32(18966860) {
		goto L25
	} else {
		goto L26
	}
L5:
	;
	v90 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v90)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
	v253 = int32(0)
	goto L1
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	v26 = F_get_charset_by_csname(m, v23, int32(16), int32(0))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	if v26 != 0 {
		v89 = v26
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
	v32 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(8565006)
	v37 = v14 + int32(48)
	v39 = int32(16)
	v42 = m.G0
	v44 = v42 - v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v14 + v39
	if v31 == v32 {
		v74 = v37
		goto L11
	} else {
		goto L12
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v14 + int32(48)
	F_my_error(m, int32(1273), int32(0), v14)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L7
	} else {
		goto L24
	}
L11:
	;
	v79 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v79)
	goto L10
L12:
	;
	v48 = v14 + int32(112)
	v49 = v37
	v51 = v31
	goto L13
L13:
	;
	if v49 == v48 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v74 = v55
	goto L11
L15:
	;
	v74 = v48
	goto L11
L16:
	;
	goto L17
L17:
	;
	v55 = v49
	v57 = v51
	goto L19
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v69 + int32(4)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v73 != 0 {
		v49 = v55
		v51 = v73
		goto L13
	} else {
		goto L23
	}
L19:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v60)
	if v60 == int32(0) {
		goto L18
	} else {
		goto L21
	}
L20:
	;
	v74 = v48
	goto L11
L21:
	;
	v64 = int32(1)
	v67 = v55 + v64
	if v67 != v48 {
		v55 = v67
		v57 = v57 + v64
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	goto L14
L24:
	;
	v253 = int32(1)
	goto L1
L25:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 1))))
	if v97&int32(32) != 0 {
		v106 = v96
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v180 = int32(0)
	v182 = v14 + int32(48)
	base.MemoryFill(m, v182, v180, int32(152))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))) = uint8(v180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 140, 4))) = int32(663)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 136, 4))) = int32(664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 132, 4))) = int32(665)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 128, 4))) = int32(666)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 148, 4))) = int32(667)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519680, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 144, 4))) = v201
	goto L50
L28:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	if int32(0) < v107 {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
	v103 = F_get_charset_by_csname(m, v100, int32(32), int32(16))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	if v103 != 0 {
		v106 = v103
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v253 = int32(1)
	goto L1
L32:
	;
	if v168 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L33:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v157 | int32(16)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4)))
	v168 = v161
	goto L32
L34:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v117 = v107 - int32(1)
	v119 = int32(0)
	goto L37
L35:
	;
	goto L36
L36:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v153 | int32(16)
	v168 = v106
	goto L32
L37:
	;
	v127 = int32(base.Ui32(v117+v119) >> (uint(int32(1)) % 32))
	v130 = l2 + v127<<(uint(int32(3))%32)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	if v132 == v110 {
		goto L33
	} else {
		goto L39
	}
L38:
	;
	goto L36
L39:
	;
	v136 = base.B2i32(base.Ui32(v132) < base.Ui32(v110))
	if base.Ui32(v132) < base.Ui32(v110) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v137 = v127 + int32(1)
	goto L42
L41:
	;
	v137 = v119
	goto L42
L42:
	;
	if base.Ui32(v132) < base.Ui32(v110) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v140 = v117
	goto L45
L44:
	;
	v140 = v127 - int32(1)
	goto L45
L45:
	;
	if v137 <= v140 {
		v117 = v140
		v119 = v137
		goto L37
	} else {
		goto L46
	}
L46:
	;
	goto L38
L47:
	;
	v253 = int32(1)
	goto L1
L48:
	;
	goto L49
L49:
	;
	v176 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v168
	v253 = int32(0)
	goto L1
L50:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 16, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 24, 4)))
	v208 = v206 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v208
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v204
	v217 = F_my_snprintf(m, v14+int32(208), int32(64), int32(8505723), v14+int32(32))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L7
	} else {
		goto L51
	}
L51:
	;
	v219 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 1))) = uint8(v219)
	v226 = F_my_collation_get_by_name(m, v14+int32(48), v14+int32(208), v219)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L7
	} else {
		goto L52
	}
L52:
	;
	if v226 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 16, 4)))
	v231 = m.G0
	v233 = v231 - int32(16)
	m.G0 = v233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v208
	F_my_error(m, int32(1253), int32(0), v233)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L7
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v245 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v245)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v226
	v253 = v180
	goto L1
L56:
	;
	m.G0 = v233 + int32(16)
	v253 = int32(1)
	goto L1
}
func F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	v5 = int32(0)
	v6 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v5
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))) = uint8(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(34359738368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l0 + int32(18)
	if l3 != 0 {
		v18 = F__ZNK29Type_handler_timestamp_common31Item_val_native_with_conversionEP3THDP4ItemP6Native(m, l0, l1, l2, l0)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			v24 = int32(m.ExcTag)
			v25 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			F__ZN13Binary_stringD2Ev(m, l0)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
			} else {
				{
					m.ExcTag = uint32(v24)
					m.ExcVals[0] = uint64(v25)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			if v18 != 0 {
				v36 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))) = uint8(v36)
			} else {
			}
			return l0
		}
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 152, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32, int32) int32)(m, l2, l1, l0)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			v24 = int32(m.ExcTag)
			v25 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			F__ZN13Binary_stringD2Ev(m, l0)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
			} else {
				{
					m.ExcTag = uint32(v24)
					m.ExcVals[0] = uint64(v25)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			if v22 == int32(0) {
			} else {
				v36 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))) = uint8(v36)
			}
			return l0
		}
	}
}
func F__ZN3LEX11pop_contextEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
	if v4 == int32(18584248) {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v9
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
		v13 = v11 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v13
		if v13 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = l0 + int32(2792)
		} else {
		}
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
		return v20
	}
}
func F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v58 int64
	_ = v58
	var v61 int64
	_ = v61
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v167, v167__h uint64
	_, _ = v167, v167__h
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	if v17 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
		v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v17)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v25 = v20
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4440, 4)))
			v30 = F__ZN7sp_head6createEP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_pathP11st_mem_root(m, v25, l3, l4, v26, l1+int32(2648), v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				if v30 != 0 {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2320, 4))) = v32
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v30 + int32(36)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v37
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(0)
					v41 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 464, 1))) = uint8(v41)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2324, 4))) = l1
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2328, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4))) = v44
					if l2 != 0 {
						if v25 != 0 {
							v47 = v30 + int32(36)
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
							v52 = v48 + v49 + int32(2)
							v53 = F_alloc_root(m, v47, v52)
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								if v53 == int32(0) {
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4)))
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
									v105 = v103 + v104
									v107 = v105 + int32(2)
									v108 = F_alloc_root(m, v30+int32(36), v107)
									mBase = m.M
									v109 = m.ExcPending
									if v109 != 0 {
										return int32(0)
									} else {
										if v108 == int32(0) {
											v170 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v170
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
											v178 = v170
											m.G0 = v15 + int32(48)
											return v178
										} else {
											if v104 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v99
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v103
												v117 = F_my_snprintf(m, v108, v107, int32(8505369), v15)
												mBase = m.M
												v118 = m.ExcPending
												if v118 != 0 {
													return int32(0)
												} else {
													v143 = v117
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v143
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
													v167, v167__h = 0x0, 0x0
													base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
													v178 = v30
													m.G0 = v15 + int32(48)
													return v178
												}
											} else {
												if base.Ui32(v104) < base.Ui32(v105) {
													v120 = v104
												} else {
													v120 = v105
												}
												if v120 != 0 {
													base.MemoryCopy(m, v108, v100, v120)
												} else {
												}
												v122 = v108 + v120
												v123 = int32(46)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v123)
												v127 = v122 + int32(1)
												v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 36, 4)))
												v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v99, v103, v127, v105-v120)
												mBase = m.M
												v133 = m.ExcPending
												if v133 != 0 {
													return int32(0)
												} else {
													v135 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v127)), 0, 1))) = uint8(v135)
													v143 = v132 + v120 + int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v143
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
													v167, v167__h = 0x0, 0x0
													base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
													v178 = v30
													m.G0 = v15 + int32(48)
													return v178
												}
											}
										}
									}
								} else {
									v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 8)))
									v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = int32(46)
									v61 = int64(32)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 8))) = base.I64_rotl(v58, v61)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = base.I64_rotl(v57, v61)
									v70 = F_my_snprintf(m, v53, v52, int32(8505050), v15+int32(16))
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4))) = v53
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4))) = v70
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
										v76 = F_strmake_root(m, v47, v74, v75)
										mBase = m.M
										v77 = m.ExcPending
										if v77 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))) = v76
											if v76 == int32(0) {
											} else {
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4))) = v81
											}
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4)))
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
											v105 = v103 + v104
											v107 = v105 + int32(2)
											v108 = F_alloc_root(m, v30+int32(36), v107)
											mBase = m.M
											v109 = m.ExcPending
											if v109 != 0 {
												return int32(0)
											} else {
												if v108 == int32(0) {
													v170 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v170
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
													v178 = v170
													m.G0 = v15 + int32(48)
													return v178
												} else {
													if v104 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v99
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v103
														v117 = F_my_snprintf(m, v108, v107, int32(8505369), v15)
														mBase = m.M
														v118 = m.ExcPending
														if v118 != 0 {
															return int32(0)
														} else {
															v143 = v117
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v143
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
															v167, v167__h = 0x0, 0x0
															base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
															v178 = v30
															m.G0 = v15 + int32(48)
															return v178
														}
													} else {
														if base.Ui32(v104) < base.Ui32(v105) {
															v120 = v104
														} else {
															v120 = v105
														}
														if v120 != 0 {
															base.MemoryCopy(m, v108, v100, v120)
														} else {
														}
														v122 = v108 + v120
														v123 = int32(46)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v123)
														v127 = v122 + int32(1)
														v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
														v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 36, 4)))
														v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v99, v103, v127, v105-v120)
														mBase = m.M
														v133 = m.ExcPending
														if v133 != 0 {
															return int32(0)
														} else {
															v135 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v127)), 0, 1))) = uint8(v135)
															v143 = v132 + v120 + int32(1)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v143
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
															v167, v167__h = 0x0, 0x0
															base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
															v178 = v30
															m.G0 = v15 + int32(48)
															return v178
														}
													}
												}
											}
										}
									}
								}
							}
						} else {
							v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 392, 1))) = uint8(v83)
							v91 = F__ZN23Database_qualified_name21copy_sp_name_internalEP11st_mem_rootRK12Lex_ident_dbRK25st_mysql_const_lex_string(m, v30+int32(20), v30+int32(36), l2, l2+int32(8))
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								return int32(0)
							} else {
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4)))
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
								v105 = v103 + v104
								v107 = v105 + int32(2)
								v108 = F_alloc_root(m, v30+int32(36), v107)
								mBase = m.M
								v109 = m.ExcPending
								if v109 != 0 {
									return int32(0)
								} else {
									if v108 == int32(0) {
										v170 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v170
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
										v178 = v170
										m.G0 = v15 + int32(48)
										return v178
									} else {
										if v104 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v99
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v103
											v117 = F_my_snprintf(m, v108, v107, int32(8505369), v15)
											mBase = m.M
											v118 = m.ExcPending
											if v118 != 0 {
												return int32(0)
											} else {
												v143 = v117
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v143
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
												v167, v167__h = 0x0, 0x0
												base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
												v178 = v30
												m.G0 = v15 + int32(48)
												return v178
											}
										} else {
											if base.Ui32(v104) < base.Ui32(v105) {
												v120 = v104
											} else {
												v120 = v105
											}
											if v120 != 0 {
												base.MemoryCopy(m, v108, v100, v120)
											} else {
											}
											v122 = v108 + v120
											v123 = int32(46)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v123)
											v127 = v122 + int32(1)
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 36, 4)))
											v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v99, v103, v127, v105-v120)
											mBase = m.M
											v133 = m.ExcPending
											if v133 != 0 {
												return int32(0)
											} else {
												v135 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v127)), 0, 1))) = uint8(v135)
												v143 = v132 + v120 + int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v143
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
												v167, v167__h = 0x0, 0x0
												base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
												v178 = v30
												m.G0 = v15 + int32(48)
												return v178
											}
										}
									}
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
						v167, v167__h = 0x0, 0x0
						base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
						v178 = v30
						m.G0 = v15 + int32(48)
						return v178
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
					v167, v167__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
					v178 = v30
					m.G0 = v15 + int32(48)
					return v178
				}
			}
		}
	} else {
		v25 = int32(0)
		v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4440, 4)))
		v30 = F__ZN7sp_head6createEP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_pathP11st_mem_root(m, v25, l3, l4, v26, l1+int32(2648), v29)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			if v30 != 0 {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2320, 4))) = v32
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v30 + int32(36)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v37
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(0)
				v41 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 464, 1))) = uint8(v41)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2324, 4))) = l1
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2328, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4))) = v44
				if l2 != 0 {
					if v25 != 0 {
						v47 = v30 + int32(36)
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
						v52 = v48 + v49 + int32(2)
						v53 = F_alloc_root(m, v47, v52)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							if v53 == int32(0) {
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4)))
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
								v105 = v103 + v104
								v107 = v105 + int32(2)
								v108 = F_alloc_root(m, v30+int32(36), v107)
								mBase = m.M
								v109 = m.ExcPending
								if v109 != 0 {
									return int32(0)
								} else {
									if v108 == int32(0) {
										v170 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v170
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
										v178 = v170
										m.G0 = v15 + int32(48)
										return v178
									} else {
										if v104 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v99
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v103
											v117 = F_my_snprintf(m, v108, v107, int32(8505369), v15)
											mBase = m.M
											v118 = m.ExcPending
											if v118 != 0 {
												return int32(0)
											} else {
												v143 = v117
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v143
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
												v167, v167__h = 0x0, 0x0
												base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
												v178 = v30
												m.G0 = v15 + int32(48)
												return v178
											}
										} else {
											if base.Ui32(v104) < base.Ui32(v105) {
												v120 = v104
											} else {
												v120 = v105
											}
											if v120 != 0 {
												base.MemoryCopy(m, v108, v100, v120)
											} else {
											}
											v122 = v108 + v120
											v123 = int32(46)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v123)
											v127 = v122 + int32(1)
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 36, 4)))
											v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v99, v103, v127, v105-v120)
											mBase = m.M
											v133 = m.ExcPending
											if v133 != 0 {
												return int32(0)
											} else {
												v135 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v127)), 0, 1))) = uint8(v135)
												v143 = v132 + v120 + int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v143
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
												v167, v167__h = 0x0, 0x0
												base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
												v178 = v30
												m.G0 = v15 + int32(48)
												return v178
											}
										}
									}
								}
							} else {
								v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 8)))
								v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = int32(46)
								v61 = int64(32)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 8))) = base.I64_rotl(v58, v61)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = base.I64_rotl(v57, v61)
								v70 = F_my_snprintf(m, v53, v52, int32(8505050), v15+int32(16))
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4))) = v53
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4))) = v70
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
									v76 = F_strmake_root(m, v47, v74, v75)
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))) = v76
										if v76 == int32(0) {
										} else {
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4))) = v81
										}
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4)))
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
										v105 = v103 + v104
										v107 = v105 + int32(2)
										v108 = F_alloc_root(m, v30+int32(36), v107)
										mBase = m.M
										v109 = m.ExcPending
										if v109 != 0 {
											return int32(0)
										} else {
											if v108 == int32(0) {
												v170 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v170
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
												v178 = v170
												m.G0 = v15 + int32(48)
												return v178
											} else {
												if v104 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v99
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v103
													v117 = F_my_snprintf(m, v108, v107, int32(8505369), v15)
													mBase = m.M
													v118 = m.ExcPending
													if v118 != 0 {
														return int32(0)
													} else {
														v143 = v117
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v143
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
														v167, v167__h = 0x0, 0x0
														base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
														v178 = v30
														m.G0 = v15 + int32(48)
														return v178
													}
												} else {
													if base.Ui32(v104) < base.Ui32(v105) {
														v120 = v104
													} else {
														v120 = v105
													}
													if v120 != 0 {
														base.MemoryCopy(m, v108, v100, v120)
													} else {
													}
													v122 = v108 + v120
													v123 = int32(46)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v123)
													v127 = v122 + int32(1)
													v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
													v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 36, 4)))
													v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v99, v103, v127, v105-v120)
													mBase = m.M
													v133 = m.ExcPending
													if v133 != 0 {
														return int32(0)
													} else {
														v135 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v127)), 0, 1))) = uint8(v135)
														v143 = v132 + v120 + int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v143
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
														v167, v167__h = 0x0, 0x0
														base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
														v178 = v30
														m.G0 = v15 + int32(48)
														return v178
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 392, 1))) = uint8(v83)
						v91 = F__ZN23Database_qualified_name21copy_sp_name_internalEP11st_mem_rootRK12Lex_ident_dbRK25st_mysql_const_lex_string(m, v30+int32(20), v30+int32(36), l2, l2+int32(8))
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							return int32(0)
						} else {
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4)))
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4)))
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
							v105 = v103 + v104
							v107 = v105 + int32(2)
							v108 = F_alloc_root(m, v30+int32(36), v107)
							mBase = m.M
							v109 = m.ExcPending
							if v109 != 0 {
								return int32(0)
							} else {
								if v108 == int32(0) {
									v170 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v170
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
									v178 = v170
									m.G0 = v15 + int32(48)
									return v178
								} else {
									if v104 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v99
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v103
										v117 = F_my_snprintf(m, v108, v107, int32(8505369), v15)
										mBase = m.M
										v118 = m.ExcPending
										if v118 != 0 {
											return int32(0)
										} else {
											v143 = v117
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v143
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
											v167, v167__h = 0x0, 0x0
											base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
											v178 = v30
											m.G0 = v15 + int32(48)
											return v178
										}
									} else {
										if base.Ui32(v104) < base.Ui32(v105) {
											v120 = v104
										} else {
											v120 = v105
										}
										if v120 != 0 {
											base.MemoryCopy(m, v108, v100, v120)
										} else {
										}
										v122 = v108 + v120
										v123 = int32(46)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v123)
										v127 = v122 + int32(1)
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 36, 4)))
										v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v99, v103, v127, v105-v120)
										mBase = m.M
										v133 = m.ExcPending
										if v133 != 0 {
											return int32(0)
										} else {
											v135 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v127)), 0, 1))) = uint8(v135)
											v143 = v132 + v120 + int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 4))) = v143
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 396, 4))) = v108
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
											v167, v167__h = 0x0, 0x0
											base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
											v178 = v30
											m.G0 = v15 + int32(48)
											return v178
										}
									}
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4))) = v30
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
					v167, v167__h = 0x0, 0x0
					base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
					v178 = v30
					m.G0 = v15 + int32(48)
					return v178
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 8))) = int64(0)
				v167, v167__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(4448), v167, v167__h)
				v178 = v30
				m.G0 = v15 + int32(48)
				return v178
			}
		}
	}
}
func F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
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
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v10+int32(8), l0+int32(12), l1, base.B2i32(v17 != v4))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
		if v24 == int32(0) {
			v49 = v4
			m.G0 = v10 + int32(16)
			return v49
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			v28 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, l2)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				if v28 != 0 {
					v49 = v4
					m.G0 = v10 + int32(16)
					return v49
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v32 = F_alloc_root(m, v30, int32(20))
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v32 == int32(0) {
							v49 = v4
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v27
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v24
							v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
							v45 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 1))) = uint8(v45)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 8))) = v44
							v49 = v32
						}
						m.G0 = v10 + int32(16)
						return v49
					}
				}
			}
		}
	}
}
func F__ZN3LEX12push_contextEP23Name_resolution_context(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(8))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v19
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4)))
			if v22 == l0+int32(2792) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v9
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v9
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v28 + int32(1)
		} else {
		}
		return base.B2i32(v9 == int32(0))
	}
}
func F__ZN3LEX13set_stmt_initEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v39 int64
	_ = v39
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v126 int32
	_ = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(31)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
	v5 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 264, 4))) = v5
	v8 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 244, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 252, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 332, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 256, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 248, 4))) = v4 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 340, 4))) = v4 + int32(336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 260, 4))) = v4 + int32(256)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 356, 4)))
	if v25 == v5 {
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
		if v28 == int32(0) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = int32(0)
		}
	}
	v33 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 592, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 508, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 108, 4))) = v33
	v39 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 88, 8))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 168, 4))) = v33
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 580, 8))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 216, 4))) = v33
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 8))) = v39
	v49 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 208, 4))) = v49
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 436, 8))) = v39
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 432, 2))) = uint16(v33)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 396, 8))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 136, 4))) = v33
	v60 = v4 + int32(208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 212, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 404, 4))) = v4 + int32(400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 204, 4))) = v60
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 496, 4))) = v66 & int32(-16259085)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 612, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 196, 8))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 180, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 172, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 176, 4))) = v4 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 556, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 164, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 144, 4))) = v33
	v87, v87__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v4, int32(656), v87, v87__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 676, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 476, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 480, 4))) = v4 + int32(476)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 484, 8))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 152, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 276, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 604, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 544, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 272, 4))) = v4 + int32(268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 268, 4))) = v49
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 629, 1))) = uint8(v33)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 548, 1))) = uint8(v33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 472, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 492, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 640, 8))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4096, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8))) = int64(0)
	v126 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4056, 1))) = uint8(v126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2712, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4))) = l0 + int32(2704)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2704, 4))) = int32(18584248)
	return
}
func F__ZN3LEX16main_select_pushEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2360, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4052, 4)))
	v11 = v9 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4052, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2196, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4052, 4))) = v11
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4)))
	if l1 != 0 {
		v20 = int32(16777216)
	} else {
		v20 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2104, 4))) = v15&int32(-16777217) | v20
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	if base.Ui32(int32(64)) <= base.Ui32(v23) {
		v27 = int32(0)
		F_my_error(m, int32(1473), v27, v27)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			return int32(1)
		}
	} else {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
		v38 = F_alloc_root(m, v36, int32(8))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v38 == int32(0) {
				return int32(1)
			} else {
				v51 = l0 + int32(1608)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = l0 + int32(1652)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v52
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4)))
				if v57 == l0+int32(2792) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2796, 4))) = v38
				} else {
				}
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
				v63 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4))) = v62 + v63
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v51
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2800, 4))) = v68 + v63
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v62<<(uint(int32(2))%32))), 2804, 4))) = v51
				return int32(0)
			}
		}
	}
}
func F__ZN3LEX16stmt_grant_tableEP3THDP15Grant_privilegeRK21Lex_grant_object_name11privilege_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int64
	_ = v50
	var v60 int32
	_ = v60
	v8 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(34)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
	v13 = F__ZN15Grant_privilege15set_object_nameEP3THDRK17Grant_object_nameP13st_select_lex11privilege_t(m, l2, l1, l3, v12, l4)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v60 = int32(1)
			return v60
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v19 = F_alloc_root(m, v17, int32(64))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v19 != 0 {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v28 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v28
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 1))) = uint8(v28)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16818348)
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v35
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v37
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					if v35 != 0 {
						v42 = v39
					} else {
						v42 = v19 + int32(16)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v42
					v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 8))) = v44
					base.Simd_p_fx330(m, l2, v19)
					v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 33, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 49, 8))) = v50
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16768636)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4072, 4))) = v19
				v60 = base.B2i32(v19 == int32(0))
				return v60
			}
		}
	}
}
func F__ZN3LEX17set_cast_type_udtEP16Lex_cast_type_stRK25st_mysql_const_lex_stringRK45Lex_exact_charset_extended_collation_attrs_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	v8 = m.G0
	v10 = v8 - int32(544)
	m.G0 = v10
	v12 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v14 = F__ZN12Type_handler24handler_by_name_or_errorEP3THDRK25st_mysql_const_lex_string(m, v13, l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 == int32(0) {
			v74 = v12
			m.G0 = v10 + int32(544)
			return v74
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			if v20 == int32(0) {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				if v53 != 0 {
					v57 = v53 + int32(180)
				} else {
					v57 = int32(0)
				}
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 2500, 4)))
				v61 = F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st(m, l3, v57, v53+int32(2576), v60)
				mBase = m.M
				v62 = m.ExcPending
				if v62 != 0 {
					return int32(0)
				} else {
					if v61 == int32(0) {
						v74 = v12
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v61
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v14
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
						v74 = int32(0)
					}
					m.G0 = v10 + int32(544)
					return v74
				}
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v14)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					if v25&int32(4) != 0 {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
						if v53 != 0 {
							v57 = v53 + int32(180)
						} else {
							v57 = int32(0)
						}
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 2500, 4)))
						v61 = F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st(m, l3, v57, v53+int32(2576), v60)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							if v61 == int32(0) {
								v74 = v12
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v61
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v14
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
								v74 = int32(0)
							}
							m.G0 = v10 + int32(544)
							return v74
						}
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
						v34 = v10 + int32(20)
						v36 = int32(512)
						base.MemoryFill(m, v34, int32(0), v36)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 540, 4))) = v32
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 536, 4))) = v30
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 532, 4))) = v29
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16058220)
						v44 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v34, v36, v29, v30, v32)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(8729401)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v34
							F_my_error(m, int32(4255), int32(0), v10)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v74 = v12
								m.G0 = v10 + int32(544)
								return v74
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX17stmt_revoke_tableEP3THDP15Grant_privilegeRK21Lex_grant_object_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int64
	_ = v50
	var v60 int32
	_ = v60
	v7 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(44)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
	v13 = F__ZN15Grant_privilege15set_object_nameEP3THDRK17Grant_object_nameP13st_select_lex11privilege_t(m, l2, l1, l3, v11, int64(0))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if v13 != 0 {
			v60 = int32(1)
			return v60
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v19 = F_alloc_root(m, v17, int32(64))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v19 != 0 {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v28 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v28
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 1))) = uint8(v28)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16818348)
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v35
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v37
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					if v35 != 0 {
						v42 = v39
					} else {
						v42 = v19 + int32(16)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v42
					v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 8))) = v44
					base.Simd_p_fx330(m, l2, v19)
					v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 33, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 49, 8))) = v50
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16768636)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4072, 4))) = v19
				v60 = base.B2i32(v19 == int32(0))
				return v60
			}
		}
	}
}
func F__ZN3LEX18set_field_type_udtEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_stRK45Lex_exact_charset_extended_collation_attrs_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int64
	_ = v84
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	v10 = m.G0
	v12 = v10 - int32(544)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v15 = F__ZN12Type_handler24handler_by_name_or_errorEP3THDRK25st_mysql_const_lex_string(m, v14, l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 == int32(0) {
			v101 = int32(1)
			m.G0 = v12 + int32(544)
			return v101
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 5, 1))))
			v23 = int32(3)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
			if v29 != 0 {
				v30 = int32(4)
			} else {
				v30 = int32(0)
			}
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
			if v35 != 0 {
				v36 = int32(8)
			} else {
				v36 = int32(0)
			}
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
			v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v15)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				v44 = (int32(base.Ui32(v22)>>(uint(v23)%32))&v23 | v30 | v36) & (v40 ^ int32(-1))
				if v44 != 0 {
					v45 = int32(1)
					if v44&v45 != 0 {
						v57 = int32(8765058)
					} else {
						if v44&int32(2) != 0 {
							v57 = int32(8735495)
						} else {
							if base.Ui32(v44) < base.Ui32(int32(8)) {
								v56 = int32(8729401)
							} else {
								v56 = int32(8787302)
							}
							v57 = v56
						}
					}
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
					v63 = v12 + int32(20)
					v65 = int32(512)
					base.MemoryFill(m, v63, int32(0), v65)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = v61
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4))) = v59
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(16058220)
					v73 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v63, v65, v58, v59, v61)
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v57
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v63
						F_my_error(m, int32(4255), int32(0), v12)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							return int32(0)
						} else {
							v101 = v45
							m.G0 = v12 + int32(544)
							return v101
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v15
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v82
					v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v84
					v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 1))))
					v94 = v86&int32(7) | base.I32_wrap_i64(int64(base.Ui64(v84)>>(uint(int64(40))%64)))&int32(248)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))) = uint8(v94)
					v101 = int32(0)
					m.G0 = v12 + int32(544)
					return v101
				}
			}
		}
	}
}
func F__ZN3LEX18sp_push_loop_labelEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v12 = F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string(m, v11, l2)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v16
			F_my_error(m, int32(1309), int32(0), v9)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				m.G0 = v9 + int32(16)
				return base.B2i32(v12 != int32(0))
			}
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2352, 4)))
			v28 = F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E(m, v22, l1, l2, v24, int32(2), v22+int32(200))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				m.G0 = v9 + int32(16)
				return base.B2i32(v12 != int32(0))
			}
		}
	}
}
func F__ZN3LEX21link_first_table_backEP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	if l1 == int32(0) {
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v8
		v11 = l1 + int32(4)
		if v8 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v11
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v11
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
		if l2 == int32(0) {
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 324, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v18
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = l1
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 324, 4))) = l1
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 320, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 320, 4))) = v25 + int32(1)
		}
	}
	return
}
func F__ZN3LEX21sp_for_loop_incrementEP3THDRK15Lex_for_loop_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v66 int64
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int64
	_ = v93
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v130 int64
	_ = v130
	var v131 int32
	_ = v131
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v162 int64
	_ = v162
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v13 = F_alloc_root(m, v11, int32(128))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		m.ExcPending = 0
		m.G0 = v10
		F__ZSt9terminatev(m)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v23 = int32(1)
		if v13 == int32(0) {
			v206 = v23
			return v206
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
			v30 = int32(0)
			v34 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v34
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10, 1))) = uint8(v30)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 2))) = uint16(v30)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v30
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16258368)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(6)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v34
			v50, v50__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v13, int32(32), v50, v50__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 2))) = uint16(v30)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 8))) = int64(-72057594037927932)
			v57 = int32(61)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 1))) = uint8(v57)
			if v43&int32(4096) != 0 {
				v63 = int32(223)
			} else {
				v63 = int32(255)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v63
			v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 8))) = v66
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 8))) = v66
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v69
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v13
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 2320, 4)))
			if v73 == int32(0) {
			} else {
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 560, 4)))
				v77 = int32(1)
				if base.Ui32(v77) < base.Ui32(v76-v77) {
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 512, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 512, 4))) = v81 + int32(1)
				}
			}
			v85 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = v85
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16260096)
			v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 2))))
			v91 = v89 & int32(-5)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 2))) = uint16(v91)
			v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4))) = v29
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 1))) = uint8(v85)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 4))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 4))) = v30
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 84, 8))) = v93
			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16992796, 0, 4)))
			if v29 == v103 {
				v105 = int32(17)
			} else {
				v105 = int32(4)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 4))) = v105
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4))) = int32(18559328)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = int32(16261872)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4))) = int32(16261836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16260960)
			v116 = v91 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 2))) = uint16(v116)
			v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v120 = F_alloc_root(m, v118, int32(96))
			mBase = m.M
			v121 = m.ExcPending
			if v121 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v127 = m.ExcPending
				if v127 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v120 == int32(0) {
					v206 = v23
					return v206
				} else {
					v130 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))))
					v131 = F__ZN4ItemC2EP3THD(m, v120, l1)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 12, 4))) = int32(18519836)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 88, 8))) = v130
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 80, 4))) = int32(16265600)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = int32(16264724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4))) = int32(11)
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v145 = F_alloc_root(m, v143, int32(144))
					mBase = m.M
					v146 = m.ExcPending
					if v146 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v152 = m.ExcPending
						if v152 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v145 == int32(0) {
							v206 = v23
							return v206
						} else {
							v155 = F__ZN4ItemC2EP3THD(m, v145, l1)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 96, 4))) = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 80, 4))) = int32(0)
							v160 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 112, 1))) = uint8(v160)
							v162 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 104, 8))) = v162
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 92, 4))) = v131
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 88, 4))) = v13
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 120, 8))) = v162
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(16360184)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 84, 4))) = v155 + int32(88)
							v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 68, 2))))
							v175 = v173 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 68, 2))) = uint16(v175)
							v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 70, 2))))
							v178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 70, 2))))
							v179 = v177 | v178
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 70, 2))) = uint16(v179)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(128))), 0, 4))) = int32(18767672)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 12, 4))) = int32(18519836)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 132, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(16368764)
							v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v202 = F__ZN7sp_head18set_local_variableEP3THDP11sp_pcontextPK19Sp_rcontext_handlerP11sp_variableP4ItemP3LEXbRK25st_mysql_const_lex_string(m, v196, l1, v197, int32(18559328), v199, v155, l0, int32(1), int32(16784352))
							mBase = m.M
							v203 = m.ExcPending
							if v203 != 0 {
								return int32(0)
							} else {
								v206 = v202
								return v206
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX23sp_pop_loop_empty_labelEP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 200, 4)))
	if v6 == int32(18584248) {
		v23 = int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 200, 4))) = v10
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 208, 4)))
		v14 = v12 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 208, 4))) = v14
		if v14 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 204, 4))) = v5 + int32(200)
		} else {
		}
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
		v23 = v21
	}
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	F__ZN7sp_head9backpatchEP8sp_label(m, v24, v23)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return
	} else {
		return
	}
}
func F__ZN3LEX25create_item_ident_nospvarEP3THDPK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v123 int64
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int64
	_ = v150
	var v152 int64
	_ = v152
	var v154 int64
	_ = v154
	var v157 int64
	_ = v157
	var v159 int64
	_ = v159
	var v161 int64
	_ = v161
	var v167 int64
	_ = v167
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = F__ZNK3LEX31is_trigger_new_or_old_referenceEPK25st_mysql_const_lex_string(m, l0, l2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
			v21 = F__ZN3LEX34create_and_link_Item_trigger_fieldEP3THDPK25st_mysql_const_lex_stringb(m, l0, l1, l3, base.B2i32(v16&int32(223) == int32(78)))
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v196 = v21
				m.G0 = v9 + int32(16)
				return v196
			}
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 41, 1))))
			if v24&int32(2) != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7180, 4)))
				switch v30 - int32(1) {
				case 0, 1:
					v54 = int32(8718414)
					v56 = v54
				case 2:
					v56 = int32(8780549)
				case 3, 4:
					v56 = int32(8719631)
				case 5:
					v56 = int32(8757505)
				case 6:
					v56 = int32(8730367)
				case 7:
					v56 = int32(8754702)
				case 8:
					v56 = int32(8775650)
				case 9:
					v56 = int32(8729411)
				case 10:
					v56 = int32(8747878)
				case 11:
					v56 = int32(8736482)
				case 12:
					v56 = int32(8774241)
				case 13:
					v56 = int32(8767672)
				case 14:
					v56 = int32(8777234)
				case 15:
					v56 = int32(8719562)
				case 16:
					v56 = int32(8767042)
				case 17:
					v56 = int32(8719622)
				case 18:
					v56 = int32(8775327)
				case 19:
					v56 = int32(8750676)
				case 20:
					v56 = int32(8749295)
				case 21:
					v56 = int32(8794751)
				case 22:
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7176, 4)))
					v56 = v52
				default:
					v54 = int32(8749509)
					v56 = v54
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v56
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v27
				v59 = int32(0)
				F_my_error(m, int32(1250), v59, v9)
				mBase = m.M
				v63 = m.ExcPending
				if v63 != 0 {
					return int32(0)
				} else {
					v196 = v59
					m.G0 = v9 + int32(16)
					return v196
				}
			} else {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 560, 4)))
				if v64 == int32(11) {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v69 = F_alloc_root(m, v67, int32(176))
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v69 == int32(0) {
							v196 = int32(0)
						} else {
							v86 = int32(0)
							v87 = int32(16784344)
							v90, v90__h = 0x0, 0x0
							v91 = int32(18519724)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4))) = v91
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 10, 1))) = uint8(v86)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 2))) = uint16(v86)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v86
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(16258368)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 4))) = int32(6)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 4))) = v91
							base.Simd_p_v128_store(m, v69, int32(32), v90, v90__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 48, 2))) = uint16(v86)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 68, 8))) = int64(-72057594037927932)
							v114 = int32(61)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 76, 1))) = uint8(v114)
							if v100&int32(4096) != 0 {
								v120 = int32(223)
							} else {
								v120 = int32(255)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4))) = v120
							v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 8))) = v123
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 52, 8))) = v123
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 24, 4))) = v126
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v69
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 2320, 4)))
							if v130 == int32(0) {
							} else {
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 560, 4)))
								v134 = int32(1)
								if base.Ui32(v134) < base.Ui32(v133-v134) {
								} else {
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 512, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 512, 4))) = v138 + int32(1)
								}
							}
							v142 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 80, 4))) = v142
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(16259232)
							v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 68, 2))))
							v148 = v146 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 68, 2))) = uint16(v148)
							v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 84, 8))) = v150
							v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 92, 8))) = v152
							v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 108, 4))) = v86
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 100, 8))) = v154
							v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 112, 8))) = v157
							v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 120, 8))) = v159
							v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 144, 4))) = int32(131071)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 136, 8))) = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 128, 8))) = v161
							v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 172, 4))) = v142
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 148, 4))) = int32(16264684)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = int32(16263796)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 52, 8))) = v167
							base.Simd_p_v128_store(m, v69, int32(152), v90, v90__h)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 168, 1))) = uint8(v142)
							v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 2320, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 4))) = int32(2)
							if v180 == v142 {
							} else {
								v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 560, 4)))
								if v185 == int32(1) {
								} else {
									v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 528, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 528, 4))) = v188 + int32(1)
								}
							}
							v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 70, 2))))
							v194 = v192 | int32(4)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 70, 2))) = uint16(v194)
							v196 = v69
						}
						m.G0 = v9 + int32(16)
						return v196
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
					v81 = F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m, l0, l1, v9+int32(8), l2, l3)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						return int32(0)
					} else {
						v196 = v81
						m.G0 = v9 + int32(16)
						return v196
					}
				}
			}
		}
	}
}
func F__ZN3LEX25restore_set_statement_varEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2728, 4)))
	if v4 == int32(18584248) {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
		v11 = l0 + int32(2728)
		v13 = F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb(m, v9, v11, int32(0))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2732, 4))) = v11
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2728, 4))) = int32(18584248)
			v20 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2736, 4))) = v20
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2740, 4)))
			if v24 != 0 {
				F__ZN11Query_arena10free_itemsEv(m, v24)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2740, 4)))
					if v27 != 0 {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
						m.T0[v29].(func(*base.Module, int32))(m, v27)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2744, 4)))
							F_free_root(m, v32, int32(1))
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2740, 4))) = int32(0)
								return base.B2i32(v13 != v20)
							}
						}
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2744, 4)))
						F_free_root(m, v32, int32(1))
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2740, 4))) = int32(0)
							return base.B2i32(v13 != v20)
						}
					}
				}
			} else {
				return base.B2i32(v13 != v20)
			}
		}
	}
}
func F__ZN3LEX27set_default_system_variableE13enum_var_typePK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = int32(1)
	v15 = base.AtomicLoad32_8u(m, int32(27471908), int32(0))
	if v15&v12 != 0 {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v38 = F__Z12find_sys_varP3THDPKcmbb(m, v34, v35, v36, int32(0))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			if v38 == int32(0) {
				v56 = v12
				m.G0 = v10 + int32(16)
				return v56
			} else {
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 1))))
				if v42&int32(128) == int32(0) {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v47
					F_my_error(m, int32(1272), int32(0), v10)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v56 = v12
						m.G0 = v10 + int32(16)
						return v56
					}
				} else {
					v54 = F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item(m, l0, l1, v38, int32(27471900), l3)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						v56 = v54
						m.G0 = v10 + int32(16)
						return v56
					}
				}
			}
		}
	} else {
		v19 = F___cxa_guard_acquire(m, int32(27471908))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v19 == int32(0) {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v38 = F__Z12find_sys_varP3THDPKcmbb(m, v34, v35, v36, int32(0))
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					if v38 == int32(0) {
						v56 = v12
						m.G0 = v10 + int32(16)
						return v56
					} else {
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 1))))
						if v42&int32(128) == int32(0) {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v47
							F_my_error(m, int32(1272), int32(0), v10)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v56 = v12
								m.G0 = v10 + int32(16)
								return v56
							}
						} else {
							v54 = F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item(m, l0, l1, v38, int32(27471900), l3)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								v56 = v54
								m.G0 = v10 + int32(16)
								return v56
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471904, 0, 4))) = int32(7)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471900, 0, 4))) = int32(8449316)
				F___cxa_guard_release(m, int32(27471908))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v38 = F__Z12find_sys_varP3THDPKcmbb(m, v34, v35, v36, int32(0))
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						if v38 == int32(0) {
							v56 = v12
							m.G0 = v10 + int32(16)
							return v56
						} else {
							v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 1))))
							if v42&int32(128) == int32(0) {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v47
								F_my_error(m, int32(1272), int32(0), v10)
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									v56 = v12
									m.G0 = v10 + int32(16)
									return v56
								}
							} else {
								v54 = F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item(m, l0, l1, v38, int32(27471900), l3)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return int32(0)
								} else {
									v56 = v54
									m.G0 = v10 + int32(16)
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
func F__ZN3LEX31sp_proc_stmt_statement_finalizeEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 224, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
	if l2 != 0 {
		v21 = int32(12)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		if v17 < int32(0) {
			v20 = int32(16)
		} else {
			v20 = int32(28)
		}
		v21 = v20
	}
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v21)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v23 - v12
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v29 {
	case 0:
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2392, 4)))
		if v30 == int32(0) {
			v66 = int32(8)
			v69 = v66
		} else {
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 1))))
			if v33&int32(8) != 0 {
				v66 = int32(8)
				v69 = v66
			} else {
				v69 = int32(0)
			}
		}
	case 1, 147:
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3328, 4)))
		if v39&int32(1) != 0 {
			v42 = int32(0)
		} else {
			v42 = int32(128)
		}
		v69 = v42
	case 2, 3, 8, 10, 30, 32, 34, 36, 37, 43, 44, 52, 54, 59, 61, 81, 82, 83, 84, 86, 87, 89, 90, 91, 99, 100, 101, 102, 111, 112, 120, 121, 122, 138, 139, 140, 141, 144, 149, 150, 151, 152, 153:
		v69 = int32(128)
	case 4, 72:
		v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4160, 1))))
		if v59 != 0 {
			v66 = int32(8)
			v69 = v66
		} else {
			v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 1))))
			if v60&int32(8) == int32(0) {
				v69 = int32(0)
			} else {
				v66 = int32(8)
				v69 = v66
			}
		}
	case 5, 6, 7, 40, 41, 71:
		v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4644, 1))))
		if v52 != 0 {
			v66 = int32(8)
			v69 = v66
		} else {
			v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4160, 1))))
			if v53 != 0 {
				v66 = int32(8)
				v69 = v66
			} else {
				v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4058, 1))))
				if v54&int32(8) == int32(0) {
					v69 = int32(0)
				} else {
					v66 = int32(8)
					v69 = v66
				}
			}
		}
	case 9, 148:
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3328, 4)))
		if v45&int32(1) != 0 {
			v48 = int32(0)
		} else {
			v48 = int32(128)
		}
		v69 = v48
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 39, 45, 46, 47, 48, 51, 65, 66, 69, 70, 73, 75, 77, 78, 79, 85, 92, 93, 94, 95, 109, 110, 113, 116, 123, 124, 125, 131, 135, 136, 143, 145, 154, 155, 156, 157, 158:
		v66 = int32(8)
		v69 = v66
	default:
		v69 = int32(0)
	case 49:
		v69 = int32(2048)
	case 62:
		v69 = int32(1024)
	case 96, 98:
		v69 = int32(16)
	case 97, 146:
		v66 = int32(24)
		v69 = v66
	}
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = v69 | v70
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v74 - int32(31) {
	case 0:
		v91 = int32(0)
		m.G0 = v9 + int32(16)
		return v91
	default:
		v89 = F__ZN3LEX17new_sp_instr_stmtEP3THDRK25st_mysql_const_lex_stringS4_(m, l0, l1, int32(16784352), v9+int32(8))
		mBase = m.M
		v90 = m.ExcPending
		if v90 != 0 {
			return int32(0)
		} else {
			v91 = v89
			m.G0 = v9 + int32(16)
			return v91
		}
	case 4:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8774479)
		F_my_error(m, int32(1314), int32(0), v9)
		mBase = m.M
		v84 = m.ExcPending
		if v84 != 0 {
			return int32(0)
		} else {
			v91 = int32(1)
			m.G0 = v9 + int32(16)
			return v91
		}
	}
}
func F__ZN3LEX32sp_for_loop_outer_block_finalizeEP3THDRK15Lex_for_loop_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v19 int64
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v4
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 13, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v13
	v15 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v15
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = v19
	v25 = F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label(m, l0, l1, v9+int32(8), v9+int32(44))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int32(0)
	} else {
		if v25 != 0 {
			v73 = int32(1)
			m.G0 = v9 + int32(48)
			return v73
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			if v30 != 0 {
				v73 = v4
				m.G0 = v9 + int32(48)
				return v73
			} else {
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 13, 1))))
				if v31&int32(1) != 0 {
					v73 = v4
					m.G0 = v9 + int32(48)
					return v73
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v36 = F_alloc_root(m, v34, int32(40))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v36 == int32(0) {
							v73 = int32(1)
							m.G0 = v9 + int32(48)
							return v73
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2352, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
							v51 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4))) = v51
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4))) = v50
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4))) = v49
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4))) = v51
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 2))) = uint16(v51)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = int32(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 4))) = v47
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = int32(17032008)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							v67 = F__ZN7sp_head9add_instrEP8sp_instr(m, v66, v36)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								return int32(0)
							} else {
								v73 = base.B2i32(v67 != int32(0))
								m.G0 = v9 + int32(48)
								return v73
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX33sf_return_fill_definition_type_ofERK22Qualified_column_ident(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 80, 4))) = v7 | int32(8192)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	v14 = F_alloc_root(m, v12, int32(28))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v14 != 0 {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v24
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = v26
			v28 = int32(0)
			base.Simd_p_fx0(m, l1, v14)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 204, 4))) = v14
		} else {
		}
		return base.B2i32(v14 == int32(0))
	}
}
func F__ZN3LEX38last_field_generated_always_as_row_endEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3460, 4)))
	if v10 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v11
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8786271)
		F_my_error(m, int32(4134), int32(0), v7)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(16)
			return base.B2i32(v10 != int32(0))
		}
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v21 | int32(268439553)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3104, 4)))
		v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3460, 8))) = v26
		m.G0 = v7 + int32(16)
		return base.B2i32(v10 != int32(0))
	}
}
func F__ZN3LEX41make_item_func_call_native_or_parse_errorEP3THDR16Lex_ident_cli_stP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	v10 = m.G0
	v12 = v10 - int32(544)
	m.G0 = v12
	v15 = F__ZNK21Native_functions_hash4findEP3THDRK25st_mysql_const_lex_string(m, int32(27461800), l0, l1)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32) int32)(m, v15, l0, l1, l2)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v74 = v21
				m.G0 = v12 + int32(544)
				return v74
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 596, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v28 != 0 {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))))
				v46 = v28 + v29 + base.B2i32(v31 != int32(0))
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				if v37 < int32(0) {
					v40 = int32(16)
				} else {
					v40 = int32(28)
				}
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v40)), 0, 4)))
				if v42 != 0 {
					v44 = v42
				} else {
					v44 = int32(8951523)
				}
				v46 = v44
			}
			v47 = F_strlen(m, v46)
			mBase = m.M
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
			v50 = v12 + int32(20)
			v52 = int32(512)
			base.MemoryFill(m, v50, int32(0), v52)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = v48
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4))) = v47
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v46
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(16058220)
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 256, 4)))
			v61 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v50, v52, v46, v47, v48)
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				return int32(0)
			} else {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v63
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v50
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v27
				F_my_printf_error(m, int32(1064), v59, int32(0), v12)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return int32(0)
				} else {
					v74 = int32(0)
					m.G0 = v12 + int32(544)
					return v74
				}
			}
		}
	}
}
func F__ZN3MBR6withinEPKS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 float64
	_ = v14
	var v15 float64
	_ = v15
	var v18 float64
	_ = v18
	var v19 float64
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 float64
	_ = v31
	var v32 float64
	_ = v32
	var v34 float64
	_ = v34
	var v35 float64
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 float64
	_ = v48
	var v49 float64
	_ = v49
	var v51 float64
	_ = v51
	var v52 float64
	_ = v52
	var v55 float64
	_ = v55
	var v56 float64
	_ = v56
	var v69 float64
	_ = v69
	var v81 float64
	_ = v81
	var v82 float64
	_ = v82
	var v86 float64
	_ = v86
	var v87 float64
	_ = v87
	var v95 float64
	_ = v95
	var v96 float64
	_ = v96
	var v100 float64
	_ = v100
	var v101 float64
	_ = v101
	var v107 float64
	_ = v107
	var v108 float64
	_ = v108
	var v111 float64
	_ = v111
	var v113 float64
	_ = v113
	var v120 float64
	_ = v120
	var v128 float64
	_ = v128
	var v132 float64
	_ = v132
	var v133 float64
	_ = v133
	var v139 float64
	_ = v139
	var v141 float64
	_ = v141
	var v145 float64
	_ = v145
	var v160 float64
	_ = v160
	var v161 float64
	_ = v161
	var v165 float64
	_ = v165
	var v166 float64
	_ = v166
	var v171 int32
	_ = v171
	v8 = int32(0)
	v12 = int32(-1)
	v14 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if base.F64_gt(v14, v15) != 0 {
		v30 = v12
	} else {
		v18 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
		v19 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
		if base.F64_gt(v18, v19) != 0 {
			v30 = int32(-1)
		} else {
			v23 = base.F64_lt(v14, v15)
			if v23 != 0 {
				v24 = int32(2)
			} else {
				v24 = int32(1)
			}
			if base.F64_lt(v18, v19) != 0 {
				v26 = v24
			} else {
				v26 = v23
			}
			v30 = v26
		}
	}
	v31 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v32 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if base.F64_gt(v31, v32) != 0 {
		v44 = v12
	} else {
		v34 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
		v35 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
		if base.F64_gt(v34, v35) != 0 {
			v44 = v12
		} else {
			v39 = base.F64_lt(v31, v32)
			if v39 != 0 {
				v40 = int32(2)
			} else {
				v40 = int32(1)
			}
			if base.F64_lt(v34, v35) != 0 {
				v42 = v40
			} else {
				v42 = v39
			}
			v44 = v42
		}
	}
	switch v30 {
	case 0:
		switch v44 {
		case 0:
			if base.F64_ne(v14, v31) != 0 {
				v171 = v8
				return v171
			} else {
				if base.F64_ne(v15, v32) != 0 {
					v171 = v8
					return v171
				} else {
					v48 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
					if base.F64_ne(v48, v49) != 0 {
						v171 = v8
						return v171
					} else {
						v51 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
						v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
						return base.F64_eq(v51, v52)
					}
				}
			}
		case 1:
			v55 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
			v56 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			if base.F64_gt(v14, v31) == int32(0) {
				if base.F64_gt(v56, v55) == int32(0) {
					v171 = v8
					return v171
				} else {
					v69 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
					if base.F64_lt(v56, v69) == int32(0) {
						v171 = v8
						return v171
					} else {
						return base.F64_eq(v14, v31)
					}
				}
			} else {
				if base.F64_lt(v14, v32) == int32(0) {
					if base.F64_gt(v56, v55) == int32(0) {
						v171 = v8
						return v171
					} else {
						v69 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
						if base.F64_lt(v56, v69) == int32(0) {
							v171 = v8
							return v171
						} else {
							return base.F64_eq(v14, v31)
						}
					}
				} else {
					if base.F64_ne(v56, v55) != 0 {
						if base.F64_gt(v56, v55) == int32(0) {
							v171 = v8
							return v171
						} else {
							v69 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
							if base.F64_lt(v56, v69) == int32(0) {
								v171 = v8
								return v171
							} else {
								return base.F64_eq(v14, v31)
							}
						}
					} else {
						return int32(1)
					}
				}
			}
		case 2:
			if base.F64_gt(v14, v31) == int32(0) {
				v171 = v8
				return v171
			} else {
				if base.F64_lt(v15, v32) == int32(0) {
					v171 = v8
					return v171
				} else {
					v81 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
					v82 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					if base.F64_gt(v81, v82) == int32(0) {
						v171 = v8
						return v171
					} else {
						v86 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
						v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
						return base.F64_lt(v86, v87)
					}
				}
			}
		default:
			v171 = v8
			return v171
		}
	case 1:
		switch v44 - int32(1) {
		case 0:
			if base.F64_ne(v14, v15) != 0 {
				v107 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
				v108 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
				if base.F64_ne(v107, v108) != 0 {
					v171 = v8
					return v171
				} else {
					v111 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
					return base.F64_ge(v14, v31) & (base.F64_eq(v111, v107) & base.F64_eq(v111, v113)) & base.F64_le(v15, v32)
				}
			} else {
				if base.F64_ne(v14, v31) != 0 {
					v107 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
					v108 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
					if base.F64_ne(v107, v108) != 0 {
						v171 = v8
						return v171
					} else {
						v111 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
						v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
						return base.F64_ge(v14, v31) & (base.F64_eq(v111, v107) & base.F64_eq(v111, v113)) & base.F64_le(v15, v32)
					}
				} else {
					if base.F64_ne(v31, v32) != 0 {
						v107 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
						v108 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
						if base.F64_ne(v107, v108) != 0 {
							v171 = v8
							return v171
						} else {
							v111 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
							v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
							return base.F64_ge(v14, v31) & (base.F64_eq(v111, v107) & base.F64_eq(v111, v113)) & base.F64_le(v15, v32)
						}
					} else {
						v95 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
						v96 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
						if base.F64_le(v95, v96) == int32(0) {
							v107 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
							v108 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
							if base.F64_ne(v107, v108) != 0 {
								v171 = v8
								return v171
							} else {
								v111 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
								v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
								return base.F64_ge(v14, v31) & (base.F64_eq(v111, v107) & base.F64_eq(v111, v113)) & base.F64_le(v15, v32)
							}
						} else {
							v100 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
							v101 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
							if base.F64_ge(v100, v101) == int32(0) {
								v107 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
								v108 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
								if base.F64_ne(v107, v108) != 0 {
									v171 = v8
									return v171
								} else {
									v111 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
									v113 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
									return base.F64_ge(v14, v31) & (base.F64_eq(v111, v107) & base.F64_eq(v111, v113)) & base.F64_le(v15, v32)
								}
							} else {
								return int32(1)
							}
						}
					}
				}
			}
		case 1:
			v120 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			if base.F64_ne(v14, v15) != 0 {
				v139 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
				if base.F64_ne(v120, v139) != 0 {
					v171 = v8
					return v171
				} else {
					v141 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					if base.F64_gt(v120, v141) == int32(0) {
						v171 = v8
						return v171
					} else {
						v145 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
						return base.F64_lt(v139, v145) & base.F64_ge(v14, v31) & base.F64_le(v15, v32)
					}
				}
			} else {
				if base.F64_gt(v14, v31) == int32(0) {
					v139 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
					if base.F64_ne(v120, v139) != 0 {
						v171 = v8
						return v171
					} else {
						v141 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
						if base.F64_gt(v120, v141) == int32(0) {
							v171 = v8
							return v171
						} else {
							v145 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
							return base.F64_lt(v139, v145) & base.F64_ge(v14, v31) & base.F64_le(v15, v32)
						}
					}
				} else {
					if base.F64_lt(v15, v32) == int32(0) {
						v139 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
						if base.F64_ne(v120, v139) != 0 {
							v171 = v8
							return v171
						} else {
							v141 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
							if base.F64_gt(v120, v141) == int32(0) {
								v171 = v8
								return v171
							} else {
								v145 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
								return base.F64_lt(v139, v145) & base.F64_ge(v14, v31) & base.F64_le(v15, v32)
							}
						}
					} else {
						v128 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
						if base.F64_ge(v120, v128) == int32(0) {
							v139 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
							if base.F64_ne(v120, v139) != 0 {
								v171 = v8
								return v171
							} else {
								v141 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
								if base.F64_gt(v120, v141) == int32(0) {
									v171 = v8
									return v171
								} else {
									v145 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
									return base.F64_lt(v139, v145) & base.F64_ge(v14, v31) & base.F64_le(v15, v32)
								}
							}
						} else {
							v132 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
							v133 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
							if base.F64_le(v132, v133) == int32(0) {
								v139 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
								if base.F64_ne(v120, v139) != 0 {
									v171 = v8
									return v171
								} else {
									v141 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
									if base.F64_gt(v120, v141) == int32(0) {
										v171 = v8
										return v171
									} else {
										v145 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
										return base.F64_lt(v139, v145) & base.F64_ge(v14, v31) & base.F64_le(v15, v32)
									}
								}
							} else {
								return int32(1)
							}
						}
					}
				}
			}
		default:
			v171 = v8
			return v171
		}
	case 2:
		if base.F64_ge(v14, v31) == int32(0) {
			v171 = v8
		} else {
			if v44 != int32(2) {
				v171 = v8
			} else {
				if base.F64_le(v15, v32) == int32(0) {
					v171 = v8
				} else {
					v160 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					v161 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
					if base.F64_le(v160, v161) == int32(0) {
						v171 = v8
					} else {
						v165 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
						v166 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
						v171 = base.F64_ge(v165, v166)
					}
				}
			}
		}
		return v171
	default:
		v171 = v8
		return v171
	}
}
func F__ZN3MBR9coveredbyEPKS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v14 float64
	_ = v14
	var v15 float64
	_ = v15
	var v18 float64
	_ = v18
	var v19 float64
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 float64
	_ = v31
	var v32 float64
	_ = v32
	var v34 float64
	_ = v34
	var v35 float64
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v52 float64
	_ = v52
	var v53 float64
	_ = v53
	var v55 float64
	_ = v55
	var v56 float64
	_ = v56
	var v65 float64
	_ = v65
	var v66 float64
	_ = v66
	var v70 float64
	_ = v70
	var v71 float64
	_ = v71
	var v73 int32
	_ = v73
	v3 = int32(0)
	v12 = int32(-1)
	v14 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if base.F64_gt(v14, v15) != 0 {
		v30 = v12
	} else {
		v18 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
		v19 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
		if base.F64_gt(v18, v19) != 0 {
			v30 = int32(-1)
		} else {
			v23 = base.F64_lt(v14, v15)
			if v23 != 0 {
				v24 = int32(2)
			} else {
				v24 = int32(1)
			}
			if base.F64_lt(v18, v19) != 0 {
				v26 = v24
			} else {
				v26 = v23
			}
			v30 = v26
		}
	}
	v31 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v32 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if base.F64_gt(v31, v32) != 0 {
		v43 = v12
	} else {
		v34 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
		v35 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
		if base.F64_gt(v34, v35) != 0 {
			v43 = v12
		} else {
			v39 = base.F64_lt(v31, v32)
			if v39 != 0 {
				v40 = int32(2)
			} else {
				v40 = int32(1)
			}
			if base.F64_lt(v34, v35) != 0 {
				v42 = v40
			} else {
				v42 = v39
			}
			v43 = v42
		}
	}
	if v43 < v30 {
		v73 = v3
		return v73
	} else {
		if v43|v30 == int32(0) {
			if base.F64_ne(v31, v14) != 0 {
				v73 = v3
				return v73
			} else {
				if base.F64_ne(v32, v15) != 0 {
					v73 = v3
					return v73
				} else {
					v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
					if base.F64_ne(v52, v53) != 0 {
						v73 = v3
						return v73
					} else {
						v55 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
						v56 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
						return base.F64_eq(v55, v56)
					}
				}
			}
		} else {
			if base.F64_le(v31, v14) == int32(0) {
				v73 = v3
			} else {
				if base.F64_ge(v32, v15) == int32(0) {
					v73 = v3
				} else {
					v65 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
					v66 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					if base.F64_ge(v65, v66) == int32(0) {
						v73 = v3
					} else {
						v70 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
						v71 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
						v73 = base.F64_le(v70, v71)
					}
				}
			}
			return v73
		}
	}
}
func F__ZN3THD10enter_condEP13st_mysql_condP14st_mysql_mutexPK19PSI_stage_info_nonePS4_PKcS9_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = l2
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = l1
	if l4 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v13
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v15
	} else {
	}
	if l3 != 0 {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7168, 4))) = v17
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 4))) = v19
	} else {
	}
	return
}
func F__ZN3THD13set_statementEP9Statement(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	v5 = l0 + int32(5216)
	v6 = F___pthread_mutex_lock(m, v5)
	mBase = m.M
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v11
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v15
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v17
	v19 = F___pthread_mutex_unlock(m, v5)
	mBase = m.M
	return
}
func F__ZN3THD14update_charsetEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	v2 = int32(0)
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v12 = v5 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v2
	if v8 == v10 {
		v38 = v2
	} else {
		if v10 == int32(0) {
			v38 = v2
		} else {
			if v10 == int32(18519724) {
				v38 = v2
			} else {
				v21 = int32(16)
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v21)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v21)), 0, 4)))
				if v23 == v26 {
					v38 = v2
				} else {
					if v8 == int32(18519724) {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4)))
						v31 = base.I32_rem_u_s(v2, v30)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v31
						if v31 == int32(0) {
							v38 = v2
						} else {
							v38 = int32(1)
						}
					} else {
						v38 = int32(1)
					}
				}
			}
		}
	}
	v40 = v38 ^ int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10456, 1))) = uint8(v40)
	v42 = int32(0)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4)))
	v46 = v5 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v42
	if v43 == v44 {
		v72 = v42
	} else {
		if v44 == int32(0) {
			v72 = v42
		} else {
			if v44 == int32(18519724) {
				v72 = v42
			} else {
				v55 = int32(16)
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v55)), 0, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v55)), 0, 4)))
				if v57 == v60 {
					v72 = v42
				} else {
					if v43 == int32(18519724) {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 84, 4)))
						v65 = base.I32_rem_u_s(v42, v64)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v65
						if v65 == int32(0) {
							v72 = v42
						} else {
							v72 = int32(1)
						}
					} else {
						v72 = int32(1)
					}
				}
			}
		}
	}
	v74 = v72 ^ int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10457, 1))) = uint8(v74)
	v76 = int32(0)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2480, 4)))
	v80 = v5 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v76
	if v77 == v78 {
		v106 = v76
	} else {
		if v78 == int32(0) {
			v106 = v76
		} else {
			if v78 == int32(18519724) {
				v106 = v76
			} else {
				v89 = int32(16)
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v89)), 0, 4)))
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v89)), 0, 4)))
				if v91 == v94 {
					v106 = v76
				} else {
					if v77 == int32(18519724) {
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 84, 4)))
						v99 = base.I32_rem_u_s(v76, v98)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v99
						if v99 == int32(0) {
							v106 = v76
						} else {
							v106 = int32(1)
						}
					} else {
						v106 = int32(1)
					}
				}
			}
		}
	}
	v108 = v106 ^ int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10458, 1))) = uint8(v108)
	m.G0 = v5 + int32(16)
	return
}
func F__ZN3THD16sp_fix_func_itemEPP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 68, 1))))
	if v5&int32(4) == int32(0) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32, int32, int32) int32)(m, v4, l0, l1)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				return int32(0)
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v19 = v18
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 680, 4)))
				v22 = m.T0[v21].(func(*base.Module, int32, int32, int32) int32)(m, v19, l0, l1)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 1))))
					if v25&int32(4) != 0 {
						v35 = v24
						return v35
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 44, 4)))
						v30 = m.T0[v29].(func(*base.Module, int32, int32, int32) int32)(m, v24, l0, v22)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							if v30 != 0 {
								return int32(0)
							} else {
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
								v35 = v34
								return v35
							}
						}
					}
				}
			}
		}
	} else {
		v19 = v4
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 680, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32, int32) int32)(m, v19, l0, l1)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 1))))
			if v25&int32(4) != 0 {
				v35 = v24
				return v35
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 44, 4)))
				v30 = m.T0[v29].(func(*base.Module, int32, int32, int32) int32)(m, v24, l0, v22)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v30 != 0 {
						return int32(0)
					} else {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						v35 = v34
						return v35
					}
				}
			}
		}
	}
}
func F__ZN3THD20find_temporary_tableEPK10TABLE_LISTNS_21Temporary_table_stateE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v88 int64
	_ = v88
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(400)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v11 == v4 {
		v97 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(400)
	return v97
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v14 == int32(0) {
		v97 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v19 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v20 = int32(388)
	goto L6
L5:
	;
	v20 = int32(28)
	goto L6
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v20)), 0, 4)))
	if v19 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v25 = int32(380)
	goto L9
L8:
	;
	v25 = int32(20)
	goto L9
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v25)), 0, 4)))
	goto L12
L10:
	;
	goto L21
L11:
	;
	goto L10
L12:
	;
	v30 = v9
	v31 = v27
	v32 = int32(192)
	goto L15
L14:
	;
	v48 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v48)
	v50 = v39
	goto L11
L15:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v34)
	if v34 == int32(0) {
		v50 = v30
		goto L11
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	v38 = int32(1)
	v39 = v30 + v38
	v43 = v32 - v38
	if v43 != 0 {
		v30 = v39
		v31 = v31 + v38
		v32 = v43
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(1))), 0, 4))) = v84
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(5))), 0, 4))) = uint32(v88)
	v93 = F__ZN3THD20find_temporary_tableEPKcjNS_21Temporary_table_stateE(m, l0, v9, v78-v9+int32(9), l2)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L28
	} else {
		goto L29
	}
L20:
	;
	goto L19
L21:
	;
	v58 = v50 + int32(1)
	v59 = v22
	v60 = int32(192)
	goto L24
L23:
	;
	v76 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v76)
	v78 = v67
	goto L20
L24:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v62)
	if v62 == int32(0) {
		v78 = v58
		goto L20
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	v66 = int32(1)
	v67 = v58 + v66
	v71 = v60 - v66
	if v71 != 0 {
		v58 = v67
		v59 = v59 + v66
		v60 = v71
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	return int32(0)
L29:
	;
	v97 = v93
	goto L1
}
func F__ZN3THD20has_temporary_tablesEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v2 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
		return base.B2i32(v7 != int32(0))
	}
}
func F__ZN3THD20open_temporary_tableEP15TMP_TABLE_SHARERK15Lex_ident_table(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412564, 0, 4)))
	v12 = F_my_malloc(m, int32(712), int32(16))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395780, 0, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10344, 4)))
			v21 = v17 | v18&int32(4096)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
			if v22 != 0 {
				v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1592, 1))))
				if v25 != 0 {
					v26 = v21
				} else {
					v26 = v21 | int32(16384)
				}
				v27 = v26
			} else {
				v27 = v21
			}
			v28 = int32(1)
			v31 = int32(0)
			v33 = F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE(m, l0, l1, l2, v28, int32(8), v27, v12, v31, v31)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				if v33 != 0 {
					F_my_free(m, v12)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 616, 8))) = int64(14399)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4))) = int32(13)
					v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 376, 8))) = v43
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 1))))
					if v46&int32(1) == int32(0) {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 112, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
						if v54&int32(65536) != 0 {
							v57 = int32(1)
						} else {
							v57 = int32(2)
						}
						v58 = v57
					} else {
						v58 = v28
					}
					v59 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 723, 1))) = uint8(v59)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4))) = v58
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 856, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v62
					v65 = l1 + int32(856)
					if v62 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 20, 4))) = v12 + int32(16)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v12
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v65
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
					if v71 == int32(0) {
					} else {
						v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1592, 1))))
						if v74 != 0 {
						} else {
							v78 = base.AtomicRmwAdd32(m, int32(0), int32(27395816), int32(1))
						}
					}
					v83 = v12
					return v83
				}
			}
		} else {
			v83 = int32(0)
			return v83
		}
	}
}
func F__ZN3THD20pop_internal_handlerEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v3
	return
}
func F__ZN3THD20restore_active_arenaEP11Query_arenaS1_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v4
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v14
	return
}
func F__ZN3THD21push_internal_handlerEP22Internal_error_handler(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v4 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v4
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = l1
	return
}
func F__ZN3THD21wait_for_prior_commitEb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v2 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10676, 4)))
	if v4 == v2 {
		v20 = v2
		return v20
	} else {
		v8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v4, int32(88), 4)))))
		if v8 != 0 {
			v9 = F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m, v4, l0)
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return int32(0)
			} else {
				return v9
			}
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 96, 4)))
			if v14 == int32(0) {
				v20 = v2
				return v20
			} else {
				F__ZN15wait_for_commit18prior_commit_errorEP3THD(m, l0)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 96, 4)))
					v20 = v19
					return v20
				}
			}
		}
	}
}
func F__ZN3THD23abort_current_cond_waitEb(m *base.Module, l0 int32, l1 int32) {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int64
	_ = v228
	var v231 int32
	_ = v231
	var v237 int64
	_ = v237
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = F___pthread_mutex_lock(m, v4+int32(56))
	mBase = m.M
	if l1 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4)))
	if v15 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10348, 4)))
	if v10 != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 4))) = int32(1)
	goto L4
L8:
	;
	goto L7
L9:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v262 = F___pthread_mutex_unlock(m, v259+int32(56))
	mBase = m.M
	goto L3
L10:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
	if v18 == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v24 = int32(40)
	goto L12
L12:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 92, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v33&int32(15) == int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L9
L14:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 96, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	if v178 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L15:
	;
	v39 = int32(10)
	v41 = base.AtomicRmwCmpxchg32(m, v26, int32(4), int32(0), v39)
	v174 = v41 & v39
	goto L14
L16:
	;
	goto L17
L17:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v47 = v45 & int32(1073741823)
	v48 = m.G1
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(4))), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4)))
	if v47 != v52 {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	v174 = v167
	goto L14
L19:
	;
	v167 = v161
	goto L18
L20:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = v137
	v140 = v51 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v140
	v143 = v26 + int32(16)
	if v137 != v140 {
		goto L57
	} else {
		goto L58
	}
L21:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	if v124 == int32(0) {
		v134 = v121
		goto L20
	} else {
		goto L53
	}
L22:
	;
	v77 = int32(56)
	if v47 == int32(1073741822) {
		v161 = v77
		goto L19
	} else {
		goto L29
	}
L23:
	;
	if v44&int32(8) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	if v44&int32(3) != int32(1) {
		goto L22
	} else {
		goto L27
	}
L25:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
	if int32(0) <= v58 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = int32(0)
	v121 = v45 & int32(1073741824)
	goto L21
L27:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v70) {
		v161 = int32(6)
		goto L19
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = v70 + int32(1)
	v167 = int32(0)
	goto L18
L29:
	;
	if v47 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v44&int32(128) != 0 {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	if v45 == int32(0) {
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v167 = int32(10)
	goto L18
L34:
	;
	if v44&int32(4) != 0 {
		goto L30
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4)))
	if v89 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v102 = v52
	goto L38
L38:
	;
	v107 = base.AtomicRmwCmpxchg32(m, v26, int32(4), v45, v102|v45&int32(1073741824))
	if v45 != v107 {
		goto L45
	} else {
		goto L46
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4))) = int32(-12)
	goto L41
L40:
	;
	goto L41
L41:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 4))) = v26 + int32(16)
	if v94 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v100 = v52 | int32(-2147483648)
	goto L44
L43:
	;
	v100 = v52
	goto L44
L44:
	;
	v102 = v100
	goto L38
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 4))) = int32(0)
	v111 = int32(12)
	if v44&v111 == v111 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	if v44&int32(8) == int32(0) {
		v134 = v45
		goto L20
	} else {
		goto L52
	}
L48:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	if v115 != 0 {
		v161 = v77
		goto L19
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v167 = int32(10)
	goto L18
L51:
	;
	goto L50
L52:
	;
	v121 = v45
	goto L21
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 4))) = int32(0)
	if v44&int32(4) != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v133 = int32(56)
	goto L56
L55:
	;
	v133 = int32(10)
	goto L56
L56:
	;
	v167 = v133
	goto L18
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137-int32(4))), 0, 4))) = v143
	goto L59
L58:
	;
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 72, 4))) = v143
	v149 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 4))) = v149
	if v134 == v149 {
		v161 = v149
		goto L19
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = int32(0)
	v161 = int32(62)
	goto L19
L61:
	;
	if v174 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L62:
	;
	v182 = F___private_cond_signal(m, v176, int32(-1))
	mBase = m.M
	goto L61
L63:
	;
	goto L64
L64:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 12, 4)))
	if v183 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v185 = v176 + int32(8)
	goto L68
L66:
	;
	goto L67
L67:
	;
	goto L61
L68:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4)))
	v192 = base.AtomicRmwCmpxchg32(m, v185, int32(0), v188, v188+int32(1))
	if v188 != v192 {
		goto L68
	} else {
		goto L70
	}
L69:
	;
	F___wasilibc_futex_wake_wasix(m, v185, int32(2147483647))
	mBase = m.M
	goto L67
L70:
	;
	goto L69
L71:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7396, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 92, 4)))
	v206 = F___pthread_mutex_unlock(m, v205)
	mBase = m.M
	goto L9
L72:
	;
	goto L73
L73:
	;
	v207 = int32(50000)
	v211 = m.G0
	v212 = int32(16)
	v213 = v211 - v212
	m.G0 = v213
	v215 = int32(1000000)
	v216 = base.I32_div_u_s(v207, v215)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8))) = base.I64_extend_i32_u(v216)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 8))) = base.I64_extend_i32_u(v207 - v216*v215)
	v224 = m.G0
	v226 = v224 - v212
	m.G0 = v226
	if v213 != 0 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	v255 = v24 - int32(1)
	if v255 != 0 {
		v24 = v255
		goto L12
	} else {
		goto L82
	}
L75:
	;
	v248 = int32(16)
	m.G0 = v226 + v248
	m.G0 = v213 + v248
	goto L74
L76:
	;
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 8)))
	if base.Ui64(int64(1000000)) <= base.Ui64(v228) {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	v245 = F_pselect(m, int32(0))
	mBase = m.M
	goto L75
L79:
	;
	v231 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = int32(28)
	goto L75
L80:
	;
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 4))) = int32(0)
	v237 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 8))) = v237
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 8, 4))) = base.I32_wrap_i64(v228) * int32(1000)
	v243 = F_pselect(m, v226)
	mBase = m.M
	goto L75
L82:
	;
	goto L13
}
func F__ZN3THD27binlog_start_trans_and_stmtEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int64
	_ = v146
	var v149 int32
	_ = v149
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v4<<(uint(int32(5))%32))), 7552, 4)))
	if v8 != 0 {
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 488, 8)))
		if v9 != int64(-1) {
			return
		} else {
			v12 = F__ZN3THD21binlog_setup_trx_dataEv(m, l0)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 376, 4)))
				if v18 == int32(2) {
					v21 = int32(40)
				} else {
					v21 = int32(16)
				}
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(272)+v21)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 300, 4)))
				v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 272, 8)))
				v28 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 528, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 488, 8))) = base.I64_extend_i32_s(v23-v24) + (v27 - v28)
				v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
				if v32&int32(24) != 0 {
					v36 = int32(27468872)
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
					v41 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v40 | v41
					v45 = v39 + int32(4)
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))))
					if v46 != v41 {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v40 | int32(8193)
					}
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
					v59 = l0 + v56<<(uint(int32(5))%32)
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(12))), 7560, 4)))
					if v63 != 0 {
					} else {
						v65 = v59 + int32(7568)
						v66 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 1))) = uint8(v66)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v36
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v69
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = v65
						v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 40, 4)))
						v76 = v72 | base.B2i32(v73 == v66)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v76)
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 44, 4)))
						if v79 == int32(-1) {
							v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 68, 8))) = v82
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395832, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4))) = v85
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 56, 8))) = int64(7235411361152596301)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 52, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 44, 8))) = int64(85899345921)
						} else {
						}
					}
				} else {
				}
				v100 = int32(27468872)
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
				v117 = v103 + int32(20)
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
				v123 = l0 + v120<<(uint(int32(5))%32)
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(0))), 7560, 4)))
				if v127 != 0 {
				} else {
					v129 = v123 + int32(7556)
					v130 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 1))) = uint8(v130)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4))) = v100
					v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v133
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v129
					v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 40, 4)))
					v140 = v136 | base.B2i32(v137 == v130)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v140)
					v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 44, 4)))
					if v143 == int32(-1) {
						v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 68, 8))) = v146
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395832, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 64, 4))) = v149
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 56, 8))) = int64(7235411361152596301)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 52, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 44, 8))) = int64(85899345921)
					} else {
					}
				}
				v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
				v167 = l0 + v164<<(uint(int32(5))%32)
				v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 7564, 1))))
				v170 = v168 | int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 7564, 1))) = uint8(v170)
				return
			}
		}
	} else {
		v12 = F__ZN3THD21binlog_setup_trx_dataEv(m, l0)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 376, 4)))
			if v18 == int32(2) {
				v21 = int32(40)
			} else {
				v21 = int32(16)
			}
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(272)+v21)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 300, 4)))
			v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 272, 8)))
			v28 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 528, 4))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 488, 8))) = base.I64_extend_i32_s(v23-v24) + (v27 - v28)
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
			if v32&int32(24) != 0 {
				v36 = int32(27468872)
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
				v41 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v40 | v41
				v45 = v39 + int32(4)
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10360, 1))))
				if v46 != v41 {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v40 | int32(8193)
				}
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
				v59 = l0 + v56<<(uint(int32(5))%32)
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(12))), 7560, 4)))
				if v63 != 0 {
				} else {
					v65 = v59 + int32(7568)
					v66 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 1))) = uint8(v66)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v36
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v69
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = v65
					v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 40, 4)))
					v76 = v72 | base.B2i32(v73 == v66)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v76)
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 44, 4)))
					if v79 == int32(-1) {
						v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 68, 8))) = v82
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395832, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 64, 4))) = v85
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 56, 8))) = int64(7235411361152596301)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 52, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 44, 8))) = int64(85899345921)
					} else {
					}
				}
			} else {
			}
			v100 = int32(27468872)
			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
			v117 = v103 + int32(20)
			v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
			v123 = l0 + v120<<(uint(int32(5))%32)
			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(0))), 7560, 4)))
			if v127 != 0 {
			} else {
				v129 = v123 + int32(7556)
				v130 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 1))) = uint8(v130)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4))) = v100
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v133
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v129
				v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
				v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 40, 4)))
				v140 = v136 | base.B2i32(v137 == v130)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v140)
				v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
				v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 44, 4)))
				if v143 == int32(-1) {
					v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 68, 8))) = v146
					v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395832, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 64, 4))) = v149
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 56, 8))) = int64(7235411361152596301)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 52, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 44, 8))) = int64(85899345921)
				} else {
				}
			}
			v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
			v167 = l0 + v164<<(uint(int32(5))%32)
			v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 7564, 1))))
			v170 = v168 | int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 7564, 1))) = uint8(v170)
			return
		}
	}
}
func F__ZN3THD29inc_status_created_tmp_tablesEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10228, 4)))
	v3 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10228, 4))) = v2 + v3
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10220, 4))) = v6 | int32(512)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3488, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3488, 4))) = v10 + v3
	return
}
func F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 1))))
	if v6&int32(4) == int32(0) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32, int32, int32) int32)(m, v5, l0, l2)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 != 0 {
				v48 = int32(0)
				return v48
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v18 = v17
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 680, 4)))
				v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, v18, l0, l2)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 1))))
					if v24&int32(4) == int32(0) {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 4)))
						v31 = m.T0[v30].(func(*base.Module, int32, int32, int32) int32)(m, v23, l0, v21)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							if v31 != 0 {
								v48 = int32(0)
								return v48
							} else {
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
								if v33 == int32(0) {
									v48 = int32(0)
									return v48
								} else {
									v36 = v33
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 264, 4)))
									v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v36, l1, int32(0))
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										return int32(0)
									} else {
										if v40 == int32(0) {
											v48 = v36
										} else {
											v48 = int32(0)
										}
										return v48
									}
								}
							}
						}
					} else {
						v36 = v23
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 264, 4)))
						v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v36, l1, int32(0))
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							if v40 == int32(0) {
								v48 = v36
							} else {
								v48 = int32(0)
							}
							return v48
						}
					}
				}
			}
		}
	} else {
		v18 = v5
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 680, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, v18, l0, l2)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 68, 1))))
			if v24&int32(4) == int32(0) {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 4)))
				v31 = m.T0[v30].(func(*base.Module, int32, int32, int32) int32)(m, v23, l0, v21)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					if v31 != 0 {
						v48 = int32(0)
						return v48
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
						if v33 == int32(0) {
							v48 = int32(0)
							return v48
						} else {
							v36 = v33
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 264, 4)))
							v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v36, l1, int32(0))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return int32(0)
							} else {
								if v40 == int32(0) {
									v48 = v36
								} else {
									v48 = int32(0)
								}
								return v48
							}
						}
					}
				}
			} else {
				v36 = v23
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 264, 4)))
				v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v36, l1, int32(0))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					if v40 == int32(0) {
						v48 = v36
					} else {
						v48 = int32(0)
					}
					return v48
				}
			}
		}
	}
}
func F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7190, 1))))
	if v3 != 0 {
	} else {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 636, 4)))
		if v5 != int32(1) {
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 369, 1))))
			if v9 != int32(1) {
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 552, 4)))
				if v12 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 636, 4))) = int32(2)
				}
			}
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 376, 8))) = int64(0)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v21 = F__ZN7handler8ha_resetEv(m, v20)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 340, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32, int32) int32)(m, v23, int32(46))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 552, 4))) = int32(13)
			return
		}
	}
}
func F__ZN3THD37push_warning_wrong_or_truncated_valueEN21Sql_state_errno_level18enum_warning_levelEbPKcS3_S3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	v11 = m.G0
	v13 = v11 - int32(576)
	m.G0 = v13
	if l6 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1464, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 688, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(48))), 0, 4))) = l6
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(52))), 0, 4))) = v23
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = l3
		if l4 != 0 {
			v33 = l4
		} else {
			v33 = int32(8951523)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = v33
		if l5 != 0 {
			v36 = l5
		} else {
			v36 = int32(8951523)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4))) = v36
		v44 = m.T0[v17].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v13-int32(-64), int32(512), v20, v13+int32(32))
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			return
		} else {
			F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(1), int32(1292), v13-int32(-64))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return
			} else {
				m.G0 = v13 + int32(576)
				return
			}
		}
	} else {
		if l1 != 0 {
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 4)))
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2100, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = l3
			v64 = m.T0[v54].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v13-int32(-64), int32(512), v57, v13)
			mBase = m.M
			v65 = m.ExcPending
			if v65 != 0 {
				return
			} else {
				F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(1), int32(1292), v13-int32(-64))
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return
				} else {
					m.G0 = v13 + int32(576)
					return
				}
			}
		} else {
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 4)))
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 1168, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = l3
			v86 = m.T0[v74].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v13-int32(-64), int32(512), v77, v13+int32(16))
			mBase = m.M
			v87 = m.ExcPending
			if v87 != 0 {
				return
			} else {
				F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(1), int32(1292), v13-int32(-64))
				mBase = m.M
				v93 = m.ExcPending
				if v93 != 0 {
					return
				} else {
					m.G0 = v13 + int32(576)
					return
				}
			}
		}
	}
}
func F__ZN3THD44charset_collation_context_create_table_in_dbEPKc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v4 = F__Z24get_default_db_collationP3THDPKc(m, l1, l2)
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v4
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(base.B2i32(v8&int32(32) == int32(0)))
		return
	}
}
func F__ZN3fmt3v1212format_facetINSt3__26localeEED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16599984)
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v8 == int32(0) {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v12 == int32(0) {
			} else {
				v16 = F_malloc_usable_size(m, v8)
				mBase = m.M
				v19 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v16))
			}
		}
		F_dlfree(m, v8)
		mBase = m.M
	} else {
	}
	v21 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 31, 1))))
	if v21 < int32(0) {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		if v25 == int32(0) {
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v29 == int32(0) {
			} else {
				v33 = F_malloc_usable_size(m, v25)
				mBase = m.M
				v36 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v33))
			}
		}
		F_dlfree(m, v25)
		mBase = m.M
	} else {
	}
	v38 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
	if v38 < int32(0) {
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v42 == int32(0) {
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v46 == int32(0) {
			} else {
				v50 = F_malloc_usable_size(m, v42)
				mBase = m.M
				v53 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v50))
			}
		}
		F_dlfree(m, v42)
		mBase = m.M
	} else {
	}
	return l0
}
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_15write_nonfiniteIcS5_EET0_S7_bNS0_12format_specsENS0_4signEEUlS5_E_EET1_SC_RKS8_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v270 int32
	_ = v270
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	v6 = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v18 = v17 - l3
	if base.Ui32(v18) <= base.Ui32(v17) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = v18
	goto L3
L2:
	;
	v21 = v6
	goto L3
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v25 = int32(7)
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v22)>>(uint(int32(3))%32))&v25)), 16598867, 1))))
	v28 = int32(base.Ui32(v21) >> (uint(v27) % 32))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v36 = v29 + l2 + int32(base.Ui32(v22)>>(uint(int32(15))%32))&v25*v21
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v37) < base.Ui32(v36) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v39].(func(*base.Module, int32, int32))(m, l0, v36)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	if v28 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	return
L8:
	;
	goto L6
L9:
	;
	v42 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, l0, v28, l1)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v44 = l0
	goto L11
L11:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v45 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v44 = v42
	goto L11
L13:
	;
	v49 = int32(base.Ui32(int32(539700480)) >> (uint(v45<<(uint(int32(3))%32)) % 32))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v52 = v50 + int32(1)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	if base.Ui32(v53) < base.Ui32(v52) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v79 = v71
	v81 = v6
	goto L20
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	m.T0[v55].(func(*base.Module, int32, int32))(m, v44, v52)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L7
	} else {
		goto L19
	}
L17:
	;
	v61 = v50
	v62 = v52
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v61)), 0, 1))) = uint8(v49)
	goto L15
L19:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v61 = v58
	v62 = v58 + int32(1)
	goto L18
L20:
	;
	v90 = int32(3) - v81
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	if base.Ui32(v91-v79) < base.Ui32(v90) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v28 != v21 {
		goto L51
	} else {
		goto L52
	}
L22:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	m.T0[v95].(func(*base.Module, int32, int32))(m, v44, v90+v79)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L7
	} else {
		goto L25
	}
L23:
	;
	v104 = v90
	v105 = v79
	goto L24
L24:
	;
	if v104 != 0 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v100 = v98 - v99
	if base.Ui32(v90) < base.Ui32(v100) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v102 = v90
	goto L28
L27:
	;
	v102 = v100
	goto L28
L28:
	;
	v104 = v102
	v105 = v99
	goto L24
L29:
	;
	v106 = v81 + v72
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v108 = v107 + v105
	v109 = int32(0)
	if base.Ui32(v104) < base.Ui32(int32(16)) {
		v156 = v109
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v287 = v105
	goto L31
L31:
	;
	v288 = v287 + v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v288
	v290 = v104 + v81
	if v290 != int32(3) {
		v79 = v288
		v81 = v290
		goto L20
	} else {
		goto L50
	}
L32:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v287 = v270
	goto L31
L33:
	;
	v163 = v104 & int32(3)
	if v163 != 0 {
		goto L40
	} else {
		goto L41
	}
L34:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v81+v72-(v105+v107)) {
		v156 = v109
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v118 = v104 & int32(-16)
	v122 = v108
	v123 = v106
	v133 = v118
	goto L36
L36:
	;
	v135 = int32(0)
	base.Simd_p_fx0(m, v123, v122)
	v139 = int32(16)
	v144 = v133 - v139
	if v144 != 0 {
		v122 = v122 + v139
		v123 = v123 + v139
		v133 = v144
		goto L36
	} else {
		goto L38
	}
L37:
	;
	if v104 == v118 {
		goto L32
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	v156 = v118
	goto L33
L40:
	;
	v167 = v156
	v168 = v163
	goto L43
L41:
	;
	v191 = v156
	goto L42
L42:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v156-v104) {
		goto L32
	} else {
		goto L46
	}
L43:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v167)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v108)), 0, 1))) = uint8(v182)
	v184 = int32(1)
	v185 = v167 + v184
	v187 = v168 - v184
	if v187 != 0 {
		v167 = v185
		v168 = v187
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v191 = v185
	goto L42
L45:
	;
	goto L44
L46:
	;
	v214 = v104 - v191
	v215 = v72 + (v191 + v81)
	v216 = v107 + (v191 + v105)
	goto L47
L47:
	;
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))) = uint8(v228)
	v230 = int32(1)
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v230)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v230)), 0, 1))) = uint8(v234)
	v236 = int32(2)
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v236)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v236)), 0, 1))) = uint8(v240)
	v242 = int32(3)
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v242)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v242)), 0, 1))) = uint8(v246)
	v248 = int32(4)
	v253 = v214 - v248
	if v253 != 0 {
		v214 = v253
		v215 = v215 + v248
		v216 = v216 + v248
		goto L47
	} else {
		goto L49
	}
L48:
	;
	goto L32
L49:
	;
	goto L48
L50:
	;
	goto L21
L51:
	;
	v294 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v44, v21-v28, l1)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L7
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	return
L54:
	;
	goto L53
}
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v17 = v16 - l3
	if base.Ui32(v17) <= base.Ui32(v16) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = v17
	goto L3
L2:
	;
	v20 = int32(0)
	goto L3
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = int32(7)
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v21)>>(uint(int32(3))%32))&v24)), 16600054, 1))))
	v27 = int32(base.Ui32(v20) >> (uint(v26) % 32))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v35 = v28 + l2 + int32(base.Ui32(v21)>>(uint(int32(15))%32))&v24*v20
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v36) < base.Ui32(v35) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v38].(func(*base.Module, int32, int32))(m, l0, v35)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	if v27 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	return
L8:
	;
	goto L6
L9:
	;
	v41 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, l0, v27, l1)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v43 = l0
	goto L11
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v47 = v45 & int32(16777215)
	if v47 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v43 = v41
	goto L11
L13:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v114
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v114
	v118 = F__ZNK3fmt3v126detail14digit_groupingIcE5applyINS0_14basic_appenderIcEEcEET_S7_NS0_17basic_string_viewIT0_EE(m, v116, v43, v14)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L7
	} else {
		goto L29
	}
L14:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v52 = v50 + int32(1)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	if base.Ui32(v53) < base.Ui32(v52) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
	m.T0[v55].(func(*base.Module, int32, int32))(m, v43, v52)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L7
	} else {
		goto L18
	}
L16:
	;
	v61 = v50
	v62 = v52
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v61)), 0, 1))) = uint8(v45)
	v68 = int32(base.Ui32(v47) >> (uint(int32(8)) % 32))
	if v68 == int32(0) {
		goto L13
	} else {
		goto L19
	}
L18:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v61 = v58
	v62 = v58 + int32(1)
	goto L17
L19:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v73 = v71 + int32(1)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	if base.Ui32(v74) < base.Ui32(v73) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
	m.T0[v76].(func(*base.Module, int32, int32))(m, v43, v73)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L7
	} else {
		goto L23
	}
L21:
	;
	v82 = v71
	v83 = v73
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v83
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v82)), 0, 1))) = uint8(v68)
	v89 = int32(base.Ui32(v47) >> (uint(int32(16)) % 32))
	if v89 == int32(0) {
		goto L13
	} else {
		goto L24
	}
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v82 = v79
	v83 = v79 + int32(1)
	goto L22
L24:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v94 = v92 + int32(1)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	if base.Ui32(v95) < base.Ui32(v94) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
	m.T0[v97].(func(*base.Module, int32, int32))(m, v43, v94)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L7
	} else {
		goto L28
	}
L26:
	;
	v103 = v92
	v104 = v94
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v104
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v103)), 0, 1))) = uint8(v89)
	goto L13
L28:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v103 = v100
	v104 = v100 + int32(1)
	goto L27
L29:
	;
	if v27 != v20 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v122 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v118, v20-v27, l1)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L7
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	m.G0 = v14 + int32(16)
	return
L33:
	;
	goto L32
}
func F__ZN3fmt3v126detail14write_exponentIcNS0_14basic_appenderIcEEEET0_iS5_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v10 = v8 + int32(1)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if l0 < int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.Ui32(int32(100)) <= base.Ui32(v46) {
		goto L14
	} else {
		goto L15
	}
L2:
	;
	if base.Ui32(v11) < base.Ui32(v10) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if base.Ui32(v11) < base.Ui32(v10) {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	m.T0[v15].(func(*base.Module, int32, int32))(m, l1, v10)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v23 = v8
	v24 = v10
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v23)), 0, 1))) = uint8(v28)
	v46 = int32(0) - l0
	goto L1
L8:
	;
	return int32(0)
L9:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v23 = v20
	v24 = v20 + int32(1)
	goto L7
L10:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	m.T0[v33].(func(*base.Module, int32, int32))(m, l1, v10)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L8
	} else {
		goto L13
	}
L11:
	;
	v39 = v8
	v40 = v10
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v40
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v44 = int32(43)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v39)), 0, 1))) = uint8(v44)
	v46 = l0
	goto L1
L13:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v39 = v36
	v40 = v36 + int32(1)
	goto L12
L14:
	;
	v51 = base.I32_div_u_s(v46, int32(100))
	v53 = v51 << (uint(int32(1)) % 32)
	if base.Ui32(int32(1000)) <= base.Ui32(v46) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v107 = v46
	goto L16
L16:
	;
	v108 = int32(1)
	v109 = v107 << (uint(v108) % 32)
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16599538, 1))))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v113 = v111 + v108
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v114) < base.Ui32(v113) {
		goto L28
	} else {
		goto L29
	}
L17:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(16599538))), 0, 1))))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v61 = v59 + int32(1)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v62) < base.Ui32(v61) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(16599539))), 0, 1))))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v84 = v82 + int32(1)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v85) < base.Ui32(v84) {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	m.T0[v64].(func(*base.Module, int32, int32))(m, l1, v61)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L8
	} else {
		goto L23
	}
L21:
	;
	v70 = v59
	v71 = v61
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v71
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v70)), 0, 1))) = uint8(v58)
	goto L19
L23:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v70 = v67
	v71 = v67 + int32(1)
	goto L22
L24:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	m.T0[v87].(func(*base.Module, int32, int32))(m, l1, v84)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L8
	} else {
		goto L27
	}
L25:
	;
	v93 = v82
	v94 = v84
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v94
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v93)), 0, 1))) = uint8(v81)
	v107 = v46 - v51*int32(100)
	goto L16
L27:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v93 = v90
	v94 = v90 + int32(1)
	goto L26
L28:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	m.T0[v116].(func(*base.Module, int32, int32))(m, l1, v113)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L8
	} else {
		goto L31
	}
L29:
	;
	v122 = v111
	v123 = v113
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v123
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v122)), 0, 1))) = uint8(v110)
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(16599539))), 0, 1))))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v133 = v131 + int32(1)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v134) < base.Ui32(v133) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v122 = v119
	v123 = v119 + int32(1)
	goto L30
L32:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	m.T0[v136].(func(*base.Module, int32, int32))(m, l1, v133)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L8
	} else {
		goto L35
	}
L33:
	;
	v142 = v131
	v143 = v133
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v143
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v142)), 0, 1))) = uint8(v130)
	return l1
L35:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v142 = v139
	v143 = v139 + int32(1)
	goto L34
}
func F__ZN3fmt3v126detail15write_codepointILm2EcZNS1_5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SB_NS0_17basic_string_viewIS8_EERKNS0_12format_specsEE23bounded_output_iteratorEET1_SI_cj(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int64
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v14 == int32(0) {
		v65 = int32(12336)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v65)
		v73 = l2
		v74 = v12 + int32(14) | int32(1)
		for {
			v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73&int32(15))), 8609820, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v82)
			v87 = int32(base.Ui32(v73) >> (uint(int32(4)) % 32))
			if v87 != 0 {
				v73 = v87
				v74 = v74 - int32(1)
				continue
			} else {
				break
			}
			break
		}
		v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		v89 = base.I32_wrap_i64(v88)
		v90 = int32(0)
		v92 = int64(base.Ui64(v88) >> (uint(int64(32)) % 64))
		if v92 == int64(0) {
			v137 = v90
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
			m.G0 = v12 + int32(16)
			return
		} else {
			v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 1))))
			v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
			v98 = v96 + int32(1)
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
			if base.Ui32(v99) < base.Ui32(v98) {
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
				m.T0[v101].(func(*base.Module, int32, int32))(m, v89, v98)
				mBase = m.M
				v103 = m.ExcPending
				if v103 != 0 {
					return
				} else {
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
					v107 = v104
					v108 = v104 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
					if v92 == int64(1) {
						v137 = v90
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
						m.G0 = v12 + int32(16)
						return
					} else {
						v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
						v119 = v117 + int32(1)
						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
						if base.Ui32(v120) < base.Ui32(v119) {
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
							m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
							mBase = m.M
							v124 = m.ExcPending
							if v124 != 0 {
								return
							} else {
								v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
								v128 = v125
								v129 = v125 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
								v137 = base.I32_wrap_i64(v92) - int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
								m.G0 = v12 + int32(16)
								return
							}
						} else {
							v128 = v117
							v129 = v119
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
							v137 = base.I32_wrap_i64(v92) - int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
							m.G0 = v12 + int32(16)
							return
						}
					}
				}
			} else {
				v107 = v96
				v108 = v98
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
				if v92 == int64(1) {
					v137 = v90
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
					m.G0 = v12 + int32(16)
					return
				} else {
					v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
					v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
					v119 = v117 + int32(1)
					v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
					if base.Ui32(v120) < base.Ui32(v119) {
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
						m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
						mBase = m.M
						v124 = m.ExcPending
						if v124 != 0 {
							return
						} else {
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
							v128 = v125
							v129 = v125 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
							v137 = base.I32_wrap_i64(v92) - int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
							m.G0 = v12 + int32(16)
							return
						}
					} else {
						v128 = v117
						v129 = v119
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
						v137 = base.I32_wrap_i64(v92) - int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
						m.G0 = v12 + int32(16)
						return
					}
				}
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
		v20 = v18 + int32(1)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
		if base.Ui32(v21) < base.Ui32(v20) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
			m.T0[v23].(func(*base.Module, int32, int32))(m, v17, v20)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
				v29 = v26 + int32(1)
				v30 = v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v29
				v33 = v14 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v33
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v37 = int32(92)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v30)), 0, 1))) = uint8(v37)
				if v33 == int32(0) {
					v65 = int32(12336)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v65)
					v73 = l2
					v74 = v12 + int32(14) | int32(1)
					for {
						v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73&int32(15))), 8609820, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v82)
						v87 = int32(base.Ui32(v73) >> (uint(int32(4)) % 32))
						if v87 != 0 {
							v73 = v87
							v74 = v74 - int32(1)
							continue
						} else {
							break
						}
						break
					}
					v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					v89 = base.I32_wrap_i64(v88)
					v90 = int32(0)
					v92 = int64(base.Ui64(v88) >> (uint(int64(32)) % 64))
					if v92 == int64(0) {
						v137 = v90
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
						m.G0 = v12 + int32(16)
						return
					} else {
						v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 1))))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
						v98 = v96 + int32(1)
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
						if base.Ui32(v99) < base.Ui32(v98) {
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
							m.T0[v101].(func(*base.Module, int32, int32))(m, v89, v98)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return
							} else {
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
								v107 = v104
								v108 = v104 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
								if v92 == int64(1) {
									v137 = v90
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
									m.G0 = v12 + int32(16)
									return
								} else {
									v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
									v119 = v117 + int32(1)
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
									if base.Ui32(v120) < base.Ui32(v119) {
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
										m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
										mBase = m.M
										v124 = m.ExcPending
										if v124 != 0 {
											return
										} else {
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
											v128 = v125
											v129 = v125 + int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
											v137 = base.I32_wrap_i64(v92) - int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
											m.G0 = v12 + int32(16)
											return
										}
									} else {
										v128 = v117
										v129 = v119
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
										v137 = base.I32_wrap_i64(v92) - int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
										m.G0 = v12 + int32(16)
										return
									}
								}
							}
						} else {
							v107 = v96
							v108 = v98
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
							if v92 == int64(1) {
								v137 = v90
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
								m.G0 = v12 + int32(16)
								return
							} else {
								v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
								v119 = v117 + int32(1)
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
								if base.Ui32(v120) < base.Ui32(v119) {
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
									m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
									mBase = m.M
									v124 = m.ExcPending
									if v124 != 0 {
										return
									} else {
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
										v128 = v125
										v129 = v125 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
										v137 = base.I32_wrap_i64(v92) - int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
										m.G0 = v12 + int32(16)
										return
									}
								} else {
									v128 = v117
									v129 = v119
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
									v137 = base.I32_wrap_i64(v92) - int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
									m.G0 = v12 + int32(16)
									return
								}
							}
						}
					}
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
					v43 = v41 + int32(1)
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
					if base.Ui32(v44) < base.Ui32(v43) {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
						m.T0[v46].(func(*base.Module, int32, int32))(m, v17, v43)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return
						} else {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
							v52 = v49
							v53 = v49 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v53
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v14 - int32(2)
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							v60 = int32(120)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v52)), 0, 1))) = uint8(v60)
							v65 = int32(12336)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v65)
							v73 = l2
							v74 = v12 + int32(14) | int32(1)
							for {
								v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73&int32(15))), 8609820, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v82)
								v87 = int32(base.Ui32(v73) >> (uint(int32(4)) % 32))
								if v87 != 0 {
									v73 = v87
									v74 = v74 - int32(1)
									continue
								} else {
									break
								}
								break
							}
							v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
							v89 = base.I32_wrap_i64(v88)
							v90 = int32(0)
							v92 = int64(base.Ui64(v88) >> (uint(int64(32)) % 64))
							if v92 == int64(0) {
								v137 = v90
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
								m.G0 = v12 + int32(16)
								return
							} else {
								v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 1))))
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
								v98 = v96 + int32(1)
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
								if base.Ui32(v99) < base.Ui32(v98) {
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
									m.T0[v101].(func(*base.Module, int32, int32))(m, v89, v98)
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										return
									} else {
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
										v107 = v104
										v108 = v104 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
										if v92 == int64(1) {
											v137 = v90
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
											m.G0 = v12 + int32(16)
											return
										} else {
											v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
											v119 = v117 + int32(1)
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
											if base.Ui32(v120) < base.Ui32(v119) {
												v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
												m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
												mBase = m.M
												v124 = m.ExcPending
												if v124 != 0 {
													return
												} else {
													v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
													v128 = v125
													v129 = v125 + int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
													v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
													v137 = base.I32_wrap_i64(v92) - int32(2)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
													m.G0 = v12 + int32(16)
													return
												}
											} else {
												v128 = v117
												v129 = v119
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
												v137 = base.I32_wrap_i64(v92) - int32(2)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
												m.G0 = v12 + int32(16)
												return
											}
										}
									}
								} else {
									v107 = v96
									v108 = v98
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
									if v92 == int64(1) {
										v137 = v90
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
										m.G0 = v12 + int32(16)
										return
									} else {
										v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
										v119 = v117 + int32(1)
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
										if base.Ui32(v120) < base.Ui32(v119) {
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
											m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
												return
											} else {
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
												v128 = v125
												v129 = v125 + int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
												v137 = base.I32_wrap_i64(v92) - int32(2)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
												m.G0 = v12 + int32(16)
												return
											}
										} else {
											v128 = v117
											v129 = v119
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
											v137 = base.I32_wrap_i64(v92) - int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
											m.G0 = v12 + int32(16)
											return
										}
									}
								}
							}
						}
					} else {
						v52 = v41
						v53 = v43
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v53
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v14 - int32(2)
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
						v60 = int32(120)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v52)), 0, 1))) = uint8(v60)
						v65 = int32(12336)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v65)
						v73 = l2
						v74 = v12 + int32(14) | int32(1)
						for {
							v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73&int32(15))), 8609820, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v82)
							v87 = int32(base.Ui32(v73) >> (uint(int32(4)) % 32))
							if v87 != 0 {
								v73 = v87
								v74 = v74 - int32(1)
								continue
							} else {
								break
							}
							break
						}
						v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
						v89 = base.I32_wrap_i64(v88)
						v90 = int32(0)
						v92 = int64(base.Ui64(v88) >> (uint(int64(32)) % 64))
						if v92 == int64(0) {
							v137 = v90
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
							m.G0 = v12 + int32(16)
							return
						} else {
							v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 1))))
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
							v98 = v96 + int32(1)
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
							if base.Ui32(v99) < base.Ui32(v98) {
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
								m.T0[v101].(func(*base.Module, int32, int32))(m, v89, v98)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return
								} else {
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
									v107 = v104
									v108 = v104 + int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
									if v92 == int64(1) {
										v137 = v90
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
										m.G0 = v12 + int32(16)
										return
									} else {
										v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
										v119 = v117 + int32(1)
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
										if base.Ui32(v120) < base.Ui32(v119) {
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
											m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
												return
											} else {
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
												v128 = v125
												v129 = v125 + int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
												v137 = base.I32_wrap_i64(v92) - int32(2)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
												m.G0 = v12 + int32(16)
												return
											}
										} else {
											v128 = v117
											v129 = v119
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
											v137 = base.I32_wrap_i64(v92) - int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
											m.G0 = v12 + int32(16)
											return
										}
									}
								}
							} else {
								v107 = v96
								v108 = v98
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
								if v92 == int64(1) {
									v137 = v90
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
									m.G0 = v12 + int32(16)
									return
								} else {
									v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
									v119 = v117 + int32(1)
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
									if base.Ui32(v120) < base.Ui32(v119) {
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
										m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
										mBase = m.M
										v124 = m.ExcPending
										if v124 != 0 {
											return
										} else {
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
											v128 = v125
											v129 = v125 + int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
											v137 = base.I32_wrap_i64(v92) - int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
											m.G0 = v12 + int32(16)
											return
										}
									} else {
										v128 = v117
										v129 = v119
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
										v137 = base.I32_wrap_i64(v92) - int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
										m.G0 = v12 + int32(16)
										return
									}
								}
							}
						}
					}
				}
			}
		} else {
			v29 = v20
			v30 = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v29
			v33 = v14 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v37 = int32(92)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v30)), 0, 1))) = uint8(v37)
			if v33 == int32(0) {
				v65 = int32(12336)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v65)
				v73 = l2
				v74 = v12 + int32(14) | int32(1)
				for {
					v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73&int32(15))), 8609820, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v82)
					v87 = int32(base.Ui32(v73) >> (uint(int32(4)) % 32))
					if v87 != 0 {
						v73 = v87
						v74 = v74 - int32(1)
						continue
					} else {
						break
					}
					break
				}
				v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				v89 = base.I32_wrap_i64(v88)
				v90 = int32(0)
				v92 = int64(base.Ui64(v88) >> (uint(int64(32)) % 64))
				if v92 == int64(0) {
					v137 = v90
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
					m.G0 = v12 + int32(16)
					return
				} else {
					v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 1))))
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
					v98 = v96 + int32(1)
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
					if base.Ui32(v99) < base.Ui32(v98) {
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
						m.T0[v101].(func(*base.Module, int32, int32))(m, v89, v98)
						mBase = m.M
						v103 = m.ExcPending
						if v103 != 0 {
							return
						} else {
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
							v107 = v104
							v108 = v104 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
							if v92 == int64(1) {
								v137 = v90
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
								m.G0 = v12 + int32(16)
								return
							} else {
								v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
								v119 = v117 + int32(1)
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
								if base.Ui32(v120) < base.Ui32(v119) {
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
									m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
									mBase = m.M
									v124 = m.ExcPending
									if v124 != 0 {
										return
									} else {
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
										v128 = v125
										v129 = v125 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
										v137 = base.I32_wrap_i64(v92) - int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
										m.G0 = v12 + int32(16)
										return
									}
								} else {
									v128 = v117
									v129 = v119
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
									v137 = base.I32_wrap_i64(v92) - int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
									m.G0 = v12 + int32(16)
									return
								}
							}
						}
					} else {
						v107 = v96
						v108 = v98
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
						if v92 == int64(1) {
							v137 = v90
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
							m.G0 = v12 + int32(16)
							return
						} else {
							v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
							v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
							v119 = v117 + int32(1)
							v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
							if base.Ui32(v120) < base.Ui32(v119) {
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
								m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
								mBase = m.M
								v124 = m.ExcPending
								if v124 != 0 {
									return
								} else {
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
									v128 = v125
									v129 = v125 + int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
									v137 = base.I32_wrap_i64(v92) - int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
									m.G0 = v12 + int32(16)
									return
								}
							} else {
								v128 = v117
								v129 = v119
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
								v137 = base.I32_wrap_i64(v92) - int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
								m.G0 = v12 + int32(16)
								return
							}
						}
					}
				}
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
				v43 = v41 + int32(1)
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
				if base.Ui32(v44) < base.Ui32(v43) {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
					m.T0[v46].(func(*base.Module, int32, int32))(m, v17, v43)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
						v52 = v49
						v53 = v49 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v53
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v14 - int32(2)
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
						v60 = int32(120)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v52)), 0, 1))) = uint8(v60)
						v65 = int32(12336)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v65)
						v73 = l2
						v74 = v12 + int32(14) | int32(1)
						for {
							v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73&int32(15))), 8609820, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v82)
							v87 = int32(base.Ui32(v73) >> (uint(int32(4)) % 32))
							if v87 != 0 {
								v73 = v87
								v74 = v74 - int32(1)
								continue
							} else {
								break
							}
							break
						}
						v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
						v89 = base.I32_wrap_i64(v88)
						v90 = int32(0)
						v92 = int64(base.Ui64(v88) >> (uint(int64(32)) % 64))
						if v92 == int64(0) {
							v137 = v90
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
							m.G0 = v12 + int32(16)
							return
						} else {
							v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 1))))
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
							v98 = v96 + int32(1)
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
							if base.Ui32(v99) < base.Ui32(v98) {
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
								m.T0[v101].(func(*base.Module, int32, int32))(m, v89, v98)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return
								} else {
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
									v107 = v104
									v108 = v104 + int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
									if v92 == int64(1) {
										v137 = v90
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
										m.G0 = v12 + int32(16)
										return
									} else {
										v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
										v119 = v117 + int32(1)
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
										if base.Ui32(v120) < base.Ui32(v119) {
											v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
											m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
												return
											} else {
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
												v128 = v125
												v129 = v125 + int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
												v137 = base.I32_wrap_i64(v92) - int32(2)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
												m.G0 = v12 + int32(16)
												return
											}
										} else {
											v128 = v117
											v129 = v119
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
											v137 = base.I32_wrap_i64(v92) - int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
											m.G0 = v12 + int32(16)
											return
										}
									}
								}
							} else {
								v107 = v96
								v108 = v98
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
								if v92 == int64(1) {
									v137 = v90
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
									m.G0 = v12 + int32(16)
									return
								} else {
									v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
									v119 = v117 + int32(1)
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
									if base.Ui32(v120) < base.Ui32(v119) {
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
										m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
										mBase = m.M
										v124 = m.ExcPending
										if v124 != 0 {
											return
										} else {
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
											v128 = v125
											v129 = v125 + int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
											v137 = base.I32_wrap_i64(v92) - int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
											m.G0 = v12 + int32(16)
											return
										}
									} else {
										v128 = v117
										v129 = v119
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
										v137 = base.I32_wrap_i64(v92) - int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
										m.G0 = v12 + int32(16)
										return
									}
								}
							}
						}
					}
				} else {
					v52 = v41
					v53 = v43
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v53
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v14 - int32(2)
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
					v60 = int32(120)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v52)), 0, 1))) = uint8(v60)
					v65 = int32(12336)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v65)
					v73 = l2
					v74 = v12 + int32(14) | int32(1)
					for {
						v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73&int32(15))), 8609820, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v82)
						v87 = int32(base.Ui32(v73) >> (uint(int32(4)) % 32))
						if v87 != 0 {
							v73 = v87
							v74 = v74 - int32(1)
							continue
						} else {
							break
						}
						break
					}
					v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					v89 = base.I32_wrap_i64(v88)
					v90 = int32(0)
					v92 = int64(base.Ui64(v88) >> (uint(int64(32)) % 64))
					if v92 == int64(0) {
						v137 = v90
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
						m.G0 = v12 + int32(16)
						return
					} else {
						v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 1))))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
						v98 = v96 + int32(1)
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
						if base.Ui32(v99) < base.Ui32(v98) {
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
							m.T0[v101].(func(*base.Module, int32, int32))(m, v89, v98)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return
							} else {
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
								v107 = v104
								v108 = v104 + int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
								if v92 == int64(1) {
									v137 = v90
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
									m.G0 = v12 + int32(16)
									return
								} else {
									v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
									v119 = v117 + int32(1)
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
									if base.Ui32(v120) < base.Ui32(v119) {
										v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
										m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
										mBase = m.M
										v124 = m.ExcPending
										if v124 != 0 {
											return
										} else {
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
											v128 = v125
											v129 = v125 + int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
											v137 = base.I32_wrap_i64(v92) - int32(2)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
											m.G0 = v12 + int32(16)
											return
										}
									} else {
										v128 = v117
										v129 = v119
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
										v137 = base.I32_wrap_i64(v92) - int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
										m.G0 = v12 + int32(16)
										return
									}
								}
							}
						} else {
							v107 = v96
							v108 = v98
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v108
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+v107)), 0, 1))) = uint8(v95)
							if v92 == int64(1) {
								v137 = v90
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
								m.G0 = v12 + int32(16)
								return
							} else {
								v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
								v119 = v117 + int32(1)
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
								if base.Ui32(v120) < base.Ui32(v119) {
									v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 4)))
									m.T0[v122].(func(*base.Module, int32, int32))(m, v89, v119)
									mBase = m.M
									v124 = m.ExcPending
									if v124 != 0 {
										return
									} else {
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
										v128 = v125
										v129 = v125 + int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
										v137 = base.I32_wrap_i64(v92) - int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
										m.G0 = v12 + int32(16)
										return
									}
								} else {
									v128 = v117
									v129 = v119
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4))) = v129
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v128)), 0, 1))) = uint8(v116)
									v137 = base.I32_wrap_i64(v92) - int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v137
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
									m.G0 = v12 + int32(16)
									return
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3fmt3v126detail16dynamic_arg_list10typed_nodeI6StringED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16598880)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16599004)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			if v22 != 0 {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
				m.T0[v26].(func(*base.Module, int32))(m, v22)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return
				} else {
					if l0 == int32(0) {
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v32 == int32(0) {
						} else {
							v36 = F_malloc_usable_size(m, l0)
							mBase = m.M
							v39 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v36))
						}
					}
					F_dlfree(m, l0)
					mBase = m.M
					return
				}
			} else {
				if l0 == int32(0) {
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v32 == int32(0) {
					} else {
						v36 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v39 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v36))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16599004)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
		if v22 != 0 {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
			m.T0[v26].(func(*base.Module, int32))(m, v22)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return
			} else {
				if l0 == int32(0) {
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v32 == int32(0) {
					} else {
						v36 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v39 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v36))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				return
			}
		} else {
			if l0 == int32(0) {
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v32 == int32(0) {
				} else {
					v36 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v39 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v36))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			return
		}
	}
}
func F__ZN3fmt3v126detail16write_escaped_cpINS0_14basic_appenderIcEEcEET_S5_RKNS1_18find_escape_resultIT0_EE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	switch v7 - int32(9) {
	case 0:
		goto L5
	case 1:
		goto L7
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29:
		goto L3
	case 4:
		goto L6
	case 25, 30:
		goto L2
	default:
		goto L4
	}
L1:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v329 = v327 + int32(1)
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v330) < base.Ui32(v329) {
		goto L97
	} else {
		goto L98
	}
L2:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v308 = v306 + int32(1)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v309) < base.Ui32(v308) {
		goto L93
	} else {
		goto L94
	}
L3:
	;
	if base.Ui32(v7) <= base.Ui32(int32(255)) {
		goto L22
	} else {
		goto L23
	}
L4:
	;
	if v7 == int32(92) {
		goto L2
	} else {
		goto L21
	}
L5:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v52 = v50 + int32(1)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v53) < base.Ui32(v52) {
		goto L17
	} else {
		goto L18
	}
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v33 = v31 + int32(1)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v34) < base.Ui32(v33) {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = v10 + int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v13) < base.Ui32(v12) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v15].(func(*base.Module, int32, int32))(m, l0, v12)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v23 = v10
	v24 = v12
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v23)), 0, 1))) = uint8(v28)
	v325 = int32(110)
	goto L1
L11:
	;
	return int32(0)
L12:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v23 = v20
	v24 = v20 + int32(1)
	goto L10
L13:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v36].(func(*base.Module, int32, int32))(m, l0, v33)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L11
	} else {
		goto L16
	}
L14:
	;
	v42 = v31
	v43 = v33
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v47 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v42)), 0, 1))) = uint8(v47)
	v325 = int32(114)
	goto L1
L16:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v42 = v39
	v43 = v39 + int32(1)
	goto L15
L17:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v55].(func(*base.Module, int32, int32))(m, l0, v52)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L11
	} else {
		goto L20
	}
L18:
	;
	v61 = v50
	v62 = v52
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v66 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v61)), 0, 1))) = uint8(v66)
	v325 = int32(116)
	goto L1
L20:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v61 = v58
	v62 = v58 + int32(1)
	goto L19
L21:
	;
	goto L3
L22:
	;
	v73 = F__ZN3fmt3v126detail15write_codepointILm2EcNS0_14basic_appenderIcEEEET1_S5_cj(m, l0, v7)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L11
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v7) <= base.Ui32(int32(65535)) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	return v73
L26:
	;
	v78 = m.G0
	v80 = v78 - int32(16)
	m.G0 = v80
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v84 = v82 + int32(1)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v85) < base.Ui32(v84) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	if base.Ui32(v7) <= base.Ui32(int32(1114111)) {
		goto L56
	} else {
		goto L57
	}
L29:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v87].(func(*base.Module, int32, int32))(m, l0, v84)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L11
	} else {
		goto L32
	}
L30:
	;
	v93 = v82
	v94 = v84
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v94
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v98 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v93)), 0, 1))) = uint8(v98)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v102 = v100 + int32(1)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v103) < base.Ui32(v102) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v93 = v90
	v94 = v90 + int32(1)
	goto L31
L33:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v105].(func(*base.Module, int32, int32))(m, l0, v102)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L11
	} else {
		goto L36
	}
L34:
	;
	v111 = v100
	v112 = v102
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v112
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v116 = int32(117)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v111)), 0, 1))) = uint8(v116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4))) = int32(808464432)
	v125 = v80 + int32(12) | int32(3)
	v126 = v7
	goto L37
L36:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v111 = v108
	v112 = v108 + int32(1)
	goto L35
L37:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126&int32(15))), 8609820, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v132)
	v137 = int32(base.Ui32(v126) >> (uint(int32(4)) % 32))
	if v137 != 0 {
		v125 = v125 - int32(1)
		v126 = v137
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v141 = v138
	v143 = int32(0)
	goto L40
L39:
	;
	goto L38
L40:
	;
	v147 = int32(4) - v143
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v148-v141) < base.Ui32(v147) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	m.G0 = v80 + int32(16)
	return l0
L42:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v152].(func(*base.Module, int32, int32))(m, l0, v141+v147)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L11
	} else {
		goto L45
	}
L43:
	;
	v160 = v141
	v161 = v147
	goto L44
L44:
	;
	if v161 != 0 {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v157 = v155 - v156
	if base.Ui32(v147) < base.Ui32(v157) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v159 = v147
	goto L48
L47:
	;
	v159 = v157
	goto L48
L48:
	;
	v160 = v156
	v161 = v159
	goto L44
L49:
	;
	if v161 != 0 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	v170 = v160
	goto L51
L51:
	;
	v171 = v170 + v161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v171
	v173 = v161 + v143
	if v173 != int32(4) {
		v141 = v171
		v143 = v173
		goto L40
	} else {
		goto L55
	}
L52:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	base.MemoryCopy(m, v163+v160, v80+int32(12)+v143, v161)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v170 = v169
	goto L51
L55:
	;
	goto L41
L56:
	;
	v182 = m.G0
	v184 = v182 - int32(16)
	m.G0 = v184
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v188 = v186 + int32(1)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v189) < base.Ui32(v188) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	goto L58
L58:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v284 != v285 {
		goto L86
	} else {
		goto L87
	}
L59:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v191].(func(*base.Module, int32, int32))(m, l0, v188)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L11
	} else {
		goto L62
	}
L60:
	;
	v197 = v186
	v198 = v188
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v198
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v202 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+v197)), 0, 1))) = uint8(v202)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v206 = v204 + int32(1)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v207) < base.Ui32(v206) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v197 = v194
	v198 = v194 + int32(1)
	goto L61
L63:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v209].(func(*base.Module, int32, int32))(m, l0, v206)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L11
	} else {
		goto L66
	}
L64:
	;
	v215 = v204
	v216 = v206
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v216
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v220 = int32(85)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v215)), 0, 1))) = uint8(v220)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 8))) = int64(3472328296227680304)
	v229 = v184 + int32(8) | int32(7)
	v230 = v7
	goto L67
L66:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v215 = v212
	v216 = v212 + int32(1)
	goto L65
L67:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230&int32(15))), 8609820, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))) = uint8(v236)
	v241 = int32(base.Ui32(v230) >> (uint(int32(4)) % 32))
	if v241 != 0 {
		v229 = v229 - int32(1)
		v230 = v241
		goto L67
	} else {
		goto L69
	}
L68:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v245 = v242
	v247 = int32(0)
	goto L70
L69:
	;
	goto L68
L70:
	;
	v251 = int32(8) - v247
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v252-v245) < base.Ui32(v251) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	m.G0 = v184 + int32(16)
	return l0
L72:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v256].(func(*base.Module, int32, int32))(m, l0, v245+v251)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L11
	} else {
		goto L75
	}
L73:
	;
	v264 = v245
	v265 = v251
	goto L74
L74:
	;
	if v265 != 0 {
		goto L79
	} else {
		goto L80
	}
L75:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v261 = v259 - v260
	if base.Ui32(v251) < base.Ui32(v261) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v263 = v251
	goto L78
L77:
	;
	v263 = v261
	goto L78
L78:
	;
	v264 = v260
	v265 = v263
	goto L74
L79:
	;
	if v265 != 0 {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	v274 = v264
	goto L81
L81:
	;
	v275 = v274 + v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v275
	v277 = v265 + v247
	if v277 != int32(8) {
		v245 = v275
		v247 = v277
		goto L70
	} else {
		goto L85
	}
L82:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	base.MemoryCopy(m, v267+v264, v184+int32(8)+v247, v265)
	goto L84
L83:
	;
	goto L84
L84:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v274 = v273
	goto L81
L85:
	;
	goto L71
L86:
	;
	v287 = l0
	v289 = v284
	goto L89
L87:
	;
	v299 = l0
	goto L88
L88:
	;
	return v299
L89:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
	v294 = F__ZN3fmt3v126detail15write_codepointILm2EcNS0_14basic_appenderIcEEEET1_S5_cj(m, v287, v293)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L11
	} else {
		goto L91
	}
L90:
	;
	v299 = v294
	goto L88
L91:
	;
	v297 = v289 + int32(1)
	if v297 != v285 {
		v287 = v294
		v289 = v297
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v311].(func(*base.Module, int32, int32))(m, l0, v308)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L11
	} else {
		goto L96
	}
L94:
	;
	v317 = v306
	v318 = v308
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v318
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v322 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+v317)), 0, 1))) = uint8(v322)
	v325 = v7
	goto L1
L96:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v317 = v314
	v318 = v314 + int32(1)
	goto L95
L97:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v332].(func(*base.Module, int32, int32))(m, l0, v329)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L11
	} else {
		goto L100
	}
L98:
	;
	v338 = v327
	v339 = v329
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v339
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341+v338)), 0, 1))) = uint8(v325)
	return l0
L100:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v338 = v335
	v339 = v335 + int32(1)
	goto L99
}
func F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v49 int32
	_ = v49
	var v55 int64
	_ = v55
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v416 int32
	_ = v416
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v481 int32
	_ = v481
	var v482, v482__h uint64
	_, _ = v482, v482__h
	var v485 int32
	_ = v485
	var v490 int32
	_ = v490
	var v502 int32
	_ = v502
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v613 int32
	_ = v613
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	v16 = m.G0
	v18 = v16 - int32(48)
	m.G0 = v18
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v22 = int64(base.Ui64(v20) >> (uint(int64(32)) % 64))
	v23 = base.I32_wrap_i64(v22)
	v24 = base.I32_wrap_i64(v20)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v27 = v25 & int32(7)
	switch v27 - int32(4) {
	case 0:
		goto L7
	case 1:
		goto L6
	case 2:
		goto L5
	case 3:
		goto L4
	default:
		goto L8
	}
L1:
	;
	m.G0 = v18 + int32(48)
	return
L2:
	;
	v271 = int32(32) - v261
	v273 = int32(base.Ui32(v263) >> (uint(int32(24)) % 32))
	v274 = v271 + v273
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v275|(v276+int32(1)) == int32(0) {
		goto L54
	} else {
		goto L55
	}
L3:
	;
	v248 = v77 - int32(1)
	v253 = v75 | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+(v18+int32(16)))), 0, 1))) = uint8(v253)
	v261 = v248
	v263 = v23
	goto L2
L4:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))) = uint8(v20)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(base.B2i32(v27 == int32(1)))
	F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_(m, l0, l2, v18)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L51
	} else {
		goto L52
	}
L5:
	;
	v198 = v24
	v203 = int32(32)
	goto L41
L6:
	;
	v154 = int32(0)
	v155 = v24
	goto L32
L7:
	;
	v103 = v25 & int32(4096)
	if v103 != 0 {
		goto L19
	} else {
		goto L20
	}
L8:
	;
	v30 = int32(32)
	if base.Ui32(int32(100)) <= base.Ui32(v24) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v34 = v24
	v36 = v30
	goto L12
L10:
	;
	v75 = v24
	v77 = v30
	goto L11
L11:
	;
	if base.Ui32(v75) < base.Ui32(int32(10)) {
		goto L3
	} else {
		goto L18
	}
L12:
	;
	v49 = v36 - int32(2)
	v55 = base.I64_extend_i32_u(v34) * int64(5497558139)
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v55)>>(uint(int64(31))%64)))&int32(254))), 16599280, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+(v18+int32(16)))), 0, 2))) = uint16(v61)
	if base.Ui32(int32(-939524097)) < base.Ui32(v34) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v75 = v71
	v77 = v49
	goto L11
L14:
	;
	v70 = int32(33554432)
	goto L16
L15:
	;
	v70 = int32(0)
	goto L16
L16:
	;
	v71 = base.I32_wrap_i64(int64(base.Ui64(v55)>>(uint(int64(39))%64))) | v70
	if base.Ui32(int32(99)) < base.Ui32(v71) {
		v34 = v71
		v36 = v49
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v92 = v77 - int32(2)
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(int32(1))%32))), 16599538, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+(v18+int32(16)))), 0, 2))) = uint16(v98)
	v261 = v92
	v263 = v23
	goto L2
L19:
	;
	v104 = int32(8769798)
	goto L21
L20:
	;
	v104 = int32(8609820)
	goto L21
L21:
	;
	v107 = v24
	v112 = int32(32)
	goto L22
L22:
	;
	v122 = v112 - int32(1)
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v107&int32(15))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+(v18+int32(16)))), 0, 1))) = uint8(v129)
	v132 = int32(base.Ui32(v107) >> (uint(int32(4)) % 32))
	if v132 != 0 {
		v107 = v132
		v112 = v122
		goto L22
	} else {
		goto L24
	}
L23:
	;
	if v25&int32(8192) == int32(0) {
		v261 = v122
		v263 = v23
		goto L2
	} else {
		goto L25
	}
L24:
	;
	goto L23
L25:
	;
	if v103 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v139 = int32(22576)
	goto L28
L27:
	;
	v139 = int32(30768)
	goto L28
L28:
	;
	if v22 == int64(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v144 = v139
	goto L31
L30:
	;
	v144 = v139 << (uint(int32(8)) % 32)
	goto L31
L31:
	;
	v261 = v122
	v263 = v144 | v23 + int32(33554432)
	goto L2
L32:
	;
	v170 = v155&int32(7) | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+(v18+int32(47)))), 0, 1))) = uint8(v170)
	v173 = v154 - int32(1)
	v175 = int32(base.Ui32(v155) >> (uint(int32(3)) % 32))
	if v175 != 0 {
		v154 = v173
		v155 = v175
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v177 = v173 + int32(32)
	if v25&int32(8192) == int32(0) {
		v261 = v177
		v263 = v23
		goto L2
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if int32(0)-v173 < v182 {
		v261 = v177
		v263 = v23
		goto L2
	} else {
		goto L36
	}
L36:
	;
	if v24 == int32(0) {
		v261 = v177
		v263 = v23
		goto L2
	} else {
		goto L37
	}
L37:
	;
	if v22 == int64(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v192 = int32(48)
	goto L40
L39:
	;
	v192 = int32(12288)
	goto L40
L40:
	;
	v261 = v177
	v263 = v192 | v23 + int32(16777216)
	goto L2
L41:
	;
	v212 = int32(1)
	v213 = v203 - v212
	v220 = v198&v212 | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+(v18+int32(16)))), 0, 1))) = uint8(v220)
	v223 = int32(base.Ui32(v198) >> (uint(v212) % 32))
	if v223 != 0 {
		v198 = v223
		v203 = v213
		goto L41
	} else {
		goto L43
	}
L42:
	;
	if v25&int32(8192) == int32(0) {
		v261 = v213
		v263 = v23
		goto L2
	} else {
		goto L44
	}
L43:
	;
	goto L42
L44:
	;
	if v25&int32(4096) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v232 = int32(16944)
	goto L47
L46:
	;
	v232 = int32(25136)
	goto L47
L47:
	;
	if v22 == int64(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v237 = v232
	goto L50
L49:
	;
	v237 = v232 << (uint(int32(8)) % 32)
	goto L50
L50:
	;
	v261 = v213
	v263 = v237 | v23 + int32(33554432)
	goto L2
L51:
	;
	return
L52:
	;
	goto L1
L53:
	;
	if v261 == int32(32) {
		goto L1
	} else {
		goto L101
	}
L54:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v283 = v274 + v282
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v284) < base.Ui32(v283) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	if v25&int32(56) == int32(32) {
		goto L77
	} else {
		goto L78
	}
L57:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v286].(func(*base.Module, int32, int32))(m, l0, v283)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L51
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v290 = v263 & int32(16777215)
	if v290 == int32(0) {
		goto L53
	} else {
		goto L61
	}
L60:
	;
	goto L59
L61:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v295 = v293 + int32(1)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v296) < base.Ui32(v295) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v298].(func(*base.Module, int32, int32))(m, l0, v295)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L51
	} else {
		goto L65
	}
L63:
	;
	v304 = v293
	v305 = v295
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v305
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307+v304)), 0, 1))) = uint8(v263)
	v311 = int32(base.Ui32(v290) >> (uint(int32(8)) % 32))
	if v311 == int32(0) {
		goto L53
	} else {
		goto L66
	}
L65:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v304 = v301
	v305 = v301 + int32(1)
	goto L64
L66:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v316 = v314 + int32(1)
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v317) < base.Ui32(v316) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v319].(func(*base.Module, int32, int32))(m, l0, v316)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L51
	} else {
		goto L70
	}
L68:
	;
	v325 = v314
	v326 = v316
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v326
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+v325)), 0, 1))) = uint8(v311)
	v332 = int32(base.Ui32(v290) >> (uint(int32(16)) % 32))
	if v332 == int32(0) {
		goto L53
	} else {
		goto L71
	}
L70:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v325 = v322
	v326 = v322 + int32(1)
	goto L69
L71:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v337 = v335 + int32(1)
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v338) < base.Ui32(v337) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v340].(func(*base.Module, int32, int32))(m, l0, v337)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L51
	} else {
		goto L75
	}
L73:
	;
	v346 = v335
	v347 = v337
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v347
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349+v346)), 0, 1))) = uint8(v332)
	goto L53
L75:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v346 = v343
	v347 = v343 + int32(1)
	goto L74
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v18 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v18 + int32(16) + v261
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v373
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v263
	v378 = v275 - v371
	if base.Ui32(v378) <= base.Ui32(v275) {
		goto L87
	} else {
		goto L88
	}
L77:
	;
	v361 = v275 - v274
	if base.Ui32(v361) <= base.Ui32(v275) {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	goto L79
L79:
	;
	if v276 <= v271 {
		v371 = v274
		v373 = int32(0)
		goto L76
	} else {
		goto L86
	}
L80:
	;
	v364 = v361
	goto L82
L81:
	;
	v364 = int32(0)
	goto L82
L82:
	;
	if base.Ui32(v274) < base.Ui32(v275) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v366 = v275
	goto L85
L84:
	;
	v366 = v274
	goto L85
L85:
	;
	v371 = v366
	v373 = v364
	goto L76
L86:
	;
	v371 = v276 + v273
	v373 = v276 - v271
	goto L76
L87:
	;
	v381 = v378
	goto L89
L88:
	;
	v381 = int32(0)
	goto L89
L89:
	;
	v384 = int32(7)
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v25)>>(uint(int32(3))%32))&v384)), 16600054, 1))))
	v387 = int32(base.Ui32(v381) >> (uint(v386) % 32))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v395 = v388 + (v381*(int32(base.Ui32(v25)>>(uint(int32(15))%32))&v384) + v371)
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v396) < base.Ui32(v395) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v398].(func(*base.Module, int32, int32))(m, l0, v395)
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L51
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	if v387 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L92
L94:
	;
	v401 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, l0, v387, l2)
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L51
	} else {
		goto L97
	}
L95:
	;
	v403 = l0
	goto L96
L96:
	;
	v404 = F__ZZN3fmt3v126detail9write_intIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsEENKUlS4_E_clES4_(m, v18, v403)
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L51
	} else {
		goto L98
	}
L97:
	;
	v403 = v401
	goto L96
L98:
	;
	if v387 == v381 {
		goto L1
	} else {
		goto L99
	}
L99:
	;
	v408 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v404, v381-v387, l2)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L51
	} else {
		goto L100
	}
L100:
	;
	goto L1
L101:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v423 = v261
	v425 = v416
	goto L102
L102:
	;
	v433 = int32(32) - v423
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v434-v425) < base.Ui32(v433) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	goto L1
L104:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v438].(func(*base.Module, int32, int32))(m, l0, v433+v425)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L51
	} else {
		goto L107
	}
L105:
	;
	v447 = v433
	v448 = v425
	goto L106
L106:
	;
	if v447 != 0 {
		goto L111
	} else {
		goto L112
	}
L107:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v443 = v441 - v442
	if base.Ui32(v433) < base.Ui32(v443) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v445 = v433
	goto L110
L109:
	;
	v445 = v443
	goto L110
L110:
	;
	v447 = v445
	v448 = v442
	goto L106
L111:
	;
	v449 = int32(16)
	v451 = v18 + v449 + v423
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v453 = v452 + v448
	v454 = int32(0)
	if base.Ui32(v447) < base.Ui32(v449) {
		v502 = v454
		goto L115
	} else {
		goto L116
	}
L112:
	;
	v629 = v448
	goto L113
L113:
	;
	v630 = v629 + v447
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v630
	v632 = v447 + v423
	if v632 != int32(32) {
		v423 = v632
		v425 = v630
		goto L102
	} else {
		goto L132
	}
L114:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v629 = v613
	goto L113
L115:
	;
	v508 = v447 & int32(3)
	if v508 != 0 {
		goto L122
	} else {
		goto L123
	}
L116:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v423+(v18+int32(16))-(v448+v452)) {
		v502 = v454
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v465 = v447 & int32(-16)
	v467 = v451
	v468 = v465
	v469 = v453
	goto L118
L118:
	;
	v481 = int32(0)
	base.Simd_p_fx0(m, v467, v469)
	v485 = int32(16)
	v490 = v468 - v485
	if v490 != 0 {
		v467 = v467 + v485
		v468 = v490
		v469 = v469 + v485
		goto L118
	} else {
		goto L120
	}
L119:
	;
	if v447 == v465 {
		goto L114
	} else {
		goto L121
	}
L120:
	;
	goto L119
L121:
	;
	v502 = v465
	goto L115
L122:
	;
	v510 = v508
	v512 = v502
	goto L125
L123:
	;
	v535 = v502
	goto L124
L124:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v502-v447) {
		goto L114
	} else {
		goto L128
	}
L125:
	;
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512+v451)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512+v453)), 0, 1))) = uint8(v526)
	v528 = int32(1)
	v529 = v512 + v528
	v531 = v510 - v528
	if v531 != 0 {
		v510 = v531
		v512 = v529
		goto L125
	} else {
		goto L127
	}
L126:
	;
	v535 = v529
	goto L124
L127:
	;
	goto L126
L128:
	;
	v558 = v452 + (v535 + v448)
	v560 = v18 + int32(16) + (v535 + v423)
	v561 = v447 - v535
	goto L129
L129:
	;
	v572 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 1))) = uint8(v572)
	v574 = int32(1)
	v578 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+v574)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558+v574)), 0, 1))) = uint8(v578)
	v580 = int32(2)
	v584 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+v580)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558+v580)), 0, 1))) = uint8(v584)
	v586 = int32(3)
	v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+v586)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558+v586)), 0, 1))) = uint8(v590)
	v592 = int32(4)
	v597 = v561 - v592
	if v597 != 0 {
		v558 = v558 + v592
		v560 = v560 + v592
		v561 = v597
		goto L129
	} else {
		goto L131
	}
L130:
	;
	goto L114
L131:
	;
	goto L130
L132:
	;
	goto L103
}
func F__ZN3fmt3v126detail6bigint13divmod_assignERKS2_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v89 int32
	_ = v89
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v350 int64
	_ = v350
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int64
	_ = v357
	var v358 int32
	_ = v358
	var v360 int64
	_ = v360
	var v362 int64
	_ = v362
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int64
	_ = v369
	var v370 int32
	_ = v370
	var v374 int64
	_ = v374
	var v375 int64
	_ = v375
	var v378 int64
	_ = v378
	var v381 int64
	_ = v381
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v396 int32
	_ = v396
	var v404 int64
	_ = v404
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int64
	_ = v413
	var v414 int32
	_ = v414
	var v418 int64
	_ = v418
	var v420 int64
	_ = v420
	var v439 int64
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v496 int32
	_ = v496
	var v513 int32
	_ = v513
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v594 int32
	_ = v594
	var v606 int32
	_ = v606
	var v621 int32
	_ = v621
	v3 = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v19 = v17 + v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v22 = v20 + v21
	if v19 != v22 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v621
L2:
	;
	v107 = v17 - v20
	if int32(0) < v107 {
		goto L23
	} else {
		goto L24
	}
L3:
	;
	if v22 < v19 {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v25 = v18 - v21
	v26 = int32(0)
	if v26 < v25 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v621 = v3
	goto L1
L7:
	;
	if v18 < v29 {
		goto L19
	} else {
		goto L20
	}
L8:
	;
	v29 = v25
	goto L10
L9:
	;
	v29 = v26
	goto L10
L10:
	;
	if v18 <= v29 {
		v77 = v21
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v32 = int32(2)
	v35 = int32(4)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v45 = v31 + v18<<(uint(v32)%32) - v35
	v46 = v37 + v21<<(uint(v32)%32) - v35
	v48 = v21
	v49 = v18
	goto L12
L12:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v59 == v60 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if base.Ui32(v59) <= base.Ui32(v60) {
		v621 = v3
		goto L1
	} else {
		goto L18
	}
L14:
	;
	v62 = int32(1)
	v63 = v48 - v62
	v64 = int32(4)
	v69 = v49 - v62
	if v29 < v69 {
		v45 = v45 - v64
		v46 = v46 - v64
		v48 = v63
		v49 = v69
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	v77 = v63
	goto L7
L18:
	;
	goto L2
L19:
	;
	v89 = v18
	goto L21
L20:
	;
	v89 = v29
	goto L21
L21:
	;
	if v89 < v77 {
		v621 = v3
		goto L1
	} else {
		goto L22
	}
L22:
	;
	goto L2
L23:
	;
	v110 = v18 + v107
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v111) < base.Ui32(v110) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v294 = v21
	v295 = v17
	v296 = v20
	goto L25
L25:
	;
	v310 = v294
	v311 = v295
	v312 = v296
	v314 = v3
	goto L50
L26:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v113].(func(*base.Module, int32, int32))(m, l0, v110)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v119 = v111
	goto L28
L28:
	;
	if base.Ui32(v110) < base.Ui32(v119) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	return int32(0)
L30:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v119 = v118
	goto L28
L31:
	;
	v121 = v110
	goto L33
L32:
	;
	v121 = v119
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v121
	if v18 <= int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v276 = v107 << (uint(int32(2)) % 32)
	if v276 != 0 {
		goto L47
	} else {
		goto L48
	}
L35:
	;
	v126 = v18 & int32(3)
	if v126 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if base.Ui32(v18) < base.Ui32(int32(4)) {
		goto L34
	} else {
		goto L43
	}
L37:
	;
	v130 = v18 - int32(1)
	v175 = v130
	v189 = v107 + v130
	goto L36
L38:
	;
	goto L39
L39:
	;
	v132 = int32(2)
	v145 = v18<<(uint(v132)%32) - int32(4)
	v146 = int32(1) - v18
	v148 = v126
	goto L40
L40:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v160 = v159 + v145
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+(v17<<(uint(v132)%32)-v20<<(uint(v132)%32)))), 0, 4))) = v162
	v166 = int32(1)
	v167 = v146 + v166
	v169 = v148 - v166
	if v169 != 0 {
		v145 = v145 - int32(4)
		v146 = v167
		v148 = v169
		goto L40
	} else {
		goto L42
	}
L41:
	;
	v175 = int32(0) - v167
	v189 = v107 - v167
	goto L36
L42:
	;
	goto L41
L43:
	;
	v194 = int32(2)
	v195 = v175 << (uint(v194) % 32)
	v197 = v189 << (uint(v194) % 32)
	v201 = int32(0)
	v205 = v175 + int32(1)
	goto L44
L44:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v215+v201)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v197+v201)), 0, 4))) = v220
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v225 = int32(4)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v222+v201-v225)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+v197+v201-v225)), 0, 4))) = v231
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v236 = int32(8)
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v233+v201-v236)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v197+v201-v236)), 0, 4))) = v242
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v247 = int32(12)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v244+v201-v247)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+v197+v201-v247)), 0, 4))) = v253
	v258 = v205 - v225
	if v258 != 0 {
		v201 = v201 - int32(16)
		v205 = v258
		goto L44
	} else {
		goto L46
	}
L45:
	;
	goto L34
L46:
	;
	goto L45
L47:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	base.MemoryFill(m, v277, int32(0), v276)
	goto L49
L48:
	;
	goto L49
L49:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v281 = v280 - v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v281
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v294 = v284
	v295 = v281
	v296 = v283
	goto L25
L50:
	;
	if v310 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v621 = v534
	goto L1
L52:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if int32(0) < v468 {
		goto L64
	} else {
		goto L65
	}
L53:
	;
	v319 = v312 - v311
	if v310 == int32(1) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	if int64(0) <= v439 {
		goto L52
	} else {
		goto L63
	}
L55:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v410 = int32(2)
	v412 = v409 + v396<<(uint(v410)%32)
	v413 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4))))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v418 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414+v408<<(uint(v410)%32))), 0, 4))))
	v420 = v413 - (v404 + v418)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4))) = uint32(v420)
	v439 = v420
	v440 = v396 + int32(1)
	goto L54
L56:
	;
	v396 = v319
	v404 = int64(0)
	v408 = int32(0)
	goto L55
L57:
	;
	goto L58
L58:
	;
	v326 = int32(2)
	v330 = v312<<(uint(v326)%32) - v311<<(uint(v326)%32)
	v331 = int32(0)
	v340 = v331
	v341 = v331
	v350 = int64(0)
	goto L59
L59:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v356 = v354 + v330 + v340
	v357 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4))))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v360 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+v340)), 0, 4))))
	v362 = v357 - (v350 + v360)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4))) = uint32(v362)
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v367 = int32(4)
	v368 = v364 + v330 + v340 + v367
	v369 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4))))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v374 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370+v340+v367)), 0, 4))))
	v375 = int64(63)
	v378 = v369 - (v374 + int64(base.Ui64(v362)>>(uint(v375)%64)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4))) = uint32(v378)
	v381 = int64(base.Ui64(v378) >> (uint(v375) % 64))
	v385 = v341 - int32(2)
	if v331-v310&int32(-2) != v385 {
		v340 = v340 + int32(8)
		v341 = v385
		v350 = v381
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v387 = v319 - v385
	if v310&int32(1) == int32(0) {
		v439 = v378
		v440 = v387
		goto L54
	} else {
		goto L62
	}
L61:
	;
	goto L60
L62:
	;
	v396 = v387
	v404 = v381
	v408 = int32(0) - v385
	goto L55
L63:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v446 = v443 + v440<<(uint(int32(2))%32)
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4))) = v447 - int32(1)
	goto L52
L64:
	;
	v471 = int32(1)
	goto L66
L65:
	;
	v471 = v468
	goto L66
L66:
	;
	if v468 < int32(2) {
		v513 = v471
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v523) < base.Ui32(v513) {
		goto L75
	} else {
		goto L76
	}
L68:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v482 = v468
	v483 = v474 + v468<<(uint(int32(2))%32) - int32(4)
	goto L69
L69:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4)))
	if v496 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v513 = v482
	goto L67
L71:
	;
	if base.B2i32(v482 < int32(3)) == int32(0) {
		v482 = v482 - int32(1)
		v483 = v483 - int32(4)
		goto L69
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	goto L70
L74:
	;
	v513 = v471
	goto L67
L75:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v525].(func(*base.Module, int32, int32))(m, l0, v513)
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L29
	} else {
		goto L78
	}
L76:
	;
	v529 = v523
	goto L77
L77:
	;
	if base.Ui32(v513) < base.Ui32(v529) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v529 = v528
	goto L77
L79:
	;
	v531 = v513
	goto L81
L80:
	;
	v531 = v529
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v531
	v534 = v314 + int32(1)
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v536 = v535 + v531
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v539 = v537 + v538
	if v536 != v539 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	if v539 < v536 {
		v310 = v538
		v311 = v535
		v312 = v537
		v314 = v534
		goto L50
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v542 = v531 - v538
	v543 = int32(0)
	if v543 < v542 {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	v621 = v534
	goto L1
L86:
	;
	if v531 < v546 {
		goto L98
	} else {
		goto L99
	}
L87:
	;
	v546 = v542
	goto L89
L88:
	;
	v546 = v543
	goto L89
L89:
	;
	if v531 <= v546 {
		v594 = v538
		goto L86
	} else {
		goto L90
	}
L90:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v549 = int32(2)
	v552 = int32(4)
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v562 = v548 + v531<<(uint(v549)%32) - v552
	v563 = v554 + v538<<(uint(v549)%32) - v552
	v565 = v538
	v566 = v531
	goto L91
L91:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 4)))
	if v576 == v577 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	if base.Ui32(v577) < base.Ui32(v576) {
		v310 = v538
		v311 = v535
		v312 = v537
		v314 = v534
		goto L50
	} else {
		goto L97
	}
L93:
	;
	v579 = int32(1)
	v580 = v565 - v579
	v581 = int32(4)
	v586 = v566 - v579
	if v546 < v586 {
		v562 = v562 - v581
		v563 = v563 - v581
		v565 = v580
		v566 = v586
		goto L91
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	goto L92
L96:
	;
	v594 = v580
	goto L86
L97:
	;
	v621 = v534
	goto L1
L98:
	;
	v606 = v531
	goto L100
L99:
	;
	v606 = v546
	goto L100
L100:
	;
	if v594 <= v606 {
		v310 = v538
		v311 = v535
		v312 = v537
		v314 = v534
		goto L50
	} else {
		goto L101
	}
L101:
	;
	goto L51
}
