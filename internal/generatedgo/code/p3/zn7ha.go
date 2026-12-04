package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7ha_heap15disable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v85 int32
	_ = v85
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v85 = int32(131)
	goto L3
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 164, 4)))
	if v12 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	return v85
L4:
	;
	v17 = int32(112)
	v18 = int32(0)
	goto L7
L5:
	;
	goto L6
L6:
	;
	v85 = int32(0)
	goto L3
L7:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 84, 4)))
	v23 = v22 + v17
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(100))), 0, 1))))
	if v26 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = v61
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 164, 4))) = int32(0)
	goto L6
L9:
	;
	v60 = v18 + int32(1)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 164, 4)))
	if base.Ui32(v60) < base.Ui32(v61) {
		v17 = v17 + int32(464)
		v18 = v60
		goto L7
	} else {
		goto L19
	}
L10:
	;
	v30 = F_delete_tree(m, v23, int32(0))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v35 = v23 - int32(28)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if v36 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	return int32(0)
L14:
	;
	goto L9
L15:
	;
	v38 = v23 - int32(92)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v41 = F_hp_free_level(m, v38, v36, v39, int32(0))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L13
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v44 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(8))), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23-int32(16))), 0, 4))) = v44
	goto L9
L18:
	;
	goto L17
L19:
	;
	goto L8
}
func F__ZN7ha_heap20indexes_are_disabledEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 164, 4)))
	if v4 != 0 {
		v9 = int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 172, 4)))
		v9 = base.B2i32(v6 != int32(0))
	}
	return v9
}
func F__ZN7ha_heap4openEPKcij(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v380 int32
	_ = v380
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = int32(1)
	v16 = int32(base.Ui32(l3)>>(uint(int32(9))%32)) & v12
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1264, 1))) = uint8(v16)
	if v16 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v10 - int32(-64)
	return v380
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(4)
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1260, 4))) = v368 - int32(1)
	v380 = int32(0)
	goto L1
L3:
	;
	v20 = int32(0)
	v22 = F___pthread_mutex_lock(m, int32(18968716))
	mBase = m.M
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750472, 0, 4)))
	if v24 == v20 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v174 = v12
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = int32(0)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v182 = F__ZL27heap_prepare_hp_create_infoP5TABLEbP19st_heap_create_info(m, v179, v174, v8+int32(-56))
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L26
	} else {
		goto L44
	}
L6:
	;
	v157 = F___pthread_mutex_unlock(m, int32(18968716))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = v153
	if v153 != 0 {
		v361 = v153
		goto L2
	} else {
		goto L38
	}
L7:
	;
	v143 = m.G1
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(368))), 0, 4)))
	goto L37
L8:
	;
	v33 = v24
	goto L9
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 184, 4)))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v39 == int32(0) {
		v62 = v38
		v63 = v39
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750480, 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 168, 4)))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 317, 1))))
	if v75 != 0 {
		goto L23
	} else {
		goto L24
	}
L11:
	;
	if v63-v62 != 0 {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	goto L11
L13:
	;
	if v38 != v39 {
		v62 = v38
		v63 = v39
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v43 = int32(1)
	v47 = l1 + v43
	v48 = v35 + v43
	goto L15
L15:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if v52 == int32(0) {
		v62 = v51
		v63 = v52
		goto L12
	} else {
		goto L17
	}
L16:
	;
	v62 = v51
	v63 = v52
	goto L12
L17:
	;
	v55 = int32(1)
	if v51 == v52 {
		v47 = v47 + v55
		v48 = v48 + v55
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if v65 != 0 {
		v33 = v65
		goto L9
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L10
L22:
	;
	goto L7
L23:
	;
	v76 = int32(65568)
	goto L25
L24:
	;
	v76 = int32(32)
	goto L25
L25:
	;
	v77 = F_my_malloc(m, v68<<(uint(int32(1))%32)+int32(388), v76)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	return int32(0)
L27:
	;
	if v77 == int32(0) {
		v153 = v77
		goto L6
	} else {
		goto L28
	}
L28:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 176, 4))) = v83 + int32(1)
	v90 = v77 + int32(332)
	v91 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 32, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4))) = v34 + int32(200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 20, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 40, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 24, 4))) = v91
	goto L29
L29:
	;
	v105 = v77 + int32(388)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 40, 4))) = v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v34
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 28, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 20, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 44, 4))) = v108 + v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 384, 4))) = v77
	v117 = int32(27750468)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750468, 0, 4)))
	v121 = v77 + int32(376)
	if v119 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750468, 0, 4))) = v121
	v153 = v77
	goto L6
L31:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v123 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = v119
	goto L30
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4))) = v121
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v127 = v125
	goto L36
L35:
	;
	v127 = int32(0)
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4))) = v119
	goto L30
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = int32(44)
	v153 = v20
	goto L6
L38:
	;
	v159 = m.G1
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(368))), 0, 4)))
	goto L39
L39:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	if v163 != int32(44) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v361 = v166
	goto L2
L41:
	;
	goto L42
L42:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1264, 1))))
	v174 = base.B2i32(v167 != int32(0))
	goto L5
L43:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v380 = base.B2i32(v355 == int32(0))
	goto L1
L44:
	;
	if v182 != 0 {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v184 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 58, 1))) = uint8(v184)
	v192 = F_heap_create(m, l1, v8+int32(-56), l0+int32(1244), v8+int32(-57))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L26
	} else {
		goto L46
	}
L46:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	F_my_free(m, v194)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L26
	} else {
		goto L47
	}
L47:
	;
	if v192 != 0 {
		goto L43
	} else {
		goto L48
	}
L48:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 7, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 1))) = uint8(base.B2i32(v197 != int32(0)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1264, 1))))
	if v202 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = v331
	if v331 != 0 {
		v361 = v331
		goto L2
	} else {
		goto L76
	}
L50:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750480, 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 168, 4)))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 317, 1))))
	if v212 != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	v252 = F___pthread_mutex_lock(m, int32(18968716))
	mBase = m.M
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750480, 0, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 168, 4)))
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 317, 1))))
	if v262 != 0 {
		goto L61
	} else {
		goto L62
	}
L53:
	;
	v213 = int32(65568)
	goto L55
L54:
	;
	v213 = int32(32)
	goto L55
L55:
	;
	v214 = F_my_malloc(m, v205<<(uint(int32(1))%32)+int32(388), v213)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L26
	} else {
		goto L56
	}
L56:
	;
	if v214 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 176, 4))) = v216 + int32(1)
	v223 = v214 + int32(332)
	v224 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 32, 4))) = v224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 12, 4))) = v201 + int32(200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 20, 4))) = v224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = v224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 40, 4))) = v224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 16, 4))) = v224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 24, 4))) = v224
	goto L60
L58:
	;
	goto L59
L59:
	;
	v331 = v214
	goto L49
L60:
	;
	v238 = v214 + int32(388)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 40, 4))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = v201
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 28, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 20, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 44, 4))) = v241 + v238
	goto L59
L61:
	;
	v263 = int32(65568)
	goto L63
L62:
	;
	v263 = int32(32)
	goto L63
L63:
	;
	v264 = F_my_malloc(m, v255<<(uint(int32(1))%32)+int32(388), v263)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L26
	} else {
		goto L64
	}
L64:
	;
	if v264 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 176, 4))) = v266 + int32(1)
	v273 = v264 + int32(332)
	v274 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 32, 4))) = v274
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 12, 4))) = v201 + int32(200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 20, 4))) = v274
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = v274
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 40, 4))) = v274
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 16, 4))) = v274
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 24, 4))) = v274
	goto L68
L66:
	;
	goto L67
L67:
	;
	v326 = F___pthread_mutex_unlock(m, int32(18968716))
	mBase = m.M
	v331 = v264
	goto L49
L68:
	;
	v288 = v264 + int32(388)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 40, 4))) = v288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4))) = v201
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 28, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 12, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 20, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 44, 4))) = v288 + v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 384, 4))) = v264
	v300 = int32(27750468)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750468, 0, 4)))
	v304 = v264 + int32(376)
	if v302 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750468, 0, 4))) = v304
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 176, 4))) = v319 - int32(1)
	goto L67
L70:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	if v306 != 0 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4))) = v302
	goto L69
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 4, 4))) = v304
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v310 = v308
	goto L75
L74:
	;
	v310 = int32(0)
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = v310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4))) = v304
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4))) = v302
	goto L69
L76:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 4)))
	v334 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1264, 1))))
	if v334 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L43
L78:
	;
	F_hp_free(m, v333)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L26
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v338 = F___pthread_mutex_lock(m, int32(18968716))
	mBase = m.M
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 176, 4)))
	v341 = v339 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 176, 4))) = v341
	if v341 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L77
L82:
	;
	F_hp_free(m, v333)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L26
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v348 = F___pthread_mutex_unlock(m, int32(18968716))
	mBase = m.M
	goto L77
L85:
	;
	goto L84
}
func F__ZN7ha_heap5closeEv(m *base.Module, l0 int32) int32 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1264, 1))))
	if v4 != 0 {
		v5 = F_hp_close(m, v3)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return int32(0)
		} else {
			return v5
		}
	} else {
		v11 = F___pthread_mutex_lock(m, int32(18968716))
		mBase = m.M
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 160, 4))) = int32(0)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 384, 4)))
		if v15 != 0 {
			v16 = int32(27750468)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750468, 0, 4)))
			v20 = v3 + int32(376)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			if v25 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v24
				v27 = v18
			} else {
				v27 = v24
			}
			if v24 != 0 {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v28
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750468, 0, 4))) = v27
		} else {
		}
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 176, 4)))
		v34 = v32 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 176, 4))) = v34
		if v34 != 0 {
			F_my_free(m, v3)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				v46 = F___pthread_mutex_unlock(m, int32(18968716))
				mBase = m.M
				return int32(0)
			}
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
			v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 316, 1))))
			if v37 == int32(0) {
				F_my_free(m, v3)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					v46 = F___pthread_mutex_unlock(m, int32(18968716))
					mBase = m.M
					return int32(0)
				}
			} else {
				F_hp_free(m, v36)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					F_my_free(m, v3)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						v46 = F___pthread_mutex_unlock(m, int32(18968716))
						mBase = m.M
						return int32(0)
					}
				}
			}
		}
	}
}
func F__ZN7ha_heap8rnd_initEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	if l1 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v4 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 36, 4))) = v4
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 12, 4))) = int32(-1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 16, 8))) = int64(-4294967296)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 144, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 316, 4))) = v11
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 148, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 320, 4))) = v13
		v19 = v4
	} else {
		v19 = int32(0)
	}
	return v19
}
func F__ZN7ha_tina10store_lockEP3THDPP16st_thr_lock_data13thr_lock_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	if l3 == int32(-1) {
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1272, 4)))
		if v7 != 0 {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1272, 4))) = l3
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0 + int32(1240)
	return l2 + int32(4)
}
