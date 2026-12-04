package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"math"
	"unsafe"
)

func F__ZN12Item_extract18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v7 = v5 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v7)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v15)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v24 = base.B2i32(v21 == int32(5))
			if v21 == int32(5) {
				v25 = int32(2)
			} else {
				v25 = int32(7)
			}
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			switch v26 {
			case 0:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769728)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 88, 4)))
				if base.Ui32(int32(1073741823)) < base.Ui32(v31) {
					v36 = int32(-1)
				} else {
					v36 = v31 << (uint(int32(2)) % 32)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v36
				v334 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 1:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769728)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 88, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v56
				v334 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 2:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769728)
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 88, 4)))
				if v63 < int32(0) {
					v68 = int32(-1)
				} else {
					v68 = v63 << (uint(int32(1)) % 32)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v68
				v334 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 3:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769728)
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 88, 4)))
				if v75 < int32(0) {
					v80 = int32(-1)
				} else {
					v80 = v75 << (uint(int32(1)) % 32)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v80
				v334 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 4:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769716)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25 + int32(1)
				v88 = m.G1
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+int32(372))), 0, 4)))
				v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1884, 1))))
				if v94&int32(4) != 0 {
					v97 = int32(64)
				} else {
					v97 = int32(32)
				}
				v334 = v97 | int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 5:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769716)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(3)
				v159 = m.G1
				v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(372))), 0, 4)))
				v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 1884, 1))))
				if v165&int32(4) != 0 {
					v168 = int32(64)
				} else {
					v168 = int32(32)
				}
				v334 = v168 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 6:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769716)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(3)
				v207 = m.G1
				v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+int32(372))), 0, 4)))
				v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1884, 1))))
				if v213&int32(4) != 0 {
					v216 = int32(64)
				} else {
					v216 = int32(32)
				}
				v334 = v216 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 7:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769716)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(3)
				v239 = m.G1
				v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+int32(372))), 0, 4)))
				v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 1884, 1))))
				if v245&int32(4) != 0 {
					v248 = int32(64)
				} else {
					v248 = int32(32)
				}
				v334 = v248 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 8:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769716)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(7)
				v255 = m.G1
				v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+int32(372))), 0, 4)))
				v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 1884, 1))))
				if v261&int32(4) != 0 {
					v264 = int32(64)
				} else {
					v264 = int32(32)
				}
				v334 = v264 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 9:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769728)
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v43 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 4))))
				v45 = v43 * int64(6)
				if base.I32_wrap_i64(int64(base.Ui64(v45)>>(uint(int64(32))%64))) != 0 {
					v50 = int32(-1)
				} else {
					v50 = base.I32_wrap_i64(v45)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v50
				v334 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 10:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769716)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25 + int32(3)
				v105 = m.G1
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+int32(372))), 0, 4)))
				v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 1884, 1))))
				if v111&int32(4) != 0 {
					v114 = int32(64)
				} else {
					v114 = int32(32)
				}
				v334 = v114 | int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 11:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25 + int32(5)
				if v21 == int32(5) {
					v122 = int32(18769716)
				} else {
					v122 = int32(18769752)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v122
				v124 = m.G1
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(372))), 0, 4)))
				v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 1884, 1))))
				if v130&int32(4) != 0 {
					v133 = int32(64)
				} else {
					v133 = int32(32)
				}
				v334 = v133 | int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 12:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25 + int32(7)
				if v21 == int32(5) {
					v141 = int32(18769716)
				} else {
					v141 = int32(18769752)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v141
				v143 = m.G1
				v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(372))), 0, 4)))
				v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 1884, 1))))
				if v149&int32(4) != 0 {
					v152 = int32(64)
				} else {
					v152 = int32(32)
				}
				v334 = v152 | int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 13:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769716)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(5)
				v175 = m.G1
				v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+int32(372))), 0, 4)))
				v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 1884, 1))))
				if v181&int32(4) != 0 {
					v184 = int32(64)
				} else {
					v184 = int32(32)
				}
				v334 = v184 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 14:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769716)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(7)
				v191 = m.G1
				v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+int32(372))), 0, 4)))
				v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 1884, 1))))
				if v197&int32(4) != 0 {
					v200 = int32(64)
				} else {
					v200 = int32(32)
				}
				v334 = v200 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 15:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769716)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(5)
				v223 = m.G1
				v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+int32(372))), 0, 4)))
				v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 1884, 1))))
				if v229&int32(4) != 0 {
					v232 = int32(64)
				} else {
					v232 = int32(32)
				}
				v334 = v232 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 16:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769752)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25 + int32(13)
				v272 = m.G1
				v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(372))), 0, 4)))
				v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 1884, 1))))
				if v278&int32(4) != 0 {
					v281 = int32(64)
				} else {
					v281 = int32(32)
				}
				v334 = v281 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 17:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769752)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(13)
				v288 = m.G1
				v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(372))), 0, 4)))
				v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 1884, 1))))
				if v294&int32(4) != 0 {
					v297 = int32(64)
				} else {
					v297 = int32(32)
				}
				v334 = v297 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 18:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769752)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(11)
				v304 = m.G1
				v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(372))), 0, 4)))
				v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 1884, 1))))
				if v310&int32(4) != 0 {
					v313 = int32(64)
				} else {
					v313 = int32(32)
				}
				v334 = v313 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			case 19:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(18769716)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(9)
				v320 = m.G1
				v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(372))), 0, 4)))
				v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 1884, 1))))
				if v326&int32(4) != 0 {
					v329 = int32(64)
				} else {
					v329 = int32(32)
				}
				v334 = v329 | int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v334
			default:
			}
			return int32(0)
		}
	}
}
func F__ZN12Item_func_eq22date_conds_transformerEP3THDPh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97, v97__h uint64
	_, _ = v97, v97__h
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v18 = v11 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = l1
	v20, v20__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v18, int32(4), v20, v20__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = l0
	v24 = F__ZN22Date_cmp_func_rewriter28check_cond_match_and_prepareEP24Item_bool_rowready_func2(m, v18, l0)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		if v24 == int32(0) {
			m.G0 = v15 + int32(16)
			v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
			F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v131, l0)
			mBase = m.M
			v133 = m.ExcPending
			if v133 != 0 {
				return int32(0)
			} else {
				m.G0 = v11 + int32(32)
				return v131
			}
		} else {
			v30, v30__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v15, int32(0), v30, v30__h)
			v33 = int32(1)
			v35 = F__ZNK22Date_cmp_func_rewriter12create_boundEjjRK10TimeOfDay6(m, v18, v33, v33, v15)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				if v35 == int32(0) {
					m.G0 = v15 + int32(16)
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
					F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v131, l0)
					mBase = m.M
					v133 = m.ExcPending
					if v133 != 0 {
						return int32(0)
					} else {
						m.G0 = v11 + int32(32)
						return v131
					}
				} else {
					v40 = int32(999999)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
					v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 2))))
					v46 = int32(3)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v44)<<(uint(v46)%32))), 18550368, 4)))
					v49 = base.I32_rem_s(v40, v48)
					v52, v52__h = base.Simd_p_i32x4_replace_lane(0x3b00000017, 0x3b, v46, v40-v49)
					base.Simd_p_v128_store(m, v15, int32(0), v52, v52__h)
					v57 = F__ZNK22Date_cmp_func_rewriter12create_boundEjjRK10TimeOfDay6(m, v18, int32(12), int32(31), v15)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						if v57 == int32(0) {
							m.G0 = v15 + int32(16)
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
							F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v131, l0)
							mBase = m.M
							v133 = m.ExcPending
							if v133 != 0 {
								return int32(0)
							} else {
								m.G0 = v11 + int32(32)
								return v131
							}
						} else {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v63 = F_alloc_root(m, v61, int32(224))
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								m.ExcPending = 0
								m.G0 = v15
								F__ZSt9terminatev(m)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v63 == int32(0) {
									m.G0 = v15 + int32(16)
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v131, l0)
									mBase = m.M
									v133 = m.ExcPending
									if v133 != 0 {
										return int32(0)
									} else {
										m.G0 = v11 + int32(32)
										return v131
									}
								} else {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
									v74 = F__ZN14Item_bool_funcC2EP3THDP4ItemS3_S3_(m, v63, l1, v73, v35, v57)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 128, 4))) = int32(16236220)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(16235320)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(132))), 0, 4))) = int32(18769848)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(16760820)
										v89 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 148, 1))) = uint8(v89)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 140, 8))) = int64(1095216660481)
										v93 = int32(18521900)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 136, 4))) = v93
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 152, 4))) = v93
										v97, v97__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v74, int32(156), v97, v97__h)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 172, 2))) = uint16(v89)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 176, 4))) = v93
										base.Simd_p_v128_store(m, v74, int32(180), v97, v97__h)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 196, 2))) = uint16(v89)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 200, 4))) = v93
										base.Simd_p_v128_store(m, v74, int32(204), v97, v97__h)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 220, 2))) = uint16(v89)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 128, 4))) = int32(16761720)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v74
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16760864, 0, 4)))
										v121 = m.T0[v120].(func(*base.Module, int32, int32, int32) int32)(m, v74, l1, v15)
										mBase = m.M
										v122 = m.ExcPending
										if v122 != 0 {
											return int32(0)
										} else {
											if v121 != 0 {
											} else {
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v123
											}
											m.G0 = v15 + int32(16)
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
											F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v131, l0)
											mBase = m.M
											v133 = m.ExcPending
											if v133 != 0 {
												return int32(0)
											} else {
												m.G0 = v11 + int32(32)
												return v131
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
func F__ZN12Item_func_eq29varchar_upper_cmp_transformerEP3THDPh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int64
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v86 int64
	_ = v86
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v118 int64
	_ = v118
	var v120 int64
	_ = v120
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	v10, v10__h = 0x0, 0x0
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 != 0 {
			v161 = l0
			m.G0 = v13 + int32(16)
			return v161
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 14, 1))))
			if v23&int32(8) == int32(0) {
				v161 = l0
				m.G0 = v13 + int32(16)
				return v161
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v31 = F__ZL16is_upper_key_colP4Item(m, v30)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
					v35 = F__ZL16is_upper_key_colP4Item(m, v34)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						if v31|v35 == int32(0) {
							v161 = l0
							m.G0 = v13 + int32(16)
							return v161
						} else {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v42 = F_alloc_root(m, v40, int32(448))
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								m.ExcPending = 0
								m.G0 = v13
								F__ZSt9terminatev(m)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v42 == int32(0) {
									v161 = l0
									m.G0 = v13 + int32(16)
									return v161
								} else {
									v52 = F__ZN4ItemC2EP3THD(m, v42, l1)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 96, 4))) = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 80, 4))) = int32(0)
									v57 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 112, 1))) = uint8(v57)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 104, 8))) = int64(0)
									if v35 != 0 {
										v61 = v35
									} else {
										v61 = v29
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 92, 4))) = v61
									if v31 != 0 {
										v63 = v31
									} else {
										v63 = v30
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 88, 4))) = v63
									v65 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 120, 8))) = v65
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(16362360)
									v70 = v52 + int32(88)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 84, 4))) = v70
									v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 68, 2))))
									v74 = v72 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 68, 2))) = uint16(v74)
									v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 70, 2))))
									v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4))) = int32(18522012)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(16363304)
									v84 = v77 | v76
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 70, 2))) = uint16(v84)
									v86 = int64(80)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 200, 8))) = v86
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 192, 4))) = v52 + int32(210)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 8))) = v65
									v93 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 168, 4))) = v93
									v95 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 164, 1))) = uint8(v95)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 148, 4))) = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 144, 4))) = int32(18769668)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 140, 4))) = v52 + int32(92)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 136, 4))) = v70
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 208, 2))) = uint16(v93)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 300, 8))) = v86
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 309, 1))) = uint8(v93)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 292, 4))) = v52 + int32(310)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 196, 4))) = v93
									v118 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
									v120 = v118 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v120)>>(uint(int64(32))%64))) != 0 {
										v125 = int32(-1)
									} else {
										v125 = base.I32_wrap_i64(v120)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v125
									v127 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 308, 1))) = uint8(v127)
									v129 = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 392, 4))) = v129
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 296, 4))) = v127
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 412, 2))) = uint16(v127)
									v135, v135__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v52, int32(396), v135, v135__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 416, 4))) = v129
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 436, 2))) = uint16(v127)
									base.Simd_p_v128_store(m, v52, int32(420), v10, v10__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(16229556)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 440, 4))) = int32(-1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 128, 4))) = int32(16230468)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v52
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16229600, 0, 4)))
									v155 = m.T0[v154].(func(*base.Module, int32, int32, int32) int32)(m, v52, l1, v13+int32(12))
									mBase = m.M
									v156 = m.ExcPending
									if v156 != 0 {
										return int32(0)
									} else {
										if v155 != 0 {
											v161 = l0
											m.G0 = v13 + int32(16)
											return v161
										} else {
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
											F__ZL27trace_upper_removal_rewriteP3THDP4ItemS2_(m, l1, l0, v157)
											mBase = m.M
											v159 = m.ExcPending
											if v159 != 0 {
												return int32(0)
											} else {
												v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
												v161 = v160
												m.G0 = v13 + int32(16)
												return v161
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
func F__ZN12Item_func_eq8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v5 = int32(1)
	v9 = l0 + v4>>(uint(v5)%32) + int32(136)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v4&v5 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v10)), 0, 4)))
		v16 = v15
	} else {
		v16 = v10
	}
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v9)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v17 == int32(0))
	}
}
func F__ZN12Item_func_if10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4)))
	m.T0[v8].(func(*base.Module, int32))(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m, l0, l1, l2)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return v13
		}
	}
}
func F__ZN12Item_func_in16get_func_mm_treeEP15RANGE_OPT_PARAMP5FieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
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
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v75 int64
	_ = v75
	var v79 int64
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int64
	_ = v93
	var v127 int32
	_ = v127
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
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
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v474 int32
	_ = v474
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	v5 = int32(0)
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 173, 1))))
	if v17 != int32(1) {
		v455 = v5
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v484 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(7), v46)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L10
	} else {
		goto L100
	}
L2:
	;
	return v455
L3:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v20 == int32(1) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v167 != 0 {
		v474 = v163
		goto L1
	} else {
		goto L99
	}
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v23 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 4, 4)))
	v414 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(1), v413)
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L10
	} else {
		goto L89
	}
L8:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
	v359 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(4), v358)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L10
	} else {
		goto L71
	}
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v28)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	if v34 == int32(3) {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = v40
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32, int32) int32)(m, v42, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 20, 4))) = v38
	if v46 == int32(0) {
		v455 = v5
		goto L2
	} else {
		goto L15
	}
L15:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4)))
	if base.Ui32(int32(1000)) < base.Ui32(v53) {
		v455 = v5
		goto L2
	} else {
		goto L16
	}
L16:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
	if v56 == int32(1) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 8)))
	if v59 != int64(0) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	v147 = v52
	v150 = v5
	goto L32
L20:
	;
	if v127 != 0 {
		v455 = v5
		goto L2
	} else {
		goto L31
	}
L21:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 112, 4)))
	v75 = v59
	goto L24
L22:
	;
	goto L23
L23:
	;
	v127 = int32(0)
	goto L20
L24:
	;
	v79 = base.I64_ctz(v75)
	v83 = v63 + base.I32_wrap_i64(v79)*int32(120)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16, 4)))
	if v84 == int32(1) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	v87 = int32(1)
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	if v88&v87 != 0 {
		v127 = v87
		goto L20
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v93 = v75 & base.I64_rotl(int64(-2), v79)
	if v93 != int64(0) {
		v75 = v93
		goto L24
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	goto L25
L31:
	;
	goto L19
L32:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
	m.T0[v159].(func(*base.Module, int32, int32, int32))(m, v147, v150, v46)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L10
	} else {
		goto L34
	}
L33:
	;
	v181 = v170
	v183 = v163
	v184 = v169
	goto L39
L34:
	;
	v163 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(4), v46)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L10
	} else {
		goto L35
	}
L35:
	;
	if v163 == int32(0) {
		v455 = v5
		goto L2
	} else {
		goto L36
	}
L36:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v169 = v150 + int32(1)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 24, 4)))
	if base.Ui32(v171) <= base.Ui32(v169) {
		goto L4
	} else {
		goto L37
	}
L37:
	;
	if v167 == int32(0) {
		v147 = v170
		v150 = v169
		goto L32
	} else {
		goto L38
	}
L38:
	;
	goto L33
L39:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 16, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 4, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 8, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 12, 4)))
	v202 = m.T0[v201].(func(*base.Module, int32, int32, int32) int32)(m, v192, v193+v194*v184, v193+v194*(v184-int32(1)))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L10
	} else {
		goto L41
	}
L40:
	;
	if v334 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L41:
	;
	if v202 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 20, 4)))
	m.T0[v206].(func(*base.Module, int32, int32, int32))(m, v204, v184, v46)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L10
	} else {
		goto L45
	}
L43:
	;
	v334 = v183
	goto L44
L44:
	;
	v344 = v184 + int32(1)
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 24, 4)))
	if base.Ui32(v344) < base.Ui32(v346) {
		v181 = v345
		v183 = v334
		v184 = v344
		goto L39
	} else {
		goto L66
	}
L45:
	;
	v210 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(4), v46)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L10
	} else {
		goto L46
	}
L46:
	;
	if v210 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	return int32(0)
L48:
	;
	goto L49
L49:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v216 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v223 = int32(0)
	goto L53
L51:
	;
	goto L52
L52:
	;
	v326 = F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v183, v210)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L10
	} else {
		goto L65
	}
L53:
	;
	v234 = v223 << (uint(int32(2)) % 32)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+v235)), 0, 4)))
	if v237 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	v308 = v223 + int32(1)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if base.Ui32(v308) < base.Ui32(v309) {
		v223 = v308
		goto L53
	} else {
		goto L64
	}
L56:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 8, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+v234)), 0, 4)))
	if v242 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 32, 4)))
	if v245 == int32(0) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	v251 = v242
	goto L59
L59:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 32, 4)))
	if v263 != int32(18561072) {
		v251 = v263
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 24, 4)))
	v267 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))) = uint8(v267)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 20, 4))) = v266
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
	if v270 != int32(1) {
		goto L55
	} else {
		goto L62
	}
L61:
	;
	goto L60
L62:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 112, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+(l1-int32(-64)))), 0, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+v276*int32(120))), 72, 4)))
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 3, 1))))
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v281*int32(28))), 24, 1))))
	if v285&int32(4) == int32(0) {
		goto L55
	} else {
		goto L63
	}
L63:
	;
	v290 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))) = uint8(v290)
	goto L55
L64:
	;
	goto L54
L65:
	;
	v334 = v326
	goto L44
L66:
	;
	goto L40
L67:
	;
	return int32(0)
L68:
	;
	goto L69
L69:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	if v352 == int32(0) {
		v455 = v334
		goto L2
	} else {
		goto L70
	}
L70:
	;
	v474 = v334
	goto L1
L71:
	;
	if v359 == int32(0) {
		v455 = v5
		goto L2
	} else {
		goto L72
	}
L72:
	;
	v364 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(7), v358)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L10
	} else {
		goto L73
	}
L73:
	;
	v366 = F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v359, v364)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L10
	} else {
		goto L74
	}
L74:
	;
	if v366 == int32(0) {
		v455 = v5
		goto L2
	} else {
		goto L75
	}
L75:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v370) < base.Ui32(int32(3)) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	return v366
L77:
	;
	goto L78
L78:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v383 = v366
	v384 = v374 + int32(8)
	goto L79
L79:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v397 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(4), v396)
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L10
	} else {
		goto L81
	}
L80:
	;
	v455 = v406
	goto L2
L81:
	;
	if v397 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v400 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(7), v396)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L10
	} else {
		goto L85
	}
L83:
	;
	v405 = int32(0)
	goto L84
L84:
	;
	v406 = F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v383, v405)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L10
	} else {
		goto L87
	}
L85:
	;
	v402 = F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v397, v400)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L10
	} else {
		goto L86
	}
L86:
	;
	v405 = v402
	goto L84
L87:
	;
	v409 = v384 + int32(4)
	if base.Ui32(v409) < base.Ui32(v374+v370<<(uint(int32(2))%32)) {
		v383 = v406
		v384 = v409
		goto L79
	} else {
		goto L88
	}
L88:
	;
	goto L80
L89:
	;
	if v414 == int32(0) {
		v455 = v5
		goto L2
	} else {
		goto L90
	}
L90:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v418) < base.Ui32(int32(3)) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	return v414
L92:
	;
	goto L93
L93:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v431 = v414
	v432 = v422 + int32(8)
	goto L94
L94:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	v445 = F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m, l0, l1, l2, int32(1), v444)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L10
	} else {
		goto L96
	}
L95:
	;
	v455 = v447
	goto L2
L96:
	;
	v447 = F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v431, v445)
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L10
	} else {
		goto L97
	}
L97:
	;
	v450 = v432 + int32(4)
	if base.Ui32(v450) < base.Ui32(v422+v418<<(uint(int32(2))%32)) {
		v431 = v447
		v432 = v450
		goto L94
	} else {
		goto L98
	}
L98:
	;
	goto L95
L99:
	;
	v455 = v5
	goto L2
L100:
	;
	v486 = F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v474, v484)
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L10
	} else {
		goto L101
	}
L101:
	;
	return v486
}
func F__ZN12Item_func_in5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 292, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v5, l1, l2, v8)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v12 == int32(1) {
				v17 = F__ZN6String6appendEPKcm(m, l1, int32(8443968), int32(4))
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return
				} else {
					v21 = F__ZN6String6appendEPKcm(m, l1, int32(8897661), int32(5))
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return
					} else {
						F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type(m, l0, l1, int32(1), l2)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return
						} else {
							v28 = F__ZN6String6appendEPKcm(m, l1, int32(8897159), int32(1))
							mBase = m.M
							v29 = m.ExcPending
							if v29 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			} else {
				v21 = F__ZN6String6appendEPKcm(m, l1, int32(8897661), int32(5))
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return
				} else {
					F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type(m, l0, l1, int32(1), l2)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return
					} else {
						v28 = F__ZN6String6appendEPKcm(m, l1, int32(8897159), int32(1))
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN12Item_func_ne14add_key_fieldsEP4JOINPP9KEY_FIELDPjyPP14SARGABLE_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v12 int32
	_ = v12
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
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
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
	var v55 int32
	_ = v55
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
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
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
	var v99 int32
	_ = v99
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
	var v107 int32
	_ = v107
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
	var v114 int64
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int64
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 236, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		if v11&int64(4611686018427387904) != int64(0) {
			return
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 396, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v21)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					if v25 != 0 {
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
						v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 396, 4)))
						v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v103)
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
							return
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 112, 4)))
							v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, v106)
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								return
							} else {
								if v110 != 0 {
									return
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 236, 4)))
									v114 = m.T0[v113].(func(*base.Module, int32) int64)(m, v103)
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
										return
									} else {
										if v114&int64(4611686018427387904) != int64(0) {
											return
										} else {
											v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
											v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 396, 4)))
											v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v103)
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return
											} else {
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 140, 4)))
												if v125 == int32(0) {
													v134 = int32(0)
												} else {
													v129 = v125
													for {
														v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 164, 4)))
														if v131 != 0 {
															v129 = v131
															continue
														} else {
															break
														}
														break
													}
													v134 = v129
												}
												if v134 != 0 {
													return
												} else {
													v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
													v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
													v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
													v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 396, 4)))
													v139 = m.T0[v138].(func(*base.Module, int32) int32)(m, v136)
													mBase = m.M
													v140 = m.ExcPending
													if v140 != 0 {
														return
													} else {
														v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
														v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 112, 4)))
														v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v139)
														mBase = m.M
														v144 = m.ExcPending
														if v144 != 0 {
															return
														} else {
															if v143 != 0 {
																v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																mBase = m.M
																v176 = m.ExcPending
																if v176 != 0 {
																	return
																} else {
																	v177 = int32(0)
																	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																	F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																	mBase = m.M
																	v182 = m.ExcPending
																	if v182 != 0 {
																		return
																	} else {
																		return
																	}
																}
															} else {
																v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 236, 4)))
																v147 = m.T0[v146].(func(*base.Module, int32) int64)(m, v136)
																mBase = m.M
																v148 = m.ExcPending
																if v148 != 0 {
																	return
																} else {
																	if v147&int64(4611686018427387904) != int64(0) {
																		v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																		v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																		v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																		v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																		v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																		v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																		mBase = m.M
																		v176 = m.ExcPending
																		if v176 != 0 {
																			return
																		} else {
																			v177 = int32(0)
																			v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																			F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																			mBase = m.M
																			v182 = m.ExcPending
																			if v182 != 0 {
																				return
																			} else {
																				return
																			}
																		}
																	} else {
																		v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																		v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 396, 4)))
																		v155 = m.T0[v154].(func(*base.Module, int32) int32)(m, v136)
																		mBase = m.M
																		v156 = m.ExcPending
																		if v156 != 0 {
																			return
																		} else {
																			v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 140, 4)))
																			if v158 == int32(0) {
																				v167 = int32(0)
																			} else {
																				v162 = v158
																				for {
																					v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 164, 4)))
																					if v164 != 0 {
																						v162 = v164
																						continue
																					} else {
																						break
																					}
																					break
																				}
																				v167 = v162
																			}
																			if v167 == int32(0) {
																				return
																			} else {
																				v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																				v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																				v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																				v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																				v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																				v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																				mBase = m.M
																				v176 = m.ExcPending
																				if v176 != 0 {
																					return
																				} else {
																					v177 = int32(0)
																					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																					F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																					mBase = m.M
																					v182 = m.ExcPending
																					if v182 != 0 {
																						return
																					} else {
																						return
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
								}
							}
						}
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 236, 4)))
						v29 = m.T0[v28].(func(*base.Module, int32) int64)(m, v18)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return
						} else {
							if v29&int64(4611686018427387904) != int64(0) {
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 396, 4)))
								v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v103)
								mBase = m.M
								v107 = m.ExcPending
								if v107 != 0 {
									return
								} else {
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 112, 4)))
									v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, v106)
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return
									} else {
										if v110 != 0 {
											return
										} else {
											v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
											v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 236, 4)))
											v114 = m.T0[v113].(func(*base.Module, int32) int64)(m, v103)
											mBase = m.M
											v115 = m.ExcPending
											if v115 != 0 {
												return
											} else {
												if v114&int64(4611686018427387904) != int64(0) {
													return
												} else {
													v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 396, 4)))
													v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v103)
													mBase = m.M
													v123 = m.ExcPending
													if v123 != 0 {
														return
													} else {
														v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 140, 4)))
														if v125 == int32(0) {
															v134 = int32(0)
														} else {
															v129 = v125
															for {
																v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 164, 4)))
																if v131 != 0 {
																	v129 = v131
																	continue
																} else {
																	break
																}
																break
															}
															v134 = v129
														}
														if v134 != 0 {
															return
														} else {
															v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
															v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
															v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
															v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 396, 4)))
															v139 = m.T0[v138].(func(*base.Module, int32) int32)(m, v136)
															mBase = m.M
															v140 = m.ExcPending
															if v140 != 0 {
																return
															} else {
																v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
																v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 112, 4)))
																v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v139)
																mBase = m.M
																v144 = m.ExcPending
																if v144 != 0 {
																	return
																} else {
																	if v143 != 0 {
																		v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																		v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																		v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																		v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																		v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																		v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																		mBase = m.M
																		v176 = m.ExcPending
																		if v176 != 0 {
																			return
																		} else {
																			v177 = int32(0)
																			v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																			F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																			mBase = m.M
																			v182 = m.ExcPending
																			if v182 != 0 {
																				return
																			} else {
																				return
																			}
																		}
																	} else {
																		v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																		v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 236, 4)))
																		v147 = m.T0[v146].(func(*base.Module, int32) int64)(m, v136)
																		mBase = m.M
																		v148 = m.ExcPending
																		if v148 != 0 {
																			return
																		} else {
																			if v147&int64(4611686018427387904) != int64(0) {
																				v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																				v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																				v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																				v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																				v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																				v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																				mBase = m.M
																				v176 = m.ExcPending
																				if v176 != 0 {
																					return
																				} else {
																					v177 = int32(0)
																					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																					F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																					mBase = m.M
																					v182 = m.ExcPending
																					if v182 != 0 {
																						return
																					} else {
																						return
																					}
																				}
																			} else {
																				v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																				v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 396, 4)))
																				v155 = m.T0[v154].(func(*base.Module, int32) int32)(m, v136)
																				mBase = m.M
																				v156 = m.ExcPending
																				if v156 != 0 {
																					return
																				} else {
																					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 140, 4)))
																					if v158 == int32(0) {
																						v167 = int32(0)
																					} else {
																						v162 = v158
																						for {
																							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 164, 4)))
																							if v164 != 0 {
																								v162 = v164
																								continue
																							} else {
																								break
																							}
																							break
																						}
																						v167 = v162
																					}
																					if v167 == int32(0) {
																						return
																					} else {
																						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																						v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																						v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																						mBase = m.M
																						v176 = m.ExcPending
																						if v176 != 0 {
																							return
																						} else {
																							v177 = int32(0)
																							v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																							F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																							mBase = m.M
																							v182 = m.ExcPending
																							if v182 != 0 {
																								return
																							} else {
																								return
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
										}
									}
								}
							} else {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 396, 4)))
								v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, v18)
								mBase = m.M
								v38 = m.ExcPending
								if v38 != 0 {
									return
								} else {
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 140, 4)))
									if v40 == int32(0) {
										v49 = int32(0)
									} else {
										v44 = v40
										for {
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 164, 4)))
											if v46 != 0 {
												v44 = v46
												continue
											} else {
												break
											}
											break
										}
										v49 = v44
									}
									if v49 != 0 {
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 396, 4)))
										v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v103)
										mBase = m.M
										v107 = m.ExcPending
										if v107 != 0 {
											return
										} else {
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 112, 4)))
											v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, v106)
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												return
											} else {
												if v110 != 0 {
													return
												} else {
													v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 236, 4)))
													v114 = m.T0[v113].(func(*base.Module, int32) int64)(m, v103)
													mBase = m.M
													v115 = m.ExcPending
													if v115 != 0 {
														return
													} else {
														if v114&int64(4611686018427387904) != int64(0) {
															return
														} else {
															v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
															v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 396, 4)))
															v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v103)
															mBase = m.M
															v123 = m.ExcPending
															if v123 != 0 {
																return
															} else {
																v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 140, 4)))
																if v125 == int32(0) {
																	v134 = int32(0)
																} else {
																	v129 = v125
																	for {
																		v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 164, 4)))
																		if v131 != 0 {
																			v129 = v131
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v134 = v129
																}
																if v134 != 0 {
																	return
																} else {
																	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
																	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 396, 4)))
																	v139 = m.T0[v138].(func(*base.Module, int32) int32)(m, v136)
																	mBase = m.M
																	v140 = m.ExcPending
																	if v140 != 0 {
																		return
																	} else {
																		v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
																		v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 112, 4)))
																		v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v139)
																		mBase = m.M
																		v144 = m.ExcPending
																		if v144 != 0 {
																			return
																		} else {
																			if v143 != 0 {
																				v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																				v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																				v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																				v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																				v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																				v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																				mBase = m.M
																				v176 = m.ExcPending
																				if v176 != 0 {
																					return
																				} else {
																					v177 = int32(0)
																					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																					F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																					mBase = m.M
																					v182 = m.ExcPending
																					if v182 != 0 {
																						return
																					} else {
																						return
																					}
																				}
																			} else {
																				v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																				v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 236, 4)))
																				v147 = m.T0[v146].(func(*base.Module, int32) int64)(m, v136)
																				mBase = m.M
																				v148 = m.ExcPending
																				if v148 != 0 {
																					return
																				} else {
																					if v147&int64(4611686018427387904) != int64(0) {
																						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																						v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																						v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																						mBase = m.M
																						v176 = m.ExcPending
																						if v176 != 0 {
																							return
																						} else {
																							v177 = int32(0)
																							v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																							F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																							mBase = m.M
																							v182 = m.ExcPending
																							if v182 != 0 {
																								return
																							} else {
																								return
																							}
																						}
																					} else {
																						v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 396, 4)))
																						v155 = m.T0[v154].(func(*base.Module, int32) int32)(m, v136)
																						mBase = m.M
																						v156 = m.ExcPending
																						if v156 != 0 {
																							return
																						} else {
																							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 140, 4)))
																							if v158 == int32(0) {
																								v167 = int32(0)
																							} else {
																								v162 = v158
																								for {
																									v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 164, 4)))
																									if v164 != 0 {
																										v162 = v164
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v167 = v162
																							}
																							if v167 == int32(0) {
																								return
																							} else {
																								v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																								v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																								mBase = m.M
																								v176 = m.ExcPending
																								if v176 != 0 {
																									return
																								} else {
																									v177 = int32(0)
																									v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																									F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																									mBase = m.M
																									v182 = m.ExcPending
																									if v182 != 0 {
																										return
																									} else {
																										return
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
												}
											}
										}
									} else {
										v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
										v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
										v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 396, 4)))
										v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v51)
										mBase = m.M
										v55 = m.ExcPending
										if v55 != 0 {
											return
										} else {
											v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
											v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 112, 4)))
											v58 = m.T0[v57].(func(*base.Module, int32) int32)(m, v54)
											mBase = m.M
											v59 = m.ExcPending
											if v59 != 0 {
												return
											} else {
												if v58 != 0 {
													v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
													v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
													v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
													v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 396, 4)))
													v90 = m.T0[v89].(func(*base.Module, int32) int32)(m, v87)
													mBase = m.M
													v91 = m.ExcPending
													if v91 != 0 {
														return
													} else {
														v92 = int32(0)
														v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
														F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v85, l0, v90, v92, v93+int32(4), int32(1), l4, l5, v92)
														mBase = m.M
														v99 = m.ExcPending
														if v99 != 0 {
															return
														} else {
															v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
															v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
															v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
															v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 396, 4)))
															v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v103)
															mBase = m.M
															v107 = m.ExcPending
															if v107 != 0 {
																return
															} else {
																v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
																v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 112, 4)))
																v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, v106)
																mBase = m.M
																v111 = m.ExcPending
																if v111 != 0 {
																	return
																} else {
																	if v110 != 0 {
																		return
																	} else {
																		v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
																		v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 236, 4)))
																		v114 = m.T0[v113].(func(*base.Module, int32) int64)(m, v103)
																		mBase = m.M
																		v115 = m.ExcPending
																		if v115 != 0 {
																			return
																		} else {
																			if v114&int64(4611686018427387904) != int64(0) {
																				return
																			} else {
																				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
																				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 396, 4)))
																				v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v103)
																				mBase = m.M
																				v123 = m.ExcPending
																				if v123 != 0 {
																					return
																				} else {
																					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 140, 4)))
																					if v125 == int32(0) {
																						v134 = int32(0)
																					} else {
																						v129 = v125
																						for {
																							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 164, 4)))
																							if v131 != 0 {
																								v129 = v131
																								continue
																							} else {
																								break
																							}
																							break
																						}
																						v134 = v129
																					}
																					if v134 != 0 {
																						return
																					} else {
																						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
																						v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 396, 4)))
																						v139 = m.T0[v138].(func(*base.Module, int32) int32)(m, v136)
																						mBase = m.M
																						v140 = m.ExcPending
																						if v140 != 0 {
																							return
																						} else {
																							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
																							v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 112, 4)))
																							v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v139)
																							mBase = m.M
																							v144 = m.ExcPending
																							if v144 != 0 {
																								return
																							} else {
																								if v143 != 0 {
																									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																									v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																									v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																									v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																									v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																									v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																									mBase = m.M
																									v176 = m.ExcPending
																									if v176 != 0 {
																										return
																									} else {
																										v177 = int32(0)
																										v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																										F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																										mBase = m.M
																										v182 = m.ExcPending
																										if v182 != 0 {
																											return
																										} else {
																											return
																										}
																									}
																								} else {
																									v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 236, 4)))
																									v147 = m.T0[v146].(func(*base.Module, int32) int64)(m, v136)
																									mBase = m.M
																									v148 = m.ExcPending
																									if v148 != 0 {
																										return
																									} else {
																										if v147&int64(4611686018427387904) != int64(0) {
																											v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																											v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																											mBase = m.M
																											v176 = m.ExcPending
																											if v176 != 0 {
																												return
																											} else {
																												v177 = int32(0)
																												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																												F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																												mBase = m.M
																												v182 = m.ExcPending
																												if v182 != 0 {
																													return
																												} else {
																													return
																												}
																											}
																										} else {
																											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 396, 4)))
																											v155 = m.T0[v154].(func(*base.Module, int32) int32)(m, v136)
																											mBase = m.M
																											v156 = m.ExcPending
																											if v156 != 0 {
																												return
																											} else {
																												v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 140, 4)))
																												if v158 == int32(0) {
																													v167 = int32(0)
																												} else {
																													v162 = v158
																													for {
																														v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 164, 4)))
																														if v164 != 0 {
																															v162 = v164
																															continue
																														} else {
																															break
																														}
																														break
																													}
																													v167 = v162
																												}
																												if v167 == int32(0) {
																													return
																												} else {
																													v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																													v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																													v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																													v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																													v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																													v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																													mBase = m.M
																													v176 = m.ExcPending
																													if v176 != 0 {
																														return
																													} else {
																														v177 = int32(0)
																														v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																														F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																														mBase = m.M
																														v182 = m.ExcPending
																														if v182 != 0 {
																															return
																														} else {
																															return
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
																	}
																}
															}
														}
													}
												} else {
													v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
													v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 236, 4)))
													v62 = m.T0[v61].(func(*base.Module, int32) int64)(m, v51)
													mBase = m.M
													v63 = m.ExcPending
													if v63 != 0 {
														return
													} else {
														if v62&int64(4611686018427387904) != int64(0) {
															v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
															v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
															v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
															v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
															v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 396, 4)))
															v90 = m.T0[v89].(func(*base.Module, int32) int32)(m, v87)
															mBase = m.M
															v91 = m.ExcPending
															if v91 != 0 {
																return
															} else {
																v92 = int32(0)
																v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v85, l0, v90, v92, v93+int32(4), int32(1), l4, l5, v92)
																mBase = m.M
																v99 = m.ExcPending
																if v99 != 0 {
																	return
																} else {
																	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
																	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
																	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 396, 4)))
																	v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v103)
																	mBase = m.M
																	v107 = m.ExcPending
																	if v107 != 0 {
																		return
																	} else {
																		v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
																		v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 112, 4)))
																		v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, v106)
																		mBase = m.M
																		v111 = m.ExcPending
																		if v111 != 0 {
																			return
																		} else {
																			if v110 != 0 {
																				return
																			} else {
																				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
																				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 236, 4)))
																				v114 = m.T0[v113].(func(*base.Module, int32) int64)(m, v103)
																				mBase = m.M
																				v115 = m.ExcPending
																				if v115 != 0 {
																					return
																				} else {
																					if v114&int64(4611686018427387904) != int64(0) {
																						return
																					} else {
																						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
																						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 396, 4)))
																						v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v103)
																						mBase = m.M
																						v123 = m.ExcPending
																						if v123 != 0 {
																							return
																						} else {
																							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 140, 4)))
																							if v125 == int32(0) {
																								v134 = int32(0)
																							} else {
																								v129 = v125
																								for {
																									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 164, 4)))
																									if v131 != 0 {
																										v129 = v131
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v134 = v129
																							}
																							if v134 != 0 {
																								return
																							} else {
																								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
																								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 396, 4)))
																								v139 = m.T0[v138].(func(*base.Module, int32) int32)(m, v136)
																								mBase = m.M
																								v140 = m.ExcPending
																								if v140 != 0 {
																									return
																								} else {
																									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
																									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 112, 4)))
																									v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v139)
																									mBase = m.M
																									v144 = m.ExcPending
																									if v144 != 0 {
																										return
																									} else {
																										if v143 != 0 {
																											v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																											v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																											mBase = m.M
																											v176 = m.ExcPending
																											if v176 != 0 {
																												return
																											} else {
																												v177 = int32(0)
																												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																												F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																												mBase = m.M
																												v182 = m.ExcPending
																												if v182 != 0 {
																													return
																												} else {
																													return
																												}
																											}
																										} else {
																											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 236, 4)))
																											v147 = m.T0[v146].(func(*base.Module, int32) int64)(m, v136)
																											mBase = m.M
																											v148 = m.ExcPending
																											if v148 != 0 {
																												return
																											} else {
																												if v147&int64(4611686018427387904) != int64(0) {
																													v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																													v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																													v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																													v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																													v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																													v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																													mBase = m.M
																													v176 = m.ExcPending
																													if v176 != 0 {
																														return
																													} else {
																														v177 = int32(0)
																														v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																														F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																														mBase = m.M
																														v182 = m.ExcPending
																														if v182 != 0 {
																															return
																														} else {
																															return
																														}
																													}
																												} else {
																													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 396, 4)))
																													v155 = m.T0[v154].(func(*base.Module, int32) int32)(m, v136)
																													mBase = m.M
																													v156 = m.ExcPending
																													if v156 != 0 {
																														return
																													} else {
																														v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 140, 4)))
																														if v158 == int32(0) {
																															v167 = int32(0)
																														} else {
																															v162 = v158
																															for {
																																v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 164, 4)))
																																if v164 != 0 {
																																	v162 = v164
																																	continue
																																} else {
																																	break
																																}
																																break
																															}
																															v167 = v162
																														}
																														if v167 == int32(0) {
																															return
																														} else {
																															v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																															v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																															v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																															v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																															v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																															v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																															mBase = m.M
																															v176 = m.ExcPending
																															if v176 != 0 {
																																return
																															} else {
																																v177 = int32(0)
																																v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																																F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																																mBase = m.M
																																v182 = m.ExcPending
																																if v182 != 0 {
																																	return
																																} else {
																																	return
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
																			}
																		}
																	}
																}
															}
														} else {
															v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
															v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 396, 4)))
															v70 = m.T0[v69].(func(*base.Module, int32) int32)(m, v51)
															mBase = m.M
															v71 = m.ExcPending
															if v71 != 0 {
																return
															} else {
																v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 140, 4)))
																if v73 == int32(0) {
																	v82 = int32(0)
																} else {
																	v77 = v73
																	for {
																		v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 164, 4)))
																		if v79 != 0 {
																			v77 = v79
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v82 = v77
																}
																if v82 == int32(0) {
																	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
																	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
																	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 396, 4)))
																	v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v103)
																	mBase = m.M
																	v107 = m.ExcPending
																	if v107 != 0 {
																		return
																	} else {
																		v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
																		v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 112, 4)))
																		v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, v106)
																		mBase = m.M
																		v111 = m.ExcPending
																		if v111 != 0 {
																			return
																		} else {
																			if v110 != 0 {
																				return
																			} else {
																				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
																				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 236, 4)))
																				v114 = m.T0[v113].(func(*base.Module, int32) int64)(m, v103)
																				mBase = m.M
																				v115 = m.ExcPending
																				if v115 != 0 {
																					return
																				} else {
																					if v114&int64(4611686018427387904) != int64(0) {
																						return
																					} else {
																						v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
																						v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 396, 4)))
																						v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v103)
																						mBase = m.M
																						v123 = m.ExcPending
																						if v123 != 0 {
																							return
																						} else {
																							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 140, 4)))
																							if v125 == int32(0) {
																								v134 = int32(0)
																							} else {
																								v129 = v125
																								for {
																									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 164, 4)))
																									if v131 != 0 {
																										v129 = v131
																										continue
																									} else {
																										break
																									}
																									break
																								}
																								v134 = v129
																							}
																							if v134 != 0 {
																								return
																							} else {
																								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
																								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 396, 4)))
																								v139 = m.T0[v138].(func(*base.Module, int32) int32)(m, v136)
																								mBase = m.M
																								v140 = m.ExcPending
																								if v140 != 0 {
																									return
																								} else {
																									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
																									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 112, 4)))
																									v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v139)
																									mBase = m.M
																									v144 = m.ExcPending
																									if v144 != 0 {
																										return
																									} else {
																										if v143 != 0 {
																											v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																											v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																											v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																											mBase = m.M
																											v176 = m.ExcPending
																											if v176 != 0 {
																												return
																											} else {
																												v177 = int32(0)
																												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																												F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																												mBase = m.M
																												v182 = m.ExcPending
																												if v182 != 0 {
																													return
																												} else {
																													return
																												}
																											}
																										} else {
																											v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 236, 4)))
																											v147 = m.T0[v146].(func(*base.Module, int32) int64)(m, v136)
																											mBase = m.M
																											v148 = m.ExcPending
																											if v148 != 0 {
																												return
																											} else {
																												if v147&int64(4611686018427387904) != int64(0) {
																													v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																													v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																													v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																													v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																													v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																													v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																													mBase = m.M
																													v176 = m.ExcPending
																													if v176 != 0 {
																														return
																													} else {
																														v177 = int32(0)
																														v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																														F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																														mBase = m.M
																														v182 = m.ExcPending
																														if v182 != 0 {
																															return
																														} else {
																															return
																														}
																													}
																												} else {
																													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 396, 4)))
																													v155 = m.T0[v154].(func(*base.Module, int32) int32)(m, v136)
																													mBase = m.M
																													v156 = m.ExcPending
																													if v156 != 0 {
																														return
																													} else {
																														v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 140, 4)))
																														if v158 == int32(0) {
																															v167 = int32(0)
																														} else {
																															v162 = v158
																															for {
																																v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 164, 4)))
																																if v164 != 0 {
																																	v162 = v164
																																	continue
																																} else {
																																	break
																																}
																																break
																															}
																															v167 = v162
																														}
																														if v167 == int32(0) {
																															return
																														} else {
																															v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																															v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																															v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																															v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																															v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																															v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																															mBase = m.M
																															v176 = m.ExcPending
																															if v176 != 0 {
																																return
																															} else {
																																v177 = int32(0)
																																v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																																F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																																mBase = m.M
																																v182 = m.ExcPending
																																if v182 != 0 {
																																	return
																																} else {
																																	return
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
																			}
																		}
																	}
																} else {
																	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
																	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
																	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 396, 4)))
																	v90 = m.T0[v89].(func(*base.Module, int32) int32)(m, v87)
																	mBase = m.M
																	v91 = m.ExcPending
																	if v91 != 0 {
																		return
																	} else {
																		v92 = int32(0)
																		v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																		F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v85, l0, v90, v92, v93+int32(4), int32(1), l4, l5, v92)
																		mBase = m.M
																		v99 = m.ExcPending
																		if v99 != 0 {
																			return
																		} else {
																			v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
																			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
																			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 396, 4)))
																			v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v103)
																			mBase = m.M
																			v107 = m.ExcPending
																			if v107 != 0 {
																				return
																			} else {
																				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
																				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 112, 4)))
																				v110 = m.T0[v109].(func(*base.Module, int32) int32)(m, v106)
																				mBase = m.M
																				v111 = m.ExcPending
																				if v111 != 0 {
																					return
																				} else {
																					if v110 != 0 {
																						return
																					} else {
																						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
																						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 236, 4)))
																						v114 = m.T0[v113].(func(*base.Module, int32) int64)(m, v103)
																						mBase = m.M
																						v115 = m.ExcPending
																						if v115 != 0 {
																							return
																						} else {
																							if v114&int64(4611686018427387904) != int64(0) {
																								return
																							} else {
																								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
																								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 396, 4)))
																								v122 = m.T0[v121].(func(*base.Module, int32) int32)(m, v103)
																								mBase = m.M
																								v123 = m.ExcPending
																								if v123 != 0 {
																									return
																								} else {
																									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 140, 4)))
																									if v125 == int32(0) {
																										v134 = int32(0)
																									} else {
																										v129 = v125
																										for {
																											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 164, 4)))
																											if v131 != 0 {
																												v129 = v131
																												continue
																											} else {
																												break
																											}
																											break
																										}
																										v134 = v129
																									}
																									if v134 != 0 {
																										return
																									} else {
																										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
																										v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 396, 4)))
																										v139 = m.T0[v138].(func(*base.Module, int32) int32)(m, v136)
																										mBase = m.M
																										v140 = m.ExcPending
																										if v140 != 0 {
																											return
																										} else {
																											v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
																											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 112, 4)))
																											v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v139)
																											mBase = m.M
																											v144 = m.ExcPending
																											if v144 != 0 {
																												return
																											} else {
																												if v143 != 0 {
																													v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																													v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																													v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																													v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																													v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																													v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																													mBase = m.M
																													v176 = m.ExcPending
																													if v176 != 0 {
																														return
																													} else {
																														v177 = int32(0)
																														v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																														F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																														mBase = m.M
																														v182 = m.ExcPending
																														if v182 != 0 {
																															return
																														} else {
																															return
																														}
																													}
																												} else {
																													v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																													v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 236, 4)))
																													v147 = m.T0[v146].(func(*base.Module, int32) int64)(m, v136)
																													mBase = m.M
																													v148 = m.ExcPending
																													if v148 != 0 {
																														return
																													} else {
																														if v147&int64(4611686018427387904) != int64(0) {
																															v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																															v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																															v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																															v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																															v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																															v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																															mBase = m.M
																															v176 = m.ExcPending
																															if v176 != 0 {
																																return
																															} else {
																																v177 = int32(0)
																																v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																																F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																																mBase = m.M
																																v182 = m.ExcPending
																																if v182 != 0 {
																																	return
																																} else {
																																	return
																																}
																															}
																														} else {
																															v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
																															v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 396, 4)))
																															v155 = m.T0[v154].(func(*base.Module, int32) int32)(m, v136)
																															mBase = m.M
																															v156 = m.ExcPending
																															if v156 != 0 {
																																return
																															} else {
																																v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 140, 4)))
																																if v158 == int32(0) {
																																	v167 = int32(0)
																																} else {
																																	v162 = v158
																																	for {
																																		v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 164, 4)))
																																		if v164 != 0 {
																																			v162 = v164
																																			continue
																																		} else {
																																			break
																																		}
																																		break
																																	}
																																	v167 = v162
																																}
																																if v167 == int32(0) {
																																	return
																																} else {
																																	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
																																	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																																	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
																																	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
																																	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 396, 4)))
																																	v175 = m.T0[v174].(func(*base.Module, int32) int32)(m, v172)
																																	mBase = m.M
																																	v176 = m.ExcPending
																																	if v176 != 0 {
																																		return
																																	} else {
																																		v177 = int32(0)
																																		v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
																																		F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m, l1, l2, v170, l0, v175, v177, v178, int32(1), l4, l5, v177)
																																		mBase = m.M
																																		v182 = m.ExcPending
																																		if v182 != 0 {
																																			return
																																		} else {
																																			return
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
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN12Item_func_sp18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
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
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	m.T0[v14].(func(*base.Module, int32, int32))(m, v8+int32(24), v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 452, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v12)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v23
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v25
			v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v27
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
			v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v35 = v33 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v35)
			m.G0 = v8 + int32(32)
			return int32(0)
		}
	}
}
func F__ZN12Item_func_sp25check_vcol_func_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 860, 4)))
	m.T0[v11].(func(*base.Module, int32, int32))(m, v6+int32(8), l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
		v19 = F__Z25mark_unsupported_functionPKcS0_Pvj(m, v16, int32(8896016), l1, int32(32))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			m.G0 = v6 + int32(16)
			return v19
		}
	}
}
func F__ZN12Item_splocal9this_itemEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 10476, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, v3, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v13<<(uint(int32(2))%32))), 0, 4)))
		return v17
	}
}
func F__ZN12Item_sum_and22set_bits_from_countersEv(m *base.Module, l0 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v9 int64
	_ = v9
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v25 int32
	_ = v25
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v45 int64
	_ = v45
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v60 int64
	_ = v60
	var v63 int64
	_ = v63
	var v71 int64
	_ = v71
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
	if v9 != int64(0) {
		v14, v14__h = base.Simd_p_i64x2_splat(v9)
		v18, v18__h = 0x0, 0x1
		v19 = int64(64)
		v20 = l0 + int32(224)
		v21, v21__h = 0x0, 0x0
		for {
			v25 = int32(0)
			v28 = int64(4)
			v30 = base.Simd_p_i64x2_extract_lane(v18, v18__h, v25)
			v34 = int32(1)
			v35 = base.Simd_p_i64x2_extract_lane(v18, v18__h, v34)
			v45 = int64(1)
			__sv2, __sv2__h = base.Simd_p_i64x2_splat(v28 << (uint(v30) % 64))
			__sv1, __sv1__h = base.Simd_p_i64x2_replace_lane(__sv2, __sv2__h, v34, v28<<(uint(v35)%64))
			__sv4, __sv4__h = base.Simd_p_i64x2_splat(v45 << (uint(v30) % 64))
			__sv3, __sv3__h = base.Simd_p_i64x2_replace_lane(__sv4, __sv4__h, v34, v45<<(uint(v35)%64))
			v54, v54__h, v58, v58__h = base.Simd_p_fx661(m, v20, v20-int32(16), v14, v14__h, __sv1, __sv1__h, __sv3, __sv3__h, v21, v21__h, v18, v18__h, 0x4, 0x4)
			v60 = v19 - v28
			if v60 != int64(0) {
				v18, v18__h = v58, v58__h
				v19 = v60
				v20 = v20 + int32(32)
				v21, v21__h = v54, v54__h
				continue
			} else {
				break
			}
			break
		}
		v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
		__sv5, __sv5__h = base.Simd_p_fx295(m, v54, v54__h, v58, v58__h)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v63 & base.Simd_p_i64x2_extract_lane(__sv5, __sv5__h, int32(0))
		return
	} else {
		v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v71
		return
	}
}
func F__ZN12Item_sum_bit11reset_fieldEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 4)))
	m.T0[v5].(func(*base.Module, int32))(m, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v8)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v15
			return
		}
	}
}
func F__ZN12Item_sum_bit6removeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v57 int64
	_ = v57
	var v67 int64
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))))
	if v9 != int32(1) {
		return
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 132, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32) int64)(m, v13)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 74, 1))))
			if v20 != 0 {
				return
			} else {
				v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
				if v21 == int64(0) {
					return
				} else {
					v27 = l0 + int32(216)
					v28 = int64(0)
					for {
						v35 = v27 - int32(8)
						v36 = int32(0)
						v37, v37__h, v39, v39__h = base.Simd_p_fx662(m, v35, 0x0, 0x0)
						if base.Simd_p_i32x4_extract_lane(v39, v39__h, v36)&int32(1) != 0 {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8))) = base.Simd_p_i64x2_extract_lane(v37, v37__h, int32(0)) - int64(base.Ui64(v16)>>(uint(v28)%64))&int64(1)
						} else {
						}
						if base.Simd_p_i32x4_extract_lane(v39, v39__h, int32(2))&int32(1) != 0 {
							v57 = int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = base.Simd_p_i64x2_extract_lane(v37, v37__h, int32(1)) - int64(base.Ui64(v16)>>(uint(v28+v57)%64))&v57
						} else {
						}
						v67 = v28 + int64(2)
						if v67 != int64(64) {
							v27 = v27 + int32(16)
							v28 = v67
							continue
						} else {
							break
						}
						break
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = v21 - int64(1)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 932, 4)))
					m.T0[v74].(func(*base.Module, int32))(m, l0)
					mBase = m.M
					v76 = m.ExcPending
					if v76 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
func F__ZN12Item_sum_bit7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = v3
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))))
	if v5 == int32(1) {
		base.MemoryFill(m, l0+int32(200), int32(0), int32(520))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 932, 4)))
		m.T0[v14].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			if v17 != 0 {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
				m.T0[v19].(func(*base.Module, int32))(m, v17)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = int32(0)
					v24 = int32(61)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v24)
					v26 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v26)
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
					if v28 != 0 {
						v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v29
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
					v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
					v35 = v33 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v35)
					v37 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v37)
					return
				}
			} else {
				v24 = int32(61)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v24)
				v26 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v26)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
				if v28 != 0 {
					v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v29
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
				v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				v35 = v33 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v35)
				v37 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v37)
				return
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		if v17 != 0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
			m.T0[v19].(func(*base.Module, int32))(m, v17)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = int32(0)
				v24 = int32(61)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v24)
				v26 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v26)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
				if v28 != 0 {
					v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v29
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
				v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				v35 = v33 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v35)
				v37 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v37)
				return
			}
		} else {
			v24 = int32(61)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v24)
			v26 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v26)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			if v28 != 0 {
				v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v29
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
			v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v35 = v33 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v35)
			v37 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v37)
			return
		}
	}
}
func F__ZN12Item_sum_std12copy_or_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v23 int32
	_ = v23
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(208))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN8Item_sumC2EP3THDPS_(m, v7, l1, l0)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16615952)
				v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 176, 8))) = v21
				v23 = int32(184)
				base.Simd_p_fx449(m, l0, v17)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 200, 4))) = v27
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16622952)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 204, 4))) = v29
				return v7
			}
		} else {
			return v7
		}
	}
}
func F__ZN12Item_sum_std8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v2 float64
	_ = v2
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 float64
	_ = v15
	var v21 float64
	_ = v21
	var v23 int32
	_ = v23
	var v27 float64
	_ = v27
	var v33 float64
	_ = v33
	v2 = float64(0)
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	if base.Ui64(v5) <= base.Ui64(base.I64_extend_i32_u(v6)) {
		v9 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v9)
		v27 = v2
		if base.F64_eq(base.F64_abs(v27), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
			v33 = float64(1.7976931348623157e+308)
		} else {
			v33 = base.F64_sqrt(v27)
		}
		return v33
	} else {
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v11)
		if v5 == int64(1) {
			v27 = v2
			if base.F64_eq(base.F64_abs(v27), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
				v33 = float64(1.7976931348623157e+308)
			} else {
				v33 = base.F64_sqrt(v27)
			}
			return v33
		} else {
			v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
			v21 = base.F64_div(v15, base.F64_convert_i64_u(v5-base.I64_extend_i32_u(base.B2i32(v6 != int32(0)))))
			if base.F64_eq(v21, v21) != 0 {
				v27 = v21
				if base.F64_eq(base.F64_abs(v27), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
					v33 = float64(1.7976931348623157e+308)
				} else {
					v33 = base.F64_sqrt(v27)
				}
				return v33
			} else {
				v23 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v23)
				return float64(0)
			}
		}
	}
}
func F__ZN12Item_sum_sum6removeEv(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	F__ZN12Item_sum_sum10add_helperEb(m, l0, int32(1))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F__ZN12Item_sum_sumC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 float64
	_ = v108
	v7 = m.G0
	v8 = F__ZN8Item_sumC2EP3THDPS_(m, l0, l1, l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16618964)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 4)))
		v16 = v8 + int32(332)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 328, 4))) = v16
		v18 = int32(9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 320, 4))) = v18
		v21 = v8 + int32(276)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 272, 4))) = v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 264, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 216, 4))) = v8 + int32(220)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 208, 4))) = v18
		v30 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 176, 2))) = uint16(v30)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16614964)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 4))) = v14
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 368, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 368, 4))) = v35
		v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 376, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 376, 8))) = v37
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 52, 4)))
		v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v14)
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			v43 = int32(m.ExcTag)
			v44 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			v47 = F__ZN16Item_basic_valueD2Ev(m, v8)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
			} else {
				{
					m.ExcTag = uint32(v43)
					m.ExcVals[0] = uint64(v44)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			if v41 == int32(4) {
				if v8 == l2 {
					return v8
				} else {
					v53 = int32(256)
					v54 = v8 + v53
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 272, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4))) = v55
					v59 = int32(0)
					base.Simd_p_fx659(m, l2, v54)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 276, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 276, 4))) = v61
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 280, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 280, 4))) = v63
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 284, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 284, 4))) = v65
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 288, 4))) = v67
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 292, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 292, 4))) = v69
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 296, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 296, 4))) = v71
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 300, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 300, 4))) = v73
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 304, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 304, 4))) = v75
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 308, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 272, 4))) = v21
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 308, 4))) = v77
					v80 = int32(312)
					v81 = v8 + v80
					base.Simd_p_fx660(m, l2, v81)
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 328, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16, 4))) = v86
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 332, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 332, 4))) = v88
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 336, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 336, 4))) = v90
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 340, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 340, 4))) = v92
					v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 344, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 344, 4))) = v94
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 348, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 348, 4))) = v96
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 352, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 352, 4))) = v98
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 356, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 356, 4))) = v100
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 360, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 360, 4))) = v102
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 364, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 328, 4))) = v16
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 364, 4))) = v104
					return v8
				}
			} else {
				v108 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 8)))
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 192, 8))) = v108
				return v8
			}
		}
	}
}
func F__ZN12Item_sum_xorC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v68, v68__h uint64
	_, _ = v68, v68__h
	v4 = int32(0)
	v6 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v7 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 80, 4))) = v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 1))) = uint8(v7)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 156, 4))) = v4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 1))) = uint8(v7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16613068)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 148, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 4))) = v6 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 160, 4))) = v6 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 152, 4))) = v6 + int32(148)
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))))
	v35 = v33 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))) = uint16(v35)
	v37 = int32(0)
	v38 = F__current_thd(m)
	mBase = m.M
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2320, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 596, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 596, 4))) = v41 + int32(1)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 496, 4)))
	v46 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 496, 4))) = v45 | v46
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 1))) = uint8(v37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 122, 1))) = uint8(v37)
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 70, 2))))
	v57 = v53&int32(65523) | v46
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 70, 2))) = uint16(v57)
	v62 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 116, 4))) = v62
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 200, 8))) = int64(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 120, 2))) = uint16(v62)
	v68, v68__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v6, int32(176), v68, v68__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 192, 1))) = uint8(v62)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16629796)
	return v6
}
