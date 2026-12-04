package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_free_keys(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18972708, 0, 4)))
	F_wolfSSL_EVP_PKEY_free(m, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
func F_write_keys_1(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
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
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int64
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v148 int32
	_ = v148
	if l3 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v148
L2:
	;
	v148 = int32(1)
	goto L1
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1188, 4)))
	v13 = base.I32_wrap_i64(l2)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1228, 4)))
	F_my_qsort2(m, l1, v13, int32(4), v15, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(24))), 0, 4)))
	if v22 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 612, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
	if v29 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 104, 4)))
	if v64 == int32(2) {
		goto L18
	} else {
		goto L19
	}
L9:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 84, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 100852, 4)))
	v60 = F_open_cached_file(m, l4, v54, int32(8724628), int32(524288), v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L4
	} else {
		goto L16
	}
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v54 = v33
	goto L9
L11:
	;
	goto L12
L12:
	;
	v35 = v25 + int32(40)
	v36 = F___pthread_mutex_lock(m, v35)
	mBase = m.M
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v38<<(uint(int32(2))%32))), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
	if v38 != v46 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v48 = v38 + int32(1)
	goto L15
L14:
	;
	v48 = int32(0)
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4))) = v48
	v50 = F___pthread_mutex_unlock(m, v35)
	mBase = m.M
	v54 = v42
	goto L9
L16:
	;
	if v60 != 0 {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	goto L8
L18:
	;
	v67 = int32(40)
	goto L20
L19:
	;
	v67 = int32(16)
	goto L20
L20:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v67)), 0, 4)))
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v70 + base.I64_extend_i32_s(v69-v71)
	v77 = int32(0)
	if v13 == v77 {
		v148 = v77
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v81 = v13 << (uint(int32(2)) % 32)
	if v12 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v82 = v81
	v83 = l1
	goto L25
L23:
	;
	goto L24
L24:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 44, 4)))
	if base.Ui32(v106) <= base.Ui32(v107) {
		v148 = v77
		goto L1
	} else {
		goto L37
	}
L25:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 44, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	if base.Ui32(v93+v12) <= base.Ui32(v92) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v102 = int32(4)
	v105 = v82 - v102
	if v105 != 0 {
		v82 = v105
		v83 = v83 + v102
		goto L25
	} else {
		goto L36
	}
L28:
	;
	if v12 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v100 = F__my_b_write(m, l4, v91, v12)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L4
	} else {
		goto L34
	}
L31:
	;
	base.MemoryCopy(m, v93, v91, v12)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4))) = v97 + v12
	goto L27
L34:
	;
	if v100 != 0 {
		goto L2
	} else {
		goto L35
	}
L35:
	;
	goto L27
L36:
	;
	v148 = v77
	goto L1
L37:
	;
	v109 = v81
	v110 = l1
	goto L38
L38:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 44, 4)))
	if base.Ui32(v119) < base.Ui32(v118) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	return int32(0)
L40:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v123 = F__my_b_write(m, l4, v121, int32(0))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L4
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v125 = int32(4)
	v128 = v109 - v125
	if v128 != 0 {
		v109 = v128
		v110 = v110 + v125
		goto L38
	} else {
		goto L45
	}
L43:
	;
	if v123 != 0 {
		goto L2
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	goto L39
}
func F_write_keys_varlen_2(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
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
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v76 int32
	_ = v76
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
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
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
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
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v232 int32
	_ = v232
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = int32(1)
	if l3 == int32(0) {
		v232 = v15
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v232
L2:
	;
	v18 = base.I32_wrap_i64(l2)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1236, 4)))
	F_my_qsort2(m, l1, v18, int32(4), v20, l0)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(24))), 0, 4)))
	if v27 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 612, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4)))
	if v34 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 104, 4)))
	if v69 == int32(2) {
		goto L17
	} else {
		goto L18
	}
L8:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 88, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 100852, 4)))
	v65 = F_open_cached_file(m, l4, v59, int32(8724628), int32(524288), v64)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L3
	} else {
		goto L15
	}
L9:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v59 = v38
	goto L8
L10:
	;
	goto L11
L11:
	;
	v40 = v30 + int32(40)
	v41 = F___pthread_mutex_lock(m, v40)
	mBase = m.M
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v43<<(uint(int32(2))%32))), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4)))
	if v43 != v51 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v53 = v43 + int32(1)
	goto L14
L13:
	;
	v53 = int32(0)
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4))) = v53
	v55 = F___pthread_mutex_unlock(m, v40)
	mBase = m.M
	v59 = v47
	goto L8
L15:
	;
	if v65 != 0 {
		v232 = v15
		goto L1
	} else {
		goto L16
	}
L16:
	;
	goto L7
L17:
	;
	v72 = int32(40)
	goto L19
L18:
	;
	v72 = int32(16)
	goto L19
L19:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v72)), 0, 4)))
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v75 + base.I64_extend_i32_s(v74-v76)
	if v18 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v87 = l1
	v89 = v18 << (uint(int32(2)) % 32)
	goto L23
L21:
	;
	goto L22
L22:
	;
	v232 = int32(0)
	goto L1
L23:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(544))), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 42, 1))))
	if v102&int32(40) == int32(0) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L22
L25:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 2))) = uint16(v177)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 44, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	if base.Ui32(v180+int32(2)) <= base.Ui32(v179) {
		goto L49
	} else {
		goto L50
	}
L26:
	;
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 50, 2))))
	v177 = v107
	goto L25
L27:
	;
	goto L28
L28:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 72, 4)))
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 20, 1))))
	if v109 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 16, 2))))
	v177 = v168 + (v165 - v97)
	goto L25
L30:
	;
	v164 = v108
	v165 = v97
	goto L29
L31:
	;
	goto L32
L32:
	;
	v114 = v108
	v115 = v97
	goto L33
L33:
	;
	v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(14))), 0, 2))))
	if v120&int32(16) == int32(0) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v164 = v158
	v165 = v156
	goto L29
L35:
	;
	v158 = v114 + int32(24)
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(44))), 0, 1))))
	if v161 != 0 {
		v114 = v158
		v115 = v156
		goto L33
	} else {
		goto L47
	}
L36:
	;
	if v120&int32(41) != 0 {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	v130 = v115
	goto L36
L38:
	;
	goto L39
L39:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	v127 = v115 + int32(1)
	if v125 == int32(0) {
		v156 = v127
		goto L35
	} else {
		goto L40
	}
L40:
	;
	v130 = v127
	goto L36
L41:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	if v134 != int32(255) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(16))), 0, 2))))
	v156 = v130 + v150
	goto L35
L44:
	;
	v144 = v134
	v145 = int32(1)
	goto L46
L45:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 2, 1))))
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 1, 1))))
	v144 = v138 | v139<<(uint(int32(8))%32)
	v145 = int32(3)
	goto L46
L46:
	;
	v156 = v130 + v145 + v144
	goto L35
L47:
	;
	goto L34
L48:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 44, 4)))
	v200 = v197 & int32(65535)
	if base.Ui32(v196+v200) <= base.Ui32(v198) {
		goto L55
	} else {
		goto L56
	}
L49:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 2))) = uint16(v177)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	v187 = v185 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4))) = v187
	v196 = v187
	v197 = v177
	goto L48
L50:
	;
	goto L51
L51:
	;
	v192 = F__my_b_write(m, l4, v13+int32(14), int32(2))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L3
	} else {
		goto L52
	}
L52:
	;
	if v192 != 0 {
		v232 = v192
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 14, 2))))
	v196 = v194
	v197 = v195
	goto L48
L54:
	;
	v212 = int32(4)
	v215 = v89 - v212
	if v215 != 0 {
		v87 = v87 + v212
		v89 = v215
		goto L23
	} else {
		goto L64
	}
L55:
	;
	if v200 == int32(0) {
		goto L54
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v209 = F__my_b_write(m, l4, v97, v200)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L3
	} else {
		goto L62
	}
L58:
	;
	if v200 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	base.MemoryCopy(m, v196, v97, v200)
	goto L61
L60:
	;
	goto L61
L61:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4))) = v206 + v200
	goto L54
L62:
	;
	if v209 != 0 {
		v232 = v209
		goto L1
	} else {
		goto L63
	}
L63:
	;
	goto L54
L64:
	;
	goto L24
}
