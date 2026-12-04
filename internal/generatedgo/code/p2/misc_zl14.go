package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL14fsp_xdes_resetjjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v31 int64
	_ = v31
	var v35 int32
	_ = v35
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
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int64
	_ = v122
	var v125 int64
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v164 int32
	_ = v164
	var v168 int64
	_ = v168
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v196 int32
	_ = v196
	var v199 int64
	_ = v199
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v18 = v16 - int32(1)
	v19 = v18 & l1
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v22 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v22
	v26 = l1 & (v22 - v16)
	v31 = base.I64_extend_i32_u(v26) | base.I64_extend_i32_u(l0)<<(uint(int64(32))%64)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v35 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v286 = int32(0)
	goto L3
L3:
	;
	m.G0 = v13 + int32(16)
	return v286
L4:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v286 = v283
	goto L3
L5:
	;
	if v70 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L6:
	;
	goto L5
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v37 = v36
	v41 = v35
	goto L10
L8:
	;
	goto L9
L9:
	;
	v70 = int32(0)
	goto L6
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(4))), 0, 4)))
	v46 = v44 & int32(-17)
	if base.B2i32(v46 != int32(2))&base.B2i32(int32(4) != v46) == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
	if v54 == v31 {
		v70 = v53
		goto L6
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v60 = v41 - int32(1)
	if v60 != 0 {
		v37 = v37 + int32(8)
		v41 = v60
		goto L10
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	goto L11
L17:
	;
	v79 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v31, int32(4), int32(0), int32(16), l2, v13+int32(12))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v85 = v70
	goto L19
L19:
	;
	v96 = base.B2i32(base.Ui32(v21) < base.Ui32(int32(14)))
	if base.Ui32(v21) < base.Ui32(int32(14)) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	return int32(0)
L21:
	;
	if v79 == int32(0) {
		goto L4
	} else {
		goto L22
	}
L22:
	;
	v85 = v79
	goto L19
L23:
	;
	v97 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v21)%32))+int32(6))>>(uint(int32(3))%32)) + int32(24)
	goto L25
L24:
	;
	v97 = int32(40)
	goto L25
L25:
	;
	if base.Ui32(v21) < base.Ui32(int32(14)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v103 = int32(20) - v21
	goto L28
L27:
	;
	v103 = int32(6)
	goto L28
L28:
	;
	v107 = int32(150)
	v108 = v97 + v97*int32(base.Ui32((v26+v18)&v18)>>(uint(v103)%32)) + v107
	v112 = v97*int32(base.Ui32(v19)>>(uint(v103)%32)) + v107
	v113 = v108 - v112
	if v113 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 168, 4)))
	base.MemoryFill(m, v114+v112, int32(0), v113)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v122) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v196&int32(1) != 0 {
		goto L4
	} else {
		goto L50
	}
L33:
	;
	v125 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v85, int32(16), 8))), uint64(v125))
	goto L32
L34:
	;
	goto L35
L35:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v130 = v128 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v130)
	if v128&int32(3) == int32(1) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	goto L32
L37:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v136 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v144 = v141
	v145 = v136 << (uint(int32(3)) % 32)
	goto L39
L39:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	if v148 != v85 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L36
L41:
	;
	v180 = int32(8)
	v183 = v145 - v180
	if v183 != 0 {
		v144 = v144 + v180
		v145 = v183
		goto L39
	} else {
		goto L49
	}
L42:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(4))), 0, 4)))
	if v152&int32(6) == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	if v152&int32(16) != 0 {
		goto L36
	} else {
		goto L44
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(4))), 0, 4))) = v152 | int32(16)
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v164&int32(8) != 0 {
		goto L36
	} else {
		goto L45
	}
L45:
	;
	v168 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v85, int32(16), 8)))))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v168) < base.Ui64(int64(2)) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v176 = int32(8)
	goto L48
L47:
	;
	v176 = int32(0)
	goto L48
L48:
	;
	v177 = v169&int32(247) | v176
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v177)
	goto L32
L49:
	;
	goto L40
L50:
	;
	v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8)))
	if base.Ui32(v113) < base.Ui32(int32(16512)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v205 = int32(3)
	goto L53
L52:
	;
	v205 = int32(4)
	goto L53
L53:
	;
	v207 = base.B2i32(base.Ui32(v113) < base.Ui32(int32(128)))
	if base.Ui32(v113) < base.Ui32(int32(128)) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v208 = int32(2)
	goto L56
L55:
	;
	v208 = v205
	goto L56
L56:
	;
	v209 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v199, v85, v208, v112)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L20
	} else {
		goto L57
	}
L57:
	;
	if base.Ui32(v113) < base.Ui32(int32(128)) {
		v265 = v113
		v266 = v209
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v268 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 1, 1))) = uint8(v268)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))) = uint8(v265)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 516, 4))) = v266 - v271 - int32(6)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v108)
	goto L4
L59:
	;
	if base.Ui32(v113) <= base.Ui32(int32(16511)) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v213 = int32(128)
	v214 = v113 - v213
	v218 = int32(base.Ui32(v214)>>(uint(int32(8))%32)) | v213
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))) = uint8(v218)
	v265 = v214
	v266 = v209 + int32(1)
	goto L58
L61:
	;
	goto L62
L62:
	;
	if base.Ui32(v113) <= base.Ui32(int32(2113663)) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v260 = int32(base.Ui32(v257) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 1, 1))) = uint8(v260)
	v265 = v257
	v266 = v256 + int32(2)
	goto L58
L64:
	;
	v225 = v113 - int32(16512)
	v229 = int32(base.Ui32(v225)>>(uint(int32(16))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))) = uint8(v229)
	v256 = v209
	v257 = v225
	goto L63
L65:
	;
	goto L66
L66:
	;
	if base.Ui32(v113) <= base.Ui32(int32(270549119)) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))) = uint8(v250)
	v254 = int32(base.Ui32(v249) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))) = uint8(v254)
	v256 = v251
	v257 = v249
	goto L63
L68:
	;
	v234 = v113 - int32(2113664)
	v249 = v234
	v250 = int32(base.Ui32(v234)>>(uint(int32(24))%32)) | int32(-32)
	v251 = v209 + int32(1)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v242 = v113 - int32(270549120)
	v244 = int32(base.Ui32(v242) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 1, 1))) = uint8(v244)
	v249 = v242
	v250 = int32(240)
	v251 = v209 + int32(2)
	goto L67
}
func F__ZL14maria_rollbackP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396656, 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v12<<(uint(int32(5))%32))), 7552, 4)))
	if v16 == int32(0) {
		v40 = v3
		m.G0 = v8 + int32(16)
		return v40
	} else {
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 8)))
		if v19 != int64(0) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 692, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8713056)
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(0), int32(4173), v24, v8)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				if l1 == int32(0) {
					v40 = v3
					m.G0 = v8 + int32(16)
					return v40
				} else {
					v37 = F__ZL12maria_commitP3THDb(m, l0, int32(1))
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						v40 = v37
						m.G0 = v8 + int32(16)
						return v40
					}
				}
			}
		} else {
			if l1 == int32(0) {
				v40 = v3
				m.G0 = v8 + int32(16)
				return v40
			} else {
				v37 = F__ZL12maria_commitP3THDb(m, l0, int32(1))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					v40 = v37
					m.G0 = v8 + int32(16)
					return v40
				}
			}
		}
	}
}
func F__ZL14net_write_buffP6st_netPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v7 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if v82 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L2:
	;
	if base.Ui32(l2) <= base.Ui32(v22) {
		v81 = l1
		v82 = l2
		goto L1
	} else {
		goto L6
	}
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v21 = v19
	v22 = v18 - v19
	goto L2
L4:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v10) < base.Ui32(int32(16777216)) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v21 = v14
	v22 = v13 - v14 + int32(16777215)
	goto L2
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v24 != v21 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	if v22 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v42 = l1
	v43 = l2
	v45 = v7
	goto L9
L9:
	;
	if v45 == int32(0) {
		v68 = v42
		v69 = v43
		goto L18
	} else {
		goto L19
	}
L10:
	;
	base.MemoryCopy(m, v21, l1, v22)
	goto L12
L11:
	;
	goto L12
L12:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v31 = F_net_real_write(m, l0, v27, v28+(v22-v27))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	if v31 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(1)
L16:
	;
	goto L17
L17:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v37
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	v42 = l1 + v22
	v43 = l2 - v22
	v45 = v40
	goto L9
L18:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v69) <= base.Ui32(v73) {
		v81 = v68
		v82 = v69
		goto L1
	} else {
		goto L28
	}
L19:
	;
	if base.Ui32(v43) < base.Ui32(int32(16777216)) {
		v68 = v42
		v69 = v43
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v51 = v42
	v52 = v43
	goto L21
L21:
	;
	v57 = F_net_real_write(m, l0, v51, int32(16777215))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L13
	} else {
		goto L23
	}
L22:
	;
	v68 = v62
	v69 = v64
	goto L18
L23:
	;
	if v57 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	return int32(1)
L25:
	;
	goto L26
L26:
	;
	v61 = int32(16777215)
	v62 = v51 + v61
	v64 = v52 - v61
	if base.Ui32(v61) < base.Ui32(v64) {
		v51 = v62
		v52 = v64
		goto L21
	} else {
		goto L27
	}
L27:
	;
	goto L22
L28:
	;
	v75 = F_net_real_write(m, l0, v68, v69)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L13
	} else {
		goto L29
	}
L29:
	;
	return base.B2i32(v75 != int32(0))
L30:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v92 + v82
	return int32(0)
L31:
	;
	if v82 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	base.MemoryCopy(m, v90, v81, v82)
	goto L30
}
