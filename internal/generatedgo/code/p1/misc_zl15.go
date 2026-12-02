package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL15check_func_enumP3THDP16st_mysql_sys_varPvP14st_mysql_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v134 int32
	_ = v134
	var v161 int32
	_ = v161
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v193 int64
	_ = v193
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	v7 = m.G0
	v9 = v7 - int32(96)
	m.G0 = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v13&int32(256) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = int32(32)
	goto L3
L2:
	;
	v16 = int32(28)
	goto L3
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v16)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, l3)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	m.G0 = v9 + int32(96)
	return v202
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v199
	v202 = int32(0)
	goto L4
L6:
	;
	return int32(0)
L7:
	;
	if v20 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(80)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32, int32, int32) int32)(m, l3, v9+int32(16), v9+int32(12))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v184 = int32(1)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v188 = m.T0[v187].(func(*base.Module, int32, int32) int32)(m, l3, v9+int32(16))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L6
	} else {
		goto L43
	}
L11:
	;
	if v33 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v202 = int32(1)
	goto L4
L13:
	;
	goto L14
L14:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v40 = int32(0)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v50 == v40 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	if v179 <= int32(0) {
		v202 = int32(1)
		goto L4
	} else {
		goto L42
	}
L16:
	;
	v179 = v161
	goto L15
L17:
	;
	v161 = v62 + int32(1)
	goto L16
L18:
	;
	goto L36
L19:
	;
	if v39 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v57 = v50
	v61 = v49 + int32(4)
	v62 = v40
	goto L23
L21:
	;
	goto L22
L22:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 48, 4)))
	v81 = v50
	v85 = int32(1)
	goto L27
L23:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	if v69 == int32(0) {
		goto L17
	} else {
		goto L25
	}
L24:
	;
	goto L18
L25:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v72 != 0 {
		v57 = v72
		v61 = v61 + int32(4)
		v62 = v62 + int32(1)
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v94 = v81
	v98 = v33
	v104 = v39
	goto L30
L28:
	;
	goto L18
L29:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v85<<(uint(int32(2))%32))), 0, 4)))
	if v134 != 0 {
		v81 = v134
		v85 = v85 + int32(1)
		goto L27
	} else {
		goto L35
	}
L30:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v106)), 0, 1))))
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v109)), 0, 1))))
	if v108 != v111 {
		goto L29
	} else {
		goto L32
	}
L31:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v39)), 0, 1))))
	if v119 == int32(0) {
		v161 = v85
		goto L16
	} else {
		goto L34
	}
L32:
	;
	v113 = int32(1)
	v118 = v104 - v113
	if v118 != 0 {
		v94 = v94 + v113
		v98 = v98 + v113
		v104 = v118
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	goto L29
L35:
	;
	goto L28
L36:
	;
	goto L38
L38:
	;
	goto L40
L40:
	;
	goto L41
L41:
	;
	v179 = int32(0)
	goto L15
L42:
	;
	v199 = v179 - int32(1)
	goto L5
L43:
	;
	if v188 != 0 {
		v202 = v184
		goto L4
	} else {
		goto L44
	}
L44:
	;
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8)))
	if v190 < int64(0) {
		v202 = v184
		goto L4
	} else {
		goto L45
	}
L45:
	;
	v193 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))))
	if base.Ui64(v193) <= base.Ui64(v190) {
		v202 = v184
		goto L4
	} else {
		goto L46
	}
L46:
	;
	v199 = base.I32_wrap_i64(v190)
	goto L5
}
func F__ZL15fsp_free_extentP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int64
	_ = v158
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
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
	var v181 int32
	_ = v181
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	v20 = v18 << (uint(int64(32)) % 64)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return v238
L2:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 50, 4)))
	v118 = int32(8)
	if base.Ui32(int32(base.Ui32((v112^base.I32_rotr(v112, int32(16)))&int32(-16711936))>>(uint(v118)%32))^base.I32_rotr(v112, v118)) <= base.Ui32(l1) {
		goto L31
	} else {
		goto L32
	}
L3:
	;
	if v59 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L4:
	;
	goto L3
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v26 = v25
	v30 = v24
	goto L8
L6:
	;
	goto L7
L7:
	;
	v59 = int32(0)
	goto L4
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(4))), 0, 4)))
	v35 = v33 & int32(-17)
	if base.B2i32(v35 != int32(2))&base.B2i32(int32(4) != v35) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
	if v43 == v20 {
		v59 = v42
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v49 = v30 - int32(1)
	if v49 != 0 {
		v26 = v26 + int32(8)
		v30 = v49
		goto L8
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	goto L9
L15:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v64&int32(16) != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = int32(0)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 168, 4)))
	v108 = v106
	v110 = v59
	goto L2
L18:
	;
	goto L20
L19:
	;
	goto L21
L20:
	;
	v82 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v20, int32(4), int32(0), int32(16), l2, v16+int32(12))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	return int32(0)
L25:
	;
	if v82 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v238 = v88
	goto L1
L27:
	;
	goto L28
L28:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 168, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 38, 4)))
	v98 = int32(8)
	if v90 == int32(base.Ui32((v92^base.I32_rotr(v92, int32(16)))&int32(-16711936))>>(uint(v98)%32))^base.I32_rotr(v92, v98) {
		v108 = v91
		v110 = v82
		goto L2
	} else {
		goto L29
	}
L29:
	;
	v238 = int32(37)
	goto L1
L30:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+int32(170))), 0, 4)))
	if v215 == int32(16777216) {
		goto L58
	} else {
		goto L59
	}
L31:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v238 = v212
	goto L1
L32:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 46, 4)))
	v130 = int32(8)
	if base.Ui32(int32(base.Ui32((v124^base.I32_rotr(v124, int32(16)))&int32(-16711936))>>(uint(v130)%32))^base.I32_rotr(v124, v130)) <= base.Ui32(l1) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v136 = int32(0)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v137&int32(16) == v136 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v146 = int32(base.Ui32(v137)>>(uint(int32(1))%32)) & int32(7)
	if v146 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v150 = v136
	goto L36
L36:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v150 != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	v149 = int32(512) << (uint(v146) % 32)
	goto L39
L38:
	;
	v149 = int32(0)
	goto L39
L39:
	;
	v150 = v149
	goto L36
L40:
	;
	v154 = v150
	goto L42
L41:
	;
	v154 = v153
	goto L42
L42:
	;
	v156 = l1 & (int32(0) - v154)
	if v156 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v158 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	v167 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v156)|v158<<(uint(int64(32))%64), int32(4), int32(0), int32(16), l2, v16+int32(12))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L24
	} else {
		goto L46
	}
L44:
	;
	v175 = v108
	v176 = v110
	v177 = v154
	goto L45
L45:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v191 = base.B2i32(base.Ui32(v181) < base.Ui32(int32(14)))
	if base.Ui32(v181) < base.Ui32(int32(14)) {
		goto L51
	} else {
		goto L52
	}
L46:
	;
	if v167 == int32(0) {
		goto L31
	} else {
		goto L47
	}
L47:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v150 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v173 = v150
	goto L50
L49:
	;
	v173 = v172
	goto L50
L50:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 168, 4)))
	v175 = v174
	v176 = v167
	v177 = v173
	goto L45
L51:
	;
	v192 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v181)%32))+int32(6))>>(uint(int32(3))%32)) + int32(24)
	goto L53
L52:
	;
	v192 = int32(40)
	goto L53
L53:
	;
	if base.Ui32(v181) < base.Ui32(int32(14)) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v199 = int32(20) - v181
	goto L56
L55:
	;
	v199 = int32(6)
	goto L56
L56:
	;
	v202 = v175 + v192*int32(base.Ui32((v177-int32(1))&l1)>>(uint(v199)%32))
	v204 = v202 + int32(150)
	if v204 != 0 {
		goto L30
	} else {
		goto L57
	}
L57:
	;
	goto L31
L58:
	;
	v218 = F__ZNK11fil_space_t13set_corruptedEv(m, l0)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L24
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	F__Z9xdes_initRK11buf_block_tPhP5mtr_t(m, v176, v204, l2)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L24
	} else {
		goto L62
	}
L61:
	;
	v238 = int32(37)
	goto L1
L62:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v223 + int32(1)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 168, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v235 = F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m, v110, int32(62), v176, (v204-v228+int32(8))&int32(65535), v234, l2)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L24
	} else {
		goto L63
	}
L63:
	;
	v238 = v235
	goto L1
}
func F__ZL15fsp_shrink_listP11buf_block_ttjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int64
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int64
	_ = v80
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v140 int64
	_ = v140
	var v142 int64
	_ = v142
	var v144 int64
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v167 int64
	_ = v167
	var v173 int32
	_ = v173
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v222 int64
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v245 int64
	_ = v245
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int64
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v489 int64
	_ = v489
	var v492 int64
	_ = v492
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v531 int32
	_ = v531
	var v535 int64
	_ = v535
	var v536 int32
	_ = v536
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v563 int32
	_ = v563
	var v568 int64
	_ = v568
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v594 int64
	_ = v594
	var v597 int64
	_ = v597
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v636 int32
	_ = v636
	var v640 int64
	_ = v640
	var v641 int32
	_ = v641
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v668 int32
	_ = v668
	var v671 int64
	_ = v671
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v683 int32
	_ = v683
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v691 int64
	_ = v691
	var v694 int64
	_ = v694
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v716 int32
	_ = v716
	var v717 int64
	_ = v717
	var v723 int32
	_ = v723
	var v733 int32
	_ = v733
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v751 int32
	_ = v751
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v767 int32
	_ = v767
	var v770 int32
	_ = v770
	var v776 int32
	_ = v776
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v798 int32
	_ = v798
	var v804 int32
	_ = v804
	var v821 int32
	_ = v821
	var v826 int32
	_ = v826
	v5 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(32)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v24 = v23 + l1
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v25 == v5 {
		v826 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v21 + int32(32)
	return v826
L2:
	;
	v28 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v28
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))))
	v31 = int32(8)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v37 = int32(16)
	v40 = int32(-16711936)
	v56 = int32(base.Ui32((v25^base.I32_rotr(v25, v37))&v40)>>(uint(v31)%32)) ^ base.I32_rotr(v25, v31)
	v65 = int32(base.Ui32((v36^base.I32_rotr(v36, v37))&v40)>>(uint(v31)%32)) ^ base.I32_rotr(v36, v31)
	v66 = v30<<(uint(v31)%32) | int32(base.Ui32(v30)>>(uint(v31)%32))
	v68 = v28
	v70 = int64(4294967295)
	v74 = v5
	v75 = v56
	goto L4
L3:
	;
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4)))
	v826 = v821
	goto L1
L4:
	;
	goto L7
L5:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 8))) = v395
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = v395
	v455 = int32(8)
	v456 = v21 + v455
	v457 = int32(0)
	v458 = m.G0
	v459 = int32(16)
	v460 = v458 - v459
	m.G0 = v460
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 12, 4))) = v457
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v465 = v464 + l1
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 4)))
	v476 = int32(base.Ui32((v466^base.I32_rotr(v466, v459))&int32(-16711936))>>(uint(v455)%32)) ^ base.I32_rotr(v466, v455)
	goto L100
L6:
	;
	if v402 != int32(-1) {
		goto L95
	} else {
		goto L96
	}
L7:
	;
	if v68 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v441 = int32(0)
	goto L6
L9:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L93
	} else {
		goto L94
	}
L10:
	;
	if base.Ui32(v65) < base.Ui32(l2) {
		goto L33
	} else {
		goto L34
	}
L11:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v65 == v77 {
		v133 = v68
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v80 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
	v83 = base.I64_extend_i32_u(v65) | v80<<(uint(int64(32))%64)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v87 != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	goto L13
L15:
	;
	if v122 != 0 {
		v133 = v122
		goto L10
	} else {
		goto L27
	}
L16:
	;
	goto L15
L17:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v89 = v88
	v93 = v87
	goto L20
L18:
	;
	goto L19
L19:
	;
	v122 = int32(0)
	goto L16
L20:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(4))), 0, 4)))
	v98 = v96 & int32(-17)
	if base.B2i32(v98 != int32(2))&base.B2i32(int32(4) != v98) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L19
L22:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
	if v106 == v83 {
		v122 = v105
		goto L16
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v112 = v93 - int32(1)
	if v112 != 0 {
		v89 = v89 + int32(8)
		v93 = v112
		goto L20
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	goto L21
L27:
	;
	v129 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v83, int32(4), int32(0), int32(16), l3, v21+int32(24))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L9
	} else {
		goto L28
	}
L28:
	;
	if v129 == int32(0) {
		goto L3
	} else {
		goto L29
	}
L29:
	;
	v133 = v129
	goto L10
L30:
	;
	v400 = v392 + v393
	v401 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 10, 2))))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 6, 4)))
	v408 = int32(8)
	v412 = int32(base.Ui32((v402^base.I32_rotr(v402, int32(16)))&int32(-16711936))>>(uint(v408)%32)) ^ base.I32_rotr(v402, v408)
	if base.Ui32(v65) < base.Ui32(l2) {
		v441 = v133
		goto L6
	} else {
		goto L90
	}
L31:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v342) {
		goto L86
	} else {
		goto L87
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = int32(0)
	goto L31
L33:
	;
	if v74 == int32(0) {
		goto L31
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 168, 4)))
	v392 = v327
	v393 = v66 & int32(65535)
	v395 = v70
	v399 = v74 + int32(1)
	goto L30
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4))) = int32(0)
	goto L38
L37:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v323
	if v323 != 0 {
		v826 = v323
		goto L1
	} else {
		goto L85
	}
L38:
	;
	v140 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
	v142 = v140 << (uint(int64(32)) % 64)
	v144 = v142 | base.I64_extend_i32_u(v65)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v148 != 0 {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L9
	} else {
		goto L84
	}
L41:
	;
	if v183 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L42:
	;
	goto L41
L43:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v150 = v149
	v154 = v148
	goto L46
L44:
	;
	goto L45
L45:
	;
	v183 = int32(0)
	goto L42
L46:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(4))), 0, 4)))
	v159 = v157 & int32(-17)
	if base.B2i32(v159 != int32(2))&base.B2i32(int32(4) != v159) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L45
L48:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8)))
	if v167 == v144 {
		v183 = v166
		goto L42
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v173 = v154 - int32(1)
	if v173 != 0 {
		v150 = v150 + int32(8)
		v154 = v173
		goto L46
	} else {
		goto L52
	}
L51:
	;
	goto L50
L52:
	;
	goto L47
L53:
	;
	v192 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v144, int32(4), int32(0), int32(16), l3, v21+int32(28))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L40
	} else {
		goto L56
	}
L54:
	;
	v196 = v183
	goto L55
L55:
	;
	v199 = base.I32_wrap_i64(int64(base.Ui64(v70) >> (uint(int64(32)) % 64)))
	v200 = base.I32_wrap_i64(v70)
	if v200 == int32(-1) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	if v192 == int32(0) {
		goto L37
	} else {
		goto L57
	}
L57:
	;
	v196 = v192
	goto L55
L58:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v292 = v291 + l1
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v299 = int32(8)
	v305 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l3, l0, v292, int32(base.Ui32((v293^base.I32_rotr(v293, int32(16)))&int32(-16711936))>>(uint(v299)%32))^base.I32_rotr(v293, v299)-v74)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L40
	} else {
		goto L83
	}
L59:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v208 = v66 & int32(65535)
	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l0, v203+l1+int32(4), v65, v208, l3)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L40
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	if v200 == v218 {
		v272 = v196
		goto L64
	} else {
		goto L65
	}
L62:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 168, 4)))
	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v196, v211+v208, int32(-1), v199&int32(65535), l3)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L40
	} else {
		goto L63
	}
L63:
	;
	goto L58
L64:
	;
	v274 = int32(65535)
	v275 = v199 & v274
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 168, 4)))
	v281 = v66 & v274
	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v272, v275+v276+int32(6), v65, v281, l3)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L40
	} else {
		goto L81
	}
L65:
	;
	v222 = v142 | v70&int64(4294967295)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v226 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	if v261 != 0 {
		v272 = v261
		goto L64
	} else {
		goto L78
	}
L67:
	;
	goto L66
L68:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v228 = v227
	v232 = v226
	goto L71
L69:
	;
	goto L70
L70:
	;
	v261 = int32(0)
	goto L67
L71:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(4))), 0, 4)))
	v237 = v235 & int32(-17)
	if base.B2i32(v237 != int32(2))&base.B2i32(int32(4) != v237) == int32(0) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	goto L70
L73:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 8)))
	if v245 == v222 {
		v261 = v244
		goto L67
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v251 = v232 - int32(1)
	if v251 != 0 {
		v228 = v228 + int32(8)
		v232 = v251
		goto L71
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	goto L72
L78:
	;
	v268 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v222, int32(4), int32(0), int32(16), l3, v21+int32(28))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L40
	} else {
		goto L79
	}
L79:
	;
	if v268 == int32(0) {
		goto L37
	} else {
		goto L80
	}
L80:
	;
	v272 = v268
	goto L64
L81:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 168, 4)))
	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v196, v284+v281, v200, v275, l3)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L40
	} else {
		goto L82
	}
L82:
	;
	goto L58
L83:
	;
	goto L32
L84:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L85:
	;
	goto L31
L86:
	;
	v346 = int32(64)
	goto L88
L87:
	;
	v346 = int32(base.Ui32(int32(1048576)) >> (uint(v342) % 32))
	goto L88
L88:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 168, 4)))
	v349 = v66 & int32(65535)
	v351 = int32(8)
	v352 = v347 + v349 - v351
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v357 = v352 & (int32(0) - v355)
	v369 = base.I32_div_u_s(v352-v357-int32(150), int32(base.Ui32(v346<<(uint(int32(1))%32)+int32(6))>>(uint(int32(3))%32))+int32(24))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
	if base.Ui32(l2) <= base.Ui32(v346*v369+(int32(base.Ui32((v371^base.I32_rotr(v371, int32(16)))&int32(-16711936))>>(uint(v351)%32))^base.I32_rotr(v371, v351))) {
		v392 = v347
		v393 = v349
		v395 = v70
		v399 = int32(1)
		goto L30
	} else {
		goto L89
	}
L89:
	;
	v392 = v347
	v393 = v349
	v395 = base.I64_extend_i32_u(v65) | base.I64_extend_i32_u(v66)&int64(65535)<<(uint(int64(32))%64)
	v399 = int32(0)
	goto L30
L90:
	;
	if v412 == v65 {
		v441 = v133
		goto L6
	} else {
		goto L91
	}
L91:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l3, v416-int32(1), v416)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L9
	} else {
		goto L92
	}
L92:
	;
	goto L8
L93:
	;
	return int32(0)
L94:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L95:
	;
	v444 = int32(8)
	v450 = v75 - int32(1)
	if v450 == int32(0) {
		goto L3
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	goto L5
L98:
	;
	v65 = v412
	v66 = v401<<(uint(v444)%32) | int32(base.Ui32(v401)>>(uint(v444)%32))
	v68 = v441
	v70 = v395
	v74 = v399
	v75 = v450
	goto L4
L99:
	;
	m.G0 = v460 + int32(16)
	v826 = v804
	goto L1
L100:
	;
	if v399 != 0 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	v804 = v457
	goto L99
L102:
	;
	m.ExcPending = 0
	m.G0 = v460
	F__ZSt9terminatev(m)
	mBase = m.M
	v798 = m.ExcPending
	if v798 != 0 {
		goto L93
	} else {
		goto L174
	}
L103:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4)))
	if v477 == int32(-1) {
		goto L107
	} else {
		goto L108
	}
L104:
	;
	v761 = v476
	goto L105
L105:
	;
	if l1 != int32(78) {
		v804 = v457
		goto L99
	} else {
		goto L171
	}
L106:
	;
	v756 = v476 - v399
	v757 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l3, l0, v465, v756)
	mBase = m.M
	v758 = m.ExcPending
	if v758 != 0 {
		goto L102
	} else {
		goto L170
	}
L107:
	;
	v481 = l1 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464+v481)), 0, 4))) = int32(-1)
	v489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v489) {
		goto L111
	} else {
		goto L112
	}
L108:
	;
	goto L109
L109:
	;
	v687 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 4, 2))))
	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, l0, v465+int32(10), v477, v687, l3)
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L102
	} else {
		goto L152
	}
L110:
	;
	v563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v563&int32(1) == int32(0) {
		goto L128
	} else {
		goto L129
	}
L111:
	;
	v492 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v492))
	goto L110
L112:
	;
	goto L113
L113:
	;
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v497 = v495 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v497)
	if v495&int32(3) == int32(1) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	goto L110
L115:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v503 == int32(0) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v511 = v508
	v512 = v503 << (uint(int32(3)) % 32)
	goto L117
L117:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4)))
	if v515 != l0 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	goto L114
L119:
	;
	v547 = int32(8)
	v550 = v512 - v547
	if v550 != 0 {
		v511 = v511 + v547
		v512 = v550
		goto L117
	} else {
		goto L127
	}
L120:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511+int32(4))), 0, 4)))
	if v519&int32(6) == int32(0) {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	if v519&int32(16) != 0 {
		goto L114
	} else {
		goto L122
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511+int32(4))), 0, 4))) = v519 | int32(16)
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v531&int32(8) != 0 {
		goto L114
	} else {
		goto L123
	}
L123:
	;
	v535 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v535) < base.Ui64(int64(2)) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v543 = int32(8)
	goto L126
L125:
	;
	v543 = int32(0)
	goto L126
L126:
	;
	v544 = v536&int32(247) | v543
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v544)
	goto L110
L127:
	;
	goto L118
L128:
	;
	v568 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v570 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l3, v568, l0, int32(2), v481)
	mBase = m.M
	v571 = m.ExcPending
	if v571 != 0 {
		goto L102
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v585 = l1 + int32(10)
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585+v586)), 0, 4))) = int32(-1)
	v594 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v594) {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	v572 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 2))) = uint16(v572)
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 516, 4))) = v570 - v574 - int32(6)
	v580 = l1 + int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v580)
	goto L130
L132:
	;
	v668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v668&int32(1) != 0 {
		goto L106
	} else {
		goto L150
	}
L133:
	;
	v597 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v597))
	goto L132
L134:
	;
	goto L135
L135:
	;
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v602 = v600 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v602)
	if v600&int32(3) == int32(1) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	goto L132
L137:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v608 == int32(0) {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v616 = v613
	v617 = v608 << (uint(int32(3)) % 32)
	goto L139
L139:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 4)))
	if v620 != l0 {
		goto L141
	} else {
		goto L142
	}
L140:
	;
	goto L136
L141:
	;
	v652 = int32(8)
	v655 = v617 - v652
	if v655 != 0 {
		v616 = v616 + v652
		v617 = v655
		goto L139
	} else {
		goto L149
	}
L142:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616+int32(4))), 0, 4)))
	if v624&int32(6) == int32(0) {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	if v624&int32(16) != 0 {
		goto L136
	} else {
		goto L144
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616+int32(4))), 0, 4))) = v624 | int32(16)
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v636&int32(8) != 0 {
		goto L136
	} else {
		goto L145
	}
L145:
	;
	v640 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v641 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v640) < base.Ui64(int64(2)) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v648 = int32(8)
	goto L148
L147:
	;
	v648 = int32(0)
	goto L148
L148:
	;
	v649 = v641&int32(247) | v648
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v649)
	goto L132
L149:
	;
	goto L140
L150:
	;
	v671 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v673 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l3, v671, l0, int32(2), v585)
	mBase = m.M
	v674 = m.ExcPending
	if v674 != 0 {
		goto L102
	} else {
		goto L151
	}
L151:
	;
	v675 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 2))) = uint16(v675)
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 516, 4))) = v673 - v677 - int32(6)
	v683 = l1 + int32(14)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v683)
	goto L106
L152:
	;
	v691 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
	v694 = base.I64_extend_i32_u(v477) | v691<<(uint(int64(32))%64)
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v698 != 0 {
		goto L156
	} else {
		goto L157
	}
L153:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 168, 4)))
	F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m, v743, v744+v687+int32(6), int32(-1), int32(0), l3)
	mBase = m.M
	v751 = m.ExcPending
	if v751 != 0 {
		goto L102
	} else {
		goto L169
	}
L154:
	;
	if v733 != 0 {
		v743 = v733
		goto L153
	} else {
		goto L166
	}
L155:
	;
	goto L154
L156:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v700 = v699
	v704 = v698
	goto L159
L157:
	;
	goto L158
L158:
	;
	v733 = int32(0)
	goto L155
L159:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700+int32(4))), 0, 4)))
	v709 = v707 & int32(-17)
	if base.B2i32(v709 != int32(2))&base.B2i32(int32(4) != v709) == int32(0) {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	goto L158
L161:
	;
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 4)))
	v717 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 0, 8)))
	if v717 == v694 {
		v733 = v716
		goto L155
	} else {
		goto L164
	}
L162:
	;
	goto L163
L163:
	;
	v723 = v704 - int32(1)
	if v723 != 0 {
		v700 = v700 + int32(8)
		v704 = v723
		goto L159
	} else {
		goto L165
	}
L164:
	;
	goto L163
L165:
	;
	goto L160
L166:
	;
	v740 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v694, int32(4), int32(0), int32(16), l3, v460+int32(12))
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L102
	} else {
		goto L167
	}
L167:
	;
	if v740 != 0 {
		v743 = v740
		goto L153
	} else {
		goto L168
	}
L168:
	;
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 12, 4)))
	v804 = v742
	goto L99
L169:
	;
	goto L106
L170:
	;
	v761 = v756
	goto L105
L171:
	;
	if v56 == v761 {
		v804 = v457
		goto L99
	} else {
		goto L172
	}
L172:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 58, 4)))
	v776 = int32(8)
	v785 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l3, l0, v767+int32(58), int32(base.Ui32((v770^base.I32_rotr(v770, int32(16)))&int32(-16711936))>>(uint(v776)%32))^base.I32_rotr(v770, v776)+(v761-v56)<<(uint(int32(1))%32))
	mBase = m.M
	v786 = m.ExcPending
	if v786 != 0 {
		goto L102
	} else {
		goto L173
	}
L173:
	;
	goto L101
L174:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL15log_page_modifyjj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v65 int32
	_ = v65
	var v72 int64
	_ = v72
	var v76 int64
	_ = v76
	var v78 int64
	_ = v78
	var v82 int32
	_ = v82
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var __phi196 int32
	_ = __phi196
	var v198 int32
	_ = v198
	var __phi198 int32
	_ = __phi198
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v262 int32
	_ = v262
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var __phi280 int32
	_ = __phi280
	var v282 int32
	_ = v282
	var __phi282 int32
	_ = __phi282
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v323 int64
	_ = v323
	var v325 int32
	_ = v325
	var v330, v330__h uint64
	_, _ = v330, v330__h
	var v334, v334__h uint64
	_, _ = v334, v334__h
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v528 int64
	_ = v528
	var v532 int32
	_ = v532
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v552 int32
	_ = v552
	var v572 int32
	_ = v572
	var v579 int32
	_ = v579
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(112)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 100, 4))) = l0
	if base.Ui32(int32(-17)) < base.Ui32(l0) {
		v579 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(112)
	return v579
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744376, 0, 4)))
	if base.Ui32(v21-int32(1)) < base.Ui32(l0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619036, 0, 4)))
	if base.Ui32(l0) < base.Ui32(v26+v21) {
		v579 = v3
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616620, 0, 4)))
	if v30 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L5
L7:
	;
	goto L24
L8:
	;
	v34 = int32(27616620)
	v37 = v30
	goto L11
L9:
	;
	goto L10
L10:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	v65 = int32(27616620)
	v72 = v61
	goto L7
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	v45 = base.B2i32(base.Ui32(v44) < base.Ui32(l0))
	if base.Ui32(v44) < base.Ui32(l0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	if v46 == int32(27616620) {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v46 = v34
	goto L15
L14:
	;
	v46 = v37
	goto L15
L15:
	;
	if base.Ui32(v44) < base.Ui32(l0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v49 = int32(4)
	goto L18
L17:
	;
	v49 = int32(0)
	goto L18
L18:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v49)), 0, 4)))
	if v51 != 0 {
		v34 = v46
		v37 = v51
		goto L11
	} else {
		goto L19
	}
L19:
	;
	goto L12
L20:
	;
	v65 = int32(27616620)
	v72 = v54
	goto L7
L21:
	;
	goto L22
L22:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4)))
	if v58 == l0 {
		v579 = int32(0)
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v65 = v46
	v72 = v54
	goto L7
L24:
	;
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737224, 0, 8)))
	if base.Ui64(v72) < base.Ui64(v76) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v579 = int32(1)
	goto L1
L26:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L179
	} else {
		goto L180
	}
L27:
	;
	v78 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 8))) = v78
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 8))) = v78
	v82 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 43, 1))) = uint8(v82)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 1))) = uint8(v82)
	v86, v86__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(56), v86, v86__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4))) = v82
	v91 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4))) = v15 + int32(80)
	v97 = v15 + int32(100)
	v99 = v15 + int32(32)
	v100 = m.G0
	v102 = v100 - v91
	m.G0 = v102
	v105 = v15 + int32(104)
	v107 = v102 + int32(12)
	v109 = v102 + int32(8)
	if v65 != int32(27616620) {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	goto L29
L29:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v532 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L30:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
	if v315 != 0 {
		goto L99
	} else {
		goto L100
	}
L31:
	;
	if base.Ui32(v115) < base.Ui32(v114) {
		goto L66
	} else {
		goto L67
	}
L32:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	if base.Ui32(v115) <= base.Ui32(v114) {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616616, 0, 4)))
	if v65 != v121 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L34
L36:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616620, 0, 4)))
	if v187 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L37:
	;
	if v119 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	v169 = v65
	goto L39
L39:
	;
	if v119 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L40:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4)))
	if base.Ui32(v165) <= base.Ui32(v166) {
		goto L36
	} else {
		goto L50
	}
L41:
	;
	v126 = v65
	goto L44
L42:
	;
	goto L43
L43:
	;
	v144 = v119
	goto L47
L44:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	if v126 == v138 {
		v126 = v137
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v154 = v137
	goto L40
L47:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	if v152 != 0 {
		v144 = v152
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v154 = v144
	goto L40
L49:
	;
	goto L48
L50:
	;
	v169 = v154
	goto L39
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v65
	v314 = v65
	goto L30
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v169
	v314 = v169 + int32(4)
	goto L30
L54:
	;
	v190 = int32(27616620)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v190
	v314 = v190
	goto L30
L55:
	;
	goto L56
L56:
	;
	__phi196 = int32(27616620)
	__phi198 = v187
	v196 = __phi196
	v198 = __phi198
	goto L57
L57:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 16, 4)))
	if base.Ui32(v165) < base.Ui32(v206) {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v198
	v314 = v213
	goto L30
L59:
	;
	goto L58
L60:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	if v208 != 0 {
		__phi196 = v198
		__phi198 = v208
		v196 = __phi196
		v198 = __phi198
		goto L57
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	if base.Ui32(v165) <= base.Ui32(v206) {
		v213 = v196
		goto L59
	} else {
		goto L64
	}
L63:
	;
	v213 = v198
	goto L59
L64:
	;
	v211 = v198 + int32(4)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4)))
	if v212 != 0 {
		__phi196 = v211
		__phi198 = v212
		v196 = __phi196
		v198 = __phi198
		goto L57
	} else {
		goto L65
	}
L65:
	;
	v213 = v211
	goto L59
L66:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	if v217 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v65
	v314 = v109
	goto L30
L69:
	;
	if v249 != int32(27616620) {
		goto L80
	} else {
		goto L81
	}
L70:
	;
	v221 = v65
	goto L73
L71:
	;
	goto L72
L72:
	;
	v239 = v217
	goto L76
L73:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 8, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	if v221 != v233 {
		v221 = v232
		goto L73
	} else {
		goto L75
	}
L74:
	;
	v249 = v232
	goto L69
L75:
	;
	goto L74
L76:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	if v247 != 0 {
		v239 = v247
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v249 = v239
	goto L69
L78:
	;
	goto L77
L79:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616620, 0, 4)))
	if v271 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L80:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 16, 4)))
	if base.Ui32(v262) <= base.Ui32(v114) {
		goto L79
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	if v217 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L82
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v65
	v314 = v65 + int32(4)
	goto L30
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v249
	v314 = v249
	goto L30
L87:
	;
	v274 = int32(27616620)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v274
	v314 = v274
	goto L30
L88:
	;
	goto L89
L89:
	;
	__phi280 = int32(27616620)
	__phi282 = v271
	v280 = __phi280
	v282 = __phi282
	goto L90
L90:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 16, 4)))
	if base.Ui32(v114) < base.Ui32(v290) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v282
	v314 = v297
	goto L30
L92:
	;
	goto L91
L93:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	if v292 != 0 {
		__phi280 = v282
		__phi282 = v292
		v280 = __phi280
		v282 = __phi282
		goto L90
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	if base.Ui32(v114) <= base.Ui32(v290) {
		v297 = v280
		goto L92
	} else {
		goto L97
	}
L96:
	;
	v297 = v282
	goto L92
L97:
	;
	v295 = v282 + int32(4)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	if v296 != 0 {
		__phi280 = v295
		__phi282 = v296
		v280 = __phi280
		v282 = __phi282
		goto L90
	} else {
		goto L98
	}
L98:
	;
	v297 = v295
	goto L92
L99:
	;
	v495 = v315
	v499 = int32(0)
	goto L101
L100:
	;
	v317 = F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIj11file_name_tEEPvEELb1EE8allocateEmPKS6_jbb(m)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L26
	} else {
		goto L102
	}
L101:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 1))) = uint8(v499)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = v495
	m.G0 = v102 + int32(16)
	v506 = v15 + int32(76)
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4)))
	if v507 != 0 {
		goto L164
	} else {
		goto L165
	}
L102:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 16, 4))) = v319
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 32, 4))) = v321
	v323 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 24, 8))) = v323
	v325 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4))) = v325
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8))) = int64(0)
	base.Simd_p_fx334(m, v99, v317)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 68, 4))) = v337
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 72, 4))) = v339
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 76, 4))) = v341
	v344 = v317 + int32(72)
	if v341 == v325 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 80, 4))) = v354
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 12, 4)))
	v357 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = v357
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 8, 4))) = v356
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 4, 4))) = v357
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4))) = v317
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616616, 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	if v365 != 0 {
		goto L107
	} else {
		goto L108
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 68, 4))) = v344
	goto L103
L105:
	;
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 4))) = v344
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 48, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 44, 4))) = v15 + int32(80)
	goto L103
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616616, 0, 4))) = v365
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 4)))
	v369 = v368
	goto L109
L108:
	;
	v369 = v317
	goto L109
L109:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616620, 0, 4)))
	v375 = base.B2i32(v371 == v369)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 12, 1))) = uint8(v375)
	if v371 == v369 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v487 = int32(27616624)
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616624, 0, 4)))
	v490 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616624, 0, 4))) = v489 + v490
	v495 = v317
	v499 = v490
	goto L101
L111:
	;
	goto L110
L112:
	;
	v378 = v369
	goto L113
L113:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 8, 4)))
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 12, 1))))
	if v383 != 0 {
		goto L111
	} else {
		goto L115
	}
L114:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4)))
	if v443 != v378 {
		goto L146
	} else {
		goto L147
	}
L115:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 8, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	if v385 == v382 {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	goto L114
L117:
	;
	if v371 != v384 {
		v378 = v384
		goto L113
	} else {
		goto L144
	}
L118:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 4)))
	if v387 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L119:
	;
	goto L120
L120:
	;
	if v385 == int32(0) {
		goto L116
	} else {
		goto L142
	}
L121:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4)))
	if v397 == v378 {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 12, 1))))
	if v390 != 0 {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	v391 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 12, 1))) = uint8(v391)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 12, 1))) = uint8(base.B2i32(v371 == v384))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 12, 1))) = uint8(v391)
	goto L117
L124:
	;
	v416 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 12, 1))) = uint8(v416)
	v418 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 12, 1))) = uint8(v418)
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4))) = v421
	if v421 != 0 {
		goto L135
	} else {
		goto L136
	}
L125:
	;
	v414 = v382
	v415 = v384
	goto L124
L126:
	;
	goto L127
L127:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 4, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 4, 4))) = v400
	if v400 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 8, 4))) = v382
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 8, 4)))
	v404 = v403
	goto L130
L129:
	;
	v404 = v384
	goto L130
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 8, 4))) = v404
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
	if v406 == v382 {
		goto L132
	} else {
		goto L133
	}
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4))) = v382
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 8, 4))) = v399
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 8, 4)))
	v414 = v399
	v415 = v412
	goto L124
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4))) = v399
	goto L131
L133:
	;
	goto L134
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 4, 4))) = v399
	goto L131
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 8, 4))) = v415
	goto L137
L136:
	;
	goto L137
L137:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 8, 4))) = v424
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 4)))
	if v426 == v415 {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 4, 4))) = v415
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 8, 4))) = v420
	goto L110
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 4))) = v420
	goto L138
L140:
	;
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 4, 4))) = v420
	goto L138
L142:
	;
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 12, 1))))
	if v434 != 0 {
		goto L116
	} else {
		goto L143
	}
L143:
	;
	v435 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 12, 1))) = uint8(v435)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 12, 1))) = uint8(base.B2i32(v371 == v384))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 12, 1))) = uint8(v435)
	goto L117
L144:
	;
	goto L111
L145:
	;
	v461 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 12, 1))) = uint8(v461)
	v463 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 12, 1))) = uint8(v463)
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 4, 4)))
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 4, 4))) = v466
	if v466 != 0 {
		goto L156
	} else {
		goto L157
	}
L146:
	;
	v459 = v382
	v460 = v384
	goto L145
L147:
	;
	goto L148
L148:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4))) = v445
	if v445 != 0 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4))) = v382
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 8, 4)))
	v449 = v448
	goto L151
L150:
	;
	v449 = v384
	goto L151
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 8, 4))) = v449
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4)))
	if v451 == v382 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 4, 4))) = v382
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 8, 4))) = v443
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 8, 4)))
	v459 = v443
	v460 = v457
	goto L145
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4))) = v443
	goto L152
L154:
	;
	goto L155
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 4, 4))) = v443
	goto L152
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 8, 4))) = v460
	goto L158
L157:
	;
	goto L158
L158:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 8, 4))) = v469
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4)))
	if v471 == v460 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 4))) = v460
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 8, 4))) = v465
	goto L111
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 4))) = v465
	goto L159
L161:
	;
	goto L162
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 4, 4))) = v465
	goto L159
L163:
	;
	v513 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 43, 1))))
	if v513 < int32(0) {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v506, v508)
	mBase = m.M
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 4, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v506, v510)
	mBase = m.M
	F___wrap_free(m, v507)
	mBase = m.M
	goto L166
L165:
	;
	goto L166
L166:
	;
	goto L163
L167:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	if v517 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	goto L169
L169:
	;
	v579 = int32(0)
	goto L1
L170:
	;
	goto L169
L171:
	;
	F_dlfree(m, v517)
	mBase = m.M
	goto L170
L172:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v521 == int32(0) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v525 = F_malloc_usable_size(m, v517)
	mBase = m.M
	v528 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v525))
	goto L171
L174:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v72
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = l0
	F__Z15sql_print_errorPKcz(m, int32(8851191), v15)
	mBase = m.M
	v540 = m.ExcPending
	if v540 != 0 {
		goto L26
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = v72
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = l0
	F__Z17sql_print_warningPKcz(m, int32(8425486), v15+int32(16))
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L26
	} else {
		goto L178
	}
L177:
	;
	v542 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18737180, 0, 1))) = uint8(v542)
	v579 = int32(2)
	goto L1
L178:
	;
	goto L25
L179:
	;
	return int32(0)
L180:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL15set_many_valuesP3THDPvP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var __phi29 int32
	_ = __phi29
	var v34 int32
	_ = v34
	var __phi34 int32
	_ = __phi34
	var v43 int32
	_ = v43
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v122 int32
	_ = v122
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v148 int32
	_ = v148
	var v166 int32
	_ = v166
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v231 int32
	_ = v231
	var v249 int32
	_ = v249
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v282 int32
	_ = v282
	var v301 int32
	_ = v301
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v331 int32
	_ = v331
	v7 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	if l3 == v7 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v15 + int32(32)
	return v331
L2:
	;
	if v19 == int32(0) {
		v331 = v7
		goto L1
	} else {
		goto L62
	}
L3:
	;
	v331 = int32(1)
	goto L1
L4:
	;
	if l2 == int32(0) {
		v331 = v7
		goto L1
	} else {
		goto L29
	}
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if l2 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	if v19 == int32(0) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	__phi29 = l3
	__phi34 = l3 + int32(4)
	v29 = __phi29
	v34 = __phi34
	goto L8
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = int64(0)
	v43 = l2
	goto L11
L9:
	;
	goto L4
L10:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 60, 4)))
	if v103 != 0 {
		__phi29 = v29 + int32(56)
		__phi34 = v29 + int32(60)
		v29 = __phi29
		v34 = __phi34
		goto L8
	} else {
		goto L28
	}
L11:
	;
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v53), base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(int64(32))%64))), v58, v59, int32(0))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v94 = F__ZL13set_one_valueP25st_ha_create_table_optionP3THDPKN19engine_option_value5ValueEPvbP11st_mem_root(m, v29, l0, v15+int32(24), l1, l4, l5)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L15
	} else {
		goto L27
	}
L13:
	;
	goto L12
L14:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	if v88 != 0 {
		v43 = v88
		goto L11
	} else {
		goto L26
	}
L15:
	;
	return int32(0)
L16:
	;
	if v64 != 0 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 1))))
	if v68 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	if v71 == int32(0) {
		goto L14
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v75 = v43 + int32(8)
	v77 = F__ZL13set_one_valueP25st_ha_create_table_optionP3THDPKN19engine_option_value5ValueEPvbP11st_mem_root(m, v29, l0, v75, l1, l4|v68, l5)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L15
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	if v77 != 0 {
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v79 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 1))) = uint8(v79)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 52, 4)))
	if v81 == int32(0) {
		goto L10
	} else {
		goto L24
	}
L24:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	if v84 == int32(0) {
		goto L13
	} else {
		goto L25
	}
L25:
	;
	goto L10
L26:
	;
	goto L13
L27:
	;
	goto L10
L28:
	;
	goto L9
L29:
	;
	if l4 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v272
	F_my_error(m, int32(1911), int32(0), v15)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L15
	} else {
		goto L61
	}
L31:
	;
	v122 = l2
	goto L34
L32:
	;
	goto L33
L33:
	;
	v205 = l2
	goto L50
L34:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	if v132 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v138 = int32(0)
	goto L39
L37:
	;
	goto L38
L38:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 20, 1))))
	if v180 != 0 {
		goto L44
	} else {
		goto L45
	}
L39:
	;
	v148 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v133)), 0, 1))))
	goto L41
L40:
	;
	goto L38
L41:
	;
	if base.B2i32(base.B2i32(base.Ui32(v148-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(v148|int32(32)-int32(97)) < base.Ui32(int32(26))) == int32(0))&base.B2i32(v148 != int32(95)) != 0 {
		v272 = v133
		goto L30
	} else {
		goto L42
	}
L42:
	;
	v166 = v138 + int32(1)
	if v132 != v166 {
		v138 = v166
		goto L39
	} else {
		goto L43
	}
L43:
	;
	goto L40
L44:
	;
	v200 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 20, 1))) = uint8(v200)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 4)))
	if v202 != 0 {
		v122 = v202
		goto L34
	} else {
		goto L49
	}
L45:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v181 != 0 {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 1))))
	if v183&int32(16) == int32(0) {
		v272 = v182
		goto L30
	} else {
		goto L47
	}
L47:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 3644, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v182
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1911), v190, v15+int32(16))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L15
	} else {
		goto L48
	}
L48:
	;
	goto L44
L49:
	;
	v331 = v7
	goto L1
L50:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
	if v215 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v331 = v7
	goto L1
L52:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v221 = int32(0)
	goto L55
L53:
	;
	goto L54
L54:
	;
	v263 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 20, 1))) = uint8(v263)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 16, 4)))
	if v265 != 0 {
		v205 = v265
		goto L50
	} else {
		goto L60
	}
L55:
	;
	v231 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+v216)), 0, 1))))
	goto L57
L56:
	;
	goto L54
L57:
	;
	if base.B2i32(base.B2i32(base.Ui32(v231-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(v231|int32(32)-int32(97)) < base.Ui32(int32(26))) == int32(0))&base.B2i32(v231 != int32(95)) != 0 {
		v272 = v216
		goto L30
	} else {
		goto L58
	}
L58:
	;
	v249 = v221 + int32(1)
	if v215 != v249 {
		v221 = v249
		goto L55
	} else {
		goto L59
	}
L59:
	;
	goto L56
L60:
	;
	goto L51
L61:
	;
	goto L3
L62:
	;
	v301 = l3
	goto L63
L63:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = int64(0)
	v314 = F__ZL13set_one_valueP25st_ha_create_table_optionP3THDPKN19engine_option_value5ValueEPvbP11st_mem_root(m, v301, l0, v15+int32(24), l1, l4, l5)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L15
	} else {
		goto L65
	}
L64:
	;
	v331 = v7
	goto L1
L65:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301+int32(60))), 0, 4)))
	if v320 != 0 {
		v301 = v301 + int32(56)
		goto L63
	} else {
		goto L66
	}
L66:
	;
	goto L64
}
func F__ZL15store_bigendianyPhj(m *base.Module, l0 int64, l1 int32, l2 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v1 int64
	_ = v1
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v92 int32
	_ = v92
	var v96 int64
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v125 int32
	_ = v125
	var v147 int32
	_ = v147
	var v162 int32
	_ = v162
	v1 = l0
	switch l2 - int32(1) {
	case 0:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v1)
		return
	case 1:
		v7 = base.I32_wrap_i64(v1)
		v8 = int32(8)
		v14 = v7<<(uint(v8)%32) | int32(base.Ui32(v7&int32(65280))>>(uint(v8)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v14)
		return
	case 2:
		v17 = int64(base.Ui64(v1) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v17)
		v19 = base.I32_wrap_i64(v1)
		v20 = int32(8)
		v26 = v19<<(uint(v20)%32) | int32(base.Ui32(v19&int32(65280))>>(uint(v20)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 2))) = uint16(v26)
		return
	case 3:
		v28 = base.I32_wrap_i64(v1)
		v42 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v28) >> (uint(int32(24)) % 32)))
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v28)>>(uint(int32(16))%32)))
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v28)>>(uint(int32(8))%32)))
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v28)
		base.Simd_p_v128_store32_lane(m, l1, v42, v42, __sv1, __sv1__h)
		return
	case 4:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v1)
		v50 = base.I32_wrap_i64(v1)
		v63 = int32(0)
		__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v1) >> (uint(int64(32)) % 64))))
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v50)>>(uint(int32(24))%32)))
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v50)>>(uint(int32(16))%32)))
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v50)>>(uint(int32(8))%32)))
		base.Simd_p_v128_store32_lane(m, l1, v63, v63, __sv5, __sv5__h)
		return
	case 5:
		v66 = base.I32_wrap_i64(v1)
		v67 = int32(8)
		v73 = v66<<(uint(v67)%32) | int32(base.Ui32(v66&int32(65280))>>(uint(v67)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v73)
		v92 = int32(0)
		__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v1) >> (uint(int64(40)) % 64))))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v1)>>(uint(int64(32))%64))))
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v66)>>(uint(int32(24))%32)))
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v66)>>(uint(int32(16))%32)))
		base.Simd_p_v128_store32_lane(m, l1, v92, v92, __sv9, __sv9__h)
		return
	case 6:
		v96 = int64(base.Ui64(v1) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v96)
		v98 = base.I32_wrap_i64(v1)
		v99 = int32(8)
		v105 = v98<<(uint(v99)%32) | int32(base.Ui32(v98&int32(65280))>>(uint(v99)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 2))) = uint16(v105)
		v125 = int32(0)
		__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v1) >> (uint(int64(48)) % 64))))
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v1)>>(uint(int64(40))%64))))
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v1)>>(uint(int64(32))%64))))
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v98)>>(uint(int32(24))%32)))
		base.Simd_p_v128_store32_lane(m, l1, v125, v125, __sv13, __sv13__h)
		return
	case 7:
		v147 = base.I32_wrap_i64(v1)
		v162 = int32(0)
		__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v1) >> (uint(int64(56)) % 64))))
		__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v1)>>(uint(int64(48))%64))))
		__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v1)>>(uint(int64(40))%64))))
		__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v1)>>(uint(int64(32))%64))))
		__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v147)>>(uint(int32(24))%32)))
		__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v147)>>(uint(int32(16))%32)))
		__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v147)>>(uint(int32(8))%32)))
		__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v147)
		base.Simd_p_v128_store64_lane(m, l1, v162, v162, __sv17, __sv17__h)
		return
	default:
		return
	}
}
