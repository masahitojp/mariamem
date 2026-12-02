package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z13add_to_statusP17system_status_varS0_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v34 int32
	_ = v34
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v149 int64
	_ = v149
	var v150 int64
	_ = v150
	var v153 int64
	_ = v153
	var v154 int64
	_ = v154
	var v157 int64
	_ = v157
	var v158 int64
	_ = v158
	var v161 int64
	_ = v161
	var v162 int64
	_ = v162
	var v165 int64
	_ = v165
	var v166 int64
	_ = v166
	var v169 int64
	_ = v169
	var v170 int64
	_ = v170
	var v173 int64
	_ = v173
	var v174 int64
	_ = v174
	var v177 int64
	_ = v177
	var v178 int64
	_ = v178
	var v181 int64
	_ = v181
	var v182 int64
	_ = v182
	var v185 int64
	_ = v185
	var v186 int64
	_ = v186
	var v189 int64
	_ = v189
	var v190 int64
	_ = v190
	var v193 int64
	_ = v193
	var v194 int64
	_ = v194
	var v197 int64
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int64
	_ = v207
	var v211 int64
	_ = v211
	var v213 int64
	_ = v213
	var v216 int64
	_ = v216
	var v217 int64
	_ = v217
	v3 = int32(0)
	v11 = int32(1000)
	v17 = base.B2i32(base.Ui32(l1+v11) <= base.Ui32(l0)) | base.B2i32(base.Ui32(l0+v11) <= base.Ui32(l1))
	if v17 != 0 {
		v18 = int32(992)
		v23 = v3
		for {
			v31 = l0 + v23
			v32 = int32(0)
			v34 = l1 + v23
			v40 = int32(16)
			base.Simd_p_fx589(m, v31, l1, v23, v34)
			v52 = v23 + int32(32)
			if v52 != int32(992) {
				v23 = v52
				continue
			} else {
				break
			}
			break
		}
		v60 = v18
		v62 = l1 + v18
	} else {
		v60 = v3
		v62 = l1
	}
	v65 = l0 + v60
	v69 = v3
	for {
		v76 = v69 + v65
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
		v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v62)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v77 + v79
		v83 = v69 + int32(4)
		if v83 != int32(8) {
			v69 = v83
			continue
		} else {
			break
		}
		break
	}
	if v17 == int32(0) {
		v95 = v83 - int32(1000)
		for {
			v102 = v95 + v65
			v103 = int32(1000)
			v104 = v102 + v103
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
			v106 = v95 + v62
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v103)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = v105 + v109
			v112 = int32(1004)
			v113 = v102 + v112
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v112)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v114 + v117
			v120 = int32(1008)
			v121 = v102 + v120
			v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v120)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v122 + v125
			v128 = int32(1012)
			v129 = v102 + v128
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
			v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v128)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v130 + v133
			v137 = v95 + int32(16)
			if int32(0)-v60 != v137 {
				v95 = v137
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1000, 8)))
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1000, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1000, 8))) = v149 + v150
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 8)))
	v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1008, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1008, 8))) = v153 + v154
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 8)))
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1016, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 8))) = v157 + v158
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 8)))
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1024, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 8))) = v161 + v162
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 8)))
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1032, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 8))) = v165 + v166
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 8)))
	v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1040, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 8))) = v169 + v170
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 8)))
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1072, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 8))) = v173 + v174
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 8)))
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1080, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 8))) = v177 + v178
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 8)))
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1048, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 8))) = v181 + v182
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 8)))
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1056, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 8))) = v185 + v186
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 8)))
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1064, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 8))) = v189 + v190
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1088, 8)))
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1088, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1088, 8))) = v193 + v194
	v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1144, 8)))
	if l0 == int32(27402648) {
		v200 = m.G0
		v202 = v200 - int32(16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 12, 4))) = int32(27403792)
		v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 12, 4)))
		v206 = int32(0)
		v207 = base.AtomicRmwAdd64(m, v205, v206, v197)
		v211 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27395872), int32(0), 8)))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403776, 0, 8))) = v211
		return
	} else {
		v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1144, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1144, 8))) = v213 + v197
		v216 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 8)))
		v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1128, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 8))) = v216 + v217
		return
	}
}
func F__Z13os_aio_resizemm(m *base.Module, l0 int32, l1 int32) {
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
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
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v340 int32
	_ = v340
	var v355 int32
	_ = v355
	var v372 int32
	_ = v372
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v16)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v19
	goto L2
L1:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))))
	if v385 == int32(1) {
		goto L74
	} else {
		goto L75
	}
L2:
	;
	F__ZNSt3__25mutex4lockEv(m, v19)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 240, 4))) = v111
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L72
	} else {
		goto L73
	}
L5:
	;
	v23 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))) = uint8(v23)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616684, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v26
	F__ZNSt3__25mutex4lockEv(m, v26)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 96, 4))) = v32 + int32(1)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 100, 4)))
	if v36 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	goto L10
L8:
	;
	v69 = v32
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 96, 4))) = v69
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616684, 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 96, 4))) = v73 + int32(1)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 100, 4)))
	if v77 != 0 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, v31+int32(24), v14+int32(8))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L4
	} else {
		goto L12
	}
L11:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 96, 4)))
	v69 = v55 - int32(1)
	goto L9
L12:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 100, 4)))
	if v54 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	goto L17
L15:
	;
	v108 = v73
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 96, 4))) = v108
	v110 = int32(8)
	v111 = l1 << (uint(v110) % 32)
	v113 = l0 << (uint(v110) % 32)
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619072, 0, 1))))
	if v115 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L17:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, v72+int32(24), v14)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L4
	} else {
		goto L19
	}
L18:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 96, 4)))
	v108 = v94 - int32(1)
	goto L16
L19:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 100, 4)))
	if v93 != 0 {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v170 = v140 + int32(84)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 88, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4)))
	v175 = (v171 - v172) >> (uint(int32(2)) % 32)
	if base.Ui32(v175) < base.Ui32(v113) {
		goto L40
	} else {
		goto L41
	}
L22:
	;
	if base.Ui32(v147) <= base.Ui32(v113) {
		goto L21
	} else {
		goto L37
	}
L23:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
	F__ZN5tpool10task_group13set_max_tasksEj(m, v153+int32(112), l0)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L4
	} else {
		goto L35
	}
L24:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
	v142 = v140 + int32(72)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 76, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 72, 4)))
	v147 = base.I32_div_s(v143-v144, int32(80))
	if base.Ui32(v113) <= base.Ui32(v147) {
		goto L22
	} else {
		goto L33
	}
L25:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v124 = m.T0[v123].(func(*base.Module, int32, int32, int32) int32)(m, v119, v113+v111, v121)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L4
	} else {
		goto L26
	}
L26:
	;
	if v124 == int32(0) {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4))) = v124
	if v128 == int32(0) {
		goto L24
	} else {
		goto L28
	}
L28:
	;
	goto L29
L29:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 20, 4)))
	m.T0[v133].(func(*base.Module, int32))(m, v128)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L24
L31:
	;
	goto L4
L32:
	;
	goto L30
L33:
	;
	F__ZNSt3__26vectorIN5tpool5aiocbENS_9allocatorIS2_EEE8__appendEm(m, v142, v113-v147)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L4
	} else {
		goto L34
	}
L34:
	;
	goto L21
L35:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616684, 0, 4)))
	F__ZN5tpool10task_group13set_max_tasksEj(m, v159+int32(112), l1)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	goto L1
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 76, 4))) = v144 + v113*int32(80)
	goto L21
L38:
	;
	F__ZN5tpool10task_group13set_max_tasksEj(m, v140+int32(112), l0)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L4
	} else {
		goto L51
	}
L39:
	;
	v191 = int32(240)
	v192 = int32(12)
	v199 = v113
	goto L48
L40:
	;
	F__ZNSt3__26vectorIP11buf_block_tNS_9allocatorIS2_EEE8__appendEm(m, v170, v113-v175)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L4
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	if base.Ui32(v113) < base.Ui32(v175) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L39
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 88, 4))) = v172 + v113<<(uint(int32(2))%32)
	goto L46
L45:
	;
	goto L46
L46:
	;
	if v113 == int32(0) {
		goto L38
	} else {
		goto L47
	}
L47:
	;
	goto L39
L48:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+v192-int32(12))), 0, 4))) = v204 + v191 - int32(240)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+v192-int32(8))), 0, 4))) = v213 + v191 - int32(160)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v220 = int32(4)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v192-v220)), 0, 4))) = v222 + v191 - int32(80)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+v192)), 0, 4))) = v229 + v191
	v237 = v199 - v220
	if v237 != 0 {
		v191 = v191 + int32(320)
		v192 = v192 + int32(16)
		v199 = v237
		goto L48
	} else {
		goto L50
	}
L49:
	;
	goto L38
L50:
	;
	goto L49
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 240, 4))) = v113
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616684, 0, 4)))
	v257 = v255 + int32(72)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 72, 4)))
	v262 = base.I32_div_s(v258-v259, int32(80))
	if base.Ui32(v262) < base.Ui32(v111) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v273 = v255 + int32(84)
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 88, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 84, 4)))
	v278 = (v274 - v275) >> (uint(int32(2)) % 32)
	if base.Ui32(v278) < base.Ui32(v111) {
		goto L60
	} else {
		goto L61
	}
L53:
	;
	F__ZNSt3__26vectorIN5tpool5aiocbENS_9allocatorIS2_EEE8__appendEm(m, v257, v111-v262)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L4
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	if base.Ui32(v262) <= base.Ui32(v111) {
		goto L52
	} else {
		goto L57
	}
L56:
	;
	goto L52
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 76, 4))) = v259 + v111*int32(80)
	goto L52
L58:
	;
	F__ZN5tpool10task_group13set_max_tasksEj(m, v255+int32(112), l1)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L4
	} else {
		goto L71
	}
L59:
	;
	v294 = int32(240)
	v295 = int32(12)
	v302 = v111
	goto L68
L60:
	;
	F__ZNSt3__26vectorIP11buf_block_tNS_9allocatorIS2_EEE8__appendEm(m, v273, v111-v278)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L4
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	if base.Ui32(v111) < base.Ui32(v278) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L59
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 88, 4))) = v275 + v111<<(uint(int32(2))%32)
	goto L66
L65:
	;
	goto L66
L66:
	;
	if v111 == int32(0) {
		goto L58
	} else {
		goto L67
	}
L67:
	;
	goto L59
L68:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303+v295-int32(12))), 0, 4))) = v307 + v294 - int32(240)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+v295-int32(8))), 0, 4))) = v316 + v294 - int32(160)
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	v323 = int32(4)
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+v295-v323)), 0, 4))) = v325 + v294 - int32(80)
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330+v295)), 0, 4))) = v332 + v294
	v340 = v302 - v323
	if v340 != 0 {
		v294 = v294 + int32(320)
		v295 = v295 + int32(16)
		v302 = v340
		goto L68
	} else {
		goto L70
	}
L69:
	;
	goto L58
L70:
	;
	goto L69
L71:
	;
	goto L3
L72:
	;
	return
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v388)
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L72
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))))
	if v391 == int32(1) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L76
L78:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v394)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L72
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	m.G0 = v14 + int32(16)
	return
L81:
	;
	goto L80
}
func F__Z13rtree_key_cmp15page_cur_mode_tPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 float64
	_ = v8
	var v9 float64
	_ = v9
	var v11 float64
	_ = v11
	var v12 float64
	_ = v12
	var v14 float64
	_ = v14
	var v15 float64
	_ = v15
	var v17 float64
	_ = v17
	var v18 float64
	_ = v18
	var v22 int32
	_ = v22
	var v23 float64
	_ = v23
	var v24 float64
	_ = v24
	var v26 float64
	_ = v26
	var v27 float64
	_ = v27
	var v29 float64
	_ = v29
	var v30 float64
	_ = v30
	var v32 float64
	_ = v32
	var v33 float64
	_ = v33
	var v37 int32
	_ = v37
	var v38 float64
	_ = v38
	var v39 float64
	_ = v39
	var v41 float64
	_ = v41
	var v42 float64
	_ = v42
	var v44 float64
	_ = v44
	var v45 float64
	_ = v45
	var v47 float64
	_ = v47
	var v48 float64
	_ = v48
	var v52 int32
	_ = v52
	var v53 float64
	_ = v53
	var v54 float64
	_ = v54
	var v56 float64
	_ = v56
	var v57 float64
	_ = v57
	var v59 float64
	_ = v59
	var v60 float64
	_ = v60
	var v62 float64
	_ = v62
	var v63 float64
	_ = v63
	var v67 float64
	_ = v67
	var v68 float64
	_ = v68
	var v72 float64
	_ = v72
	var v73 float64
	_ = v73
	var v77 float64
	_ = v77
	var v78 float64
	_ = v78
	var v80 float64
	_ = v80
	var v81 float64
	_ = v81
	var v84 int32
	_ = v84
	v4 = int32(0)
	switch l0 - int32(7) {
	case 0:
		v37 = int32(1)
		v38 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		v39 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		if base.F64_gt(v38, v39) != 0 {
			v84 = v37
			return v84
		} else {
			v41 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
			v42 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
			if base.F64_lt(v41, v42) != 0 {
				v84 = v37
				return v84
			} else {
				v44 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				v45 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8)))
				v47 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
				v48 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
				return base.F64_lt(v44, v45) | base.F64_gt(v47, v48)
			}
		}
	case 1:
		v52 = int32(1)
		v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		v54 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
		if base.F64_gt(v53, v54) != 0 {
			v84 = v52
			return v84
		} else {
			v56 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			v57 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
			if base.F64_gt(v56, v57) != 0 {
				v84 = v52
				return v84
			} else {
				v59 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
				v60 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8)))
				v62 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
				v63 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				return base.F64_gt(v59, v60) | base.F64_gt(v62, v63)
			}
		}
	case 2:
		v22 = int32(1)
		v23 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		v24 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		if base.F64_gt(v23, v24) != 0 {
			v84 = v22
			return v84
		} else {
			v26 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
			v27 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
			if base.F64_lt(v26, v27) != 0 {
				v84 = v22
				return v84
			} else {
				v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8)))
				v30 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				v32 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
				v33 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
				return base.F64_lt(v29, v30) | base.F64_gt(v32, v33)
			}
		}
	case 3:
		v67 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
		if base.F64_le(v67, v68) == int32(0) {
			v84 = v4
		} else {
			v72 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			v73 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
			if base.F64_le(v72, v73) == int32(0) {
				v84 = v4
			} else {
				v77 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
				v78 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8)))
				v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
				v81 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				v84 = base.F64_le(v77, v78) & base.F64_le(v80, v81)
			}
		}
		return v84
	case 4:
		v7 = int32(1)
		v8 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		v9 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		if base.F64_ne(v8, v9) != 0 {
			v84 = v7
			return v84
		} else {
			v11 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
			v12 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
			if base.F64_ne(v11, v12) != 0 {
				v84 = v7
				return v84
			} else {
				v14 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
				v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
				v17 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8)))
				v18 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				return base.F64_ne(v14, v15) | base.F64_ne(v17, v18)
			}
		}
	default:
		v84 = v4
		return v84
	}
}
func F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v25 int64
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int64
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(688)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519836)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(2748779069440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(32)
	v25 = l2
	v28 = v5
	goto L1
L1:
	;
	goto L7
L3:
	;
	v25 = int64(base.Ui64(v25) >> (uint(int64(1)) % 64))
	v28 = v28 + int32(1)
	goto L1
L4:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
	if v102 == int32(1) {
		goto L29
	} else {
		goto L30
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v99
	v101 = v98
	goto L4
L6:
	;
	v92 = int32(8951523)
	if l1 == int32(0) {
		v101 = v92
		goto L4
	} else {
		goto L28
	}
L7:
	;
	if v25 == int64(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v71 = int32(m.ExcTag)
	v72 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
	if v75 == int32(1) {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	if v32 == int32(0) {
		goto L6
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	if v25&int64(1) == int64(0) {
		goto L3
	} else {
		goto L16
	}
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v39 = F_strmake_root(m, v35, v36, v32-int32(1))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	if l1 == int32(0) {
		v101 = v39
		goto L4
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v39
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	v98 = v39
	v99 = v44 - int32(1)
	goto L5
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v28<<(uint(int32(2))%32))), 0, 4)))
	v57 = F_strlen(m, v56)
	mBase = m.M
	v58 = F__ZN6String6appendEPKcm(m, v10+int32(8), v56, v57)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v60 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 687, 1))) = uint8(v60)
	v67 = F__ZN6String6appendEPKcm(m, v10+int32(8), v10+int32(687), int32(1))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	goto L3
L19:
	;
	v78 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v78)
	goto L22
L20:
	;
	goto L21
L21:
	;
	{
		m.ExcTag = uint32(v71)
		m.ExcVals[0] = uint64(v72)
		m.ExcPending = 1
	}
	goto L26
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	F_my_free(m, v80)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L21
L24:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	return int32(0)
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(8951523)
	v98 = v92
	v99 = int32(0)
	goto L5
L29:
	;
	v105 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v105)
	goto L32
L30:
	;
	goto L31
L31:
	;
	m.G0 = v10 + int32(688)
	return v101
L32:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	F_my_free(m, v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L31
L34:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L26
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z13setup_ftfuncsP13st_select_lex(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v104 int64
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v110 int64
	_ = v110
	var v120 int64
	_ = v120
	var v123 int64
	_ = v123
	var v125, v125__h uint64
	_, _ = v125, v125__h
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v131 int64
	_ = v131
	var v137 int32
	_ = v137
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v146 int64
	_ = v146
	var v153 int64
	_ = v153
	var v156 int64
	_ = v156
	var v157 int64
	_ = v157
	var v165 int64
	_ = v165
	var v166 int64
	_ = v166
	var v173 int64
	_ = v173
	var v175 int64
	_ = v175
	var v177 int64
	_ = v177
	var v180 int64
	_ = v180
	var v192 int64
	_ = v192
	var v199 int32
	_ = v199
	var v210 int32
	_ = v210
	var v216 int64
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int64
	_ = v219
	var v223 int32
	_ = v223
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v351 int32
	_ = v351
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v449 int32
	_ = v449
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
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
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v573 int32
	_ = v573
	var v590 int32
	_ = v590
	var v596 int32
	_ = v596
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v23 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v590 + int32(16)
	return v596
L2:
	;
	v25 = v23
	v38 = v22
	goto L5
L3:
	;
	v573 = v19
	goto L4
L4:
	;
	v590 = v573
	v596 = int32(0)
	goto L1
L5:
	;
	v41 = int32(0)
	v45 = m.G0
	v47 = v45 - int32(512)
	m.G0 = v47
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 1))))
	if v49&int32(4) == v41 {
		v493 = v41
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v573 = v19
	goto L4
L7:
	;
	m.G0 = v47 + int32(512)
	if v493 != 0 {
		v590 = v19
		v596 = int32(1)
		goto L1
	} else {
		goto L84
	}
L8:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 128, 4)))
	if v54 == int32(-1) {
		v493 = v41
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 156, 4)))
	if v57 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v467 = int32(1)
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 132, 1))))
	if v468&v467 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L11:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 644, 4)))
	if v61 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v66 = int32(64)
	v67 = v57
	v68 = v41
	v70 = v60
	v71 = v41
	v74 = int64(0)
	goto L13
L13:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 112, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v66)), 0, 4)))
	if v83 != int32(4) {
		v210 = v71
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v210 == int32(0) {
		goto L10
	} else {
		goto L37
	}
L15:
	;
	v216 = v74 + int64(1)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 156, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v219 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 644, 4))))
	if base.Ui64(v216) < base.Ui64(v219) {
		v66 = v66 + int32(120)
		v67 = v217
		v68 = v68 + int32(1)
		v70 = v218
		v71 = v210
		v74 = v216
		goto L13
	} else {
		goto L36
	}
L16:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 132, 1))))
	if v86&int32(1) == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v199 = v71 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v199)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(256)+v199)), 0, 4))) = v68
	v210 = v71 + int32(1)
	goto L15
L18:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 32, 4)))
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 376, 8)))
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 384, 8)))
	v104 = v100 & (v101 ^ int64(-1))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 644, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 648, 4)))
	if base.Ui32(v106) <= base.Ui32(v105) {
		v180 = v104
		goto L22
	} else {
		goto L23
	}
L19:
	;
	goto L20
L20:
	;
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 72, 8)))
	if int64(base.Ui64(v192)>>(uint(v74)%64))&int64(1) == int64(0) {
		v210 = v71
		goto L15
	} else {
		goto L35
	}
L21:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v180)>>(uint(v74)%64))&int64(1)) != 0 {
		goto L17
	} else {
		goto L34
	}
L22:
	;
	goto L21
L23:
	;
	v108 = base.I64_extend_i32_u(v106)
	v109 = base.I64_extend_i32_u(v105)
	v110 = v108 - v109
	if base.Ui64(int64(2)) <= base.Ui64(v110) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v120 = v110 & int64(-2)
	v123 = v120
	__sv1, __sv1__h = base.Simd_p_i64x2_splat(v109)
	v125, v125__h = base.Simd_p_i64x2_add(__sv1, __sv1__h, 0x0, 0x1)
	v126, v126__h = base.Simd_p_i64x2_replace_lane(0x0, 0x0, int32(0), v104)
	goto L27
L25:
	;
	v156 = v104
	v157 = v109
	goto L26
L26:
	;
	v165 = v156
	v166 = v157
	goto L31
L27:
	;
	v131 = int64(1)
	v137 = int32(1)
	__sv3, __sv3__h = base.Simd_p_i64x2_splat(v131 << (uint(base.Simd_p_i64x2_extract_lane(v125, v125__h, int32(0))) % 64))
	__sv2, __sv2__h = base.Simd_p_i64x2_replace_lane(__sv3, __sv3__h, v137, v131<<(uint(base.Simd_p_i64x2_extract_lane(v125, v125__h, v137))%64))
	v142, v142__h = base.Simd_p_v128_or(__sv2, __sv2__h, v126, v126__h)
	v144, v144__h = base.Simd_p_i64x2_add(v125, v125__h, 0x2, 0x2)
	v146 = v123 - int64(2)
	if v146 != int64(0) {
		v123 = v146
		v125, v125__h = v144, v144__h
		v126, v126__h = v142, v142__h
		goto L27
	} else {
		goto L29
	}
L28:
	;
	__sv4, __sv4__h = base.Simd_p_fx295(m, v142, v142__h, v144, v144__h)
	v153 = base.Simd_p_i64x2_extract_lane(__sv4, __sv4__h, int32(0))
	if v110 == v120 {
		v180 = v153
		goto L22
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v156 = v153
	v157 = v120 + v109
	goto L26
L31:
	;
	v173 = int64(1)
	v175 = v173<<(uint(v166)%64) | v165
	v177 = v166 + v173
	if v108 != v177 {
		v165 = v175
		v166 = v177
		goto L31
	} else {
		goto L33
	}
L32:
	;
	v180 = v175
	goto L22
L33:
	;
	goto L32
L34:
	;
	v210 = v71
	goto L15
L35:
	;
	goto L17
L36:
	;
	goto L14
L37:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 96, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v223) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v238 = int32(1)
	goto L41
L39:
	;
	v351 = v223
	goto L40
L40:
	;
	v360 = int32(0)
	v364 = v360
	v365 = v360
	v368 = v360
	v369 = v210
	goto L61
L41:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 84, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+v238<<(uint(int32(2))%32))), 0, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 396, 4)))
	v250 = m.T0[v249].(func(*base.Module, int32) int32)(m, v247)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v351 = v342
	goto L40
L43:
	;
	return int32(0)
L44:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 112, 4)))
	v256 = m.T0[v255].(func(*base.Module, int32) int32)(m, v250)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	if v256 != 0 {
		goto L10
	} else {
		goto L46
	}
L46:
	;
	v271 = int32(0)
	goto L47
L47:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 156, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 112, 4)))
	v278 = v271 << (uint(int32(2)) % 32)
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+(v47+int32(256)))), 0, 4)))
	v285 = v276 + v282*int32(120)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 16, 4)))
	if v286 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v341 = v238 + int32(1)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 96, 4)))
	if base.Ui32(v341) < base.Ui32(v342) {
		v238 = v341
		goto L41
	} else {
		goto L60
	}
L49:
	;
	v287 = v278 + v47
	v290 = int32(0)
	v291 = v286
	goto L52
L50:
	;
	goto L51
L51:
	;
	v338 = v271 + int32(1)
	if v338 != v210 {
		v271 = v338
		goto L47
	} else {
		goto L59
	}
L52:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 152, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 72, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v290)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 144, 4)))
	v311 = m.T0[v310].(func(*base.Module, int32, int32) int32)(m, v305, v308)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L43
	} else {
		goto L54
	}
L53:
	;
	goto L51
L54:
	;
	if v311 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = v313 + int32(1)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v320 = v291 - int32(1)
	if v320 != 0 {
		v290 = v290 + int32(28)
		v291 = v320
		goto L52
	} else {
		goto L58
	}
L58:
	;
	goto L53
L59:
	;
	goto L48
L60:
	;
	goto L42
L61:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v47)), 0, 4)))
	if base.Ui32(v365) < base.Ui32(v380) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	if base.Ui32(v407) < base.Ui32(v351-int32(1)) {
		goto L10
	} else {
		goto L72
	}
L63:
	;
	v413 = v369 - int32(1)
	if v413 != 0 {
		v364 = v364 + int32(4)
		v365 = v407
		v368 = v409
		v369 = v413
		goto L61
	} else {
		goto L71
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v380
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(256)+v364)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 256, 4))) = v386
	v407 = v380
	v409 = int32(0)
	goto L63
L65:
	;
	goto L66
L66:
	;
	if v365 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v407 = int32(0)
	v409 = v368
	goto L63
L68:
	;
	goto L69
L69:
	;
	if v365 != v380 {
		v407 = v365
		v409 = v368
		goto L63
	} else {
		goto L70
	}
L70:
	;
	v394 = v368 + int32(1)
	v396 = v394 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v396)), 0, 4))) = v365
	v400 = v47 + int32(256)
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400+v364)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400+v396)), 0, 4))) = v405
	v407 = v365
	v409 = v394
	goto L63
L71:
	;
	goto L62
L72:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 156, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 112, 4)))
	v423 = v47 + int32(256)
	v425 = int32(0)
	goto L73
L73:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418+v438*int32(120))), 16, 4)))
	if base.Ui32(v442) <= base.Ui32(v407) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L10
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 128, 4))) = v438
	v493 = int32(0)
	goto L7
L76:
	;
	goto L77
L77:
	;
	v449 = v425 + int32(1)
	if base.Ui32(v449) <= base.Ui32(v409) {
		v423 = v423 + int32(4)
		v425 = v449
		goto L73
	} else {
		goto L78
	}
L78:
	;
	goto L74
L79:
	;
	v482 = m.G1
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+int32(372))), 0, 4)))
	goto L82
L80:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 156, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 4, 4)))
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 21, 1))))
	if v475&int32(16) != 0 {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 128, 4))) = int32(-1)
	v493 = int32(0)
	goto L7
L82:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 2516, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 764, 4)))
	F_my_message(m, int32(1191), v488, int32(0))
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L43
	} else {
		goto L83
	}
L83:
	;
	v493 = v467
	goto L7
L84:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 4)))
	if v25 != v512 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v516 = v512
	v517 = v511
	goto L88
L86:
	;
	goto L87
L87:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 4, 4)))
	if v564 != 0 {
		v25 = v564
		v38 = v563
		goto L5
	} else {
		goto L95
	}
L88:
	;
	v530 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 15, 1))) = uint8(v530)
	v532 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 13, 2))) = uint16(v532)
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 88, 4)))
	v538 = m.T0[v537].(func(*base.Module, int32, int32, int32) int32)(m, v25, v516, v19+int32(13))
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L43
	} else {
		goto L91
	}
L89:
	;
	goto L87
L90:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 4, 4)))
	if v545 != v25 {
		v516 = v545
		v517 = v544
		goto L88
	} else {
		goto L94
	}
L91:
	;
	if v538 == int32(0) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 160, 4)))
	if v542 != 0 {
		goto L90
	} else {
		goto L93
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 160, 4))) = v25
	goto L90
L94:
	;
	goto L89
L95:
	;
	goto L6
}
