package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_MakeTLSv1_2(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(515)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v2)
	return
}
func F___multi3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v24 int64
	_ = v24
	var v31 int64
	_ = v31
	v10 = int64(32)
	v11 = int64(base.Ui64(l3) >> (uint(v10) % 64))
	v13 = int64(base.Ui64(l1) >> (uint(v10) % 64))
	v16 = int64(4294967295)
	v17 = l3 & v16
	v19 = l1 & v16
	v20 = v17 * v19
	v24 = int64(base.Ui64(v20)>>(uint(v10)%64)) + v17*v13
	v31 = v19*v11 + v24&v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = l1*l4 + l2*l3 + v11*v13 + int64(base.Ui64(v24)>>(uint(v10)%64)) + int64(base.Ui64(v31)>>(uint(v10)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v20&v16 | v31<<(uint(v10)%64)
	return
}
func F_make_quick_table_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v127 int32
	_ = v127
	var v139 int32
	_ = v139
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v272, v272__h uint64
	_, _ = v272, v272__h
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v295 int32
	_ = v295
	var v304 int32
	_ = v304
	var v322 int32
	_ = v322
	var v334 int32
	_ = v334
	if l4 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v241 = int32(2) << (uint(v40) % 32)
	if v241 <= int32(0) {
		goto L37
	} else {
		goto L38
	}
L2:
	;
	v23 = l1
	v25 = l3
	v26 = l4
	goto L5
L3:
	;
	v170 = l1
	v172 = l3
	goto L4
L4:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v172<<(uint(int32(1))%32))), 0, 2))) = uint16(v189)
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v196 = v191
	v197 = v170
	goto L28
L5:
	;
	v40 = v26 - int32(1)
	v41 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 2))))
	if int32(0) <= v41 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v170 = v168
	v172 = v160
	goto L4
L7:
	;
	v160 = int32(1)<<(uint(v40)%32) | v25
	v161 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 2))))
	if v161 < int32(0) {
		goto L1
	} else {
		goto L25
	}
L8:
	;
	F_make_quick_table_1(m, l0, v23+v41<<(uint(int32(1))%32), l2, v25, v40, l5)
	mBase = m.M
	goto L7
L9:
	;
	goto L10
L10:
	;
	v49 = int32(2) << (uint(v40) % 32)
	if v49 <= int32(0) {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v55 = v41 | (l5-v40)<<(uint(int32(8))%32)
	v57 = v25 << (uint(int32(1)) % 32)
	v58 = l0 + v57
	v60 = l0 + v49 + v57
	v61 = v57 + (l0 + int32(2))
	if base.Ui32(v61) < base.Ui32(v60) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v63 = v60
	goto L14
L13:
	;
	v63 = v61
	goto L14
L14:
	;
	v65 = v63 + (l0 ^ int32(-1)) - v57
	if base.Ui32(int32(14)) <= base.Ui32(v65) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v68 = int32(1)
	v71 = int32(base.Ui32(v65)>>(uint(v68)%32)) + v68
	v73 = v71 & int32(-8)
	v77, v77__h = base.Simd_p_i16x8_splat(v55)
	v84 = v58
	v86 = v73
	goto L18
L16:
	;
	v109 = v58
	goto L17
L17:
	;
	v127 = v109
	goto L22
L18:
	;
	base.Simd_p_v128_store(m, v84, int32(0), v77, v77__h)
	v100 = v86 - int32(8)
	if v100 != 0 {
		v84 = v84 + int32(16)
		v86 = v100
		goto L18
	} else {
		goto L20
	}
L19:
	;
	if v73 == v71 {
		goto L7
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	v109 = v58 + v73<<(uint(v68)%32)
	goto L17
L22:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 2))) = uint16(v55)
	v139 = v127 + int32(2)
	if base.Ui32(v139) < base.Ui32(v58+v49) {
		v127 = v139
		goto L22
	} else {
		goto L24
	}
L23:
	;
	goto L7
L24:
	;
	goto L23
L25:
	;
	v168 = v23 + int32(2) + v161<<(uint(int32(1))%32)
	if v40 != 0 {
		v23 = v168
		v25 = v160
		v26 = v40
		goto L5
	} else {
		goto L26
	}
L26:
	;
	goto L6
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v217
	return
L28:
	;
	v202 = v196 + int32(2)
	v205 = l0 + v196<<(uint(int32(1))%32)
	v206 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 2))))
	if int32(0) <= v206 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v196<<(uint(int32(1))%32)+int32(2))), 0, 2))) = uint16(v218)
	goto L27
L30:
	;
	v218 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 2, 2))))
	if int32(0) <= v218 {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	v209 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 2))) = uint16(v209)
	v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 2))))
	v215 = F_copy_decode_table_1(m, l0, v202, v197+v211<<(uint(int32(1))%32))
	mBase = m.M
	v217 = v215
	goto L30
L32:
	;
	goto L33
L33:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 2))) = uint16(v206)
	v217 = v202
	goto L30
L34:
	;
	v221 = int32(2)
	v225 = v217 + (v196 ^ int32(-1))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v221)), 0, 2))) = uint16(v225)
	v228 = v197 + v221
	v229 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 2))))
	v196 = v217
	v197 = v228 + v229<<(uint(int32(1))%32)
	goto L28
L35:
	;
	goto L36
L36:
	;
	goto L29
L37:
	;
	return
L38:
	;
	v247 = v161 | (l5-v40)<<(uint(int32(8))%32)
	v249 = v160 << (uint(int32(1)) % 32)
	v250 = l0 + v249
	v254 = v250 + v241
	v256 = v250 + int32(2)
	if base.Ui32(v256) < base.Ui32(v254) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v258 = v254
	goto L41
L40:
	;
	v258 = v256
	goto L41
L41:
	;
	v260 = l0 ^ int32(-1) + v258 - v249
	if base.Ui32(int32(14)) <= base.Ui32(v260) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v263 = int32(1)
	v266 = int32(base.Ui32(v260)>>(uint(v263)%32)) + v263
	v268 = v266 & int32(-8)
	v272, v272__h = base.Simd_p_i16x8_splat(v247)
	v279 = v250
	v281 = v268
	goto L45
L43:
	;
	v304 = v250
	goto L44
L44:
	;
	v322 = v304
	goto L49
L45:
	;
	base.Simd_p_v128_store(m, v279, int32(0), v272, v272__h)
	v295 = v281 - int32(8)
	if v295 != 0 {
		v279 = v279 + int32(16)
		v281 = v295
		goto L45
	} else {
		goto L47
	}
L46:
	;
	if v266 == v268 {
		goto L37
	} else {
		goto L48
	}
L47:
	;
	goto L46
L48:
	;
	v304 = v250 + v268<<(uint(v263)%32)
	goto L44
L49:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 2))) = uint16(v247)
	v334 = v322 + int32(2)
	if base.Ui32(v334) < base.Ui32(v241+v250) {
		v322 = v334
		goto L49
	} else {
		goto L51
	}
L50:
	;
	goto L37
L51:
	;
	goto L50
}
func F_myisam_setup_thd_for_repair_thread(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+int32(372))), 0, 4))) = l0
	return
}
