package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___lshrti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	mBase := m.M
	_ = mBase
	var v19 int64
	_ = v19
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	if l3&int32(64) != 0 {
		v23 = int64(base.Ui64(l2) >> (uint(base.I64_extend_i32_u(l3+int32(-64))) % 64))
		v24 = int64(0)
	} else {
		if l3 == int32(0) {
			v23 = l1
			v24 = l2
		} else {
			v19 = base.I64_extend_i32_u(l3)
			v23 = l2<<(uint(base.I64_extend_i32_u(int32(64)-l3))%64) | int64(base.Ui64(l1)>>(uint(v19)%64))
			v24 = int64(base.Ui64(l2) >> (uint(v19) % 64))
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v23
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v24
	return
}
func F_longest_match(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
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
	var v31 int32
	_ = v31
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
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v91 int32
	_ = v91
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
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v234 int32
	_ = v234
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if base.Ui32(v23) < base.Ui32(v24) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v26 = v20
	goto L3
L2:
	;
	v26 = int32(base.Ui32(v20) >> (uint(int32(2)) % 32))
	goto L3
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v31 = v27 - v28 + int32(262)
	if base.Ui32(v31) <= base.Ui32(v27) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v34 = v31
	goto L6
L5:
	;
	v34 = int32(0)
	goto L6
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if base.Ui32(v35) < base.Ui32(v36) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v38 = v35
	goto L9
L8:
	;
	v38 = v36
	goto L9
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v40 = v39 + v27
	v43 = v23 + v40
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43-int32(1))), 0, 1))))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v51 = l1
	v55 = v23
	v60 = v26
	v61 = v44
	v62 = v47
	goto L10
L10:
	;
	v69 = v51 + v39
	v70 = v69 + v55
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	if v71 != v61 {
		v192 = v55
		v198 = v61
		v199 = v62
		goto L13
	} else {
		goto L14
	}
L11:
	;
	if base.Ui32(v219) < base.Ui32(v36) {
		goto L38
	} else {
		goto L39
	}
L12:
	;
	goto L11
L13:
	;
	v210 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v51&v48<<(uint(int32(1))%32))), 0, 2))))
	if base.Ui32(v210) <= base.Ui32(v34) {
		v219 = v192
		goto L12
	} else {
		goto L36
	}
L14:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70-int32(1))), 0, 1))))
	if v75 != v62 {
		v192 = v55
		v198 = v61
		v199 = v62
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if v77 != v78 {
		v192 = v55
		v198 = v61
		v199 = v62
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 1, 1))))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 1))))
	if v80 != v81 {
		v192 = v55
		v198 = v61
		v199 = v62
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v91 = int32(0)
	goto L19
L18:
	;
	v175 = v173 - (v40 + int32(258))
	v177 = v175 + int32(258)
	if v177 <= v55 {
		v192 = v55
		v198 = v61
		v199 = v62
		goto L13
	} else {
		goto L32
	}
L19:
	;
	v103 = v40 + v91
	v104 = int32(3)
	v105 = v103 + v104
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	v107 = v91 + v69
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v104)), 0, 1))))
	if v106 != v110 {
		v173 = v105
		goto L18
	} else {
		goto L21
	}
L20:
	;
	v173 = v155 + v40 + int32(2)
	goto L18
L21:
	;
	v112 = int32(4)
	v113 = v103 + v112
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v112)), 0, 1))))
	if v114 != v117 {
		v173 = v113
		goto L18
	} else {
		goto L22
	}
L22:
	;
	v119 = int32(5)
	v120 = v103 + v119
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v119)), 0, 1))))
	if v121 != v124 {
		v173 = v120
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v126 = int32(6)
	v127 = v103 + v126
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v126)), 0, 1))))
	if v128 != v131 {
		v173 = v127
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v133 = int32(7)
	v134 = v103 + v133
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v133)), 0, 1))))
	if v135 != v138 {
		v173 = v134
		goto L18
	} else {
		goto L25
	}
L25:
	;
	v140 = int32(8)
	v141 = v103 + v140
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v140)), 0, 1))))
	if v142 != v145 {
		v173 = v141
		goto L18
	} else {
		goto L26
	}
L26:
	;
	v147 = int32(9)
	v148 = v103 + v147
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v147)), 0, 1))))
	if v149 != v152 {
		v173 = v148
		goto L18
	} else {
		goto L27
	}
L27:
	;
	v155 = v91 + int32(8)
	v156 = int32(10)
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v156)), 0, 1))))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v156)), 0, 1))))
	if v158 == v161 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	if base.Ui32(v91+int32(2)) < base.Ui32(int32(250)) {
		v91 = v155
		goto L19
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	goto L20
L31:
	;
	goto L30
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v51
	if v38 <= v177 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v219 = v177
	goto L12
L34:
	;
	goto L35
L35:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+v40)), 0, 1))))
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v40+int32(257))), 0, 1))))
	v192 = v177
	v198 = v182
	v199 = v186
	goto L13
L36:
	;
	v213 = v60 - int32(1)
	if v213 != 0 {
		v51 = v210
		v55 = v192
		v60 = v213
		v61 = v198
		v62 = v199
		goto L10
	} else {
		goto L37
	}
L37:
	;
	v219 = v192
	goto L12
L38:
	;
	v234 = v219
	goto L40
L39:
	;
	v234 = v36
	goto L40
L40:
	;
	return v234
}
