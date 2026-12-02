package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8ha_maria12preload_keysEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v84 int64
	_ = v84
	var v95 int64
	_ = v95
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int64
	_ = v185
	var v194 int64
	_ = v194
	var v213 int32
	_ = v213
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v259 int32
	_ = v259
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v300 int64
	_ = v300
	var v304 int32
	_ = v304
	var v320 int32
	_ = v320
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v378 int32
	_ = v378
	v4 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(576)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 8))) = int64(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v26 = F__ZN10TABLE_LIST19process_index_hintsEP5TABLE(m, v24, v25)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v19 + int32(576)
	return v378
L2:
	;
	return int32(0)
L3:
	;
	if v26 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 8)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v38 = F_maria_extra(m, v34, int32(29), l1+int32(2244))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v378 = int32(-2)
	goto L1
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v41 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 579, 1))))
	v42 = m.G0
	v44 = v42 - int32(16)
	m.G0 = v44
	if v33 == int64(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	m.G0 = v44 + int32(16)
	v259 = int32(0)
	if v244 == v259 {
		v378 = v259
		goto L1
	} else {
		goto L54
	}
L9:
	;
	v49 = int64(-1)
	goto L11
L10:
	;
	v49 = v33
	goto L11
L11:
	;
	if v49 == int64(0) {
		v244 = v4
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 18, 1))))
	if v53 == int32(0) {
		v244 = v4
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 56, 8)))
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 784, 8)))
	if v56 == v57 {
		v244 = v4
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1196, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 72, 4)))
	v62 = F_my_malloc(m, v60, int32(16))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	if v62 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v67 = m.G1
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(368))), 0, 4)))
	goto L19
L17:
	;
	goto L18
L18:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1196, 4)))
	v75 = v52 + int32(1388)
	v77 = int32(0)
	v79 = F_flush_pagecache_blocks_with_filter(m, v73, v75, int32(1), v77, v77)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L2
	} else {
		goto L21
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(128)
	v244 = int32(128)
	goto L8
L20:
	;
	F_my_free(m, v62)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L2
	} else {
		goto L52
	}
L21:
	;
	if v79 != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 784, 8)))
	v82 = base.I64_extend_i32_u(v60)
	v83 = base.I64_div_u_s(v81, v82)
	v84 = base.I64_div_u_s(v56, v82)
	if base.Ui64(v83) < base.Ui64(v84) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v95 = v83
	goto L26
L24:
	;
	goto L25
L25:
	;
	F_my_free(m, v62)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L2
	} else {
		goto L51
	}
L26:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1196, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1484, 4)))
	v108 = F_pagecache_read(m, v102, v75, v95, int32(3), v62, v104, int32(4), v44+int32(12))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L2
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	if v108 == int32(0) {
		goto L20
	} else {
		goto L29
	}
L29:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1380, 4)))
	v113 = v62 + v112
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(4))), 0, 1))))
	if v41 != 0 {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	v194 = v95 + int64(1)
	if base.Ui64(v194) < base.Ui64(v84) {
		v95 = v194
		goto L26
	} else {
		goto L50
	}
L31:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1196, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v185 = int64(0)
	F_pagecache_unlock_by_link(m, v181, v182, int32(6), int32(3), v185, v185, int32(0))
	mBase = m.M
	goto L30
L32:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4)))
	if v141 != int32(3) {
		goto L31
	} else {
		goto L42
	}
L33:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v49)>>(uint(base.I64_extend_i32_u(v116))%64)))&int32(1) != 0 {
		goto L31
	} else {
		goto L41
	}
L34:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113-int32(3))), 0, 1))))
	if v119&int32(1) == int32(0) {
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v131 = int32(255)
	if v116&v131 == v131 {
		goto L32
	} else {
		goto L40
	}
L37:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 888, 4)))
	if v124 == int32(0) {
		goto L32
	} else {
		goto L38
	}
L38:
	;
	v127 = int32(255)
	if v116&v127 != v127 {
		goto L33
	} else {
		goto L39
	}
L39:
	;
	goto L32
L40:
	;
	goto L33
L41:
	;
	goto L32
L42:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	v145 = int32(0)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1196, 4)))
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 238, 1))))
	if v147 == v145 {
		v178 = v145
		goto L43
	} else {
		goto L44
	}
L43:
	;
	if v178 == int32(0) {
		goto L30
	} else {
		goto L49
	}
L44:
	;
	v151 = v146 + int32(108)
	v152 = F___pthread_mutex_lock(m, v151)
	mBase = m.M
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 238, 1))))
	if v153 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v156 = F___pthread_mutex_unlock(m, v151)
	mBase = m.M
	v178 = int32(0)
	goto L43
L46:
	;
	goto L47
L47:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 60, 4)))
	v159 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 60, 4))) = v158 + v159
	v163 = int32(0)
	v164 = F_make_lock_and_pin(m, v146, v144, int32(2), v163)
	mBase = m.M
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 64, 4))) = v166 + v159
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 4)))
	v172 = F_pagecache_delete_internal(m, v146, v144, v170, v163)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L2
	} else {
		goto L48
	}
L48:
	;
	v174 = F___pthread_mutex_unlock(m, v151)
	mBase = m.M
	v178 = v172
	goto L43
L49:
	;
	goto L20
L50:
	;
	goto L27
L51:
	;
	v244 = int32(0)
	goto L8
L52:
	;
	v233 = m.G1
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v235 = m.G1
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+int32(368))), 0, 4)))
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = v234
	v244 = v234
	goto L8
L54:
	;
	if v244 == int32(154) {
		v284 = int32(8481950)
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v288 = F_alloc_root(m, v286, int32(101632))
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L2
	} else {
		goto L60
	}
L56:
	;
	if v244 == int32(128) {
		v284 = int32(8534152)
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v268 = m.G1
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+int32(368))), 0, 4)))
	goto L58
L58:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v272
	v280 = F_my_snprintf(m, v19+int32(32), int32(532), int32(8882202), v19+int32(16))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L2
	} else {
		goto L59
	}
L59:
	;
	v284 = v19 + int32(32)
	goto L55
L60:
	;
	if v288 == int32(0) {
		v378 = int32(-4)
		goto L1
	} else {
		goto L61
	}
L61:
	;
	base.MemoryFill(m, v288, int32(0), int32(101632))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 2864, 8))) = int64(1121501860592640)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 2856, 8))) = int64(268427264)
	v300 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 592, 8))) = v300
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 40, 8))) = v300
	v304 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 100863, 1))) = uint8(v304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 100852, 4))) = int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 100844, 4))) = int32(335593472)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 2872, 4))) = int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 2848, 8))) = int64(268434432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 101556, 4))) = v304
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 100836, 4))) = int32(1024)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 48, 8))) = int64(9223372036854775807)
	v320 = F__my_thread_var(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 101628, 4))) = int32(65536)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 584, 8))) = v300
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 101544, 4))) = v320 + int32(108)
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 20, 4))) = int32(8457541)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 8, 4))) = l1
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 12, 4))) = v333
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 352, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 2808, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 16, 4))) = v337
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v284
	F__ma_check_print_error(m, v288, int32(8519065), v19)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L2
	} else {
		goto L63
	}
L63:
	;
	goto L6
}
func F__ZN8ha_maria13idx_cond_pushEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 260, 4)))
	v10 = v7 + l1*int32(120)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v47
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
	v18 = v12 + int32(24)
	v19 = v11
	goto L5
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 4))) = l1
	v34 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 1))) = uint8(v34)
	v36 = int32(0)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v37 != l1 {
		v47 = v36
		goto L1
	} else {
		goto L9
	}
L5:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v20&int32(32) != 0 {
		v47 = l2
		goto L1
	} else {
		goto L7
	}
L6:
	;
	goto L4
L7:
	;
	v26 = v19 - int32(1)
	if v26 != 0 {
		v18 = v18 + int32(28)
		v19 = v26
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1192, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1188, 4))) = int32(929)
	v43 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1121, 1))) = uint8(v43)
	goto L10
L10:
	;
	v47 = v36
	goto L1
}
func F__ZN8ha_maria15find_unique_rowEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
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
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 852, 4)))
	m.T0[v13].(func(*base.Module, int32, int32))(m, l0, v11)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 19, 1))))
		if v20 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1124, 4)))
			v24 = v21 + l2*int32(12)
			v25 = F__ma_unique_hash(m, v24, l1)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v29 = F__ma_check_unique(m, v27, v24, l1, v25, int64(-1))
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return int32(0)
				} else {
					if v29 != 0 {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 712, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 112, 8))) = v32
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
						v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 112, 8)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 652, 4)))
						v38 = m.T0[v37].(func(*base.Module, int32, int32, int64) int32)(m, v35, l1, v36)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							if v38 != 0 {
								v77 = int32(-1)
							} else {
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1032, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1032, 4))) = v41 | int32(2)
								v77 = base.B2i32(v29 == int32(0))
							}
							m.G0 = v9 + int32(32)
							return v77
						}
					} else {
						v77 = base.B2i32(v29 == int32(0))
						m.G0 = v9 + int32(32)
						return v77
					}
				}
			}
		} else {
			v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1118, 1))))
			v52 = v50 | int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1118, 1))) = uint8(v52)
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 608, 4)))
			v58 = int64(0)
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1120, 4)))
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+l2*int32(116))), 112, 4)))
			v66 = m.T0[v65].(func(*base.Module, int32, int32, int32, int32, int32, int64, int64) int32)(m, v54, v9+int32(12), l2, v57, l1, v58, v58)
			mBase = m.M
			v67 = m.ExcPending
			if v67 != 0 {
				return int32(0)
			} else {
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
				v72 = F_maria_rkey(m, v68, l1, l2, v69, v70, int32(0))
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					v77 = base.B2i32(v72 != int32(0))
					m.G0 = v9 + int32(32)
					return v77
				}
			}
		}
	}
}
func F__ZN8ha_maria15index_next_sameEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int64
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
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
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int64
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v372 int32
	_ = v372
	var v379 int32
	_ = v379
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v410 int32
	_ = v410
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v545 int32
	_ = v545
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v628 int32
	_ = v628
	var v639 int32
	_ = v639
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v673 int32
	_ = v673
	var v684 int32
	_ = v684
	var v695 int32
	_ = v695
	var v718 int64
	_ = v718
	var v719 int64
	_ = v719
	var v721 int64
	_ = v721
	var v723 int64
	_ = v723
	var v726 int64
	_ = v726
	var v728 int64
	_ = v728
	var v730 int64
	_ = v730
	var v732 int64
	_ = v732
	var v754 int64
	_ = v754
	var v790 int64
	_ = v790
	var v826 int64
	_ = v826
	var v874 int64
	_ = v874
	var v875 int64
	_ = v875
	var v877 int64
	_ = v877
	var v879 int64
	_ = v879
	var v882 int64
	_ = v882
	var v884 int64
	_ = v884
	var v886 int64
	_ = v886
	var v888 int64
	_ = v888
	var v910 int64
	_ = v910
	var v946 int64
	_ = v946
	var v982 int64
	_ = v982
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1034 int32
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1042 int32
	_ = v1042
	var v1054 int32
	_ = v1054
	var v1066 int32
	_ = v1066
	var v1100 int64
	_ = v1100
	var v1101 int64
	_ = v1101
	var v1103 int64
	_ = v1103
	var v1105 int64
	_ = v1105
	var v1108 int64
	_ = v1108
	var v1110 int64
	_ = v1110
	var v1112 int64
	_ = v1112
	var v1114 int64
	_ = v1114
	var v1137 int64
	_ = v1137
	var v1174 int64
	_ = v1174
	var v1211 int64
	_ = v1211
	var v1295 int32
	_ = v1295
	var v1297 int32
	_ = v1297
	var v1300 int32
	_ = v1300
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1433 int64
	_ = v1433
	var v1435 int32
	_ = v1435
	var v1436 int32
	_ = v1436
	var v1438 int32
	_ = v1438
	var v1442 int32
	_ = v1442
	var v1445 int32
	_ = v1445
	var v1447 int32
	_ = v1447
	var v1451 int32
	_ = v1451
	var v1462 int32
	_ = v1462
	var v1466 int64
	_ = v1466
	var v1469 int32
	_ = v1469
	var v1472 int32
	_ = v1472
	var v1477 int32
	_ = v1477
	var v1478 int32
	_ = v1478
	var v1493 int32
	_ = v1493
	var v1497 int32
	_ = v1497
	var v1500 int32
	_ = v1500
	var v1503 int32
	_ = v1503
	var v1504 int32
	_ = v1504
	var v1507 int32
	_ = v1507
	var v1510 int32
	_ = v1510
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1517 int64
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1519 int32
	_ = v1519
	var v1524 int32
	_ = v1524
	var v1535 int32
	_ = v1535
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1542 int32
	_ = v1542
	var v1543 int32
	_ = v1543
	var v1544 int32
	_ = v1544
	var v1547 int32
	_ = v1547
	var v1548 int32
	_ = v1548
	var v1549 int32
	_ = v1549
	var v1551 int32
	_ = v1551
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1555 int32
	_ = v1555
	var v1556 int32
	_ = v1556
	var v1557 int32
	_ = v1557
	var v1560 int32
	_ = v1560
	var v1562 int32
	_ = v1562
	var v1563 int32
	_ = v1563
	var v1565 int32
	_ = v1565
	var v1568 int32
	_ = v1568
	var v1569 int32
	_ = v1569
	var v1571 int64
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1573 int32
	_ = v1573
	var v1577 int32
	_ = v1577
	var v1580 int32
	_ = v1580
	var v1583 int32
	_ = v1583
	var v1586 int32
	_ = v1586
	var v1601 int32
	_ = v1601
	var v1622 int32
	_ = v1622
	var v1626 int32
	_ = v1626
	var v1634 int32
	_ = v1634
	var v1635 int32
	_ = v1635
	var v1637 int32
	_ = v1637
	var v1647 int32
	_ = v1647
	var v1648 int32
	_ = v1648
	var v1649 int32
	_ = v1649
	var v1653 int32
	_ = v1653
	var v1656 int32
	_ = v1656
	var v1660 int32
	_ = v1660
	var v1662 int32
	_ = v1662
	var v1664 int32
	_ = v1664
	var v1670 int32
	_ = v1670
	var v1679 int32
	_ = v1679
	var v1680 int32
	_ = v1680
	var v1684 int32
	_ = v1684
	var v1685 int32
	_ = v1685
	var v1686 int32
	_ = v1686
	var v1689 int32
	_ = v1689
	var v1690 int32
	_ = v1690
	var v1693 int32
	_ = v1693
	var v1696 int32
	_ = v1696
	var v1701 int32
	_ = v1701
	var v1702 int32
	_ = v1702
	var v1706 int32
	_ = v1706
	var v1707 int32
	_ = v1707
	var v1709 int64
	_ = v1709
	var v1712 int32
	_ = v1712
	var v1715 int32
	_ = v1715
	var v1716 int32
	_ = v1716
	var v1717 int64
	_ = v1717
	var v1718 int32
	_ = v1718
	var v1719 int32
	_ = v1719
	var v1720 int32
	_ = v1720
	var v1721 int32
	_ = v1721
	var v1726 int32
	_ = v1726
	var v1729 int32
	_ = v1729
	var v1730 int32
	_ = v1730
	var v1736 int32
	_ = v1736
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 852, 4)))
	m.T0[v17].(func(*base.Module, int32, int32))(m, l0, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v37 = m.G0
	v39 = v37 - int32(16)
	m.G0 = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1040, 4)))
	if int32(0) <= v41 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return v1736
L5:
	;
	m.G0 = v39 + int32(16)
	if v1736 == int32(134) {
		goto L3
	} else {
		goto L463
	}
L6:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1084, 4)))
	goto L12
L7:
	;
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 112, 8)))
	if v44 != int64(-1) {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v48 = m.G1
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(368))), 0, 4)))
	goto L11
L10:
	;
	goto L9
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(124)
	v1736 = int32(124)
	goto L5
L12:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1120, 4)))
	v61 = v58 + v41*int32(116)
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 1539, 1))))
	if v62 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v64 = v61 + int32(4)
	v67 = F___pthread_rwlock_tryrdlock(m, v64)
	mBase = m.M
	if v67 != int32(10) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L16
L16:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 44, 1))))
	if v135 == int32(2) {
		goto L47
	} else {
		goto L48
	}
L17:
	;
	goto L16
L18:
	;
	goto L17
L19:
	;
	v72 = int32(-100)
	goto L20
L20:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v74 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v87 = F___pthread_rwlock_tryrdlock(m, v64)
	mBase = m.M
	if v87 != int32(10) {
		goto L18
	} else {
		goto L28
	}
L22:
	;
	goto L21
L23:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	if v77 != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v78 = base.AtomicFence(m)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v79 == int32(0) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	if v82 != 0 {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v83 = base.AtomicFence(m)
	v85 = v72 + int32(2)
	if v85 != 0 {
		v72 = v85
		goto L20
	} else {
		goto L27
	}
L27:
	;
	goto L22
L28:
	;
	goto L29
L29:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v94 = int32(2147483647)
	if v93&v94 != v94 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L18
L31:
	;
	v129 = F___pthread_rwlock_tryrdlock(m, v64)
	mBase = m.M
	if v129 == int32(10) {
		goto L29
	} else {
		goto L41
	}
L32:
	;
	goto L33
L33:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v105 = base.AtomicRmwCmpxchg32(m, v64, int32(4), v101, v101+int32(1))
	if v101 != v105 {
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v107 = int32(-1)
	v109 = base.AtomicRmwCmpxchg32(m, v64, int32(0), v93, v107)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
	v112 = F___timedwait(m, v64, v107)
	mBase = m.M
	goto L36
L35:
	;
	goto L34
L36:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v120 = base.AtomicRmwCmpxchg32(m, v64, int32(4), v116, v116-int32(1))
	if v116 != v120 {
		goto L36
	} else {
		goto L38
	}
L37:
	;
	if v112 == int32(0) {
		goto L31
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	if v112 != int32(27) {
		goto L18
	} else {
		goto L40
	}
L40:
	;
	goto L31
L41:
	;
	goto L30
L42:
	;
	v1634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v1635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1634)), 1539, 1))))
	if v1635 != 0 {
		goto L424
	} else {
		goto L425
	}
L43:
	;
	v1622 = int32(1)
	v1626 = int32(0)
	goto L42
L44:
	;
	v1622 = v1601
	v1626 = int32(1)
	goto L42
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1586)), 0, 4))) = int32(137)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 112, 8))) = int64(-1)
	v1622 = v1583
	v1626 = int32(1)
	goto L42
L46:
	;
	v1577 = m.G1
	v1580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1577+int32(368))), 0, 4)))
	goto L423
L47:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1060, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138<<(uint(int32(2))%32))), 18543120, 4)))
	v142 = m.G0
	v144 = v142 - int32(32)
	m.G0 = v144
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1032, 1))))
	if v147&int32(8) != 0 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L49
L49:
	;
	v1497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1033, 1))))
	if v1497&int32(16) != 0 {
		goto L397
	} else {
		goto L398
	}
L50:
	;
	m.G0 = v144 + int32(32)
	if v1493 != 0 {
		goto L46
	} else {
		goto L396
	}
L51:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 260, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 356, 4)))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 45, 1))))
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v152<<(uint(int32(3))%32))), 0, 8)))
	if v156 == int64(-1) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 1120, 4)))
	v184 = v181 + v41*int32(116)
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1117, 1))))
	if v185 != 0 {
		v1451 = v146
		goto L62
	} else {
		goto L63
	}
L54:
	;
	v159 = m.G1
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(368))), 0, 4)))
	goto L57
L55:
	;
	goto L56
L56:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 364, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 360, 4)))
	v168 = v166 + v167
	if v168 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = int32(137)
	v1493 = int32(-1)
	goto L50
L58:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 612, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 352, 4)))
	base.MemoryCopy(m, v169, v170, v168)
	goto L60
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1180, 4))) = int32(-1)
	v174 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1117, 1))) = uint8(v174)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 360, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1044, 4))) = v176
	v179 = F_maria_rtree_find_req(m, v36, v151, v156, int32(0))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L1
	} else {
		goto L61
	}
L61:
	;
	v1493 = v179
	goto L50
L62:
	;
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1451)), 260, 4)))
	v1466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1462+v41<<(uint(int32(3))%32))), 0, 8)))
	if v1466 == int64(-1) {
		goto L391
	} else {
		goto L392
	}
L63:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 624, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 628, 4)))
	if base.Ui32(v187) <= base.Ui32(v186) {
		v1451 = v146
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v194 = v186
	goto L65
L65:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 72, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 612, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1044, 4)))
	if v205 <= int32(0) {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v1447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v1451 = v1447
	goto L62
L67:
	;
	v1421 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 50, 2))))
	v1422 = v194 + v1421
	if v1420 == int32(0) {
		goto L381
	} else {
		goto L382
	}
L68:
	;
	goto L67
L69:
	;
	v1420 = int32(0)
	goto L68
L70:
	;
	v248 = v203
	v249 = v204
	v250 = v194
	v251 = v205
	goto L71
L71:
	;
	v282 = int32(1)
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(20))), 0, 1))))
	switch v285 {
	case 0:
		goto L73
	default:
		v1420 = v282
		goto L68
	case 2:
		goto L85
	case 3:
		goto L84
	case 4:
		goto L80
	case 5:
		goto L76
	case 6:
		goto L75
	case 8:
		goto L83
	case 9:
		goto L79
	case 10:
		goto L78
	case 11:
		goto L77
	case 12:
		goto L82
	case 13:
		goto L81
	case 14:
		goto L86
	}
L72:
	;
	goto L69
L73:
	;
	goto L72
L74:
	;
	v1295 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248+int32(16))), 0, 2))))
	v1297 = v1295 << (uint(int32(1)) % 32)
	v1300 = v251 - v1297
	if int32(0) < v1300 {
		v248 = v248 + int32(48)
		v249 = v249 + v1297
		v250 = v250 + v1297
		v251 = v1300
		goto L71
	} else {
		goto L373
	}
L75:
	;
	v1100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 8, 8)))
	v1101 = int64(56)
	v1103 = int64(65280)
	v1105 = int64(40)
	v1108 = int64(16711680)
	v1110 = int64(24)
	v1112 = int64(4278190080)
	v1114 = int64(8)
	v1137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 8)))
	v1174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 8)))
	v1211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 8)))
	goto L350
L76:
	;
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	v1031 = int32(16)
	v1034 = int32(-16711936)
	v1036 = int32(8)
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4)))
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	goto L327
L77:
	;
	v874 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 8, 8)))
	v875 = int64(56)
	v877 = int64(65280)
	v879 = int64(40)
	v882 = int64(16711680)
	v884 = int64(24)
	v886 = int64(4278190080)
	v888 = int64(8)
	v910 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 8)))
	v946 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 8)))
	v982 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 8)))
	goto L304
L78:
	;
	v718 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 8, 8)))
	v719 = int64(56)
	v721 = int64(65280)
	v723 = int64(40)
	v726 = int64(16711680)
	v728 = int64(24)
	v730 = int64(4278190080)
	v732 = int64(8)
	v754 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 8)))
	v790 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 8)))
	v826 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 8)))
	goto L281
L79:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	v663 = int32(16)
	v666 = int32(-16711936)
	v668 = int32(8)
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4)))
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	goto L258
L80:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	v607 = int32(16)
	v610 = int32(-16711936)
	v612 = int32(8)
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4)))
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	goto L235
L81:
	;
	v558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 5, 1))))
	v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 1))))
	v560 = int32(8)
	v563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 3, 1))))
	v564 = int32(16)
	v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 5, 1))))
	v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 1))))
	v572 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 3, 1))))
	v576 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 2, 1))))
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 1, 1))))
	v581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))))
	v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 2, 1))))
	v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1, 1))))
	v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))))
	goto L212
L82:
	;
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 1, 1))))
	v476 = v474 << (uint(int32(8)) % 32)
	v477 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))))
	v481 = v477 & int32(255) << (uint(int32(16)) % 32)
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 2, 1))))
	if v477 < int32(0) {
		goto L177
	} else {
		goto L178
	}
L83:
	;
	v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 2, 2))))
	v399 = int32(8)
	v404 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 2, 2))))
	v410 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 2))))
	v416 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 2))))
	goto L154
L84:
	;
	v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 2, 2))))
	v359 = int32(8)
	v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 2, 2))))
	v372 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 2))))
	v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 2))))
	goto L131
L85:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))))
	v306 = int32(1)
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))))
	goto L109
L86:
	;
	v286 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))))
	v287 = int32(1)
	v290 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))))
	goto L87
L87:
	;
	if base.I32_extend8_s(v290+v287) < v286 {
		v1420 = v282
		goto L68
	} else {
		goto L90
	}
L90:
	;
	if v290 <= base.I32_extend8_s(v286+v287) {
		goto L74
	} else {
		goto L91
	}
L91:
	;
	v1420 = v282
	goto L68
L109:
	;
	v311 = int32(255)
	if base.Ui32((v308+v306)&v311) < base.Ui32(v305&v311) {
		v1420 = v282
		goto L68
	} else {
		goto L112
	}
L112:
	;
	v316 = int32(255)
	if base.Ui32(v308&v316) <= base.Ui32((v305+v306)&v316) {
		goto L74
	} else {
		goto L113
	}
L113:
	;
	v1420 = v282
	goto L68
L131:
	;
	if base.I32_extend16_s(v358<<(uint(v359)%32)|int32(base.Ui32(v358)>>(uint(v359)%32))) < base.I32_extend16_s(v379<<(uint(v359)%32)|int32(base.Ui32(v379)>>(uint(v359)%32))) {
		v1420 = v282
		goto L68
	} else {
		goto L134
	}
L134:
	;
	if base.I32_extend16_s(v372<<(uint(v359)%32)|int32(base.Ui32(v372)>>(uint(v359)%32))) <= base.I32_extend16_s(v365<<(uint(v359)%32)|int32(base.Ui32(v365)>>(uint(v359)%32))) {
		goto L74
	} else {
		goto L135
	}
L135:
	;
	v1420 = v282
	goto L68
L154:
	;
	v422 = int32(65535)
	if base.Ui32((v398<<(uint(v399)%32)|int32(base.Ui32(v398)>>(uint(v399)%32)))&v422) < base.Ui32((v416<<(uint(v399)%32)|int32(base.Ui32(v416)>>(uint(v399)%32)))&v422) {
		v1420 = v282
		goto L68
	} else {
		goto L157
	}
L157:
	;
	v427 = int32(65535)
	if base.Ui32((v410<<(uint(v399)%32)|int32(base.Ui32(v410)>>(uint(v399)%32)))&v427) <= base.Ui32((v404<<(uint(v399)%32)|int32(base.Ui32(v404)>>(uint(v399)%32)))&v427) {
		goto L74
	} else {
		goto L158
	}
L158:
	;
	v1420 = v282
	goto L68
L177:
	;
	v491 = v476 | v482 | v481 | int32(-16777216)
	goto L179
L178:
	;
	v491 = v482 | v481 | v476
	goto L179
L179:
	;
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 1, 1))))
	v494 = v492 << (uint(int32(8)) % 32)
	v495 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))))
	v499 = v495 & int32(255) << (uint(int32(16)) % 32)
	v500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 2, 1))))
	if v495 < int32(0) {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v509 = v494 | v500 | v499 | int32(-16777216)
	goto L182
L181:
	;
	v509 = v500 | v499 | v494
	goto L182
L182:
	;
	v510 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 1))))
	v512 = v510 << (uint(int32(8)) % 32)
	v513 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 3, 1))))
	v517 = v513 & int32(255) << (uint(int32(16)) % 32)
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 5, 1))))
	if v513 < int32(0) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v527 = v512 | v518 | v517 | int32(-16777216)
	goto L185
L184:
	;
	v527 = v518 | v517 | v512
	goto L185
L185:
	;
	v528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 1))))
	v530 = v528 << (uint(int32(8)) % 32)
	v531 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 3, 1))))
	v535 = v531 & int32(255) << (uint(int32(16)) % 32)
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 5, 1))))
	if v531 < int32(0) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v545 = v530 | v536 | v535 | int32(-16777216)
	goto L188
L187:
	;
	v545 = v536 | v535 | v530
	goto L188
L188:
	;
	goto L189
L189:
	;
	if v545 < v491 {
		v1420 = v282
		goto L68
	} else {
		goto L192
	}
L192:
	;
	if v509 <= v527 {
		goto L74
	} else {
		goto L193
	}
L193:
	;
	v1420 = v282
	goto L68
L212:
	;
	if base.Ui32(v558|v559<<(uint(v560)%32)|v563<<(uint(v564)%32)) < base.Ui32(v585|v586<<(uint(v560)%32)|v590<<(uint(v564)%32)) {
		v1420 = v282
		goto L68
	} else {
		goto L215
	}
L215:
	;
	if base.Ui32(v576|v577<<(uint(v560)%32)|v581<<(uint(v564)%32)) <= base.Ui32(v567|v568<<(uint(v560)%32)|v572<<(uint(v564)%32)) {
		goto L74
	} else {
		goto L216
	}
L216:
	;
	v1420 = v282
	goto L68
L235:
	;
	if int32(base.Ui32((v606^base.I32_rotr(v606, v607))&v610)>>(uint(v612)%32))^base.I32_rotr(v606, v612) < int32(base.Ui32((v639^base.I32_rotr(v639, v607))&v610)>>(uint(v612)%32))^base.I32_rotr(v639, v612) {
		v1420 = v282
		goto L68
	} else {
		goto L238
	}
L238:
	;
	if int32(base.Ui32((v628^base.I32_rotr(v628, v607))&v610)>>(uint(v612)%32))^base.I32_rotr(v628, v612) <= int32(base.Ui32((v617^base.I32_rotr(v617, v607))&v610)>>(uint(v612)%32))^base.I32_rotr(v617, v612) {
		goto L74
	} else {
		goto L239
	}
L239:
	;
	v1420 = v282
	goto L68
L258:
	;
	if base.Ui32(int32(base.Ui32((v662^base.I32_rotr(v662, v663))&v666)>>(uint(v668)%32))^base.I32_rotr(v662, v668)) < base.Ui32(int32(base.Ui32((v695^base.I32_rotr(v695, v663))&v666)>>(uint(v668)%32))^base.I32_rotr(v695, v668)) {
		v1420 = v282
		goto L68
	} else {
		goto L261
	}
L261:
	;
	if base.Ui32(int32(base.Ui32((v684^base.I32_rotr(v684, v663))&v666)>>(uint(v668)%32))^base.I32_rotr(v684, v668)) <= base.Ui32(int32(base.Ui32((v673^base.I32_rotr(v673, v663))&v666)>>(uint(v668)%32))^base.I32_rotr(v673, v668)) {
		goto L74
	} else {
		goto L262
	}
L262:
	;
	v1420 = v282
	goto L68
L281:
	;
	if v718<<(uint(v719)%64)|v718&v721<<(uint(v723)%64)|(v718&v726<<(uint(v728)%64)|v718&v730<<(uint(v732)%64))|(int64(base.Ui64(v718)>>(uint(v732)%64))&v730|int64(base.Ui64(v718)>>(uint(v728)%64))&v726|(int64(base.Ui64(v718)>>(uint(v723)%64))&v721|int64(base.Ui64(v718)>>(uint(v719)%64)))) < v826<<(uint(v719)%64)|v826&v721<<(uint(v723)%64)|(v826&v726<<(uint(v728)%64)|v826&v730<<(uint(v732)%64))|(int64(base.Ui64(v826)>>(uint(v732)%64))&v730|int64(base.Ui64(v826)>>(uint(v728)%64))&v726|(int64(base.Ui64(v826)>>(uint(v723)%64))&v721|int64(base.Ui64(v826)>>(uint(v719)%64)))) {
		v1420 = v282
		goto L68
	} else {
		goto L284
	}
L284:
	;
	if v790<<(uint(v719)%64)|v790&v721<<(uint(v723)%64)|(v790&v726<<(uint(v728)%64)|v790&v730<<(uint(v732)%64))|(int64(base.Ui64(v790)>>(uint(v732)%64))&v730|int64(base.Ui64(v790)>>(uint(v728)%64))&v726|(int64(base.Ui64(v790)>>(uint(v723)%64))&v721|int64(base.Ui64(v790)>>(uint(v719)%64)))) <= v754<<(uint(v719)%64)|v754&v721<<(uint(v723)%64)|(v754&v726<<(uint(v728)%64)|v754&v730<<(uint(v732)%64))|(int64(base.Ui64(v754)>>(uint(v732)%64))&v730|int64(base.Ui64(v754)>>(uint(v728)%64))&v726|(int64(base.Ui64(v754)>>(uint(v723)%64))&v721|int64(base.Ui64(v754)>>(uint(v719)%64)))) {
		goto L74
	} else {
		goto L285
	}
L285:
	;
	v1420 = v282
	goto L68
L304:
	;
	if base.Ui64(v874<<(uint(v875)%64)|v874&v877<<(uint(v879)%64)|(v874&v882<<(uint(v884)%64)|v874&v886<<(uint(v888)%64))|(int64(base.Ui64(v874)>>(uint(v888)%64))&v886|int64(base.Ui64(v874)>>(uint(v884)%64))&v882|(int64(base.Ui64(v874)>>(uint(v879)%64))&v877|int64(base.Ui64(v874)>>(uint(v875)%64))))) < base.Ui64(v982<<(uint(v875)%64)|v982&v877<<(uint(v879)%64)|(v982&v882<<(uint(v884)%64)|v982&v886<<(uint(v888)%64))|(int64(base.Ui64(v982)>>(uint(v888)%64))&v886|int64(base.Ui64(v982)>>(uint(v884)%64))&v882|(int64(base.Ui64(v982)>>(uint(v879)%64))&v877|int64(base.Ui64(v982)>>(uint(v875)%64))))) {
		v1420 = v282
		goto L68
	} else {
		goto L307
	}
L307:
	;
	if base.Ui64(v946<<(uint(v875)%64)|v946&v877<<(uint(v879)%64)|(v946&v882<<(uint(v884)%64)|v946&v886<<(uint(v888)%64))|(int64(base.Ui64(v946)>>(uint(v888)%64))&v886|int64(base.Ui64(v946)>>(uint(v884)%64))&v882|(int64(base.Ui64(v946)>>(uint(v879)%64))&v877|int64(base.Ui64(v946)>>(uint(v875)%64))))) <= base.Ui64(v910<<(uint(v875)%64)|v910&v877<<(uint(v879)%64)|(v910&v882<<(uint(v884)%64)|v910&v886<<(uint(v888)%64))|(int64(base.Ui64(v910)>>(uint(v888)%64))&v886|int64(base.Ui64(v910)>>(uint(v884)%64))&v882|(int64(base.Ui64(v910)>>(uint(v879)%64))&v877|int64(base.Ui64(v910)>>(uint(v875)%64))))) {
		goto L74
	} else {
		goto L308
	}
L308:
	;
	v1420 = v282
	goto L68
L327:
	;
	if base.F32_lt(base.F32_reinterpret_i32(int32(base.Ui32((v1030^base.I32_rotr(v1030, v1031))&v1034)>>(uint(v1036)%32))^base.I32_rotr(v1030, v1036)), base.F32_reinterpret_i32(int32(base.Ui32((v1066^base.I32_rotr(v1066, v1031))&v1034)>>(uint(v1036)%32))^base.I32_rotr(v1066, v1036))) != 0 {
		v1420 = v282
		goto L68
	} else {
		goto L330
	}
L330:
	;
	if base.F32_lt(base.F32_reinterpret_i32(int32(base.Ui32((v1042^base.I32_rotr(v1042, v1031))&v1034)>>(uint(v1036)%32))^base.I32_rotr(v1042, v1036)), base.F32_reinterpret_i32(int32(base.Ui32((v1054^base.I32_rotr(v1054, v1031))&v1034)>>(uint(v1036)%32))^base.I32_rotr(v1054, v1036))) == int32(0) {
		goto L74
	} else {
		goto L331
	}
L331:
	;
	v1420 = v282
	goto L68
L350:
	;
	if base.F64_lt(base.F64_reinterpret_i64(v1100<<(uint(v1101)%64)|v1100&v1103<<(uint(v1105)%64)|(v1100&v1108<<(uint(v1110)%64)|v1100&v1112<<(uint(v1114)%64))|(int64(base.Ui64(v1100)>>(uint(v1114)%64))&v1112|int64(base.Ui64(v1100)>>(uint(v1110)%64))&v1108|(int64(base.Ui64(v1100)>>(uint(v1105)%64))&v1103|int64(base.Ui64(v1100)>>(uint(v1101)%64))))), base.F64_reinterpret_i64(v1211<<(uint(v1101)%64)|v1211&v1103<<(uint(v1105)%64)|(v1211&v1108<<(uint(v1110)%64)|v1211&v1112<<(uint(v1114)%64))|(int64(base.Ui64(v1211)>>(uint(v1114)%64))&v1112|int64(base.Ui64(v1211)>>(uint(v1110)%64))&v1108|(int64(base.Ui64(v1211)>>(uint(v1105)%64))&v1103|int64(base.Ui64(v1211)>>(uint(v1101)%64)))))) != 0 {
		v1420 = v282
		goto L68
	} else {
		goto L353
	}
L353:
	;
	if base.F64_lt(base.F64_reinterpret_i64(v1137<<(uint(v1101)%64)|v1137&v1103<<(uint(v1105)%64)|(v1137&v1108<<(uint(v1110)%64)|v1137&v1112<<(uint(v1114)%64))|(int64(base.Ui64(v1137)>>(uint(v1114)%64))&v1112|int64(base.Ui64(v1137)>>(uint(v1110)%64))&v1108|(int64(base.Ui64(v1137)>>(uint(v1105)%64))&v1103|int64(base.Ui64(v1137)>>(uint(v1101)%64))))), base.F64_reinterpret_i64(v1174<<(uint(v1101)%64)|v1174&v1103<<(uint(v1105)%64)|(v1174&v1108<<(uint(v1110)%64)|v1174&v1112<<(uint(v1114)%64))|(int64(base.Ui64(v1174)>>(uint(v1114)%64))&v1112|int64(base.Ui64(v1174)>>(uint(v1110)%64))&v1108|(int64(base.Ui64(v1174)>>(uint(v1105)%64))&v1103|int64(base.Ui64(v1174)>>(uint(v1101)%64)))))) == int32(0) {
		goto L74
	} else {
		goto L354
	}
L354:
	;
	v1420 = v282
	goto L68
L373:
	;
	goto L69
L381:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 4))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 4))) = v184
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v1428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 884, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 20, 4))) = v1421 - v1428
	v1433 = F__ma_row_pos_from_key(m, v144+int32(12))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 112, 8))) = v1433
	v1435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 360, 4)))
	if v1435 != 0 {
		goto L384
	} else {
		goto L385
	}
L382:
	;
	goto L383
L383:
	;
	v1445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 628, 4)))
	if base.Ui32(v1422) < base.Ui32(v1445) {
		v194 = v1422
		goto L65
	} else {
		goto L390
	}
L384:
	;
	v1436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 352, 4)))
	base.MemoryCopy(m, v1436, v194, v1435)
	goto L386
L385:
	;
	goto L386
L386:
	;
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 628, 4)))
	if base.Ui32(v1422) < base.Ui32(v1438) {
		goto L387
	} else {
		goto L388
	}
L387:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 624, 4))) = v1422
	v1493 = int32(0)
	goto L50
L388:
	;
	goto L389
L389:
	;
	v1442 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1117, 1))) = uint8(v1442)
	v1493 = int32(0)
	goto L50
L390:
	;
	goto L66
L391:
	;
	v1469 = m.G1
	v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469+int32(368))), 0, 4)))
	goto L394
L392:
	;
	goto L393
L393:
	;
	v1477 = F_maria_rtree_find_req(m, v36, v184, v1466, int32(0))
	mBase = m.M
	v1478 = m.ExcPending
	if v1478 != 0 {
		goto L1
	} else {
		goto L395
	}
L394:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1472)), 0, 4))) = int32(137)
	v1493 = int32(-1)
	goto L50
L395:
	;
	v1493 = v1477
	goto L50
L396:
	;
	goto L43
L397:
	;
	v1507 = int32(1)
	v1510 = v36 + int32(352)
	v1513 = v41 << (uint(int32(3)) % 32)
	v1514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1514)), 260, 4)))
	v1517 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1513+v1515)), 0, 8)))
	v1518 = F__ma_search_next(m, v36, v1510, int32(8), v1517)
	mBase = m.M
	v1519 = m.ExcPending
	if v1519 != 0 {
		goto L1
	} else {
		goto L400
	}
L398:
	;
	v1500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1044, 4)))
	if v1500 == int32(0) {
		goto L397
	} else {
		goto L399
	}
L399:
	;
	v1503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 608, 4)))
	v1504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 352, 4)))
	base.MemoryCopy(m, v1503, v1504, v1500)
	goto L397
L400:
	;
	if v1518 != 0 {
		v1622 = v1507
		v1626 = v1507
		goto L42
	} else {
		goto L401
	}
L401:
	;
	v1524 = int32(1)
	goto L402
L402:
	;
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 72, 4)))
	v1536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 352, 4)))
	v1537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 608, 4)))
	v1538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1044, 4)))
	v1542 = F_ha_key_cmp(m, v1535, v1536, v1537, v1538, int32(1), v39+int32(8))
	mBase = m.M
	v1543 = m.ExcPending
	if v1543 != 0 {
		goto L1
	} else {
		goto L404
	}
L403:
	;
	v1601 = v1565
	goto L44
L404:
	;
	if v1542 != 0 {
		goto L405
	} else {
		goto L406
	}
L405:
	;
	v1544 = m.G1
	v1547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544+int32(368))), 0, 4)))
	goto L408
L406:
	;
	goto L407
L407:
	;
	v1548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 624, 4)))
	v1549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 628, 4)))
	if base.Ui32(v1549) <= base.Ui32(v1548) {
		goto L409
	} else {
		goto L410
	}
L408:
	;
	v1583 = v1524
	v1586 = v1547
	goto L45
L409:
	;
	v1551 = F_ma_yield_and_check_if_killed(m, v36, v41)
	mBase = m.M
	v1552 = m.ExcPending
	if v1552 != 0 {
		goto L1
	} else {
		goto L412
	}
L410:
	;
	goto L411
L411:
	;
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v1554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 1312, 4)))
	v1555 = m.T0[v1554].(func(*base.Module, int32) int32)(m, v36)
	mBase = m.M
	v1556 = m.ExcPending
	if v1556 != 0 {
		goto L1
	} else {
		goto L414
	}
L412:
	;
	if v1551 != 0 {
		v1601 = v1524
		goto L44
	} else {
		goto L413
	}
L413:
	;
	goto L411
L414:
	;
	if v1555 != 0 {
		goto L415
	} else {
		goto L416
	}
L415:
	;
	v1557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1121, 1))))
	if v1557 == int32(0) {
		goto L43
	} else {
		goto L418
	}
L416:
	;
	v1565 = v1524
	goto L417
L417:
	;
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v1569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1568)), 260, 4)))
	v1571 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1569+v1513)), 0, 8)))
	v1572 = F__ma_search_next(m, v36, v1510, int32(8), v1571)
	mBase = m.M
	v1573 = m.ExcPending
	if v1573 != 0 {
		goto L1
	} else {
		goto L421
	}
L418:
	;
	v1560 = int32(0)
	v1562 = F_ma_check_index_cond_real(m, v36, v41, l1)
	mBase = m.M
	v1563 = m.ExcPending
	if v1563 != 0 {
		goto L1
	} else {
		goto L419
	}
L419:
	;
	if v1562 != 0 {
		v1622 = v1562
		v1626 = v1560
		goto L42
	} else {
		goto L420
	}
L420:
	;
	v1565 = v1560
	goto L417
L421:
	;
	if v1572 == int32(0) {
		v1524 = v1565
		goto L402
	} else {
		goto L422
	}
L422:
	;
	goto L403
L423:
	;
	v1583 = int32(1)
	v1586 = v1580
	goto L45
L424:
	;
	v1637 = v61 + int32(4)
	goto L428
L425:
	;
	goto L426
L426:
	;
	v1670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1032, 4))) = v1670&int32(1025) | int32(4112)
	if base.B2i32(v1622 != int32(1))|v1626 != 0 {
		goto L441
	} else {
		goto L442
	}
L427:
	;
	goto L426
L428:
	;
	v1647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1637)), 4, 4)))
	v1648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1637)), 0, 4)))
	v1649 = int32(1)
	v1653 = v1648 & int32(2147483647)
	if v1653 != v1649 {
		goto L430
	} else {
		goto L431
	}
L429:
	;
	if v1660 != 0 {
		goto L437
	} else {
		goto L438
	}
L430:
	;
	v1656 = v1648 - v1649
	goto L432
L431:
	;
	v1656 = int32(0)
	goto L432
L432:
	;
	if v1653 != int32(2147483647) {
		goto L433
	} else {
		goto L434
	}
L433:
	;
	v1660 = v1656
	goto L435
L434:
	;
	v1660 = int32(0)
	goto L435
L435:
	;
	v1662 = base.AtomicRmwCmpxchg32(m, v1637, int32(0), v1648, v1660)
	if v1662 != v1648 {
		goto L428
	} else {
		goto L436
	}
L436:
	;
	goto L429
L437:
	;
	goto L427
L438:
	;
	v1664 = int32(0)
	if base.B2i32(v1647 == v1664)&base.B2i32(v1664 <= v1648) != 0 {
		goto L437
	} else {
		goto L439
	}
L439:
	;
	F___wasilibc_futex_wake_wasix(m, v1637, v1653)
	mBase = m.M
	goto L437
L440:
	;
	v1726 = m.G1
	v1729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1726+int32(368))), 0, 4)))
	goto L462
L441:
	;
	v1679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v1680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1679)), 1460, 4)))
	if v1680 == int32(0) {
		goto L444
	} else {
		goto L445
	}
L442:
	;
	goto L443
L443:
	;
	if l1 == int32(0) {
		goto L451
	} else {
		goto L452
	}
L444:
	;
	v1684 = F__ma_writeinfo(m, v36, int32(0))
	mBase = m.M
	v1685 = m.ExcPending
	if v1685 != 0 {
		goto L1
	} else {
		goto L447
	}
L445:
	;
	goto L446
L446:
	;
	v1686 = m.G1
	v1689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1686+int32(368))), 0, 4)))
	goto L448
L447:
	;
	goto L446
L448:
	;
	v1690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1689)), 0, 4)))
	if v1690 != int32(120) {
		goto L440
	} else {
		goto L449
	}
L449:
	;
	v1693 = m.G1
	v1696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1693+int32(368))), 0, 4)))
	goto L450
L450:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1696)), 0, 4))) = int32(137)
	goto L440
L451:
	;
	v1701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v1702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1701)), 1460, 4)))
	if v1702 == int32(0) {
		goto L454
	} else {
		goto L455
	}
L452:
	;
	goto L453
L453:
	;
	v1717 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 112, 8)))
	v1718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 652, 4)))
	v1719 = m.T0[v1718].(func(*base.Module, int32, int32, int64) int32)(m, v36, l1, v1717)
	mBase = m.M
	v1720 = m.ExcPending
	if v1720 != 0 {
		goto L1
	} else {
		goto L460
	}
L454:
	;
	v1706 = F__ma_writeinfo(m, v36, int32(0))
	mBase = m.M
	v1707 = m.ExcPending
	if v1707 != 0 {
		goto L1
	} else {
		goto L457
	}
L455:
	;
	goto L456
L456:
	;
	v1709 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 112, 8)))
	if v1709 != int64(-1) {
		v1736 = int32(0)
		goto L5
	} else {
		goto L458
	}
L457:
	;
	goto L456
L458:
	;
	v1712 = m.G1
	v1715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1712+int32(368))), 0, 4)))
	goto L459
L459:
	;
	v1716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1715)), 0, 4)))
	v1736 = v1716
	goto L5
L460:
	;
	if v1719 != 0 {
		goto L440
	} else {
		goto L461
	}
L461:
	;
	v1721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1032, 4))) = v1721 | int32(2)
	v1736 = int32(0)
	goto L5
L462:
	;
	v1730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1729)), 0, 4)))
	v1736 = v1730
	goto L5
L463:
	;
	goto L4
}
func F__ZN8ha_maria21multi_range_read_infoEjjjjPjS0_P13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = l0
	v14 = F__ZN10DsMrr_impl10dsmrr_infoEjjjjPjS0_P13Cost_estimate(m, l0+int32(1280), l1, l2, l3, l5, l6, l7)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int64(0)
	} else {
		return v14
	}
}
func F__ZN8ha_maria22update_optimizer_costsEP15OPTIMIZER_COSTS(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1480, 4)))
	if v5 != int32(3) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = int64(4562322844880790397)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = int64(4544316775076257693)
	} else {
	}
	return
}
func F__ZN8ha_maria26register_query_cache_tableEP3THDPKcjPPFcS1_S3_jPyES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	v7 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = int64(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1543, 1))))
	if v13 == v7 {
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1540, 1))))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
		v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 8)))
		v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 8)))
		return base.B2i32(v24 == int32(0)) | base.B2i32(v28 == v29)
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1544, 1))))
		if v16 == int32(0) {
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1540, 1))))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
			v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 8)))
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 8)))
			return base.B2i32(v24 == int32(0)) | base.B2i32(v28 == v29)
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
			v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8)))
			v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 232, 8)))
			return base.B2i32(base.Ui64(v21) <= base.Ui64(v20))
		}
	}
}
func F__ZN8ha_maria27multi_range_read_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int64 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = l0
	v15 = F__ZN10DsMrr_impl16dsmrr_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate(m, l0+int32(1280), l1, l2, l3, l5, l6, l7, l8)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int64(0)
	} else {
		return v15
	}
}
func F__ZN8ha_maria6repairEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v36 int64
	_ = v36
	var v40 int32
	_ = v40
	var v56 int32
	_ = v56
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int64
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v142 int64
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int64
	_ = v146
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v183, v183__h uint64
	_, _ = v183, v183__h
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int64
	_ = v214
	var v215 int64
	_ = v215
	var v227 int32
	_ = v227
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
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
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int64
	_ = v279
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v326 int32
	_ = v326
	v12 = m.G0
	v14 = v12 - int32(96)
	m.G0 = v14
	v16 = int32(-4)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v19 = F_alloc_root(m, v17, int32(101632))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(96)
	return v326
L2:
	;
	return int32(0)
L3:
	;
	if v19 == int32(0) {
		v326 = v16
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if v25 == int32(0) {
		v326 = v16
		goto L1
	} else {
		goto L5
	}
L5:
	;
	base.MemoryFill(m, v19, int32(0), int32(101632))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2864, 8))) = int64(1121501860592640)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2856, 8))) = int64(268427264)
	v36 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 592, 8))) = v36
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 8))) = v36
	v40 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100863, 1))) = uint8(v40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100852, 4))) = int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100844, 4))) = int32(335593472)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2872, 4))) = int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2848, 8))) = int64(268434432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 101556, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100836, 4))) = int32(1024)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 8))) = int64(9223372036854775807)
	v56 = F__my_thread_var(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 101628, 4))) = int32(65536)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 584, 8))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 101544, 4))) = v56 + int32(108)
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = int32(8526354)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = l1
	v67 = int32(0)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1036, 4))) = v67
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 336, 4)))
	if v73&int32(2566) == int32(512) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v80
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 168, 4)))
	if v83 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v121&int32(512) != 0 {
		goto L26
	} else {
		goto L27
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v109
	v113 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2808, 8))) = v113
	F__ma_check_print_info(m, v19, int32(8646325), int32(0))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L2
	} else {
		goto L24
	}
L11:
	;
	v109 = int32(8951523)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 172, 4)))
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 184, 1))))
	if v88 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v87)), 0, 1))))
	if v92 == int32(0) {
		v109 = v83
		goto L10
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v96 = v82 + int32(168)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 176, 4)))
	if base.Ui32(v97) <= base.Ui32(v87) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L16
L18:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v109 = v108
	goto L10
L19:
	;
	v101 = F__ZN13Binary_string11realloc_rawEm(m, v96, v87+int32(1))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L2
	} else {
		goto L22
	}
L20:
	;
	v104 = v83
	goto L21
L21:
	;
	v106 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v87)), 0, 1))) = uint8(v106)
	goto L18
L22:
	;
	if v101 != 0 {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v104 = v103
	goto L21
L24:
	;
	v119 = F__ZN8ha_maria8zerofillEP3THDP15st_ha_check_opt(m, l0, l1, l2)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L2
	} else {
		goto L25
	}
L25:
	;
	v326 = v119
	goto L1
L26:
	;
	v128 = int32(131072)
	goto L28
L27:
	;
	v128 = int32(262144)
	goto L28
L28:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2808, 8))) = base.I64_extend_i32_u(v121&int32(-4196873) | v128 | int32(4196360))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543572, 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543608, 0, 4)))
	v138 = m.T0[v137].(func(*base.Module, int32, int32) int32)(m, l1, v135)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L2
	} else {
		goto L29
	}
L29:
	;
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2848, 8))) = v140
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2880, 8))) = v142
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 16, 4)))
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8)))
	if l1 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
	if v161 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	v153 = F__current_thd(m)
	mBase = m.M
	v154 = v153
	goto L33
L32:
	;
	v154 = l1
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 7168, 4))) = int32(0)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 7164, 4))) = int32(8645344)
	goto L30
L34:
	;
	v191 = F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb(m, l0, l1, v19, int32(0))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L2
	} else {
		goto L42
	}
L35:
	;
	v164 = int32(0)
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7196, 1))))
	if v165&int32(1) == v164 {
		v177 = v164
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	goto L34
L38:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7496, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7484, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7481, 1))) = uint8(v177)
	v183, v183__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l1, int32(7504), v183, v183__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7488, 4))) = int32(1)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = v187
	goto L37
L39:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7480, 1))))
	if v171 != int32(1) {
		v177 = int32(0)
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	v177 = base.B2i32(v174 == int32(0))
	goto L38
L41:
	;
	v274 = F__ZN8ha_maria15implicit_commitEP3THDb(m, l1, int32(1))
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L2
	} else {
		goto L61
	}
L42:
	;
	if v191 == int32(0) {
		v265 = v67
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100864, 1))))
	if v195 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v265 = v191
	goto L41
L45:
	;
	goto L46
L46:
	;
	v203 = v191
	goto L47
L47:
	;
	v209 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100864, 1))) = uint8(v209)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 16, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8))) = v146
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2808, 8)))
	v215 = int64(1081344)
	if v214&v215 == v215 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v265 = v256
	goto L41
L49:
	;
	v254 = int32(0)
	v256 = F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb(m, l0, l1, v19, v254)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L2
	} else {
		goto L57
	}
L50:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2808, 8))) = v214&int64(4291788799) | int64(2097152)
	F__ma_check_print_info(m, v19, int32(8582334), int32(0))
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L2
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2808, 8))) = v214 & int64(4294934527)
	if v214&int64(262144) == int64(0) {
		v265 = v203
		goto L41
	} else {
		goto L54
	}
L53:
	;
	goto L49
L54:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2808, 8))) = v214&int64(4294541311) | int64(131072)
	F__ma_check_print_info(m, v19, int32(8649444), int32(0))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L2
	} else {
		goto L55
	}
L55:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 360, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v246
	F__Z21sql_print_informationPKcz(m, int32(8649495), v14+int32(16))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L2
	} else {
		goto L56
	}
L56:
	;
	goto L49
L57:
	;
	if v256 == int32(0) {
		v265 = v254
		goto L41
	} else {
		goto L58
	}
L58:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 100864, 1))))
	if v260 != 0 {
		v203 = v256
		goto L47
	} else {
		goto L59
	}
L59:
	;
	goto L48
L60:
	;
	if l1 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L61:
	;
	if v274 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v276 = int32(-14)
	goto L64
L63:
	;
	v276 = v265
	goto L64
L64:
	;
	if v276 != 0 {
		goto L60
	} else {
		goto L65
	}
L65:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 16, 4)))
	v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 8)))
	if v146 == v279 {
		goto L60
	} else {
		goto L66
	}
L66:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	if v281&int32(32) != 0 {
		goto L60
	} else {
		goto L67
	}
L67:
	;
	v285 = v14 - int32(-64)
	v287 = F_longlong10_to_str(m, v279, v285, int32(-10))
	mBase = m.M
	goto L68
L68:
	;
	v289 = v14 + int32(32)
	v291 = F_longlong10_to_str(m, v146, v289, int32(-10))
	mBase = m.M
	goto L69
L69:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 360, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v294
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v289
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v285
	F__Z21sql_print_informationPKcz(m, int32(8905751), v14)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L2
	} else {
		goto L70
	}
L70:
	;
	goto L60
L71:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
	if v315 == v316 {
		goto L76
	} else {
		goto L77
	}
L72:
	;
	v309 = F__current_thd(m)
	mBase = m.M
	v310 = v309
	goto L74
L73:
	;
	v310 = l1
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 7168, 4))) = int32(0)
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 7164, 4))) = v157
	goto L71
L75:
	;
	v326 = v276
	goto L1
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
	goto L78
L77:
	;
	goto L78
L78:
	;
	goto L75
}
func F__ZN8ha_maria7rnd_endEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	F__ZN10DsMrr_impl11dsmrr_closeEv(m, l0+int32(1280))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		F_maria_scan_end(m, v8)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	}
}
func F__ZN8ha_maria7rnd_posEPhS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v21 int64
	_ = v21
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v52 int64
	_ = v52
	var v61 int64
	_ = v61
	var v69 int64
	_ = v69
	var v75 int64
	_ = v75
	var v81 int64
	_ = v81
	var v91 int64
	_ = v91
	var v102 int64
	_ = v102
	var v114 int64
	_ = v114
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v132 int64
	_ = v132
	var v133 int64
	_ = v133
	var v137 int64
	_ = v137
	var v141 int64
	_ = v141
	var v145 int64
	_ = v145
	var v146 int64
	_ = v146
	var v150 int64
	_ = v150
	var v154 int64
	_ = v154
	var v155 int64
	_ = v155
	var v159 int64
	_ = v159
	var v160 int64
	_ = v160
	var v163 int64
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 852, 4)))
	m.T0[v6].(func(*base.Module, int32, int32))(m, l0, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
		switch v12 - int32(1) {
		case 0:
			v159 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
			v160 = v159
			v163 = v160
		case 1:
			v154 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
			v155 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
			v163 = v154 | v155<<(uint(int64(8))%64)
		case 2:
			v145 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
			v146 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
			v150 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
			v163 = v145 | v146<<(uint(int64(8))%64) | v150<<(uint(int64(16))%64)
		case 3:
			v132 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
			v133 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
			v137 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
			v141 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
			v163 = v132 | v133<<(uint(int64(8))%64) | v137<<(uint(int64(16))%64) | v141<<(uint(int64(24))%64)
		case 4:
			v114 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
			v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(1))), 0, 4)))
			v125 = int32(8)
			v163 = v114<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v119^base.I32_rotr(v119, int32(16)))&int32(-16711936))>>(uint(v125)%32))^base.I32_rotr(v119, v125))
		case 5:
			v81 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
			v91 = int64(8)
			v102 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 2))))
			v163 = v81<<(uint(int64(40))%64)&int64(280375465082880) | v81<<(uint(int64(24))%64)&int64(1095216660480) | (v81<<(uint(v91)%64)&int64(4278190080) | int64(base.Ui64(v81)>>(uint(v91)%64))&int64(16711680) | (v102<<(uint(v91)%64)&int64(65280) | int64(base.Ui64(v102<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
		case 6:
			v52 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
			v61 = int64(16)
			v69 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
			v75 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
			v163 = v52<<(uint(int64(48))%64)&int64(71776119061217280) | (v52<<(uint(int64(32))%64)&int64(280375465082880) | v52<<(uint(v61)%64)&int64(1095216660480)) | (v52&int64(4278190080) | v69<<(uint(v61)%64)&int64(16711680) | (v75 | v69&int64(65280)))
		case 7:
			v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			v17 = int64(56)
			v19 = int64(65280)
			v21 = int64(40)
			v24 = int64(16711680)
			v26 = int64(24)
			v28 = int64(4278190080)
			v30 = int64(8)
			v163 = v16<<(uint(v17)%64) | v16&v19<<(uint(v21)%64) | (v16&v24<<(uint(v26)%64) | v16&v28<<(uint(v30)%64)) | (int64(base.Ui64(v16)>>(uint(v30)%64))&v28 | int64(base.Ui64(v16)>>(uint(v26)%64))&v24 | (int64(base.Ui64(v16)>>(uint(v21)%64))&v19 | int64(base.Ui64(v16)>>(uint(v17)%64))))
		default:
			v160 = int64(0)
			v163 = v160
		}
		v164 = F_maria_rrnd(m, v11, l1, v163)
		mBase = m.M
		v165 = m.ExcPending
		if v165 != 0 {
			return int32(0)
		} else {
			return v164
		}
	}
}
