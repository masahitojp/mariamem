package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ma_alloc_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(l2) <= base.Ui32(v6) {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = F_my_realloc(m, v10, l2, l3|int32(64))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			if v13 == int32(0) {
				return int32(1)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l2
				return int32(0)
			}
		}
	}
}
func F__ma_change_bitmap_page(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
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
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v93 int64
	_ = v93
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v101 int64
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int64
	_ = v110
	var v111 int64
	_ = v111
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v117 int64
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int64
	_ = v122
	var v123 int64
	_ = v123
	var v127 int64
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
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
	var v152 int32
	_ = v152
	var v154 int64
	_ = v154
	var v155 int64
	_ = v155
	var v159 int32
	_ = v159
	var v165 int64
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v184 int64
	_ = v184
	var v197 int64
	_ = v197
	var v198 int64
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int64
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int64
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int64
	_ = v225
	var v229 int32
	_ = v229
	var v232 int64
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	v3 = l2
	v12 = m.G0
	v14 = v12 - int32(48)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1535, 1))))
	if v17 != 0 {
		v36 = v16
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
	if v38 != 0 {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 336, 4)))
	if v18&int32(1) == int32(0) {
		v36 = v16
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v24 = v16 + int32(1920)
	v25 = F___pthread_mutex_unlock(m, v24)
	mBase = m.M
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1543, 1))))
	if v26 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 368, 8)))
	v28 = F_translog_flush(m, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v32 = F__ma_mark_file_changed_now(m, v16)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L7
	} else {
		goto L9
	}
L7:
	;
	return int32(0)
L8:
	;
	goto L6
L9:
	;
	v34 = F___pthread_mutex_lock(m, v24)
	mBase = m.M
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v36 = v35
	goto L1
L10:
	;
	m.G0 = v14 + int32(48)
	return v303
L11:
	;
	v39 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))) = uint8(v39)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v41 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v88 = v36
	goto L13
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v3
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 64, 8)))
	v93 = v3 + int64(1)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	v95 = base.I64_extend_i32_u(v94)
	if base.Ui64(v91) < base.Ui64(v93*v95) {
		goto L26
	} else {
		goto L27
	}
L14:
	;
	if v83 != 0 {
		goto L21
	} else {
		goto L22
	}
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1196, 4)))
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v48 = int32(0)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v50 = int32(1)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 72, 4)))
	v58 = F_pagecache_write_part(m, v44, l1+int32(56), v47, v48, v49, v50, v48, v50, v48, v48, int64(0), v48, v57)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L7
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1196, 4)))
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v64 = int32(0)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 72, 4)))
	v73 = F_pagecache_write_part(m, v60, l1+int32(56), v63, v64, v65, int32(1), v64, int32(2), v64, v14, int64(0), v64, v72)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L7
	} else {
		goto L19
	}
L18:
	;
	v83 = v58
	goto L14
L19:
	;
	v75 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v75)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = int32(0)
	v81 = F_insert_dynamic(m, l1+int32(228), v14)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L7
	} else {
		goto L20
	}
L20:
	;
	v83 = v73
	goto L14
L21:
	;
	v303 = int32(1)
	goto L10
L22:
	;
	goto L23
L23:
	;
	v85 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))) = uint8(v85)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v88 = v87
	goto L13
L24:
	;
	v292 = m.G1
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292+int32(368))), 0, 4)))
	goto L78
L25:
	;
	v303 = int32(0)
	goto L10
L26:
	;
	v98 = int32(1)
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 64, 8)))
	if base.Ui64(v99) < base.Ui64(v95) {
		v303 = v98
		goto L10
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1840, 8)))
	if base.Ui64(v3) < base.Ui64(v219) {
		goto L60
	} else {
		goto L61
	}
L29:
	;
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 792, 8)))
	if base.Ui64(v101) <= base.Ui64(v3*v95) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v104 = m.G1
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(368))), 0, 4)))
	goto L33
L31:
	;
	goto L32
L32:
	;
	v110 = base.I64_div_u_s(v99, v95)
	v111 = int64(1)
	v113 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))))
	v114 = base.I64_div_u_s(v110-v111, v113)
	v117 = (v114 + v111) * v113
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1543, 1))))
	if v118 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = int32(135)
	v303 = v98
	goto L10
L34:
	;
	v119 = int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v119
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 35, 4))) = uint32(v3)
	v122 = int64(32)
	v123 = int64(base.Ui64(v3) >> (uint(v122) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 39, 1))) = uint8(v123)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 30, 4))) = uint32(v117)
	v127 = int64(base.Ui64(v117) >> (uint(v122) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 34, 1))) = uint8(v127)
	v130 = v14 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v130
	v132 = int32(40)
	v141 = F_translog_write_record(m, v14+v132, v132, int32(27394024), l0, v119, int32(3), v14, v130, int32(0))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L7
	} else {
		goto L37
	}
L35:
	;
	v144 = v94
	goto L36
L36:
	;
	if v144 != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	if v141 != 0 {
		v303 = v98
		goto L10
	} else {
		goto L38
	}
L38:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	v144 = v143
	goto L36
L39:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	base.MemoryFill(m, v145, int32(0), v144)
	goto L41
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 8))) = int64(0)
	v152 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))) = uint8(v152)
	v154 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))))
	v155 = v3 - v154
	if base.Ui64(v117) <= base.Ui64(v155) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v165 = v117
	goto L45
L43:
	;
	goto L44
L44:
	;
	v197 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4))))
	v198 = v93 * v197
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 64, 8))) = v198
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 1488, 1))))
	if v201 != 0 {
		goto L50
	} else {
		goto L51
	}
L45:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	v172 = int32(0)
	v173 = int32(1)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 72, 4)))
	v181 = F_pagecache_write_part(m, v171, l1+int32(56), v165, v172, v159, v173, v172, v173, v172, v172, int64(0), v172, v180)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L7
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	if v181 != 0 {
		goto L24
	} else {
		goto L48
	}
L48:
	;
	v183 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))))
	v184 = v165 + v183
	if base.Ui64(v184) <= base.Ui64(v155) {
		v165 = v184
		goto L45
	} else {
		goto L49
	}
L49:
	;
	goto L46
L50:
	;
	v204 = F__ma_update_tmp_file_size(m, v90+int32(1496), v198)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L7
	} else {
		goto L53
	}
L51:
	;
	v208 = v200
	goto L52
L52:
	;
	v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 1840, 8)))
	if base.Ui64(v3) < base.Ui64(v211) {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	if v204 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v303 = int32(1)
	goto L10
L55:
	;
	goto L56
L56:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v208 = v207
	goto L52
L57:
	;
	v213 = int32(2036)
	goto L59
L58:
	;
	v213 = int32(2040)
	goto L59
L59:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v213)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 2032, 4))) = v215
	goto L25
L60:
	;
	v221 = int32(2036)
	goto L62
L61:
	;
	v221 = int32(2040)
	goto L62
L62:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v221)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 2032, 4))) = v223
	v225 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v225
	if v3 != v225 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v243 = int32(1)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	v247 = int32(0)
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v252 = F_pagecache_read(m, v244, l1+int32(56), v3, v247, v248, v243, v247, v247)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L7
	} else {
		goto L70
	}
L64:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1538, 1))))
	if v229 == int32(0) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 64, 8)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	if v232 != base.I64_extend_i32_u(v233) {
		goto L63
	} else {
		goto L66
	}
L66:
	;
	if v233 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	base.MemoryFill(m, v237, int32(0), v233)
	goto L69
L68:
	;
	goto L69
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(0)
	v303 = int32(0)
	goto L10
L70:
	;
	if v252 == int32(0) {
		v303 = v243
		goto L10
	} else {
		goto L71
	}
L71:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 208, 4)))
	v263 = v259
	goto L72
L72:
	;
	v271 = v256 - int32(1) + v263
	if base.Ui32(v256) <= base.Ui32(v271) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v263
	goto L25
L74:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))))
	if v275 == int32(0) {
		v263 = v263 - int32(1)
		goto L72
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	goto L73
L77:
	;
	goto L76
L78:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	F__ma_set_fatal_error_with_share(m, v90, v296)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L7
	} else {
		goto L79
	}
L79:
	;
	v303 = int32(1)
	goto L10
}
func F__ma_check_print_warning(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100858, 1))))
	v11 = v9 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100858, 1))) = uint8(v11)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100808, 4))) = v13 | int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	F__ZL19_ma_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv(m, l0, int32(16003904), l1, l2)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return
	} else {
		m.G0 = v7 + int32(16)
		return
	}
}
func F__ma_ck_delete(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int64
	_ = v7
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int64
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int64
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v107 int64
	_ = v107
	var v110 int64
	_ = v110
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v124 int64
	_ = v124
	var v125 int64
	_ = v125
	var v126 int64
	_ = v126
	var v129 int64
	_ = v129
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int64
	_ = v178
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int64
	_ = v194
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v207 int64
	_ = v207
	var v208 int32
	_ = v208
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int64
	_ = v236
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v274 int32
	_ = v274
	v3 = int32(0)
	v7 = int64(0)
	v16 = m.G0
	v18 = v16 - int32(112)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = v7
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 45, 1))))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v25<<(uint(int32(3))%32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8))) = v29
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = v18 + int32(28) - v34
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 2))))
	if base.Ui32(v35) <= base.Ui32(v36+int32(32768)) {
		v55 = F_my_malloc(m, v36, int32(65552))
		mBase = m.M
		v58 = m.ExcPending
		if v58 != 0 {
			return int32(0)
		} else {
			if v55 != 0 {
				v60 = v55
				v61 = int32(0)
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1543, 1))))
				if v63 != 0 {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v66 = v64 + v65
					if v66 != 0 {
						base.MemoryCopy(m, v60, v62, v66)
					} else {
					}
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v60
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v74 = v70
					v75 = v71
					v76 = v72
					v77 = v68
				} else {
					v74 = v3
					v75 = v3
					v76 = v3
					v77 = v3
				}
				v80 = F__ma_ck_real_delete(m, l0, l1, v18+int32(8))
				mBase = m.M
				v81 = m.ExcPending
				if v81 != 0 {
					return int32(0)
				} else {
					if v80 != 0 {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 336, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 336, 4))) = v83 | int32(2)
						v87 = m.G1
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(368))), 0, 4)))
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1204, 4))) = v92
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v62
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4)))
						v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 45, 1))))
						v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v174<<(uint(int32(3))%32))), 0, 8))) = v178
						v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
						if v180 == int32(0) {
							v207 = v7
							v208 = v80
						} else {
							v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
							if v185 == int32(1) {
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v190 = v188 + int32(1700)
								v191 = F___pthread_mutex_lock(m, v190)
								mBase = m.M
								v192 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1545, 1))) = uint8(v192)
								v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1336, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 264, 8))) = v194
								v196 = F___pthread_mutex_unlock(m, v190)
								mBase = m.M
								v199 = F_pthread_cond_signal(m, v188+int32(1728))
								mBase = m.M
							} else {
							}
							v202 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))) = uint8(v202)
							v207 = v7
							v208 = v80
						}
						v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
						if v216 != 0 {
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
							v222 = v216 << (uint(int32(4)) % 32)
							for {
								v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1196, 4)))
								v227 = v222 + v217
								v228 = int32(16)
								v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-v228)), 0, 4)))
								v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(12))), 0, 4)))
								v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 80, 8)))
								v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(4))), 0, 1))))
								F_pagecache_unlock_by_link(m, v226, v230, v233, int32(3), v236, v207, v239)
								mBase = m.M
								v242 = v222 - v228
								if v242 != 0 {
									v222 = v242
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
						v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 80, 8))) = int64(0)
						if v61 == int32(0) {
							F_my_free(m, v60)
							mBase = m.M
							v258 = m.ExcPending
							if v258 != 0 {
								return int32(0)
							} else {
								v274 = base.B2i32(v208 != int32(0))
								m.G0 = v18 + int32(112)
								return v274
							}
						} else {
							v274 = base.B2i32(v208 != int32(0))
							m.G0 = v18 + int32(112)
							return v274
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v62
						v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1543, 1))))
						if v96 == int32(0) {
							v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4)))
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 45, 1))))
							v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v174<<(uint(int32(3))%32))), 0, 8))) = v178
							v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
							if v180 == int32(0) {
								v207 = v7
								v208 = v80
							} else {
								v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
								if v185 == int32(1) {
									v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v190 = v188 + int32(1700)
									v191 = F___pthread_mutex_lock(m, v190)
									mBase = m.M
									v192 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1545, 1))) = uint8(v192)
									v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1336, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 264, 8))) = v194
									v196 = F___pthread_mutex_unlock(m, v190)
									mBase = m.M
									v199 = F_pthread_cond_signal(m, v188+int32(1728))
									mBase = m.M
								} else {
								}
								v202 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))) = uint8(v202)
								v207 = v7
								v208 = v80
							}
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
							if v216 != 0 {
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
								v222 = v216 << (uint(int32(4)) % 32)
								for {
									v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1196, 4)))
									v227 = v222 + v217
									v228 = int32(16)
									v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-v228)), 0, 4)))
									v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(12))), 0, 4)))
									v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 80, 8)))
									v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(4))), 0, 1))))
									F_pagecache_unlock_by_link(m, v226, v230, v233, int32(3), v236, v207, v239)
									mBase = m.M
									v242 = v222 - v228
									if v242 != 0 {
										v222 = v242
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 80, 8))) = int64(0)
							if v61 == int32(0) {
								F_my_free(m, v60)
								mBase = m.M
								v258 = m.ExcPending
								if v258 != 0 {
									return int32(0)
								} else {
									v274 = base.B2i32(v208 != int32(0))
									m.G0 = v18 + int32(112)
									return v274
								}
							} else {
								v274 = base.B2i32(v208 != int32(0))
								m.G0 = v18 + int32(112)
								return v274
							}
						} else {
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
							v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 45, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 105, 1))) = uint8(v101)
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 88, 8)))
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 99, 4))) = uint32(v104)
							v107 = int64(base.Ui64(v104) >> (uint(int64(48)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 98, 1))) = uint8(v107)
							v110 = int64(base.Ui64(v104) >> (uint(int64(32)) % 64))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 2))) = uint16(v110)
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 260, 4)))
							v115 = v112 + v101<<(uint(int32(3))%32)
							v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8)))
							if v116 == v100 {
								v134 = v18 + int32(106)
								v136 = int32(23)
							} else {
								if v100 == int64(-1) {
									v126 = int64(1099511627775)
								} else {
									v124 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1464, 4))))
									v125 = base.I64_div_u_s(v100, v124)
									v126 = v125
								}
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 106, 4))) = uint32(v126)
								v129 = int64(base.Ui64(v126) >> (uint(int64(32)) % 64))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 110, 1))) = uint8(v129)
								v134 = v18 + int32(111)
								v136 = int32(24)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = v77
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 8))) = v100
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v115
							v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 896, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 8))) = base.I64_extend_i32_u(base.B2i32(v140 == v101+int32(1)))
							v146 = v74 + v76
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4))) = v146
							v149 = v18 + int32(96)
							v150 = v134 - v149
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v150
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v149
							v167 = F_translog_write_record(m, v18+int32(16), v136, v103, l0, v146+v150, int32(4), v18-int32(-64), v18+int32(103), v18+int32(32))
							mBase = m.M
							v168 = m.ExcPending
							if v168 != 0 {
								return int32(0)
							} else {
								if v167 != 0 {
									v169 = int32(-1)
								} else {
									v169 = int32(0)
								}
								v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8)))
								v207 = v170
								v208 = v169
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
								if v216 != 0 {
									v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
									v222 = v216 << (uint(int32(4)) % 32)
									for {
										v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1196, 4)))
										v227 = v222 + v217
										v228 = int32(16)
										v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-v228)), 0, 4)))
										v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(12))), 0, 4)))
										v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 80, 8)))
										v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(4))), 0, 1))))
										F_pagecache_unlock_by_link(m, v226, v230, v233, int32(3), v236, v207, v239)
										mBase = m.M
										v242 = v222 - v228
										if v242 != 0 {
											v222 = v242
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
								v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 80, 8))) = int64(0)
								if v61 == int32(0) {
									F_my_free(m, v60)
									mBase = m.M
									v258 = m.ExcPending
									if v258 != 0 {
										return int32(0)
									} else {
										v274 = base.B2i32(v208 != int32(0))
										m.G0 = v18 + int32(112)
										return v274
									}
								} else {
									v274 = base.B2i32(v208 != int32(0))
									m.G0 = v18 + int32(112)
									return v274
								}
							}
						}
					}
				}
			} else {
				v274 = int32(1)
				m.G0 = v18 + int32(112)
				return v274
			}
		}
	} else {
		if base.B2i32(base.Ui32(v35) <= base.Ui32(v36|int32(65536)))&base.B2i32(base.Ui32(int32(4097)) <= base.Ui32(v36)) != 0 {
			v55 = F_my_malloc(m, v36, int32(65552))
			mBase = m.M
			v58 = m.ExcPending
			if v58 != 0 {
				return int32(0)
			} else {
				if v55 != 0 {
					v60 = v55
					v61 = int32(0)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1543, 1))))
					if v63 != 0 {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v66 = v64 + v65
						if v66 != 0 {
							base.MemoryCopy(m, v60, v62, v66)
						} else {
						}
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v60
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v74 = v70
						v75 = v71
						v76 = v72
						v77 = v68
					} else {
						v74 = v3
						v75 = v3
						v76 = v3
						v77 = v3
					}
					v80 = F__ma_ck_real_delete(m, l0, l1, v18+int32(8))
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						return int32(0)
					} else {
						if v80 != 0 {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 336, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 336, 4))) = v83 | int32(2)
							v87 = m.G1
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(368))), 0, 4)))
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1204, 4))) = v92
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v62
							v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4)))
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 45, 1))))
							v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v174<<(uint(int32(3))%32))), 0, 8))) = v178
							v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
							if v180 == int32(0) {
								v207 = v7
								v208 = v80
							} else {
								v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
								if v185 == int32(1) {
									v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v190 = v188 + int32(1700)
									v191 = F___pthread_mutex_lock(m, v190)
									mBase = m.M
									v192 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1545, 1))) = uint8(v192)
									v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1336, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 264, 8))) = v194
									v196 = F___pthread_mutex_unlock(m, v190)
									mBase = m.M
									v199 = F_pthread_cond_signal(m, v188+int32(1728))
									mBase = m.M
								} else {
								}
								v202 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))) = uint8(v202)
								v207 = v7
								v208 = v80
							}
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
							if v216 != 0 {
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
								v222 = v216 << (uint(int32(4)) % 32)
								for {
									v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1196, 4)))
									v227 = v222 + v217
									v228 = int32(16)
									v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-v228)), 0, 4)))
									v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(12))), 0, 4)))
									v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 80, 8)))
									v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(4))), 0, 1))))
									F_pagecache_unlock_by_link(m, v226, v230, v233, int32(3), v236, v207, v239)
									mBase = m.M
									v242 = v222 - v228
									if v242 != 0 {
										v222 = v242
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 80, 8))) = int64(0)
							if v61 == int32(0) {
								F_my_free(m, v60)
								mBase = m.M
								v258 = m.ExcPending
								if v258 != 0 {
									return int32(0)
								} else {
									v274 = base.B2i32(v208 != int32(0))
									m.G0 = v18 + int32(112)
									return v274
								}
							} else {
								v274 = base.B2i32(v208 != int32(0))
								m.G0 = v18 + int32(112)
								return v274
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v62
							v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1543, 1))))
							if v96 == int32(0) {
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4)))
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 45, 1))))
								v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v174<<(uint(int32(3))%32))), 0, 8))) = v178
								v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
								if v180 == int32(0) {
									v207 = v7
									v208 = v80
								} else {
									v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
									if v185 == int32(1) {
										v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v190 = v188 + int32(1700)
										v191 = F___pthread_mutex_lock(m, v190)
										mBase = m.M
										v192 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1545, 1))) = uint8(v192)
										v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1336, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 264, 8))) = v194
										v196 = F___pthread_mutex_unlock(m, v190)
										mBase = m.M
										v199 = F_pthread_cond_signal(m, v188+int32(1728))
										mBase = m.M
									} else {
									}
									v202 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))) = uint8(v202)
									v207 = v7
									v208 = v80
								}
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
								if v216 != 0 {
									v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
									v222 = v216 << (uint(int32(4)) % 32)
									for {
										v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1196, 4)))
										v227 = v222 + v217
										v228 = int32(16)
										v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-v228)), 0, 4)))
										v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(12))), 0, 4)))
										v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 80, 8)))
										v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(4))), 0, 1))))
										F_pagecache_unlock_by_link(m, v226, v230, v233, int32(3), v236, v207, v239)
										mBase = m.M
										v242 = v222 - v228
										if v242 != 0 {
											v222 = v242
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
								v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 80, 8))) = int64(0)
								if v61 == int32(0) {
									F_my_free(m, v60)
									mBase = m.M
									v258 = m.ExcPending
									if v258 != 0 {
										return int32(0)
									} else {
										v274 = base.B2i32(v208 != int32(0))
										m.G0 = v18 + int32(112)
										return v274
									}
								} else {
									v274 = base.B2i32(v208 != int32(0))
									m.G0 = v18 + int32(112)
									return v274
								}
							} else {
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
								v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 45, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 105, 1))) = uint8(v101)
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 88, 8)))
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 99, 4))) = uint32(v104)
								v107 = int64(base.Ui64(v104) >> (uint(int64(48)) % 64))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 98, 1))) = uint8(v107)
								v110 = int64(base.Ui64(v104) >> (uint(int64(32)) % 64))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 2))) = uint16(v110)
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 260, 4)))
								v115 = v112 + v101<<(uint(int32(3))%32)
								v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8)))
								if v116 == v100 {
									v134 = v18 + int32(106)
									v136 = int32(23)
								} else {
									if v100 == int64(-1) {
										v126 = int64(1099511627775)
									} else {
										v124 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1464, 4))))
										v125 = base.I64_div_u_s(v100, v124)
										v126 = v125
									}
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 106, 4))) = uint32(v126)
									v129 = int64(base.Ui64(v126) >> (uint(int64(32)) % 64))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 110, 1))) = uint8(v129)
									v134 = v18 + int32(111)
									v136 = int32(24)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = v77
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 8))) = v100
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v115
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 896, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 8))) = base.I64_extend_i32_u(base.B2i32(v140 == v101+int32(1)))
								v146 = v74 + v76
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4))) = v146
								v149 = v18 + int32(96)
								v150 = v134 - v149
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v150
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v149
								v167 = F_translog_write_record(m, v18+int32(16), v136, v103, l0, v146+v150, int32(4), v18-int32(-64), v18+int32(103), v18+int32(32))
								mBase = m.M
								v168 = m.ExcPending
								if v168 != 0 {
									return int32(0)
								} else {
									if v167 != 0 {
										v169 = int32(-1)
									} else {
										v169 = int32(0)
									}
									v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8)))
									v207 = v170
									v208 = v169
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
									if v216 != 0 {
										v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
										v222 = v216 << (uint(int32(4)) % 32)
										for {
											v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1196, 4)))
											v227 = v222 + v217
											v228 = int32(16)
											v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-v228)), 0, 4)))
											v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(12))), 0, 4)))
											v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 80, 8)))
											v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(4))), 0, 1))))
											F_pagecache_unlock_by_link(m, v226, v230, v233, int32(3), v236, v207, v239)
											mBase = m.M
											v242 = v222 - v228
											if v242 != 0 {
												v222 = v242
												continue
											} else {
												break
											}
											break
										}
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
									v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 80, 8))) = int64(0)
									if v61 == int32(0) {
										F_my_free(m, v60)
										mBase = m.M
										v258 = m.ExcPending
										if v258 != 0 {
											return int32(0)
										} else {
											v274 = base.B2i32(v208 != int32(0))
											m.G0 = v18 + int32(112)
											return v274
										}
									} else {
										v274 = base.B2i32(v208 != int32(0))
										m.G0 = v18 + int32(112)
										return v274
									}
								}
							}
						}
					}
				} else {
					v274 = int32(1)
					m.G0 = v18 + int32(112)
					return v274
				}
			}
		} else {
			v50 = v18 - (v36+int32(15))&int32(131056)
			m.G0 = v50
			v60 = v50
			v61 = int32(1)
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1543, 1))))
			if v63 != 0 {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v66 = v64 + v65
				if v66 != 0 {
					base.MemoryCopy(m, v60, v62, v66)
				} else {
				}
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v60
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v74 = v70
				v75 = v71
				v76 = v72
				v77 = v68
			} else {
				v74 = v3
				v75 = v3
				v76 = v3
				v77 = v3
			}
			v80 = F__ma_ck_real_delete(m, l0, l1, v18+int32(8))
			mBase = m.M
			v81 = m.ExcPending
			if v81 != 0 {
				return int32(0)
			} else {
				if v80 != 0 {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 336, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 336, 4))) = v83 | int32(2)
					v87 = m.G1
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(368))), 0, 4)))
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1204, 4))) = v92
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v62
					v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4)))
					v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 45, 1))))
					v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v174<<(uint(int32(3))%32))), 0, 8))) = v178
					v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
					if v180 == int32(0) {
						v207 = v7
						v208 = v80
					} else {
						v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
						if v185 == int32(1) {
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v190 = v188 + int32(1700)
							v191 = F___pthread_mutex_lock(m, v190)
							mBase = m.M
							v192 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1545, 1))) = uint8(v192)
							v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1336, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 264, 8))) = v194
							v196 = F___pthread_mutex_unlock(m, v190)
							mBase = m.M
							v199 = F_pthread_cond_signal(m, v188+int32(1728))
							mBase = m.M
						} else {
						}
						v202 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))) = uint8(v202)
						v207 = v7
						v208 = v80
					}
					v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
					if v216 != 0 {
						v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
						v222 = v216 << (uint(int32(4)) % 32)
						for {
							v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1196, 4)))
							v227 = v222 + v217
							v228 = int32(16)
							v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-v228)), 0, 4)))
							v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(12))), 0, 4)))
							v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 80, 8)))
							v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(4))), 0, 1))))
							F_pagecache_unlock_by_link(m, v226, v230, v233, int32(3), v236, v207, v239)
							mBase = m.M
							v242 = v222 - v228
							if v242 != 0 {
								v222 = v242
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
					v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 80, 8))) = int64(0)
					if v61 == int32(0) {
						F_my_free(m, v60)
						mBase = m.M
						v258 = m.ExcPending
						if v258 != 0 {
							return int32(0)
						} else {
							v274 = base.B2i32(v208 != int32(0))
							m.G0 = v18 + int32(112)
							return v274
						}
					} else {
						v274 = base.B2i32(v208 != int32(0))
						m.G0 = v18 + int32(112)
						return v274
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v62
					v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1543, 1))))
					if v96 == int32(0) {
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 260, 4)))
						v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 45, 1))))
						v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v174<<(uint(int32(3))%32))), 0, 8))) = v178
						v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
						if v180 == int32(0) {
							v207 = v7
							v208 = v80
						} else {
							v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
							if v185 == int32(1) {
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v190 = v188 + int32(1700)
								v191 = F___pthread_mutex_lock(m, v190)
								mBase = m.M
								v192 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1545, 1))) = uint8(v192)
								v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1336, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 264, 8))) = v194
								v196 = F___pthread_mutex_unlock(m, v190)
								mBase = m.M
								v199 = F_pthread_cond_signal(m, v188+int32(1728))
								mBase = m.M
							} else {
							}
							v202 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))) = uint8(v202)
							v207 = v7
							v208 = v80
						}
						v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
						if v216 != 0 {
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
							v222 = v216 << (uint(int32(4)) % 32)
							for {
								v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1196, 4)))
								v227 = v222 + v217
								v228 = int32(16)
								v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-v228)), 0, 4)))
								v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(12))), 0, 4)))
								v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 80, 8)))
								v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(4))), 0, 1))))
								F_pagecache_unlock_by_link(m, v226, v230, v233, int32(3), v236, v207, v239)
								mBase = m.M
								v242 = v222 - v228
								if v242 != 0 {
									v222 = v242
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
						v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 80, 8))) = int64(0)
						if v61 == int32(0) {
							F_my_free(m, v60)
							mBase = m.M
							v258 = m.ExcPending
							if v258 != 0 {
								return int32(0)
							} else {
								v274 = base.B2i32(v208 != int32(0))
								m.G0 = v18 + int32(112)
								return v274
							}
						} else {
							v274 = base.B2i32(v208 != int32(0))
							m.G0 = v18 + int32(112)
							return v274
						}
					} else {
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8)))
						v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 45, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 105, 1))) = uint8(v101)
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 88, 8)))
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 99, 4))) = uint32(v104)
						v107 = int64(base.Ui64(v104) >> (uint(int64(48)) % 64))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 98, 1))) = uint8(v107)
						v110 = int64(base.Ui64(v104) >> (uint(int64(32)) % 64))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 2))) = uint16(v110)
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 260, 4)))
						v115 = v112 + v101<<(uint(int32(3))%32)
						v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 8)))
						if v116 == v100 {
							v134 = v18 + int32(106)
							v136 = int32(23)
						} else {
							if v100 == int64(-1) {
								v126 = int64(1099511627775)
							} else {
								v124 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1464, 4))))
								v125 = base.I64_div_u_s(v100, v124)
								v126 = v125
							}
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 106, 4))) = uint32(v126)
							v129 = int64(base.Ui64(v126) >> (uint(int64(32)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 110, 1))) = uint8(v129)
							v134 = v18 + int32(111)
							v136 = int32(24)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = v77
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 8))) = v100
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v115
						v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 896, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 8))) = base.I64_extend_i32_u(base.B2i32(v140 == v101+int32(1)))
						v146 = v74 + v76
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4))) = v146
						v149 = v18 + int32(96)
						v150 = v134 - v149
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v150
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v149
						v167 = F_translog_write_record(m, v18+int32(16), v136, v103, l0, v146+v150, int32(4), v18-int32(-64), v18+int32(103), v18+int32(32))
						mBase = m.M
						v168 = m.ExcPending
						if v168 != 0 {
							return int32(0)
						} else {
							if v167 != 0 {
								v169 = int32(-1)
							} else {
								v169 = int32(0)
							}
							v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8)))
							v207 = v170
							v208 = v169
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
							if v216 != 0 {
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
								v222 = v216 << (uint(int32(4)) % 32)
								for {
									v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 1196, 4)))
									v227 = v222 + v217
									v228 = int32(16)
									v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-v228)), 0, 4)))
									v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(12))), 0, 4)))
									v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 80, 8)))
									v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227-int32(4))), 0, 1))))
									F_pagecache_unlock_by_link(m, v226, v230, v233, int32(3), v236, v207, v239)
									mBase = m.M
									v242 = v222 - v228
									if v242 != 0 {
										v222 = v242
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 80, 8))) = int64(0)
							if v61 == int32(0) {
								F_my_free(m, v60)
								mBase = m.M
								v258 = m.ExcPending
								if v258 != 0 {
									return int32(0)
								} else {
									v274 = base.B2i32(v208 != int32(0))
									m.G0 = v18 + int32(112)
									return v274
								}
							} else {
								v274 = base.B2i32(v208 != int32(0))
								m.G0 = v18 + int32(112)
								return v274
							}
						}
					}
				}
			}
		}
	}
}
func F__ma_cmp_dynamic_unique(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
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
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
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
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = v14 + int32(12) - v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 836, 4)))
	if base.Ui32(v20) <= base.Ui32(v22+int32(32768)) {
		v41 = F_my_malloc(m, v22, int32(65552))
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			if v41 == int32(0) {
				v80 = int32(1)
				m.G0 = v14 + int32(16)
				return v80
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v49 = v41
				v50 = int32(0)
				v51 = v48
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 900, 4)))
				if v54 != 0 {
					v55 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v55
				} else {
				}
				v60 = F__ma_read_dynamic_record(m, l0, v49, l3)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					return int32(0)
				} else {
					if v60 == int32(0) {
						v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
						v65 = F_mi_unique_comp(m, l1, l2, v49, v64)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							v69 = base.B2i32(v65 != int32(0))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 900, 4)))
							if v71 != 0 {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
								F_my_free(m, v72)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v52
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v53
									if v50 != 0 {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									} else {
										F_my_free(m, v49)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											v80 = v69
											m.G0 = v14 + int32(16)
											return v80
										}
									}
								}
							} else {
								if v50 != 0 {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								} else {
									F_my_free(m, v49)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									}
								}
							}
						}
					} else {
						v69 = int32(1)
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 900, 4)))
						if v71 != 0 {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
							F_my_free(m, v72)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v52
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v53
								if v50 != 0 {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								} else {
									F_my_free(m, v49)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									}
								}
							}
						} else {
							if v50 != 0 {
								v80 = v69
								m.G0 = v14 + int32(16)
								return v80
							} else {
								F_my_free(m, v49)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								}
							}
						}
					}
				}
			}
		}
	} else {
		if base.B2i32(base.Ui32(v20) <= base.Ui32(v22+int32(65536)))&base.B2i32(base.Ui32(int32(4097)) <= base.Ui32(v22)) != 0 {
			v41 = F_my_malloc(m, v22, int32(65552))
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				if v41 == int32(0) {
					v80 = int32(1)
					m.G0 = v14 + int32(16)
					return v80
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v49 = v41
					v50 = int32(0)
					v51 = v48
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 900, 4)))
					if v54 != 0 {
						v55 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v55
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v55
					} else {
					}
					v60 = F__ma_read_dynamic_record(m, l0, v49, l3)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						if v60 == int32(0) {
							v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
							v65 = F_mi_unique_comp(m, l1, l2, v49, v64)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return int32(0)
							} else {
								v69 = base.B2i32(v65 != int32(0))
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 900, 4)))
								if v71 != 0 {
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
									F_my_free(m, v72)
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v52
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v53
										if v50 != 0 {
											v80 = v69
											m.G0 = v14 + int32(16)
											return v80
										} else {
											F_my_free(m, v49)
											mBase = m.M
											v78 = m.ExcPending
											if v78 != 0 {
												return int32(0)
											} else {
												v80 = v69
												m.G0 = v14 + int32(16)
												return v80
											}
										}
									}
								} else {
									if v50 != 0 {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									} else {
										F_my_free(m, v49)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											v80 = v69
											m.G0 = v14 + int32(16)
											return v80
										}
									}
								}
							}
						} else {
							v69 = int32(1)
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 900, 4)))
							if v71 != 0 {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
								F_my_free(m, v72)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v52
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v53
									if v50 != 0 {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									} else {
										F_my_free(m, v49)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											v80 = v69
											m.G0 = v14 + int32(16)
											return v80
										}
									}
								}
							} else {
								if v50 != 0 {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								} else {
									F_my_free(m, v49)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									}
								}
							}
						}
					}
				}
			}
		} else {
			v36 = v14 - (v22+int32(15))&int32(-16)
			m.G0 = v36
			v49 = v36
			v50 = int32(1)
			v51 = v21
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 900, 4)))
			if v54 != 0 {
				v55 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v55
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v55
			} else {
			}
			v60 = F__ma_read_dynamic_record(m, l0, v49, l3)
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
				return int32(0)
			} else {
				if v60 == int32(0) {
					v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
					v65 = F_mi_unique_comp(m, l1, l2, v49, v64)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						v69 = base.B2i32(v65 != int32(0))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 900, 4)))
						if v71 != 0 {
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
							F_my_free(m, v72)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v52
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v53
								if v50 != 0 {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								} else {
									F_my_free(m, v49)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v80 = v69
										m.G0 = v14 + int32(16)
										return v80
									}
								}
							}
						} else {
							if v50 != 0 {
								v80 = v69
								m.G0 = v14 + int32(16)
								return v80
							} else {
								F_my_free(m, v49)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								}
							}
						}
					}
				} else {
					v69 = int32(1)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 900, 4)))
					if v71 != 0 {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
						F_my_free(m, v72)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v52
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v53
							if v50 != 0 {
								v80 = v69
								m.G0 = v14 + int32(16)
								return v80
							} else {
								F_my_free(m, v49)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									v80 = v69
									m.G0 = v14 + int32(16)
									return v80
								}
							}
						}
					} else {
						if v50 != 0 {
							v80 = v69
							m.G0 = v14 + int32(16)
							return v80
						} else {
							F_my_free(m, v49)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int32(0)
							} else {
								v80 = v69
								m.G0 = v14 + int32(16)
								return v80
							}
						}
					}
				}
			}
		}
	}
}
func F__ma_compact_block_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int64
	_ = v79
	var v82 int64
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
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
	var v316 int64
	_ = v316
	var v319 int64
	_ = v319
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v472 int32
	_ = v472
	var v478 int32
	_ = v478
	var v485 int32
	_ = v485
	var v500 int32
	_ = v500
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	v6 = l5
	v7 = int32(0)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	v24 = l1 + v23
	v26 = l2 << (uint(int32(2)) % 32)
	v27 = v24 - v26
	v28 = int32(8)
	v29 = v27 - v28
	v31 = v24 - v28
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
	v34 = v7 - v26
	if v7 < v34 {
		v260 = v31
		v263 = v7
	} else {
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
		v39 = v37 + int32(12)
		if l4 != int64(0) {
			v48 = v39
			v49 = v39
			v50 = v39
			v52 = v7
			v53 = v31
			v56 = v7
			for {
				v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 2))))
				if v64 == int32(0) {
					v136 = v48
					v137 = v49
					v138 = v50
					v140 = v52
					v142 = v56
				} else {
					v68 = v53 + int32(2)
					v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 2))))
					if v69 == int32(0) {
						v98 = v64
						v99 = int32(0)
						v101 = v56
					} else {
						v73 = v64 + l1
						v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
						if v74&int32(1) == int32(0) {
							v98 = v64
							v99 = v69
							v101 = v56
						} else {
							v79 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1, 4))))
							v82 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(5))), 0, 2))))
							if base.Ui64(l4) <= base.Ui64(v79|v82<<(uint(int64(32))%64)) {
								v98 = v64
								v99 = v69
								v101 = v56
							} else {
								v87 = int32(6)
								v88 = v64 + v87
								v91 = v74 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v88)), 0, 1))) = uint8(v91)
								v94 = v69 - v87
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 2))) = uint16(v94)
								v98 = v88
								v99 = v94
								v101 = v56 + v87
							}
						}
					}
					if v98 != v48 {
						v104 = v48 - v50
						if v49 == v50 {
						} else {
							if v104 == int32(0) {
							} else {
								base.MemoryCopy(m, l1+v49, l1+v50, v104)
							}
						}
						v111 = v104 + v49
						v114 = v111
						v115 = v98
						v116 = v98 - v111
					} else {
						v114 = v49
						v115 = v50
						v116 = v52
					}
					v117 = v98 - v116
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 2))) = uint16(v117)
					v119 = v98 + v99
					if base.Ui32(v6) <= base.Ui32(v99) {
						v136 = v119
						v137 = v114
						v138 = v115
						v140 = v116
						v142 = v101
					} else {
						if v99 == int32(0) {
							v136 = v119
							v137 = v114
							v138 = v115
							v140 = v116
							v142 = v101
						} else {
							v123 = l1 + v114
							v124 = v119 - v115
							if v124 != 0 {
								base.MemoryCopy(m, v123, l1+v115, v124)
							} else {
							}
							v128 = v6 - v99
							if v128 != 0 {
								base.MemoryFill(m, v124+v123, int32(0), v128)
							} else {
							}
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 2))) = uint16(v6)
							v134 = v6 + v114
							v136 = v134
							v137 = v134
							v138 = v134
							v140 = int32(0)
							v142 = v101 - v128
						}
					}
				}
				v146 = v53 - int32(4)
				if base.Ui32(v29) <= base.Ui32(v146) {
					v48 = v136
					v49 = v137
					v50 = v138
					v52 = v140
					v53 = v146
					v56 = v142
					continue
				} else {
					break
				}
				break
			}
			v226 = v136
			v227 = v137
			v228 = v138
			v231 = v146
			v234 = v142
		} else {
			v154 = v39
			v155 = v39
			v156 = v39
			v158 = v7
			v159 = v31
			v162 = v7
			for {
				v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))))
				if v170 == int32(0) {
					v209 = v154
					v210 = v155
					v211 = v156
					v213 = v158
					v215 = v162
				} else {
					v174 = v159 + int32(2)
					v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 2))))
					if v170 != v154 {
						v177 = v154 - v156
						if v155 == v156 {
						} else {
							if v177 == int32(0) {
							} else {
								base.MemoryCopy(m, l1+v155, l1+v156, v177)
							}
						}
						v184 = v177 + v155
						v187 = v184
						v188 = v170
						v189 = v170 - v184
					} else {
						v187 = v155
						v188 = v156
						v189 = v158
					}
					v190 = v170 - v189
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))) = uint16(v190)
					v192 = v170 + v175
					if base.Ui32(v6) <= base.Ui32(v175) {
						v209 = v192
						v210 = v187
						v211 = v188
						v213 = v189
						v215 = v162
					} else {
						if v175 == int32(0) {
							v209 = v192
							v210 = v187
							v211 = v188
							v213 = v189
							v215 = v162
						} else {
							v196 = l1 + v187
							v197 = v192 - v188
							if v197 != 0 {
								base.MemoryCopy(m, v196, l1+v188, v197)
							} else {
							}
							v201 = v6 - v175
							if v201 != 0 {
								base.MemoryFill(m, v197+v196, int32(0), v201)
							} else {
							}
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 2))) = uint16(v6)
							v207 = v6 + v187
							v209 = v207
							v210 = v207
							v211 = v207
							v213 = int32(0)
							v215 = v162 - v201
						}
					}
				}
				v218 = v159 - int32(4)
				if base.Ui32(v29) <= base.Ui32(v218) {
					v154 = v209
					v155 = v210
					v156 = v211
					v158 = v213
					v159 = v218
					v162 = v215
					continue
				} else {
					break
				}
				break
			}
			v226 = v209
			v227 = v210
			v228 = v211
			v231 = v218
			v234 = v215
		}
		if v227 == v228 {
			v260 = v231
			v263 = v234
		} else {
			v243 = v226 - v228
			if v243 == int32(0) {
				v260 = v231
				v263 = v234
			} else {
				base.MemoryCopy(m, l1+v227, l1+v228, v243)
				v260 = v231
				v263 = v234
			}
		}
	}
	v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 2))))
	if v32-int32(1) != l2 {
		v279 = v23 - v32<<(uint(int32(2))%32) - int32(4)
		v280 = l1 + v279
		if base.Ui32(v260) < base.Ui32(v280) {
			v478 = v280
			v485 = v279
		} else {
			if l4 != int64(0) {
				v285 = v280
				v292 = v279
				v293 = v279
				v294 = v279
				v300 = int32(0)
				for {
					v307 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 2))))
					if v307 != 0 {
						v309 = v285 + int32(2)
						v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 2))))
						v311 = v310 + v307
						v312 = l1 + v307
						v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 1))))
						if v313&int32(1) != 0 {
							v316 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 1, 4))))
							v319 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+int32(5))), 0, 2))))
							if base.Ui64(v316|v319<<(uint(int64(32))%64)) < base.Ui64(l4) {
								v324 = int32(6)
								v325 = v307 + v324
								v328 = v313 & int32(254)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v325)), 0, 1))) = uint8(v328)
								v331 = v310 - v324
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 2))) = uint16(v331)
								v333 = v325
								v334 = v331
							} else {
								v333 = v307
								v334 = v310
							}
							if base.Ui32(v334) < base.Ui32(v6) {
								v336 = v6 - v334
								if base.Ui32(v294) < base.Ui32(v336+v311) {
									v340 = v336 + (v311 - v294)
									if v334 != 0 {
										v341 = l1 + v333
										base.MemoryCopy(m, v341-v340, v341, v334)
									} else {
									}
									v346 = v333 - v340
								} else {
									v346 = v333
								}
								if v336 != 0 {
									base.MemoryFill(m, l1+v294-v336, int32(0), v336)
								} else {
								}
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 2))) = uint16(v6)
								v355 = v346
								v356 = v294 - v336
							} else {
								v355 = v333
								v356 = v294
							}
							v361 = v355
							v362 = v356
							v365 = v355 + v334
						} else {
							v361 = v307
							v362 = v294
							v365 = v311
						}
						if v362 != v365 {
							v368 = v293 - v362
							if v292 == v293 {
							} else {
								if v368 == int32(0) {
								} else {
									base.MemoryCopy(m, l1+v292-v368, l1+v362, v368)
								}
							}
							v376 = v292 - v368
							v378 = v376
							v379 = v365
							v381 = v376 - v365
						} else {
							v378 = v292
							v379 = v293
							v381 = v300
						}
						v382 = v361 + v381
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 2))) = uint16(v382)
						v385 = v378
						v386 = v379
						v387 = v361
						v392 = v381
					} else {
						v385 = v292
						v386 = v293
						v387 = v294
						v392 = v300
					}
					v395 = v285 + int32(4)
					if base.Ui32(v395) <= base.Ui32(v260) {
						v285 = v395
						v292 = v385
						v293 = v386
						v294 = v387
						v300 = v392
						continue
					} else {
						break
					}
					break
				}
				v449 = v395
				v456 = v385
				v457 = v386
				v458 = v387
			} else {
				v398 = v280
				v403 = int32(0)
				v405 = v279
				v406 = v279
				v407 = v279
				for {
					v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 2))))
					if v420 != 0 {
						v423 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398+int32(2))), 0, 2))))
						v424 = v423 + v420
						if v407 != v424 {
							v426 = v406 - v407
							if v405 == v406 {
							} else {
								if v426 == int32(0) {
								} else {
									base.MemoryCopy(m, l1+v405-v426, l1+v407, v426)
								}
							}
							v434 = v405 - v426
							v436 = v434 - v424
							v437 = v434
							v438 = v424
						} else {
							v436 = v403
							v437 = v405
							v438 = v406
						}
						v439 = v436 + v420
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 2))) = uint16(v439)
						v441 = v436
						v442 = v437
						v443 = v438
						v444 = v420
					} else {
						v441 = v403
						v442 = v405
						v443 = v406
						v444 = v407
					}
					v447 = v398 + int32(4)
					if base.Ui32(v447) <= base.Ui32(v260) {
						v398 = v447
						v403 = v441
						v405 = v442
						v406 = v443
						v407 = v444
						continue
					} else {
						break
					}
					break
				}
				v449 = v447
				v456 = v442
				v457 = v443
				v458 = v444
			}
			if v456 == v457 {
				v478 = v449
				v485 = v458
			} else {
				v472 = v457 - v458
				if v472 != 0 {
					base.MemoryCopy(m, l1+v456-v472, l1+v458, v472)
				} else {
				}
				v478 = v449
				v485 = v456 - v472
			}
		}
		v500 = v485 - v271
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 2, 2))) = uint16(v500)
		return
	} else {
		if l3 != 0 {
			v507 = v23 + v34 - v271 - int32(8)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27-int32(6))), 0, 2))) = uint16(v507)
		} else {
			v509 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
			v510 = v509 + v263
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))) = uint16(v510)
		}
		v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))))
		v514 = v512 & int32(127)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))) = uint8(v514)
		return
	}
}
func F__ma_copy_key(m *base.Module, l0 int32, l1 int32) {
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
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v6 = v4 + v5
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		base.MemoryCopy(m, v7, v8, v6)
	} else {
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v16
	return
}
func F__ma_decrement_open_count(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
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
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1535, 1))))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
		v15 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1535, 1))) = uint8(v15)
		if l1 == v15 {
		} else {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893356, 0, 1))))
			if v20 != 0 {
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1358, 1))))
				if v22&int32(1) != 0 {
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
					if v25 == int32(1) {
					} else {
						v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 1))))
						if v28 == int32(0) {
							v33 = F___pthread_mutex_lock(m, v21+int32(1672))
							mBase = m.M
						} else {
						}
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1396, 4)))
						if v34 < int32(0) {
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
							if v37 != 0 {
								v49 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4))) = v49
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1324, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v51
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1452, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1452, 4))) = v53 + v49
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1460, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1460, 4))) = v57 + v49
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1456, 4)))
								if v38 != int32(1) {
									v49 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4))) = v49
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1324, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v51
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1452, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1452, 4))) = v53 + v49
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1460, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1460, 4))) = v57 + v49
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1456, 4))) = int32(0)
									v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1452, 4)))
									v44 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1452, 4))) = v43 + v44
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4))) = v44
								}
							}
						}
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 1))))
						if v61 != 0 {
						} else {
							v64 = F___pthread_mutex_unlock(m, v21+int32(1672))
							mBase = m.M
						}
					}
				}
			}
		}
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 332, 4)))
		if v66 == int32(0) {
			if l1 == int32(0) {
				m.G0 = v10 + int32(16)
				return
			} else {
				v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893356, 0, 1))))
				if v99 != 0 {
					m.G0 = v10 + int32(16)
					return
				} else {
					v100 = F_maria_lock_database(m, l0, v14)
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						return
					} else {
						m.G0 = v10 + int32(16)
						return
					}
				}
			}
		} else {
			v69 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1534, 1))) = uint8(v69)
			v72 = v66 - v69
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 332, 4))) = v72
			v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1529, 1))))
			if v74 != 0 {
				if l1 == int32(0) {
					m.G0 = v10 + int32(16)
					return
				} else {
					v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893356, 0, 1))))
					if v99 != 0 {
						m.G0 = v10 + int32(16)
						return
					} else {
						v100 = F_maria_lock_database(m, l0, v14)
						mBase = m.M
						v101 = m.ExcPending
						if v101 != 0 {
							return
						} else {
							m.G0 = v10 + int32(16)
							return
						}
					}
				}
			} else {
				v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1543, 1))))
				if v75 != 0 {
					if l1 == int32(0) {
						m.G0 = v10 + int32(16)
						return
					} else {
						v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893356, 0, 1))))
						if v99 != 0 {
							m.G0 = v10 + int32(16)
							return
						} else {
							v100 = F_maria_lock_database(m, l0, v14)
							mBase = m.M
							v101 = m.ExcPending
							if v101 != 0 {
								return
							} else {
								m.G0 = v10 + int32(16)
								return
							}
						}
					}
				} else {
					v76 = int32(8)
					v82 = v72<<(uint(v76)%32) | int32(base.Ui32(v72&int32(65280))>>(uint(v76)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 2))) = uint16(v82)
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1396, 4)))
					v90 = F_my_pwrite(m, v84, v10+int32(14), int32(2), int64(24), int32(4))
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						return
					} else {
						if l1 == int32(0) {
							m.G0 = v10 + int32(16)
							return
						} else {
							v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893356, 0, 1))))
							if v99 != 0 {
								m.G0 = v10 + int32(16)
								return
							} else {
								v100 = F_maria_lock_database(m, l0, v14)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									return
								} else {
									m.G0 = v10 + int32(16)
									return
								}
							}
						}
					}
				}
			}
		}
	} else {
		m.G0 = v10 + int32(16)
		return
	}
}
func F__ma_dpointer(m *base.Module, l0 int32, l1 int32, l2 int64) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v109 int32
	_ = v109
	var v113 int64
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v154 int32
	_ = v154
	var v169 int32
	_ = v169
	v5 = int64(-1)
	if l2 != v5 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32, int64) int64)(m, l0, l2)
		mBase = m.M
		v10 = v9
	} else {
		v10 = v5
	}
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1372, 4)))
	switch v11 {
	case 0:
		return
	default:
		F_abort(m)
		mBase = m.M
		v134 = m.ExcPending
		if v134 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	case 2:
		v124 = base.I32_wrap_i64(v10)
		v125 = int32(8)
		v131 = v124<<(uint(v125)%32) | int32(base.Ui32(v124&int32(65280))>>(uint(v125)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v131)
		return
	case 3:
		v113 = int64(base.Ui64(v10) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v113)
		v115 = base.I32_wrap_i64(v10)
		v116 = int32(8)
		v122 = v115<<(uint(v116)%32) | int32(base.Ui32(v115&int32(65280))>>(uint(v116)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 2))) = uint16(v122)
		return
	case 4:
		v95 = base.I32_wrap_i64(v10)
		v109 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v95) >> (uint(int32(24)) % 32)))
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v95)>>(uint(int32(16))%32)))
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v95)>>(uint(int32(8))%32)))
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v95)
		base.Simd_p_v128_store32_lane(m, l1, v109, v109, __sv1, __sv1__h)
		return
	case 5:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v10)
		v79 = base.I32_wrap_i64(v10)
		v92 = int32(0)
		__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v10) >> (uint(int64(32)) % 64))))
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v79)>>(uint(int32(24))%32)))
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v79)>>(uint(int32(16))%32)))
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v79)>>(uint(int32(8))%32)))
		base.Simd_p_v128_store32_lane(m, l1, v92, v92, __sv5, __sv5__h)
		return
	case 6:
		v45 = base.I32_wrap_i64(v10)
		v46 = int32(8)
		v52 = v45<<(uint(v46)%32) | int32(base.Ui32(v45&int32(65280))>>(uint(v46)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v52)
		v71 = int32(0)
		__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v10) >> (uint(int64(40)) % 64))))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v10)>>(uint(int64(32))%64))))
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v45)>>(uint(int32(24))%32)))
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v45)>>(uint(int32(16))%32)))
		base.Simd_p_v128_store32_lane(m, l1, v71, v71, __sv9, __sv9__h)
		return
	case 7:
		v13 = int64(base.Ui64(v10) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v13)
		v15 = base.I32_wrap_i64(v10)
		v16 = int32(8)
		v22 = v15<<(uint(v16)%32) | int32(base.Ui32(v15&int32(65280))>>(uint(v16)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 2))) = uint16(v22)
		v42 = int32(0)
		__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v10) >> (uint(int64(48)) % 64))))
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v10)>>(uint(int64(40))%64))))
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v10)>>(uint(int64(32))%64))))
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v15)>>(uint(int32(24))%32)))
		base.Simd_p_v128_store32_lane(m, l1, v42, v42, __sv13, __sv13__h)
		return
	case 8:
		v154 = base.I32_wrap_i64(v10)
		v169 = int32(0)
		__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v10) >> (uint(int64(56)) % 64))))
		__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v10)>>(uint(int64(48))%64))))
		__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v10)>>(uint(int64(40))%64))))
		__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v10)>>(uint(int64(32))%64))))
		__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v154)>>(uint(int32(24))%32)))
		__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v154)>>(uint(int32(16))%32)))
		__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v154)>>(uint(int32(8))%32)))
		__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v154)
		base.Simd_p_v128_store64_lane(m, l1, v169, v169, __sv17, __sv17__h)
		return
	}
}
func F__ma_find_half_pos(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
	v20 = v16 + v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v22 = v20 + v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v26 = v25 - v20
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 42, 1))))
	if v28&int32(46) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v86
L2:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v55 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v55)
	v65 = v22
	goto L6
L3:
	;
	if v24&int32(2) != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 50, 2))))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v33 - v34
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 1372, 4)))
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v38
	v42 = v33 + v16
	v45 = base.I32_div_u_s(v26, v42<<(uint(int32(1))%32))
	v47 = v22 + v45*v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v47 + v42
	if v42 == v39 {
		v86 = v47
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	base.MemoryCopy(m, v52, v47, v42)
	v86 = v47
	goto L1
L6:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 4)))
	v75 = m.T0[v74].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v24, v16, v14+int32(12))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v82
	v86 = v65
	goto L1
L8:
	;
	return int32(0)
L9:
	;
	if v75 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v86 = int32(0)
	goto L1
L11:
	;
	goto L12
L12:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if base.Ui32(v82) < base.Ui32(v22+int32(base.Ui32(v26)>>(uint(int32(1))%32))-v20) {
		v65 = v82
		goto L6
	} else {
		goto L13
	}
L13:
	;
	goto L7
}
func F__ma_ft_del(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	v9 = m.G0
	v11 = v9 - int32(352)
	m.G0 = v11
	v14 = l0 + int32(552)
	v16 = F_maria_ftparser_call_initializer(m, l0, l1, int32(0))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v21 = v11 + int32(12)
			v22 = int32(0)
			base.MemoryFill(m, v21, v22, int32(340))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v22
			v29 = F__ma_ft_parse(m, v21, l0, l1, l3, v16, v14)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				if v29 == int32(0) {
					v37 = F_maria_ft_linearize(m, v11+int32(12), v14)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						if v37 == int32(0) {
							v44 = int32(-1)
							F_free_root(m, v14, int32(2))
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								m.G0 = v11 + int32(352)
								return v44
							}
						} else {
							v41 = F__ma_ft_erase(m, l0, l1, l2, v37, l4)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								v44 = v41
								F_free_root(m, v14, int32(2))
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return int32(0)
								} else {
									m.G0 = v11 + int32(352)
									return v44
								}
							}
						}
					}
				} else {
					v44 = int32(-1)
					F_free_root(m, v14, int32(2))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						m.G0 = v11 + int32(352)
						return v44
					}
				}
			}
		} else {
			v44 = int32(-1)
			F_free_root(m, v14, int32(2))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				m.G0 = v11 + int32(352)
				return v44
			}
		}
	}
}
func F__ma_get_status(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v12 int32
	_ = v12
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v14 int32
	_ = v14
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v16 int64
	_ = v16
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v2 = l1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(64)
	v12 = int32(48)
	v14 = int32(32)
	v13, v13__h, v15, v15__h = base.Simd_p_fx1012(m, v7, l0)
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1113, 1))) = uint8(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l0 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v16
	base.Simd_p_v128_store(m, l0, v14, v15, v15__h)
	base.Simd_p_v128_store(m, l0, v12, v13, v13__h)
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
	v28 = v26 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v28)
	return int32(0)
}
func F__ma_lock_key_del(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v40 int64
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))))
	if v6 != int32(1) {
		v10 = v5 + int32(1700)
		v11 = F___pthread_mutex_lock(m, v10)
		mBase = m.M
		if l1 != 0 {
			v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 264, 8)))
			if v12 == int64(-1) {
				v44 = F___pthread_mutex_unlock(m, v10)
				mBase = m.M
				v45 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))) = uint8(v45)
				return int32(1)
			} else {
				v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1545, 1))))
				if v15 != 0 {
					for {
						v23 = F___pthread_cond_timedwait(m, v5+int32(1728), v10, int32(0))
						mBase = m.M
						v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1545, 1))))
						if v24 != 0 {
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				v29 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))) = uint8(v29)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1545, 1))) = uint8(v29)
				v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 264, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1336, 8))) = v33
				v35 = F___pthread_mutex_unlock(m, v10)
				mBase = m.M
				v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1336, 8)))
				return base.B2i32(v40 == int64(-1))
			}
		} else {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1545, 1))))
			if v15 != 0 {
				for {
					v23 = F___pthread_cond_timedwait(m, v5+int32(1728), v10, int32(0))
					mBase = m.M
					v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1545, 1))))
					if v24 != 0 {
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v29 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1110, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1545, 1))) = uint8(v29)
			v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 264, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1336, 8))) = v33
			v35 = F___pthread_mutex_unlock(m, v10)
			mBase = m.M
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1336, 8)))
			return base.B2i32(v40 == int64(-1))
		}
	} else {
		v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1336, 8)))
		return base.B2i32(v40 == int64(-1))
	}
}
func F__ma_log_prefix(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	v2 = l1
	v3 = l2
	v10 = m.G0
	v12 = v10 - int32(96)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 55, 1))) = uint8(v17)
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v20 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1464, 4))))
	v21 = base.I64_div_u_s(v19, v20)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 50, 4))) = uint32(v21)
	v24 = int64(base.Ui64(v21) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 54, 1))) = uint8(v24)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1380, 4)))
	v27 = v14 + v26
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27-int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 1))) = uint8(v30)
	if v3 < int32(0) {
		v34 = int32(5)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 57, 1))) = uint8(v34)
		v37 = int32(0) - v3
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 58, 2))) = uint16(v37)
		if v2 != 0 {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 61, 2))) = uint16(v2)
			v59 = int32(3)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 1))) = uint8(v59)
			v61 = int32(15)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v61
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v12 + int32(48)
			v68 = v61
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v27
			v73 = v2
			v74 = v68
			v75 = v12 + int32(28)
			v76 = int32(4)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v12 + int32(48)
			v44 = int32(12)
			v73 = v44
			v74 = v44
			v75 = v12 + int32(20)
			v76 = int32(3)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v73
		v78 = v76
		v80 = v74
	} else {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 2))) = uint16(v2)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 58, 2))) = uint16(v3)
		v49 = int32(4)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 57, 1))) = uint8(v49)
		v51 = int32(14)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v51
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v12 + int32(48)
		if v2 != 0 {
			v68 = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v27
			v73 = v2
			v74 = v68
			v75 = v12 + int32(28)
			v76 = int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = v73
			v78 = v76
			v80 = v74
		} else {
			v78 = int32(3)
			v80 = v51
		}
	}
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v82
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v92 = F_translog_write_record(m, v12+int32(88), int32(12), v87, v15, v2+v80, v78, v12, v12+int32(48), int32(0))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		return int32(0)
	} else {
		m.G0 = v12 + int32(96)
		return v92
	}
}
func F__ma_mark_file_changed(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	v2 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 992, 1))))
	if v5 == v2 {
		if v4&int32(1) != 0 {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1535, 1))))
			if v10 != 0 {
				return v2
			} else {
				v11 = F__ma_mark_file_changed_now(m, l0)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v15 | int32(25)
					return v11
				}
			}
		} else {
			v11 = F__ma_mark_file_changed_now(m, l0)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v15 | int32(25)
				return v11
			}
		}
	} else {
		v20 = int32(25)
		if v4&v20 == v20 {
		} else {
			v25 = l0 + int32(1672)
			v26 = F___pthread_mutex_lock(m, v25)
			mBase = m.M
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v27 | int32(25)
			v31 = F___pthread_mutex_unlock(m, v25)
			mBase = m.M
		}
		return v2
	}
}
func F__ma_mark_file_changed_now(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	var v86 int64
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 1))))
	if v11&int32(1) != 0 {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1535, 1))))
		if v14 != 0 {
			v104 = v2
			m.G0 = v9 + int32(16)
			return v104
		} else {
			v16 = l0 + int32(1672)
			v17 = F___pthread_mutex_lock(m, v16)
			mBase = m.M
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1535, 1))))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
			if v19&int32(1) != 0 {
				if v18&int32(255) != 0 {
					v101 = v2
					v102 = F___pthread_mutex_unlock(m, v16)
					mBase = m.M
					v104 = v101
					m.G0 = v9 + int32(16)
					return v104
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v19 | int32(25)
					v32 = int32(257)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1534, 2))) = uint16(v32)
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v34 + int32(1)
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1529, 1))))
					if v38 == int32(0) {
						v41 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v41)
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v44)
						v47 = int32(base.Ui32(v44) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 13, 1))) = uint8(v47)
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
						v55 = F_my_pwrite(m, v49, v9+int32(13), int32(3), int64(24), int32(4))
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							if v55 != 0 {
								v101 = v41
								v102 = F___pthread_mutex_unlock(m, v16)
								mBase = m.M
								v104 = v101
								m.G0 = v9 + int32(16)
								return v104
							} else {
								v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 992, 1))))
								if v61 == int32(0) {
									v101 = int32(0)
									v102 = F___pthread_mutex_unlock(m, v16)
									mBase = m.M
									v104 = v101
									m.G0 = v9 + int32(16)
									return v104
								} else {
									v64 = int32(1)
									v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 341, 1))))
									if v65&v64 != 0 {
										v101 = int32(0)
										v102 = F___pthread_mutex_unlock(m, v16)
										mBase = m.M
										v104 = v101
										m.G0 = v9 + int32(16)
										return v104
									} else {
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
										v71 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
										v72 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
										v77 = F_my_pwrite(m, v68, int32(27393872), int32(16), v71|v72<<(uint(int64(8))%64), int32(4))
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											if v77&int32(255) != 0 {
												v101 = v64
												v102 = F___pthread_mutex_unlock(m, v16)
												mBase = m.M
												v104 = v101
												m.G0 = v9 + int32(16)
												return v104
											} else {
												v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8)))
												if v81 == int64(2) {
													v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542968, 0, 8)))
													v87 = int32(1)
													v89 = F__ma_update_state_lsns_sub(m, l0, int64(0), v86, v87, v87)
													mBase = m.M
													v90 = m.ExcPending
													if v90 != 0 {
														return int32(0)
													} else {
														if v89 != 0 {
															v101 = v64
														} else {
															v91 = int32(336)
															v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
															v96 = int32(0)
															__sv1, __sv1__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
															base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv1, __sv1__h)
															v101 = int32(0)
														}
														v102 = F___pthread_mutex_unlock(m, v16)
														mBase = m.M
														v104 = v101
														m.G0 = v9 + int32(16)
														return v104
													}
												} else {
													v91 = int32(336)
													v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
													v96 = int32(0)
													__sv2, __sv2__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
													base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv2, __sv2__h)
													v101 = int32(0)
													v102 = F___pthread_mutex_unlock(m, v16)
													mBase = m.M
													v104 = v101
													m.G0 = v9 + int32(16)
													return v104
												}
											}
										}
									}
								}
							}
						}
					} else {
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 992, 1))))
						if v61 == int32(0) {
							v101 = int32(0)
							v102 = F___pthread_mutex_unlock(m, v16)
							mBase = m.M
							v104 = v101
							m.G0 = v9 + int32(16)
							return v104
						} else {
							v64 = int32(1)
							v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 341, 1))))
							if v65&v64 != 0 {
								v101 = int32(0)
								v102 = F___pthread_mutex_unlock(m, v16)
								mBase = m.M
								v104 = v101
								m.G0 = v9 + int32(16)
								return v104
							} else {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
								v71 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
								v72 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
								v77 = F_my_pwrite(m, v68, int32(27393872), int32(16), v71|v72<<(uint(int64(8))%64), int32(4))
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									if v77&int32(255) != 0 {
										v101 = v64
										v102 = F___pthread_mutex_unlock(m, v16)
										mBase = m.M
										v104 = v101
										m.G0 = v9 + int32(16)
										return v104
									} else {
										v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8)))
										if v81 == int64(2) {
											v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542968, 0, 8)))
											v87 = int32(1)
											v89 = F__ma_update_state_lsns_sub(m, l0, int64(0), v86, v87, v87)
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return int32(0)
											} else {
												if v89 != 0 {
													v101 = v64
												} else {
													v91 = int32(336)
													v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
													v96 = int32(0)
													__sv3, __sv3__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
													base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv3, __sv3__h)
													v101 = int32(0)
												}
												v102 = F___pthread_mutex_unlock(m, v16)
												mBase = m.M
												v104 = v101
												m.G0 = v9 + int32(16)
												return v104
											}
										} else {
											v91 = int32(336)
											v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
											v96 = int32(0)
											__sv4, __sv4__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
											base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv4, __sv4__h)
											v101 = int32(0)
											v102 = F___pthread_mutex_unlock(m, v16)
											mBase = m.M
											v104 = v101
											m.G0 = v9 + int32(16)
											return v104
										}
									}
								}
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v19 | int32(25)
				if v18&int32(255) != 0 {
				} else {
					v32 = int32(257)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1534, 2))) = uint16(v32)
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v34 + int32(1)
				}
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1529, 1))))
				if v38 == int32(0) {
					v41 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v41)
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v44)
					v47 = int32(base.Ui32(v44) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 13, 1))) = uint8(v47)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
					v55 = F_my_pwrite(m, v49, v9+int32(13), int32(3), int64(24), int32(4))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						if v55 != 0 {
							v101 = v41
							v102 = F___pthread_mutex_unlock(m, v16)
							mBase = m.M
							v104 = v101
							m.G0 = v9 + int32(16)
							return v104
						} else {
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 992, 1))))
							if v61 == int32(0) {
								v101 = int32(0)
								v102 = F___pthread_mutex_unlock(m, v16)
								mBase = m.M
								v104 = v101
								m.G0 = v9 + int32(16)
								return v104
							} else {
								v64 = int32(1)
								v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 341, 1))))
								if v65&v64 != 0 {
									v101 = int32(0)
									v102 = F___pthread_mutex_unlock(m, v16)
									mBase = m.M
									v104 = v101
									m.G0 = v9 + int32(16)
									return v104
								} else {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
									v71 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
									v72 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
									v77 = F_my_pwrite(m, v68, int32(27393872), int32(16), v71|v72<<(uint(int64(8))%64), int32(4))
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										if v77&int32(255) != 0 {
											v101 = v64
											v102 = F___pthread_mutex_unlock(m, v16)
											mBase = m.M
											v104 = v101
											m.G0 = v9 + int32(16)
											return v104
										} else {
											v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8)))
											if v81 == int64(2) {
												v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542968, 0, 8)))
												v87 = int32(1)
												v89 = F__ma_update_state_lsns_sub(m, l0, int64(0), v86, v87, v87)
												mBase = m.M
												v90 = m.ExcPending
												if v90 != 0 {
													return int32(0)
												} else {
													if v89 != 0 {
														v101 = v64
													} else {
														v91 = int32(336)
														v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
														v96 = int32(0)
														__sv5, __sv5__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
														base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv5, __sv5__h)
														v101 = int32(0)
													}
													v102 = F___pthread_mutex_unlock(m, v16)
													mBase = m.M
													v104 = v101
													m.G0 = v9 + int32(16)
													return v104
												}
											} else {
												v91 = int32(336)
												v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
												v96 = int32(0)
												__sv6, __sv6__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
												base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv6, __sv6__h)
												v101 = int32(0)
												v102 = F___pthread_mutex_unlock(m, v16)
												mBase = m.M
												v104 = v101
												m.G0 = v9 + int32(16)
												return v104
											}
										}
									}
								}
							}
						}
					}
				} else {
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 992, 1))))
					if v61 == int32(0) {
						v101 = int32(0)
						v102 = F___pthread_mutex_unlock(m, v16)
						mBase = m.M
						v104 = v101
						m.G0 = v9 + int32(16)
						return v104
					} else {
						v64 = int32(1)
						v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 341, 1))))
						if v65&v64 != 0 {
							v101 = int32(0)
							v102 = F___pthread_mutex_unlock(m, v16)
							mBase = m.M
							v104 = v101
							m.G0 = v9 + int32(16)
							return v104
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
							v71 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
							v72 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
							v77 = F_my_pwrite(m, v68, int32(27393872), int32(16), v71|v72<<(uint(int64(8))%64), int32(4))
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int32(0)
							} else {
								if v77&int32(255) != 0 {
									v101 = v64
									v102 = F___pthread_mutex_unlock(m, v16)
									mBase = m.M
									v104 = v101
									m.G0 = v9 + int32(16)
									return v104
								} else {
									v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8)))
									if v81 == int64(2) {
										v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542968, 0, 8)))
										v87 = int32(1)
										v89 = F__ma_update_state_lsns_sub(m, l0, int64(0), v86, v87, v87)
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											return int32(0)
										} else {
											if v89 != 0 {
												v101 = v64
											} else {
												v91 = int32(336)
												v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
												v96 = int32(0)
												__sv7, __sv7__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
												base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv7, __sv7__h)
												v101 = int32(0)
											}
											v102 = F___pthread_mutex_unlock(m, v16)
											mBase = m.M
											v104 = v101
											m.G0 = v9 + int32(16)
											return v104
										}
									} else {
										v91 = int32(336)
										v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
										v96 = int32(0)
										__sv8, __sv8__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
										base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv8, __sv8__h)
										v101 = int32(0)
										v102 = F___pthread_mutex_unlock(m, v16)
										mBase = m.M
										v104 = v101
										m.G0 = v9 + int32(16)
										return v104
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v16 = l0 + int32(1672)
		v17 = F___pthread_mutex_lock(m, v16)
		mBase = m.M
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1535, 1))))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
		if v19&int32(1) != 0 {
			if v18&int32(255) != 0 {
				v101 = v2
				v102 = F___pthread_mutex_unlock(m, v16)
				mBase = m.M
				v104 = v101
				m.G0 = v9 + int32(16)
				return v104
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v19 | int32(25)
				v32 = int32(257)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1534, 2))) = uint16(v32)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v34 + int32(1)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1529, 1))))
				if v38 == int32(0) {
					v41 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v41)
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v44)
					v47 = int32(base.Ui32(v44) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 13, 1))) = uint8(v47)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
					v55 = F_my_pwrite(m, v49, v9+int32(13), int32(3), int64(24), int32(4))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						if v55 != 0 {
							v101 = v41
							v102 = F___pthread_mutex_unlock(m, v16)
							mBase = m.M
							v104 = v101
							m.G0 = v9 + int32(16)
							return v104
						} else {
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 992, 1))))
							if v61 == int32(0) {
								v101 = int32(0)
								v102 = F___pthread_mutex_unlock(m, v16)
								mBase = m.M
								v104 = v101
								m.G0 = v9 + int32(16)
								return v104
							} else {
								v64 = int32(1)
								v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 341, 1))))
								if v65&v64 != 0 {
									v101 = int32(0)
									v102 = F___pthread_mutex_unlock(m, v16)
									mBase = m.M
									v104 = v101
									m.G0 = v9 + int32(16)
									return v104
								} else {
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
									v71 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
									v72 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
									v77 = F_my_pwrite(m, v68, int32(27393872), int32(16), v71|v72<<(uint(int64(8))%64), int32(4))
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										if v77&int32(255) != 0 {
											v101 = v64
											v102 = F___pthread_mutex_unlock(m, v16)
											mBase = m.M
											v104 = v101
											m.G0 = v9 + int32(16)
											return v104
										} else {
											v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8)))
											if v81 == int64(2) {
												v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542968, 0, 8)))
												v87 = int32(1)
												v89 = F__ma_update_state_lsns_sub(m, l0, int64(0), v86, v87, v87)
												mBase = m.M
												v90 = m.ExcPending
												if v90 != 0 {
													return int32(0)
												} else {
													if v89 != 0 {
														v101 = v64
													} else {
														v91 = int32(336)
														v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
														v96 = int32(0)
														__sv9, __sv9__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
														base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv9, __sv9__h)
														v101 = int32(0)
													}
													v102 = F___pthread_mutex_unlock(m, v16)
													mBase = m.M
													v104 = v101
													m.G0 = v9 + int32(16)
													return v104
												}
											} else {
												v91 = int32(336)
												v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
												v96 = int32(0)
												__sv10, __sv10__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
												base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv10, __sv10__h)
												v101 = int32(0)
												v102 = F___pthread_mutex_unlock(m, v16)
												mBase = m.M
												v104 = v101
												m.G0 = v9 + int32(16)
												return v104
											}
										}
									}
								}
							}
						}
					}
				} else {
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 992, 1))))
					if v61 == int32(0) {
						v101 = int32(0)
						v102 = F___pthread_mutex_unlock(m, v16)
						mBase = m.M
						v104 = v101
						m.G0 = v9 + int32(16)
						return v104
					} else {
						v64 = int32(1)
						v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 341, 1))))
						if v65&v64 != 0 {
							v101 = int32(0)
							v102 = F___pthread_mutex_unlock(m, v16)
							mBase = m.M
							v104 = v101
							m.G0 = v9 + int32(16)
							return v104
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
							v71 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
							v72 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
							v77 = F_my_pwrite(m, v68, int32(27393872), int32(16), v71|v72<<(uint(int64(8))%64), int32(4))
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int32(0)
							} else {
								if v77&int32(255) != 0 {
									v101 = v64
									v102 = F___pthread_mutex_unlock(m, v16)
									mBase = m.M
									v104 = v101
									m.G0 = v9 + int32(16)
									return v104
								} else {
									v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8)))
									if v81 == int64(2) {
										v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542968, 0, 8)))
										v87 = int32(1)
										v89 = F__ma_update_state_lsns_sub(m, l0, int64(0), v86, v87, v87)
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											return int32(0)
										} else {
											if v89 != 0 {
												v101 = v64
											} else {
												v91 = int32(336)
												v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
												v96 = int32(0)
												__sv11, __sv11__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
												base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv11, __sv11__h)
												v101 = int32(0)
											}
											v102 = F___pthread_mutex_unlock(m, v16)
											mBase = m.M
											v104 = v101
											m.G0 = v9 + int32(16)
											return v104
										}
									} else {
										v91 = int32(336)
										v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
										v96 = int32(0)
										__sv12, __sv12__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
										base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv12, __sv12__h)
										v101 = int32(0)
										v102 = F___pthread_mutex_unlock(m, v16)
										mBase = m.M
										v104 = v101
										m.G0 = v9 + int32(16)
										return v104
									}
								}
							}
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v19 | int32(25)
			if v18&int32(255) != 0 {
			} else {
				v32 = int32(257)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1534, 2))) = uint16(v32)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v34 + int32(1)
			}
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1529, 1))))
			if v38 == int32(0) {
				v41 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v41)
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v44)
				v47 = int32(base.Ui32(v44) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 13, 1))) = uint8(v47)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
				v55 = F_my_pwrite(m, v49, v9+int32(13), int32(3), int64(24), int32(4))
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					if v55 != 0 {
						v101 = v41
						v102 = F___pthread_mutex_unlock(m, v16)
						mBase = m.M
						v104 = v101
						m.G0 = v9 + int32(16)
						return v104
					} else {
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 992, 1))))
						if v61 == int32(0) {
							v101 = int32(0)
							v102 = F___pthread_mutex_unlock(m, v16)
							mBase = m.M
							v104 = v101
							m.G0 = v9 + int32(16)
							return v104
						} else {
							v64 = int32(1)
							v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 341, 1))))
							if v65&v64 != 0 {
								v101 = int32(0)
								v102 = F___pthread_mutex_unlock(m, v16)
								mBase = m.M
								v104 = v101
								m.G0 = v9 + int32(16)
								return v104
							} else {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
								v71 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
								v72 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
								v77 = F_my_pwrite(m, v68, int32(27393872), int32(16), v71|v72<<(uint(int64(8))%64), int32(4))
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									if v77&int32(255) != 0 {
										v101 = v64
										v102 = F___pthread_mutex_unlock(m, v16)
										mBase = m.M
										v104 = v101
										m.G0 = v9 + int32(16)
										return v104
									} else {
										v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8)))
										if v81 == int64(2) {
											v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542968, 0, 8)))
											v87 = int32(1)
											v89 = F__ma_update_state_lsns_sub(m, l0, int64(0), v86, v87, v87)
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return int32(0)
											} else {
												if v89 != 0 {
													v101 = v64
												} else {
													v91 = int32(336)
													v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
													v96 = int32(0)
													__sv13, __sv13__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
													base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv13, __sv13__h)
													v101 = int32(0)
												}
												v102 = F___pthread_mutex_unlock(m, v16)
												mBase = m.M
												v104 = v101
												m.G0 = v9 + int32(16)
												return v104
											}
										} else {
											v91 = int32(336)
											v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
											v96 = int32(0)
											__sv14, __sv14__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
											base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv14, __sv14__h)
											v101 = int32(0)
											v102 = F___pthread_mutex_unlock(m, v16)
											mBase = m.M
											v104 = v101
											m.G0 = v9 + int32(16)
											return v104
										}
									}
								}
							}
						}
					}
				}
			} else {
				v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 992, 1))))
				if v61 == int32(0) {
					v101 = int32(0)
					v102 = F___pthread_mutex_unlock(m, v16)
					mBase = m.M
					v104 = v101
					m.G0 = v9 + int32(16)
					return v104
				} else {
					v64 = int32(1)
					v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 341, 1))))
					if v65&v64 != 0 {
						v101 = int32(0)
						v102 = F___pthread_mutex_unlock(m, v16)
						mBase = m.M
						v104 = v101
						m.G0 = v9 + int32(16)
						return v104
					} else {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
						v71 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
						v72 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
						v77 = F_my_pwrite(m, v68, int32(27393872), int32(16), v71|v72<<(uint(int64(8))%64), int32(4))
						mBase = m.M
						v78 = m.ExcPending
						if v78 != 0 {
							return int32(0)
						} else {
							if v77&int32(255) != 0 {
								v101 = v64
								v102 = F___pthread_mutex_unlock(m, v16)
								mBase = m.M
								v104 = v101
								m.G0 = v9 + int32(16)
								return v104
							} else {
								v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8)))
								if v81 == int64(2) {
									v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542968, 0, 8)))
									v87 = int32(1)
									v89 = F__ma_update_state_lsns_sub(m, l0, int64(0), v86, v87, v87)
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										return int32(0)
									} else {
										if v89 != 0 {
											v101 = v64
										} else {
											v91 = int32(336)
											v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
											v96 = int32(0)
											__sv15, __sv15__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
											base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv15, __sv15__h)
											v101 = int32(0)
										}
										v102 = F___pthread_mutex_unlock(m, v16)
										mBase = m.M
										v104 = v101
										m.G0 = v9 + int32(16)
										return v104
									}
								} else {
									v91 = int32(336)
									v92, v92__h = base.Simd_p_v128_load64_zero(m, l0, v91)
									v96 = int32(0)
									__sv16, __sv16__h = base.Simd_p_v128_or(v92, v92__h, 0x10000000100, 0x10000000100)
									base.Simd_p_v128_store64_lane(m, l0, v91, v96, __sv16, __sv16__h)
									v101 = int32(0)
									v102 = F___pthread_mutex_unlock(m, v16)
									mBase = m.M
									v104 = v101
									m.G0 = v9 + int32(16)
									return v104
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ma_once_end_pack_row(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1200, 4)))
	if v3 != 0 {
		F_my_free(m, v3)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return int32(0)
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
			F_my_free(m, v8)
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		}
	} else {
		return int32(0)
	}
}
func F__ma_prefix_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v41 int32
	_ = v41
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
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v500 int32
	_ = v500
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v635 int32
	_ = v635
	var v648 int32
	_ = v648
	var v652 int32
	_ = v652
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v700 int32
	_ = v700
	var v736 int32
	_ = v736
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v791 int32
	_ = v791
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v833 int32
	_ = v833
	var v847 int32
	_ = v847
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v892 int32
	_ = v892
	var v896 int32
	_ = v896
	var v900 int32
	_ = v900
	var v904 int32
	_ = v904
	var v912 int32
	_ = v912
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v940 int32
	_ = v940
	var v944 int32
	_ = v944
	var v948 int32
	_ = v948
	var v956 int32
	_ = v956
	var v968 int32
	_ = v968
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v993 int32
	_ = v993
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	v7 = int32(0)
	v41 = m.G0
	v43 = v41 - int32(2544)
	m.G0 = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 52, 4)))
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 14, 2))))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1380, 4)))
	v57 = v52 + (v53 + v55)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v57
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 18, 1))) = uint8(v7)
	v61 = v51 + v53
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	if v63 != int32(255) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v73 = v63
	v74 = int32(1)
	goto L3
L2:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2, 1))))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))))
	v73 = v67 | v68<<(uint(int32(8))%32)
	v74 = int32(3)
	goto L3
L3:
	;
	v76 = v49 & int32(128)
	if base.Ui32(v61) <= base.Ui32(v57) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	m.G0 = v1039 + int32(2544)
	return v1038
L5:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(base.B2i32(v993 == v61))
	v1038 = v996
	v1039 = v997
	goto L4
L6:
	;
	if v76 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v81 = int32(2)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v89 = v87 + v88
	v91 = v74 + v73
	v92 = v89 - v91
	if v92 < int32(0) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v80 = int32(1)
	goto L11
L10:
	;
	v80 = int32(-1)
	goto L11
L11:
	;
	v993 = v57
	v996 = v80
	v997 = v43
	goto L5
L12:
	;
	v95 = v89 - v74
	goto L14
L13:
	;
	v95 = v73
	goto L14
L14:
	;
	if l2&int32(264) != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v104 = int32(-1)
	goto L17
L16:
	;
	v104 = int32(1)
	goto L17
L17:
	;
	v107 = v74 + v62
	v119 = v7
	v121 = int32(0)
	v122 = int32(-1)
	v123 = v57
	v125 = v7
	v126 = v7
	v129 = v7
	v133 = v7
	v142 = v7
	goto L20
L18:
	;
	if v940 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L19:
	;
	if v76 != 0 {
		goto L141
	} else {
		goto L142
	}
L20:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	v153 = base.I32_extend8_s(v152)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 72, 4)))
	v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 2))))
	if base.Ui32(int32(127)) <= base.Ui32(v155) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v892 = v847
	v896 = v851
	v900 = v376
	v904 = v190
	v912 = v880
	goto L19
L22:
	;
	if int32(0) <= v153 {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1, 1))))
	v170 = v123 + int32(2)
	v171 = v160 | v152<<(uint(int32(8))%32)&int32(32512)
	goto L22
L24:
	;
	goto L25
L25:
	;
	v170 = v123 + int32(1)
	v171 = v153 & int32(127)
	goto L22
L26:
	;
	v193 = v192 + v191
	v195 = base.B2i32(base.Ui32(int32(254)) < base.Ui32(v193))
	if base.Ui32(int32(255)) <= base.Ui32(v193) {
		goto L36
	} else {
		goto L37
	}
L27:
	;
	v190 = v170
	v191 = v171
	v192 = int32(0)
	goto L26
L28:
	;
	goto L29
L29:
	;
	if v171 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v190 = v170
	v191 = int32(0)
	v192 = v125
	goto L26
L31:
	;
	goto L32
L32:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))))
	if v178 != int32(255) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v190 = v170 + int32(1)
	v191 = v178
	v192 = v171
	goto L26
L34:
	;
	goto L35
L35:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 2, 1))))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 1, 1))))
	v190 = v170 + int32(3)
	v191 = v183 | v184<<(uint(int32(8))%32)
	v192 = v171
	goto L26
L36:
	;
	v198 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 1))) = uint8(v198)
	v201 = int32(base.Ui32(v193) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 17, 1))) = uint8(v201)
	goto L38
L37:
	;
	goto L38
L38:
	;
	if base.Ui32(int32(254)) < base.Ui32(v193) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v205 = int32(3)
	goto L41
L40:
	;
	v205 = int32(1)
	goto L41
L41:
	;
	if base.Ui32(int32(254)) < base.Ui32(v193) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v208 = v43 + int32(16)
	goto L44
L43:
	;
	v208 = v43 + int32(16) | v81
	goto L44
L44:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 18, 1))) = uint8(v193)
	if base.Ui32(v192) <= base.Ui32(v121) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v218 = v190 + v191
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 44, 1))))
	if v219 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	v211 = v192 - v121
	if v211 == int32(0) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	base.MemoryCopy(m, v205+v208+v121, v119, v211)
	goto L45
L48:
	;
	v346 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 40, 2))))
	v347 = v306 + v346
	if v50&v81 == int32(0) {
		v366 = v347
		v367 = l2
		goto L67
	} else {
		goto L68
	}
L49:
	;
	v306 = v218
	v312 = v154
	goto L48
L50:
	;
	goto L51
L51:
	;
	v222 = v218
	v228 = v154
	goto L52
L52:
	;
	v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(38))), 0, 2))))
	if v264&int32(16) == int32(0) {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	v306 = v300
	v312 = v302
	goto L48
L54:
	;
	v302 = v228 + int32(24)
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(68))), 0, 1))))
	if v305 != 0 {
		v222 = v300
		v228 = v302
		goto L52
	} else {
		goto L66
	}
L55:
	;
	if v264&int32(41) != 0 {
		goto L60
	} else {
		goto L61
	}
L56:
	;
	v274 = v222
	goto L55
L57:
	;
	goto L58
L58:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))))
	v271 = v222 + int32(1)
	if v269 == int32(0) {
		v300 = v271
		goto L54
	} else {
		goto L59
	}
L59:
	;
	v274 = v271
	goto L55
L60:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
	if v278 != int32(255) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	v294 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(40))), 0, 2))))
	v300 = v274 + v294
	goto L54
L63:
	;
	v288 = v278
	v289 = int32(1)
	goto L65
L64:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 2, 1))))
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 1, 1))))
	v288 = v282 | v283<<(uint(int32(8))%32)
	v289 = int32(3)
	goto L65
L65:
	;
	v300 = v274 + v289 + v288
	goto L54
L66:
	;
	goto L53
L67:
	;
	v368 = v366 + v52
	if base.Ui32(v61) < base.Ui32(v368) {
		goto L73
	} else {
		goto L74
	}
L68:
	;
	v350 = int32(1)
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347-v350)), 0, 1))))
	if v352&v350 == int32(0) {
		v366 = v347
		v367 = l2
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 1))))
	if base.Ui32(v358) < base.Ui32(int32(243)) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v363 = int32(1)
	goto L72
L71:
	;
	v363 = v358 - int32(248)
	goto L72
L72:
	;
	v366 = v347 + v363
	v367 = l2 | int32(1048576)
	goto L67
L73:
	;
	F__ma_set_fatal_error_with_share(m, v54, int32(126))
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	goto L75
L75:
	;
	v376 = v366 - v190
	if base.Ui32(v192) <= base.Ui32(v129) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	return int32(0)
L77:
	;
	v1038 = int32(2147483647)
	v1039 = v43
	goto L4
L78:
	;
	v378 = v95 - v192
	if base.Ui32(v378) <= base.Ui32(v95) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	v847 = v122
	v851 = v126
	v854 = v129
	goto L80
L80:
	;
	v877 = v192 + v205
	if v877 != 0 {
		goto L137
	} else {
		goto L138
	}
L81:
	;
	v381 = v378
	goto L83
L82:
	;
	v381 = int32(0)
	goto L83
L83:
	;
	if base.Ui32(v95) < base.Ui32(v193) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v383 = v381
	goto L86
L85:
	;
	v383 = v191
	goto L86
L86:
	;
	v384 = v383 + v192
	v385 = v192 + v107
	if v48 != 0 {
		goto L91
	} else {
		goto L92
	}
L87:
	;
	if v76 != 0 {
		goto L133
	} else {
		goto L134
	}
L88:
	;
	if base.Ui32(v193) < base.Ui32(v95) {
		goto L106
	} else {
		goto L107
	}
L89:
	;
	v443 = v383
	v444 = v385
	v449 = v190
	goto L100
L90:
	;
	v388 = v383
	v389 = v385
	v394 = v190
	goto L96
L91:
	;
	if v383 != 0 {
		goto L90
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	if v383 != 0 {
		goto L89
	} else {
		goto L95
	}
L94:
	;
	v493 = v385
	v500 = v190
	goto L88
L95:
	;
	v493 = v385
	v500 = v190
	goto L88
L96:
	;
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))))
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v428)), 0, 1))))
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))))
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v431)), 0, 1))))
	v434 = v430 - v433
	if v434 != 0 {
		v791 = v388
		v801 = v434
		v803 = v384
		v805 = v126
		goto L87
	} else {
		goto L98
	}
L97:
	;
	v493 = v384 + v107
	v500 = v383 + v190
	goto L88
L98:
	;
	v435 = int32(1)
	v440 = v388 - v435
	if v440 != 0 {
		v388 = v440
		v389 = v389 + v435
		v394 = v394 + v435
		goto L96
	} else {
		goto L99
	}
L99:
	;
	goto L97
L100:
	;
	v483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))))
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))))
	v485 = v483 - v484
	if v485 != 0 {
		v791 = v443
		v801 = v485
		v803 = v384
		v805 = v126
		goto L87
	} else {
		goto L102
	}
L101:
	;
	v493 = v384 + v107
	v500 = v383 + v190
	goto L88
L102:
	;
	v486 = int32(1)
	v491 = v443 - v486
	if v491 != 0 {
		v443 = v491
		v444 = v444 + v486
		v449 = v449 + v486
		goto L100
	} else {
		goto L103
	}
L103:
	;
	goto L101
L104:
	;
	v786 = int32(0)
	if l2&int32(258) != 0 {
		goto L129
	} else {
		goto L130
	}
L105:
	;
	if v92 <= int32(0) {
		goto L104
	} else {
		goto L126
	}
L106:
	;
	v533 = int32(-1)
	v534 = int32(0)
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 20, 1))))
	if base.Ui32(int32(17)) < base.Ui32(v535) {
		v791 = v534
		v801 = v533
		v803 = v384
		v805 = v126
		goto L87
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	if base.Ui32(v193) <= base.Ui32(v95) {
		v700 = v493
		goto L105
	} else {
		goto L118
	}
L109:
	;
	if int32(1)<<(uint(v535)%32)&int32(163842) == int32(0) {
		v791 = v534
		v801 = v533
		v803 = v384
		v805 = v126
		goto L87
	} else {
		goto L110
	}
L110:
	;
	v545 = v493 + (v95 - v193)
	if v193 == v95 {
		v594 = v493
		goto L111
	} else {
		goto L112
	}
L111:
	;
	if v594 == v545 {
		v700 = v545
		goto L105
	} else {
		goto L117
	}
L112:
	;
	v548 = v493
	goto L113
L113:
	;
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 1))))
	if v587 != int32(32) {
		v594 = v548
		goto L111
	} else {
		goto L115
	}
L114:
	;
	v594 = v591
	goto L111
L115:
	;
	v591 = v548 + int32(1)
	if base.Ui32(v591) < base.Ui32(v545) {
		v548 = v591
		goto L113
	} else {
		goto L116
	}
L116:
	;
	goto L114
L117:
	;
	v635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 1))))
	v791 = v534
	v801 = int32(32) - v635
	v803 = v384
	v805 = v126
	goto L87
L118:
	;
	if int32(base.Ui32(l2)>>(uint(int32(7))%32))&base.B2i32(v89 == v91) != 0 {
		goto L104
	} else {
		goto L119
	}
L119:
	;
	v648 = v500
	v652 = v384
	goto L120
L120:
	;
	v680 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 0, 1))))
	if v680 == int32(32) {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 1))))
	v791 = int32(0)
	v801 = v690 - int32(32)
	v803 = v689
	v805 = v126
	goto L87
L122:
	;
	v683 = int32(1)
	v684 = v652 + v683
	v686 = v648 + v683
	if base.Ui32(v686) < base.Ui32(v500+(v193-v95)) {
		v648 = v686
		v652 = v684
		goto L120
	} else {
		goto L125
	}
L123:
	;
	v688 = v648
	v689 = v652
	goto L124
L124:
	;
	goto L121
L125:
	;
	v688 = v686
	v689 = v684
	goto L124
L126:
	;
	v736 = int32(0)
	v742 = F_ha_key_cmp(m, v154+int32(24), v500, v700, v92, v367, v43+int32(8))
	mBase = m.M
	v743 = m.ExcPending
	if v743 != 0 {
		goto L76
	} else {
		goto L127
	}
L127:
	;
	if int32(0) <= v742 {
		v940 = v742
		v944 = v133
		v948 = v119
		v956 = v142
		goto L18
	} else {
		goto L128
	}
L128:
	;
	v791 = v736
	v801 = v736
	v803 = v384
	v805 = v742
	goto L87
L129:
	;
	v788 = v104
	goto L131
L130:
	;
	v788 = v126
	goto L131
L131:
	;
	if int32(0) <= v788 {
		v940 = v788
		v944 = v133
		v948 = v119
		v956 = v142
		goto L18
	} else {
		goto L132
	}
L132:
	;
	v791 = v786
	v801 = v786
	v803 = v384
	v805 = v788
	goto L87
L133:
	;
	v833 = int32(0) - v801
	goto L135
L134:
	;
	v833 = v801
	goto L135
L135:
	;
	if int32(0) < v833 {
		v892 = v801
		v896 = v805
		v900 = v133
		v904 = v119
		v912 = v142
		goto L19
	} else {
		goto L136
	}
L136:
	;
	v847 = v801
	v851 = v805
	v854 = v803 - v791
	goto L80
L137:
	;
	base.MemoryCopy(m, l4, v208, v877)
	goto L139
L138:
	;
	goto L139
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v368
	v880 = v877 + l4
	if base.Ui32(v368) < base.Ui32(v61) {
		v119 = v190
		v121 = v192
		v122 = v847
		v123 = v368
		v125 = v193
		v126 = v851
		v129 = v854
		v133 = v376
		v142 = v880
		goto L20
	} else {
		goto L140
	}
L140:
	;
	goto L21
L141:
	;
	v924 = int32(0) - v892
	goto L143
L142:
	;
	v924 = v892
	goto L143
L143:
	;
	if v892 != 0 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v925 = v924
	goto L146
L145:
	;
	v925 = v896
	goto L146
L146:
	;
	v940 = v925
	v944 = v900
	v948 = v904
	v956 = v912
	goto L18
L147:
	;
	v968 = v192 + v205
	if v968 != 0 {
		goto L150
	} else {
		goto L151
	}
L148:
	;
	v973 = v940
	v974 = v944
	v975 = v948
	v976 = v956
	goto L149
L149:
	;
	if v974 == int32(0) {
		v993 = v368
		v996 = v973
		v997 = v43
		goto L5
	} else {
		goto L153
	}
L150:
	;
	base.MemoryCopy(m, l4, v208, v968)
	goto L152
L151:
	;
	goto L152
L152:
	;
	v973 = int32(0)
	v974 = v376
	v975 = v190
	v976 = v968 + l4
	goto L149
L153:
	;
	if v974 == int32(0) {
		v993 = v368
		v996 = v973
		v997 = v43
		goto L5
	} else {
		goto L154
	}
L154:
	;
	base.MemoryCopy(m, v976, v975, v974)
	v993 = v368
	v996 = v973
	v997 = v43
	goto L5
}
func F__ma_put_key_in_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var __phi36 int32
	_ = __phi36
	var v37 int32
	_ = v37
	var __phi37 int32
	_ = __phi37
	var v38 int32
	_ = v38
	var __phi38 int32
	_ = __phi38
	var v40 int32
	_ = v40
	var __phi40 int32
	_ = __phi40
	var v44 int32
	_ = v44
	var __phi44 int32
	_ = __phi44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v298, v298__h uint64
	_, _ = v298, v298__h
	var v300, v300__h uint64
	_, _ = v300, v300__h
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v453 int32
	_ = v453
	var v460 int32
	_ = v460
	var v468 int32
	_ = v468
	var v494 int32
	_ = v494
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1120, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+l1*int32(116))), 72, 4)))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 1))))
	if v23 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v494
L2:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v26 = v24 + v25
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 4)))
	__phi36 = v22
	__phi37 = v24
	__phi38 = v23
	__phi40 = v22 + int32(20)
	__phi44 = v31
	v36 = __phi36
	v37 = __phi37
	v38 = __phi38
	v40 = __phi40
	v44 = __phi44
	goto L5
L3:
	;
	goto L4
L4:
	;
	v494 = int32(0)
	goto L1
L5:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 21, 1))))
	if v48 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L4
L7:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 44, 1))))
	if v468 != 0 {
		__phi36 = v36 + int32(24)
		__phi37 = v453
		__phi38 = v468
		__phi40 = v36 + int32(44)
		__phi44 = v460
		v36 = __phi36
		v37 = __phi37
		v38 = __phi38
		v40 = __phi40
		v44 = __phi44
		goto L5
	} else {
		goto L113
	}
L8:
	;
	v73 = v71 & int32(255)
	if v73 == int32(19) {
		goto L15
	} else {
		goto L16
	}
L9:
	;
	v69 = v37
	v71 = v38
	goto L8
L10:
	;
	goto L11
L11:
	;
	v52 = v37 + int32(1)
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v53 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	v57 = l3 + v56
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v59 = v58 | v48
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))) = uint8(v59)
	v453 = v52
	v460 = v44
	goto L7
L13:
	;
	goto L14
L14:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	v62 = l3 + v61
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	v66 = v63 & (v48 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v66)
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	v69 = v52
	v71 = v68
	goto L8
L15:
	;
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 2))))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 23, 1))))
	if v77 != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 14, 2))))
	if v134&int32(1) != 0 {
		goto L29
	} else {
		goto L30
	}
L18:
	;
	if v125 != 0 {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 2))))
	v79 = l3 + v78
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	v81 = int32(-1)
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 22, 1))))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	v92 = v80&((v81<<(uint(v77)%32)^v81)<<(uint(v85)%32)^v81) | v90<<(uint(v85)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))) = uint8(v92)
	v94 = v77 + v85
	if base.Ui32(int32(9)) <= base.Ui32(v94) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 22, 1))))
	if base.Ui32(v112) < base.Ui32(int32(9)) {
		v124 = v69
		v125 = v76
		goto L18
	} else {
		goto L25
	}
L22:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1, 1))))
	v99 = int32(8)
	v106 = v97&(int32(-1)<<(uint(v94-v99)%32)) | int32(base.Ui32(v90)>>(uint(v99-v85)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1, 1))) = uint8(v106)
	goto L24
L23:
	;
	goto L24
L24:
	;
	v108 = int32(1)
	v124 = v69 + v108
	v125 = v76 - v108
	goto L18
L25:
	;
	v115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 2))))
	v116 = l3 + v115
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1, 1))))
	v122 = v117 & (int32(-1) << (uint(v112-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 1, 1))) = uint8(v122)
	v124 = v69
	v125 = v76
	goto L18
L26:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	base.MemoryCopy(m, l3+v130, v124, v125)
	goto L28
L27:
	;
	goto L28
L28:
	;
	v453 = v124 + v125
	v460 = v44
	goto L7
L29:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v137 != int32(255) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	if v134&int32(8) != 0 {
		goto L49
	} else {
		goto L50
	}
L32:
	;
	v147 = v137
	v148 = int32(1)
	goto L34
L33:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 2, 1))))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 1, 1))))
	v147 = v141 | v142<<(uint(int32(8))%32)
	v148 = int32(3)
	goto L34
L34:
	;
	v149 = int32(1)
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 2))))
	if base.Ui32(v150) < base.Ui32(v147) {
		v494 = v149
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v152 = v69 + v148
	v153 = v152 + v147
	if base.Ui32(v26) < base.Ui32(v153) {
		v494 = v149
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v156 = l3 + v155
	if v73 != int32(7) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	if v147 != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L39
L39:
	;
	v171 = v150 - v147
	if v171 != 0 {
		goto L45
	} else {
		goto L46
	}
L40:
	;
	base.MemoryCopy(m, v156, v152, v147)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 2))))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 104, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 52, 4)))
	m.T0[v166].(func(*base.Module, int32, int32, int32, int32))(m, v160, v156+v147, v162-v147, int32(32))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	return int32(0)
L44:
	;
	v453 = v153
	v460 = v44
	goto L7
L45:
	;
	base.MemoryFill(m, v156, int32(32), v171)
	goto L47
L46:
	;
	goto L47
L47:
	;
	if v147 == int32(0) {
		v453 = v153
		v460 = v44
		goto L7
	} else {
		goto L48
	}
L48:
	;
	v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 2))))
	base.MemoryCopy(m, v156+v176-v147, v152, v147)
	v453 = v153
	v460 = v44
	goto L7
L49:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v182 != int32(255) {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L51
L51:
	;
	if v134&int32(32) != 0 {
		goto L62
	} else {
		goto L63
	}
L52:
	;
	v192 = v182
	v193 = int32(1)
	goto L54
L53:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 2, 1))))
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 1, 1))))
	v192 = v186 | v187<<(uint(int32(8))%32)
	v193 = int32(3)
	goto L54
L54:
	;
	v194 = int32(1)
	v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 2))))
	if base.Ui32(v195) < base.Ui32(v192) {
		v494 = v194
		goto L1
	} else {
		goto L55
	}
L55:
	;
	v197 = v69 + v193
	v198 = v197 + v192
	if base.Ui32(v26) < base.Ui32(v198) {
		v494 = v194
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 22, 1))))
	if v200 == int32(1) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v192 == int32(0) {
		v453 = v198
		v460 = v44
		goto L7
	} else {
		goto L61
	}
L58:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v203)), 0, 1))) = uint8(v192)
	goto L57
L59:
	;
	goto L60
L60:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v206)), 0, 2))) = uint16(v192)
	goto L57
L61:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 22, 1))))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	base.MemoryCopy(m, v211+(l3+v212), v197, v192)
	v453 = v198
	v460 = v44
	goto L7
L62:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v218 != int32(255) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	v261 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 2))))
	v262 = v69 + v261
	if v134&int32(64) != 0 {
		goto L80
	} else {
		goto L81
	}
L65:
	;
	v228 = v218
	v229 = int32(1)
	goto L67
L66:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 2, 1))))
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 1, 1))))
	v228 = v222 | v223<<(uint(int32(8))%32)
	v229 = int32(3)
	goto L67
L67:
	;
	v230 = int32(1)
	v231 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 2))))
	if base.Ui32(v231) < base.Ui32(v228) {
		v494 = v230
		goto L1
	} else {
		goto L68
	}
L68:
	;
	v233 = v69 + v229
	v234 = v233 + v228
	if base.Ui32(v26) < base.Ui32(v234) {
		v494 = v230
		goto L1
	} else {
		goto L69
	}
L69:
	;
	if l2 == int32(0) {
		v453 = v234
		v460 = v44
		goto L7
	} else {
		goto L70
	}
L70:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 22, 1))))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+(l3+v239))), 0, 4))) = v44
	if v228 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	base.MemoryCopy(m, v44, v233, v228)
	goto L73
L72:
	;
	goto L73
L73:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v244 & int32(-4097)
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v249 = l3 + v248
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 22, 1))))
	switch v250 - int32(1) {
	case 0:
		goto L79
	case 1:
		goto L78
	case 2:
		goto L77
	case 3:
		goto L76
	default:
		goto L75
	}
L74:
	;
	v453 = v234
	v460 = v228 + v44
	goto L7
L75:
	;
	goto L74
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4))) = v228
	goto L75
L77:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 2))) = uint16(v228)
	v257 = int32(base.Ui32(v228) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 2, 1))) = uint8(v257)
	goto L74
L78:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 2))) = uint16(v228)
	goto L74
L79:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v228)
	goto L74
L80:
	;
	if base.Ui32(v26) < base.Ui32(v262) {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L82
L82:
	;
	if base.Ui32(v26) < base.Ui32(v262) {
		goto L107
	} else {
		goto L108
	}
L83:
	;
	return int32(1)
L84:
	;
	goto L85
L85:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v269 = l3 + v268
	v270 = v269 + v261
	if base.Ui32(v261) < base.Ui32(int32(16)) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v326 = v262 - v315
	v330 = v326 & int32(7)
	if v330 != 0 {
		goto L97
	} else {
		goto L98
	}
L87:
	;
	v315 = v69
	v316 = v270
	goto L86
L88:
	;
	goto L89
L89:
	;
	if base.Ui32(v262) <= base.Ui32(v269) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v278 = v261 & int32(65520)
	v280 = v69 + v278
	v285 = v69
	v288 = l3 - int32(16) + (v268 + v261)
	v291 = v278
	goto L93
L91:
	;
	if base.Ui32(v270) <= base.Ui32(v69) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v315 = v69
	v316 = v270
	goto L86
L93:
	;
	v297 = int32(0)
	base.Simd_p_fx196(m, v285, v288, 0x0, 0x0)
	v303 = int32(16)
	v308 = v291 - v303
	if v308 != 0 {
		v285 = v285 + v303
		v288 = v288 - v303
		v291 = v308
		goto L93
	} else {
		goto L95
	}
L94:
	;
	if v261 == v278 {
		v453 = v280
		v460 = v44
		goto L7
	} else {
		goto L96
	}
L95:
	;
	goto L94
L96:
	;
	v315 = v280
	v316 = v270 - v278
	goto L86
L97:
	;
	v335 = v330
	v336 = v315
	v337 = v316
	goto L100
L98:
	;
	v360 = v315
	v361 = v316
	goto L99
L99:
	;
	if base.Ui32(v326-int32(1)) < base.Ui32(int32(7)) {
		v453 = v360
		v460 = v44
		goto L7
	} else {
		goto L103
	}
L100:
	;
	v347 = int32(1)
	v348 = v337 - v347
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))) = uint8(v349)
	v352 = v336 + v347
	v354 = v335 - v347
	if v354 != 0 {
		v335 = v354
		v336 = v352
		v337 = v348
		goto L100
	} else {
		goto L102
	}
L101:
	;
	v360 = v352
	v361 = v348
	goto L99
L102:
	;
	goto L101
L103:
	;
	v379 = v361 - int32(8)
	v380 = v360
	goto L104
L104:
	;
	v391 = int32(7)
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v391)), 0, 1))) = uint8(v393)
	v395 = int32(6)
	v397 = int32(1)
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v397)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v395)), 0, 1))) = uint8(v399)
	v401 = int32(5)
	v403 = int32(2)
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v403)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v401)), 0, 1))) = uint8(v405)
	v407 = int32(4)
	v409 = int32(3)
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v409)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v407)), 0, 1))) = uint8(v411)
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v407)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v409)), 0, 1))) = uint8(v417)
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v401)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v403)), 0, 1))) = uint8(v423)
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v395)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v397)), 0, 1))) = uint8(v429)
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v391)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))) = uint8(v433)
	v435 = int32(8)
	v438 = v380 + v435
	if v438 != v262 {
		v379 = v379 - v435
		v380 = v438
		goto L104
	} else {
		goto L106
	}
L105:
	;
	v453 = v438
	v460 = v44
	goto L7
L106:
	;
	goto L105
L107:
	;
	return int32(1)
L108:
	;
	goto L109
L109:
	;
	if v261 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	base.MemoryCopy(m, l3+v443, v69, v261)
	goto L112
L111:
	;
	goto L112
L112:
	;
	v446 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 2))))
	v453 = v69 + v446
	v460 = v44
	goto L7
L113:
	;
	goto L6
}
func F__ma_read_pack_record(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	v11 = m.G0
	v13 = v11 - int32(80)
	m.G0 = v13
	if l2 == int64(-1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(80)
	return v154
L2:
	;
	v17 = m.G1
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(368))), 0, 4)))
	goto L5
L3:
	;
	goto L4
L4:
	;
	v23 = l0 + int32(456)
	v27 = l0 + int32(616)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v31 = F__ma_pack_get_block_info(m, l0, v23, v13+int32(8), v27, l0+int32(760), v30, l2)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v154 = v21
	goto L1
L6:
	;
	return int32(0)
L7:
	;
	if v31 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	v43 = F_my_read(m, v30, v37+v38, v40-v38, int32(4))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v146 = m.G1
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(368))), 0, 4)))
	goto L33
L11:
	;
	if v43 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v47 | int32(2)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	v54 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v52)), 0, 1))) = uint8(v54)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 912, 4)))
	if v59 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	F__ma_set_fatal_error(m, l0, int32(127))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L6
	} else {
		goto L32
	}
L15:
	;
	if v59 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v66 = l1
	v67 = v56
	v68 = v57
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 4))) = v67
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 8))) = int64(0)
	v75 = v67 + v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 468, 4))) = v75
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 860, 4)))
	if v77 != 0 {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	base.MemoryCopy(m, l1, v56, v59)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 912, 4)))
	v66 = l1 + v62
	v67 = v56 + v62
	v68 = v57 - v62
	goto L17
L21:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v134 & int32(-3)
	v138 = int32(127)
	F__ma_set_fatal_error(m, l0, v138)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L6
	} else {
		goto L31
	}
L22:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1132, 4)))
	v83 = v66
	v85 = v78
	goto L25
L23:
	;
	v113 = v67
	v118 = int32(0)
	v120 = v75
	goto L24
L24:
	;
	if v120 != v113-v118 {
		goto L21
	} else {
		goto L30
	}
L25:
	;
	v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(8))), 0, 2))))
	v95 = v83 + v94
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(20))), 0, 4)))
	m.T0[v98].(func(*base.Module, int32, int32, int32, int32))(m, v85, v23, v83, v95)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L6
	} else {
		goto L27
	}
L26:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
	if v104 != 0 {
		goto L21
	} else {
		goto L29
	}
L27:
	;
	v102 = v85 + int32(40)
	if base.Ui32(v102) < base.Ui32(v78+v77*int32(40)) {
		v83 = v95
		v85 = v102
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 460, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 468, 4)))
	v113 = v108
	v118 = int32(base.Ui32(v105) >> (uint(int32(3)) % 32))
	v120 = v109
	goto L24
L30:
	;
	v154 = int32(0)
	goto L1
L31:
	;
	v154 = v138
	goto L1
L32:
	;
	goto L10
L33:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v154 = v150
	goto L1
}
func F__ma_row_visible_transactional_table(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int64
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
	v4 = F_trnman_can_read_from(m, v2, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return base.I32_extend8_s(v4)
	}
}
func F__ma_search_next(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v108 int64
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v163 int64
	_ = v163
	var v164 int64
	_ = v164
	var v173 int64
	_ = v173
	var v181 int64
	_ = v181
	var v187 int64
	_ = v187
	var v195 int64
	_ = v195
	var v196 int64
	_ = v196
	var v206 int64
	_ = v206
	var v217 int64
	_ = v217
	var v231 int64
	_ = v231
	var v232 int64
	_ = v232
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v252 int64
	_ = v252
	var v253 int64
	_ = v253
	var v254 int64
	_ = v254
	var v258 int64
	_ = v258
	var v262 int64
	_ = v262
	var v268 int64
	_ = v268
	var v269 int64
	_ = v269
	var v270 int64
	_ = v270
	var v274 int64
	_ = v274
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int64
	_ = v293
	var v296 int64
	_ = v296
	var v297 int32
	_ = v297
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int64
	_ = v323
	var v325 int32
	_ = v325
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int64
	_ = v353
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v391 int64
	_ = v391
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v466 int32
	_ = v466
	var v474 int32
	_ = v474
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v505 int32
	_ = v505
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v531 int64
	_ = v531
	var v532 int64
	_ = v532
	var v541 int64
	_ = v541
	var v549 int64
	_ = v549
	var v555 int64
	_ = v555
	var v563 int64
	_ = v563
	var v564 int64
	_ = v564
	var v574 int64
	_ = v574
	var v585 int64
	_ = v585
	var v599 int64
	_ = v599
	var v600 int64
	_ = v600
	var v605 int32
	_ = v605
	var v611 int32
	_ = v611
	var v620 int64
	_ = v620
	var v621 int64
	_ = v621
	var v622 int64
	_ = v622
	var v626 int64
	_ = v626
	var v630 int64
	_ = v630
	var v636 int64
	_ = v636
	var v637 int64
	_ = v637
	var v638 int64
	_ = v638
	var v642 int64
	_ = v642
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v661 int64
	_ = v661
	var v664 int64
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v694 int64
	_ = v694
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v711 int32
	_ = v711
	var v715 int64
	_ = v715
	var v717 int32
	_ = v717
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v726 int64
	_ = v726
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v735 int64
	_ = v735
	var v738 int64
	_ = v738
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v743 int64
	_ = v743
	var v744 int32
	_ = v744
	var v755 int32
	_ = v755
	var v756 int64
	_ = v756
	var v757 int32
	_ = v757
	var v763 int64
	_ = v763
	var v766 int64
	_ = v766
	var v767 int64
	_ = v767
	var v769 int64
	_ = v769
	var v770 int64
	_ = v770
	var v778 int64
	_ = v778
	var v782 int64
	_ = v782
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v789 int64
	_ = v789
	var v794 int64
	_ = v794
	var v800 int64
	_ = v800
	var v808 int32
	_ = v808
	v12 = m.G0
	v14 = v12 - int32(2608)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v18 = l2 & int32(8)
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L1:
	;
	m.G0 = v14 + int32(2608)
	return v808
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4))) = v14 + int32(80)
	if v18 != 0 {
		goto L39
	} else {
		goto L40
	}
L3:
	;
	v116 = int32(8)
	v117 = v14 + v116
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = l0
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1380, 4)))
	v127 = v119 + v126
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127-int32(2))), 0, 1))))
	v133 = int32(1)
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127-v133)), 0, 1))))
	v136 = v130<<(uint(v116)%32) | v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 28, 4))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 24, 4))) = v136
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 1380, 4)))
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v139-int32(3))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 36, 4))) = v143
	if v143&v133 != 0 {
		goto L35
	} else {
		goto L36
	}
L4:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1117, 1))))
	if v103 == int32(0) {
		goto L3
	} else {
		goto L29
	}
L5:
	;
	v30 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 1))) = uint8(v30)
	v38 = F__ma_search_no_save(m, l0, l1, l2|int32(32), l3, v14+int32(80), v14+int32(8))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L14
	} else {
		goto L15
	}
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
	if base.Ui32(v20) <= base.Ui32(v19) {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 1))))
	if v22 != 0 {
		goto L5
	} else {
		goto L10
	}
L9:
	;
	goto L8
L10:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4)))
	if v23 == v24 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
	if v26 != 0 {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1117, 1))))
	if v27 == int32(0) {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	goto L5
L14:
	;
	return int32(0)
L15:
	;
	if v38 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1464, 4)))
	if v45 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if v69 != 0 {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	base.MemoryCopy(m, v46, v47, v45)
	goto L21
L20:
	;
	goto L21
L21:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4))) = v49 + v50
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4))) = v49 + v53
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 64, 4)))
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 8))) = v58
	v60 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 2))) = uint16(v60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v57
	goto L18
L22:
	;
	v808 = v38
	goto L1
L23:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v75 = v69 << (uint(int32(4)) % 32)
	goto L26
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
	goto L22
L26:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1196, 4)))
	v80 = v75 + v70
	v81 = int32(16)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80-v81)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80-int32(12))), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 80, 8)))
	v92 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80-int32(4))), 0, 1))))
	F_pagecache_unlock_by_link(m, v79, v83, v86, int32(3), v89, int64(0), v92)
	mBase = m.M
	v95 = v75 - v81
	if v95 != 0 {
		v75 = v95
		goto L26
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	goto L27
L29:
	;
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 8)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v111 = F__ma_fetch_keypage(m, v14+int32(8), l0, v16, v108, int32(0), v110)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L14
	} else {
		goto L30
	}
L30:
	;
	if v111 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v808 = int32(-1)
	goto L1
L32:
	;
	goto L33
L33:
	;
	v114 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1117, 1))) = uint8(v114)
	goto L2
L34:
	;
	goto L2
L35:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 888, 4)))
	v149 = v148
	goto L37
L36:
	;
	v149 = int32(0)
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 32, 4))) = v149
	goto L34
L38:
	;
	v694 = F__ma_row_pos_from_key(m, l0+int32(352))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v694
	v696 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 370, 1))))
	if v696&int32(24) != 0 {
		goto L119
	} else {
		goto L120
	}
L39:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	if v155 != 0 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 1380, 4)))
	v442 = v437 + (v438 + v440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2604, 4))) = v442
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 42, 1))))
	if v445&int32(40) != 0 {
		goto L83
	} else {
		goto L84
	}
L42:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
	v158 = v156 - v155
	switch v155 - int32(1) {
	case 0:
		goto L47
	case 1:
		goto L48
	case 2:
		goto L49
	case 3:
		goto L50
	case 4:
		goto L51
	case 5:
		goto L52
	case 6:
		goto L53
	default:
		v293 = int64(-1)
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 42, 1))))
	if v409&int32(34) == int32(0) {
		goto L76
	} else {
		goto L77
	}
L45:
	;
	v297 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 1))) = uint8(v297)
	v305 = F__ma_search_no_save(m, l0, l1, l2|int32(32), v296, v14+int32(2604), v14+int32(2600))
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L14
	} else {
		goto L54
	}
L46:
	;
	v296 = v293
	goto L45
L47:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	v293 = base.I64_extend_i32_u(v289 * v290)
	goto L46
L48:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1, 1))))
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	v296 = base.I64_extend_i32_u(v280 * (v281 | v282<<(uint(int32(8))%32)))
	goto L45
L49:
	;
	v268 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v269 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 2, 1))))
	v270 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1, 1))))
	v274 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	v296 = v268 * (v269 | v270<<(uint(int64(8))%64) | v274<<(uint(int64(16))%64))
	goto L45
L50:
	;
	v252 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v253 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 3, 1))))
	v254 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 2, 1))))
	v258 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1, 1))))
	v262 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	v296 = v252 * (v253 | v254<<(uint(int64(8))%64) | v258<<(uint(int64(16))%64) | v262<<(uint(int64(24))%64))
	goto L45
L51:
	;
	v231 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v232 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(1))), 0, 4)))
	v243 = int32(8)
	v296 = v231 * (v232<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v237^base.I32_rotr(v237, int32(16)))&int32(-16711936))>>(uint(v243)%32))^base.I32_rotr(v237, v243)))
	goto L45
L52:
	;
	v195 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v196 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))))
	v206 = int64(8)
	v217 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(4))), 0, 2))))
	v296 = v195 * (v196<<(uint(int64(40))%64)&int64(280375465082880) | v196<<(uint(int64(24))%64)&int64(1095216660480) | (v196<<(uint(v206)%64)&int64(4278190080) | int64(base.Ui64(v196)>>(uint(v206)%64))&int64(16711680) | (v217<<(uint(v206)%64)&int64(65280) | int64(base.Ui64(v217<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L45
L53:
	;
	v163 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v164 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))))
	v173 = int64(16)
	v181 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 2))))
	v187 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 6, 1))))
	v296 = v163 * (v164<<(uint(int64(48))%64)&int64(71776119061217280) | (v164<<(uint(int64(32))%64)&int64(280375465082880) | v164<<(uint(v173)%64)&int64(1095216660480)) | (v164&int64(4278190080) | v181<<(uint(v173)%64)&int64(16711680) | (v187 | v181&int64(65280))))
	goto L45
L54:
	;
	if v305 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 1464, 4)))
	if v310 != 0 {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L57
L57:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if v371 != 0 {
		goto L69
	} else {
		goto L70
	}
L58:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2600, 4)))
	base.MemoryCopy(m, v311, v312, v310)
	goto L60
L59:
	;
	goto L60
L60:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4))) = v314 + v315
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4))) = v314 + v318
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 64, 4)))
	v323 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 736, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 8))) = v323
	v325 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 2))) = uint16(v325)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v322
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if v333 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v808 = v325
	goto L1
L62:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v339 = v333 << (uint(int32(4)) % 32)
	goto L65
L63:
	;
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
	goto L61
L65:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 1196, 4)))
	v344 = v339 + v334
	v345 = int32(16)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344-v345)), 0, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344-int32(12))), 0, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v353 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 80, 8)))
	v356 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344-int32(4))), 0, 1))))
	F_pagecache_unlock_by_link(m, v343, v347, v350, int32(3), v353, int64(0), v356)
	mBase = m.M
	v359 = v339 - v345
	if v359 != 0 {
		v339 = v359
		goto L65
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	goto L66
L68:
	;
	if v305 <= int32(0) {
		v808 = v305
		goto L1
	} else {
		goto L75
	}
L69:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v377 = v371 << (uint(int32(4)) % 32)
	goto L72
L70:
	;
	goto L71
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
	goto L68
L72:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 1196, 4)))
	v382 = v377 + v372
	v383 = int32(16)
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382-v383)), 0, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382-int32(12))), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v391 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 80, 8)))
	v394 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382-int32(4))), 0, 1))))
	F_pagecache_unlock_by_link(m, v381, v385, v388, int32(3), v391, int64(0), v394)
	mBase = m.M
	v397 = v377 - v383
	if v397 != 0 {
		v377 = v397
		goto L72
	} else {
		goto L74
	}
L73:
	;
	goto L71
L74:
	;
	goto L73
L75:
	;
	goto L44
L76:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 4)))
	v433 = m.T0[v432].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0+int32(352), v428, v429, l0+int32(624))
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L14
	} else {
		goto L80
	}
L77:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v414 == v415 {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v419 = v417 + v418
	if v419 == int32(0) {
		goto L76
	} else {
		goto L79
	}
L79:
	;
	base.MemoryCopy(m, v414, v415, v419)
	goto L76
L80:
	;
	if v433 != 0 {
		goto L38
	} else {
		goto L81
	}
L81:
	;
	v808 = int32(-1)
	goto L1
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4))) = v505
	if v505 == int32(0) {
		v808 = int32(-1)
		goto L1
	} else {
		goto L98
	}
L83:
	;
	v466 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 1))) = uint8(v466)
	if base.Ui32(v436) <= base.Ui32(v442) {
		goto L88
	} else {
		goto L89
	}
L84:
	;
	if v444&int32(2) != 0 {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4))) = int32(0)
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 72, 4))) = v452
	v454 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 50, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4))) = v454 - v452
	v458 = v436 - v454 - v437
	if base.Ui32(v458) < base.Ui32(v442) {
		v505 = v458
		goto L82
	} else {
		goto L86
	}
L86:
	;
	v460 = v454 + v437
	if v460 == int32(0) {
		v505 = v458
		goto L82
	} else {
		goto L87
	}
L87:
	;
	base.MemoryCopy(m, v14+int32(80), v458, v460)
	v505 = v458
	goto L82
L88:
	;
	v505 = v442
	goto L82
L89:
	;
	goto L90
L90:
	;
	v474 = v442
	goto L91
L91:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 4)))
	v485 = m.T0[v484].(func(*base.Module, int32, int32, int32, int32) int32)(m, v14+int32(60), v444, v437, v14+int32(2604))
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L14
	} else {
		goto L94
	}
L92:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	F__ma_set_fatal_error_with_share(m, v491, int32(126))
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L14
	} else {
		goto L97
	}
L93:
	;
	goto L92
L94:
	;
	if v485 == int32(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2604, 4)))
	if base.Ui32(v489) < base.Ui32(v436) {
		v474 = v489
		goto L91
	} else {
		goto L96
	}
L96:
	;
	v505 = v474
	goto L82
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4))) = int32(0)
	v808 = int32(-1)
	goto L1
L98:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 1380, 4)))
	if v513+v515 == v505 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v520 = F__ma_search(m, l0, l1, l2|int32(32), l3)
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L14
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4)))
	if v522 != 0 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v808 = v520
	goto L1
L103:
	;
	v526 = v505 - v522
	switch v522 - int32(1) {
	case 0:
		goto L108
	case 1:
		goto L109
	case 2:
		goto L110
	case 3:
		goto L111
	case 4:
		goto L112
	case 5:
		goto L113
	case 6:
		goto L114
	default:
		v661 = int64(-1)
		goto L107
	}
L104:
	;
	v671 = v505
	goto L105
L105:
	;
	v677 = F__ma_get_last_key(m, l0+int32(352), v14+int32(8), v671)
	mBase = m.M
	v678 = m.ExcPending
	if v678 != 0 {
		goto L14
	} else {
		goto L117
	}
L106:
	;
	v665 = F__ma_search(m, l0, l1, l2|int32(32), v664)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L14
	} else {
		goto L115
	}
L107:
	;
	v664 = v661
	goto L106
L108:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))))
	v661 = base.I64_extend_i32_u(v657 * v658)
	goto L107
L109:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v649 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 1, 1))))
	v650 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))))
	v664 = base.I64_extend_i32_u(v648 * (v649 | v650<<(uint(int32(8))%32)))
	goto L106
L110:
	;
	v636 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v637 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 2, 1))))
	v638 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 1, 1))))
	v642 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))))
	v664 = v636 * (v637 | v638<<(uint(int64(8))%64) | v642<<(uint(int64(16))%64))
	goto L106
L111:
	;
	v620 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v621 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 3, 1))))
	v622 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 2, 1))))
	v626 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 1, 1))))
	v630 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))))
	v664 = v620 * (v621 | v622<<(uint(int64(8))%64) | v626<<(uint(int64(16))%64) | v630<<(uint(int64(24))%64))
	goto L106
L112:
	;
	v599 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v600 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526+int32(1))), 0, 4)))
	v611 = int32(8)
	v664 = v599 * (v600<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v605^base.I32_rotr(v605, int32(16)))&int32(-16711936))>>(uint(v611)%32))^base.I32_rotr(v605, v611)))
	goto L106
L113:
	;
	v563 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v564 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 4))))
	v574 = int64(8)
	v585 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526+int32(4))), 0, 2))))
	v664 = v563 * (v564<<(uint(int64(40))%64)&int64(280375465082880) | v564<<(uint(int64(24))%64)&int64(1095216660480) | (v564<<(uint(v574)%64)&int64(4278190080) | int64(base.Ui64(v564)>>(uint(v574)%64))&int64(16711680) | (v585<<(uint(v574)%64)&int64(65280) | int64(base.Ui64(v585<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L106
L114:
	;
	v531 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v532 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 4))))
	v541 = int64(16)
	v549 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 4, 2))))
	v555 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 6, 1))))
	v664 = v531 * (v532<<(uint(int64(48))%64)&int64(71776119061217280) | (v532<<(uint(int64(32))%64)&int64(280375465082880) | v532<<(uint(v541)%64)&int64(1095216660480)) | (v532&int64(4278190080) | v549<<(uint(v541)%64)&int64(16711680) | (v555 | v549&int64(65280))))
	goto L106
L115:
	;
	if v665 <= int32(0) {
		v808 = v665
		goto L1
	} else {
		goto L116
	}
L116:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
	v671 = v669
	goto L105
L117:
	;
	if v677 == int32(0) {
		v808 = int32(-1)
		goto L1
	} else {
		goto L118
	}
L118:
	;
	goto L38
L119:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 4)))
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 1372, 4)))
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v705 = v701 + (v702 + v703)
	v711 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 1))))
	if base.Ui32(v711) <= base.Ui32(int32(242)) {
		goto L124
	} else {
		goto L125
	}
L120:
	;
	v800 = int64(0)
	goto L121
L121:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8))) = v800
	v808 = int32(0)
	goto L1
L122:
	;
	v800 = v794 + int64(base.Ui64(v789)>>(uint(int64(1))%64))
	goto L121
L123:
	;
	v794 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 224, 8)))
	goto L122
L124:
	;
	v789 = base.I64_extend_i32_u(v711)
	goto L123
L125:
	;
	goto L126
L126:
	;
	v715 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 1, 1))))
	v717 = v711 - int32(250)
	if v717 == int32(0) {
		v789 = v715
		goto L123
	} else {
		goto L127
	}
L127:
	;
	v721 = v705 + int32(2)
	v723 = v717 & int32(3)
	if v723 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v725 = v721
	v726 = v715
	v727 = v717
	v729 = v723
	goto L131
L129:
	;
	v742 = v721
	v743 = v715
	v744 = v717
	goto L130
L130:
	;
	if base.Ui32((v711+int32(5))&int32(255)) < base.Ui32(int32(3)) {
		v789 = v743
		goto L123
	} else {
		goto L134
	}
L131:
	;
	v731 = int32(1)
	v732 = v727 - v731
	v734 = v725 + v731
	v735 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 0, 1))))
	v738 = v735 | v726<<(uint(int64(8))%64)
	v740 = v729 - v731
	if v740 != 0 {
		v725 = v734
		v726 = v738
		v727 = v732
		v729 = v740
		goto L131
	} else {
		goto L133
	}
L132:
	;
	v742 = v734
	v743 = v738
	v744 = v732
	goto L130
L133:
	;
	goto L132
L134:
	;
	v755 = v742
	v756 = v743
	v757 = v744
	goto L135
L135:
	;
	v763 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755+int32(3))), 0, 1))))
	v766 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755+int32(1))), 0, 1))))
	v767 = int64(16)
	v769 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 0, 1))))
	v770 = int64(8)
	v778 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755+int32(2))), 0, 1))))
	v782 = v763 | ((v766|(v756<<(uint(v767)%64)|v769<<(uint(v770)%64)))<<(uint(v767)%64) | v778<<(uint(v770)%64))
	v783 = int32(4)
	v786 = v757 - v783
	if v786 != 0 {
		v755 = v755 + v783
		v756 = v782
		v757 = v786
		goto L135
	} else {
		goto L137
	}
L136:
	;
	v789 = v782
	goto L123
L137:
	;
	goto L136
}
func F__ma_set_data_pagecache_callbacks(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
	v5 = int32(1188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1189)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1190)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(1212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1213)
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1529, 1))))
	if v22 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(1214)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1215)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1260)
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1356, 4)))
		if v31&int32(2048) != 0 {
			v34 = int32(1217)
		} else {
			v34 = int32(1261)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v34
		v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1543, 1))))
		if v36 == int32(0) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(1262)
		}
	}
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 956, 1))))
	if v41&int32(1) != 0 {
		F_ma_crypt_set_data_pagecache_callbacks(m, l0, l1)
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ma_set_uuid(m *base.Module, l0 int32) int32 {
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
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v3 = m.G0
	v4 = int32(16)
	v5 = v3 - v4
	m.G0 = v5
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
	v10 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	v11 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v16 = F_my_pwrite(m, v7, int32(27393872), v4, v10|v11<<(uint(int64(8))%64), int32(4))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		m.G0 = v5 + int32(16)
		return base.I32_extend8_s(v16)
	}
}
func F__ma_unique_hash(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	base.Simd_p_fx5(m, v13)
	goto L1
L1:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v25) < base.Ui32(v26) {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v30 = v26
	v31 = v25
	v35 = v3
	goto L5
L3:
	;
	v154 = v3
	goto L4
L4:
	;
	m.G0 = v13 + int32(32)
	return v154
L5:
	;
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(16))), 0, 2))))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(20))), 0, 1))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(21))), 0, 1))))
	if v46 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v154 = v143
	goto L4
L7:
	;
	v145 = v31 + int32(24)
	if base.Ui32(v145) < base.Ui32(v138) {
		v30 = v138
		v31 = v145
		v35 = v143
		goto L5
	} else {
		goto L45
	}
L8:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(4))), 0, 4)))
	v64 = l1 + v63
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(14))), 0, 2))))
	if v67&int32(8) != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(8))), 0, 4)))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v51)), 0, 1))))
	if v53&v46 == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v138 = v30
	v143 = base.I32_rotl(v35, int32(8)) + int32(511)
	goto L7
L11:
	;
	if base.Ui32(int32(17)) < base.Ui32(v43) {
		goto L39
	} else {
		goto L40
	}
L12:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(22))), 0, 1))))
	if v72 == int32(1) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	goto L14
L14:
	;
	if v67&int32(32) == int32(0) {
		v112 = v64
		v113 = v40
		goto L11
	} else {
		goto L22
	}
L15:
	;
	if base.Ui32(v77) < base.Ui32(v40) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	v77 = v75
	goto L15
L17:
	;
	goto L18
L18:
	;
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
	v77 = v76
	goto L15
L19:
	;
	v79 = v77
	goto L21
L20:
	;
	v79 = v40
	goto L21
L21:
	;
	v112 = v64 + v72
	v113 = v79
	goto L11
L22:
	;
	v86 = v31 + int32(22)
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	switch v87 - int32(1) {
	case 0:
		goto L28
	case 1:
		goto L27
	case 2:
		goto L26
	case 3:
		goto L25
	default:
		v101 = int32(0)
		goto L24
	}
L23:
	;
	if base.Ui32(v103) < base.Ui32(v40) {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	v103 = v101
	goto L23
L25:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v101 = v100
	goto L24
L26:
	;
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(2))), 0, 1))))
	v103 = v93 | v96<<(uint(int32(16))%32)
	goto L23
L27:
	;
	v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
	v103 = v92
	goto L23
L28:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
	v103 = v91
	goto L23
L29:
	;
	v105 = v103
	goto L31
L30:
	;
	v105 = v40
	goto L31
L31:
	;
	if v40 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v106 = v105
	goto L34
L33:
	;
	v106 = v103
	goto L34
L34:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v107)), 0, 4)))
	if v109 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v111 = v109
	goto L37
L36:
	;
	v111 = int32(8951523)
	goto L37
L37:
	;
	v112 = v111
	v113 = v106
	goto L11
L38:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v138 = v135
	v143 = v136 + v35
	goto L7
L39:
	;
	F_my_hash_sort_utf16_nopad_bin(m, v13, int32(0), v112, v113)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L42
	} else {
		goto L44
	}
L40:
	;
	if int32(1)<<(uint(v43)%32)&int32(163842) == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 108, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 36, 4)))
	m.T0[v126].(func(*base.Module, int32, int32, int32, int32))(m, v13, v124, v112, v113)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	return int32(0)
L43:
	;
	goto L38
L44:
	;
	goto L38
L45:
	;
	goto L6
}
func F__ma_unmap_file(m *base.Module, l0 int32) {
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
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1188, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1808, 4)))
	v8 = F___wrap_munmap(m, v4, v5+int32(7))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1320, 4))) = int32(1210)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1316, 4))) = int32(1211)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1188, 4))) = int32(0)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v16 & int32(-33)
		return
	}
}
func F__ma_unpin_all_pages(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
		v12 = v6 << (uint(int32(4)) % 32)
		for {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1196, 4)))
			v17 = v12 + v7
			v18 = int32(16)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-v18)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(12))), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 80, 8)))
			v29 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(4))), 0, 1))))
			F_pagecache_unlock_by_link(m, v16, v20, v23, int32(3), v26, l1, v29)
			mBase = m.M
			v32 = v12 - v18
			if v32 != 0 {
				v12 = v32
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
	return
}
func F__ma_update_state_lsns_sub(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v42 int32
	_ = v42
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v50 int64
	_ = v50
	var v52 int32
	_ = v52
	var v77 int32
	_ = v77
	var v93 int32
	_ = v93
	var v97 int64
	_ = v97
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v121 int64
	_ = v121
	var v124 int64
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = l1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
	if l1 == int64(0) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1180, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v18
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1184, 4)))
		v22 = v20 + int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v22
		v28 = int32(0)
		v32 = F_translog_write_record(m, v12+int32(40), int32(41), int32(27394024), v28, v22, int32(3), v12, v28, v28)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			if v32 != 0 {
				v150 = v32
				m.G0 = v12 + int32(48)
				return v150
			} else {
				v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8)))
				v37 = v36
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 8))) = v37
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 8))) = v37
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = l2
				v42 = base.I32_wrap_i64(v37)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 17, 4))) = v42
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10, 4))) = v42
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 4))) = v42
				v46 = int64(48)
				v48 = base.I32_wrap_i64(int64(base.Ui64(v37) >> (uint(v46) % 64)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 1))) = uint8(v48)
				v50 = int64(32)
				v52 = base.I32_wrap_i64(int64(base.Ui64(v37) >> (uint(v50) % 64)))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v52)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 9, 1))) = uint8(v48)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 7, 2))) = uint16(v52)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 1))) = uint8(v48)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v52)
				v77 = base.I32_wrap_i64(l2)
				v93 = int32(0)
				__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(l2) >> (uint(int64(56)) % 64))))
				__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(v46)%64))))
				__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(40))%64))))
				__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(v50)%64))))
				__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(4), int32(base.Ui32(v77)>>(uint(int32(24))%32)))
				__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v77)>>(uint(int32(16))%32)))
				__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v77)>>(uint(int32(8))%32)))
				__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v77)
				base.Simd_p_v128_store64_lane(m, v12, int32(32), v93, __sv1, __sv1__h)
				if l4 == v93 {
					v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8)))
					if v37 == int64(0) {
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 4))) = uint32(v97)
						v121 = int64(base.Ui64(v97) >> (uint(int64(48)) % 64))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 1))) = uint8(v121)
						v124 = int64(base.Ui64(v97) >> (uint(int64(32)) % 64))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v124)
					} else {
						if v97 <= v37 {
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 4))) = uint32(v97)
							v121 = int64(base.Ui64(v97) >> (uint(int64(48)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 1))) = uint8(v121)
							v124 = int64(base.Ui64(v97) >> (uint(int64(32)) % 64))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v124)
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8))) = v37
							v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
							if v103 == int32(0) {
							} else {
								v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393416, 0, 4)))
								v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
								v112 = int32(0)
								atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v107+v108<<(uint(int32(2))%32), int32(0), 4))), uint32(v112))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 8))) = int64(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))) = uint16(v112)
							}
						}
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8))) = v37
					v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
					if v103 == int32(0) {
					} else {
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393416, 0, 4)))
						v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
						v112 = int32(0)
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v107+v108<<(uint(int32(2))%32), int32(0), 4))), uint32(v112))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 8))) = int64(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))) = uint16(v112)
					}
				}
				v127 = int32(1)
				v131 = F_my_pwrite(m, v15, v12, int32(21), int64(28), int32(4))
				mBase = m.M
				v132 = m.ExcPending
				if v132 != 0 {
					return int32(0)
				} else {
					if v131 != 0 {
						v150 = v127
						m.G0 = v12 + int32(48)
						return v150
					} else {
						v138 = F_my_pwrite(m, v15, v12+int32(32), int32(8), int64(137), int32(4))
						mBase = m.M
						v139 = m.ExcPending
						if v139 != 0 {
							return int32(0)
						} else {
							if v138 != 0 {
								v150 = v127
								m.G0 = v12 + int32(48)
								return v150
							} else {
								if l3 == int32(0) {
									v150 = int32(0)
									m.G0 = v12 + int32(48)
									return v150
								} else {
									v144 = F_my_sync(m, v15, int32(0))
									mBase = m.M
									v145 = m.ExcPending
									if v145 != 0 {
										return int32(0)
									} else {
										v150 = base.B2i32(v144 != int32(0))
										m.G0 = v12 + int32(48)
										return v150
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v37 = l1
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 8))) = v37
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 8))) = v37
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = l2
		v42 = base.I32_wrap_i64(v37)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 17, 4))) = v42
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10, 4))) = v42
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 4))) = v42
		v46 = int64(48)
		v48 = base.I32_wrap_i64(int64(base.Ui64(v37) >> (uint(v46) % 64)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 1))) = uint8(v48)
		v50 = int64(32)
		v52 = base.I32_wrap_i64(int64(base.Ui64(v37) >> (uint(v50) % 64)))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v52)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 9, 1))) = uint8(v48)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 7, 2))) = uint16(v52)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 1))) = uint8(v48)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v52)
		v77 = base.I32_wrap_i64(l2)
		v93 = int32(0)
		__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(l2) >> (uint(int64(56)) % 64))))
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(v46)%64))))
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(int64(40))%64))))
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(l2)>>(uint(v50)%64))))
		__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, int32(4), int32(base.Ui32(v77)>>(uint(int32(24))%32)))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(5), int32(base.Ui32(v77)>>(uint(int32(16))%32)))
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(6), int32(base.Ui32(v77)>>(uint(int32(8))%32)))
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(7), v77)
		base.Simd_p_v128_store64_lane(m, v12, int32(32), v93, __sv9, __sv9__h)
		if l4 == v93 {
			v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8)))
			if v37 == int64(0) {
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 4))) = uint32(v97)
				v121 = int64(base.Ui64(v97) >> (uint(int64(48)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 1))) = uint8(v121)
				v124 = int64(base.Ui64(v97) >> (uint(int64(32)) % 64))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v124)
			} else {
				if v97 <= v37 {
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 4))) = uint32(v97)
					v121 = int64(base.Ui64(v97) >> (uint(int64(48)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 1))) = uint8(v121)
					v124 = int64(base.Ui64(v97) >> (uint(int64(32)) % 64))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v124)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8))) = v37
					v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
					if v103 == int32(0) {
					} else {
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393416, 0, 4)))
						v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
						v112 = int32(0)
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v107+v108<<(uint(int32(2))%32), int32(0), 4))), uint32(v112))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 8))) = int64(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))) = uint16(v112)
					}
				}
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 8))) = v37
			v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
			if v103 == int32(0) {
			} else {
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393416, 0, 4)))
				v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
				v112 = int32(0)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v107+v108<<(uint(int32(2))%32), int32(0), 4))), uint32(v112))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 8))) = int64(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))) = uint16(v112)
			}
		}
		v127 = int32(1)
		v131 = F_my_pwrite(m, v15, v12, int32(21), int64(28), int32(4))
		mBase = m.M
		v132 = m.ExcPending
		if v132 != 0 {
			return int32(0)
		} else {
			if v131 != 0 {
				v150 = v127
				m.G0 = v12 + int32(48)
				return v150
			} else {
				v138 = F_my_pwrite(m, v15, v12+int32(32), int32(8), int64(137), int32(4))
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					return int32(0)
				} else {
					if v138 != 0 {
						v150 = v127
						m.G0 = v12 + int32(48)
						return v150
					} else {
						if l3 == int32(0) {
							v150 = int32(0)
							m.G0 = v12 + int32(48)
							return v150
						} else {
							v144 = F_my_sync(m, v15, int32(0))
							mBase = m.M
							v145 = m.ExcPending
							if v145 != 0 {
								return int32(0)
							} else {
								v150 = base.B2i32(v144 != int32(0))
								m.G0 = v12 + int32(48)
								return v150
							}
						}
					}
				}
			}
		}
	}
}
func F__ma_write_clr(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v30 int32
	_ = v30
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v53 int32
	_ = v53
	var v57 int64
	_ = v57
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	v2 = l1
	v3 = l2
	v10 = m.G0
	v12 = v10 - int32(96)
	m.G0 = v12
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 73, 1))) = uint8(v3)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 67, 4))) = uint32(v2)
	v17 = int64(base.Ui64(v2) >> (uint(int64(48)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 66, 1))) = uint8(v17)
	v20 = int64(base.Ui64(v2) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 2))) = uint16(v20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = l6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(0)
	v30 = v12 - int32(-64) | int32(7)
	if l3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 74, 4))) = l4
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = l4
		v74 = v12 - int32(-64) | int32(14)
		v76 = v12 - int32(-64)
		v77 = v74 - v76
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v77
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = v76
		if v3 != int32(39) {
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v91 = F_translog_write_record(m, l5, int32(16), v85, l0, v77, int32(3), v12+int32(32), v30, v12+int32(8))
			mBase = m.M
			v92 = m.ExcPending
			if v92 != 0 {
				return int32(0)
			} else {
				v112 = v91
				m.G0 = v12 + int32(96)
				return v112
			}
		} else {
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v96 = F___pthread_mutex_lock(m, v93+int32(1672))
			mBase = m.M
			v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
			v105 = F_translog_write_record(m, l5, int32(16), v98, l0, v99, int32(3), v12+int32(32), v30, v12+int32(8))
			mBase = m.M
			v106 = m.ExcPending
			if v106 != 0 {
				return int32(0)
			} else {
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v110 = F___pthread_mutex_unlock(m, v107+int32(1672))
				mBase = m.M
				v112 = v105
				m.G0 = v12 + int32(96)
				return v112
			}
		}
	} else {
		switch v3 - int32(22) {
		case 0, 2:
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 74, 1))) = uint8(v43)
			v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 8)))
			if v45 == int64(-1) {
				v52 = int64(1099511627775)
			} else {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v50 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1464, 4))))
				v51 = base.I64_div_u_s(v45, v50)
				v52 = v51
			}
			v53 = int32(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v53
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 75, 4))) = uint32(v52)
			v57 = int64(base.Ui64(v52) >> (uint(int64(32)) % 64))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 79, 1))) = uint8(v57)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = v12 - int32(-64)
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v70 = F_translog_write_record(m, l5, v53, v63, l0, v53, int32(3), v12+int32(32), v30, v12+int32(8))
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				return int32(0)
			} else {
				v112 = v70
				m.G0 = v12 + int32(96)
				return v112
			}
		default:
			v74 = v12 - int32(-64) | int32(10)
			v76 = v12 - int32(-64)
			v77 = v74 - v76
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v77
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = v76
			if v3 != int32(39) {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v91 = F_translog_write_record(m, l5, int32(16), v85, l0, v77, int32(3), v12+int32(32), v30, v12+int32(8))
				mBase = m.M
				v92 = m.ExcPending
				if v92 != 0 {
					return int32(0)
				} else {
					v112 = v91
					m.G0 = v12 + int32(96)
					return v112
				}
			} else {
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v96 = F___pthread_mutex_lock(m, v93+int32(1672))
				mBase = m.M
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4)))
				v105 = F_translog_write_record(m, l5, int32(16), v98, l0, v99, int32(3), v12+int32(32), v30, v12+int32(8))
				mBase = m.M
				v106 = m.ExcPending
				if v106 != 0 {
					return int32(0)
				} else {
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v110 = F___pthread_mutex_unlock(m, v107+int32(1672))
					mBase = m.M
					v112 = v105
					m.G0 = v12 + int32(96)
					return v112
				}
			}
		}
	}
}
func F__ma_write_undo_key_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v89, v89__h uint64
	_, _ = v89, v89__h
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v236 int32
	_ = v236
	var v242 int64
	_ = v242
	var v243 int64
	_ = v243
	var v244 int64
	_ = v244
	var v245 int64
	_ = v245
	var v246 int64
	_ = v246
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v259 int64
	_ = v259
	var v262 int64
	_ = v262
	var v266 float32
	_ = v266
	var v267 float32
	_ = v267
	var v270 float32
	_ = v270
	var v272 float64
	_ = v272
	var v273 float64
	_ = v273
	var v276 float64
	_ = v276
	var v278 int64
	_ = v278
	var v279 int64
	_ = v279
	var v280 int64
	_ = v280
	var v281 int64
	_ = v281
	var v282 int64
	_ = v282
	var v285 int64
	_ = v285
	var v286 int64
	_ = v286
	var v290 int64
	_ = v290
	var v292 int32
	_ = v292
	var v307 int32
	_ = v307
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	v15 = m.G0
	v17 = v15 - int32(2608)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2580, 4))) = int32(10)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2552, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2536, 8))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2528, 4))) = l2
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 45, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2607, 1))) = uint8(v27)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2584, 4))) = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2601, 4))) = uint32(v32)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v36 = v34 + v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2588, 4))) = v36
	v39 = int64(base.Ui64(v32) >> (uint(int64(48)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2600, 1))) = uint8(v39)
	v42 = int64(base.Ui64(v32) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2598, 2))) = uint16(v42)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 896, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2576, 4))) = v17 + int32(2598)
	if v27+int32(1) == v44 {
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 4)))
		v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 14, 1))))
		if v53&int32(64) == int32(0) {
			v224 = v29
		} else {
			v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 2))))
			v59 = v29 + v58
			v60 = v17 + v58
			if base.Ui32(v58) < base.Ui32(int32(16)) {
				v103 = v29
				v105 = v60
				v115 = (v59 - v103) & int32(7)
				if v115 == int32(0) {
					v141 = v103
					v146 = v105
				} else {
					v119 = v103
					v120 = v115
					v124 = v105
					for {
						v132 = int32(1)
						v133 = v124 - v132
						v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v134)
						v137 = v119 + v132
						v139 = v120 - v132
						if v139 != 0 {
							v119 = v137
							v120 = v139
							v124 = v133
							continue
						} else {
							break
						}
						break
					}
					v141 = v137
					v146 = v133
				}
				if base.Ui32(int32(-8)) < base.Ui32(v103-v59) {
					v224 = v17
				} else {
					v160 = v141
					v165 = v146 - int32(8)
					for {
						v173 = int32(7)
						v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v173)), 0, 1))) = uint8(v175)
						v177 = int32(6)
						v179 = int32(1)
						v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v179)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v177)), 0, 1))) = uint8(v181)
						v183 = int32(5)
						v185 = int32(2)
						v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v185)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v183)), 0, 1))) = uint8(v187)
						v189 = int32(4)
						v191 = int32(3)
						v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v191)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v189)), 0, 1))) = uint8(v193)
						v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v189)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v191)), 0, 1))) = uint8(v199)
						v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v183)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v185)), 0, 1))) = uint8(v205)
						v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v177)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v179)), 0, 1))) = uint8(v211)
						v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v173)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))) = uint8(v215)
						v217 = int32(8)
						v220 = v160 + v217
						if v220 != v59 {
							v160 = v220
							v165 = v165 - v217
							continue
						} else {
							break
						}
						break
					}
					v224 = v17
				}
			} else {
				if base.Ui32(v59) <= base.Ui32(v17) {
					v69 = v58 & int32(65520)
					v73 = v17 + v58 - int32(16)
					v74 = v29
					v81 = v69
					for {
						v86 = int32(0)
						v87, v87__h, v89, v89__h = base.Simd_p_fx50(m, v74, v86, v73, 0x0, 0x0)
						v92 = int32(16)
						v97 = v81 - v92
						if v97 != 0 {
							v73 = v73 - v92
							v74 = v74 + v92
							v81 = v97
							continue
						} else {
							break
						}
						break
					}
					if v58 == v69 {
						v224 = v17
					} else {
						v103 = v29 + v69
						v105 = v60 - v69
						v115 = (v59 - v103) & int32(7)
						if v115 == int32(0) {
							v141 = v103
							v146 = v105
						} else {
							v119 = v103
							v120 = v115
							v124 = v105
							for {
								v132 = int32(1)
								v133 = v124 - v132
								v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v134)
								v137 = v119 + v132
								v139 = v120 - v132
								if v139 != 0 {
									v119 = v137
									v120 = v139
									v124 = v133
									continue
								} else {
									break
								}
								break
							}
							v141 = v137
							v146 = v133
						}
						if base.Ui32(int32(-8)) < base.Ui32(v103-v59) {
							v224 = v17
						} else {
							v160 = v141
							v165 = v146 - int32(8)
							for {
								v173 = int32(7)
								v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v173)), 0, 1))) = uint8(v175)
								v177 = int32(6)
								v179 = int32(1)
								v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v179)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v177)), 0, 1))) = uint8(v181)
								v183 = int32(5)
								v185 = int32(2)
								v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v185)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v183)), 0, 1))) = uint8(v187)
								v189 = int32(4)
								v191 = int32(3)
								v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v191)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v189)), 0, 1))) = uint8(v193)
								v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v189)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v191)), 0, 1))) = uint8(v199)
								v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v183)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v185)), 0, 1))) = uint8(v205)
								v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v177)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v179)), 0, 1))) = uint8(v211)
								v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v173)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))) = uint8(v215)
								v217 = int32(8)
								v220 = v160 + v217
								if v220 != v59 {
									v160 = v220
									v165 = v165 - v217
									continue
								} else {
									break
								}
								break
							}
							v224 = v17
						}
					}
				} else {
					if base.Ui32(v60) <= base.Ui32(v29) {
						v69 = v58 & int32(65520)
						v73 = v17 + v58 - int32(16)
						v74 = v29
						v81 = v69
						for {
							v86 = int32(0)
							v87, v87__h, v89, v89__h = base.Simd_p_fx50(m, v74, v86, v73, 0x0, 0x0)
							v92 = int32(16)
							v97 = v81 - v92
							if v97 != 0 {
								v73 = v73 - v92
								v74 = v74 + v92
								v81 = v97
								continue
							} else {
								break
							}
							break
						}
						if v58 == v69 {
							v224 = v17
						} else {
							v103 = v29 + v69
							v105 = v60 - v69
							v115 = (v59 - v103) & int32(7)
							if v115 == int32(0) {
								v141 = v103
								v146 = v105
							} else {
								v119 = v103
								v120 = v115
								v124 = v105
								for {
									v132 = int32(1)
									v133 = v124 - v132
									v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v134)
									v137 = v119 + v132
									v139 = v120 - v132
									if v139 != 0 {
										v119 = v137
										v120 = v139
										v124 = v133
										continue
									} else {
										break
									}
									break
								}
								v141 = v137
								v146 = v133
							}
							if base.Ui32(int32(-8)) < base.Ui32(v103-v59) {
								v224 = v17
							} else {
								v160 = v141
								v165 = v146 - int32(8)
								for {
									v173 = int32(7)
									v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v173)), 0, 1))) = uint8(v175)
									v177 = int32(6)
									v179 = int32(1)
									v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v179)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v177)), 0, 1))) = uint8(v181)
									v183 = int32(5)
									v185 = int32(2)
									v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v185)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v183)), 0, 1))) = uint8(v187)
									v189 = int32(4)
									v191 = int32(3)
									v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v191)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v189)), 0, 1))) = uint8(v193)
									v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v189)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v191)), 0, 1))) = uint8(v199)
									v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v183)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v185)), 0, 1))) = uint8(v205)
									v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v177)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v179)), 0, 1))) = uint8(v211)
									v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v173)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))) = uint8(v215)
									v217 = int32(8)
									v220 = v160 + v217
									if v220 != v59 {
										v160 = v220
										v165 = v165 - v217
										continue
									} else {
										break
									}
									break
								}
								v224 = v17
							}
						}
					} else {
						v103 = v29
						v105 = v60
						v115 = (v59 - v103) & int32(7)
						if v115 == int32(0) {
							v141 = v103
							v146 = v105
						} else {
							v119 = v103
							v120 = v115
							v124 = v105
							for {
								v132 = int32(1)
								v133 = v124 - v132
								v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v134)
								v137 = v119 + v132
								v139 = v120 - v132
								if v139 != 0 {
									v119 = v137
									v120 = v139
									v124 = v133
									continue
								} else {
									break
								}
								break
							}
							v141 = v137
							v146 = v133
						}
						if base.Ui32(int32(-8)) < base.Ui32(v103-v59) {
							v224 = v17
						} else {
							v160 = v141
							v165 = v146 - int32(8)
							for {
								v173 = int32(7)
								v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v173)), 0, 1))) = uint8(v175)
								v177 = int32(6)
								v179 = int32(1)
								v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v179)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v177)), 0, 1))) = uint8(v181)
								v183 = int32(5)
								v185 = int32(2)
								v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v185)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v183)), 0, 1))) = uint8(v187)
								v189 = int32(4)
								v191 = int32(3)
								v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v191)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v189)), 0, 1))) = uint8(v193)
								v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v189)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v191)), 0, 1))) = uint8(v199)
								v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v183)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v185)), 0, 1))) = uint8(v205)
								v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v177)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v179)), 0, 1))) = uint8(v211)
								v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v173)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))) = uint8(v215)
								v217 = int32(8)
								v220 = v160 + v217
								if v220 != v59 {
									v160 = v220
									v165 = v165 - v217
									continue
								} else {
									break
								}
								break
							}
							v224 = v17
						}
					}
				}
			}
		}
		v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 1))))
		switch v236 - int32(2) {
		case 0:
			v242 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
			v290 = v242
		case 1:
			v243 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 2))))
			v281 = v243
			v282 = int64(0)
			if v282 < v281 {
				v285 = v281
			} else {
				v285 = v282
			}
			v286 = v285
			v290 = v286
		case 2:
			v245 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4))))
			v281 = v245
			v282 = int64(0)
			if v282 < v281 {
				v285 = v281
			} else {
				v285 = v282
			}
			v286 = v285
			v290 = v286
		case 3:
			v266 = float32(0)
			v267 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
			if base.F32_le(v267, v266) != 0 {
				v270 = v266
			} else {
				v270 = v267
			}
			v290 = base.I64_trunc_sat_f32_u(v270)
		case 4:
			v272 = float64(0)
			v273 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 8)))
			if base.F64_le(v273, v272) != 0 {
				v276 = v272
			} else {
				v276 = v273
			}
			v290 = base.I64_trunc_sat_f64_u(v276)
		default:
			v286 = int64(0)
			v290 = v286
		case 6:
			v244 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 2))))
			v290 = v244
		case 7:
			v246 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4))))
			v290 = v246
		case 8:
			v278 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 8)))
			v281 = v278
			v282 = int64(0)
			if v282 < v281 {
				v285 = v281
			} else {
				v285 = v282
			}
			v286 = v285
			v290 = v286
		case 9:
			v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 8)))
			v290 = v279
		case 10:
			v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+int32(2))), 0, 1))))
			v252 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 2))))
			v253 = int32(8)
			v281 = base.I64_extend_i32_s((v249<<(uint(int32(24))%32) | v252<<(uint(v253)%32)) >> (uint(v253) % 32))
			v282 = int64(0)
			if v282 < v281 {
				v285 = v281
			} else {
				v285 = v282
			}
			v286 = v285
			v290 = v286
		case 11:
			v259 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 2))))
			v262 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+int32(2))), 0, 1))))
			v290 = v259 | v262<<(uint(int64(16))%64)
		case 12:
			v280 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
			v281 = v280
			v282 = int64(0)
			if v282 < v281 {
				v285 = v281
			} else {
				v285 = v282
			}
			v286 = v285
			v290 = v286
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 2552, 8))) = v290
		v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v307 = v292
	} else {
		v307 = v31
	}
	v317 = F_translog_write_record(m, l4, int32(21), v307, l0, v36+int32(10), int32(4), v17+int32(2560), v17+int32(2605), v17+int32(2528))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		return int32(0)
	} else {
		m.G0 = v17 + int32(2608)
		if v317 != 0 {
			v326 = int32(-1)
		} else {
			v326 = int32(0)
		}
		return v326
	}
}
func F_ma_checkpoint_execute(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18543241, 0, 1))))
	if v3 != 0 {
		v5 = F___pthread_mutex_lock(m, int32(27394184))
		mBase = m.M
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394212, 0, 4)))
		if v7 != 0 {
			for {
				v12 = F___pthread_cond_timedwait(m, int32(27394216), int32(27394184), int32(0))
				mBase = m.M
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394212, 0, 4)))
				if v14 != 0 {
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394212, 0, 4))) = int32(3)
		v20 = F___pthread_mutex_unlock(m, int32(27394184))
		mBase = m.M
		v21 = F_really_execute_checkpoint(m)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = int32(27394216)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394216, 0, 4)))
			if v27 == int32(0) {
				v31 = F___private_cond_signal(m, v25, int32(-1))
				mBase = m.M
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394216, 12, 4)))
				if v32 != 0 {
					v34 = int32(27394224)
					for {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394224, 0, 4)))
						v41 = base.AtomicRmwCmpxchg32(m, v34, int32(0), v37, v37+int32(1))
						if v37 != v41 {
							continue
						} else {
							break
						}
						break
					}
					F___wasilibc_futex_wake_wasix(m, v34, int32(2147483647))
					mBase = m.M
				} else {
				}
			}
			v51 = v21
			return v51
		}
	} else {
		v51 = int32(0)
		return v51
	}
}
func F_ma_control_file_inited(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542976, 0, 4)))
	return int32(base.Ui32(v2^int32(-1)) >> (uint(int32(31)) % 32))
}
func F_ma_crypt_set_data_pagecache_callbacks(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(1356))), 0, 1))))
	if v5&int32(16) != 0 {
		v8 = int32(2)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749904, 0, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v8)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			if v12 != int32(-1) {
				v18 = v8
			} else {
				v18 = int32(1)
			}
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749904, 0, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				if v21 != int32(-1) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1240)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(1241)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1242)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(1243)
				} else {
				}
				return
			}
		}
	} else {
		v18 = int32(1)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749904, 0, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			if v21 != int32(-1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1240)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(1241)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1242)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(1243)
			} else {
			}
			return
		}
	}
}
