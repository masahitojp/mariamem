package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7sp_head12set_stmt_endEP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	v4 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	if v13 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4512, 4))) = l2
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 4)))
	if v29 == l2 {
		v92 = v29
		v100 = int32(0)
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	if v16 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = v16 - v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 4))) = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v22 = F_strmake_root(m, v21, v13, v19)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v22
	goto L1
L6:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v102 = F_strmake_root(m, v101, v92, v100)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L4
	} else {
		goto L19
	}
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 4)))
	v35 = v33 + int32(1)
	v39 = v29
	v40 = v29 - l2
	goto L9
L8:
	;
	v92 = v39
	v100 = v63 - v40
	goto L6
L9:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v47)), 0, 1))))
	if v49&int32(8) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v92 = l2
	v100 = int32(0)
	goto L6
L11:
	;
	v54 = int32(1)
	v63 = v4
	goto L14
L12:
	;
	goto L13
L13:
	;
	v83 = int32(1)
	v86 = v40 + v83
	if v86 != 0 {
		v39 = v39 + v83
		v40 = v86
		goto L9
	} else {
		goto L18
	}
L14:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+(l2-v54))), 0, 1))))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v70)), 0, 1))))
	if v72&int32(8) == int32(0) {
		goto L8
	} else {
		goto L16
	}
L15:
	;
	v92 = v39
	v100 = int32(0)
	goto L6
L16:
	;
	if base.B2i32(v63 == v40+v54) == int32(0) {
		v63 = v63 - int32(1)
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	goto L10
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 412, 4))) = v102
	if v102 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v106 = v100
	goto L22
L21:
	;
	v106 = int32(0)
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4))) = v106
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4)))
	if v108 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v124 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
	if base.Ui32(l2) <= base.Ui32(v111) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v113 = l2 - v111
	if v113 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4)))
	base.MemoryCopy(m, v114, v111, v113)
	goto L28
L27:
	;
	goto L28
L28:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4)))
	v117 = v116 + v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4))) = v117
	v119 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v119)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4))) = l2
	goto L23
L29:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4)))
	if v128 == v129 {
		v193 = v129
		v201 = int32(0)
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	if v221 == l2 {
		v285 = v221
		v293 = int32(0)
		goto L49
	} else {
		goto L50
	}
L32:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v203 = F_strmake_root(m, v202, v193, v201)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L4
	} else {
		goto L45
	}
L33:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 40, 4)))
	v135 = v133 + int32(1)
	v139 = v129
	v140 = v129 - v128
	goto L35
L34:
	;
	v193 = v139
	v201 = v164 - v140
	goto L32
L35:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v147)), 0, 1))))
	if v149&int32(8) == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v193 = v128
	v201 = int32(0)
	goto L32
L37:
	;
	v154 = int32(1)
	v164 = int32(0)
	goto L40
L38:
	;
	goto L39
L39:
	;
	v184 = int32(1)
	v187 = v140 + v184
	if v187 != 0 {
		v139 = v139 + v184
		v140 = v187
		goto L35
	} else {
		goto L44
	}
L40:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+(v128-v154))), 0, 1))))
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v171)), 0, 1))))
	if v173&int32(8) == int32(0) {
		goto L34
	} else {
		goto L42
	}
L41:
	;
	v193 = v139
	v201 = int32(0)
	goto L32
L42:
	;
	if base.B2i32(v164 == v140+v154) == int32(0) {
		v164 = v164 - int32(1)
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	goto L36
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 420, 4))) = v203
	if v203 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v207 = v201
	goto L48
L47:
	;
	v207 = int32(0)
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 424, 4))) = v207
	goto L31
L49:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v295 = F_strmake_root(m, v294, v285, v293)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L4
	} else {
		goto L62
	}
L50:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 40, 4)))
	v227 = v225 + int32(1)
	v231 = v221
	v232 = v221 - l2
	goto L52
L51:
	;
	v285 = v231
	v293 = v256 - v232
	goto L49
L52:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 1))))
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+v239)), 0, 1))))
	if v241&int32(8) == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v285 = l2
	v293 = int32(0)
	goto L49
L54:
	;
	v246 = int32(1)
	v256 = int32(0)
	goto L57
L55:
	;
	goto L56
L56:
	;
	v276 = int32(1)
	v279 = v232 + v276
	if v279 != 0 {
		v231 = v231 + v276
		v232 = v279
		goto L52
	} else {
		goto L61
	}
L57:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2-v246+v256)), 0, 1))))
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+v263)), 0, 1))))
	if v265&int32(8) == int32(0) {
		goto L51
	} else {
		goto L59
	}
L58:
	;
	v285 = v231
	v293 = int32(0)
	goto L49
L59:
	;
	if base.B2i32(v256 == v232+v246) == int32(0) {
		v256 = v256 - int32(1)
		goto L57
	} else {
		goto L60
	}
L60:
	;
	goto L58
L61:
	;
	goto L53
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 428, 4))) = v295
	if v295 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v299 = v293
	goto L65
L64:
	;
	v299 = int32(0)
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 4))) = v299
	return
}
func F__ZN7sp_head14set_c_chisticsERK14st_sp_chistics(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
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
	var v17 int32
	_ = v17
	base.Simd_p_fx435(m, l1, l0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 8))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v11 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
		v14 = F_strmake_root(m, v12, v13, v11)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			v17 = v14
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v8
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v17
			return
		}
	} else {
		v17 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v17
		return
	}
}
func F__ZN7sp_head14spvar_fill_rowEP3THDP11sp_variableP19Row_definition_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 156, 4))) = l3
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v10
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 8))) = v12
	v14 = int32(1)
	v16 = l2 + int32(24)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 324, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, v10, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v61
L2:
	;
	return int32(0)
L3:
	;
	if v19 != 0 {
		v61 = v14
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v24 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v16, l1, v23)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v24 != 0 {
		v61 = v14
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v26 | int32(32768)
	v30 = int32(0)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	if v32 == v30 {
		v61 = v30
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v37 = v32
	v39 = v31
	goto L8
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 324, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32) int32)(m, v42, v37)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L2
	} else {
		goto L10
	}
L9:
	;
	v61 = v30
	goto L1
L10:
	;
	if v45 != 0 {
		v61 = v30
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v48 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v37, l1, v47)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L2
	} else {
		goto L12
	}
L12:
	;
	if v48 != 0 {
		v61 = v30
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4))) = v50 | int32(32768)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	if v55 != 0 {
		v37 = v55
		v39 = v54
		goto L8
	} else {
		goto L14
	}
L14:
	;
	goto L9
}
func F__ZN7sp_head18add_cont_backpatchEP17sp_instr_opt_meta(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2412, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v6
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
	v13 = F_thd_alloc(m, v11, int32(8))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		m.ExcPending = 0
		m.G0 = v5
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
		if v13 != 0 {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2400, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v23
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2404, 4)))
			if v26 == l0+int32(2400) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2404, 4))) = v13
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2400, 4))) = v13
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2408, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2408, 4))) = v32 + int32(1)
		} else {
		}
		return base.B2i32(v13 == int32(0))
	}
}
func F__ZN7sp_head18reset_thd_mem_rootEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = l0 + int32(36)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(0)
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 1))) = uint8(v12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4))) = l1
	return
}
func F__ZN7sp_head20replace_instr_to_nopEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int64
	_ = v59
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	if base.Ui32(l2) < base.Ui32(v12) {
		v15 = l0 + int32(2348)
		v17 = v10 + int32(12)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
		if base.Ui32(v19) <= base.Ui32(l2) {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
			if v21 == int32(0) {
			} else {
				base.MemoryFill(m, v17, int32(0), v21)
			}
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
			if v26 == int32(0) {
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				base.MemoryCopy(m, v17, v29+l2*v26, v26)
			}
		}
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
		v38 = v37
	} else {
		v38 = int32(0)
	}
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v41 = F_alloc_root(m, v39, int32(56))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		m.ExcPending = 0
		m.G0 = v10
		F__ZSt9terminatev(m)
		mBase = m.M
		v50 = m.ExcPending
		if v50 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v41 != 0 {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = int32(17032740)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 36, 4))) = int32(17032808)
			v57 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 52, 4))) = v57
			v59 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 44, 8))) = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4))) = v57
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 4))) = v52
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4))) = v57
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 2))) = uint16(v57)
			v69 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = v69
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 8))) = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 40, 4))) = v51 + v69
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v41
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4)))
			m.T0[v78].(func(*base.Module, int32))(m, v38)
			mBase = m.M
			v80 = m.ExcPending
			if v80 != 0 {
				return int32(0)
			} else {
				F_set_dynamic(m, l0+int32(2348), v10+int32(8), l2)
				mBase = m.M
				v86 = m.ExcPending
				if v86 != 0 {
					return int32(0)
				} else {
					m.G0 = v10 + int32(16)
					return base.B2i32(v41 == int32(0))
				}
			}
		} else {
			m.G0 = v10 + int32(16)
			return base.B2i32(v41 == int32(0))
		}
	}
}
func F__ZN7sp_head34spvar_fill_table_rowtype_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v26 int64
	_ = v26
	var v30 int32
	_ = v30
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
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
	var v47 int32
	_ = v47
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(20))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v21
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 4))) = v11
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v30
			v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 8))) = v32
			v35 = l2 + int32(24)
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 324, 4)))
			v38 = m.T0[v37].(func(*base.Module, int32, int32) int32)(m, v30, v35)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				if v38 != 0 {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v47 | int32(8192)
					return base.B2i32(v11 == int32(0))
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v41 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v35, l1, v40)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						if v41 != 0 {
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4))) = v43 | int32(32768)
						}
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v47 | int32(8192)
						return base.B2i32(v11 == int32(0))
					}
				}
			}
		} else {
			return base.B2i32(v11 == int32(0))
		}
	}
}
func F__ZN7sp_head9reset_lexEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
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
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(4808))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 == int32(0) {
			return
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v20 = F__ZN3LEXC2Ev(m, v9)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				v22 = int32(18586424)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4804, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4792, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4800, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16770108)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4796, 4))) = v20 + int32(4792)
				F__ZN3LEX5startEP3THD(m, v20, l1)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					v35 = int32(m.ExcTag)
					v36 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					v39 = F__ZN3LEXD2Ev(m, v20)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
					} else {
						{
							m.ExcTag = uint32(v35)
							m.ExcVals[0] = uint64(v36)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4396, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4396, 4))) = v42
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4444, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4444, 4))) = v44
					v46 = int32(4476)
					v50 = int32(4492)
					base.Simd_p_fx348(m, v19, v20)
					v54 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4057, 1))) = uint8(v54)
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v20
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 176, 8))) = int64(12884901889)
					v61 = m.G1
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(372))), 0, 4)))
					v66 = F_thd_alloc(m, v64, int32(8))
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v66 == int32(0) {
						} else {
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2336, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4))) = v56
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v76
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4)))
							if v79 == l0+int32(2336) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4))) = v66
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2336, 4))) = v66
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2344, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2344, 4))) = v85 + int32(1)
						}
						return
					}
				}
			}
		}
	}
}
