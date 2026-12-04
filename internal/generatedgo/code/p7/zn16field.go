package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Field_time_hires10store_TIMEEPK13st_mysql_time(m *base.Module, l0 int32, l1 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v7 int64
	_ = v7
	var v8 int64
	_ = v8
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v12 int64
	_ = v12
	var v22 int64
	_ = v22
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v135 int32
	_ = v135
	var v139 int64
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v168 int32
	_ = v168
	var v190 int32
	_ = v190
	var v205 int32
	_ = v205
	v6 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v7 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
	v8 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v9 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))))
	v10 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))))
	v11 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))))
	v12 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
	v22 = int64(60)
	v30 = v6 + (v7+(v8+(v9+(v10+(v11+v12*int64(13))<<(uint(int64(5))%64))*int64(24))*v22)*v22)*int64(1000000)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
	if v32 != 0 {
		v33 = int64(0) - v30
	} else {
		v33 = v30
	}
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v36)<<(uint(int32(3))%32))), 18550368, 8)))
	v41 = base.I64_div_s(v33, v40)
	v42 = v34 + v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36<<(uint(int32(2))%32))), 18770256, 4)))
	switch v46 - int32(1) {
	case 0:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v42)
	case 1:
		v50 = base.I32_wrap_i64(v42)
		v51 = int32(8)
		v57 = v50<<(uint(v51)%32) | int32(base.Ui32(v50&int32(65280))>>(uint(v51)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 2))) = uint16(v57)
	case 2:
		v60 = int64(base.Ui64(v42) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v60)
		v62 = base.I32_wrap_i64(v42)
		v63 = int32(8)
		v69 = v62<<(uint(v63)%32) | int32(base.Ui32(v62&int32(65280))>>(uint(v63)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 2))) = uint16(v69)
	case 3:
		v71 = base.I32_wrap_i64(v42)
		v85 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v71) >> (uint(int32(24)) % 32)))
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v71)>>(uint(int32(16))%32)))
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v71)>>(uint(int32(8))%32)))
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v71)
		base.Simd_p_v128_store32_lane(m, v43, v85, v85, __sv1, __sv1__h)
	case 4:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 1))) = uint8(v42)
		v93 = base.I32_wrap_i64(v42)
		v106 = int32(0)
		__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v42) >> (uint(int64(32)) % 64))))
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v93)>>(uint(int32(24))%32)))
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v93)>>(uint(int32(16))%32)))
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v93)>>(uint(int32(8))%32)))
		base.Simd_p_v128_store32_lane(m, v43, v106, v106, __sv5, __sv5__h)
	case 5:
		v109 = base.I32_wrap_i64(v42)
		v110 = int32(8)
		v116 = v109<<(uint(v110)%32) | int32(base.Ui32(v109&int32(65280))>>(uint(v110)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 2))) = uint16(v116)
		v135 = int32(0)
		__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v42) >> (uint(int64(40)) % 64))))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v42)>>(uint(int64(32))%64))))
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v109)>>(uint(int32(24))%32)))
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v109)>>(uint(int32(16))%32)))
		base.Simd_p_v128_store32_lane(m, v43, v135, v135, __sv9, __sv9__h)
	case 6:
		v139 = int64(base.Ui64(v42) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 1))) = uint8(v139)
		v141 = base.I32_wrap_i64(v42)
		v142 = int32(8)
		v148 = v141<<(uint(v142)%32) | int32(base.Ui32(v141&int32(65280))>>(uint(v142)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 5, 2))) = uint16(v148)
		v168 = int32(0)
		__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v42) >> (uint(int64(48)) % 64))))
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v42)>>(uint(int64(40))%64))))
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v42)>>(uint(int64(32))%64))))
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v141)>>(uint(int32(24))%32)))
		base.Simd_p_v128_store32_lane(m, v43, v168, v168, __sv13, __sv13__h)
	case 7:
		v190 = base.I32_wrap_i64(v42)
		v205 = int32(0)
		__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v42) >> (uint(int64(56)) % 64))))
		__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v42)>>(uint(int64(48))%64))))
		__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v42)>>(uint(int64(40))%64))))
		__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v42)>>(uint(int64(32))%64))))
		__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v190)>>(uint(int32(24))%32)))
		__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v190)>>(uint(int32(16))%32)))
		__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v190)>>(uint(int32(8))%32)))
		__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v190)
		base.Simd_p_v128_store64_lane(m, v43, v205, v205, __sv17, __sv17__h)
	default:
	}
	return
}
func F__ZN16Field_time_hires8get_dateEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v56 int64
	_ = v56
	var v60 int64
	_ = v60
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v69 int64
	_ = v69
	var v73 int64
	_ = v73
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v91 int64
	_ = v91
	var v101 int64
	_ = v101
	var v112 int64
	_ = v112
	var v124 int64
	_ = v124
	var v133 int64
	_ = v133
	var v141 int64
	_ = v141
	var v147 int64
	_ = v147
	var v153 int64
	_ = v153
	var v154 int64
	_ = v154
	var v156 int64
	_ = v156
	var v158 int64
	_ = v158
	var v161 int64
	_ = v161
	var v163 int64
	_ = v163
	var v165 int64
	_ = v165
	var v167 int64
	_ = v167
	var v189 int64
	_ = v189
	var v195 int64
	_ = v195
	var v196 int64
	_ = v196
	var v198 int64
	_ = v198
	var v199 int32
	_ = v199
	var v205 int64
	_ = v205
	var v206 int64
	_ = v206
	var v209 int64
	_ = v209
	var v211 int64
	_ = v211
	var v213 int64
	_ = v213
	var v215 int64
	_ = v215
	var v216 int64
	_ = v216
	var v217 int64
	_ = v217
	var v218 int64
	_ = v218
	var v221 int64
	_ = v221
	var v223 int64
	_ = v223
	var v227 int64
	_ = v227
	var v230 int64
	_ = v230
	var v233 int32
	_ = v233
	var v236 int64
	_ = v236
	var v239 int32
	_ = v239
	var v242 int64
	_ = v242
	var v245 int32
	_ = v245
	var v258, v258__h uint64
	_, _ = v258, v258__h
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = l2 & int32(8388612)
	if v13 == int32(8388608) {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v16 != 0 {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
			v22 = v17
		} else {
			v18 = m.G1
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(372))), 0, 4)))
			v22 = v21
		}
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2516, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1056, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16248, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v29
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v26
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v22, int32(1), int32(1264), v25, v10)
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			m.G0 = v10 + int32(16)
			return base.B2i32(v13 == int32(8388608))
		}
	} else {
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39<<(uint(int32(2))%32))), 18770256, 4)))
		switch v42 - int32(1) {
		case 0:
			v45 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
			v189 = v45
		case 1:
			v46 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
			v47 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
			v189 = v46 | v47<<(uint(int64(8))%64)
		case 2:
			v51 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
			v52 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
			v56 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
			v189 = v51 | v52<<(uint(int64(8))%64) | v56<<(uint(int64(16))%64)
		case 3:
			v60 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 3, 1))))
			v61 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
			v65 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
			v69 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
			v189 = v60 | v61<<(uint(int64(8))%64) | v65<<(uint(int64(16))%64) | v69<<(uint(int64(24))%64)
		case 4:
			v73 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(1))), 0, 4)))
			v84 = int32(8)
			v189 = v73<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v78^base.I32_rotr(v78, int32(16)))&int32(-16711936))>>(uint(v84)%32))^base.I32_rotr(v78, v84))
		case 5:
			v91 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))))
			v101 = int64(8)
			v112 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(4))), 0, 2))))
			v189 = v91<<(uint(int64(40))%64)&int64(280375465082880) | v91<<(uint(int64(24))%64)&int64(1095216660480) | (v91<<(uint(v101)%64)&int64(4278190080) | int64(base.Ui64(v91)>>(uint(v101)%64))&int64(16711680) | (v112<<(uint(v101)%64)&int64(65280) | int64(base.Ui64(v112<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
		case 6:
			v124 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))))
			v133 = int64(16)
			v141 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 2))))
			v147 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 6, 1))))
			v189 = v124<<(uint(int64(48))%64)&int64(71776119061217280) | (v124<<(uint(int64(32))%64)&int64(280375465082880) | v124<<(uint(v133)%64)&int64(1095216660480)) | (v124&int64(4278190080) | v141<<(uint(v133)%64)&int64(16711680) | (v147 | v141&int64(65280)))
		case 7:
			v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8)))
			v154 = int64(56)
			v156 = int64(65280)
			v158 = int64(40)
			v161 = int64(16711680)
			v163 = int64(24)
			v165 = int64(4278190080)
			v167 = int64(8)
			v189 = v153<<(uint(v154)%64) | v153&v156<<(uint(v158)%64) | (v153&v161<<(uint(v163)%64) | v153&v165<<(uint(v167)%64)) | (int64(base.Ui64(v153)>>(uint(v167)%64))&v165 | int64(base.Ui64(v153)>>(uint(v163)%64))&v161 | (int64(base.Ui64(v153)>>(uint(v158)%64))&v156 | int64(base.Ui64(v153)>>(uint(v154)%64))))
		default:
			v189 = int64(0)
		}
		v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v39)<<(uint(int32(3))%32))), 18550368, 8)))
		v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
		v198 = v195 * (v189 - v196)
		v199 = int32(2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v199
		v205 = int64(63)
		v206 = int64(base.Ui64(v198) >> (uint(v205) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v206)
		v209 = v198 >> (uint(v205) % 64)
		v211 = v198 ^ v209 - v209
		v213 = base.I64_div_u_s(v211, int64(35942400000000))
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = uint32(v213)
		v215 = int64(1000000)
		v216 = base.I64_div_u_s(v211, v215)
		v217 = int64(60)
		v218 = base.I64_rem_u_s(v216, v217)
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = uint32(v218)
		v221 = base.I64_div_u_s(v211, int64(60000000))
		v223 = base.I64_rem_u_s(v221, v217)
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = uint32(v223)
		v227 = v211 - v216*v215
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = uint32(v227)
		v230 = base.I64_div_u_s(v211, int64(3600000000))
		v233 = base.I32_rem_u_s(base.I32_wrap_i64(v230), int32(24))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v233
		v236 = base.I64_div_u_s(v211, int64(86400000000))
		v239 = base.I32_wrap_i64(v236) & int32(31)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v239
		v242 = base.I64_div_u_s(v211, int64(2764800000000))
		v245 = base.I32_rem_u_s(base.I32_wrap_i64(v242), int32(13))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v245
		switch v199 {
		case 0:
			v258, v258__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l1+int32(12), int32(0), v258, v258__h)
		default:
		case 2:
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = (v245<<(uint(int32(5))%32)|v239)*int32(24) + v233
		}
		m.G0 = v10 + int32(16)
		return base.B2i32(v13 == int32(8388608))
	}
}
func F__ZN16Field_timestamp08set_timeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v8 != 0 {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
		v13 = v9 & (v10 ^ int32(-1))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v13)
	} else {
	}
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v15 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
		v21 = v16
	} else {
		v17 = m.G1
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(372))), 0, 4)))
		v21 = v20
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(0)
	v24 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 7416, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 584, 4)))
	m.T0[v27].(func(*base.Module, int32, int32))(m, l0, v6)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		m.G0 = v6 + int32(16)
		return int32(0)
	}
}
func F__ZN16Field_timestampf7set_maxEv(m *base.Module, l0 int32) {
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v3 != 0 {
		v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))))
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
		v8 = v4 & (v5 ^ int32(-1))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v8)
	} else {
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 3, 1))) = uint8(v11)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2, 1))) = uint8(v11)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))) = uint8(v11)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v20 = int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v20)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v23 = int32(63)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 6, 1))) = uint8(v23)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v26 = int32(66)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 5, 1))) = uint8(v26)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v29 = int32(15)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 1))) = uint8(v29)
	return
}
