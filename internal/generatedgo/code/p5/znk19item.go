package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK19Item_func_isnotnull17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549912, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK19Item_func_json_keys17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18556984, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK19Item_func_json_type12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(256))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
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
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16258368)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16277044)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16360184)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16732140)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v73
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 2))) = uint16(v36)
			v79 = int32(152)
			base.MemoryCopy(m, v9+v79, l0+v79, int32(104))
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v85
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK19Item_func_to_number14Ha_double_XXXX8val_realEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 float64
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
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
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 float64
	_ = v55
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 float64
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v148 float64
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	v3 = int32(0)
	v8 = float64(0)
	v11 = l1 + int32(132)
	v12 = m.G0
	v14 = v12 - int32(112)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v14 + int32(30)
	goto L3
L1:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))))
	if v149 == int32(1) {
		goto L35
	} else {
		goto L36
	}
L2:
	;
	v138 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v138)
	v148 = v8
	goto L1
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 148, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32, int32) int32)(m, v28, v14+int32(8))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v117 = int32(m.ExcTag)
	v118 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))))
	if v121 == int32(1) {
		goto L26
	} else {
		goto L27
	}
L6:
	;
	if v33 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v37 = F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String(m, v33)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v37)
	if v37 != 0 {
		v148 = v8
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	if v40 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v98 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v98)
	v100 = m.G1
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(372))), 0, 4)))
	goto L24
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4)))
	if base.Ui32(v43) < base.Ui32(v40) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if base.Ui32(v40) < base.Ui32(v43) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
	if v47 != 0 {
		goto L10
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v52 = v45
	v53 = v40
	v55 = v8
	goto L17
L16:
	;
	goto L15
L17:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	if base.Ui32(int32(10)) <= base.Ui32((v58-int32(48))&int32(255)) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v87 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v87)
	v148 = v82
	goto L1
L19:
	;
	v67 = v58 | int32(32)
	if base.Ui32(int32(5)) < base.Ui32((v67-int32(97))&int32(255)) {
		goto L10
	} else {
		goto L22
	}
L20:
	;
	v74 = v58
	v75 = int32(-48)
	goto L21
L21:
	;
	v82 = base.F64_add(base.F64_mul(v55, float64(16)), base.F64_convert_i32_u(v75+v74&int32(255)))
	v83 = int32(1)
	v86 = v53 - v83
	if v86 != 0 {
		v52 = v52 + v83
		v53 = v86
		v55 = v82
		goto L17
	} else {
		goto L23
	}
L22:
	;
	v74 = v67
	v75 = int32(-87)
	goto L21
L23:
	;
	goto L18
L24:
	;
	F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m, l1, v103, l1+int32(316), v33)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v148 = v8
	goto L1
L26:
	;
	v124 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v124)
	goto L29
L27:
	;
	goto L28
L28:
	;
	{
		m.ExcTag = uint32(v117)
		m.ExcVals[0] = uint64(v118)
		m.ExcPending = 1
	}
	goto L33
L29:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F_my_free(m, v126)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L28
L31:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L30
L33:
	;
	return float64(0)
L34:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L35:
	;
	v152 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(v152)
	goto L38
L36:
	;
	goto L37
L37:
	;
	m.G0 = v14 + int32(112)
	return v148
L38:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	F_my_free(m, v154)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L37
L40:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L33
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
}
func F__ZNK19Item_func_to_number22func_handler_by_formatEP3THDRKN6Parser4GoalERKS2_N21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v143 int32
	_ = v143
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
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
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
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v264 int32
	_ = v264
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v304 int64
	_ = v304
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v367 int32
	_ = v367
	v5 = int32(0)
	v20 = m.G0
	v21 = int32(16)
	v22 = v20 - v21
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v28 = l1 + v21
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	if v29 == v5 {
		v128 = v5
	} else {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
		if v29 != int32(1) {
			v43 = v5
			v44 = v5
			for {
				v58 = v44 + v32
				v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
				if v59 == int32(36) {
					v71 = v43 | int32(8388608)
				} else {
					if v59&int32(223) == int32(66) {
						v70 = v43 | int32(4194304)
					} else {
						v70 = v43
					}
					v71 = v70
				}
				v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(1))), 0, 1))))
				if v74 != int32(36) {
					if v74&int32(223) == int32(66) {
						v83 = v71 | int32(4194304)
					} else {
						v83 = v71
					}
					v86 = v83
				} else {
					v86 = v71 | int32(8388608)
				}
				v88 = v44 + int32(2)
				if v29&int32(-2) != v88 {
					v43 = v86
					v44 = v88
					continue
				} else {
					break
				}
				break
			}
			if v29&int32(1) == int32(0) {
				v128 = v86
			} else {
				v96 = v86
				v97 = v88
				v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v32)), 0, 1))))
				if v112 != int32(36) {
					if v112&int32(223) == int32(66) {
						v121 = v96 | int32(4194304)
					} else {
						v121 = v96
					}
					v128 = v121
				} else {
					v128 = v96 | int32(8388608)
				}
			}
		} else {
			v96 = v5
			v97 = v5
			v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v32)), 0, 1))))
			if v112 != int32(36) {
				if v112&int32(223) == int32(66) {
					v121 = v96 | int32(4194304)
				} else {
					v121 = v96
				}
				v128 = v121
			} else {
				v128 = v96 | int32(8388608)
			}
		}
	}
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4)))
	if base.Ui32(v145+(v146+(v147+v148))) < base.Ui32(v144) {
		v153 = int32(1)
		v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
		v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v144-v153)), 0, 1))))
		if (v159-int32(88))&int32(223) != 0 {
			v164 = v153
		} else {
			v164 = int32(33)
		}
		v165 = v164
	} else {
		v165 = v5
	}
	v166 = int32(0)
	v168 = l1 + int32(60)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4)))
	if v169 == v166 {
		v190 = v166
	} else {
		v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
		v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
		v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 16688272, 1))))
		if v175 == int32(67) {
			v190 = int32(65536)
		} else {
			v183 = base.I32_rotl(base.I32_extend8_s(v174)-int32(46), int32(31))
			if base.Ui32(int32(36)) < base.Ui32(v183) {
				v190 = int32(0)
			} else {
				v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183<<(uint(int32(1))%32))), 16689456, 2))))
				v190 = v188
			}
		}
	}
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 40, 4)))
	if v193 != 0 {
		v194 = int32(1048576)
	} else {
		v194 = int32(0)
	}
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 28, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 24, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 20, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16, 4)))
	if base.Ui32(v199+(v200+(v201+v202))) < base.Ui32(v198) {
		v207 = int32(1024)
	} else {
		v207 = int32(0)
	}
	if v201 != 0 {
		v210 = v207 | int32(2048)
	} else {
		v210 = v207
	}
	if v202 != 0 {
		v213 = v210 | int32(4096)
	} else {
		v213 = v210
	}
	if v143 != 0 {
		v217 = int32(2097152)
	} else {
		v217 = int32(0)
	}
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4)))
	if v222 != 0 {
		v223 = int32(131072)
	} else {
		v223 = int32(0)
	}
	if v147 != 0 {
		v227 = v165 | int32(2)
	} else {
		v227 = v165
	}
	if v148 != 0 {
		v230 = v227 | int32(4)
	} else {
		v230 = v227
	}
	if v146 != 0 {
		v233 = v230 | int32(8)
	} else {
		v233 = v230
	}
	if v145 != 0 {
		v236 = v233 | int32(16)
	} else {
		v236 = v233
	}
	v237 = v190 | v194 | v213 | (v128 | v217) | v223 | v236
	if v25 != 0 {
		v240 = int32(33554432)
	} else {
		v240 = int32(0)
	}
	if v24 != 0 {
		v243 = int32(268435456)
	} else {
		v243 = int32(0)
	}
	if v26 != 0 {
		v247 = int32(67108864)
	} else {
		v247 = int32(0)
	}
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	if v251 != 0 {
		v252 = int32(134217728)
	} else {
		v252 = int32(0)
	}
	v254 = v237 | (v240 | v243 | v247 | v252)
	if v237&int32(32) == int32(0) {
		if v254&int32(-381828104) != 0 {
			if v254&int32(-12) == int32(0) {
				v367 = int32(18555736)
				m.G0 = v22 + int32(16)
				return v367
			} else {
				if v254&int32(-11265) == int32(0) {
					v367 = int32(18555740)
					m.G0 = v22 + int32(16)
					return v367
				} else {
					if v254&int32(-12598288) == int32(0) {
						v367 = int32(18555744)
						m.G0 = v22 + int32(16)
						return v367
					} else {
						if v254&int32(-79707152) == int32(0) {
							v367 = int32(18555748)
							m.G0 = v22 + int32(16)
							return v367
						} else {
							if v254&int32(-381697040) == int32(0) {
								v367 = int32(18555752)
								m.G0 = v22 + int32(16)
								return v367
							} else {
								v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v293
								v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v295 - v293
								v298 = m.G0
								v300 = v298 - int32(704)
								m.G0 = v300
								v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(8))), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 32, 8))) = base.I64_rotl(v304, int64(32))
								v314 = F_my_snprintf(m, v300+int32(576), int32(128), int32(8902096), v300+int32(32))
								mBase = m.M
								v317 = m.ExcPending
								if v317 != 0 {
									return int32(0)
								} else {
									v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
									v320 = v300 + int32(52)
									base.MemoryFill(m, v320, int32(0), int32(512))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 572, 4))) = v318
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 568, 4))) = v314
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 48, 4))) = int32(16058220)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 564, 4))) = v300 + int32(576)
									if l3 == int32(2) {
										v336 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v320, int32(512), v300+int32(576), v314, v318)
										mBase = m.M
										v337 = m.ExcPending
										if v337 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4))) = v320
											F_my_error(m, int32(1235), int32(0), v300)
											mBase = m.M
											v342 = m.ExcPending
											if v342 != 0 {
												return int32(0)
											} else {
												m.G0 = v300 + int32(704)
												v367 = int32(0)
												m.G0 = v22 + int32(16)
												return v367
											}
										}
									} else {
										v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
										v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
										v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 940, 4)))
										v349 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v320, int32(512), v300+int32(576), v314, v318)
										mBase = m.M
										v350 = m.ExcPending
										if v350 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 16, 4))) = v320
											F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, l3, int32(1235), v345, v300+int32(16))
											mBase = m.M
											v356 = m.ExcPending
											if v356 != 0 {
												return int32(0)
											} else {
												m.G0 = v300 + int32(704)
												v367 = int32(0)
												m.G0 = v22 + int32(16)
												return v367
											}
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
			if v264 == int32(0) {
				if v254&int32(-12) == int32(0) {
					v367 = int32(18555736)
					m.G0 = v22 + int32(16)
					return v367
				} else {
					if v254&int32(-11265) == int32(0) {
						v367 = int32(18555740)
						m.G0 = v22 + int32(16)
						return v367
					} else {
						if v254&int32(-12598288) == int32(0) {
							v367 = int32(18555744)
							m.G0 = v22 + int32(16)
							return v367
						} else {
							if v254&int32(-79707152) == int32(0) {
								v367 = int32(18555748)
								m.G0 = v22 + int32(16)
								return v367
							} else {
								if v254&int32(-381697040) == int32(0) {
									v367 = int32(18555752)
									m.G0 = v22 + int32(16)
									return v367
								} else {
									v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v293
									v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v295 - v293
									v298 = m.G0
									v300 = v298 - int32(704)
									m.G0 = v300
									v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(8))), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 32, 8))) = base.I64_rotl(v304, int64(32))
									v314 = F_my_snprintf(m, v300+int32(576), int32(128), int32(8902096), v300+int32(32))
									mBase = m.M
									v317 = m.ExcPending
									if v317 != 0 {
										return int32(0)
									} else {
										v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
										v320 = v300 + int32(52)
										base.MemoryFill(m, v320, int32(0), int32(512))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 572, 4))) = v318
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 568, 4))) = v314
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 48, 4))) = int32(16058220)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 564, 4))) = v300 + int32(576)
										if l3 == int32(2) {
											v336 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v320, int32(512), v300+int32(576), v314, v318)
											mBase = m.M
											v337 = m.ExcPending
											if v337 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4))) = v320
												F_my_error(m, int32(1235), int32(0), v300)
												mBase = m.M
												v342 = m.ExcPending
												if v342 != 0 {
													return int32(0)
												} else {
													m.G0 = v300 + int32(704)
													v367 = int32(0)
													m.G0 = v22 + int32(16)
													return v367
												}
											}
										} else {
											v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
											v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
											v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 940, 4)))
											v349 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v320, int32(512), v300+int32(576), v314, v318)
											mBase = m.M
											v350 = m.ExcPending
											if v350 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 16, 4))) = v320
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, l3, int32(1235), v345, v300+int32(16))
												mBase = m.M
												v356 = m.ExcPending
												if v356 != 0 {
													return int32(0)
												} else {
													m.G0 = v300 + int32(704)
													v367 = int32(0)
													m.G0 = v22 + int32(16)
													return v367
												}
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v367 = int32(18555756)
				m.G0 = v22 + int32(16)
				return v367
			}
		}
	} else {
		if v254&int32(-268435490) != 0 {
			if v254&int32(-381828104) != 0 {
				if v254&int32(-12) == int32(0) {
					v367 = int32(18555736)
					m.G0 = v22 + int32(16)
					return v367
				} else {
					if v254&int32(-11265) == int32(0) {
						v367 = int32(18555740)
						m.G0 = v22 + int32(16)
						return v367
					} else {
						if v254&int32(-12598288) == int32(0) {
							v367 = int32(18555744)
							m.G0 = v22 + int32(16)
							return v367
						} else {
							if v254&int32(-79707152) == int32(0) {
								v367 = int32(18555748)
								m.G0 = v22 + int32(16)
								return v367
							} else {
								if v254&int32(-381697040) == int32(0) {
									v367 = int32(18555752)
									m.G0 = v22 + int32(16)
									return v367
								} else {
									v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v293
									v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v295 - v293
									v298 = m.G0
									v300 = v298 - int32(704)
									m.G0 = v300
									v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(8))), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 32, 8))) = base.I64_rotl(v304, int64(32))
									v314 = F_my_snprintf(m, v300+int32(576), int32(128), int32(8902096), v300+int32(32))
									mBase = m.M
									v317 = m.ExcPending
									if v317 != 0 {
										return int32(0)
									} else {
										v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
										v320 = v300 + int32(52)
										base.MemoryFill(m, v320, int32(0), int32(512))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 572, 4))) = v318
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 568, 4))) = v314
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 48, 4))) = int32(16058220)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 564, 4))) = v300 + int32(576)
										if l3 == int32(2) {
											v336 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v320, int32(512), v300+int32(576), v314, v318)
											mBase = m.M
											v337 = m.ExcPending
											if v337 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4))) = v320
												F_my_error(m, int32(1235), int32(0), v300)
												mBase = m.M
												v342 = m.ExcPending
												if v342 != 0 {
													return int32(0)
												} else {
													m.G0 = v300 + int32(704)
													v367 = int32(0)
													m.G0 = v22 + int32(16)
													return v367
												}
											}
										} else {
											v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
											v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
											v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 940, 4)))
											v349 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v320, int32(512), v300+int32(576), v314, v318)
											mBase = m.M
											v350 = m.ExcPending
											if v350 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 16, 4))) = v320
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, l3, int32(1235), v345, v300+int32(16))
												mBase = m.M
												v356 = m.ExcPending
												if v356 != 0 {
													return int32(0)
												} else {
													m.G0 = v300 + int32(704)
													v367 = int32(0)
													m.G0 = v22 + int32(16)
													return v367
												}
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
				if v264 == int32(0) {
					if v254&int32(-12) == int32(0) {
						v367 = int32(18555736)
						m.G0 = v22 + int32(16)
						return v367
					} else {
						if v254&int32(-11265) == int32(0) {
							v367 = int32(18555740)
							m.G0 = v22 + int32(16)
							return v367
						} else {
							if v254&int32(-12598288) == int32(0) {
								v367 = int32(18555744)
								m.G0 = v22 + int32(16)
								return v367
							} else {
								if v254&int32(-79707152) == int32(0) {
									v367 = int32(18555748)
									m.G0 = v22 + int32(16)
									return v367
								} else {
									if v254&int32(-381697040) == int32(0) {
										v367 = int32(18555752)
										m.G0 = v22 + int32(16)
										return v367
									} else {
										v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v293
										v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v295 - v293
										v298 = m.G0
										v300 = v298 - int32(704)
										m.G0 = v300
										v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(8))), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 32, 8))) = base.I64_rotl(v304, int64(32))
										v314 = F_my_snprintf(m, v300+int32(576), int32(128), int32(8902096), v300+int32(32))
										mBase = m.M
										v317 = m.ExcPending
										if v317 != 0 {
											return int32(0)
										} else {
											v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
											v320 = v300 + int32(52)
											base.MemoryFill(m, v320, int32(0), int32(512))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 572, 4))) = v318
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 568, 4))) = v314
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 48, 4))) = int32(16058220)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 564, 4))) = v300 + int32(576)
											if l3 == int32(2) {
												v336 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v320, int32(512), v300+int32(576), v314, v318)
												mBase = m.M
												v337 = m.ExcPending
												if v337 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 4))) = v320
													F_my_error(m, int32(1235), int32(0), v300)
													mBase = m.M
													v342 = m.ExcPending
													if v342 != 0 {
														return int32(0)
													} else {
														m.G0 = v300 + int32(704)
														v367 = int32(0)
														m.G0 = v22 + int32(16)
														return v367
													}
												}
											} else {
												v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
												v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
												v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 940, 4)))
												v349 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v320, int32(512), v300+int32(576), v314, v318)
												mBase = m.M
												v350 = m.ExcPending
												if v350 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 16, 4))) = v320
													F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, l3, int32(1235), v345, v300+int32(16))
													mBase = m.M
													v356 = m.ExcPending
													if v356 != 0 {
														return int32(0)
													} else {
														m.G0 = v300 + int32(704)
														v367 = int32(0)
														m.G0 = v22 + int32(16)
														return v367
													}
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v367 = int32(18555756)
					m.G0 = v22 + int32(16)
					return v367
				}
			}
		} else {
			v367 = int32(18555728)
			m.G0 = v22 + int32(16)
			return v367
		}
	}
}
func F__ZNK19Item_func_to_number27Ha_double_unsigned_currency8val_realEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) float64 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v57 int32
	_ = v57
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v198 int64
	_ = v198
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v257 int32
	_ = v257
	var v258 int64
	_ = v258
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v294 float64
	_ = v294
	var v309 float64
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	v3 = int32(0)
	v16 = l1 + int32(132)
	v17 = m.G0
	v19 = v17 - int32(144)
	m.G0 = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = int32(18519724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v19 + int32(54)
	goto L3
L1:
	;
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 1))))
	if v310 == int32(1) {
		goto L49
	} else {
		goto L50
	}
L2:
	;
	v294 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8)))
	v309 = v294
	goto L1
L3:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 148, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32, int32) int32)(m, v33, v19+int32(32))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L5
	} else {
		goto L8
	}
L4:
	;
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 1))))
	if v279 != 0 {
		v309 = float64(0)
		goto L1
	} else {
		goto L48
	}
L5:
	;
	v257 = int32(m.ExcTag)
	v258 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 1))))
	if v261 == int32(1) {
		goto L39
	} else {
		goto L40
	}
L6:
	;
	v235 = m.G1
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+int32(372))), 0, 4)))
	goto L37
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8))) = int64(0)
	v217 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 1))) = uint8(v217)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v217)
	goto L6
L8:
	;
	if v38 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v40 = F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String(m, v38)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L5
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v212 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v212)
	v309 = float64(0)
	goto L1
L12:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v40)
	if v40 != 0 {
		v309 = float64(0)
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	if v47 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 140, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 136, 4))) = v192
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 136, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = v198
	F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v19+int32(16), l1+int32(164), v19+int32(8), v44)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L5
	} else {
		goto L35
	}
L15:
	;
	if v45 == int32(0) {
		goto L7
	} else {
		goto L33
	}
L16:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v47) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	goto L18
L18:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	if v155 != 0 {
		goto L15
	} else {
		goto L31
	}
L19:
	;
	if v131 != 0 {
		goto L15
	} else {
		goto L30
	}
L20:
	;
	v52 = v47 & int32(-4)
	v53 = v48
	v56, v56__h = 0x0, 0x0
	v57 = v52
	goto L23
L21:
	;
	v93 = v3
	v97 = v3
	goto L22
L22:
	;
	v105 = v97 + v48
	v109 = v93
	v110 = v47 - v97
	goto L27
L23:
	;
	v75, v75__h = base.Simd_p_fx291(m, v53, v56, v56__h, 0x2424242424242424, 0x2424242424242424, 0x100000001, 0x100000001)
	v76 = int32(4)
	v79 = v57 - v76
	if v79 != 0 {
		v53 = v53 + v76
		v56, v56__h = v75, v75__h
		v57 = v79
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v82, v82__h = base.Simd_p_fx96(m, v75, v75__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v82, v82__h)
	v87 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v47 == v52 {
		v131 = v87
		goto L19
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	v93 = v87
	v97 = v52
	goto L22
L27:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	v122 = v109 + base.B2i32(v119 == int32(36))
	v123 = int32(1)
	v126 = v110 - v123
	if v126 != 0 {
		v105 = v105 + v123
		v109 = v122
		v110 = v126
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v131 = v122
	goto L19
L29:
	;
	goto L28
L30:
	;
	goto L18
L31:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4)))
	if v156 == int32(0) {
		v191 = v45
		v192 = v46
		goto L14
	} else {
		goto L32
	}
L32:
	;
	goto L15
L33:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	if v175 != int32(36) {
		goto L7
	} else {
		goto L34
	}
L34:
	;
	v178 = int32(1)
	v191 = v45 - v178
	v192 = v46 + v178
	goto L14
L35:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v208)
	if v208 != int32(1) {
		goto L2
	} else {
		goto L36
	}
L36:
	;
	goto L6
L37:
	;
	F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m, l1, v238, l1+int32(316), v38)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L5
	} else {
		goto L38
	}
L38:
	;
	goto L4
L39:
	;
	v264 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 1))) = uint8(v264)
	goto L42
L40:
	;
	goto L41
L41:
	;
	{
		m.ExcTag = uint32(v257)
		m.ExcVals[0] = uint64(v258)
		m.ExcPending = 1
	}
	goto L46
L42:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	F_my_free(m, v266)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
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
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L43
L46:
	;
	return float64(0)
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	goto L2
L49:
	;
	v313 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 1))) = uint8(v313)
	goto L52
L50:
	;
	goto L51
L51:
	;
	m.G0 = v19 + int32(144)
	return v309
L52:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	F_my_free(m, v315)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L51
L54:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L46
	} else {
		goto L56
	}
L55:
	;
	goto L53
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK19Item_func_xpath_sum17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8571021)
	return
}
func F__ZNK19Item_sum_last_value17func_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18769436, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
	return
}
func F__ZNK19Item_sum_row_number12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v68 int64
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int64
	_ = v79
	var v81 int32
	_ = v81
	var v85 int64
	_ = v85
	var v87 int32
	_ = v87
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(184))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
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
		if v8 != 0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v18
			v20 = int32(4)
			base.Simd_p_fx113(m, l0, v8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16258368)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v26
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v28
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v30
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4))) = v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v35 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4))) = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v34
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 2))) = uint16(v35)
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 8))) = v40
			v42 = int32(60)
			base.Simd_p_fx114(m, l0, v8)
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 1))) = uint8(v46)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16277044)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = v50
			v52 = int32(84)
			base.Simd_p_fx115(m, l0, v8)
			v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 8))) = v56
			v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 1))) = uint8(v58)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16610892)
			v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 8))) = v62
			v64 = int32(124)
			base.Simd_p_fx126(m, l0, v8)
			v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 137, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 137, 8))) = v68
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = v70
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4))) = v72
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if v70 != 0 {
				v77 = v74
			} else {
				v77 = v8 + int32(148)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v77
			v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 160, 8))) = v79
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4))) = v81
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(17584500)
			v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 176, 8))) = v85
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v87
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v8
		} else {
		}
		return v8
	}
}
