package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL10plugin_addP11st_mem_rootbPK25st_mysql_const_lex_stringPS1_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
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
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v11 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(32)
	return v265
L2:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v34) {
		goto L15
	} else {
		goto L16
	}
L3:
	;
	v15 = F__ZL20plugin_find_internalPK25st_mysql_const_lex_stringi(m, l2, int32(-1))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v15 == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v21
	if l1 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v26 = l4 | int32(1024)
	goto L9
L8:
	;
	v26 = l4
	goto L9
L9:
	;
	F_my_error(m, int32(1968), v26, v9+int32(16))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	if l1 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v33 = int32(1)
	goto L13
L12:
	;
	v33 = int32(2)
	goto L13
L13:
	;
	v265 = v33
	goto L1
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(8756576)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8563614)
	F_my_error(m, int32(1289), l4, v9)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L4
	} else {
		goto L73
	}
L15:
	;
	v39 = int32(3)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), int32(8542283), v39, v40+v34-v39, v39, int32(0))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L18
	}
L16:
	;
	v54 = v34
	goto L17
L17:
	;
	v56 = v54 + int32(4)
	v57 = F_alloc_root(m, l0, v56)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L4
	} else {
		goto L20
	}
L18:
	;
	if v49 == int32(0) {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v54 = v53
	goto L17
L20:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v59 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	base.MemoryCopy(m, v57, v60, v59)
	goto L23
L22:
	;
	goto L23
L23:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v63 = v57 + v62
	v64 = int32(8542283)
	v65 = v56 - v62
	if (v63^v64)&int32(3) != 0 {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	v244 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v57-int32(1))), 0, 1))) = uint8(v244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v57
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v247 + int32(3)
	goto L14
L25:
	;
	if v232 != 0 {
		goto L70
	} else {
		goto L71
	}
L26:
	;
	v232 = int32(0)
	v234 = v225
	goto L25
L27:
	;
	v206 = v198
	v207 = v199
	v208 = v200
	goto L64
L28:
	;
	if v188 == int32(0) {
		v225 = v189
		goto L26
	} else {
		goto L63
	}
L29:
	;
	v188 = v65
	v189 = v63
	v190 = v64
	goto L28
L30:
	;
	goto L31
L31:
	;
	goto L34
L32:
	;
	if v152 == int32(0) {
		v225 = v150
		goto L26
	} else {
		goto L54
	}
L34:
	;
	goto L35
L35:
	;
	if v65 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v149 = v65
	v150 = v63
	v151 = v64
	v152 = base.B2i32(v65 != int32(0))
	goto L32
L37:
	;
	goto L38
L38:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8542283, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))) = uint8(v82)
	if v82 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v232 = v65
	v234 = v63
	goto L25
L40:
	;
	goto L41
L41:
	;
	v86 = int32(1)
	v89 = v65 - v86
	goto L42
L42:
	;
	v149 = v89
	v150 = v63 + v86
	v151 = int32(8542284)
	v152 = base.B2i32(v89 != int32(0))
	goto L32
L54:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 1))))
	if v156 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v232 = v149
	v234 = v150
	goto L25
L56:
	;
	goto L57
L57:
	;
	if base.Ui32(v149) < base.Ui32(int32(4)) {
		v188 = v149
		v189 = v150
		v190 = v151
		goto L28
	} else {
		goto L58
	}
L58:
	;
	v163 = v149
	v164 = v150
	v165 = v151
	goto L59
L59:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v173 = int32(-2139062144)
	if (int32(16843008)-v170|v170)&v173 != v173 {
		v198 = v163
		v199 = v164
		v200 = v165
		goto L27
	} else {
		goto L61
	}
L60:
	;
	v188 = v183
	v189 = v179
	v190 = v181
	goto L28
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v170
	v178 = int32(4)
	v179 = v164 + v178
	v181 = v165 + v178
	v183 = v163 - v178
	if base.Ui32(int32(3)) < base.Ui32(v183) {
		v163 = v183
		v164 = v179
		v165 = v181
		goto L59
	} else {
		goto L62
	}
L62:
	;
	goto L60
L63:
	;
	v198 = v188
	v199 = v189
	v200 = v190
	goto L27
L64:
	;
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))) = uint8(v212)
	if v212 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v225 = v217
	goto L26
L66:
	;
	v232 = v206
	v234 = v207
	goto L25
L67:
	;
	goto L68
L68:
	;
	v216 = int32(1)
	v217 = v207 + v216
	v221 = v206 - v216
	if v221 != 0 {
		v206 = v221
		v207 = v217
		v208 = v208 + v216
		goto L64
	} else {
		goto L69
	}
L69:
	;
	goto L65
L70:
	;
	base.MemoryFill(m, v234, int32(0), v232)
	goto L72
L71:
	;
	goto L72
L72:
	;
	goto L24
L73:
	;
	v265 = int32(2)
	goto L1
}
func F__ZL10plugin_delP13st_plugin_intj(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163, v163__h uint64
	_, _ = v163, v163__h
	var v175 int32
	_ = v175
	v6, v6__h = 0x0, 0x0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v7&(l1|int32(36)) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4)))
	if v12 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v61 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v15 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v22 = v15
	v23 = v12 + int32(4)
	goto L7
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v26&int32(32895) != int32(32773) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L4
L9:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v54 != 0 {
		v22 = v54
		v23 = v23 + int32(4)
		goto L7
	} else {
		goto L19
	}
L10:
	;
	if v26&int32(256) != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	F_my_free(m, v46)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L15
	} else {
		goto L18
	}
L12:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v35 = F__ZL13find_bookmarkPKcS0_i(m, int32(0), v34, v26)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v45 = v43
	goto L11
L15:
	;
	return
L16:
	;
	if v35 == int32(0) {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402860, 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v45 = v40 + v41
	goto L11
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = int32(0)
	goto L9
L19:
	;
	goto L8
L20:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v136 != 0 {
		goto L33
	} else {
		goto L34
	}
L21:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v66 = v61 & int32(3)
	if v66 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if base.Ui32(v61) < base.Ui32(int32(4)) {
		goto L20
	} else {
		goto L29
	}
L23:
	;
	v87 = v64
	v89 = v61
	goto L22
L24:
	;
	goto L25
L25:
	;
	v72 = v64
	v73 = v66
	goto L26
L26:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v80
	v83 = v72 + int32(8)
	v85 = v73 - int32(1)
	if v85 != 0 {
		v72 = v83
		v73 = v85
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v87 = v83
	v89 = v61 & int32(-4)
	goto L22
L28:
	;
	goto L27
L29:
	;
	v95 = v87
	v97 = v89
	goto L30
L30:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v101 = int32(4)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v101)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4))) = v103
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(8))), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(12))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v110
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(16))), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(20))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = v117
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(24))), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(28))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v124
	v129 = v97 - v101
	if v129 != 0 {
		v95 = v95 + int32(32)
		v97 = v129
		goto L30
	} else {
		goto L32
	}
L31:
	;
	goto L20
L32:
	;
	goto L31
L33:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	v143 = F_my_hash_delete(m, v138<<(uint(int32(6))%32)+int32(27478448), l0)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L15
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(4)
	goto L3
L36:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v145 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(1)
	F_free_root(m, l0+int32(40), int32(0))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L15
	} else {
		goto L45
	}
L38:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 4)))
	v150 = v148 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 24, 4))) = v150
	if v150 != 0 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	F_my_free(m, v152)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L15
	} else {
		goto L40
	}
L40:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 36, 1))))
	if v155 == int32(1) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 12, 4)))
	F_my_free(m, v158)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L15
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 8))) = int64(0)
	v163, v163__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v145, int32(16), v163, v163__h)
	base.Simd_p_v128_store(m, v145, int32(0), v6, v6__h)
	goto L37
L44:
	;
	goto L43
L45:
	;
	return
}
func F__ZL10sp_compileP3THDP6StringyP10sp_packageP27Stored_program_creation_ctx(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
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
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v134 int64
	_ = v134
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	v6 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(192)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4)))
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8)))
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 120, 8))) = int64(0)
	v24 = v16 + int32(128)
	v25, v25__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 4))) = v6
	base.Simd_p_v128_store(m, v24, int32(32), v25, v25__h)
	base.Simd_p_v128_store(m, v24, int32(16), v25, v25__h)
	base.Simd_p_v128_store(m, v24, v6, v25, v25__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 180, 8))) = int64(12884901889)
	v41 = v16 + int32(120)
	F__Z9lex_startP3THD(m, l0)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		v133 = int32(m.ExcTag)
		v134 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v16
		F__ZN10Yacc_stateD2Ev(m, v41)
		mBase = m.M
		v140 = m.ExcPending
		if v140 != 0 {
		} else {
			{
				m.ExcTag = uint32(v133)
				m.ExcVals[0] = uint64(v134)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414876, 0, 4)))
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v49 = int32(8192)
		F__Z14init_sql_allocjP11st_mem_rootjjm(m, v45, v46+int32(4404), v49, v49, int32(0))
		mBase = m.M
		v53 = m.ExcPending
		if v53 != 0 {
			v133 = int32(m.ExcTag)
			v134 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v16
			F__ZN10Yacc_stateD2Ev(m, v41)
			mBase = m.M
			v140 = m.ExcPending
			if v140 != 0 {
			} else {
				{
					m.ExcTag = uint32(v133)
					m.ExcVals[0] = uint64(v134)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4440, 4))) = v54 + int32(4404)
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4440, 4)))
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if v61 != 0 {
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				if base.Ui32(v58) < base.Ui32(v62) {
					v71 = v61
					v73 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v71)), 0, 1))) = uint8(v73)
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v78 = F_strmake_root(m, v60, v76, v77)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						v133 = int32(m.ExcTag)
						v134 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v16
						F__ZN10Yacc_stateD2Ev(m, v41)
						mBase = m.M
						v140 = m.ExcPending
						if v140 != 0 {
						} else {
							{
								m.ExcTag = uint32(v133)
								m.ExcVals[0] = uint64(v134)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if v78 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v80
							F_my_error(m, int32(1037), int32(4096), v16)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v133 = int32(m.ExcTag)
								v134 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v16
								F__ZN10Yacc_stateD2Ev(m, v41)
								mBase = m.M
								v140 = m.ExcPending
								if v140 != 0 {
								} else {
									{
										m.ExcTag = uint32(v133)
										m.ExcVals[0] = uint64(v134)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v142 = int32(0)
								F__ZN10Yacc_stateD2Ev(m, v41)
								mBase = m.M
								v146 = m.ExcPending
								if v146 != 0 {
									return int32(0)
								} else {
									m.G0 = v16 + int32(192)
									return v142
								}
							}
						} else {
							v91 = F__ZN16Lex_input_stream4initEP3THDPcm(m, v16+int32(4), l0, v78, v80)
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								v133 = int32(m.ExcTag)
								v134 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v16
								F__ZN10Yacc_stateD2Ev(m, v41)
								mBase = m.M
								v140 = m.ExcPending
								if v140 != 0 {
								} else {
									{
										m.ExcTag = uint32(v133)
										m.ExcVals[0] = uint64(v134)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								if v91 == int32(0) {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4396, 4))) = l3
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4))) = int32(0)
									v101 = F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m, l0, v16+int32(4), l4)
									mBase = m.M
									v102 = m.ExcPending
									if v102 != 0 {
										v133 = int32(m.ExcTag)
										v134 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v16
										F__ZN10Yacc_stateD2Ev(m, v41)
										mBase = m.M
										v140 = m.ExcPending
										if v140 != 0 {
										} else {
											{
												m.ExcTag = uint32(v133)
												m.ExcVals[0] = uint64(v134)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4396, 4)))
										if (v101^int32(-1))&base.B2i32(v103 != int32(0)) != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 2484, 4))) = v80
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 2480, 4))) = v78
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = v19
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v20
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4))) = v18
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 24, 4)))
											m.T0[v125].(func(*base.Module, int32))(m, v104)
											mBase = m.M
											v127 = m.ExcPending
											if v127 != 0 {
												v133 = int32(m.ExcTag)
												v134 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v16
												F__ZN10Yacc_stateD2Ev(m, v41)
												mBase = m.M
												v140 = m.ExcPending
												if v140 != 0 {
												} else {
													{
														m.ExcTag = uint32(v133)
														m.ExcVals[0] = uint64(v134)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v142 = v104
												F__ZN10Yacc_stateD2Ev(m, v41)
												mBase = m.M
												v146 = m.ExcPending
												if v146 != 0 {
													return int32(0)
												} else {
													m.G0 = v16 + int32(192)
													return v142
												}
											}
										} else {
											F__ZN7sp_head7destroyEPS_(m, v104)
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												v133 = int32(m.ExcTag)
												v134 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v16
												F__ZN10Yacc_stateD2Ev(m, v41)
												mBase = m.M
												v140 = m.ExcPending
												if v140 != 0 {
												} else {
													{
														m.ExcTag = uint32(v133)
														m.ExcVals[0] = uint64(v134)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4))) = v18
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = v19
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v20
												v142 = int32(0)
												F__ZN10Yacc_stateD2Ev(m, v41)
												mBase = m.M
												v146 = m.ExcPending
												if v146 != 0 {
													return int32(0)
												} else {
													m.G0 = v16 + int32(192)
													return v142
												}
											}
										}
									}
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = v19
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v20
									v142 = int32(0)
									F__ZN10Yacc_stateD2Ev(m, v41)
									mBase = m.M
									v146 = m.ExcPending
									if v146 != 0 {
										return int32(0)
									} else {
										m.G0 = v16 + int32(192)
										return v142
									}
								}
							}
						}
					}
				} else {
					v65 = l1 + int32(4)
					v68 = F__ZN13Binary_string11realloc_rawEm(m, v65, v58+int32(1))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						v133 = int32(m.ExcTag)
						v134 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v16
						F__ZN10Yacc_stateD2Ev(m, v41)
						mBase = m.M
						v140 = m.ExcPending
						if v140 != 0 {
						} else {
							{
								m.ExcTag = uint32(v133)
								m.ExcVals[0] = uint64(v134)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						if v68 != 0 {
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v71 = v70
							v73 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v71)), 0, 1))) = uint8(v73)
						}
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v78 = F_strmake_root(m, v60, v76, v77)
						mBase = m.M
						v79 = m.ExcPending
						if v79 != 0 {
							v133 = int32(m.ExcTag)
							v134 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v16
							F__ZN10Yacc_stateD2Ev(m, v41)
							mBase = m.M
							v140 = m.ExcPending
							if v140 != 0 {
							} else {
								{
									m.ExcTag = uint32(v133)
									m.ExcVals[0] = uint64(v134)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							if v78 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v80
								F_my_error(m, int32(1037), int32(4096), v16)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v133 = int32(m.ExcTag)
									v134 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v16
									F__ZN10Yacc_stateD2Ev(m, v41)
									mBase = m.M
									v140 = m.ExcPending
									if v140 != 0 {
									} else {
										{
											m.ExcTag = uint32(v133)
											m.ExcVals[0] = uint64(v134)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v142 = int32(0)
									F__ZN10Yacc_stateD2Ev(m, v41)
									mBase = m.M
									v146 = m.ExcPending
									if v146 != 0 {
										return int32(0)
									} else {
										m.G0 = v16 + int32(192)
										return v142
									}
								}
							} else {
								v91 = F__ZN16Lex_input_stream4initEP3THDPcm(m, v16+int32(4), l0, v78, v80)
								mBase = m.M
								v92 = m.ExcPending
								if v92 != 0 {
									v133 = int32(m.ExcTag)
									v134 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v16
									F__ZN10Yacc_stateD2Ev(m, v41)
									mBase = m.M
									v140 = m.ExcPending
									if v140 != 0 {
									} else {
										{
											m.ExcTag = uint32(v133)
											m.ExcVals[0] = uint64(v134)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									if v91 == int32(0) {
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4396, 4))) = l3
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4))) = int32(0)
										v101 = F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m, l0, v16+int32(4), l4)
										mBase = m.M
										v102 = m.ExcPending
										if v102 != 0 {
											v133 = int32(m.ExcTag)
											v134 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v16
											F__ZN10Yacc_stateD2Ev(m, v41)
											mBase = m.M
											v140 = m.ExcPending
											if v140 != 0 {
											} else {
												{
													m.ExcTag = uint32(v133)
													m.ExcVals[0] = uint64(v134)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4396, 4)))
											if (v101^int32(-1))&base.B2i32(v103 != int32(0)) != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 2484, 4))) = v80
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 2480, 4))) = v78
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = v19
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v20
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4))) = v18
												v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 24, 4)))
												m.T0[v125].(func(*base.Module, int32))(m, v104)
												mBase = m.M
												v127 = m.ExcPending
												if v127 != 0 {
													v133 = int32(m.ExcTag)
													v134 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v16
													F__ZN10Yacc_stateD2Ev(m, v41)
													mBase = m.M
													v140 = m.ExcPending
													if v140 != 0 {
													} else {
														{
															m.ExcTag = uint32(v133)
															m.ExcVals[0] = uint64(v134)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v142 = v104
													F__ZN10Yacc_stateD2Ev(m, v41)
													mBase = m.M
													v146 = m.ExcPending
													if v146 != 0 {
														return int32(0)
													} else {
														m.G0 = v16 + int32(192)
														return v142
													}
												}
											} else {
												F__ZN7sp_head7destroyEPS_(m, v104)
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
													v133 = int32(m.ExcTag)
													v134 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v16
													F__ZN10Yacc_stateD2Ev(m, v41)
													mBase = m.M
													v140 = m.ExcPending
													if v140 != 0 {
													} else {
														{
															m.ExcTag = uint32(v133)
															m.ExcVals[0] = uint64(v134)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4))) = v18
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = v19
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v20
													v142 = int32(0)
													F__ZN10Yacc_stateD2Ev(m, v41)
													mBase = m.M
													v146 = m.ExcPending
													if v146 != 0 {
														return int32(0)
													} else {
														m.G0 = v16 + int32(192)
														return v142
													}
												}
											}
										}
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = v19
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v20
										v142 = int32(0)
										F__ZN10Yacc_stateD2Ev(m, v41)
										mBase = m.M
										v146 = m.ExcPending
										if v146 != 0 {
											return int32(0)
										} else {
											m.G0 = v16 + int32(192)
											return v142
										}
									}
								}
							}
						}
					}
				}
			} else {
				v65 = l1 + int32(4)
				v68 = F__ZN13Binary_string11realloc_rawEm(m, v65, v58+int32(1))
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					v133 = int32(m.ExcTag)
					v134 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v16
					F__ZN10Yacc_stateD2Ev(m, v41)
					mBase = m.M
					v140 = m.ExcPending
					if v140 != 0 {
					} else {
						{
							m.ExcTag = uint32(v133)
							m.ExcVals[0] = uint64(v134)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v68 != 0 {
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
						v71 = v70
						v73 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v71)), 0, 1))) = uint8(v73)
					}
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v78 = F_strmake_root(m, v60, v76, v77)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						v133 = int32(m.ExcTag)
						v134 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v16
						F__ZN10Yacc_stateD2Ev(m, v41)
						mBase = m.M
						v140 = m.ExcPending
						if v140 != 0 {
						} else {
							{
								m.ExcTag = uint32(v133)
								m.ExcVals[0] = uint64(v134)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if v78 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v80
							F_my_error(m, int32(1037), int32(4096), v16)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v133 = int32(m.ExcTag)
								v134 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v16
								F__ZN10Yacc_stateD2Ev(m, v41)
								mBase = m.M
								v140 = m.ExcPending
								if v140 != 0 {
								} else {
									{
										m.ExcTag = uint32(v133)
										m.ExcVals[0] = uint64(v134)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v142 = int32(0)
								F__ZN10Yacc_stateD2Ev(m, v41)
								mBase = m.M
								v146 = m.ExcPending
								if v146 != 0 {
									return int32(0)
								} else {
									m.G0 = v16 + int32(192)
									return v142
								}
							}
						} else {
							v91 = F__ZN16Lex_input_stream4initEP3THDPcm(m, v16+int32(4), l0, v78, v80)
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								v133 = int32(m.ExcTag)
								v134 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v16
								F__ZN10Yacc_stateD2Ev(m, v41)
								mBase = m.M
								v140 = m.ExcPending
								if v140 != 0 {
								} else {
									{
										m.ExcTag = uint32(v133)
										m.ExcVals[0] = uint64(v134)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								if v91 == int32(0) {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4396, 4))) = l3
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4))) = int32(0)
									v101 = F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m, l0, v16+int32(4), l4)
									mBase = m.M
									v102 = m.ExcPending
									if v102 != 0 {
										v133 = int32(m.ExcTag)
										v134 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v16
										F__ZN10Yacc_stateD2Ev(m, v41)
										mBase = m.M
										v140 = m.ExcPending
										if v140 != 0 {
										} else {
											{
												m.ExcTag = uint32(v133)
												m.ExcVals[0] = uint64(v134)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4396, 4)))
										if (v101^int32(-1))&base.B2i32(v103 != int32(0)) != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 2484, 4))) = v80
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 2480, 4))) = v78
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = v19
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v20
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4))) = v18
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 24, 4)))
											m.T0[v125].(func(*base.Module, int32))(m, v104)
											mBase = m.M
											v127 = m.ExcPending
											if v127 != 0 {
												v133 = int32(m.ExcTag)
												v134 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v16
												F__ZN10Yacc_stateD2Ev(m, v41)
												mBase = m.M
												v140 = m.ExcPending
												if v140 != 0 {
												} else {
													{
														m.ExcTag = uint32(v133)
														m.ExcVals[0] = uint64(v134)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v142 = v104
												F__ZN10Yacc_stateD2Ev(m, v41)
												mBase = m.M
												v146 = m.ExcPending
												if v146 != 0 {
													return int32(0)
												} else {
													m.G0 = v16 + int32(192)
													return v142
												}
											}
										} else {
											F__ZN7sp_head7destroyEPS_(m, v104)
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												v133 = int32(m.ExcTag)
												v134 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v16
												F__ZN10Yacc_stateD2Ev(m, v41)
												mBase = m.M
												v140 = m.ExcPending
												if v140 != 0 {
												} else {
													{
														m.ExcTag = uint32(v133)
														m.ExcVals[0] = uint64(v134)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10476, 4))) = v18
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = v19
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v20
												v142 = int32(0)
												F__ZN10Yacc_stateD2Ev(m, v41)
												mBase = m.M
												v146 = m.ExcPending
												if v146 != 0 {
													return int32(0)
												} else {
													m.G0 = v16 + int32(192)
													return v142
												}
											}
										}
									}
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8))) = v19
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8))) = v20
									v142 = int32(0)
									F__ZN10Yacc_stateD2Ev(m, v41)
									mBase = m.M
									v146 = m.ExcPending
									if v146 != 0 {
										return int32(0)
									} else {
										m.G0 = v16 + int32(192)
										return v142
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
