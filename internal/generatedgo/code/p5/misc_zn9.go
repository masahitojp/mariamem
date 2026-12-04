package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(688)
	m.G0 = v10
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 761, 1))) = uint8(v5)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414712, 0, 4)))
	v17 = F_my_strdup(m, l1, int32(16))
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
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v17
	if v17 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v196
	m.G0 = v10 + int32(688)
	return v196
L4:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v173
	v175 = m.G1
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v176
	F__Z15sql_print_errorPKcz(m, int32(8832103), v10)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L1
	} else {
		goto L56
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
	v169 = int32(-1)
	goto L4
L6:
	;
	goto L7
L7:
	;
	if l2 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 936, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 928, 4))) = l2
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l0+int32(36), int32(512), v17, int32(0))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v39 = l0 + int32(36)
	v43 = F_my_stat(m, v39, v10+int32(32), int32(0))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L13
	}
L11:
	;
	if v35 != 0 {
		v169 = int32(-1)
		goto L4
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
	v52 = base.B2i32(v43 != int32(0)) & base.B2i32(v47&int32(57344) == int32(49152))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 936, 4)))
	if v54 != int32(3) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 928, 4)))
	v62 = base.B2i32(v57 != int32(2)) | int32(1342181376)
	goto L16
L15:
	;
	v62 = int32(1409290241)
	goto L16
L16:
	;
	v63 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 1))) = uint8(v63)
	if v52 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v67 = v62 | int32(4)
	goto L19
L18:
	;
	v67 = v62
	goto L19
L19:
	;
	v69 = F_my_open(m, v39, v67, int32(16))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	if v69 < int32(0) {
		v169 = v69
		goto L4
	} else {
		goto L21
	}
L21:
	;
	if v52 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v76 = F_my_tell(m, v69, int32(16))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L1
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v82 = l0 + int32(768)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 928, 4)))
	if v85 == int32(1) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	if v76 != int64(0) {
		v169 = v69
		goto L4
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v88 = int32(4096)
	goto L29
L28:
	;
	v88 = int32(61440)
	goto L29
L29:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 936, 4)))
	if v85 == int32(2) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v96 = int32(52)
	goto L32
L31:
	;
	v96 = int32(20)
	goto L32
L32:
	;
	v97 = F_init_io_cache_ext(m, v82, v69, v88, v89, int64(0), int32(0), v96)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L1
	} else {
		goto L33
	}
L33:
	;
	if v97 != 0 {
		v169 = v69
		goto L4
	} else {
		goto L34
	}
L34:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 928, 4)))
	if v99 != int32(1) {
		v196 = int32(0)
		goto L3
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = int32(27402688)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(8546404)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893932, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v107
	v115 = F_my_snprintf(m, v10+int32(176), int32(512), int32(8931186), v10+int32(16))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v119 = v115 + (v10 + int32(176))
	v122 = int32(512) - v115
	if v122 == int32(0) {
		v140 = v119
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v148 = v140 - (v10 + int32(176))
	if base.Ui32(v145+v148) <= base.Ui32(v144) {
		goto L45
	} else {
		goto L46
	}
L38:
	;
	goto L37
L39:
	;
	v126 = v119
	v127 = int32(8933308)
	v128 = v122
	goto L40
L40:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v130)
	if v130 == int32(0) {
		v140 = v126
		goto L38
	} else {
		goto L42
	}
L41:
	;
	v140 = v135
	goto L38
L42:
	;
	v134 = int32(1)
	v135 = v126 + v134
	v139 = v128 - v134
	if v139 != 0 {
		v126 = v135
		v127 = v127 + v134
		v128 = v139
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v165 = F_my_b_flush_io_cache(m, v82, int32(1))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L1
	} else {
		goto L54
	}
L45:
	;
	if v140 == v10+int32(176) {
		goto L44
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v162 = F__my_b_write(m, v82, v10+int32(176), v148)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L1
	} else {
		goto L52
	}
L48:
	;
	if v148 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	base.MemoryCopy(m, v145, v10+int32(176), v148)
	goto L51
L50:
	;
	goto L51
L51:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v157 + v148
	goto L44
L52:
	;
	if v162 != 0 {
		v169 = v69
		goto L4
	} else {
		goto L53
	}
L53:
	;
	goto L44
L54:
	;
	if v165 != 0 {
		v169 = v69
		goto L4
	} else {
		goto L55
	}
L55:
	;
	v196 = int32(0)
	goto L3
L56:
	;
	if int32(0) <= v169 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v184 = F_my_close(m, v169, int32(0))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L1
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v188 = F_end_io_cache(m, l0+int32(768))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L1
	} else {
		goto L61
	}
L60:
	;
	goto L59
L61:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	F_my_free(m, v190)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L1
	} else {
		goto L62
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
	v196 = int32(1)
	goto L3
}
func F__ZN9Statement24restore_backup_statementEPS_S0_(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v11 int32
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4)))
	m.T0[v5].(func(*base.Module, int32, int32))(m, l1, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
		m.T0[v9].(func(*base.Module, int32, int32))(m, l0, l2)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN9StatementC2EP3LEXP11st_mem_rootN11Query_arena10enum_stateEm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v17 int32
	_ = v17
	var v25 int64
	_ = v25
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v37 int64
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int64
	_ = v91
	v6 = int32(0)
	v7 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16782328)
	v10, v10__h = 0x0, 0x1001410
	base.Simd_p_v128_store(m, l0, int32(4), v10, v10__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))) = uint16(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l2
	v17 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v17
	v25 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v25
	v27, v27__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(80), v27, v27__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 2))) = uint16(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 8))) = v25
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 2))) = uint16(v6)
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v37
	v41 = int32(0)
	v43 = l0 + int32(124)
	v46 = int32(16)
	v49 = F_init_dynamic_array2(m, v41, v43, int32(4), v41, v46, v46, v41)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		v74 = int32(m.ExcTag)
		v75 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		F__ZN6StringD2Ev(m, l0+int32(76))
		mBase = m.M
		v81 = m.ExcPending
		if v81 != 0 {
		} else {
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v83 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v82
			} else {
			}
			if v82 != 0 {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v85
			} else {
			}
			{
				m.ExcTag = uint32(v74)
				m.ExcVals[0] = uint64(v75)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v51 = int32(0)
		v56 = int32(16)
		v59 = F_init_dynamic_array2(m, v51, l0+int32(152), int32(4), v51, v56, v56, v51)
		mBase = m.M
		v60 = m.ExcPending
		if v60 != 0 {
			v61 = int32(m.ExcTag)
			v62 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			F_delete_dynamic(m, v43)
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					v74 = int32(m.ExcTag)
					v75 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZN6StringD2Ev(m, l0+int32(76))
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
					} else {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v83 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v82
						} else {
						}
						if v82 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v85
						} else {
						}
						{
							m.ExcTag = uint32(v74)
							m.ExcVals[0] = uint64(v75)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v61)
					m.ExcVals[0] = uint64(v62)
					m.ExcPending = 1
				}
				v74 = int32(m.ExcTag)
				v75 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				F__ZN6StringD2Ev(m, l0+int32(76))
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
				} else {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v83 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v82
					} else {
					}
					if v82 != 0 {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v85
					} else {
					}
					{
						m.ExcTag = uint32(v74)
						m.ExcVals[0] = uint64(v75)
						m.ExcPending = 1
					}
				}
				return int32(0)
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(0)
			v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v91
			return l0
		}
	}
}
func F__ZN9mtr_buf_t4pushIPhEET_j(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 516, 4)))
	v9 = v8 + l1
	if base.Ui32(int32(509)) <= base.Ui32(v9) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v12 == int32(0) {
			v15 = int32(0)
			v18 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v15, int32(520), v15)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				if v18 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 8))) = int64(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v18
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v18
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v18
				v31 = v18
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(24))), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(36))), 0, 4)))
				v40 = v38 + int32(520)
				if base.Ui32(v35) < base.Ui32(v40) {
					v43 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v31, int32(520))
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(36))), 0, 4)))
						v50 = v43
						v51 = v47
						v52 = v47 + int32(520)
						v53 = v50 + v51
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 516, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 4))) = v52
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v53
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v53
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = l0 + int32(4)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v59
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 516, 4)))
						v68 = v53
						v69 = v66
						v70 = v66 + l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 516, 4))) = v70
						return v68 + v69 + int32(8)
					}
				} else {
					v50 = v32
					v51 = v38
					v52 = v40
					v53 = v50 + v51
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 516, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 4))) = v52
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v53
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v53
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = l0 + int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v59
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 516, 4)))
					v68 = v53
					v69 = v66
					v70 = v66 + l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 516, 4))) = v70
					return v68 + v69 + int32(8)
				}
			}
		} else {
			v31 = v12
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(24))), 0, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(36))), 0, 4)))
			v40 = v38 + int32(520)
			if base.Ui32(v35) < base.Ui32(v40) {
				v43 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v31, int32(520))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(36))), 0, 4)))
					v50 = v43
					v51 = v47
					v52 = v47 + int32(520)
					v53 = v50 + v51
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 516, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 4))) = v52
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v53
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v53
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = l0 + int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v59
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 516, 4)))
					v68 = v53
					v69 = v66
					v70 = v66 + l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 516, 4))) = v70
					return v68 + v69 + int32(8)
				}
			} else {
				v50 = v32
				v51 = v38
				v52 = v40
				v53 = v50 + v51
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 516, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 4))) = v52
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v53
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v53
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = l0 + int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v59
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 516, 4)))
				v68 = v53
				v69 = v66
				v70 = v66 + l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 516, 4))) = v70
				return v68 + v69 + int32(8)
			}
		}
	} else {
		v68 = v7
		v69 = v8
		v70 = v9
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 516, 4))) = v70
		return v68 + v69 + int32(8)
	}
}
