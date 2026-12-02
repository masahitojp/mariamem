package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK21Field_timestamp_hires13get_timestampEPKhPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v18 int64
	_ = v18
	var v19 int64
	_ = v19
	var v23 int64
	_ = v23
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v32 int64
	_ = v32
	var v36 int64
	_ = v36
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v54 int64
	_ = v54
	var v64 int64
	_ = v64
	var v75 int64
	_ = v75
	var v87 int64
	_ = v87
	var v96 int64
	_ = v96
	var v104 int64
	_ = v104
	var v110 int64
	_ = v110
	var v116 int64
	_ = v116
	var v117 int64
	_ = v117
	var v119 int64
	_ = v119
	var v121 int64
	_ = v121
	var v124 int64
	_ = v124
	var v126 int64
	_ = v126
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v152 int64
	_ = v152
	var v158 int64
	_ = v158
	var v159 int64
	_ = v159
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6<<(uint(int32(2))%32))), 18768016, 4)))
	switch v9 - int32(1) {
	case 0:
		v12 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
		v152 = v12
	case 1:
		v13 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
		v14 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
		v152 = v13 | v14<<(uint(int64(8))%64)
	case 2:
		v18 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
		v19 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
		v23 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
		v152 = v18 | v19<<(uint(int64(8))%64) | v23<<(uint(int64(16))%64)
	case 3:
		v27 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))))
		v28 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
		v32 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
		v36 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
		v152 = v27 | v28<<(uint(int64(8))%64) | v32<<(uint(int64(16))%64) | v36<<(uint(int64(24))%64)
	case 4:
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(5))), 0, 4)))
		v48 = int32(8)
		v152 = base.I64_extend_i32_u(int32(base.Ui32((v42^base.I32_rotr(v42, int32(16)))&int32(-16711936))>>(uint(v48)%32)) ^ base.I32_rotr(v42, v48))
	case 5:
		v54 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))))
		v64 = int64(8)
		v75 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 2))))
		v152 = v54<<(uint(int64(40))%64)&int64(280375465082880) | v54<<(uint(int64(24))%64)&int64(1095216660480) | (v54<<(uint(v64)%64)&int64(4278190080) | int64(base.Ui64(v54)>>(uint(v64)%64))&int64(16711680) | (v75<<(uint(v64)%64)&int64(65280) | int64(base.Ui64(v75<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	case 6:
		v87 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))))
		v96 = int64(16)
		v104 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
		v110 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
		v152 = v87<<(uint(int64(48))%64)&int64(71776119061217280) | (v87<<(uint(int64(32))%64)&int64(280375465082880) | v87<<(uint(v96)%64)&int64(1095216660480)) | (v87&int64(4278190080) | v104<<(uint(v96)%64)&int64(16711680) | (v110 | v104&int64(65280)))
	case 7:
		v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8)))
		v117 = int64(56)
		v119 = int64(65280)
		v121 = int64(40)
		v124 = int64(16711680)
		v126 = int64(24)
		v128 = int64(4278190080)
		v130 = int64(8)
		v152 = v116<<(uint(v117)%64) | v116&v119<<(uint(v121)%64) | (v116&v124<<(uint(v126)%64) | v116&v128<<(uint(v130)%64)) | (int64(base.Ui64(v116)>>(uint(v130)%64))&v128 | int64(base.Ui64(v116)>>(uint(v126)%64))&v124 | (int64(base.Ui64(v116)>>(uint(v121)%64))&v119 | int64(base.Ui64(v116)>>(uint(v117)%64))))
	default:
		v152 = int64(0)
	}
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v6)<<(uint(int32(3))%32))), 18548192, 8)))
	v159 = v158 * v152
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = uint32(v159)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v167 = int32(8)
	return int32(base.Ui32((v161^base.I32_rotr(v161, int32(16)))&int32(-16711936))>>(uint(v167)%32)) ^ base.I32_rotr(v161, v167)
}
func F__ZNK21Field_timestamp_hires3cmpEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int64
	_ = v58
	var v59 int64
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v87 int64
	_ = v87
	var v88 int64
	_ = v88
	var v92 int64
	_ = v92
	var v96 int64
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v149 int32
	_ = v149
	var v160 int64
	_ = v160
	var v170 int64
	_ = v170
	var v172 int64
	_ = v172
	var v176 int64
	_ = v176
	var v179 int32
	_ = v179
	var v181 int64
	_ = v181
	var v184 int64
	_ = v184
	var v186 int64
	_ = v186
	var v188 int64
	_ = v188
	var v193 int32
	_ = v193
	var v204 int64
	_ = v204
	var v216 int64
	_ = v216
	var v228 int64
	_ = v228
	var v237 int64
	_ = v237
	var v243 int64
	_ = v243
	var v245 int64
	_ = v245
	var v248 int64
	_ = v248
	var v251 int64
	_ = v251
	var v252 int64
	_ = v252
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v268 int64
	_ = v268
	var v271 int64
	_ = v271
	var v277 int64
	_ = v277
	var v283 int64
	_ = v283
	var v284 int64
	_ = v284
	var v286 int64
	_ = v286
	var v288 int64
	_ = v288
	var v291 int64
	_ = v291
	var v293 int64
	_ = v293
	var v295 int64
	_ = v295
	var v297 int64
	_ = v297
	var v319 int32
	_ = v319
	var v325 int32
	_ = v325
	var v330 int64
	_ = v330
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v361 int32
	_ = v361
	var v364 int64
	_ = v364
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v13 = int32(8)
	v17 = int32(base.Ui32((v7^base.I32_rotr(v7, int32(16)))&int32(-16711936))>>(uint(v13)%32)) ^ base.I32_rotr(v7, v13)
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18<<(uint(int32(2))%32))), 18768016, 4)))
	switch v21 - int32(1) {
	case 0:
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v30 = int32(8)
		v35 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
		v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
		v361 = int32(base.Ui32((v24^base.I32_rotr(v24, int32(16)))&int32(-16711936))>>(uint(v30)%32)) ^ base.I32_rotr(v24, v30)
		v364 = v35
		v366 = v36
	case 1:
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v43 = int32(8)
		v48 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 5, 1))))
		v49 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
		v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
		v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
		v361 = int32(base.Ui32((v37^base.I32_rotr(v37, int32(16)))&int32(-16711936))>>(uint(v43)%32)) ^ base.I32_rotr(v37, v43)
		v364 = v48 | v49<<(uint(int64(8))%64)
		v366 = v53 | v54<<(uint(v43)%32)
	case 2:
		v58 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
		v59 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 5, 1))))
		v63 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v68 = int32(16)
		v73 = int32(8)
		v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
		v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
		v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
		v361 = int32(base.Ui32((v67^base.I32_rotr(v67, v68))&int32(-16711936))>>(uint(v73)%32)) ^ base.I32_rotr(v67, v73)
		v364 = v58 | v59<<(uint(int64(8))%64) | v63<<(uint(int64(16))%64)
		v366 = v78 | v79<<(uint(v73)%32) | v83<<(uint(v68)%32)
	case 3:
		v87 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 1))))
		v88 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
		v92 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 5, 1))))
		v96 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
		v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v101 = int32(16)
		v104 = int32(-16711936)
		v106 = int32(8)
		v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v361 = int32(base.Ui32((v100^base.I32_rotr(v100, v101))&v104)>>(uint(v106)%32)) ^ base.I32_rotr(v100, v106)
		v364 = v87 | v88<<(uint(int64(8))%64) | v92<<(uint(int64(16))%64) | v96<<(uint(int64(24))%64)
		v366 = int32(base.Ui32((v111^base.I32_rotr(v111, v101))&v104)>>(uint(v106)%32)) ^ base.I32_rotr(v111, v106)
	case 4:
		v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v123 = int32(16)
		v126 = int32(-16711936)
		v128 = int32(8)
		v133 = int32(5)
		v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v133)), 0, 4)))
		v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v133)), 0, 4)))
		v361 = int32(base.Ui32((v122^base.I32_rotr(v122, v123))&v126)>>(uint(v128)%32)) ^ base.I32_rotr(v122, v128)
		v364 = base.I64_extend_i32_u(int32(base.Ui32((v135^base.I32_rotr(v135, v123))&v126)>>(uint(v128)%32)) ^ base.I32_rotr(v135, v128))
		v366 = int32(base.Ui32((v149^base.I32_rotr(v149, v123))&v126)>>(uint(v128)%32)) ^ base.I32_rotr(v149, v128)
	case 5:
		v160 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))))
		v170 = int64(8)
		v172 = int64(4278190080)
		v176 = int64(16711680)
		v179 = int32(8)
		v181 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v179)), 0, 2))))
		v184 = int64(65280)
		v186 = int64(48)
		v188 = int64(56)
		v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v204 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))))
		v216 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v179)), 0, 2))))
		v361 = int32(base.Ui32((v193^base.I32_rotr(v193, int32(16)))&int32(-16711936))>>(uint(v179)%32)) ^ base.I32_rotr(v193, v179)
		v364 = v160<<(uint(int64(40))%64)&int64(280375465082880) | v160<<(uint(int64(24))%64)&int64(1095216660480) | (v160<<(uint(v170)%64)&v172 | int64(base.Ui64(v160)>>(uint(v170)%64))&v176 | (v181<<(uint(v170)%64)&v184 | int64(base.Ui64(v181<<(uint(v186)%64))>>(uint(v188)%64))))
		v366 = base.I32_wrap_i64(v204<<(uint(v170)%64)&v172 | int64(base.Ui64(v204)>>(uint(v170)%64))&v176 | (v216<<(uint(v170)%64)&v184 | int64(base.Ui64(v216<<(uint(v186)%64))>>(uint(v188)%64))))
	case 6:
		v228 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))))
		v237 = int64(16)
		v243 = int64(4278190080)
		v245 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
		v248 = int64(16711680)
		v251 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
		v252 = int64(65280)
		v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v263 = int32(8)
		v268 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))))
		v271 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
		v277 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
		v361 = int32(base.Ui32((v257^base.I32_rotr(v257, int32(16)))&int32(-16711936))>>(uint(v263)%32)) ^ base.I32_rotr(v257, v263)
		v364 = v228<<(uint(int64(48))%64)&int64(71776119061217280) | (v228<<(uint(int64(32))%64)&int64(280375465082880) | v228<<(uint(v237)%64)&int64(1095216660480)) | (v228&v243 | v245<<(uint(v237)%64)&v248 | (v251 | v245&v252))
		v366 = base.I32_wrap_i64(v268&v243 | v271<<(uint(v237)%64)&v248 | (v277 | v271&v252))
	case 7:
		v283 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 8)))
		v284 = int64(56)
		v286 = int64(65280)
		v288 = int64(40)
		v291 = int64(16711680)
		v293 = int64(24)
		v295 = int64(4278190080)
		v297 = int64(8)
		v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v325 = int32(8)
		v330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8)))
		v361 = int32(base.Ui32((v319^base.I32_rotr(v319, int32(16)))&int32(-16711936))>>(uint(v325)%32)) ^ base.I32_rotr(v319, v325)
		v364 = v283<<(uint(v284)%64) | v283&v286<<(uint(v288)%64) | (v283&v291<<(uint(v293)%64) | v283&v295<<(uint(v297)%64)) | (int64(base.Ui64(v283)>>(uint(v297)%64))&v295 | int64(base.Ui64(v283)>>(uint(v293)%64))&v291 | (int64(base.Ui64(v283)>>(uint(v288)%64))&v286 | int64(base.Ui64(v283)>>(uint(v284)%64))))
		v366 = base.I32_wrap_i64(int64(base.Ui64(v330)>>(uint(v297)%64))&v295 | int64(base.Ui64(v330)>>(uint(v293)%64))&v291 | (int64(base.Ui64(v330)>>(uint(v288)%64))&v286 | int64(base.Ui64(v330)>>(uint(v284)%64))))
	default:
		v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v355 = int32(8)
		v361 = int32(base.Ui32((v349^base.I32_rotr(v349, int32(16)))&int32(-16711936))>>(uint(v355)%32)) ^ base.I32_rotr(v349, v355)
		v364 = int64(0)
		v366 = int32(0)
	}
	if base.Ui32(v17) < base.Ui32(v361) {
		v376 = int32(-1)
	} else {
		if base.Ui32(v361) < base.Ui32(v17) {
			v376 = int32(1)
		} else {
			v372 = base.I32_wrap_i64(v364)
			if base.Ui32(v366) < base.Ui32(v372) {
				v376 = int32(-1)
			} else {
				v376 = base.B2i32(base.Ui32(v372) < base.Ui32(v366))
			}
		}
	}
	return v376
}
