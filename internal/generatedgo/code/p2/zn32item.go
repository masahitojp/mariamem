package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN32Item_func_concat_operator_oracle7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v98 int32
	_ = v98
	var v109 int32
	_ = v109
	v9 = m.G1
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v13 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v13)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v15 == v13 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v109 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v109)
	return int32(0)
L3:
	;
	v23 = int32(1)
	v24 = int32(4)
	goto L4
L4:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v24-int32(4))), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 148, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int32) int32)(m, v32, l1)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if l1 != v35 {
		goto L12
	} else {
		goto L13
	}
L6:
	;
	return int32(0)
L7:
	;
	if v35 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v23) < base.Ui32(v43) {
		v23 = v23 + int32(1)
		v24 = v24 + int32(4)
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L5
L11:
	;
	goto L2
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v50
	F__ZN13Binary_string12copy_or_moveEPKcm(m, l1+int32(4), v49, v48)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L6
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v23) < base.Ui32(v58) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L14
L16:
	;
	v65 = v23
	v66 = v24
	goto L19
L17:
	;
	goto L18
L18:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v98
	return l1
L19:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v66)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 148, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32, int32) int32)(m, v72, l0+int32(128))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L6
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	v87 = v65 + int32(1)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v87) < base.Ui32(v88) {
		v65 = v87
		v66 = v66 + int32(4)
		goto L19
	} else {
		goto L27
	}
L22:
	;
	if v75 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
	if v79 == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v82 = F__ZN16Item_func_concat12append_valueEP3THDP6StringPKS2_(m, l0, v12, l1, v75)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L6
	} else {
		goto L25
	}
L25:
	;
	if v82 != 0 {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	goto L21
L27:
	;
	goto L20
}
func F__ZN32Item_nodeset_func_ancestorbyname10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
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
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v325 int32
	_ = v325
	var v326 int64
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v344 int32
	_ = v344
	v4 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 2))) = uint16(v4)
	v19, v19__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(12), v19, v19__h)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4))) = v23 + v25
	v29 = base.I32_div_s(v25, int32(24))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(18519724)
	goto L2
L1:
	;
	m.G0 = v15 + int32(32)
	return int32(0)
L2:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 152, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32, int32, int32) int32)(m, v34, l1, l0+int32(128))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v325 = int32(m.ExcTag)
	v326 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))))
	if v329 == int32(1) {
		goto L75
	} else {
		goto L76
	}
L5:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v41 + v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v51 = F__ZN13Binary_string10real_allocEm(m, v15+int32(12), v50)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	if v54 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	base.MemoryFill(m, v53, int32(0), v54)
	goto L9
L8:
	;
	goto L9
L9:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	if base.Ui32(v57) < base.Ui32(v58) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v64 = v60
	v67 = v4
	v69 = v57
	goto L13
L11:
	;
	v234 = v4
	goto L12
L12:
	;
	v242 = int32(0)
	v247 = v234
	goto L54
L13:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v76 = v64 + v73*int32(24)
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v77 != int32(1) {
		v124 = v64
		v125 = v67
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v234 = v218
	goto L12
L15:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
	v132 = v124 + v129*int32(24)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4)))
	if v133 == v129 {
		v215 = v124
		v218 = v125
		goto L31
	} else {
		goto L32
	}
L16:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 4)))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v81 != int32(42) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4)))
	if v84 != v85-v86 {
		v124 = v64
		v125 = v67
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v119 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v53)), 0, 1))) = uint8(v119)
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v124 = v123
	v125 = v67 + v119
	goto L15
L20:
	;
	v89 = int32(0)
	if v84 == v89 {
		v113 = v89
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v113 != 0 {
		v124 = v64
		v125 = v67
		goto L15
	} else {
		goto L30
	}
L22:
	;
	goto L21
L23:
	;
	v94 = v80
	v95 = v86
	v96 = v84
	goto L24
L24:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	if v100 == v101 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v113 = v100 - v101
	goto L22
L26:
	;
	v103 = int32(1)
	v108 = v96 - v103
	if v108 != 0 {
		v94 = v94 + v103
		v95 = v95 + v103
		v96 = v108
		goto L24
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	goto L25
L29:
	;
	v113 = v89
	goto L22
L30:
	;
	goto L19
L31:
	;
	v225 = v69 + int32(12)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	if base.Ui32(v225) < base.Ui32(v226) {
		v64 = v215
		v67 = v218
		v69 = v225
		goto L13
	} else {
		goto L53
	}
L32:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v135 == int32(0) {
		v215 = v124
		v218 = v125
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v140 = v129
	v142 = v124
	v144 = int32(1)
	v145 = v125
	v146 = v132
	goto L34
L34:
	;
	if v144 == int32(0) {
		v197 = v142
		v199 = v145
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v202 = int32(24)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v140*v202)), 8, 4)))
	v208 = v197 + v205*v202
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 8, 4)))
	if v209 == v205 {
		v215 = v197
		v218 = v199
		goto L31
	} else {
		goto L52
	}
L37:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 4)))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	if v154 != int32(42) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 16, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 12, 4)))
	if v157 != v158-v159 {
		v197 = v142
		v199 = v145
		goto L36
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v192 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v53)), 0, 1))) = uint8(v192)
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v197 = v196
	v199 = v145 + v192
	goto L36
L41:
	;
	v162 = int32(0)
	if v157 == v162 {
		v186 = v162
		goto L43
	} else {
		goto L44
	}
L42:
	;
	if v186 != 0 {
		v197 = v142
		v199 = v145
		goto L36
	} else {
		goto L51
	}
L43:
	;
	goto L42
L44:
	;
	v167 = v153
	v168 = v159
	v169 = v157
	goto L45
L45:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if v173 == v174 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v186 = v173 - v174
	goto L43
L47:
	;
	v176 = int32(1)
	v181 = v169 - v176
	if v181 != 0 {
		v167 = v167 + v176
		v168 = v168 + v176
		v169 = v181
		goto L45
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	goto L46
L50:
	;
	v186 = v162
	goto L43
L51:
	;
	goto L40
L52:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v140 = v205
	v142 = v197
	v144 = v211
	v145 = v199
	v146 = v208
	goto L34
L53:
	;
	goto L14
L54:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	if base.Ui32(v253) <= base.Ui32(v242) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))))
	if v255 != int32(1) {
		goto L1
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v53)), 0, 1))))
	if v270 == int32(0) {
		v310 = v247
		goto L65
	} else {
		goto L66
	}
L59:
	;
	v258 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v258)
	goto L60
L60:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	F_my_free(m, v260)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L4
	} else {
		goto L64
	}
L63:
	;
	goto L1
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	v242 = v242 + int32(1)
	v247 = v310
	goto L54
L66:
	;
	v274 = v247 - int32(1)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v277 = v275 + int32(12)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v278) <= base.Ui32(v277) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v280) <= base.Ui32(int32(4095)) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L69
L69:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v295 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293+v277)), 0, 1))) = uint8(v295)
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v299 = v297 + v298
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 8, 4))) = v295
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 4, 4))) = v274
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4))) = v242
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v304 + int32(12)
	v310 = v274
	goto L65
L70:
	;
	v286 = v280<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v286
	v288 = v286
	goto L72
L71:
	;
	v288 = v280
	goto L72
L72:
	;
	v290 = F__ZN13Binary_string11realloc_rawEm(m, l2, v277+v288)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L4
	} else {
		goto L73
	}
L73:
	;
	if v290 != 0 {
		v310 = v274
		goto L65
	} else {
		goto L74
	}
L74:
	;
	goto L69
L75:
	;
	v332 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 1))) = uint8(v332)
	goto L78
L76:
	;
	goto L77
L77:
	;
	{
		m.ExcTag = uint32(v325)
		m.ExcVals[0] = uint64(v326)
		m.ExcPending = 1
	}
	goto L82
L78:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	F_my_free(m, v334)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	goto L77
L80:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L79
L82:
	;
	return int32(0)
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN32Item_nodeset_func_elementbyindex10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4))) = v15 + v17
	v21 = base.I32_div_s(v17, int32(24))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4))) = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 152, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, v23, l1, l0+int32(128))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v32
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v32 + v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
	v43 = base.I32_div_s(v39-v40, int32(12))
	if base.Ui32(v40) < base.Ui32(v39) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v48 = v40
	v55 = int32(0)
	goto L6
L4:
	;
	goto L5
L5:
	;
	return int32(0)
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 580, 4))) = int32(0)
	v61 = v48 + int32(4)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 584, 4)))
	if base.Ui32(v64) <= base.Ui32(int32(12)) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L5
L8:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 132, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32) int64)(m, v96)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L1
	} else {
		goto L18
	}
L9:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 588, 4)))
	if base.Ui32(v67) <= base.Ui32(int32(4095)) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 576, 4)))
	v82 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 1))) = uint8(v82)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 576, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 580, 4)))
	v86 = v84 + v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = v63
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 580, 4))) = v90 + int32(12)
	goto L8
L12:
	;
	v73 = v67<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 588, 4))) = v73
	v75 = v73
	goto L14
L13:
	;
	v75 = v67
	goto L14
L14:
	;
	v78 = F__ZN13Binary_string11realloc_rawEm(m, v13+int32(576), v75+int32(12))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	if v78 != 0 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	v165 = v48 + int32(12)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
	if base.Ui32(v165) < base.Ui32(v166) {
		v48 = v165
		v55 = v163
		goto L6
	} else {
		goto L35
	}
L18:
	;
	v101 = base.I32_wrap_i64(v99)
	if v101 <= int32(0) {
		v163 = v55
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v104 != v101-int32(1) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 92, 4)))
	v112 = m.T0[v111].(func(*base.Module, int32) int32)(m, v109)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L1
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v126 = v124 + int32(12)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v127) <= base.Ui32(v126) {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 232, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32) int32)(m, v112)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	if v116 == int32(0) {
		v163 = v55
		goto L17
	} else {
		goto L25
	}
L25:
	;
	goto L22
L26:
	;
	v163 = v55 + int32(1)
	goto L17
L27:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if base.Ui32(v129) <= base.Ui32(int32(4095)) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v144 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142+v126)), 0, 1))) = uint8(v144)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v148 = v146 + v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 8, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = v123
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v153 + int32(12)
	goto L26
L30:
	;
	v135 = v129<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v135
	v137 = v135
	goto L32
L31:
	;
	v137 = v129
	goto L32
L32:
	;
	v139 = F__ZN13Binary_string11realloc_rawEm(m, l2, v126+v137)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L1
	} else {
		goto L33
	}
L33:
	;
	if v139 != 0 {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	goto L29
L35:
	;
	goto L7
}
func F__ZN32Item_splocal_assoc_array_element10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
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
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v12
	v16 = F__ZN3THD12get_variableERK16sp_rcontext_addr(m, l1, v10+int32(8))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4)))
		if v20 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			if v21 == int32(16883924) {
				v25 = v20
			} else {
				v25 = int32(0)
			}
		} else {
			v25 = int32(0)
		}
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 1))))
		if v27&int32(4) == int32(0) {
			v33 = l0 + int32(132)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 44, 4)))
			v36 = m.T0[v35].(func(*base.Module, int32, int32, int32) int32)(m, v26, l1, v33)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				if v36 != 0 {
					v82 = int32(1)
					m.G0 = v10 + int32(16)
					return v82
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					v40 = v39
					v42 = int32(1)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 492, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					v47 = F__ZN24Type_handler_assoc_array26check_subscript_expressionEPK12Type_handlerP4Item(m, v46, v40)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						if v47 != 0 {
							v82 = v42
							m.G0 = v10 + int32(16)
							return v82
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
							v52 = F__ZNK12Item_splocal12get_variableEP11sp_rcontext(m, l0, v51)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								v57 = F___dynamic_cast(m, v52, int32(16277932), int32(16771908), int32(-2))
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 4)))
									v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v57)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return int32(0)
									} else {
										v65 = F__ZNK29Item_splocal_assoc_array_base17is_element_existsEP3THDPK15Field_compositeRK25st_mysql_const_lex_string(m, l0+int32(128), l1, v61, l0+int32(84))
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											return int32(0)
										} else {
											if v65 == int32(0) {
												v82 = v42
												m.G0 = v10 + int32(16)
												return v82
											} else {
												v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 624, 4)))
												v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v61)
												mBase = m.M
												v72 = m.ExcPending
												if v72 != 0 {
													return int32(0)
												} else {
													v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
													v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4)))
													v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v71)
													mBase = m.M
													v76 = m.ExcPending
													if v76 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v75
														v78 = F__ZN16Item_sp_variable20fix_fields_from_itemEP3THDPP4ItemPKS2_(m, l0, l1, v71)
														mBase = m.M
														v79 = m.ExcPending
														if v79 != 0 {
															return int32(0)
														} else {
															v82 = v78
															m.G0 = v10 + int32(16)
															return v82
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
		} else {
			v40 = v26
			v42 = int32(1)
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 492, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
			v47 = F__ZN24Type_handler_assoc_array26check_subscript_expressionEPK12Type_handlerP4Item(m, v46, v40)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				if v47 != 0 {
					v82 = v42
					m.G0 = v10 + int32(16)
					return v82
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
					v52 = F__ZNK12Item_splocal12get_variableEP11sp_rcontext(m, l0, v51)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						v57 = F___dynamic_cast(m, v52, int32(16277932), int32(16771908), int32(-2))
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 28, 4)))
							v61 = m.T0[v60].(func(*base.Module, int32) int32)(m, v57)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								v65 = F__ZNK29Item_splocal_assoc_array_base17is_element_existsEP3THDPK15Field_compositeRK25st_mysql_const_lex_string(m, l0+int32(128), l1, v61, l0+int32(84))
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									if v65 == int32(0) {
										v82 = v42
										m.G0 = v10 + int32(16)
										return v82
									} else {
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 624, 4)))
										v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v61)
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											return int32(0)
										} else {
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4)))
											v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v71)
											mBase = m.M
											v76 = m.ExcPending
											if v76 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v75
												v78 = F__ZN16Item_sp_variable20fix_fields_from_itemEP3THDPP4ItemPKS2_(m, l0, l1, v71)
												mBase = m.M
												v79 = m.ExcPending
												if v79 != 0 {
													return int32(0)
												} else {
													v82 = v78
													m.G0 = v10 + int32(16)
													return v82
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
