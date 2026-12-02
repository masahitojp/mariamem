package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_Base16_Decode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v125 int32
	_ = v125
	v5 = int32(0)
	v11 = int32(-173)
	if l0 == v5 {
		v125 = v11
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v125
L2:
	;
	if l2 == int32(0) {
		v125 = v11
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l3 == int32(0) {
		v125 = v11
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l1 == int32(1) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v114
	v125 = int32(0)
	goto L1
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v20 == int32(0) {
		v125 = v11
		goto L1
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	if l1&int32(1) != 0 {
		v125 = v11
		goto L1
	} else {
		goto L12
	}
L9:
	;
	v23 = int32(-154)
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v26 = v24 - int32(48)
	if base.Ui32(int32(54)) < base.Ui32(v26&int32(255)) {
		v125 = v23
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if int64(1)<<(uint(base.I64_extend_i32_u(v26))%64)&int64(562949945162752) != int64(0) {
		v125 = v23
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26&int32(255)+int32(15941072))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v42)
	v114 = int32(1)
	goto L5
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v48) < base.Ui32(int32(base.Ui32(l1)>>(uint(int32(1))%32))) {
		v125 = int32(-132)
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if l1 == int32(0) {
		v114 = v5
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v54 = l0
	v55 = l1
	v59 = v5
	goto L15
L15:
	;
	v64 = int32(-154)
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v67 = v65 - int32(48)
	v69 = v67 & int32(255)
	if base.Ui32(int32(54)) < base.Ui32(v69) {
		v125 = v64
		goto L1
	} else {
		goto L17
	}
L16:
	;
	v114 = v106
	goto L5
L17:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(1))), 0, 1))))
	v76 = v74 - int32(48)
	v78 = v76 & int32(255)
	if base.Ui32(int32(54)) < base.Ui32(v78) {
		v125 = v64
		goto L1
	} else {
		goto L18
	}
L18:
	;
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949945162752))>>(uint(base.I64_extend_i32_u(v67))%64)))&int32(1) != 0 {
		v125 = v64
		goto L1
	} else {
		goto L19
	}
L19:
	;
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949945162752))>>(uint(base.I64_extend_i32_u(v76))%64)))&int32(1) != 0 {
		v125 = v64
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v94 = int32(15941072)
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v69)), 0, 1))))
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+v78)), 0, 1))))
	v101 = v96<<(uint(int32(4))%32) | v100
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v59)), 0, 1))) = uint8(v101)
	v103 = int32(2)
	v106 = v59 + int32(1)
	v108 = v55 - v103
	if v108 != 0 {
		v54 = v54 + v103
		v55 = v108
		v59 = v106
		goto L15
	} else {
		goto L21
	}
L21:
	;
	goto L16
}
func F_basic_stats_collector_walk(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v10 int64
	_ = v10
	var v14 int64
	_ = v14
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8))) = v4 + int64(1)
	if l1 == int32(1) {
		v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v10 + int64(1)
	} else {
	}
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v14 + base.I64_extend_i32_u(l1)
	return int32(0)
}
func F_bin2decimal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v380 int32
	_ = v380
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v430 int32
	_ = v430
	v16 = m.G0
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v18 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v19 = l2 - l3
	v20 = int32(9)
	v21 = base.I32_div_s(v19, v20)
	v22 = int32(-36)
	v24 = int32(2)
	v27 = int32(16035104)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21*v22+v19<<(uint(v24)%32)+v27)), 0, 4)))
	v31 = base.I32_div_u_s(l3, v20)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31*v22+l3<<(uint(v24)%32)+v27)), 0, 4)))
	v44 = v29 + (v21+v31)<<(uint(v24)%32) + v43
	v49 = v16 - (v44+int32(15))&int32(-16)
	m.G0 = v49
	if v44 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	base.MemoryCopy(m, v49, l0, v44)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	v54 = v52 ^ int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v54)
	v58 = int32(0)
	v59 = int32(-9)
	v61 = v21*v59 + v19
	v64 = v21 + base.B2i32(v58 < v61)
	v67 = v31*v59 + l3
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v64+(base.B2i32(v58 < v67)+v31) <= v72 {
		v92 = v49
		v93 = v21
		v94 = v61
		v95 = v67
		v96 = v31
		v97 = v58
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v98 = int32(-1)
	v99 = v18>>(uint(int32(7))%32) ^ v98
	v100 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v96*v100 + v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v93*v100 + v94
	v113 = int32(base.Ui32((v18^v98)&int32(128)) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v113)
	if v94 == int32(0) {
		v187 = v92
		v189 = v17
		goto L15
	} else {
		goto L16
	}
L5:
	;
	if v64 <= v72 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v92 = v49
	v93 = v21
	v94 = v61
	v95 = int32(0)
	v96 = v72 - v64
	v97 = int32(1)
	goto L4
L7:
	;
	goto L8
L8:
	;
	v78 = int32(2)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61<<(uint(v78)%32)+int32(16035104))), 0, 4)))
	v88 = int32(0)
	v92 = v49 + v82 + (v21-v72)<<(uint(v78)%32)
	v93 = v72
	v94 = v88
	v95 = v88
	v96 = v88
	v97 = v78
	goto L4
L9:
	;
	m.G0 = v16
	return v430
L10:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v418 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4))) = v418
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v418)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	v430 = v408
	goto L9
L11:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v398 != 0 {
		goto L55
	} else {
		goto L56
	}
L12:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(0)-v95)<<(uint(int32(2))%32)+int32(16035060))), 0, 4)))
	v389 = v387 * (v380 ^ v99)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = v389
	if base.Ui32(v389) <= base.Ui32(int32(999999999)) {
		goto L11
	} else {
		goto L54
	}
L13:
	;
	v375 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))))
	v380 = v375
	goto L12
L14:
	;
	F_abort(m)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L52
	} else {
		goto L53
	}
L15:
	;
	v194 = v93 << (uint(int32(2)) % 32)
	if v194 != 0 {
		goto L29
	} else {
		goto L30
	}
L16:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94<<(uint(int32(2))%32)+int32(16035104))), 0, 4)))
	switch v121 - int32(1) {
	case 0:
		goto L18
	case 1:
		goto L21
	case 2:
		goto L20
	case 3:
		goto L19
	default:
		goto L14
	}
L17:
	;
	v165 = v164 ^ v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v165
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94<<(uint(int32(2))%32)+int32(16035028))), 0, 4)))
	if base.Ui32(v171) <= base.Ui32(v165) {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v159 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v164 = v159
	goto L17
L19:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v154 = int32(8)
	v164 = int32(base.Ui32((v148^base.I32_rotr(v148, int32(16)))&int32(-16711936))>>(uint(v154)%32)) ^ base.I32_rotr(v148, v154)
	goto L17
L20:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1, 1))))
	v133 = v131 << (uint(int32(8)) % 32)
	v134 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v138 = v134 & int32(255) << (uint(int32(16)) % 32)
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 2, 1))))
	if v134 < int32(0) {
		v164 = v133 | v139 | v138 | int32(-16777216)
		goto L17
	} else {
		goto L22
	}
L21:
	;
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))))
	v125 = int32(8)
	v164 = base.I32_extend16_s(v124<<(uint(v125)%32) | int32(base.Ui32(v124)>>(uint(v125)%32)))
	goto L17
L22:
	;
	v164 = v138 | v139 | v133
	goto L17
L23:
	;
	v408 = int32(8)
	goto L10
L24:
	;
	goto L25
L25:
	;
	v174 = v92 + v121
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.B2i32(v99 == v164)&base.B2i32(base.Ui32(v17) <= base.Ui32(v176)) == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v187 = v174
	v189 = v17 + int32(4)
	goto L15
L27:
	;
	goto L28
L28:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v183 - v94
	v187 = v174
	v189 = v17
	goto L15
L29:
	;
	v198 = v187
	v203 = v189
	goto L32
L30:
	;
	v245 = v187
	v250 = v189
	goto L31
L31:
	;
	if v96 != 0 {
		goto L40
	} else {
		goto L41
	}
L32:
	;
	v211 = int32(8)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v222 = int32(base.Ui32((v212^base.I32_rotr(v212, int32(16)))&int32(-16711936))>>(uint(v211)%32)) ^ base.I32_rotr(v212, v211)
	v223 = v222 ^ v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = v223
	if base.Ui32(int32(999999999)) < base.Ui32(v223) {
		v408 = v211
		goto L10
	} else {
		goto L34
	}
L33:
	;
	v245 = v241
	v250 = v239
	goto L31
L34:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.B2i32(v99 == v222)&base.B2i32(base.Ui32(v203) <= base.Ui32(v228)) == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v241 = v198 + int32(4)
	if base.Ui32(v241) < base.Ui32(v187+v194) {
		v198 = v241
		v203 = v239
		goto L32
	} else {
		goto L39
	}
L36:
	;
	v239 = v203 + int32(4)
	goto L35
L37:
	;
	goto L38
L38:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v235 - int32(9)
	v239 = v203
	goto L35
L39:
	;
	goto L33
L40:
	;
	v263 = v245
	v268 = v250
	goto L43
L41:
	;
	v299 = v245
	v304 = v250
	goto L42
L42:
	;
	if v95 == int32(0) {
		goto L11
	} else {
		goto L47
	}
L43:
	;
	v276 = int32(8)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v288 = int32(base.Ui32((v277^base.I32_rotr(v277, int32(16)))&int32(-16711936))>>(uint(v276)%32)) ^ base.I32_rotr(v277, v276) ^ v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4))) = v288
	if base.Ui32(int32(999999999)) < base.Ui32(v288) {
		v408 = v276
		goto L10
	} else {
		goto L45
	}
L44:
	;
	v299 = v295
	v304 = v293
	goto L42
L45:
	;
	v292 = int32(4)
	v293 = v268 + v292
	v295 = v263 + v292
	if base.Ui32(v295) < base.Ui32(v245+v96<<(uint(int32(2))%32)) {
		v263 = v295
		v268 = v293
		goto L43
	} else {
		goto L46
	}
L46:
	;
	goto L44
L47:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95<<(uint(int32(2))%32)+int32(16035104))), 0, 4)))
	switch v318 - int32(1) {
	case 0:
		goto L13
	case 1:
		goto L50
	case 2:
		goto L49
	case 3:
		goto L48
	default:
		goto L14
	}
L48:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	v351 = int32(8)
	v380 = int32(base.Ui32((v345^base.I32_rotr(v345, int32(16)))&int32(-16711936))>>(uint(v351)%32)) ^ base.I32_rotr(v345, v351)
	goto L12
L49:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 1, 1))))
	v330 = v328 << (uint(int32(8)) % 32)
	v331 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))))
	v335 = v331 & int32(255) << (uint(int32(16)) % 32)
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 2, 1))))
	if v331 < int32(0) {
		v380 = v336 | v330 | v335 | int32(-16777216)
		goto L12
	} else {
		goto L51
	}
L50:
	;
	v321 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 2))))
	v322 = int32(8)
	v380 = base.I32_extend16_s(v321<<(uint(v322)%32) | int32(base.Ui32(v321)>>(uint(v322)%32)))
	goto L12
L51:
	;
	v380 = v336 | v335 | v330
	goto L12
L52:
	;
	return int32(0)
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	v408 = int32(8)
	goto L10
L55:
	;
	m.G0 = v16
	return v97
L56:
	;
	goto L57
L57:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v401 != 0 {
		v430 = v97
		goto L9
	} else {
		goto L58
	}
L58:
	;
	v408 = v97
	goto L10
}
