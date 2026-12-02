package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN26Item_func_format_pico_time18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v34 int64
	_ = v34
	var v39 int32
	_ = v39
	v4 = m.G1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(372))), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2500, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 1))))
	if v9 == int32(1) {
		v12 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 1))) = uint8(v12)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
		F_my_free(m, v14)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 8))) = int64(51539607564)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v8
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = l0 + int32(152)
			v25 = m.G1
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(372))), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2500, 4)))
			v30 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 88, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v29
			v34 = v30 * int64(12)
			if base.I32_wrap_i64(int64(base.Ui64(v34)>>(uint(int64(32))%64))) != 0 {
				v39 = int32(-1)
			} else {
				v39 = base.I32_wrap_i64(v34)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v39
			return int32(0)
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 8))) = int64(51539607564)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v8
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = l0 + int32(152)
		v25 = m.G1
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(372))), 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2500, 4)))
		v30 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 88, 4))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v29
		v34 = v30 * int64(12)
		if base.I32_wrap_i64(int64(base.Ui64(v34)>>(uint(int64(32))%64))) != 0 {
			v39 = int32(-1)
		} else {
			v39 = base.I32_wrap_i64(v34)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v39
		return int32(0)
	}
}
func F__ZN26Item_func_json_merge_patch7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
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
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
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
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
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
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	v3 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(16)
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v27 = l0 + int32(260)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 164, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32) int32)(m, v25, v27)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v34 = m.G1
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(372))), 0, 4)))
	goto L3
L3:
	;
	v38 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v38
	v43 = l0 + int32(156)
	v45 = l0 + int32(308)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 74, 1))))
	v49 = int32(1)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v50) < base.Ui32(int32(2)) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v302)
	m.G0 = v22 + int32(16)
	return v305
L5:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v264 != 0 {
		goto L44
	} else {
		goto L45
	}
L6:
	;
	if v196&int32(1) != 0 {
		v302 = v49
		v305 = v3
		goto L4
	} else {
		goto L40
	}
L7:
	;
	v195 = l1
	v196 = v48
	v197 = v30
	v198 = v3
	v205 = int32(1)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v55 = v37 + int32(10404)
	v61 = l1
	v62 = v48
	v63 = v30
	v65 = int32(4)
	v71 = int32(1)
	goto L10
L10:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v65)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 164, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32, int32) int32)(m, v81, l0+int32(284))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L1
	} else {
		goto L12
	}
L11:
	;
	v195 = v187
	v196 = v181
	v197 = v186
	v198 = v84
	v205 = v191
	goto L6
L12:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v65)), 0, 4)))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 74, 1))))
	if v90 != 0 {
		v181 = int32(1)
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v185 = base.B2i32(v61 == v27)
	if v61 == v27 {
		goto L33
	} else {
		goto L34
	}
L14:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
	v95 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4))) = v91
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 104, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4))) = v92 + v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 4))) = v99
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 100, 4))) = int32(15988984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 32, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 96, 4))) = v95
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 4))) = v55
	if v62&int32(1) != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v173 = int32(0)
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 7, 1))))
	if v174 != int32(1) {
		v181 = v173
		goto L13
	} else {
		goto L31
	}
L17:
	;
	v248 = v63
	v249 = v84
	v256 = v71
	goto L5
L18:
	;
	v116 = F_json_read_value(m, v45)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v140 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v139
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4))) = v143
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 104, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v144 + v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4))) = v151
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 100, 4))) = int32(15988984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 96, 4))) = v140
	goto L28
L21:
	;
	if v116 != 0 {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v118 = int32(1)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v119 == v118 {
		v181 = v118
		goto L13
	} else {
		goto L23
	}
L23:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 1))))
	if v125 == int32(1) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v128 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 20, 1))) = uint8(v128)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	F_my_free(m, v130)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L1
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v133 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4))) = v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4))) = v124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v122
	v181 = v133
	goto L13
L27:
	;
	goto L26
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v55
	v168 = F__ZL14do_merge_patchP6StringP16st_json_engine_tS2_Pb(m, v61, v43, v45, v22+int32(7))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	if v168 == int32(0) {
		goto L16
	} else {
		goto L30
	}
L30:
	;
	goto L17
L31:
	;
	v179 = F__ZN6String6appendEPKcm(m, v61, int32(8575170), int32(4))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v181 = v173
	goto L13
L33:
	;
	v186 = v27
	goto L35
L34:
	;
	v186 = v61
	goto L35
L35:
	;
	if v61 == v27 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v187 = v63
	goto L38
L37:
	;
	v187 = v27
	goto L38
L38:
	;
	v191 = v71 + int32(1)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v191) < base.Ui32(v192) {
		v61 = v187
		v62 = v181
		v63 = v186
		v65 = v65 + int32(4)
		v71 = v191
		goto L10
	} else {
		goto L39
	}
L39:
	;
	goto L11
L40:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 8, 4)))
	v219 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4))) = v219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4))) = v215
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 104, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v216 + v217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v216
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4))) = v223
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 100, 4))) = int32(15988984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 4))) = v219
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 96, 4))) = v219
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v37 + int32(10404)
	v242 = F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi(m, v43, v195, int32(2), int32(4))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	if v242 != 0 {
		v248 = v197
		v249 = v198
		v256 = v205
		goto L5
	} else {
		goto L43
	}
L43:
	;
	v302 = int32(0)
	v305 = v195
	goto L4
L44:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 860, 4)))
	m.T0[v269].(func(*base.Module, int32, int32))(m, v22+int32(8), l0)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L1
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	if v278 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v265, v43, v272, int32(0), int32(1))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L1
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	v302 = v49
	v305 = v3
	goto L4
L50:
	;
	goto L51
L51:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 860, 4)))
	m.T0[v285].(func(*base.Module, int32, int32))(m, v22+int32(8), l0)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L1
	} else {
		goto L52
	}
L52:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v281, v45, v288, v256, int32(1))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v302 = v49
	v305 = v3
	goto L4
}
