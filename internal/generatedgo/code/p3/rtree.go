package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_rtree_rect_volume(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 float64
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v199 int64
	_ = v199
	var v200 int64
	_ = v200
	var v202 int64
	_ = v202
	var v204 int64
	_ = v204
	var v207 int64
	_ = v207
	var v209 int64
	_ = v209
	var v211 int64
	_ = v211
	var v213 int64
	_ = v213
	var v236 int64
	_ = v236
	var v275 int64
	_ = v275
	var v276 int64
	_ = v276
	var v278 int64
	_ = v278
	var v280 int64
	_ = v280
	var v283 int64
	_ = v283
	var v285 int64
	_ = v285
	var v287 int64
	_ = v287
	var v289 int64
	_ = v289
	var v312 int64
	_ = v312
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v379 int64
	_ = v379
	var v380 int64
	_ = v380
	var v382 int64
	_ = v382
	var v384 int64
	_ = v384
	var v387 int64
	_ = v387
	var v389 int64
	_ = v389
	var v391 int64
	_ = v391
	var v393 int64
	_ = v393
	var v416 int64
	_ = v416
	var v461 float64
	_ = v461
	var v463 int32
	_ = v463
	var v464 float64
	_ = v464
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v489 float64
	_ = v489
	if l2 <= int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return float64(1)
L2:
	;
	goto L3
L3:
	;
	v19 = l0 + int32(20)
	v20 = l1
	v21 = l2
	v24 = float64(1)
	goto L4
L4:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	switch v31 {
	case 0:
		v463 = v31
		v464 = v24
		goto L7
	default:
		v489 = float64(-1)
		goto L6
	case 2:
		goto L19
	case 3:
		goto L18
	case 4:
		goto L14
	case 5:
		goto L10
	case 6:
		goto L9
	case 8:
		goto L17
	case 9:
		goto L13
	case 10:
		goto L12
	case 11:
		goto L11
	case 12:
		goto L16
	case 13:
		goto L15
	case 14:
		goto L20
	}
L5:
	;
	return v489
L6:
	;
	goto L5
L7:
	;
	v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19-int32(4))), 0, 2))))
	v473 = v471 << (uint(int32(1)) % 32)
	v477 = v463 - v473
	if int32(0) < v477 {
		v19 = v19 + int32(48)
		v20 = v20 + v473
		v21 = v477
		v24 = v464
		goto L4
	} else {
		goto L27
	}
L8:
	;
	v463 = v21
	v464 = v461
	goto L7
L9:
	;
	v379 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8)))
	v380 = int64(56)
	v382 = int64(65280)
	v384 = int64(40)
	v387 = int64(16711680)
	v389 = int64(24)
	v391 = int64(4278190080)
	v393 = int64(8)
	v416 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	v461 = base.F64_mul(v24, base.F64_sub(base.F64_reinterpret_i64(v379<<(uint(v380)%64)|v379&v382<<(uint(v384)%64)|(v379&v387<<(uint(v389)%64)|v379&v391<<(uint(v393)%64))|(int64(base.Ui64(v379)>>(uint(v393)%64))&v391|int64(base.Ui64(v379)>>(uint(v389)%64))&v387|(int64(base.Ui64(v379)>>(uint(v384)%64))&v382|int64(base.Ui64(v379)>>(uint(v380)%64))))), base.F64_reinterpret_i64(v416<<(uint(v380)%64)|v416&v382<<(uint(v384)%64)|(v416&v387<<(uint(v389)%64)|v416&v391<<(uint(v393)%64))|(int64(base.Ui64(v416)>>(uint(v393)%64))&v391|int64(base.Ui64(v416)>>(uint(v389)%64))&v387|(int64(base.Ui64(v416)>>(uint(v384)%64))&v382|int64(base.Ui64(v416)>>(uint(v380)%64)))))))
	goto L8
L10:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v352 = int32(16)
	v355 = int32(-16711936)
	v357 = int32(8)
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v461 = base.F64_mul(v24, base.F64_sub(base.F64_promote_f32(base.F32_reinterpret_i32(int32(base.Ui32((v351^base.I32_rotr(v351, v352))&v355)>>(uint(v357)%32))^base.I32_rotr(v351, v357))), base.F64_promote_f32(base.F32_reinterpret_i32(int32(base.Ui32((v364^base.I32_rotr(v364, v352))&v355)>>(uint(v357)%32))^base.I32_rotr(v364, v357)))))
	goto L8
L11:
	;
	v275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8)))
	v276 = int64(56)
	v278 = int64(65280)
	v280 = int64(40)
	v283 = int64(16711680)
	v285 = int64(24)
	v287 = int64(4278190080)
	v289 = int64(8)
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	v461 = base.F64_mul(v24, base.F64_sub(base.F64_convert_i64_u(v275<<(uint(v276)%64)|v275&v278<<(uint(v280)%64)|(v275&v283<<(uint(v285)%64)|v275&v287<<(uint(v289)%64))|(int64(base.Ui64(v275)>>(uint(v289)%64))&v287|int64(base.Ui64(v275)>>(uint(v285)%64))&v283|(int64(base.Ui64(v275)>>(uint(v280)%64))&v278|int64(base.Ui64(v275)>>(uint(v276)%64))))), base.F64_convert_i64_u(v312<<(uint(v276)%64)|v312&v278<<(uint(v280)%64)|(v312&v283<<(uint(v285)%64)|v312&v287<<(uint(v289)%64))|(int64(base.Ui64(v312)>>(uint(v289)%64))&v287|int64(base.Ui64(v312)>>(uint(v285)%64))&v283|(int64(base.Ui64(v312)>>(uint(v280)%64))&v278|int64(base.Ui64(v312)>>(uint(v276)%64)))))))
	goto L8
L12:
	;
	v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8)))
	v200 = int64(56)
	v202 = int64(65280)
	v204 = int64(40)
	v207 = int64(16711680)
	v209 = int64(24)
	v211 = int64(4278190080)
	v213 = int64(8)
	v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	v461 = base.F64_mul(v24, base.F64_sub(base.F64_convert_i64_s(v199<<(uint(v200)%64)|v199&v202<<(uint(v204)%64)|(v199&v207<<(uint(v209)%64)|v199&v211<<(uint(v213)%64))|(int64(base.Ui64(v199)>>(uint(v213)%64))&v211|int64(base.Ui64(v199)>>(uint(v209)%64))&v207|(int64(base.Ui64(v199)>>(uint(v204)%64))&v202|int64(base.Ui64(v199)>>(uint(v200)%64))))), base.F64_convert_i64_s(v236<<(uint(v200)%64)|v236&v202<<(uint(v204)%64)|(v236&v207<<(uint(v209)%64)|v236&v211<<(uint(v213)%64))|(int64(base.Ui64(v236)>>(uint(v213)%64))&v211|int64(base.Ui64(v236)>>(uint(v209)%64))&v207|(int64(base.Ui64(v236)>>(uint(v204)%64))&v202|int64(base.Ui64(v236)>>(uint(v200)%64)))))))
	goto L8
L13:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v174 = int32(16)
	v177 = int32(-16711936)
	v179 = int32(8)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v461 = base.F64_mul(v24, base.F64_sub(base.F64_convert_i32_u(int32(base.Ui32((v173^base.I32_rotr(v173, v174))&v177)>>(uint(v179)%32))^base.I32_rotr(v173, v179)), base.F64_convert_i32_u(int32(base.Ui32((v185^base.I32_rotr(v185, v174))&v177)>>(uint(v179)%32))^base.I32_rotr(v185, v179))))
	goto L8
L14:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v148 = int32(16)
	v151 = int32(-16711936)
	v153 = int32(8)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v461 = base.F64_mul(v24, base.F64_sub(base.F64_convert_i32_s(int32(base.Ui32((v147^base.I32_rotr(v147, v148))&v151)>>(uint(v153)%32))^base.I32_rotr(v147, v153)), base.F64_convert_i32_s(int32(base.Ui32((v159^base.I32_rotr(v159, v148))&v151)>>(uint(v153)%32))^base.I32_rotr(v159, v153))))
	goto L8
L15:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 5, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 1))))
	v128 = int32(8)
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))))
	v132 = int32(16)
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v461 = base.F64_mul(v24, base.F64_convert_i32_s(v126|v127<<(uint(v128)%32)|v131<<(uint(v132)%32)-(v135|v136<<(uint(v128)%32)|v140<<(uint(v132)%32))))
	goto L8
L16:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	v89 = v87 << (uint(int32(8)) % 32)
	v90 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v94 = v90 & int32(255) << (uint(int32(16)) % 32)
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))))
	if v90 < int32(0) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 2))))
	v68 = int32(8)
	v73 = int32(65535)
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))))
	v461 = base.F64_mul(v24, base.F64_sub(base.F64_convert_i32_u((v67<<(uint(v68)%32)|int32(base.Ui32(v67)>>(uint(v68)%32)))&v73), base.F64_convert_i32_u((v76<<(uint(v68)%32)|int32(base.Ui32(v76)>>(uint(v68)%32)))&v73)))
	goto L8
L18:
	;
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 2))))
	v50 = int32(8)
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))))
	v461 = base.F64_mul(v24, base.F64_sub(base.F64_convert_i32_s(base.I32_extend16_s(v49<<(uint(v50)%32)|int32(base.Ui32(v49)>>(uint(v50)%32)))), base.F64_convert_i32_s(base.I32_extend16_s(v57<<(uint(v50)%32)|int32(base.Ui32(v57)>>(uint(v50)%32))))))
	goto L8
L19:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v461 = base.F64_mul(v24, base.F64_sub(base.F64_convert_i32_u((v40+int32(1))&int32(255)), base.F64_convert_i32_u(v40)))
	goto L8
L20:
	;
	v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v461 = base.F64_mul(v24, base.F64_sub(base.F64_convert_i32_s(base.I32_extend8_s(v32+int32(1))), base.F64_convert_i32_s(v32)))
	goto L8
L21:
	;
	v104 = v89 | v95 | v94 | int32(-16777216)
	goto L23
L22:
	;
	v104 = v94 | v95 | v89
	goto L23
L23:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 1))))
	v107 = v105 << (uint(int32(8)) % 32)
	v108 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))))
	v112 = v108 & int32(255) << (uint(int32(16)) % 32)
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 5, 1))))
	if v108 < int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v122 = v107 | v113 | v112 | int32(-16777216)
	goto L26
L25:
	;
	v122 = v112 | v113 | v107
	goto L26
L26:
	;
	v461 = base.F64_mul(v24, base.F64_convert_i32_s(v122-v104))
	goto L8
L27:
	;
	v489 = v464
	goto L6
}
