package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9Gis_point13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v46 int64
	_ = v46
	var v68 int64
	_ = v68
	var v105 int64
	_ = v105
	var v106 int64
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	v8 = int32(0)
	if base.Ui32(l2) < base.Ui32(int32(16)) {
		v120 = v8
		return v120
	} else {
		v13 = l4 + int32(4)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
		v17 = F__ZN13Binary_string11realloc_rawEm(m, v13, v14+int32(17))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17 != 0 {
				v120 = v8
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v14+int32(16))), 0, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
				if l3 != 0 {
					v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					v105 = v30
					v106 = v31
				} else {
					v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					v33 = int64(56)
					v35 = int64(65280)
					v37 = int64(40)
					v40 = int64(16711680)
					v42 = int64(24)
					v44 = int64(4278190080)
					v46 = int64(8)
					v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
					v105 = v32<<(uint(v33)%64) | v32&v35<<(uint(v37)%64) | (v32&v40<<(uint(v42)%64) | v32&v44<<(uint(v46)%64)) | (int64(base.Ui64(v32)>>(uint(v46)%64))&v44 | int64(base.Ui64(v32)>>(uint(v42)%64))&v40 | (int64(base.Ui64(v32)>>(uint(v37)%64))&v35 | int64(base.Ui64(v32)>>(uint(v33)%64))))
					v106 = v68<<(uint(v33)%64) | v68&v35<<(uint(v37)%64) | (v68&v40<<(uint(v42)%64) | v68&v44<<(uint(v46)%64)) | (int64(base.Ui64(v68)>>(uint(v46)%64))&v44 | int64(base.Ui64(v68)>>(uint(v42)%64))&v40 | (int64(base.Ui64(v68)>>(uint(v37)%64))&v35 | int64(base.Ui64(v68)>>(uint(v33)%64))))
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v28)), 0, 8))) = v106
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
				v109 = int32(8)
				v110 = v108 + v109
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v110
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+v110)), 0, 8))) = v105
				v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v115 + v109
				v120 = int32(16)
			}
			return v120
		}
	}
}
func F__ZN9Sql_allocnwEm(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	v3 = m.G0
	v4 = m.G1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(372))), 0, 4)))
	v8 = F_thd_alloc(m, v7, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		return v8
	}
}
func F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v109 int32
	_ = v109
	var v120 int64
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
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
	var v236 int32
	_ = v236
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v10) <= base.Ui32(v9) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(2)
	return
L2:
	;
	goto L3
L3:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16688272, 1))))
	if v18 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v19 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	v26 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v17)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v9 + v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v26
	return
L5:
	;
	goto L6
L6:
	;
	switch v17 - int32(48) {
	case 0, 9:
		goto L8
	case 1, 2, 3, 4, 5, 6, 7, 8:
		v109 = v9
		goto L7
	default:
		goto L9
	}
L7:
	;
	if base.Ui32(v10) < base.Ui32(v109+int32(2)) {
		v213 = v109
		v215 = v10
		goto L29
	} else {
		goto L30
	}
L8:
	;
	v39 = v9
	v43 = v17
	goto L12
L9:
	;
	if v17 == int32(120) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	if v17 != int32(88) {
		v109 = v9
		goto L7
	} else {
		goto L11
	}
L11:
	;
	goto L8
L12:
	;
	if base.Ui32(v10) <= base.Ui32(v39) {
		v71 = v39
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	switch v84 - int32(48) {
	case 0:
		goto L25
	case 1, 2, 3, 4, 5, 6, 7, 8:
		v109 = v71
		goto L7
	case 9:
		goto L24
	default:
		goto L26
	}
L14:
	;
	if base.Ui32(v10) <= base.Ui32(v71) {
		goto L21
	} else {
		goto L22
	}
L15:
	;
	v48 = v39
	goto L16
L16:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	v56 = v54 - int32(10)
	if base.Ui32(int32(22)) < base.Ui32(v56) {
		v71 = v48
		goto L14
	} else {
		goto L18
	}
L17:
	;
	v71 = v66
	goto L14
L18:
	;
	if int32(1)<<(uint(v56)%32)&int32(4194313) == int32(0) {
		v71 = v48
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v66 = v48 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v66
	if v66 != v10 {
		v48 = v66
		goto L16
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	goto L13
L22:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	if v78 != v43 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v81 = v71 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v81
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	v39 = v81
	v43 = v83
	goto L12
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v71 - v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(263)
	return
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v71 - v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(262)
	return
L26:
	;
	if base.B2i32(v84 != int32(88))&base.B2i32(v84 != int32(120)) != 0 {
		v109 = v71
		goto L7
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v71 - v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(264)
	return
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v191 - v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(261)
	return
L29:
	;
	if base.Ui32(v213+int32(4)) <= base.Ui32(v215) {
		goto L52
	} else {
		goto L53
	}
L30:
	;
	v120 = base.I64_extend_i32_u(v109) | int64(8589934592)
	v123 = int32(2)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	v129 = m.T0[v128].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8764381), v123, v109, v123, int32(0))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	return
L32:
	;
	if v129 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v120
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v134 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(256)
	return
L34:
	;
	goto L35
L35:
	;
	v142 = int32(2)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	v148 = m.T0[v147].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8757688), v142, v109, v142, int32(0))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L31
	} else {
		goto L36
	}
L36:
	;
	if v148 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v120
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v153 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(257)
	return
L38:
	;
	goto L39
L39:
	;
	v161 = int32(2)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 4)))
	v167 = m.T0[v166].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8739182), v161, v109, v161, int32(0))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L31
	} else {
		goto L40
	}
L40:
	;
	if v167 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v120
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v172 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(258)
	return
L42:
	;
	goto L43
L43:
	;
	v180 = int32(2)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 4, 4)))
	v186 = m.T0[v185].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8757364), v180, v109, v180, int32(0))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L31
	} else {
		goto L44
	}
L44:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v186 != 0 {
		v213 = v189
		v215 = v188
		goto L29
	} else {
		goto L45
	}
L45:
	;
	v191 = v189 + int32(3)
	if base.Ui32(v188) < base.Ui32(v191) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
	v207 = v189 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v207 - v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(259)
	return
L47:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 2, 1))))
	switch v193 - int32(57) {
	case 0:
		goto L49
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L46
	case 12:
		goto L28
	default:
		goto L48
	}
L48:
	;
	if v193 == int32(101) {
		goto L28
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v191 - v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(260)
	return
L50:
	;
	goto L46
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v230 + int32(4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v213) | int64(17179869184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(265)
	return
L52:
	;
	v222 = int32(4)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
	v228 = m.T0[v227].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), int32(8783410), v222, v213, v222, int32(0))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L31
	} else {
		goto L55
	}
L53:
	;
	v233 = v213
	goto L54
L54:
	;
	v236 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v236
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v236
	return
L55:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v228 == int32(0) {
		goto L51
	} else {
		goto L56
	}
L56:
	;
	v233 = v230
	goto L54
}
func F__ZN9mtr_buf_t4openEm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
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
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 516, 4)))
	if base.Ui32(int32(509)) <= base.Ui32(v7+l1) {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v11 == int32(0) {
			v14 = int32(0)
			v17 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v14, int32(520), v14)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				if v17 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 8))) = int64(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v17
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v17
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
				v30 = v17
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(24))), 0, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(36))), 0, 4)))
				v39 = v37 + int32(520)
				if base.Ui32(v34) < base.Ui32(v39) {
					v42 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v30, int32(520))
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						return int32(0)
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(36))), 0, 4)))
						v49 = v46
						v50 = v42
						v51 = v46 + int32(520)
						v52 = v49 + v50
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 516, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 4))) = v51
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = l0 + int32(4)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v58
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 516, 4)))
						v67 = v52
						v68 = v65
						return v67 + v68 + int32(8)
					}
				} else {
					v49 = v37
					v50 = v31
					v51 = v39
					v52 = v49 + v50
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 516, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 4))) = v51
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = l0 + int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v58
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 516, 4)))
					v67 = v52
					v68 = v65
					return v67 + v68 + int32(8)
				}
			}
		} else {
			v30 = v11
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(24))), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(36))), 0, 4)))
			v39 = v37 + int32(520)
			if base.Ui32(v34) < base.Ui32(v39) {
				v42 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v30, int32(520))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(36))), 0, 4)))
					v49 = v46
					v50 = v42
					v51 = v46 + int32(520)
					v52 = v49 + v50
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 516, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 4))) = v51
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = l0 + int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v58
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 516, 4)))
					v67 = v52
					v68 = v65
					return v67 + v68 + int32(8)
				}
			} else {
				v49 = v37
				v50 = v31
				v51 = v39
				v52 = v49 + v50
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 516, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 4))) = v51
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v52
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v52
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = l0 + int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v58
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 516, 4)))
				v67 = v52
				v68 = v65
				return v67 + v68 + int32(8)
			}
		}
	} else {
		v67 = v6
		v68 = v7
		return v67 + v68 + int32(8)
	}
}
func F__ZN9my_var_sp3setEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32) int32)(m, v10, v11)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v21 = F__ZN11sp_rcontext12set_variableEP3THDjPP4Item(m, v14, l1, v18, v7+int32(12))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(16)
			return base.B2i32(v21 != int32(0))
		}
	}
}
func F__ZN9srw_lock_ILb1EE7wr_lockEv(m *base.Module, l0 int32) {
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	v5 = int32(0)
	v9 = base.AtomicRmwCmpxchg32(m, l0, v5, v5, int32(2147483647))
	if v9 != 0 {
		F__ZN9srw_lock_ILb1EE7wr_waitEv(m, l0)
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
