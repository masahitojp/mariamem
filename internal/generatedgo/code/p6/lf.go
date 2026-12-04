package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F_lf_hash_destroy(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	v2 = int32(0)
	v16 = v2
	v17 = int32(4)
	goto L3
L1:
	;
	v129 = l0 + int32(20)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 40, 4)))
	if v130 != 0 {
		goto L28
	} else {
		goto L29
	}
L2:
	;
	if v98 == int32(0) {
		goto L1
	} else {
		goto L17
	}
L3:
	;
	v21 = v17 - int32(1)
	v25 = v16 - int32(4)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(16003212))), 0, 4)))
	if base.Ui32(v2) < base.Ui32(v26) {
		v16 = v25
		v17 = v21
		goto L3
	} else {
		goto L5
	}
L4:
	;
	v28 = v2 - v26
	v31 = l0 + v25 + int32(16)
	if v21 <= int32(0) {
		v76 = v28
		v80 = v31
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L4
L6:
	;
	v98 = v88
	goto L2
L7:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	if v81 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	v34 = int32(0)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v35 == v34 {
		v88 = v34
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(16003232))), 0, 4)))
	v41 = base.I32_div_u_s(v28, v40)
	v43 = v28 - v41*v40
	v46 = v35 + v41<<(uint(int32(2))%32)
	if v25 == int32(-12) {
		v76 = v43
		v80 = v46
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v49 == int32(0) {
		v88 = v34
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(16003228))), 0, 4)))
	v55 = base.I32_div_u_s(v43, v54)
	v57 = v43 - v55*v54
	v60 = v49 + v55<<(uint(int32(2))%32)
	if v21 < int32(3) {
		v76 = v57
		v80 = v60
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	if v63 == int32(0) {
		v88 = v34
		goto L6
	} else {
		goto L13
	}
L13:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(16003224))), 0, 4)))
	v69 = base.I32_div_u_s(v57, v68)
	v76 = v57 - v69*v68
	v80 = v63 + v69<<(uint(int32(2))%32)
	goto L7
L14:
	;
	v98 = int32(0)
	goto L2
L15:
	;
	goto L16
L16:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v88 = v81 + v85*v76
	goto L6
L17:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v101 == int32(0) {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v107 = v101
	goto L19
L19:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 1))))
	if v110&int32(1) == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L1
L21:
	;
	F_my_free(m, v107)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L24
	} else {
		goto L26
	}
L22:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if v115 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	m.T0[v115].(func(*base.Module, int32))(m, v107)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	return
L25:
	;
	goto L21
L26:
	;
	if v109 != 0 {
		v107 = v109
		goto L19
	} else {
		goto L27
	}
L27:
	;
	goto L20
L28:
	;
	v132 = v130
	goto L31
L29:
	;
	goto L30
L30:
	;
	F_lf_dynarray_destroy(m, v129)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L24
	} else {
		goto L39
	}
L31:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 28, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132+v136)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 56, 4)))
	if v139 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L30
L33:
	;
	m.T0[v139].(func(*base.Module, int32))(m, v132)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L24
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	F_my_free(m, v132)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L24
	} else {
		goto L37
	}
L36:
	;
	goto L35
L37:
	;
	if v138 != 0 {
		v132 = v138
		goto L31
	} else {
		goto L38
	}
L38:
	;
	goto L32
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 40, 4))) = int32(0)
	F_lf_dynarray_destroy(m, l0)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L24
	} else {
		goto L40
	}
L40:
	;
	return
}
func F_lf_hash_insert(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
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
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v231 int32
	_ = v231
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v255 int32
	_ = v255
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 float64
	_ = v279
	var v290 int32
	_ = v290
	var v298 int32
	_ = v298
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(-1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
	goto L1
L1:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(0), 4))), uint32(v26))
	v30 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v16, int32(40), 4)))))
	if v30 != v26 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v83 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(0), 4))), uint32(v83))
	if v81 == v83 {
		v298 = v14
		goto L19
	} else {
		goto L20
	}
L3:
	;
	v38 = int32(200)
	goto L6
L4:
	;
	v54 = v26
	goto L5
L5:
	;
	if v54 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	__spinGuard++
	if __spinGuard&16383 == 0 {
		base.SpinRelax()
	}
	v43 = v38 - int32(1)
	if v43 != 0 {
		v38 = v43
		goto L6
	} else {
		goto L8
	}
L7:
	;
	v54 = v44
	goto L5
L8:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(0), 4))), uint32(v44))
	v49 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v16, int32(40), 4)))))
	if v44 != v49 {
		v38 = int32(200)
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	goto L2
L11:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895592, 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
	v66 = F_my_malloc(m, v64, int32(16))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v75)), 0, 4)))
	v79 = base.AtomicRmwCmpxchg32(m, v16, int32(40), v54, v77)
	if v79 != v54 {
		goto L1
	} else {
		goto L18
	}
L14:
	;
	return int32(0)
L15:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	if v70 == int32(0) {
		v81 = v66
		goto L10
	} else {
		goto L16
	}
L16:
	;
	m.T0[v70].(func(*base.Module, int32))(m, v66)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v81 = v66
	goto L10
L18:
	;
	v81 = v54
	goto L10
L19:
	;
	m.G0 = v12 + int32(16)
	return v298
L20:
	;
	v89 = v81 + int32(16)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	m.T0[v90].(func(*base.Module, int32, int32, int32))(m, l0, v89, l2)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L14
	} else {
		goto L21
	}
L21:
	;
	v94 = v81 + int32(8)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v95 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4))) = v104
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int32, int32) int32)(m, v107, v104, v105)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L14
	} else {
		goto L27
	}
L23:
	;
	v97 = m.T0[v95].(func(*base.Module, int32, int32, int32) int32)(m, v89, v94, int32(0))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L14
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = v100
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v104 = v89 + v102
	v105 = v100
	goto L22
L26:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v104 = v97
	v105 = v99
	goto L22
L27:
	;
	v112 = v109 & int32(2147483647)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v114 = base.I32_rem_s(v112, v113)
	v115 = F_lf_dynarray_lvalue(m, l0, v114)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L14
	} else {
		goto L28
	}
L28:
	;
	if v115 == int32(0) {
		v298 = v14
		goto L19
	} else {
		goto L29
	}
L29:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	if v119 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v122 = F__ZL17initialize_bucketP10st_lf_hashPP8LF_SLISTjP7LF_PINS(m, l0, v115, v114, l1)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L14
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v124 = int32(24)
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v112)>>(uint(v124)%32)))), 16003232, 1))))
	v127 = int32(255)
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109&v127)), 16003232, 1))))
	v132 = int32(8)
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v109)>>(uint(v132)%32))&v127)), 16003232, 1))))
	v137 = int32(16)
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v109)>>(uint(v137)%32))&v127)), 16003232, 1))))
	v150 = v126 | (v129<<(uint(v124)%32) | v136<<(uint(v137)%32) | v144<<(uint(v132)%32)) | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4))) = v150
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
	v159 = F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E(m, v115, v153, v150, v154, v155, v12+int32(4), l1, int32(0))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L14
	} else {
		goto L35
	}
L33:
	;
	if v122 != 0 {
		v298 = v14
		goto L19
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	if v152&int32(1) == int32(0) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v274 = int32(0)
	v277 = base.AtomicRmwAdd32(m, l0, int32(116), int32(1))
	v279 = float64(1)
	if base.F64_gt(base.F64_div(base.F64_add(base.F64_convert_i32_s(v277), v279), base.F64_convert_i32_s(v273)), v279) == v274 {
		v298 = v274
		goto L19
	} else {
		goto L56
	}
L37:
	;
	v255 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(0), 4))), uint32(v255))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(4), 4))), uint32(v255))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(8), 4))), uint32(v255))
	goto L36
L38:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v165
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v169 = base.AtomicRmwCmpxchg32(m, v167, int32(0), v165, v81)
	if v165 == v169 {
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	if v159 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L41:
	;
	v178 = v169
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v178
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
	v187 = F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E(m, v115, v153, v181, v182, v183, v12+int32(4), l1, int32(0))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L14
	} else {
		goto L44
	}
L43:
	;
	goto L37
L44:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v189
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v193 = base.AtomicRmwCmpxchg32(m, v191, int32(0), v189, v81)
	if v189 != v193 {
		v178 = v193
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	goto L49
L47:
	;
	goto L48
L48:
	;
	v231 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(0), 4))), uint32(v231))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(4), 4))), uint32(v231))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(8), 4))), uint32(v231))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	if v240 == v231 {
		goto L36
	} else {
		goto L54
	}
L49:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v206
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v210 = base.AtomicRmwCmpxchg32(m, v208, int32(0), v206, v81)
	if v206 == v210 {
		goto L37
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
	v218 = F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E(m, v115, v153, v212, v213, v214, v12+int32(4), l1, int32(0))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L14
	} else {
		goto L52
	}
L52:
	;
	if v218 == int32(0) {
		goto L49
	} else {
		goto L53
	}
L53:
	;
	goto L50
L54:
	;
	F_lf_pinbox_free(m, l1, v81)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L14
	} else {
		goto L55
	}
L55:
	;
	v298 = int32(1)
	goto L19
L56:
	;
	v290 = base.AtomicRmwCmpxchg32(m, l0, int32(112), v273, v273<<(uint(int32(1))%32))
	v298 = v274
	goto L19
}
