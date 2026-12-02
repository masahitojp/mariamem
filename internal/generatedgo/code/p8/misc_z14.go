package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int64
	_ = v88
	var v91 int64
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v130 int32
	_ = v130
	var v134 int64
	_ = v134
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v162 int32
	_ = v162
	var v165 int64
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v196 int64
	_ = v196
	var v199 int64
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v238 int32
	_ = v238
	var v242 int64
	_ = v242
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v270 int32
	_ = v270
	var v273 int64
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	v6 = int64(0)
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, l0, int32(0))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 1))))
	if v11&int32(64) == int32(0) {
		v56 = v6
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if l1 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v16 != v17 {
		v56 = v6
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8)))
	v21 = int64(56)
	v23 = int64(65280)
	v25 = int64(40)
	v28 = int64(16711680)
	v30 = int64(24)
	v32 = int64(4278190080)
	v34 = int64(8)
	v56 = v20<<(uint(v21)%64) | v20&v23<<(uint(v25)%64) | (v20&v28<<(uint(v30)%64) | v20&v32<<(uint(v34)%64)) | (int64(base.Ui64(v20)>>(uint(v34)%64))&v32 | int64(base.Ui64(v20)>>(uint(v30)%64))&v28 | (int64(base.Ui64(v20)>>(uint(v25)%64))&v23 | int64(base.Ui64(v20)>>(uint(v21)%64))))
	goto L3
L6:
	;
	F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t(m, l0, l2, l3, v56, l4)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 36, 4)))
	F__Z11page_createP11buf_block_tP5mtr_tb(m, l0, l4, v60&int32(1))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	return
L10:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 25, 1))))
	if v65&int32(16) == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v293 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l4, l0, v290-int32(-64), l3)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L1
	} else {
		goto L59
	}
L12:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v72 = v70 + int32(25)
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v73&int32(1) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 26, 8)))
	if v187 == int64(0) {
		goto L11
	} else {
		goto L38
	}
L14:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v78 == int32(190) {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v81 = int32(190)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v81)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v88) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L16
L18:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v162&int32(1) != 0 {
		goto L13
	} else {
		goto L36
	}
L19:
	;
	v91 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v91))
	goto L18
L20:
	;
	goto L21
L21:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	v96 = v94 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v96)
	if v94&int32(3) == int32(1) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	goto L18
L23:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v102 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v110 = v107
	v111 = v102 << (uint(int32(3)) % 32)
	goto L25
L25:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	if v114 != l0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L22
L27:
	;
	v146 = int32(8)
	v149 = v111 - v146
	if v149 != 0 {
		v110 = v110 + v146
		v111 = v149
		goto L25
	} else {
		goto L35
	}
L28:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(4))), 0, 4)))
	if v118&int32(6) == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	if v118&int32(16) != 0 {
		goto L22
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(4))), 0, 4))) = v118 | int32(16)
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v130&int32(8) != 0 {
		goto L22
	} else {
		goto L31
	}
L31:
	;
	v134 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if base.Ui64(v134) < base.Ui64(int64(2)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v142 = int32(8)
	goto L34
L33:
	;
	v142 = int32(0)
	goto L34
L34:
	;
	v143 = v135&int32(247) | v142
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v143)
	goto L18
L35:
	;
	goto L26
L36:
	;
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v166 = int32(1)
	v168 = v72 - v83
	v171 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l4, v165, l0, v166, v166, v168&int32(65535))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))) = uint8(v173)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 516, 4))) = v171 - v175 - int32(7)
	v181 = v168 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))) = uint16(v181)
	goto L13
L38:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 26, 8))) = int64(0)
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v196) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v270&int32(1) != 0 {
		goto L11
	} else {
		goto L57
	}
L40:
	;
	v199 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v199))
	goto L39
L41:
	;
	goto L42
L42:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	v204 = v202 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v204)
	if v202&int32(3) == int32(1) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	goto L39
L44:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v210 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v218 = v215
	v219 = v210 << (uint(int32(3)) % 32)
	goto L46
L46:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	if v222 != l0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L43
L48:
	;
	v254 = int32(8)
	v257 = v219 - v254
	if v257 != 0 {
		v218 = v218 + v254
		v219 = v257
		goto L46
	} else {
		goto L56
	}
L49:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(4))), 0, 4)))
	if v226&int32(6) == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if v226&int32(16) != 0 {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(4))), 0, 4))) = v226 | int32(16)
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if v238&int32(8) != 0 {
		goto L43
	} else {
		goto L52
	}
L52:
	;
	v242 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))))
	if base.Ui64(v242) < base.Ui64(int64(2)) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v250 = int32(8)
	goto L55
L54:
	;
	v250 = int32(0)
	goto L55
L55:
	;
	v251 = v243&int32(247) | v250
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 6, 1))) = uint8(v251)
	goto L39
L56:
	;
	goto L47
L57:
	;
	v273 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v276 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l4, v273, l0, int32(2), int32(26))
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L1
	} else {
		goto L58
	}
L58:
	;
	v278 = int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 2))) = uint16(v278)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 516, 4))) = v276 - v280 - int32(6)
	v285 = int32(34)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))) = uint16(v285)
	goto L11
L59:
	;
	if v56 != int64(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m, l4, l0, v297+int32(56), v56)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L1
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	return
L63:
	;
	goto L62
}
func F__Z14get_all_tablesP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82, v82__h uint64
	_, _ = v82, v82__h
	var v83 int64
	_ = v83
	var v85 int32
	_ = v85
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v89 int32
	_ = v89
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v93 int64
	_ = v93
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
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
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v464 int64
	_ = v464
	var v466 int64
	_ = v466
	var v469 int64
	_ = v469
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v523 int64
	_ = v523
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v540 int32
	_ = v540
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int64
	_ = v576
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v592 int32
	_ = v592
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v675 int64
	_ = v675
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v686 int32
	_ = v686
	var v691 int32
	_ = v691
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v712 int32
	_ = v712
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v751 int64
	_ = v751
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v762 int32
	_ = v762
	var v767 int32
	_ = v767
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v822 int32
	_ = v822
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v841 int32
	_ = v841
	var v867 int32
	_ = v867
	var v872 int32
	_ = v872
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v914 int64
	_ = v914
	var v915 int64
	_ = v915
	var v917 int32
	_ = v917
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v933 int32
	_ = v933
	var v936 int32
	_ = v936
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v943 int64
	_ = v943
	var v947 int32
	_ = v947
	var v949 int32
	_ = v949
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v966 int32
	_ = v966
	var v968 int32
	_ = v968
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v976 int32
	_ = v976
	var v983 int32
	_ = v983
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1069 int32
	_ = v1069
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1150 int32
	_ = v1150
	var v1151 int32
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1172 int32
	_ = v1172
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1189 int32
	_ = v1189
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1237 int32
	_ = v1237
	var v1245 int32
	_ = v1245
	var v1248, v1248__h uint64
	_, _ = v1248, v1248__h
	var v1249 int32
	_ = v1249
	var v1273 int32
	_ = v1273
	var v1292 int32
	_ = v1292
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1308 int32
	_ = v1308
	var v1310 int64
	_ = v1310
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1328 int32
	_ = v1328
	var v1330 int32
	_ = v1330
	var v1332 int64
	_ = v1332
	var v1339 int32
	_ = v1339
	var v1340 int64
	_ = v1340
	var v1343 int64
	_ = v1343
	var v1346 int32
	_ = v1346
	var v1348 int32
	_ = v1348
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1361 int32
	_ = v1361
	var v1363 int32
	_ = v1363
	var v1366 int32
	_ = v1366
	var v1367 int32
	_ = v1367
	var v1368 int32
	_ = v1368
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1376 int32
	_ = v1376
	var v1378 int32
	_ = v1378
	var v1380 int32
	_ = v1380
	var v1382 int32
	_ = v1382
	var v1384 int32
	_ = v1384
	var v1387 int32
	_ = v1387
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1400 int32
	_ = v1400
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1412 int32
	_ = v1412
	var v1413 int32
	_ = v1413
	var v1415 int32
	_ = v1415
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1423 int32
	_ = v1423
	var v1425 int32
	_ = v1425
	var v1427 int32
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1431 int32
	_ = v1431
	var v1437 int32
	_ = v1437
	var v1438 int32
	_ = v1438
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1450 int32
	_ = v1450
	var v1458 int32
	_ = v1458
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1465 int32
	_ = v1465
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1474 int32
	_ = v1474
	var v1483 int32
	_ = v1483
	var v1484 int32
	_ = v1484
	var v1486 int32
	_ = v1486
	var v1491 int32
	_ = v1491
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1496 int32
	_ = v1496
	var v1501 int32
	_ = v1501
	var v1502 int32
	_ = v1502
	var v1503 int32
	_ = v1503
	var v1504 int32
	_ = v1504
	var v1513 int32
	_ = v1513
	var v1521 int32
	_ = v1521
	var v1522 int32
	_ = v1522
	var v1523 int32
	_ = v1523
	var v1527 int32
	_ = v1527
	var v1530 int32
	_ = v1530
	var v1533 int32
	_ = v1533
	var v1534 int32
	_ = v1534
	var v1537 int32
	_ = v1537
	var v1539 int32
	_ = v1539
	var v1544 int32
	_ = v1544
	var v1546 int32
	_ = v1546
	var v1547 int32
	_ = v1547
	var v1549 int32
	_ = v1549
	var v1551 int32
	_ = v1551
	var v1553 int32
	_ = v1553
	var v1555 int32
	_ = v1555
	var v1557 int32
	_ = v1557
	var v1562 int32
	_ = v1562
	var v1563 int32
	_ = v1563
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1568 int64
	_ = v1568
	var v1572 int32
	_ = v1572
	var v1574 int32
	_ = v1574
	var v1581 int32
	_ = v1581
	var v1582 int32
	_ = v1582
	var v1586 int32
	_ = v1586
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1591 int32
	_ = v1591
	var v1593 int32
	_ = v1593
	var v1597 int32
	_ = v1597
	var v1598 int32
	_ = v1598
	var v1601 int32
	_ = v1601
	var v1608 int32
	_ = v1608
	var v1609 int64
	_ = v1609
	var v1612 int32
	_ = v1612
	var v1615 int32
	_ = v1615
	var v1617 int32
	_ = v1617
	var v1619 int32
	_ = v1619
	var v1625 int32
	_ = v1625
	var v1629 int32
	_ = v1629
	var v1633 int32
	_ = v1633
	var v1634 int32
	_ = v1634
	var v1637 int32
	_ = v1637
	var v1639 int32
	_ = v1639
	var v1641 int32
	_ = v1641
	var v1647 int32
	_ = v1647
	var v1655 int32
	_ = v1655
	var v1656 int32
	_ = v1656
	var v1659 int32
	_ = v1659
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1671 int32
	_ = v1671
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1683 int32
	_ = v1683
	var v1684 int32
	_ = v1684
	var v1693 int32
	_ = v1693
	var v1701 int32
	_ = v1701
	var v1740 int32
	_ = v1740
	var v1741 int64
	_ = v1741
	var v1747 int32
	_ = v1747
	var v1753 int32
	_ = v1753
	var v1802 int32
	_ = v1802
	var v1807 int32
	_ = v1807
	var v1827 int32
	_ = v1827
	var v1831 int32
	_ = v1831
	var v1837 int32
	_ = v1837
	var v1857 int32
	_ = v1857
	var v1881 int32
	_ = v1881
	var v1886 int32
	_ = v1886
	var v1923 int32
	_ = v1923
	var v1924 int64
	_ = v1924
	var v1930 int32
	_ = v1930
	var v1936 int32
	_ = v1936
	var v1941 int32
	_ = v1941
	var v1947 int32
	_ = v1947
	v4 = int32(0)
	v37 = m.G0
	v39 = v37 - int32(2688)
	m.G0 = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 228, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 752, 4)))
	v51 = int32(16)
	v54 = F_init_dynamic_array2(m, v4, v39+int32(132), int32(4), v4, v51, v51, v4)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 24, 4)))
	v59 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 120, 4))) = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 744, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 80, 4))) = v59
	v64, v64__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v39, int32(64), v64, v64__h)
	base.Simd_p_v128_store(m, v39, int32(48), v64, v64__h)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	if v71|v72 == v59 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v79 = base.B2i32(v76 != int32(0))
	goto L5
L4:
	;
	v79 = int32(1)
	goto L5
L5:
	;
	goto L6
L6:
	;
	v81 = v39 + int32(84)
	v82, v82__h = 0x0, 0x0
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 32, 8))) = v83
	v85 = int32(220)
	v89 = int32(204)
	base.Simd_p_fx143(m, l0, v81)
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 40, 8))) = v93
	base.Simd_p_v128_store(m, l0, v85, v82, v82__h)
	base.Simd_p_v128_store(m, l0, v89, v82, v82__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = int32(1)
	goto L9
L7:
	;
	goto L381
L8:
	;
	v1923 = int32(m.ExcTag)
	v1924 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v39
	goto L376
L9:
	;
	v102 = int32(52)
	if base.Ui32(v41) < base.Ui32(int32(18623456)) {
		v111 = v102
		goto L10
	} else {
		goto L11
	}
L10:
	;
	if v42 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	if base.Ui32(int32(18625700)) < base.Ui32(v41) {
		v111 = v102
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v110 = base.I32_div_s(v41-int32(18623456), int32(44))
	v111 = v110
	goto L10
L13:
	;
	F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup(m, l0, v39+int32(84))
	mBase = m.M
	v1881 = m.ExcPending
	if v1881 != 0 {
		goto L8
	} else {
		goto L374
	}
L14:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	if v128 != 0 {
		v1857 = v4
		goto L13
	} else {
		goto L18
	}
L15:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 324, 4)))
	if v114 == int32(0) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v125 = F__ZL25fill_schema_table_by_openP3THDP11st_mem_rootbP5TABLEP15st_schema_tableP25st_mysql_const_lex_stringS8_P18Open_tables_backupb(m, l0, v117, int32(1), v43, v41, v114+int32(20), v114+int32(28), v39+int32(84), v79)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v1857 = v125
	goto L13
L18:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4160, 1))))
	if v129 != 0 {
		v1857 = v4
		goto L13
	} else {
		goto L19
	}
L19:
	;
	v133 = int32(32768)
	F_init_alloc_root(m, int32(0), v39+int32(48), v133, v133, int32(65536))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L8
	} else {
		goto L20
	}
L20:
	;
	if base.B2i32(v111 != int32(41))&base.B2i32(v111 != int32(44)) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v315 = F__ZL12make_db_listP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEP22st_lookup_field_values(m, l0, v39+int32(132), v45+int32(4))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L8
	} else {
		goto L59
	}
L22:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 92, 4)))
	if v143 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 21, 1))))
	if v148 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v149 = int32(11500)
	goto L26
L25:
	;
	v149 = int32(11501)
	goto L26
L26:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 1))))
	if v152 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v153 = int32(11500)
	goto L29
L28:
	;
	v153 = int32(11501)
	goto L29
L29:
	;
	v155 = v45 + int32(12)
	v157 = v45 + int32(4)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	v165 = v158
	goto L30
L30:
	;
	if v165 == int32(0) {
		goto L21
	} else {
		goto L32
	}
L32:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 848, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	if v200 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v203 = m.T0[v153].(func(*base.Module, int32, int32) int32)(m, v165+int32(344), v157)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L8
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	if v205 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	if v203 != 0 {
		v165 = v199
		goto L30
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v208 = m.T0[v149].(func(*base.Module, int32, int32) int32)(m, v165+int32(352), v155)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L8
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 856, 4)))
	if base.B2i32(v111 != int32(44)) == int32(0) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	if v208 != 0 {
		v165 = v199
		goto L30
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 424, 4)))
	if v215 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	v260 = v39 + int32(672)
	v261 = int32(0)
	base.MemoryFill(m, v260, v261, int32(1304))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 820, 4))) = v210
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	v273 = F__ZL24get_schema_tables_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_(m, l0, v260, v43, v261, v268+int32(344), v268+int32(352))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L8
	} else {
		goto L58
	}
L46:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 288, 4)))
	base.MemoryCopy(m, v216, v217, v215)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 116, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 344, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 348, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 48, 4)))
	v227 = m.T0[v226].(func(*base.Module, int32, int32, int32, int32) int32)(m, v220, v221, v222, v224)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L8
	} else {
		goto L49
	}
L49:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 116, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 352, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 356, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 48, 4)))
	v237 = m.T0[v236].(func(*base.Module, int32, int32, int32, int32) int32)(m, v230, v231, v232, v234)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L8
	} else {
		goto L50
	}
L50:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 116, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 12, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 48, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 548, 4)))
	if v246 == int32(2) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v257 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v43)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L8
	} else {
		goto L57
	}
L52:
	;
	v251 = m.T0[v244].(func(*base.Module, int32, int32, int32, int32) int32)(m, v242, int32(8784169), int32(18), v240)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L8
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v255 = m.T0[v244].(func(*base.Module, int32, int32, int32, int32) int32)(m, v242, int32(8781286), int32(15), v240)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L8
	} else {
		goto L56
	}
L55:
	;
	goto L51
L56:
	;
	goto L51
L57:
	;
	v165 = v199
	goto L30
L58:
	;
	v165 = v199
	goto L30
L59:
	;
	v317 = int32(1)
	if v315 != 0 {
		v1857 = v317
		goto L13
	} else {
		goto L60
	}
L60:
	;
	v319 = l0 + int32(296)
	v321 = v45 + int32(12)
	v322 = int32(0)
	v330 = v39 + int32(2536)
	v332 = v39 + int32(1428)
	v334 = v39 + int32(1176)
	v336 = v39 + int32(692)
	v365 = v317
	v369 = v322
	v385 = v4
	goto L61
L61:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 136, 4)))
	if base.Ui32(v386) <= base.Ui32(v369) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v1857 = v1807
	goto L13
L63:
	;
	v1857 = int32(0)
	goto L13
L64:
	;
	goto L65
L65:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 132, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+v369<<(uint(int32(2))%32))), 0, 4)))
	v394 = int32(0)
	v399 = int32(16)
	v402 = F_init_dynamic_array2(m, v394, v39+int32(20), int32(4), v394, v399, v399, v394)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L8
	} else {
		goto L66
	}
L66:
	;
	goto L69
L67:
	;
	goto L368
L68:
	;
	v1802 = int32(1)
	v1807 = v365
	v1827 = v385
	goto L67
L69:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
	v408 = int32(8951523)
	v411 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v39+int32(672), int32(512), v407, v408, v408, int32(0))
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L71
	} else {
		goto L73
	}
L71:
	;
	v1740 = int32(m.ExcTag)
	v1741 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v39
	goto L363
L72:
	;
	v1058 = int32(18630440)
	v1059 = base.B2i32(v393 != v1058)
	v1069 = int32(0)
	v1102 = v385
	goto L183
L73:
	;
	if v411 == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 21, 1))))
	if v415 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	if v393 == int32(18630440) {
		goto L105
	} else {
		goto L106
	}
L76:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	if v416 == int32(0) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v420 = F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb(m, v321, int32(0))
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L71
	} else {
		goto L78
	}
L78:
	;
	if v420 != 0 {
		goto L72
	} else {
		goto L79
	}
L79:
	;
	if v393 == int32(18630440) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18623456, 0, 4)))
	if v425 != 0 {
		goto L84
	} else {
		goto L85
	}
L81:
	;
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1976, 4))) = v321
	v609 = F_insert_dynamic(m, v39+int32(20), v39+int32(1976))
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L71
	} else {
		goto L102
	}
L83:
	;
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 36, 1))))
	if v574 != 0 {
		goto L72
	} else {
		goto L94
	}
L84:
	;
	v429 = int32(18623456)
	goto L87
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1984, 4))) = int32(0)
	v523 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1976, 8))) = v523
	v530 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, l0, int32(11502), int32(4), int32(8), v39+int32(1976))
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L71
	} else {
		goto L92
	}
L87:
	;
	v464 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 8)))
	v466 = int64(32)
	v469 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 8)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 4, 4)))
	v478 = m.T0[v477].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v464), base.I32_wrap_i64(int64(base.Ui64(v464)>>(uint(v466)%64))), base.I32_wrap_i64(v469), base.I32_wrap_i64(int64(base.Ui64(v469)>>(uint(v466)%64))), int32(0))
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L71
	} else {
		goto L89
	}
L88:
	;
	goto L86
L89:
	;
	if v478 == int32(0) {
		v540 = v429
		goto L83
	} else {
		goto L90
	}
L90:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 44, 4)))
	if v482 != 0 {
		v429 = v429 + int32(44)
		goto L87
	} else {
		goto L91
	}
L91:
	;
	goto L88
L92:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1984, 4)))
	v533 = int32(0)
	if v530&base.B2i32(v532 != v533) == v533 {
		goto L72
	} else {
		goto L93
	}
L93:
	;
	v540 = v532
	goto L83
L94:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v576 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 8)))
	v579 = base.I32_wrap_i64(int64(base.Ui64(v576) >> (uint(int64(32)) % 64)))
	v582 = F_alloc_root(m, v575, v579+int32(9))
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L71
	} else {
		goto L95
	}
L95:
	;
	if v582 == int32(0) {
		goto L68
	} else {
		goto L96
	}
L96:
	;
	v587 = v582 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 0, 4))) = v587
	if v579 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	base.MemoryCopy(m, v587, base.I32_wrap_i64(v576), v579)
	goto L99
L98:
	;
	goto L99
L99:
	;
	v592 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579+v587)), 0, 1))) = uint8(v592)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 4, 4))) = v579
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 472, 4))) = v582
	v600 = F_insert_dynamic(m, v39+int32(20), v39+int32(472))
	mBase = m.M
	v601 = m.ExcPending
	if v601 != 0 {
		goto L71
	} else {
		goto L100
	}
L100:
	;
	if v600 == int32(0) {
		goto L72
	} else {
		goto L101
	}
L101:
	;
	goto L68
L102:
	;
	if v609 != 0 {
		goto L68
	} else {
		goto L103
	}
L103:
	;
	goto L72
L104:
	;
	if v983 == int32(0) {
		goto L72
	} else {
		goto L181
	}
L105:
	;
	v614 = v39 + int32(20)
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	v616 = m.G0
	v618 = v616 - int32(16)
	m.G0 = v618
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18623456, 0, 4)))
	if v621 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	goto L107
L107:
	;
	v867 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2184, 4))) = v867
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1976, 1))) = uint8(v867)
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v872 == int32(1) {
		goto L147
	} else {
		goto L148
	}
L108:
	;
	m.G0 = v618 + int32(16)
	v983 = v841
	goto L104
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 8, 4))) = v615
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 4, 4))) = v614
	v822 = int32(4)
	v826 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, l0, int32(11499), v822, int32(8), v618+v822)
	mBase = m.M
	v827 = m.ExcPending
	if v827 != 0 {
		goto L71
	} else {
		goto L145
	}
L110:
	;
	if v615 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v627 = v621
	v629 = int32(18623456)
	goto L114
L112:
	;
	goto L113
L113:
	;
	v712 = int32(18623456)
	goto L132
L114:
	;
	v663 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629+int32(36))), 0, 1))))
	if v663 != 0 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	goto L109
L116:
	;
	v705 = v629 + int32(44)
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 4)))
	if v706 != 0 {
		v627 = v706
		v629 = v705
		goto L114
	} else {
		goto L131
	}
L117:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v665 != 0 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	v673 = int32(1)
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v675 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 0, 8)))
	v678 = base.I32_wrap_i64(int64(base.Ui64(v675) >> (uint(int64(32)) % 64)))
	v681 = F_alloc_root(m, v674, v678+int32(9))
	mBase = m.M
	v682 = m.ExcPending
	if v682 != 0 {
		goto L71
	} else {
		goto L124
	}
L119:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403948, 0, 4)))
	v668 = F__Z17wild_case_comparePK15charset_info_stPKcS3_(m, v667, v627, v615)
	mBase = m.M
	if v668 == int32(0) {
		goto L118
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v672 = F_wild_compare(m, v627, v615, int32(0))
	mBase = m.M
	if v672 != 0 {
		goto L116
	} else {
		goto L123
	}
L122:
	;
	goto L116
L123:
	;
	goto L118
L124:
	;
	if v681 == int32(0) {
		v841 = v673
		goto L108
	} else {
		goto L125
	}
L125:
	;
	v686 = v681 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4))) = v686
	if v678 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	base.MemoryCopy(m, v686, base.I32_wrap_i64(v675), v678)
	goto L128
L127:
	;
	goto L128
L128:
	;
	v691 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+v686)), 0, 1))) = uint8(v691)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 4, 4))) = v678
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 12, 4))) = v681
	v697 = F_insert_dynamic(m, v614, v618+int32(12))
	mBase = m.M
	v698 = m.ExcPending
	if v698 != 0 {
		goto L71
	} else {
		goto L129
	}
L129:
	;
	if v697 != 0 {
		v841 = v673
		goto L108
	} else {
		goto L130
	}
L130:
	;
	goto L116
L131:
	;
	goto L115
L132:
	;
	v746 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712+int32(36))), 0, 1))))
	if v746 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	goto L109
L134:
	;
	v749 = int32(1)
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v751 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 8)))
	v754 = base.I32_wrap_i64(int64(base.Ui64(v751) >> (uint(int64(32)) % 64)))
	v757 = F_alloc_root(m, v750, v754+int32(9))
	mBase = m.M
	v758 = m.ExcPending
	if v758 != 0 {
		goto L71
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	v781 = v712 + int32(44)
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 0, 4)))
	if v782 != 0 {
		v712 = v781
		goto L132
	} else {
		goto L144
	}
L137:
	;
	if v757 == int32(0) {
		v841 = v749
		goto L108
	} else {
		goto L138
	}
L138:
	;
	v762 = v757 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 0, 4))) = v762
	if v754 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	base.MemoryCopy(m, v762, base.I32_wrap_i64(v751), v754)
	goto L141
L140:
	;
	goto L141
L141:
	;
	v767 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754+v762)), 0, 1))) = uint8(v767)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 4, 4))) = v754
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 12, 4))) = v757
	v773 = F_insert_dynamic(m, v614, v618+int32(12))
	mBase = m.M
	v774 = m.ExcPending
	if v774 != 0 {
		goto L71
	} else {
		goto L142
	}
L142:
	;
	if v773 != 0 {
		v841 = v749
		goto L108
	} else {
		goto L143
	}
L143:
	;
	goto L136
L144:
	;
	goto L133
L145:
	;
	v841 = v826
	goto L108
L146:
	;
	v900 = v39 + int32(1976)
	v902 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900+v898)), 0, 1))) = uint8(v902)
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 476, 4))) = v904
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 472, 4))) = v900
	v911 = F__ZN12Lex_ident_db10check_nameERK25st_mysql_const_lex_string(m, v39+int32(472))
	mBase = m.M
	v912 = m.ExcPending
	if v912 != 0 {
		goto L71
	} else {
		goto L157
	}
L147:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 4, 4)))
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882)), 36, 4)))
	v884 = m.T0[v883].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v876, v877, v39+int32(1976), int32(207))
	mBase = m.M
	v885 = m.ExcPending
	if v885 != 0 {
		goto L71
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v887 = int32(207)
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 4, 4)))
	if base.Ui32(v887) <= base.Ui32(v888) {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2184, 4))) = v884
	v898 = v884
	goto L146
L151:
	;
	v891 = v887
	goto L153
L152:
	;
	v891 = v888
	goto L153
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2184, 4))) = v891
	if v891 != 0 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
	base.MemoryCopy(m, v39+int32(1976), v895, v891)
	goto L156
L155:
	;
	goto L156
L156:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2184, 4)))
	v898 = v897
	goto L146
L157:
	;
	v914 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 472, 8)))
	if v911 != 0 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v915 = int64(0)
	goto L160
L159:
	;
	v915 = v914
	goto L160
L160:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 272, 8))) = v915
	v917 = int32(0)
	if base.I32_wrap_i64(v915) == v917 {
		v983 = v917
		goto L104
	} else {
		goto L161
	}
L161:
	;
	v927 = F__ZL10find_filesP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEPK12Lex_ident_dbPKcPKS2_(m, l0, v39+int32(20), v39+int32(272), v39+int32(672), v321)
	mBase = m.M
	v928 = m.ExcPending
	if v928 != 0 {
		goto L71
	} else {
		goto L162
	}
L162:
	;
	v929 = int32(1)
	switch v927 {
	case 0:
		goto L163
	default:
		v983 = v929
		goto L104
	case 2:
		goto L164
	}
L163:
	;
	v983 = int32(0)
	goto L104
L164:
	;
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v931 = int32(4)
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v930+v931)), 0, 4)))
	v936 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v933<<(uint(int32(2))%32))), 27473744, 1))))
	if v936&v931 != 0 {
		v983 = v929
		goto L104
	} else {
		goto L165
	}
L165:
	;
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 556, 4)))
	if v940 == int32(5) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v943 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 544, 8))) = v943
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 8, 8))) = v943
	v947 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 17, 2))) = uint16(v947)
	v949 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 564, 1))))
	if v949 == v947 {
		goto L170
	} else {
		goto L171
	}
L167:
	;
	goto L168
L168:
	;
	v966 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v966)
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v968 == int32(2) {
		goto L176
	} else {
		goto L177
	}
L169:
	;
	goto L168
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 536, 8))) = int64(0)
	goto L172
L171:
	;
	goto L172
L172:
	;
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 688, 4)))
	v957 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 80, 4))) = v957
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 16, 1))) = uint8(v957)
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 560, 4)))
	v963 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 564, 1))))
	if v963 != 0 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v964 = v961
	goto L175
L174:
	;
	v964 = v957
	goto L175
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 556, 4))) = v964
	goto L169
L176:
	;
	F__ZN3THD12reset_killedEv(m, l0)
	mBase = m.M
	v972 = m.ExcPending
	if v972 != 0 {
		goto L71
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	v973 = m.G1
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973+int32(368))), 0, 4)))
	goto L180
L179:
	;
	goto L178
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 0, 4))) = int32(0)
	v983 = int32(2)
	goto L104
L181:
	;
	if v983 != int32(2) {
		goto L68
	} else {
		goto L182
	}
L182:
	;
	v1802 = int32(0)
	v1807 = v365
	v1827 = v385
	goto L67
L183:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 4)))
	v1104 = base.B2i32(base.Ui32(v1069) < base.Ui32(v1103))
	if base.Ui32(v1103) <= base.Ui32(v1069) {
		v1802 = v1104
		v1807 = v365
		v1827 = v1102
		goto L67
	} else {
		goto L185
	}
L185:
	;
	v1106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106+v1069<<(uint(int32(2))%32))), 0, 4)))
	v1111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 424, 4)))
	if v1112 != 0 {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 36, 4)))
	v1114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1111)), 288, 4)))
	base.MemoryCopy(m, v1113, v1114, v1112)
	goto L188
L187:
	;
	goto L188
L188:
	;
	v1116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 116, 4)))
	v1117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 4)))
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116+v1117<<(uint(int32(2))%32))), 0, 4)))
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 4, 4)))
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 4)))
	v1127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 48, 4)))
	v1128 = m.T0[v1127].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1121, v1122, v1123, v1125)
	mBase = m.M
	v1129 = m.ExcPending
	if v1129 != 0 {
		goto L71
	} else {
		goto L189
	}
L189:
	;
	v1130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 116, 4)))
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4)))
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1130+v1131<<(uint(int32(2))%32))), 0, 4)))
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 4)))
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 4, 4)))
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 0, 4)))
	v1141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 48, 4)))
	v1142 = m.T0[v1141].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1135, v1136, v1137, v1139)
	mBase = m.M
	v1143 = m.ExcPending
	if v1143 != 0 {
		goto L71
	} else {
		goto L190
	}
L190:
	;
	if v58 != 0 {
		goto L194
	} else {
		goto L195
	}
L191:
	;
	v1069 = v1069 + int32(1)
	v1102 = v1701
	goto L183
L192:
	;
	v1802 = v1104
	v1807 = int32(0)
	v1827 = v1693
	goto L67
L193:
	;
	v1684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v1684 != int32(6) {
		v1701 = v1683
		goto L191
	} else {
		goto L362
	}
L194:
	;
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1144)), 172, 4)))
	v1146 = m.T0[v1145].(func(*base.Module, int32) int32)(m, v58)
	mBase = m.M
	v1147 = m.ExcPending
	if v1147 != 0 {
		goto L71
	} else {
		goto L197
	}
L195:
	;
	goto L196
L196:
	;
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1150)), 556, 4)))
	if v1151 == int32(5) {
		v1802 = v1104
		v1807 = v365
		v1827 = v1102
		goto L67
	} else {
		goto L199
	}
L197:
	;
	if v1146 == int32(0) {
		v1683 = v1102
		goto L193
	} else {
		goto L198
	}
L198:
	;
	goto L196
L199:
	;
	if base.B2i32(v61 == v322)&base.B2i32(v111 == int32(41)) != 0 {
		goto L202
	} else {
		goto L203
	}
L200:
	;
	v1675 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v1172)
	mBase = m.M
	v1676 = m.ExcPending
	if v1676 != 0 {
		goto L71
	} else {
		goto L360
	}
L201:
	;
	if v1059&base.B2i32(base.Ui32(v61) < base.Ui32(int32(2))) != 0 {
		goto L242
	} else {
		goto L243
	}
L202:
	;
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	if v1154 != 0 {
		goto L205
	} else {
		goto L206
	}
L203:
	;
	goto L204
L204:
	;
	if base.B2i32(v111 != int32(44)) == int32(0) {
		goto L212
	} else {
		goto L213
	}
L205:
	;
	v1155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 21, 1))))
	if v1155 != int32(1) {
		goto L201
	} else {
		goto L208
	}
L206:
	;
	goto L207
L207:
	;
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 116, 4)))
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1158)), 0, 4)))
	v1163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1159)), 0, 4)))
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1164)), 48, 4)))
	v1166 = m.T0[v1165].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1159, int32(8609833), int32(3), v1163)
	mBase = m.M
	v1167 = m.ExcPending
	if v1167 != 0 {
		goto L71
	} else {
		goto L209
	}
L208:
	;
	goto L207
L209:
	;
	v1168 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v43)
	mBase = m.M
	v1169 = m.ExcPending
	if v1169 != 0 {
		goto L71
	} else {
		goto L210
	}
L210:
	;
	if v1168 != 0 {
		v1802 = v1104
		v1807 = v365
		v1827 = v1102
		goto L67
	} else {
		goto L211
	}
L211:
	;
	v1701 = v1102
	goto L191
L212:
	;
	v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	if v1059 == int32(0) {
		goto L215
	} else {
		goto L216
	}
L213:
	;
	goto L214
L214:
	;
	if base.B2i32(v111&int32(-2) == int32(46))&base.B2i32(v393 == v1058) != 0 {
		v1701 = v1102
		goto L191
	} else {
		goto L241
	}
L215:
	;
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1172)), 116, 4)))
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 12, 4)))
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v1181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 0, 4)))
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1181)), 48, 4)))
	v1183 = m.T0[v1182].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1176, int32(8721970), int32(11), v1180)
	mBase = m.M
	v1184 = m.ExcPending
	if v1184 != 0 {
		goto L71
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 744, 4)))
	if v1185 == int32(0) {
		goto L200
	} else {
		goto L219
	}
L218:
	;
	goto L200
L219:
	;
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v1195 = F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb(m, l0, v393, v1110, int32(0), v39+int32(672), v39+int32(1976))
	mBase = m.M
	v1196 = m.ExcPending
	if v1196 != 0 {
		goto L71
	} else {
		goto L221
	}
L220:
	;
	v1233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 556, 4)))
	if v1234 != int32(5) {
		goto L200
	} else {
		goto L235
	}
L221:
	;
	if v1195 != 0 {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 672, 4)))
	if v1197 == int32(1) {
		goto L225
	} else {
		goto L226
	}
L223:
	;
	goto L224
L224:
	;
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1172)), 116, 4)))
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 12, 4)))
	v1227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1224)), 0, 4)))
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1227)), 48, 4)))
	v1229 = m.T0[v1228].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1224, int32(8742126), int32(5), v1189)
	mBase = m.M
	v1230 = m.ExcPending
	if v1230 != 0 {
		goto L71
	} else {
		goto L234
	}
L225:
	;
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1172)), 116, 4)))
	v1201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200)), 12, 4)))
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1201)), 0, 4)))
	v1205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1204)), 48, 4)))
	v1206 = m.T0[v1205].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1201, int32(8722012), int32(4), v1189)
	mBase = m.M
	v1207 = m.ExcPending
	if v1207 != 0 {
		goto L71
	} else {
		goto L228
	}
L226:
	;
	goto L227
L227:
	;
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1172)), 116, 4)))
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208)), 12, 4)))
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 0, 4)))
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 48, 4)))
	v1212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1976, 1))))
	if v1212 == int32(1) {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	goto L220
L229:
	;
	v1217 = m.T0[v1211].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1209, int32(8784223), int32(8), v1189)
	mBase = m.M
	v1218 = m.ExcPending
	if v1218 != 0 {
		goto L71
	} else {
		goto L232
	}
L230:
	;
	goto L231
L231:
	;
	v1221 = m.T0[v1211].(func(*base.Module, int32, int32, int32, int32) int32)(m, v1209, int32(8781794), int32(10), v1189)
	mBase = m.M
	v1222 = m.ExcPending
	if v1222 != 0 {
		goto L71
	} else {
		goto L233
	}
L232:
	;
	goto L220
L233:
	;
	goto L220
L234:
	;
	goto L220
L235:
	;
	v1237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233)), 8, 4)))
	if v1237 == int32(1146) {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	F__ZN3THD11clear_errorEb(m, l0)
	mBase = m.M
	v1245 = m.ExcPending
	if v1245 != 0 {
		goto L71
	} else {
		goto L240
	}
L237:
	;
	if v1237 == int32(4089) {
		goto L236
	} else {
		goto L238
	}
L238:
	;
	if v1237 != int32(1347) {
		goto L200
	} else {
		goto L239
	}
L239:
	;
	goto L236
L240:
	;
	v1683 = v1102
	goto L193
L241:
	;
	goto L201
L242:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 16, 8))) = int64(0)
	v1248, v1248__h = 0x0, 0x0
	v1249 = int32(0)
	base.Simd_p_v128_store(m, v334, v1249, v1248, v1248__h)
	base.Simd_p_v128_store(m, v336, v1249, v1248, v1248__h)
	base.Simd_p_v128_store(m, v336, int32(16), v1248, v1248__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1360, 4))) = v1249
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 472, 1))) = uint8(v1249)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 668, 4))) = v1249
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 272, 1))) = uint8(v1249)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 468, 4))) = v1249
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 268, 2))) = uint16(v1249)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 264, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 256, 4))) = v1249
	v1273 = int32(16780264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 252, 4))) = v1273
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 260, 4))) = v39 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 232, 4))) = v1273
	base.MemoryFill(m, v39+int32(672), v1249, int32(1304))
	base.MemoryFill(m, v39+int32(1976), v1249, int32(712))
	goto L246
L243:
	;
	v1655 = v1102
	goto L244
L244:
	;
	v1656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v1656 == int32(6) {
		v1693 = v1655
		goto L192
	} else {
		goto L355
	}
L245:
	;
	v1634 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2160, 1))))
	if v1634 == int32(1) {
		goto L346
	} else {
		goto L347
	}
L246:
	;
	v1292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v1292 != 0 {
		goto L250
	} else {
		goto L251
	}
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601)), 0, 4))) = int32(0)
	v1629 = v1534
	v1633 = v1537
	goto L245
L248:
	;
	v1608 = int32(m.ExcTag)
	v1609 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v39
	v1612 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2160, 1))))
	if v1612 == int32(1) {
		goto L338
	} else {
		goto L339
	}
L249:
	;
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v332, int32(2), v1348, v1346, int32(2), int32(1), int32(8701534), int32(5168))
	mBase = m.M
	v1354 = m.ExcPending
	if v1354 != 0 {
		goto L248
	} else {
		goto L255
	}
L250:
	;
	v1294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 4, 4)))
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1300)), 36, 4)))
	v1302 = m.T0[v1301].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v1294, v1295, v39+int32(472), int32(192))
	mBase = m.M
	v1303 = m.ExcPending
	if v1303 != 0 {
		goto L248
	} else {
		goto L253
	}
L251:
	;
	goto L252
L252:
	;
	v1340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 700, 8))) = v1340
	v1343 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 692, 8))) = v1343
	v1346 = base.I32_wrap_i64(v1340)
	v1348 = base.I32_wrap_i64(v1343)
	goto L249
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 668, 4))) = v1302
	v1308 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(472)+v1302)), 0, 1))) = uint8(v1308)
	v1310 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 668, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 692, 8))) = v1310<<(uint(int64(32))%64) | base.I64_extend_i32_u(v39+int32(472))
	v1316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 0, 4)))
	v1317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1110)), 4, 4)))
	v1322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
	v1323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 36, 4)))
	v1324 = m.T0[v1323].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v1316, v1317, v39+int32(272), int32(192))
	mBase = m.M
	v1325 = m.ExcPending
	if v1325 != 0 {
		goto L248
	} else {
		goto L254
	}
L254:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 468, 4))) = v1324
	v1328 = v39 + int32(272)
	v1330 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1328+v1324)), 0, 1))) = uint8(v1330)
	v1332 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 468, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 700, 8))) = v1332<<(uint(int64(32))%64) | base.I64_extend_i32_u(v39+int32(272))
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 692, 4)))
	v1346 = v1328
	v1348 = v1339
	goto L249
L255:
	;
	if v79 != 0 {
		goto L257
	} else {
		goto L258
	}
L256:
	;
	if v1361 != 0 {
		goto L262
	} else {
		goto L263
	}
L257:
	;
	v1355 = F__ZN11MDL_context16try_acquire_lockEP11MDL_request(m, v319, v332)
	mBase = m.M
	v1356 = m.ExcPending
	if v1356 != 0 {
		goto L248
	} else {
		goto L260
	}
L258:
	;
	goto L259
L259:
	;
	v1357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
	v1359 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v319, v332, base.F64_convert_i32_u(v1357))
	mBase = m.M
	v1360 = m.ExcPending
	if v1360 != 0 {
		goto L248
	} else {
		goto L261
	}
L260:
	;
	v1361 = v1355
	goto L256
L261:
	;
	v1361 = v1359
	goto L256
L262:
	;
	v1629 = int32(1)
	v1633 = v1102
	goto L245
L263:
	;
	goto L264
L264:
	;
	v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1444, 4)))
	if v1363 == int32(0) {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v1366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v1367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 0, 4)))
	v1368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1367)), 2736, 4)))
	v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 692, 4)))
	v1370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 700, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = v1370
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v1369
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1684), v1368, v39)
	mBase = m.M
	v1376 = m.ExcPending
	if v1376 != 0 {
		goto L248
	} else {
		goto L268
	}
L266:
	;
	goto L267
L267:
	;
	v1378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 40, 4)))
	v1380 = v1378 & int32(2097152)
	if v1380 != 0 {
		goto L270
	} else {
		goto L271
	}
L268:
	;
	v1629 = int32(0)
	v1633 = v1102
	goto L245
L269:
	;
	F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, v319, v39+int32(124))
	mBase = m.M
	v1539 = m.ExcPending
	if v1539 != 0 {
		goto L248
	} else {
		goto L316
	}
L270:
	;
	v1382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412708, 0, 4)))
	v1384 = int32(0)
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v1382, v330, int32(4096), v1384, v1384)
	mBase = m.M
	v1387 = m.ExcPending
	if v1387 != 0 {
		goto L248
	} else {
		goto L273
	}
L271:
	;
	goto L272
L272:
	;
	v1413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v1415 = v39 + int32(252)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4))) = v1415
	v1420 = v39 + int32(232)
	v1421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 8, 4))) = v1421
	v1423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 4, 4))) = v1423
	v1425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 12, 4))) = v1425
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1415)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1427
	v1429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1415)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v1429
	v1431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1415)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v1431
	goto L281
L273:
	;
	v1391 = F__ZN19Table_triggers_list12check_n_loadEP3THDPK25st_mysql_const_lex_stringS4_P5TABLEb(m, l0, v393, v1110, v39+int32(1976), int32(1))
	mBase = m.M
	v1392 = m.ExcPending
	if v1392 != 0 {
		goto L248
	} else {
		goto L274
	}
L274:
	;
	if v1391 != 0 {
		v1408 = int32(0)
		goto L275
	} else {
		goto L276
	}
L275:
	;
	F_free_root(m, v330, int32(0))
	mBase = m.M
	v1412 = m.ExcPending
	if v1412 != 0 {
		goto L248
	} else {
		goto L280
	}
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 820, 4))) = v39 + int32(1976)
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
	v1401 = m.T0[v1400].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v39+int32(672), v43, int32(0), v393, v1110)
	mBase = m.M
	v1402 = m.ExcPending
	if v1402 != 0 {
		goto L248
	} else {
		goto L277
	}
L277:
	;
	v1403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2116, 4)))
	if v1403 == int32(0) {
		v1408 = v1401
		goto L275
	} else {
		goto L278
	}
L278:
	;
	F__ZN19Table_triggers_listD2Ev(m, v1403)
	mBase = m.M
	v1407 = m.ExcPending
	if v1407 != 0 {
		goto L248
	} else {
		goto L279
	}
L279:
	;
	v1408 = v1401
	goto L275
L280:
	;
	v1534 = v1408
	v1537 = v1102
	goto L269
L281:
	;
	v1437 = F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m, l0, v39+int32(672), int32(3), int32(0))
	mBase = m.M
	v1438 = m.ExcPending
	if v1438 != 0 {
		goto L248
	} else {
		goto L282
	}
L282:
	;
	if v1437 == int32(0) {
		goto L283
	} else {
		goto L284
	}
L283:
	;
	v1441 = int32(0)
	v1442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v1443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1442)), 8, 4)))
	if v1443 == int32(1146) {
		v1534 = v1441
		v1537 = v1413
		goto L269
	} else {
		goto L286
	}
L284:
	;
	goto L285
L285:
	;
	v1470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1437)), 727, 1))))
	if v1470 == int32(1) {
		goto L297
	} else {
		goto L298
	}
L286:
	;
	if v1443 == int32(1347) {
		v1534 = v1441
		v1537 = v1413
		goto L269
	} else {
		goto L287
	}
L287:
	;
	if v1443 == int32(4089) {
		v1534 = v1441
		v1537 = v1413
		goto L269
	} else {
		goto L288
	}
L288:
	;
	v1450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 42, 1))))
	if v1450&int32(64) != 0 {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	F__ZL24get_table_engine_for_i_sP3THDPcP10TABLE_LISTPK25st_mysql_const_lex_stringS6_(m, l0, v39+int32(160), v39+int32(672), v393, v1110)
	mBase = m.M
	v1458 = m.ExcPending
	if v1458 != 0 {
		goto L248
	} else {
		goto L292
	}
L290:
	;
	goto L291
L291:
	;
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1442)), 556, 4)))
	if v1465 != int32(5) {
		v1534 = v1441
		v1537 = v1413
		goto L269
	} else {
		goto L294
	}
L292:
	;
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
	v1463 = m.T0[v1462].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v39+int32(672), v43, int32(1), v393, v1110)
	mBase = m.M
	v1464 = m.ExcPending
	if v1464 != 0 {
		goto L248
	} else {
		goto L293
	}
L293:
	;
	v1534 = v1463
	v1537 = v1413
	goto L269
L294:
	;
	F__Z24convert_error_to_warningP3THD(m, l0)
	mBase = m.M
	v1469 = m.ExcPending
	if v1469 != 0 {
		goto L248
	} else {
		goto L295
	}
L295:
	;
	v1534 = v1441
	v1537 = v1413
	goto L269
L296:
	;
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v1437)
	mBase = m.M
	v1533 = m.ExcPending
	if v1533 != 0 {
		goto L248
	} else {
		goto L315
	}
L297:
	;
	v1474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 40, 4)))
	if v1474&int32(65536) != 0 {
		v1530 = int32(0)
		goto L296
	} else {
		goto L300
	}
L298:
	;
	goto L299
L299:
	;
	v1494 = int32(0)
	v1496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10344, 4)))
	v1501 = F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE(m, l0, v1437, v1110, v1494, int32(32776), v1496, v39+int32(1976), v1494, v1494)
	mBase = m.M
	v1502 = m.ExcPending
	if v1502 != 0 {
		goto L248
	} else {
		goto L305
	}
L300:
	;
	if v1474&int32(262144) != 0 {
		v1530 = int32(1)
		goto L296
	} else {
		goto L301
	}
L301:
	;
	v1483 = F__Z15mysql_make_viewP3THDP11TABLE_SHAREP10TABLE_LISTb(m, l0, v1437, v39+int32(672), int32(1))
	mBase = m.M
	v1484 = m.ExcPending
	if v1484 != 0 {
		goto L248
	} else {
		goto L302
	}
L302:
	;
	if v1483 != 0 {
		v1530 = int32(0)
		goto L296
	} else {
		goto L303
	}
L303:
	;
	v1486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1437)), 727, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 916, 4))) = v1486
	v1491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
	v1492 = m.T0[v1491].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v39+int32(672), v43, int32(0), v393, v1110)
	mBase = m.M
	v1493 = m.ExcPending
	if v1493 != 0 {
		goto L248
	} else {
		goto L304
	}
L304:
	;
	v1530 = v1492
	goto L296
L305:
	;
	if v1501 != 0 {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v1503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v1504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1503)), 8, 4)))
	if v1504 == int32(1146) {
		goto L309
	} else {
		goto L310
	}
L307:
	;
	goto L308
L308:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1976, 4))) = v1437
	v1513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1437)), 727, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 916, 4))) = v1513
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 820, 4))) = v39 + int32(1976)
	v1521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
	v1522 = m.T0[v1521].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v39+int32(672), v43, int32(0), v393, v1110)
	mBase = m.M
	v1523 = m.ExcPending
	if v1523 != 0 {
		goto L248
	} else {
		goto L313
	}
L309:
	;
	v1530 = int32(0)
	goto L296
L310:
	;
	if v1504 == int32(4089) {
		goto L309
	} else {
		goto L311
	}
L311:
	;
	if v1504 != int32(1347) {
		v1530 = v1501
		goto L296
	} else {
		goto L312
	}
L312:
	;
	goto L309
L313:
	;
	F__Z8closefrmP5TABLE(m, v39+int32(1976))
	mBase = m.M
	v1527 = m.ExcPending
	if v1527 != 0 {
		goto L248
	} else {
		goto L314
	}
L314:
	;
	v1530 = base.B2i32(v1522 != int32(0))
	goto L296
L315:
	;
	v1534 = v1530
	v1537 = v1413
	goto L269
L316:
	;
	if v1380 == int32(0) {
		goto L317
	} else {
		goto L318
	}
L317:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4))) = v1537
	v1544 = v39 + int32(252)
	v1546 = v39 + int32(232)
	v1547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 8, 4))) = v1547
	v1549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 4, 4))) = v1549
	v1551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1544)), 12, 4))) = v1551
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1546)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1553
	v1555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1546)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v1555
	v1557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1546)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v1557
	goto L320
L318:
	;
	goto L319
L319:
	;
	v1563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
	if v1563 != 0 {
		v1629 = v1534
		v1633 = v1537
		goto L245
	} else {
		goto L322
	}
L320:
	;
	F__ZN11Query_arena10free_itemsEv(m, v39+int32(252))
	mBase = m.M
	v1562 = m.ExcPending
	if v1562 != 0 {
		goto L248
	} else {
		goto L321
	}
L321:
	;
	goto L319
L322:
	;
	v1564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v1565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 556, 4)))
	if v1565 == int32(5) {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	v1568 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 544, 8))) = v1568
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 8, 8))) = v1568
	v1572 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 17, 2))) = uint16(v1572)
	v1574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 564, 1))))
	if v1574 == v1572 {
		goto L327
	} else {
		goto L328
	}
L324:
	;
	goto L325
L325:
	;
	v1591 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v1591)
	v1593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v1593 == int32(2) {
		goto L333
	} else {
		goto L334
	}
L326:
	;
	goto L325
L327:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 536, 8))) = int64(0)
	goto L329
L328:
	;
	goto L329
L329:
	;
	v1581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 688, 4)))
	v1582 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1581)), 80, 4))) = v1582
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 16, 1))) = uint8(v1582)
	v1586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 560, 4)))
	v1588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 564, 1))))
	if v1588 != 0 {
		goto L330
	} else {
		goto L331
	}
L330:
	;
	v1589 = v1586
	goto L332
L331:
	;
	v1589 = v1582
	goto L332
L332:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 556, 4))) = v1589
	goto L326
L333:
	;
	F__ZN3THD12reset_killedEv(m, l0)
	mBase = m.M
	v1597 = m.ExcPending
	if v1597 != 0 {
		goto L248
	} else {
		goto L336
	}
L334:
	;
	goto L335
L335:
	;
	v1598 = m.G1
	v1601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1598+int32(368))), 0, 4)))
	goto L337
L336:
	;
	goto L335
L337:
	;
	goto L247
L338:
	;
	v1615 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2160, 1))) = uint8(v1615)
	goto L341
L339:
	;
	goto L340
L340:
	;
	{
		m.ExcTag = uint32(v1608)
		m.ExcVals[0] = uint64(v1609)
		m.ExcPending = 1
	}
	goto L71
L341:
	;
	v1617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2144, 4)))
	F_my_free(m, v1617)
	mBase = m.M
	v1619 = m.ExcPending
	if v1619 != 0 {
		goto L343
	} else {
		goto L344
	}
L342:
	;
	goto L340
L343:
	;
	m.ExcPending = 0
	m.G0 = v39
	F__ZSt9terminatev(m)
	mBase = m.M
	v1625 = m.ExcPending
	if v1625 != 0 {
		goto L71
	} else {
		goto L345
	}
L344:
	;
	goto L342
L345:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L346:
	;
	v1637 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2160, 1))) = uint8(v1637)
	goto L349
L347:
	;
	goto L348
L348:
	;
	if v1629 == int32(0) {
		v1701 = v1633
		goto L191
	} else {
		goto L354
	}
L349:
	;
	v1639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2144, 4)))
	F_my_free(m, v1639)
	mBase = m.M
	v1641 = m.ExcPending
	if v1641 != 0 {
		goto L351
	} else {
		goto L352
	}
L350:
	;
	goto L348
L351:
	;
	m.ExcPending = 0
	m.G0 = v39
	F__ZSt9terminatev(m)
	mBase = m.M
	v1647 = m.ExcPending
	if v1647 != 0 {
		goto L71
	} else {
		goto L353
	}
L352:
	;
	goto L350
L353:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L354:
	;
	v1655 = v1633
	goto L244
L355:
	;
	v1659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
	if v1659 != 0 {
		v1802 = v1104
		v1807 = v365
		v1827 = v1655
		goto L67
	} else {
		goto L356
	}
L356:
	;
	v1665 = F__ZL25fill_schema_table_by_openP3THDP11st_mem_rootbP5TABLEP15st_schema_tableP25st_mysql_const_lex_stringS8_P18Open_tables_backupb(m, l0, v39+int32(48), int32(0), v43, v41, v393, v1110, v39+int32(84), v79)
	mBase = m.M
	v1666 = m.ExcPending
	if v1666 != 0 {
		goto L71
	} else {
		goto L357
	}
L357:
	;
	if v1665 != 0 {
		v1802 = v1104
		v1807 = v365
		v1827 = v1655
		goto L67
	} else {
		goto L358
	}
L358:
	;
	F_free_root(m, v39+int32(48), int32(2))
	mBase = m.M
	v1671 = m.ExcPending
	if v1671 != 0 {
		goto L71
	} else {
		goto L359
	}
L359:
	;
	v1683 = v1655
	goto L193
L360:
	;
	if v1675 != 0 {
		v1701 = v1102
		goto L191
	} else {
		goto L361
	}
L361:
	;
	v1683 = v1102
	goto L193
L362:
	;
	v1693 = v1683
	goto L192
L363:
	;
	F_delete_dynamic(m, v39+int32(20))
	mBase = m.M
	v1747 = m.ExcPending
	if v1747 != 0 {
		goto L365
	} else {
		goto L366
	}
L364:
	;
	{
		m.ExcTag = uint32(v1740)
		m.ExcVals[0] = uint64(v1741)
		m.ExcPending = 1
	}
	goto L8
L365:
	;
	m.ExcPending = 0
	m.G0 = v39
	F__ZSt9terminatev(m)
	mBase = m.M
	v1753 = m.ExcPending
	if v1753 != 0 {
		goto L8
	} else {
		goto L367
	}
L366:
	;
	goto L364
L367:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L368:
	;
	F_delete_dynamic(m, v39+int32(20))
	mBase = m.M
	v1831 = m.ExcPending
	if v1831 != 0 {
		goto L370
	} else {
		goto L371
	}
L369:
	;
	if v1802 == int32(0) {
		v365 = v1807
		v369 = v369 + int32(1)
		v385 = v1827
		goto L61
	} else {
		goto L373
	}
L370:
	;
	m.ExcPending = 0
	m.G0 = v39
	F__ZSt9terminatev(m)
	mBase = m.M
	v1837 = m.ExcPending
	if v1837 != 0 {
		goto L8
	} else {
		goto L372
	}
L371:
	;
	goto L369
L372:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L373:
	;
	goto L62
L374:
	;
	F_free_root(m, v39+int32(48), int32(0))
	mBase = m.M
	v1886 = m.ExcPending
	if v1886 != 0 {
		goto L8
	} else {
		goto L375
	}
L375:
	;
	goto L7
L376:
	;
	F_delete_dynamic(m, v39+int32(132))
	mBase = m.M
	v1930 = m.ExcPending
	if v1930 != 0 {
		goto L378
	} else {
		goto L379
	}
L377:
	;
	{
		m.ExcTag = uint32(v1923)
		m.ExcVals[0] = uint64(v1924)
		m.ExcPending = 1
	}
	goto L1
L378:
	;
	m.ExcPending = 0
	m.G0 = v39
	F__ZSt9terminatev(m)
	mBase = m.M
	v1936 = m.ExcPending
	if v1936 != 0 {
		goto L1
	} else {
		goto L380
	}
L379:
	;
	goto L377
L380:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L381:
	;
	F_delete_dynamic(m, v39+int32(132))
	mBase = m.M
	v1941 = m.ExcPending
	if v1941 != 0 {
		goto L383
	} else {
		goto L384
	}
L382:
	;
	m.G0 = v39 + int32(2688)
	return v1857
L383:
	;
	m.ExcPending = 0
	m.G0 = v39
	F__ZSt9terminatev(m)
	mBase = m.M
	v1947 = m.ExcPending
	if v1947 != 0 {
		goto L1
	} else {
		goto L385
	}
L384:
	;
	goto L382
L385:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z14is_locked_viewP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(528)
	m.G0 = v7
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v15 = F__ZN11MDL_context13is_lock_ownerEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type(m, l0+int32(296), int32(2), v12, v13, int32(1))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 == int32(0) {
			v48 = v3
			m.G0 = v7 + int32(528)
			return v48
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
			v26 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v7, int32(512), v22, v23, int32(27399392), int32(0))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v28 = int32(0)
				v30 = F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string(m, l0, v7, v28, v28)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v30 == int32(3) {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 304, 4)))
						if v34 != 0 {
							v36 = int32(0)
							F_my_error(m, int32(1168), v36, v36)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return int32(0)
							} else {
								v48 = v3
								m.G0 = v7 + int32(528)
								return v48
							}
						} else {
							v42 = F__Z13tdc_open_viewP3THDP10TABLE_LISTj(m, l0, l1, int32(1048576))
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return int32(0)
							} else {
								if v42 == int32(0) {
									v48 = int32(1)
								} else {
									v48 = int32(0)
								}
								m.G0 = v7 + int32(528)
								return v48
							}
						}
					} else {
						v48 = int32(0)
						m.G0 = v7 + int32(528)
						return v48
					}
				}
			}
		}
	}
}
func F__Z14lock_prdt_lockP11buf_block_tP9lock_prdtP12dict_index_t9lock_modejP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v46 int64
	_ = v46
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v78 int64
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	var v285 int64
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v297 int32
	_ = v297
	var v304 int64
	_ = v304
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v323 int64
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int64
	_ = v347
	var v349 int64
	_ = v349
	var v354 int32
	_ = v354
	var v361 int32
	_ = v361
	var v362 int64
	_ = v362
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v390 int32
	_ = v390
	var v398 int64
	_ = v398
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v422 int32
	_ = v422
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v435 int64
	_ = v435
	var v439 int32
	_ = v439
	var v452 int32
	_ = v452
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = int32(40)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v16)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v16)), 0, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1592, 1))))
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 37, 1))))
	if v24&int32(64) != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	goto L6
L4:
	;
	goto L140
L5:
	;
	goto L137
L6:
	;
	goto L9
L8:
	;
	v434 = int32(m.ExcTag)
	v435 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN9LockGuardD2Ev(m, v431)
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L135
	} else {
		goto L136
	}
L9:
	;
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v31 = F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m, v14+int32(12), int32(27585520), v30)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v34 != 0 {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	v431 = int32(0)
	goto L8
L12:
	;
	goto L10
L13:
	;
	if v247 != 0 {
		goto L92
	} else {
		goto L93
	}
L14:
	;
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 68, 8))) = v285
	goto L4
L15:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(48))), 0, 4)))
	if v253 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L16:
	;
	goto L37
L17:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v84 != v21 {
		goto L16
	} else {
		goto L32
	}
L18:
	;
	v39 = v34
	goto L21
L19:
	;
	goto L20
L20:
	;
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v80 = int32(0)
	v82 = F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb(m, int32(16872520), int32(8194), v78, v79, v80, l2, v21, v80)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		v431 = v31
		goto L8
	} else {
		goto L31
	}
L21:
	;
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 40, 8)))
	if v30 == v46 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	v51 = v39
	goto L26
L24:
	;
	goto L25
L25:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	if v64 != 0 {
		v39 = v64
		goto L21
	} else {
		goto L30
	}
L26:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
	if v59 == int32(0) {
		goto L17
	} else {
		goto L28
	}
L27:
	;
	goto L16
L28:
	;
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 40, 8)))
	if v62 != v30 {
		v51 = v59
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	goto L22
L31:
	;
	v278 = v82
	goto L14
L32:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 56, 4)))
	if v86 != int32(8194) {
		goto L16
	} else {
		goto L33
	}
L33:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(48))), 0, 4)))
	if v91 == int32(0) {
		goto L16
	} else {
		goto L34
	}
L34:
	;
	v96 = F__ZL20lock_prdt_consistentP9lock_prdtS0_m(m, v39+int32(68), l1)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		v431 = v31
		goto L8
	} else {
		goto L35
	}
L35:
	;
	if v96 != 0 {
		goto L15
	} else {
		goto L36
	}
L36:
	;
	goto L16
L37:
	;
	v99 = v21 + int32(88)
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	if v106&int32(15) == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L13
L41:
	;
	v112 = int32(10)
	v114 = base.AtomicRmwCmpxchg32(m, v99, int32(4), int32(0), v112)
	v247 = v114 & v112
	goto L40
L42:
	;
	goto L43
L43:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v120 = v118 & int32(1073741823)
	v121 = m.G1
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+int32(4))), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 20, 4)))
	if v120 != v125 {
		goto L48
	} else {
		goto L49
	}
L44:
	;
	v247 = v240
	goto L40
L45:
	;
	v240 = v234
	goto L44
L46:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4))) = v210
	v213 = v124 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 12, 4))) = v213
	v216 = v21 + int32(104)
	if v210 != v213 {
		goto L83
	} else {
		goto L84
	}
L47:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
	if v197 == int32(0) {
		v207 = v194
		goto L46
	} else {
		goto L79
	}
L48:
	;
	v150 = int32(56)
	if v120 == int32(1073741822) {
		v234 = v150
		goto L45
	} else {
		goto L55
	}
L49:
	;
	if v117&int32(8) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	if v117&int32(3) != int32(1) {
		goto L48
	} else {
		goto L53
	}
L51:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4)))
	if int32(0) <= v131 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4))) = int32(0)
	v194 = v118 & int32(1073741824)
	goto L47
L53:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v143) {
		v234 = int32(6)
		goto L45
	} else {
		goto L54
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4))) = v143 + int32(1)
	v240 = int32(0)
	goto L44
L55:
	;
	if v120 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v117&int32(128) != 0 {
		goto L62
	} else {
		goto L63
	}
L57:
	;
	if v118 == int32(0) {
		goto L56
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v240 = int32(10)
	goto L44
L60:
	;
	if v117&int32(4) != 0 {
		goto L56
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 76, 4)))
	if v162 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v175 = v125
	goto L64
L64:
	;
	v180 = base.AtomicRmwCmpxchg32(m, v99, int32(4), v118, v175|v118&int32(1073741824))
	if v118 != v180 {
		goto L71
	} else {
		goto L72
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 76, 4))) = int32(-12)
	goto L67
L66:
	;
	goto L67
L67:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 80, 4))) = v21 + int32(104)
	if v167 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v173 = v125 | int32(-2147483648)
	goto L70
L69:
	;
	v173 = v125
	goto L70
L70:
	;
	v175 = v173
	goto L64
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 80, 4))) = int32(0)
	v184 = int32(12)
	if v117&v184 == v184 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L73
L73:
	;
	if v117&int32(8) == int32(0) {
		v207 = v118
		goto L46
	} else {
		goto L78
	}
L74:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
	if v188 != 0 {
		v234 = v150
		goto L45
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v240 = int32(10)
	goto L44
L77:
	;
	goto L76
L78:
	;
	v194 = v118
	goto L47
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 80, 4))) = int32(0)
	if v117&int32(4) != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v206 = int32(56)
	goto L82
L81:
	;
	v206 = int32(10)
	goto L82
L82:
	;
	v240 = v206
	goto L44
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210-int32(4))), 0, 4))) = v216
	goto L85
L84:
	;
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 72, 4))) = v216
	v222 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 80, 4))) = v222
	if v207 == v222 {
		v234 = v222
		goto L45
	} else {
		goto L86
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4))) = int32(0)
	v234 = int32(62)
	goto L45
L87:
	;
	v261 = int32(1)
	v262 = v260 | v261
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 64, 1))) = uint8(v262)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 1328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 1328, 4))) = v265 + v261
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 1332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 1332, 4))) = v270 + v261
	v278 = v39
	goto L14
L88:
	;
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 64, 1))))
	v260 = v256
	goto L87
L89:
	;
	goto L90
L90:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 64, 1))))
	if v257&int32(1) != 0 {
		goto L4
	} else {
		goto L91
	}
L91:
	;
	v260 = v257
	goto L87
L92:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v99)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		v431 = v31
		goto L8
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	if v290 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	goto L94
L96:
	;
	F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb(m, int32(8194), l0, l2, v21, l1, int32(1))
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		v431 = v31
		goto L8
	} else {
		goto L134
	}
L97:
	;
	v297 = v290
	goto L99
L98:
	;
	if v377 == int32(0) {
		goto L96
	} else {
		goto L125
	}
L99:
	;
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 40, 8)))
	if v304 != v30 {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	v317 = v297
	v323 = v30
	goto L107
L101:
	;
	goto L100
L102:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 16, 4)))
	if v312 != 0 {
		v297 = v312
		goto L99
	} else {
		goto L106
	}
L103:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 48, 4)))
	if v306 == int32(0) {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 64, 1))))
	if v309&int32(1) != 0 {
		goto L101
	} else {
		goto L105
	}
L105:
	;
	goto L102
L106:
	;
	v377 = v290
	goto L98
L107:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4)))
	if v324 != v21 {
		v349 = v323
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
	v377 = v373
	goto L98
L109:
	;
	v354 = v317
	goto L117
L110:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 56, 4)))
	if v326&int32(2304) != 0 {
		v349 = v323
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326&int32(7)*int32(5)+int32(16856690))), 0, 1))))
	if v335 == int32(0) {
		v349 = v323
		goto L109
	} else {
		goto L112
	}
L112:
	;
	if v326&int32(16384) != 0 {
		goto L5
	} else {
		goto L113
	}
L113:
	;
	v340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 72, 2))))
	v341 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	if v340 != v341 {
		v349 = v323
		goto L109
	} else {
		goto L114
	}
L114:
	;
	v345 = F__ZL20lock_prdt_consistentP9lock_prdtS0_m(m, v317+int32(68), l1)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		v431 = v31
		goto L8
	} else {
		goto L115
	}
L115:
	;
	if v345 != 0 {
		goto L5
	} else {
		goto L116
	}
L116:
	;
	v347 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 40, 8)))
	v349 = v347
	goto L109
L117:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 16, 4)))
	if v361 != 0 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	goto L108
L119:
	;
	v362 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 40, 8)))
	if v362 != v349 {
		v354 = v361
		goto L117
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	goto L118
L122:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 48, 4)))
	if v364 == int32(0) {
		v354 = v361
		goto L117
	} else {
		goto L123
	}
L123:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 64, 1))))
	if v367&int32(1) == int32(0) {
		v354 = v361
		goto L117
	} else {
		goto L124
	}
L124:
	;
	v317 = v361
	v323 = v349
	goto L107
L125:
	;
	v390 = v377
	goto L126
L126:
	;
	v398 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 40, 8)))
	if v398 != v30 {
		goto L129
	} else {
		goto L130
	}
L127:
	;
	goto L96
L128:
	;
	goto L127
L129:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 16, 4)))
	if v406 != 0 {
		v390 = v406
		goto L126
	} else {
		goto L133
	}
L130:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 48, 4)))
	if v400 == int32(0) {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 64, 1))))
	if v403&int32(1) != 0 {
		goto L128
	} else {
		goto L132
	}
L132:
	;
	goto L129
L133:
	;
	goto L128
L134:
	;
	goto L5
L135:
	;
	return
L136:
	;
	{
		m.ExcTag = uint32(v434)
		m.ExcVals[0] = uint64(v435)
		m.ExcPending = 1
	}
	goto L135
L137:
	;
	v452 = F___pthread_mutex_unlock(m, v99)
	mBase = m.M
	goto L138
L138:
	;
	goto L4
L140:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v470 = int32(27585440)
	v471 = F___pthread_mutex_lock(m, v470)
	mBase = m.M
	v474 = base.AtomicRmwSub32(m, v467&int32(-64), int32(0), int32(-2147483648))
	v476 = F_pthread_cond_signal(m, int32(27585464))
	mBase = m.M
	v478 = F___pthread_mutex_unlock(m, v470)
	mBase = m.M
	goto L143
L141:
	;
	goto L144
L143:
	;
	goto L141
L144:
	;
	v482 = int32(27585408)
	goto L148
L145:
	;
	goto L1
L147:
	;
	goto L145
L148:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 4, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585408, 0, 4)))
	v494 = int32(1)
	v498 = v493 & int32(2147483647)
	if v498 != v494 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	if v505 != 0 {
		goto L157
	} else {
		goto L158
	}
L150:
	;
	v501 = v493 - v494
	goto L152
L151:
	;
	v501 = int32(0)
	goto L152
L152:
	;
	if v498 != int32(2147483647) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v505 = v501
	goto L155
L154:
	;
	v505 = int32(0)
	goto L155
L155:
	;
	v507 = base.AtomicRmwCmpxchg32(m, v482, int32(0), v493, v505)
	if v507 != v493 {
		goto L148
	} else {
		goto L156
	}
L156:
	;
	goto L149
L157:
	;
	goto L147
L158:
	;
	v509 = int32(0)
	if base.B2i32(v492 == v509)&base.B2i32(v509 <= v493) != 0 {
		goto L157
	} else {
		goto L159
	}
L159:
	;
	F___wasilibc_futex_wake_wasix(m, v482, v498)
	mBase = m.M
	goto L157
}
func F__Z14max_row_lengthP5TABLEPK9st_bitmapPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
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
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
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
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int64
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int64
	_ = v69
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v76 int64
	_ = v76
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v84 int64
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 424, 4)))
	v16 = v12<<(uint(int32(1))%32) + v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 608, 4)))
	if v17 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v19 = l2 - v18
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 268, 4)))
		v26 = v22
		v27 = v17 << (uint(int32(2)) % 32)
		v28 = v16
		for {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v35<<(uint(int32(2))%32))), 0, 4)))
			v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 100, 2))))
			v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(base.Ui32(v40)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
			if int64(base.Ui64(v46)>>(uint(base.I64_extend_i32_u(v40))%64))&int64(1) == int64(0) {
				v91 = v28
			} else {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
				if v53 != 0 {
					v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 102, 1))))
					v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v19)), 0, 1))))
					v60 = v54 & v56
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
					v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 506, 1))))
					v60 = v59
				}
				if v60&int32(255) != 0 {
					v91 = v28
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
					v64 = v63 + v19
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 148, 4)))
					switch v65 - int32(1) {
					case 0:
						v69 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
						v87 = base.I32_wrap_i64(v69)
					case 1:
						v71 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
						v87 = base.I32_wrap_i64(v71)
					case 2:
						v73 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 2))))
						v76 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(2))), 0, 1))))
						v87 = base.I32_wrap_i64(v73 | v76<<(uint(int64(16))%64))
					case 3:
						v81 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))))
						v87 = base.I32_wrap_i64(v81)
					default:
						v84 = int64(0)
						v87 = base.I32_wrap_i64(v84)
					case 7:
						v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8)))
						v84 = v83
						v87 = base.I32_wrap_i64(v84)
					}
					v91 = v87 + v28 + int32(8)
				}
			}
			v95 = int32(4)
			v98 = v27 - v95
			if v98 != 0 {
				v26 = v26 + v95
				v27 = v98
				v28 = v91
				continue
			} else {
				break
			}
			break
		}
		v104 = v91
	} else {
		v104 = v16
	}
	return v104
}
func F__Z14open_table_defP3THDP11TABLE_SHAREj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v225 int64
	_ = v225
	var v228 int64
	_ = v228
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v337, v337__h uint64
	_, _ = v337, v337__h
	var v341, v341__h uint64
	_, _ = v341, v341__h
	var v345, v345__h uint64
	_, _ = v345, v345__h
	var v346 int32
	_ = v346
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v417 int32
	_ = v417
	v9 = m.G0
	v11 = v9 - int32(1056)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4))) = int32(1)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400472, 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 372, 4)))
	if base.Ui32(int32(513)) <= base.Ui32(v16+v17) {
		goto L7
	} else {
		goto L8
	}
L1:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4)))
	m.G0 = v11 + int32(1056)
	return v417
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 636, 4))) = int32(1)
	goto L1
L3:
	;
	v394 = F_my_close(m, v104, int32(16))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L28
	} else {
		goto L118
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 636, 4))) = int32(1)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4)))
	if v381 == int32(0) {
		goto L1
	} else {
		goto L115
	}
L5:
	;
	v212 = F_my_read(m, v104, v11+int32(544), int32(64), int32(4))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L28
	} else {
		goto L69
	}
L6:
	;
	v110 = int32(9)
	if l2&v110 != v110 {
		goto L4
	} else {
		goto L35
	}
L7:
	;
	v21 = m.G1
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(368))), 0, 4)))
	goto L10
L8:
	;
	goto L9
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
	v28 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(27399392)
	v32 = int32(16)
	v33 = v11 + v32
	v36 = m.G0
	v38 = v36 - v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v11
	if v27 == v28 {
		v68 = v33
		goto L12
	} else {
		goto L13
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(44)
	goto L6
L11:
	;
	if l2&int32(16) != 0 {
		goto L25
	} else {
		goto L26
	}
L12:
	;
	v73 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))) = uint8(v73)
	goto L11
L13:
	;
	v42 = v11 + int32(528)
	v43 = v33
	v45 = v27
	goto L14
L14:
	;
	if v43 == v42 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v68 = v49
	goto L12
L16:
	;
	v68 = v42
	goto L12
L17:
	;
	goto L18
L18:
	;
	v49 = v43
	v51 = v45
	goto L20
L19:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v63 + int32(4)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	if v67 != 0 {
		v43 = v49
		v45 = v67
		goto L14
	} else {
		goto L24
	}
L20:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v54)
	if v54 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L21:
	;
	v68 = v42
	goto L12
L22:
	;
	v58 = int32(1)
	v61 = v49 + v58
	if v61 != v42 {
		v49 = v61
		v51 = v51 + v58
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	goto L15
L25:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 368, 4)))
	v83 = F_fn_format(m, v11+int32(544), v79, int32(8951523), int32(27399392), int32(260))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v104 = F_my_open(m, v11+int32(16), int32(67108864), int32(0))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L28
	} else {
		goto L33
	}
L28:
	;
	return int32(0)
L29:
	;
	v88 = F_my_handler_delete_with_symlink(m, v83, int32(0))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v95 = F_fn_format(m, v11+int32(544), v79, int32(8951523), int32(8536164), int32(260))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v98 = F_my_handler_delete_with_symlink(m, v95, int32(0))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	goto L6
L33:
	;
	if int32(0) <= v104 {
		goto L5
	} else {
		goto L34
	}
L34:
	;
	goto L6
L35:
	;
	v114 = int32(0)
	v115 = m.G0
	v117 = v115 - int32(32)
	m.G0 = v117
	v121 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27458908), int32(0), 4)))))
	if v121 == v114 {
		v178 = v114
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 8, 4)))
	if v183 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L37:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 432, 4)))
	if v124 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(36))), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 276, 4)))
	if v128 == int32(0) {
		v178 = v114
		goto L36
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v176 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, l0, int32(3303), int32(1), int32(8), l1)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L28
	} else {
		goto L59
	}
L41:
	;
	v131 = m.T0[v128].(func(*base.Module, int32, int32, int32) int32)(m, v127, l0, l1)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L28
	} else {
		goto L44
	}
L42:
	;
	v168 = int32(1)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3588, 4))) = v169 + v168
	v178 = v168
	goto L36
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4))) = int32(0)
	goto L42
L44:
	;
	if v131 != int32(155) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	if v131 == int32(0) {
		goto L43
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v163 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 432, 4))) = v163
	v178 = v163
	goto L36
L48:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4)))
	if v137 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4))) = int32(5)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 432, 4)))
	F__Z13plugin_unlockP3THDP13st_plugin_int(m, int32(0), v143)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L28
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if v131 == int32(168) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L51
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 432, 4))) = int32(0)
	goto L42
L54:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 556, 4)))
	if v149 == int32(5) {
		goto L53
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4))) = v152
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 4))) = v131
	F_my_error(m, int32(1030), int32(0), v117+int32(16))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L28
	} else {
		goto L58
	}
L57:
	;
	goto L56
L58:
	;
	goto L53
L59:
	;
	v178 = v176
	goto L36
L60:
	;
	if v178 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 665, 1))))
	if (v178|(v186^int32(-1)))&int32(1) != 0 {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v192
	F_my_error(m, int32(4091), int32(0), v117)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L28
	} else {
		goto L63
	}
L63:
	;
	goto L60
L64:
	;
	F__Z16open_table_errorP11TABLE_SHARE14open_frm_errori(m, l1, int32(1), int32(44))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L28
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4)))
	m.G0 = v117 + int32(32)
	goto L2
L67:
	;
	goto L66
L68:
	;
	v373 = F_my_close(m, v104, int32(16))
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L28
	} else {
		goto L114
	}
L69:
	;
	if v212 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v216 = m.G1
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+int32(368))), 0, 4)))
	goto L73
L71:
	;
	goto L72
L72:
	;
	v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 544, 8)))
	v228 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 552, 2))))
	if v225^int64(4992616483072792916)|(v228^int64(2647)) == int64(0) {
		goto L78
	} else {
		goto L79
	}
L73:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	if v220 == int32(175) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v223 = int32(3)
	goto L76
L75:
	;
	v223 = int32(2)
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4))) = v223
	goto L68
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4))) = int32(7)
	goto L68
L78:
	;
	v234 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 727, 1))) = uint8(v234)
	if l2&int32(2) == int32(0) {
		goto L77
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 544, 1))))
	if v301 != int32(254) {
		goto L96
	} else {
		goto L97
	}
L81:
	;
	v241 = v11 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v68 - v241
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v241
	v252 = F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb(m, v11+int32(8), l1+int32(68), int32(1))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L28
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 748, 4))) = v252
	if v252 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4))) = int32(0)
	v257 = m.G0
	v259 = v257 - int32(16)
	m.G0 = v259
	v264 = F_alloc_root(m, l1+int32(68), int32(20))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L28
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4))) = int32(5)
	goto L68
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 4))) = v264
	if v264 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	m.G0 = v259 + int32(16)
	if v291 == int32(0) {
		goto L68
	} else {
		goto L94
	}
L88:
	;
	v267 = int32(0)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 748, 4)))
	v275 = F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook(m, v268, l1+int32(236), v267, int32(18629648), int32(1), int32(18544984))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L28
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v291 = int32(1)
	goto L87
L91:
	;
	if v275 == int32(0) {
		v291 = v267
		goto L87
	} else {
		goto L92
	}
L92:
	;
	v279 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4))) = v279
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4))) = v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = v281
	F_my_error(m, int32(1877), v279, v259)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L28
	} else {
		goto L93
	}
L93:
	;
	goto L90
L94:
	;
	goto L85
L95:
	;
	if l2&int32(1) == int32(0) {
		goto L100
	} else {
		goto L101
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4))) = int32(3)
	goto L68
L97:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 545, 1))))
	if v304 != int32(1) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 546, 1))))
	v308 = int32(6)
	if base.Ui32((v307-v308)&int32(255)) < base.Ui32(v308) {
		goto L95
	} else {
		goto L99
	}
L99:
	;
	goto L96
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4))) = int32(6)
	goto L68
L101:
	;
	goto L102
L102:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 554, 4)))
	if base.Ui32(v322) <= base.Ui32(int32(63)) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4))) = int32(3)
	goto L68
L104:
	;
	goto L105
L105:
	;
	v327 = int32(1048576)
	if base.Ui32(v327) <= base.Ui32(v322) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v330 = v327
	goto L108
L107:
	;
	v330 = v322
	goto L108
L108:
	;
	v332 = F_my_malloc(m, v330, int32(65552))
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L28
	} else {
		goto L109
	}
L109:
	;
	if v332 == int32(0) {
		goto L68
	} else {
		goto L110
	}
L110:
	;
	v337, v337__h = base.Simd_p_v128_load(m, v11, int32(592))
	base.Simd_p_v128_store(m, v332, int32(48), v337, v337__h)
	v341, v341__h = base.Simd_p_v128_load(m, v11, int32(576))
	base.Simd_p_v128_store(m, v332, int32(32), v341, v341__h)
	v345, v345__h = base.Simd_p_v128_load(m, v11, int32(560))
	v346 = int32(16)
	base.Simd_p_v128_store(m, v332, v346, v345, v345__h)
	v349, v349__h = base.Simd_p_v128_load(m, v11, int32(544))
	base.Simd_p_v128_store(m, v332, int32(0), v349, v349__h)
	v352 = int32(-64)
	v357 = F_my_read(m, v104, v332-v352, v330+v352, v346)
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L28
	} else {
		goto L111
	}
L111:
	;
	v359 = int32(1)
	if base.Ui32(v359) < base.Ui32(v357+v359) {
		goto L3
	} else {
		goto L112
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4))) = int32(2)
	F_my_free(m, v332)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L28
	} else {
		goto L113
	}
L113:
	;
	goto L68
L114:
	;
	goto L4
L115:
	;
	v384 = m.G1
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+int32(368))), 0, 4)))
	goto L116
L116:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 704, 4))) = v388
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 700, 4)))
	F__Z16open_table_errorP11TABLE_SHARE14open_frm_errori(m, l1, v390, v388)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L28
	} else {
		goto L117
	}
L117:
	;
	goto L1
L118:
	;
	v399 = F__ZN11TABLE_SHARE26init_from_binary_frm_imageEP3THDbPKhmS3_m(m, l1, l0, int32(0), v332, v357-int32(-64))
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L28
	} else {
		goto L119
	}
L119:
	;
	F_my_free(m, v332)
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L28
	} else {
		goto L120
	}
L120:
	;
	goto L2
}
func F__Z14que_graph_freeP10que_fork_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__Z20sym_tab_free_privateP9sym_tab_t(m, v5)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v8 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return
L5:
	;
	goto L3
L6:
	;
	F__Z24que_graph_free_recursivePv(m, l0)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L13
	}
L7:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	if v12 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v16 = v12
	goto L9
L9:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v11, v16)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L11
	}
L10:
	;
	goto L6
L11:
	;
	if v19 != 0 {
		v16 = v19
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if v29 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v31 = v29
	goto L17
L15:
	;
	goto L16
L16:
	;
	return
L17:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v28, v31)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L4
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	if v34 != 0 {
		v31 = v34
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
}
func F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64, l7 float64, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v58 float64
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v103 int64
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v126 int32
	_ = v126
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v187 int64
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int64
	_ = v211
	var v214 int32
	_ = v214
	var v216 int64
	_ = v216
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int64
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int64
	_ = v254
	var v257 int32
	_ = v257
	var v259 int64
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v415 int64
	_ = v415
	var v417 int64
	_ = v417
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v482 int64
	_ = v482
	var v484 int64
	_ = v484
	var v486 int64
	_ = v486
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v560 int64
	_ = v560
	var v562 int64
	_ = v562
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v623 int32
	_ = v623
	var v626 int64
	_ = v626
	var v628 int64
	_ = v628
	var v630 int64
	_ = v630
	var v633 int32
	_ = v633
	var v637 int32
	_ = v637
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v659 int32
	_ = v659
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v694 int32
	_ = v694
	var v703 int32
	_ = v703
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v723 int32
	_ = v723
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v761 int32
	_ = v761
	var v771 int32
	_ = v771
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v844 int32
	_ = v844
	var v849 int32
	_ = v849
	var v850 int64
	_ = v850
	var v852 int64
	_ = v852
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v900 int32
	_ = v900
	var v903 int32
	_ = v903
	var v914 int32
	_ = v914
	var v915 int64
	_ = v915
	var v917 int64
	_ = v917
	var v919 int64
	_ = v919
	var v921 int32
	_ = v921
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v939 int32
	_ = v939
	var v958 int32
	_ = v958
	var v964 int32
	_ = v964
	var v975 int32
	_ = v975
	var v994 int32
	_ = v994
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1017 int32
	_ = v1017
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1030 int32
	_ = v1030
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1044 int32
	_ = v1044
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1058 int32
	_ = v1058
	var v1063 int32
	_ = v1063
	var v1064 int64
	_ = v1064
	var v1066 int64
	_ = v1066
	var v1068 int32
	_ = v1068
	var v1071 int32
	_ = v1071
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1089 int32
	_ = v1089
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1107 int32
	_ = v1107
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1114 int32
	_ = v1114
	var v1117 int32
	_ = v1117
	var v1128 int32
	_ = v1128
	var v1129 int64
	_ = v1129
	var v1131 int64
	_ = v1131
	var v1133 int64
	_ = v1133
	var v1136 int32
	_ = v1136
	var v1140 int32
	_ = v1140
	var v1147 int32
	_ = v1147
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1161 int32
	_ = v1161
	var v1186 int32
	_ = v1186
	var v1196 int32
	_ = v1196
	var v1222 int32
	_ = v1222
	var v1224 int32
	_ = v1224
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1266 int32
	_ = v1266
	var v1269 int32
	_ = v1269
	var v1270 int32
	_ = v1270
	var v1272 int32
	_ = v1272
	var v1273 int64
	_ = v1273
	var v1275 int64
	_ = v1275
	var v1277 int32
	_ = v1277
	var v1282 int32
	_ = v1282
	var v1284 int32
	_ = v1284
	var v1285 int32
	_ = v1285
	var v1292 int32
	_ = v1292
	var v1293 int32
	_ = v1293
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1298 int32
	_ = v1298
	var v1301 int32
	_ = v1301
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1308 int32
	_ = v1308
	var v1310 int32
	_ = v1310
	var v1313 int32
	_ = v1313
	var v1337 int32
	_ = v1337
	var v1363 int32
	_ = v1363
	var v1375 int32
	_ = v1375
	var v1388 int32
	_ = v1388
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1393 int32
	_ = v1393
	var v1399 int32
	_ = v1399
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1417 int32
	_ = v1417
	var v1429 int32
	_ = v1429
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1445 int32
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1448 int32
	_ = v1448
	var v1454 int32
	_ = v1454
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1462 int64
	_ = v1462
	var v1463 int64
	_ = v1463
	var v1466 int32
	_ = v1466
	var v1469, v1469__h uint64
	_, _ = v1469, v1469__h
	var v1470 int32
	_ = v1470
	var v1508 int32
	_ = v1508
	var v1509 int32
	_ = v1509
	var v1522 int32
	_ = v1522
	var v1547 int32
	_ = v1547
	var v1549 int32
	_ = v1549
	var v1562 int32
	_ = v1562
	var v1574 int32
	_ = v1574
	var v1587 int32
	_ = v1587
	var v1592 float64
	_ = v1592
	var v1598 int32
	_ = v1598
	var v1607 int32
	_ = v1607
	var v1611 int32
	_ = v1611
	var v1614 int64
	_ = v1614
	var v1628 int32
	_ = v1628
	v10 = int32(0)
	v36 = m.G0
	v38 = v36 + int32(-64)
	m.G0 = v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v40) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v45 = F___wrap_malloc(m, v40<<(uint(int32(2))%32))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v1628 = v10
	goto L3
L3:
	;
	m.G0 = v38 - int32(-64)
	return v1628
L4:
	;
	return int32(0)
L5:
	;
	v50 = int32(base.Ui32(v40) >> (uint(int32(1)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v50<<(uint(int32(2))%32))), 0, 4))) = v50
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401184, 0, 4)))
	v58 = F_log2(m, base.F64_convert_i32_u(v40))
	mBase = m.M
	v60 = base.I32_trunc_sat_f64_u(base.F64_ceil(v58))
	if base.Ui32(int32(3)) <= base.Ui32(v56) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v40
	F__Z21sql_print_informationPKcz(m, int32(8470168), v38)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v92 = v40
	v101 = v10
	goto L10
L9:
	;
	goto L8
L10:
	;
	v103 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8))) = v103
	v105 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v105
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = v107
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v92<<(uint(int32(1))%32)&int32(-4))), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	F_posix_fadvise(m, v115, v103, v103, int32(5))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 4))) = v105
	if v114 == v105 {
		v1337 = v105
		goto L14
	} else {
		goto L15
	}
L11:
	;
	if v45 == int32(0) {
		goto L300
	} else {
		goto L301
	}
L12:
	;
	if l5 != 0 {
		goto L292
	} else {
		goto L293
	}
L13:
	;
	v1508 = int32(37)
	v1509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4)))
	if v1509 == int32(0) {
		v1562 = v1508
		v1574 = v92
		goto L12
	} else {
		goto L287
	}
L14:
	;
	v1363 = v45 + v1337<<(uint(int32(2))%32)
	v1375 = v1337
	goto L265
L15:
	;
	v126 = int32(0)
	v137 = v114
	v138 = v126
	v141 = v126
	v150 = v105
	goto L16
L16:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if base.Ui32(v163) <= base.Ui32(v137) {
		v1337 = v150
		goto L14
	} else {
		goto L18
	}
L17:
	;
	v1337 = v1313
	goto L14
L18:
	;
	v165 = F__Z18trx_is_interruptedPK5trx_t(m, l0)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L4
	} else {
		goto L19
	}
L19:
	;
	if v165 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v1562 = int32(12)
	v1574 = v92
	goto L12
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v150<<(uint(int32(2))%32))), 0, 4))) = v141
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v179 = F__ZL21row_merge_heap_createPK12dict_index_tPPA65536_hPPtS6_(m, v172, v36+int32(-4), v36+int32(-16), v36+int32(-20))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v187 = base.I64_extend_i32_u(v184) * base.I64_extend_i32_u(v138)
	v189 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16857632), v182, l3, v187, v184, int32(0))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L4
	} else {
		goto L26
	}
L24:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v224 = l3 + v223
	v227 = base.I64_extend_i32_u(v223) * base.I64_extend_i32_u(v137)
	v229 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16857632), v221, v224, v227, v223, int32(0))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L4
	} else {
		goto L37
	}
L25:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v216 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4))))
	F_posix_fadvise(m, v214, v187, v216, int32(4))
	mBase = m.M
	if v189 != 0 {
		goto L13
	} else {
		goto L34
	}
L26:
	;
	if v189 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744384, 0, 1))))
	if v192 == int32(0) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v198 = F__Z21log_tmp_block_encryptPKhmPhyb(m, l3, v196, l8, v187, int32(0))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L4
	} else {
		goto L29
	}
L29:
	;
	if v198 == int32(0) {
		goto L13
	} else {
		goto L30
	}
L30:
	;
	v205 = base.AtomicRmwAdd32(m, int32(27684800), int32(0), int32(1))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	if v207 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	base.MemoryCopy(m, l3, l8, v207)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v211 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4))))
	F_posix_fadvise(m, v209, v187, v211, int32(4))
	mBase = m.M
	goto L24
L34:
	;
	goto L24
L35:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 60, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	v273 = F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m(m, l3, v266, l3, v267, l2, v36+int32(-24), v36+int32(-8), v272, l8)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L4
	} else {
		goto L49
	}
L36:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v259 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4))))
	F_posix_fadvise(m, v257, v227, v259, int32(4))
	mBase = m.M
	if v229 != 0 {
		goto L13
	} else {
		goto L48
	}
L37:
	;
	if v229 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744384, 0, 1))))
	if v232 == int32(0) {
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	if l8 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v239 = l8 + v223
	goto L42
L41:
	;
	v239 = int32(0)
	goto L42
L42:
	;
	v241 = F__Z21log_tmp_block_encryptPKhmPhyb(m, v224, v236, v239, v227, int32(0))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L4
	} else {
		goto L43
	}
L43:
	;
	if v241 == int32(0) {
		goto L13
	} else {
		goto L44
	}
L44:
	;
	v248 = base.AtomicRmwAdd32(m, int32(27684800), int32(0), int32(1))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	if v250 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	base.MemoryCopy(m, v224, v239, v250)
	goto L47
L46:
	;
	goto L47
L47:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v254 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4))))
	F_posix_fadvise(m, v252, v227, v254, int32(4))
	mBase = m.M
	goto L35
L48:
	;
	goto L35
L49:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 4)))
	if l8 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v290 = l8 + v276
	goto L52
L51:
	;
	v290 = int32(0)
	goto L52
L52:
	;
	v291 = F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m(m, l3+v276, v266+v276<<(uint(int32(16))%32), l3+v265, v282, l2, v36+int32(-28), v36+int32(-12), v287, v290)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L4
	} else {
		goto L53
	}
L53:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
	if v294 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v295 = v273
	goto L56
L55:
	;
	v295 = int32(1)
	goto L56
L56:
	;
	if v295 == int32(0) {
		goto L13
	} else {
		goto L57
	}
L57:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 4)))
	if v299 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v300 = v291
	goto L60
L59:
	;
	v300 = int32(1)
	goto L60
L60:
	;
	if v300 == int32(0) {
		goto L13
	} else {
		goto L61
	}
L61:
	;
	v305 = l3 + v265<<(uint(int32(1))%32)
	if v294 == int32(0) {
		v683 = v305
		v686 = v294
		v694 = v273
		v703 = v291
		goto L65
	} else {
		goto L66
	}
L62:
	;
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 4)))
	if v964 != 0 {
		goto L197
	} else {
		goto L198
	}
L63:
	;
	v761 = v683
	v771 = v694
	goto L158
L64:
	;
	v709 = int32(17)
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4)))
	if v710 == int32(0) {
		v1562 = v709
		v1574 = v92
		goto L12
	} else {
		goto L153
	}
L65:
	;
	if v686 != 0 {
		goto L63
	} else {
		goto L152
	}
L66:
	;
	if v299 == int32(0) {
		v683 = v305
		v686 = v294
		v694 = v273
		v703 = v291
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v319 = v305
	v322 = v294
	v325 = v299
	v330 = v273
	v339 = v291
	goto L68
L68:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v349 = F__Z18cmp_rec_rec_simplePKhS0_PKtS2_PK12dict_index_tP5TABLE(m, v322, v325, v345, v346, v347, v348)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L4
	} else {
		goto L72
	}
L69:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 4)))
	if v671 != 0 {
		goto L13
	} else {
		goto L151
	}
L70:
	;
	goto L69
L71:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
	if v667 == int32(0) {
		v683 = v666
		v686 = v667
		v694 = v659
		v703 = v665
		goto L65
	} else {
		goto L149
	}
L72:
	;
	if v349 < int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 60, 4)))
	v355 = v345 + int32(4)
	v356 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 2))))
	v358 = v356 & int32(8191)
	v359 = int32(1)
	v360 = v358 + v359
	v362 = base.B2i32(base.Ui32(int32(126)) < base.Ui32(v358))
	v364 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 2, 2))))
	v368 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355+v364<<(uint(v359)%32))), 0, 2))))
	v371 = v360 + v362 + v368&int32(16383)
	v372 = v319 + v371
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v376 = v374 << (uint(v359) % 32)
	v377 = l3 + v376
	v378 = v377 + v374
	if base.Ui32(v378) <= base.Ui32(v372) {
		goto L77
	} else {
		goto L78
	}
L74:
	;
	goto L75
L75:
	;
	if v349 == int32(0) {
		goto L64
	} else {
		goto L111
	}
L76:
	;
	v482 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8)))
	v484 = v482 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8))) = v484
	v486 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	if base.Ui64(v486) < base.Ui64(v484) {
		goto L13
	} else {
		goto L107
	}
L77:
	;
	v381 = v353 + int32(131072)
	if base.Ui32(int32(126)) < base.Ui32(v358) {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	goto L79
L79:
	;
	if base.Ui32(int32(126)) < base.Ui32(v358) {
		goto L103
	} else {
		goto L104
	}
L80:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 131073, 1))) = uint8(v360)
	v391 = int32(base.Ui32(v360)>>(uint(int32(8))%32)) | int32(-128)
	v392 = v353 + int32(131074)
	goto L82
L81:
	;
	v391 = v360
	v392 = v353 + int32(131073)
	goto L82
L82:
	;
	v393 = v378 - v319
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))) = uint8(v391)
	v395 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 2, 2))))
	v399 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355+v395<<(uint(int32(1))%32))), 0, 2))))
	v402 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 2))))
	v404 = v402 & int32(8191)
	v405 = v399&int32(16383) + v404
	if v405 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	base.MemoryCopy(m, v392, v322-v404, v405)
	goto L85
L84:
	;
	goto L85
L85:
	;
	if v393 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	base.MemoryCopy(m, v319, v381, v393)
	goto L88
L87:
	;
	goto L88
L88:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v409 + int32(1)
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v415 = base.I64_extend_i32_u(v414)
	v417 = v415 * base.I64_extend_i32_u(v409)
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744384, 0, 1))))
	if v419 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	if l8 != 0 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	v432 = v377
	goto L91
L91:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	v436 = F__Z18os_file_write_funcRK9IORequestPKciPKvym(m, int32(16857648), int32(8878508), v435, v432, v417, v414)
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L4
	} else {
		goto L97
	}
L92:
	;
	v422 = l8 + v376
	goto L94
L93:
	;
	v422 = int32(0)
	goto L94
L94:
	;
	v424 = F__Z21log_tmp_block_encryptPKhmPhyb(m, v377, v414, v422, v417, int32(1))
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L4
	} else {
		goto L95
	}
L95:
	;
	if v424 == int32(0) {
		goto L13
	} else {
		goto L96
	}
L96:
	;
	v431 = base.AtomicRmwAdd32(m, int32(27676608), int32(0), int32(1))
	v432 = v422
	goto L91
L97:
	;
	F_posix_fadvise(m, v435, v417, v415, int32(4))
	mBase = m.M
	if v436 != 0 {
		goto L13
	} else {
		goto L98
	}
L98:
	;
	v440 = v371 - v393
	if v440 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	base.MemoryCopy(m, v377, v393+v381, v440)
	goto L101
L100:
	;
	goto L101
L101:
	;
	if l3 == int32(0) {
		goto L13
	} else {
		goto L102
	}
L102:
	;
	v474 = v440 + v377
	goto L76
L103:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 1, 1))) = uint8(v360)
	v455 = int32(base.Ui32(v360)>>(uint(int32(8))%32)) | int32(-128)
	v456 = v319 + int32(2)
	goto L105
L104:
	;
	v455 = v360
	v456 = v319 + int32(1)
	goto L105
L105:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))) = uint8(v455)
	v458 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 2))))
	v460 = v458 & int32(8191)
	v461 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 2, 2))))
	v465 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355+v461<<(uint(int32(1))%32))), 0, 2))))
	v468 = v460 + v465&int32(16383)
	if v468 == int32(0) {
		v474 = v372
		goto L76
	} else {
		goto L106
	}
L106:
	;
	base.MemoryCopy(m, v456, v322-v460, v468)
	v474 = v372
	goto L76
L107:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v493 = F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m(m, l3, v353, v330, v488, l2, v36+int32(-24), v36+int32(-8), v345, l8)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L4
	} else {
		goto L108
	}
L108:
	;
	if v493 != 0 {
		v659 = v493
		v665 = v339
		v666 = v474
		goto L71
	} else {
		goto L109
	}
L109:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
	if v495 != 0 {
		goto L13
	} else {
		goto L110
	}
L110:
	;
	v939 = v474
	v958 = v339
	goto L62
L111:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 60, 4)))
	v500 = v346 + int32(4)
	v501 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 2))))
	v503 = v501 & int32(8191)
	v504 = int32(1)
	v505 = v503 + v504
	v507 = base.B2i32(base.Ui32(int32(126)) < base.Ui32(v503))
	v509 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 2, 2))))
	v513 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+v509<<(uint(v504)%32))), 0, 2))))
	v516 = v505 + v507 + v513&int32(16383)
	v517 = v319 + v516
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v521 = v519 << (uint(v504) % 32)
	v522 = l3 + v521
	v523 = v522 + v519
	if base.Ui32(v523) <= base.Ui32(v517) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v626 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8)))
	v628 = v626 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8))) = v628
	v630 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	if base.Ui64(v630) < base.Ui64(v628) {
		goto L13
	} else {
		goto L143
	}
L113:
	;
	v526 = v498 + int32(131072)
	if base.Ui32(int32(126)) < base.Ui32(v503) {
		goto L116
	} else {
		goto L117
	}
L114:
	;
	goto L115
L115:
	;
	if base.Ui32(int32(126)) < base.Ui32(v503) {
		goto L139
	} else {
		goto L140
	}
L116:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 131073, 1))) = uint8(v505)
	v536 = int32(base.Ui32(v505)>>(uint(int32(8))%32)) | int32(-128)
	v537 = v498 + int32(131074)
	goto L118
L117:
	;
	v536 = v505
	v537 = v498 + int32(131073)
	goto L118
L118:
	;
	v538 = v523 - v319
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))) = uint8(v536)
	v540 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 2, 2))))
	v544 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+v540<<(uint(int32(1))%32))), 0, 2))))
	v547 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 2))))
	v549 = v547 & int32(8191)
	v550 = v544&int32(16383) + v549
	if v550 != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	base.MemoryCopy(m, v537, v325-v549, v550)
	goto L121
L120:
	;
	goto L121
L121:
	;
	if v538 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	base.MemoryCopy(m, v319, v526, v538)
	goto L124
L123:
	;
	goto L124
L124:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v554 + int32(1)
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v560 = base.I64_extend_i32_u(v559)
	v562 = v560 * base.I64_extend_i32_u(v554)
	v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744384, 0, 1))))
	if v564 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	if l8 != 0 {
		goto L128
	} else {
		goto L129
	}
L126:
	;
	v577 = v522
	goto L127
L127:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	v581 = F__Z18os_file_write_funcRK9IORequestPKciPKvym(m, int32(16857648), int32(8878508), v580, v577, v562, v559)
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L4
	} else {
		goto L133
	}
L128:
	;
	v567 = l8 + v521
	goto L130
L129:
	;
	v567 = int32(0)
	goto L130
L130:
	;
	v569 = F__Z21log_tmp_block_encryptPKhmPhyb(m, v522, v559, v567, v562, int32(1))
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L4
	} else {
		goto L131
	}
L131:
	;
	if v569 == int32(0) {
		goto L13
	} else {
		goto L132
	}
L132:
	;
	v576 = base.AtomicRmwAdd32(m, int32(27676608), int32(0), int32(1))
	v577 = v567
	goto L127
L133:
	;
	F_posix_fadvise(m, v580, v562, v560, int32(4))
	mBase = m.M
	if v581 != 0 {
		goto L13
	} else {
		goto L134
	}
L134:
	;
	v585 = v516 - v538
	if v585 != 0 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	base.MemoryCopy(m, v522, v538+v526, v585)
	goto L137
L136:
	;
	goto L137
L137:
	;
	if l3 == int32(0) {
		goto L13
	} else {
		goto L138
	}
L138:
	;
	v623 = v585 + v522
	goto L112
L139:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 1, 1))) = uint8(v505)
	v600 = int32(base.Ui32(v505)>>(uint(int32(8))%32)) | int32(-128)
	v601 = v319 + int32(2)
	goto L141
L140:
	;
	v600 = v505
	v601 = v319 + int32(1)
	goto L141
L141:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))) = uint8(v600)
	v603 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 2))))
	v605 = v603 & int32(8191)
	v606 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 2, 2))))
	v610 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+v606<<(uint(int32(1))%32))), 0, 2))))
	v613 = v605 + v610&int32(16383)
	if v613 == int32(0) {
		v623 = v517
		goto L112
	} else {
		goto L142
	}
L142:
	;
	base.MemoryCopy(m, v601, v325-v605, v613)
	v623 = v517
	goto L112
L143:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if l8 != 0 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v644 = l8 + v633
	goto L146
L145:
	;
	v644 = int32(0)
	goto L146
L146:
	;
	v645 = F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m(m, l3+v633, v498+int32(65536), v339, v637, l2, v36+int32(-28), v36+int32(-12), v346, v644)
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L4
	} else {
		goto L147
	}
L147:
	;
	if v645 == int32(0) {
		goto L70
	} else {
		goto L148
	}
L148:
	;
	v659 = v330
	v665 = v645
	v666 = v623
	goto L71
L149:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 4)))
	if v670 != 0 {
		v319 = v666
		v322 = v667
		v325 = v670
		v330 = v659
		v339 = v665
		goto L68
	} else {
		goto L150
	}
L150:
	;
	v683 = v666
	v686 = v667
	v694 = v659
	v703 = v665
	goto L65
L151:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
	v683 = v623
	v686 = v673
	v694 = v330
	v703 = int32(0)
	goto L65
L152:
	;
	v939 = v683
	v958 = v703
	goto L62
L153:
	;
	v723 = v710
	goto L154
L154:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v179, v723)
	mBase = m.M
	v750 = m.ExcPending
	if v750 != 0 {
		goto L4
	} else {
		goto L156
	}
L155:
	;
	v1562 = v709
	v1574 = v92
	goto L12
L156:
	;
	if v748 != 0 {
		v723 = v748
		goto L154
	} else {
		goto L157
	}
L157:
	;
	goto L155
L158:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 60, 4)))
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	v790 = v788 + int32(4)
	v791 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 0, 2))))
	v793 = v791 & int32(8191)
	v794 = int32(1)
	v795 = v793 + v794
	v797 = base.B2i32(base.Ui32(int32(126)) < base.Ui32(v793))
	v799 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 2, 2))))
	v803 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790+v799<<(uint(v794)%32))), 0, 2))))
	v806 = v795 + v797 + v803&int32(16383)
	v807 = v761 + v806
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v811 = v809 << (uint(v794) % 32)
	v812 = l3 + v811
	v813 = v812 + v809
	if base.Ui32(v813) <= base.Ui32(v807) {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
	if v928 != 0 {
		goto L13
	} else {
		goto L196
	}
L160:
	;
	v915 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8)))
	v917 = v915 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8))) = v917
	v919 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	if base.Ui64(v919) < base.Ui64(v917) {
		goto L13
	} else {
		goto L193
	}
L161:
	;
	v816 = v786 + int32(131072)
	if base.Ui32(int32(126)) < base.Ui32(v793) {
		goto L164
	} else {
		goto L165
	}
L162:
	;
	goto L163
L163:
	;
	if base.Ui32(int32(126)) < base.Ui32(v793) {
		goto L187
	} else {
		goto L188
	}
L164:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 131073, 1))) = uint8(v795)
	v826 = int32(base.Ui32(v795)>>(uint(int32(8))%32)) | int32(-128)
	v827 = v786 + int32(131074)
	goto L166
L165:
	;
	v826 = v795
	v827 = v786 + int32(131073)
	goto L166
L166:
	;
	v828 = v813 - v761
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 1))) = uint8(v826)
	v830 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 2, 2))))
	v834 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790+v830<<(uint(int32(1))%32))), 0, 2))))
	v837 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 0, 2))))
	v839 = v837 & int32(8191)
	v840 = v834&int32(16383) + v839
	if v840 != 0 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	base.MemoryCopy(m, v827, v787-v839, v840)
	goto L169
L168:
	;
	goto L169
L169:
	;
	if v828 != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	base.MemoryCopy(m, v761, v816, v828)
	goto L172
L171:
	;
	goto L172
L172:
	;
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v844 + int32(1)
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v850 = base.I64_extend_i32_u(v849)
	v852 = v850 * base.I64_extend_i32_u(v844)
	v854 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744384, 0, 1))))
	if v854 != 0 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	if l8 != 0 {
		goto L176
	} else {
		goto L177
	}
L174:
	;
	v867 = v812
	goto L175
L175:
	;
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	v871 = F__Z18os_file_write_funcRK9IORequestPKciPKvym(m, int32(16857648), int32(8878508), v870, v867, v852, v849)
	mBase = m.M
	v872 = m.ExcPending
	if v872 != 0 {
		goto L4
	} else {
		goto L181
	}
L176:
	;
	v857 = l8 + v811
	goto L178
L177:
	;
	v857 = int32(0)
	goto L178
L178:
	;
	v859 = F__Z21log_tmp_block_encryptPKhmPhyb(m, v812, v849, v857, v852, int32(1))
	mBase = m.M
	v860 = m.ExcPending
	if v860 != 0 {
		goto L4
	} else {
		goto L179
	}
L179:
	;
	if v859 == int32(0) {
		goto L13
	} else {
		goto L180
	}
L180:
	;
	v866 = base.AtomicRmwAdd32(m, int32(27676608), int32(0), int32(1))
	v867 = v857
	goto L175
L181:
	;
	F_posix_fadvise(m, v870, v852, v850, int32(4))
	mBase = m.M
	if v871 != 0 {
		goto L13
	} else {
		goto L182
	}
L182:
	;
	v875 = v806 - v828
	if v875 != 0 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	base.MemoryCopy(m, v812, v828+v816, v875)
	goto L185
L184:
	;
	goto L185
L185:
	;
	if l3 == int32(0) {
		goto L13
	} else {
		goto L186
	}
L186:
	;
	v914 = v875 + v812
	goto L160
L187:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 1, 1))) = uint8(v795)
	v890 = int32(base.Ui32(v795)>>(uint(int32(8))%32)) | int32(-128)
	v891 = v761 + int32(2)
	goto L189
L188:
	;
	v890 = v795
	v891 = v761 + int32(1)
	goto L189
L189:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 1))) = uint8(v890)
	v893 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 0, 2))))
	v895 = v893 & int32(8191)
	v896 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 2, 2))))
	v900 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790+v896<<(uint(int32(1))%32))), 0, 2))))
	v903 = v895 + v900&int32(16383)
	if v903 != 0 {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	base.MemoryCopy(m, v891, v787-v895, v903)
	goto L192
L191:
	;
	goto L192
L192:
	;
	v914 = v807
	goto L160
L193:
	;
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v926 = F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m(m, l3, v786, v771, v921, l2, v36+int32(-24), v36+int32(-8), v788, l8)
	mBase = m.M
	v927 = m.ExcPending
	if v927 != 0 {
		goto L4
	} else {
		goto L194
	}
L194:
	;
	if v926 != 0 {
		v761 = v914
		v771 = v926
		goto L158
	} else {
		goto L195
	}
L195:
	;
	goto L159
L196:
	;
	v939 = v914
	v958 = v703
	goto L62
L197:
	;
	v975 = v939
	v994 = v958
	goto L200
L198:
	;
	v1161 = v939
	goto L199
L199:
	;
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4)))
	if v1186 != 0 {
		goto L242
	} else {
		goto L243
	}
L200:
	;
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 60, 4)))
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 4)))
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 4)))
	v1004 = v1002 + int32(4)
	v1005 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 2))))
	v1007 = v1005 & int32(8191)
	v1008 = int32(1)
	v1009 = v1007 + v1008
	v1011 = base.B2i32(base.Ui32(int32(126)) < base.Ui32(v1007))
	v1013 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 2, 2))))
	v1017 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004+v1013<<(uint(v1008)%32))), 0, 2))))
	v1020 = v1009 + v1011 + v1017&int32(16383)
	v1021 = v975 + v1020
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v1025 = v1023 << (uint(v1008) % 32)
	v1026 = l3 + v1025
	v1027 = v1026 + v1023
	if base.Ui32(v1027) <= base.Ui32(v1021) {
		goto L203
	} else {
		goto L204
	}
L201:
	;
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 4)))
	if v1150 != 0 {
		goto L13
	} else {
		goto L241
	}
L202:
	;
	v1129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8)))
	v1131 = v1129 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8))) = v1131
	v1133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	if base.Ui64(v1133) < base.Ui64(v1131) {
		goto L13
	} else {
		goto L235
	}
L203:
	;
	v1030 = v1000 + int32(131072)
	if base.Ui32(int32(126)) < base.Ui32(v1007) {
		goto L206
	} else {
		goto L207
	}
L204:
	;
	goto L205
L205:
	;
	if base.Ui32(int32(126)) < base.Ui32(v1007) {
		goto L229
	} else {
		goto L230
	}
L206:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 131073, 1))) = uint8(v1009)
	v1040 = int32(base.Ui32(v1009)>>(uint(int32(8))%32)) | int32(-128)
	v1041 = v1000 + int32(131074)
	goto L208
L207:
	;
	v1040 = v1009
	v1041 = v1000 + int32(131073)
	goto L208
L208:
	;
	v1042 = v1027 - v975
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 1))) = uint8(v1040)
	v1044 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 2, 2))))
	v1048 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004+v1044<<(uint(int32(1))%32))), 0, 2))))
	v1051 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 2))))
	v1053 = v1051 & int32(8191)
	v1054 = v1048&int32(16383) + v1053
	if v1054 != 0 {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	base.MemoryCopy(m, v1041, v1001-v1053, v1054)
	goto L211
L210:
	;
	goto L211
L211:
	;
	if v1042 != 0 {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	base.MemoryCopy(m, v975, v1030, v1042)
	goto L214
L213:
	;
	goto L214
L214:
	;
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v1058 + int32(1)
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v1064 = base.I64_extend_i32_u(v1063)
	v1066 = v1064 * base.I64_extend_i32_u(v1058)
	v1068 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744384, 0, 1))))
	if v1068 != 0 {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	if l8 != 0 {
		goto L218
	} else {
		goto L219
	}
L216:
	;
	v1081 = v1026
	goto L217
L217:
	;
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	v1085 = F__Z18os_file_write_funcRK9IORequestPKciPKvym(m, int32(16857648), int32(8878508), v1084, v1081, v1066, v1063)
	mBase = m.M
	v1086 = m.ExcPending
	if v1086 != 0 {
		goto L4
	} else {
		goto L223
	}
L218:
	;
	v1071 = l8 + v1025
	goto L220
L219:
	;
	v1071 = int32(0)
	goto L220
L220:
	;
	v1073 = F__Z21log_tmp_block_encryptPKhmPhyb(m, v1026, v1063, v1071, v1066, int32(1))
	mBase = m.M
	v1074 = m.ExcPending
	if v1074 != 0 {
		goto L4
	} else {
		goto L221
	}
L221:
	;
	if v1073 == int32(0) {
		goto L13
	} else {
		goto L222
	}
L222:
	;
	v1080 = base.AtomicRmwAdd32(m, int32(27676608), int32(0), int32(1))
	v1081 = v1071
	goto L217
L223:
	;
	F_posix_fadvise(m, v1084, v1066, v1064, int32(4))
	mBase = m.M
	if v1085 != 0 {
		goto L13
	} else {
		goto L224
	}
L224:
	;
	v1089 = v1020 - v1042
	if v1089 != 0 {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	base.MemoryCopy(m, v1026, v1042+v1030, v1089)
	goto L227
L226:
	;
	goto L227
L227:
	;
	if l3 == int32(0) {
		goto L13
	} else {
		goto L228
	}
L228:
	;
	v1128 = v1089 + v1026
	goto L202
L229:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 1, 1))) = uint8(v1009)
	v1104 = int32(base.Ui32(v1009)>>(uint(int32(8))%32)) | int32(-128)
	v1105 = v975 + int32(2)
	goto L231
L230:
	;
	v1104 = v1009
	v1105 = v975 + int32(1)
	goto L231
L231:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 0, 1))) = uint8(v1104)
	v1107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 2))))
	v1109 = v1107 & int32(8191)
	v1110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002)), 2, 2))))
	v1114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004+v1110<<(uint(int32(1))%32))), 0, 2))))
	v1117 = v1109 + v1114&int32(16383)
	if v1117 != 0 {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	base.MemoryCopy(m, v1105, v1001-v1109, v1117)
	goto L234
L233:
	;
	goto L234
L234:
	;
	v1128 = v1021
	goto L202
L235:
	;
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if l8 != 0 {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	v1147 = l8 + v1136
	goto L238
L237:
	;
	v1147 = int32(0)
	goto L238
L238:
	;
	v1148 = F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m(m, l3+v1136, v1000+int32(65536), v994, v1140, l2, v36+int32(-28), v36+int32(-12), v1002, v1147)
	mBase = m.M
	v1149 = m.ExcPending
	if v1149 != 0 {
		goto L4
	} else {
		goto L239
	}
L239:
	;
	if v1148 != 0 {
		v975 = v1128
		v994 = v1148
		goto L200
	} else {
		goto L240
	}
L240:
	;
	goto L201
L241:
	;
	v1161 = v1128
	goto L199
L242:
	;
	v1196 = v1186
	goto L245
L243:
	;
	goto L244
L244:
	;
	v1260 = int32(27619060)
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v1262 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1161)), 0, 1))) = uint8(v1262)
	v1264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	v1265 = int32(1)
	v1266 = v1264 + v1265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v1266
	v1269 = v1261 << (uint(v1265) % 32)
	v1270 = l3 + v1269
	v1272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619060, 0, 4)))
	v1273 = base.I64_extend_i32_u(v1272)
	v1275 = v1273 * base.I64_extend_i32_u(v1264)
	v1277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744384, 0, 1))))
	if v1277 == v1262 {
		goto L250
	} else {
		goto L251
	}
L245:
	;
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v179, v1196)
	mBase = m.M
	v1224 = m.ExcPending
	if v1224 != 0 {
		goto L4
	} else {
		goto L247
	}
L246:
	;
	goto L244
L247:
	;
	if v1222 != 0 {
		v1196 = v1222
		goto L245
	} else {
		goto L248
	}
L248:
	;
	goto L246
L249:
	;
	v1296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	v1297 = F__Z18os_file_write_funcRK9IORequestPKciPKvym(m, int32(16857648), int32(8878508), v1296, v1293, v1275, v1272)
	mBase = m.M
	v1298 = m.ExcPending
	if v1298 != 0 {
		goto L4
	} else {
		goto L260
	}
L250:
	;
	v1293 = v1270
	goto L249
L251:
	;
	goto L252
L252:
	;
	if l8 != 0 {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v1282 = l8 + v1269
	goto L255
L254:
	;
	v1282 = int32(0)
	goto L255
L255:
	;
	v1284 = F__Z21log_tmp_block_encryptPKhmPhyb(m, v1270, v1272, v1282, v1275, int32(1))
	mBase = m.M
	v1285 = m.ExcPending
	if v1285 != 0 {
		goto L4
	} else {
		goto L256
	}
L256:
	;
	if v1284 == int32(0) {
		goto L257
	} else {
		goto L258
	}
L257:
	;
	v1562 = int32(37)
	v1574 = v92
	goto L12
L258:
	;
	goto L259
L259:
	;
	v1292 = base.AtomicRmwAdd32(m, int32(27676608), int32(0), int32(1))
	v1293 = v1282
	goto L249
L260:
	;
	F_posix_fadvise(m, v1296, v1275, v1273, int32(4))
	mBase = m.M
	v1301 = int32(37)
	if l3 == int32(0) {
		v1562 = v1301
		v1574 = v92
		goto L12
	} else {
		goto L261
	}
L261:
	;
	if v1297 != 0 {
		v1562 = v1301
		v1574 = v92
		goto L12
	} else {
		goto L262
	}
L262:
	;
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 4)))
	v1305 = int32(1)
	v1306 = v1304 + v1305
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 4))) = v1306
	v1308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
	v1310 = v1308 + v1305
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4))) = v1310
	v1313 = v150 + v1305
	if base.Ui32(v1306) < base.Ui32(v114) {
		v137 = v1310
		v138 = v1306
		v141 = v1266
		v150 = v1313
		goto L16
	} else {
		goto L263
	}
L263:
	;
	goto L17
L264:
	;
	v1417 = v1363
	v1429 = v1375
	goto L275
L265:
	;
	v1388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 4)))
	if base.Ui32(v114) <= base.Ui32(v1388) {
		goto L264
	} else {
		goto L267
	}
L266:
	;
	v1562 = int32(37)
	v1574 = v92
	goto L12
L267:
	;
	v1390 = F__Z18trx_is_interruptedPK5trx_t(m, l0)
	mBase = m.M
	v1391 = m.ExcPending
	if v1391 != 0 {
		goto L4
	} else {
		goto L268
	}
L268:
	;
	if v1390 != 0 {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v1562 = int32(12)
	v1574 = v92
	goto L12
L270:
	;
	goto L271
L271:
	;
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 0, 4))) = v1393
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1404 = F__ZL21row_merge_blocks_copyPK12dict_index_tPK12merge_file_tPhPmPS2_P16ut_stage_alter_tS5_m(m, v1399, l2, l3, v36+int32(-24), v36+int32(-48), l8)
	mBase = m.M
	v1405 = m.ExcPending
	if v1405 != 0 {
		goto L4
	} else {
		goto L272
	}
L272:
	;
	if v1404 != 0 {
		v1363 = v1363 + int32(4)
		v1375 = v1375 + int32(1)
		goto L265
	} else {
		goto L273
	}
L273:
	;
	goto L266
L274:
	;
	v1462 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8)))
	v1463 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	if v1462 != v1463 {
		goto L284
	} else {
		goto L285
	}
L275:
	;
	v1442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
	v1443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if base.Ui32(v1443) <= base.Ui32(v1442) {
		goto L274
	} else {
		goto L277
	}
L276:
	;
	v1562 = int32(37)
	v1574 = v92
	goto L12
L277:
	;
	v1445 = F__Z18trx_is_interruptedPK5trx_t(m, l0)
	mBase = m.M
	v1446 = m.ExcPending
	if v1446 != 0 {
		goto L4
	} else {
		goto L278
	}
L278:
	;
	if v1445 != 0 {
		goto L279
	} else {
		goto L280
	}
L279:
	;
	v1562 = int32(12)
	v1574 = v92
	goto L12
L280:
	;
	goto L281
L281:
	;
	v1448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1417)), 0, 4))) = v1448
	v1454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1459 = F__ZL21row_merge_blocks_copyPK12dict_index_tPK12merge_file_tPhPmPS2_P16ut_stage_alter_tS5_m(m, v1454, l2, l3, v36+int32(-28), v36+int32(-48), l8)
	mBase = m.M
	v1460 = m.ExcPending
	if v1460 != 0 {
		goto L4
	} else {
		goto L282
	}
L282:
	;
	if v1459 != 0 {
		v1417 = v1417 + int32(4)
		v1429 = v1429 + int32(1)
		goto L275
	} else {
		goto L283
	}
L283:
	;
	goto L276
L284:
	;
	v1562 = int32(37)
	v1574 = v92
	goto L12
L285:
	;
	goto L286
L286:
	;
	v1466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v1466
	v1470 = int32(0)
	base.Simd_p_fx231(m, v38, l2)
	v1562 = v1470
	v1574 = v1429
	goto L12
L287:
	;
	v1522 = v1509
	goto L288
L288:
	;
	v1547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1522)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v179, v1522)
	mBase = m.M
	v1549 = m.ExcPending
	if v1549 != 0 {
		goto L4
	} else {
		goto L290
	}
L289:
	;
	v1562 = v1508
	v1574 = v92
	goto L12
L290:
	;
	if v1547 != 0 {
		v1522 = v1547
		goto L288
	} else {
		goto L291
	}
L291:
	;
	goto L289
L292:
	;
	v1587 = v101 + int32(1)
	if base.Ui32(v1587) < base.Ui32(v60) {
		goto L295
	} else {
		goto L296
	}
L293:
	;
	v1598 = v101
	goto L294
L294:
	;
	if base.B2i32(v1562 == int32(0))&base.B2i32(base.Ui32(int32(1)) < base.Ui32(v1574)) != 0 {
		v92 = v1574
		v101 = v1598
		goto L10
	} else {
		goto L298
	}
L295:
	;
	v1592 = base.F64_div(base.F64_mul(l7, base.F64_convert_i32_u(v1587)), base.F64_convert_i32_u(v60))
	goto L297
L296:
	;
	v1592 = l7
	goto L297
L297:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616864, 0, 4))) = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_add(l6, v1592), float64(100)))
	v1598 = v1587
	goto L294
L298:
	;
	goto L11
L299:
	;
	v1628 = v1562
	goto L3
L300:
	;
	F_dlfree(m, v45)
	mBase = m.M
	goto L299
L301:
	;
	v1607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1607 == int32(0) {
		goto L300
	} else {
		goto L302
	}
L302:
	;
	v1611 = F_malloc_usable_size(m, v45)
	mBase = m.M
	v1614 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1611))
	goto L300
}
func F__Z14ut_list_appendI12ut_list_baseI10trx_undo_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v6 = l1 + v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v9
	if v9 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v5)), 4, 4))) = l1
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = l1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v14 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	} else {
	}
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v18 + int32(1)
	return
}
