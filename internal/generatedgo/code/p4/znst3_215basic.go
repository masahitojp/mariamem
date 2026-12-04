package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__215basic_streambufIcNS_11char_traitsIcEEE6xsputnEPKcl(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	v4 = int32(0)
	if l2 <= v4 {
		v53 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v53
L2:
	;
	v11 = l1
	v14 = v4
	goto L3
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(v18) <= base.Ui32(v17) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v53 = v45
	goto L1
L5:
	;
	if v45 < l2 {
		v11 = v47
		v14 = v45
		goto L3
	} else {
		goto L21
	}
L6:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, l0, v20)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v33 = l2 - v14
	v34 = v18 - v17
	if v33 < v34 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	return int32(0)
L10:
	;
	if v23 == int32(-1) {
		v53 = v14
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v29 = int32(1)
	v45 = v14 + v29
	v47 = v11 + v29
	goto L5
L12:
	;
	v36 = v33
	goto L14
L13:
	;
	v36 = v34
	goto L14
L14:
	;
	if v36 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if v36 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v39 = v17
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v39 + v36
	v45 = v36 + v14
	v47 = v11 + v36
	goto L5
L18:
	;
	base.MemoryCopy(m, v17, v11, v36)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v39 = v38
	goto L17
L21:
	;
	goto L4
}
func F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE15__init_buf_ptrsB8ne200100Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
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
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v2
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v13 = l0 + int32(32)
	v14 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	v16 = base.B2i32(v14 < v2)
	if v14 < v2 {
		v17 = v11
	} else {
		v17 = v13
	}
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v14 < v2 {
		v19 = v18
	} else {
		v19 = v14
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v20&int32(8) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v17
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v17
		v25 = v19 + v17
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v25
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v25
	} else {
	}
	if v20&int32(16) == int32(0) {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v19 + v17
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v40 = v36&int32(2147483647) - int32(1)
		if int32(0) <= v14 {
			v43 = int32(10)
		} else {
			v43 = v40
		}
		if base.Ui32(v19) < base.Ui32(v43) {
			v47 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m, v13, v43-v19, int32(0))
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v17
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v17
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				v62 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
				if v62 < int32(0) {
					v65 = v61
				} else {
					v65 = v62
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v17 + v65
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v68&int32(3) == int32(0) {
				} else {
					if v19 < int32(0) {
						v77 = int32(2147483647)
						v80 = v19 - v77
						v82 = base.B2i32(v80 < int32(0))
						if v80 < int32(0) {
							v83 = v17 - int32(2)
						} else {
							v83 = v17 + v77
						}
						if v80 < int32(0) {
							v85 = int32(1)
						} else {
							v85 = v80
						}
						v88 = v85
						v89 = v83
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v88 + v89
					} else {
						if v19 == int32(0) {
						} else {
							v88 = v19
							v89 = v17
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v88 + v89
						}
					}
				}
				return
			}
		} else {
			if v14 < int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v40
				v54 = v11
			} else {
				v52 = int32(10)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))) = uint8(v52)
				v54 = v13
			}
			v56 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v54)), 0, 1))) = uint8(v56)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v17
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			v62 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
			if v62 < int32(0) {
				v65 = v61
			} else {
				v65 = v62
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v17 + v65
			v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v68&int32(3) == int32(0) {
			} else {
				if v19 < int32(0) {
					v77 = int32(2147483647)
					v80 = v19 - v77
					v82 = base.B2i32(v80 < int32(0))
					if v80 < int32(0) {
						v83 = v17 - int32(2)
					} else {
						v83 = v17 + v77
					}
					if v80 < int32(0) {
						v85 = int32(1)
					} else {
						v85 = v80
					}
					v88 = v85
					v89 = v83
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v88 + v89
				} else {
					if v19 == int32(0) {
					} else {
						v88 = v19
						v89 = v17
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v88 + v89
					}
				}
			}
			return
		}
	}
}
func F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE4swapERS5_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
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
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int64
	_ = v112
	var v113 int64
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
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
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	v24 = m.G0
	v25 = int32(32)
	v26 = v24 - v25
	m.G0 = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v30 = l1 + v25
	v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 43, 1))))
	if v31 < int32(0) {
		v34 = v28
	} else {
		v34 = v30
	}
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v35 == int32(0) {
		v38 = int32(-1)
		v46 = v38
		v47 = v38
		v48 = v38
	} else {
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v46 = v43 - v34
		v47 = v41 - v34
		v48 = v35 - v34
	}
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v49 == int32(0) {
		v52 = int32(-1)
		v60 = v52
		v61 = v52
		v62 = v52
	} else {
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		v60 = v57 - v34
		v61 = v55 - v34
		v62 = v49 - v34
	}
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v65 = l0 + int32(32)
	v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	if v66 < int32(0) {
		v69 = v63
	} else {
		v69 = v65
	}
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v71 = int32(-1)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v74 != 0 {
		v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v80 = v74 - v69
		v81 = v77 - v69
		v82 = v75 - v69
	} else {
		v80 = v71
		v81 = v71
		v82 = v71
	}
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v84 == int32(0) {
		v87 = int32(-1)
		v95 = v87
		v96 = v87
		v97 = v87
	} else {
		v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v95 = v92 - v69
		v96 = v90 - v69
		v97 = v84 - v69
	}
	if v70 != 0 {
		v99 = v70 - v34
	} else {
		v99 = int32(-1)
	}
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v100
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v266 = int32(40)
	v106 = l0 + v266
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v109 = l1 + v266
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v110
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8)))
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8))) = v113
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v107
	v117 = int32(0)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v120 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	if v120 < v117 {
		v123 = v119
	} else {
		v123 = v65
	}
	v126 = base.B2i32(v48 == int32(-1))
	if v48 == int32(-1) {
		v127 = v117
	} else {
		v127 = v123 + v47
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v127
	if v48 == int32(-1) {
		v131 = int32(0)
	} else {
		v131 = v123 + v46
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v131
	if v48 == int32(-1) {
		v135 = int32(0)
	} else {
		v135 = v123 + v48
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v135
	if v104 != 0 {
		v139 = v104 - v69
	} else {
		v139 = int32(-1)
	}
	if v62 != int32(-1) {
		v142 = v123 + v62
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v142 + v60
		v149 = v142
		v150 = v123 + v61
	} else {
		v146 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v146
		v149 = v117
		v150 = v146
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v149
	v153 = int32(0)
	if v99 != int32(-1) {
		v158 = v123 + v99
	} else {
		v158 = v153
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v158
	v160 = int32(0)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v162 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 43, 1))))
	if v162 < v160 {
		v165 = v161
	} else {
		v165 = v30
	}
	v168 = base.B2i32(v80 == int32(-1))
	if v80 == int32(-1) {
		v169 = v160
	} else {
		v169 = v165 + v82
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v169
	if v80 == int32(-1) {
		v173 = int32(0)
	} else {
		v173 = v165 + v81
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v173
	if v80 == int32(-1) {
		v177 = int32(0)
	} else {
		v177 = v165 + v80
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v177
	if v97 != int32(-1) {
		v181 = v165 + v97
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v181 + v95
		v188 = v181
		v189 = v165 + v96
	} else {
		v185 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v185
		v188 = v153
		v189 = v185
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v188
	if v139 != int32(-1) {
		v196 = v165 + v139
	} else {
		v196 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v196
	v199 = v26 + int32(12)
	v201 = l1 + int32(4)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))) = v202
	if v202 != int32(27464528) {
		v208 = base.AtomicRmwAdd32(m, v202, int32(4), int32(1))
	} else {
	}
	v209 = int32(4)
	v210 = v26 + v209
	v212 = l0 + v209
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4))) = v213
	if v213 != int32(27464528) {
		v219 = base.AtomicRmwAdd32(m, v213, int32(4), int32(1))
	} else {
	}
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
	m.T0[v221].(func(*base.Module, int32, int32))(m, l1, v210)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		m.ExcPending = 0
		m.G0 = v26
		F__ZSt9terminatev(m)
		mBase = m.M
		v249 = m.ExcPending
		if v249 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v225 = v26 + int32(8)
		v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = v226
		if v226 != int32(27464528) {
			v232 = base.AtomicRmwAdd32(m, v226, int32(4), int32(1))
		} else {
		}
		v233 = F__ZNSt3__26localeaSERKS0_(m, v201, v210)
		mBase = m.M
		v234 = m.ExcPending
		if v234 != 0 {
			m.ExcPending = 0
			m.G0 = v26
			F__ZSt9terminatev(m)
			mBase = m.M
			v249 = m.ExcPending
			if v249 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v235 = F__ZNSt3__26localeD1Ev(m, v225)
			mBase = m.M
			v236 = m.ExcPending
			if v236 != 0 {
				m.ExcPending = 0
				m.G0 = v26
				F__ZSt9terminatev(m)
				mBase = m.M
				v249 = m.ExcPending
				if v249 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v237 = F__ZNSt3__26localeD1Ev(m, v210)
				mBase = m.M
				v238 = m.ExcPending
				if v238 != 0 {
					m.ExcPending = 0
					m.G0 = v26
					F__ZSt9terminatev(m)
					mBase = m.M
					v249 = m.ExcPending
					if v249 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 8, 4)))
					m.T0[v240].(func(*base.Module, int32, int32))(m, l0, v199)
					mBase = m.M
					v242 = m.ExcPending
					if v242 != 0 {
						m.ExcPending = 0
						m.G0 = v26
						F__ZSt9terminatev(m)
						mBase = m.M
						v249 = m.ExcPending
						if v249 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v250
						if v250 != int32(27464528) {
							v256 = base.AtomicRmwAdd32(m, v250, int32(4), int32(1))
						} else {
						}
						v257 = F__ZNSt3__26localeaSERKS0_(m, v212, v199)
						mBase = m.M
						v258 = m.ExcPending
						if v258 != 0 {
							return
						} else {
							v259 = F__ZNSt3__26localeD1Ev(m, v26)
							mBase = m.M
							v260 = m.ExcPending
							if v260 != 0 {
								return
							} else {
								v261 = F__ZNSt3__26localeD1Ev(m, v199)
								mBase = m.M
								v262 = m.ExcPending
								if v262 != 0 {
									return
								} else {
									m.G0 = v26 + int32(32)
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
