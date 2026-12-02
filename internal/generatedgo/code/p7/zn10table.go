package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10TABLE_LIST17prep_check_optionEP3THDh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v53 int32
	_ = v53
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 132, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 324, 4)))
	if v16 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(32)
	return v246
L2:
	;
	v17 = int32(2)
	if l2 == v17 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if l2 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L5:
	;
	v21 = v17
	goto L7
L6:
	;
	v21 = int32(0)
	goto L7
L7:
	;
	v25 = v16
	goto L8
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 244, 4)))
	if v31 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L4
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v41 != 0 {
		v25 = v41
		goto L8
	} else {
		goto L15
	}
L11:
	;
	v34 = F__ZN10TABLE_LIST17prep_check_optionEP3THDh(m, v25, l1, v21)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	if v34 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v246 = int32(1)
	goto L1
L15:
	;
	goto L9
L16:
	;
	v215 = int32(0)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	if v216 == v215 {
		v246 = v215
		goto L1
	} else {
		goto L67
	}
L17:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 623, 1))))
	if v53 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = int32(16780264)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v56 == int32(5) {
		v82 = v4
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	if v83 != 0 {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	if v60 == int32(3) {
		v82 = v4
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	if v63 == v64 {
		v82 = v4
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v67 = v12 + int32(12)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4))) = v68
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4))) = v70
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v74
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v76
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v78
	goto L23
L23:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v82 = v80
	goto L19
L24:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 392, 4)))
	v86 = m.T0[v85].(func(*base.Module, int32, int32) int32)(m, v83, l1)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L12
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	if v16 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v86
	goto L26
L28:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v153 = F__ZL14merge_on_condsP3THDP10TABLE_LISTb(m, l1, l0, base.B2i32(l2 == int32(2)))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L12
	} else {
		goto L49
	}
L29:
	;
	if l2 != int32(2) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v97 = v16
	goto L31
L31:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 352, 4)))
	if v102 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L28
L33:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	if v103 == int32(0) {
		v134 = v102
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	if v140 != 0 {
		v97 = v140
		goto L31
	} else {
		goto L47
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v134
	goto L35
L37:
	;
	goto L38
L38:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v108 = F_alloc_root(m, v106, int32(176))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v108 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L12
	} else {
		goto L42
	}
L41:
	;
	goto L39
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L43:
	;
	v134 = int32(0)
	goto L36
L44:
	;
	goto L45
L45:
	;
	v119 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v108, l1, v103, v102)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L12
	} else {
		goto L46
	}
L46:
	;
	v121 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 168, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 156, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 164, 4))) = v119 + int32(160)
	v134 = v119
	goto L36
L47:
	;
	goto L32
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v187
	if v82 != 0 {
		goto L63
	} else {
		goto L64
	}
L49:
	;
	if v153 == int32(0) {
		v187 = v150
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if v150 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v187 = v153
	goto L48
L52:
	;
	goto L53
L53:
	;
	goto L54
L54:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v161 = F_alloc_root(m, v159, int32(176))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v161 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L12
	} else {
		goto L58
	}
L57:
	;
	goto L55
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L59:
	;
	v187 = int32(0)
	goto L48
L60:
	;
	goto L61
L61:
	;
	v172 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v161, l1, v150, v153)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L12
	} else {
		goto L62
	}
L62:
	;
	v174 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 168, 4))) = v174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 156, 4))) = v174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 164, 4))) = v172 + int32(160)
	v187 = v172
	goto L48
L63:
	;
	v191 = v12 + int32(12)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4))) = v192
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v194
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4))) = v196
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v198
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v200
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v202
	goto L66
L64:
	;
	goto L65
L65:
	;
	v204 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 623, 1))) = uint8(v204)
	goto L16
L66:
	;
	goto L65
L67:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7180, 4))) = int32(20)
	v223 = l0 + int32(352)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 68, 1))))
	if v225&int32(4) != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v235 = int32(1)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 696, 4)))
	v239 = m.T0[v238].(func(*base.Module, int32, int32) int32)(m, v224, v235)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L12
	} else {
		goto L72
	}
L69:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 44, 4)))
	v230 = m.T0[v229].(func(*base.Module, int32, int32, int32) int32)(m, v224, l1, v223)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L12
	} else {
		goto L70
	}
L70:
	;
	if v230 == int32(0) {
		goto L68
	} else {
		goto L71
	}
L71:
	;
	v246 = int32(1)
	goto L1
L72:
	;
	if v239 != 0 {
		v246 = v235
		goto L1
	} else {
		goto L73
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7180, 4))) = v219
	v246 = int32(0)
	goto L1
}
func F__ZN10TABLE_LIST17view_check_optionEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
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
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	if v11 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(16842648)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = int64(0)
		v17 = v9 + int32(20)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
		if v19 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v19
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v17
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 172, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v22)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10680, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
			if v25 != 0 {
				if v32 != 0 {
					v67 = int32(1)
					m.G0 = v9 + int32(32)
					return v67
				} else {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
					v61 = F__ZN5TABLE18verify_constraintsEb(m, v60, l2)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						v67 = v61
						m.G0 = v9 + int32(32)
						return v67
					}
				}
			} else {
				if v32 != 0 {
					if v32 != 0 {
						v67 = int32(1)
						m.G0 = v9 + int32(32)
						return v67
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						v61 = F__ZN5TABLE18verify_constraintsEb(m, v60, l2)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							v67 = v61
							m.G0 = v9 + int32(32)
							return v67
						}
					}
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
					if v33 != 0 {
						v34 = v33
					} else {
						v34 = l0
					}
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 244, 4)))
					if v37 != 0 {
						v38 = int32(380)
					} else {
						v38 = int32(20)
					}
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v38)), 0, 4)))
					if v37 != 0 {
						v43 = int32(388)
					} else {
						v43 = int32(28)
					}
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v43)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v40
					if l2 != 0 {
						v51 = int32(2048)
					} else {
						v51 = int32(0)
					}
					F_my_error(m, int32(1369), v51, v9)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						if l2 != 0 {
							v56 = int32(2)
						} else {
							v56 = int32(1)
						}
						v67 = v56
						m.G0 = v9 + int32(32)
						return v67
					}
				}
			}
		}
	} else {
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
		v61 = F__ZN5TABLE18verify_constraintsEb(m, v60, l2)
		mBase = m.M
		v62 = m.ExcPending
		if v62 != 0 {
			return int32(0)
		} else {
			v67 = v61
			m.G0 = v9 + int32(32)
			return v67
		}
	}
}
func F__ZN10TABLE_LIST24create_field_translationEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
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
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = v15 + int32(120)
	goto L3
L2:
	;
	v19 = v18
	goto L3
L3:
	;
	if v19 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v22 = v20
	goto L6
L5:
	;
	v22 = int32(0)
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(16780264)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	if base.B2i32(v26 != int32(3))&base.B2i32(int32(1) < v26) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4))) = v56
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	if v58 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	v34 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 700, 4))) = v34
	v36 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 692, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4))) = l0 + int32(692)
	v56 = l0 + int32(680)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 700, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 692, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
	if v47 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v54 = v51
	goto L13
L12:
	;
	v54 = l0 + int32(680)
	goto L13
L13:
	;
	v56 = v54
	goto L7
L14:
	;
	m.G0 = v13 + int32(32)
	return v222
L15:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v102 == int32(5) {
		v128 = v3
		goto L25
	} else {
		goto L26
	}
L16:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 481, 1))))
	if v61&int32(4) == int32(0) {
		v222 = v3
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1472, 1))))
	if v66&int32(1) == int32(0) {
		v222 = v3
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 1))))
	if v71 != 0 {
		v222 = v3
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v72 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 1))) = uint8(v72)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 368, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v78 = base.I32_div_s(v75-v58, int32(12))
	if base.Ui32(v78) < base.Ui32(v74) {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 360, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	if v81 == int32(0) {
		v222 = v3
		goto L14
	} else {
		goto L21
	}
L21:
	;
	v87 = int32(0)
	v88 = v80
	v89 = v81
	goto L22
L22:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v87)), 0, 4))) = v89
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	if v101 != 0 {
		v87 = v87 + int32(12)
		v88 = v100
		v89 = v101
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v222 = v3
	goto L14
L24:
	;
	goto L23
L25:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 368, 4)))
	v133 = F_alloc_root(m, v129, v130*int32(12))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
	if v106 == int32(3) {
		v128 = v3
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	if v109 == v110 {
		v128 = v3
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v113 = v13 + int32(12)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4))) = v114
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 4, 4))) = v116
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 12, 4))) = v118
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v120
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v122
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v124
	goto L29
L29:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v128 = v126
	goto L25
L30:
	;
	return int32(0)
L31:
	;
	if v133 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 360, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	if v138 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	goto L34
L34:
	;
	v199 = int32(0)
	v200 = base.B2i32(v133 == v199)
	if v128 == v199 {
		v222 = v200
		goto L14
	} else {
		goto L43
	}
L35:
	;
	v182 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 613, 1))) = uint8(v182)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v133 + v175*int32(12)
	goto L34
L36:
	;
	v175 = int32(0)
	goto L35
L37:
	;
	goto L38
L38:
	;
	v145 = v138
	v146 = int32(0)
	v147 = v137
	v148 = v133
	goto L39
L39:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 52, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 56, 4)))
	v158 = F_strmake_root(m, v155, v156, v157)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L30
	} else {
		goto L41
	}
L40:
	;
	v175 = v169
	goto L35
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(4))), 0, 4))) = v158
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+int32(8))), 0, 4))) = v161
	v169 = v146 + int32(1)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
	if v171 != 0 {
		v145 = v171
		v146 = v169
		v147 = v170
		v148 = v148 + int32(12)
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v204 = v13 + int32(12)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 4))) = v205
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4))) = v207
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 12, 4))) = v209
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v211
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v213
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v215
	goto L44
L44:
	;
	v222 = v200
	goto L14
}
func F__ZN10TABLE_LIST33is_with_table_recursive_referenceEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
	if v3 == int64(0) {
		return int32(0)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 8)))
		return base.B2i32(v9&v3 != int64(0))
	}
}
