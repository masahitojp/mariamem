package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11ha_innobase17get_error_messageEiP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 4)))
		if v5 != 0 {
			v8 = v5
		} else {
			v7 = F__current_thd(m)
			mBase = m.M
			v8 = v7
		}
	} else {
		v7 = F__current_thd(m)
		mBase = m.M
		v8 = v7
	}
	v9 = F__ZL16check_trx_existsP3THD(m, v8)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if l1 == int32(192) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16
			v22 = F__ZN13Binary_string4copyEPKcm(m, l2+int32(4), int32(8845064), int32(186))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1764, 4)))
			v27 = F_strlen(m, v26)
			mBase = m.M
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v29
			v33 = F__ZN13Binary_string4copyEPKcm(m, l2+int32(4), v26, v27)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		}
	}
}
func F__ZN11ha_innobase18update_create_infoEP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 1))))
	if v4&int32(1) == int32(0) {
		v11 = F__ZN11ha_innobase8info_lowEjb(m, l0, int32(64), int32(0))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v13
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 37, 1))))
			if v17&int32(64) != 0 {
				return
			} else {
				F__Z31dict_get_and_save_data_dir_pathP12dict_table_t(m, v16)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
					if v24 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v24
					}
					return
				}
			}
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 37, 1))))
		if v17&int32(64) != 0 {
			return
		} else {
			F__Z31dict_get_and_save_data_dir_pathP12dict_table_t(m, v16)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
				if v24 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v24
				}
				return
			}
		}
	}
}
func F__ZN11ha_innobase27get_parent_foreign_key_listEP3THDP4ListI19st_foreign_key_infoE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v190 int32
	_ = v190
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v9 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v14 = F__ZL16check_trx_existsP3THD(m, v13)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	goto L1
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
	if v10 != 0 {
		v13 = v10
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v12 = F__current_thd(m)
	mBase = m.M
	v13 = v12
	goto L2
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v14 != v19 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m, v18, v14)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L7
	} else {
		goto L12
	}
L10:
	;
	v24 = v18
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4))) = v13
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1428, 4))) = int32(8457821)
	goto L13
L12:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v24 = v23
	goto L11
L13:
	;
	v29 = int32(18741824)
	v32 = F___pthread_rwlock_tryrdlock(m, v29)
	mBase = m.M
	if v32 != int32(10) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 192, 4)))
	if v105 != v104+int32(196) {
		goto L41
	} else {
		goto L42
	}
L16:
	;
	goto L14
L17:
	;
	goto L16
L18:
	;
	v37 = int32(-100)
	goto L19
L19:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v39 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v52 = F___pthread_rwlock_tryrdlock(m, v29)
	mBase = m.M
	if v52 != int32(10) {
		goto L17
	} else {
		goto L27
	}
L21:
	;
	goto L20
L22:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v42 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v43 = base.AtomicFence(m)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v44 == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v47 != 0 {
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v48 = base.AtomicFence(m)
	v50 = v37 + int32(2)
	if v50 != 0 {
		v37 = v50
		goto L19
	} else {
		goto L26
	}
L26:
	;
	goto L21
L27:
	;
	goto L28
L28:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v59 = int32(2147483647)
	if v58&v59 != v59 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L17
L30:
	;
	v94 = F___pthread_rwlock_tryrdlock(m, v29)
	mBase = m.M
	if v94 == int32(10) {
		goto L28
	} else {
		goto L40
	}
L31:
	;
	goto L32
L32:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v70 = base.AtomicRmwCmpxchg32(m, v29, int32(4), v66, v66+int32(1))
	if v66 != v70 {
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v72 = int32(-1)
	v74 = base.AtomicRmwCmpxchg32(m, v29, int32(0), v58, v72)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 8, 4)))
	v77 = F___timedwait(m, v29, v72)
	mBase = m.M
	goto L35
L34:
	;
	goto L33
L35:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v85 = base.AtomicRmwCmpxchg32(m, v29, int32(4), v81, v81-int32(1))
	if v81 != v85 {
		goto L35
	} else {
		goto L37
	}
L36:
	;
	if v77 == int32(0) {
		goto L30
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	if v77 != int32(27) {
		goto L17
	} else {
		goto L39
	}
L39:
	;
	goto L30
L40:
	;
	goto L29
L41:
	;
	v112 = v105
	goto L44
L42:
	;
	goto L43
L43:
	;
	goto L69
L44:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4)))
	v117 = F__ZL20get_foreign_key_infoP3THDP14dict_foreign_t(m, l1, v116)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L7
	} else {
		goto L47
	}
L45:
	;
	goto L43
L46:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 4, 4)))
	if v152 != 0 {
		goto L59
	} else {
		goto L60
	}
L47:
	;
	if v117 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	goto L49
L49:
	;
	v121 = m.G1
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(372))), 0, 4)))
	goto L52
L50:
	;
	if v126 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L51:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L7
	} else {
		goto L54
	}
L52:
	;
	v126 = F_thd_alloc(m, v124, int32(8))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	goto L50
L54:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L55:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = int32(0)
	goto L46
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4))) = v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = int32(18586424)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v126
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v145
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v147 + int32(1)
	goto L46
L58:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4)))
	if v174 != v179+int32(196) {
		v112 = v174
		goto L44
	} else {
		goto L68
	}
L59:
	;
	v157 = v152
	goto L62
L60:
	;
	goto L61
L61:
	;
	v164 = v112
	goto L65
L62:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	if v160 != 0 {
		v157 = v160
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v174 = v157
	goto L58
L65:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	if v164 != v169 {
		v164 = v168
		goto L65
	} else {
		goto L67
	}
L66:
	;
	v174 = v168
	goto L58
L67:
	;
	goto L66
L68:
	;
	goto L45
L69:
	;
	v190 = int32(18741824)
	goto L73
L70:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 1428, 4))) = int32(8953159)
	return int32(0)
L72:
	;
	goto L70
L73:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v202 = int32(1)
	v206 = v201 & int32(2147483647)
	if v206 != v202 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if v213 != 0 {
		goto L82
	} else {
		goto L83
	}
L75:
	;
	v209 = v201 - v202
	goto L77
L76:
	;
	v209 = int32(0)
	goto L77
L77:
	;
	if v206 != int32(2147483647) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v213 = v209
	goto L80
L79:
	;
	v213 = int32(0)
	goto L80
L80:
	;
	v215 = base.AtomicRmwCmpxchg32(m, v190, int32(0), v201, v213)
	if v215 != v201 {
		goto L73
	} else {
		goto L81
	}
L81:
	;
	goto L74
L82:
	;
	goto L72
L83:
	;
	v217 = int32(0)
	if base.B2i32(v200 == v217)&base.B2i32(v217 <= v201) != 0 {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	F___wasilibc_futex_wake_wasix(m, v190, v206)
	mBase = m.M
	goto L82
}
func F__ZN11ha_innobase5closeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	F__Z17row_prebuilt_freeP14row_prebuilt_t(m, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1588, 4)))
		if v8 != 0 {
			F_my_free(m, v8)
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return int32(0)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1588, 8))) = int64(0)
				return int32(0)
			}
		} else {
			return int32(0)
		}
	}
}
func F__ZN11ha_innobase9index_endEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	v2 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 1))) = uint8(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = int32(64)
	F__ZN10DsMrr_impl11dsmrr_closeEv(m, l0+int32(1240))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
func F__ZN11ha_sequence28discard_or_import_tablespaceEc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v30 int32
	_ = v30
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 776, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32) int32)(m, v4, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if l1 != 0 {
			v30 = v7
			return v30
		} else {
			if v7 != 0 {
				v30 = v7
				return v30
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 752, 4)))
				v14 = F__ZN8SEQUENCE18read_stored_valuesEP5TABLE(m, v13, v11)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					if v14 != 0 {
						v30 = v14
					} else {
						v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
						v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 752, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 164, 4))) = int32(3)
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 424, 4)))
						if v23 != 0 {
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4)))
							v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 288, 4)))
							base.MemoryCopy(m, v24, v25, v23)
						} else {
						}
						v30 = int32(0)
					}
					return v30
				}
			}
		}
	}
}
func F__ZN11ha_sequence5cloneEPKcP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int64
	_ = v30
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	v6, v6__h = 0x0, 0x0
	v8 = m.G0
	v10 = F_alloc_root(m, l2, int32(1256))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 == int32(0) {
			return int32(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			v26 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 136, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 124, 4))) = v26
			v30 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 8))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 4))) = v26
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 8))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4))) = v10
			base.MemoryFill(m, v10+int32(144), v26, int32(68))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 232, 8))) = v30
			v48, v48__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v10, int32(216), v48, v48__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 368, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 352, 4))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 332, 4))) = v26
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 252, 8))) = v30
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 248, 1))) = uint8(v26)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 8))) = int64(8192)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 372, 1))) = uint8(v26)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1064, 8))) = v30
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 392, 8))) = int64(34359738432)
			v69, v69__h = 0xffffffffffffffff, 0x4000000040
			base.Simd_p_v128_store(m, v10, int32(376), v69, v69__h)
			base.Simd_p_v128_store(m, v10, int32(400), v6, v6__h)
			base.Simd_p_v128_store(m, v10, int32(416), v6, v6__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1080, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1084, 4))) = v26
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1088, 1))) = uint8(v26)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1072, 8))) = int64(64)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1120, 4))) = v26
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1112, 8))) = v30
			base.Simd_p_v128_store(m, v10, int32(1096), v6, v6__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1136, 4))) = v26
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1144, 8))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1152, 4))) = v26
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1128, 8))) = v30
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1212, 8))) = int64(2)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1208, 2))) = uint16(v26)
			base.MemoryFill(m, v10+int32(432), v26, int32(632))
			base.Simd_p_v128_store(m, v10, int32(1224), v6, v6__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1248, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16071944)
			v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 752, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1244, 4))) = v113
			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
			v122 = F_alloc_root(m, l2, (v115<<(uint(int32(1))%32)+int32(14))&int32(-16))
			mBase = m.M
			v123 = m.ExcPending
			if v123 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 124, 4))) = v122
				if v122 == int32(0) {
					v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4)))
					m.T0[v146].(func(*base.Module, int32))(m, v10)
					mBase = m.M
					v148 = m.ExcPending
					if v148 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 476, 4)))
					v130 = int32(0)
					v132 = F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE(m, v10, v127, l1, v128, int32(1026), v130, v130)
					mBase = m.M
					v133 = m.ExcPending
					if v133 != 0 {
						return int32(0)
					} else {
						if v132 != 0 {
							v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 16, 4)))
							m.T0[v146].(func(*base.Module, int32))(m, v10)
							mBase = m.M
							v148 = m.ExcPending
							if v148 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						} else {
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 124, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 124, 4))) = v135
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 396, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 396, 4))) = v138
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 128, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 128, 4))) = v141
							return v10
						}
					}
				}
			}
		}
	}
}
