package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12dict_index_t16vers_history_rowEPKhPKt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 52, 4)))
	v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 2))))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(78))), 0, 1))))
	v18 = int32(1023)
	v20 = int32(20)
	v22 = v8 + int32(base.Ui32(v9|v12<<(uint(int32(16))%32))>>(uint(int32(10))%32))&v18*v20
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v27 = int32(base.Ui32(v23)>>(uint(v20)%32)) & v18
	if v27 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v76<<(uint(int32(1))%32)+int32(6))), 0, 2))))
	v88 = v86 & int32(49152)
	if v88 == int32(32768) {
		v97 = int32(-1)
		goto L14
	} else {
		goto L15
	}
L2:
	;
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v64<<(uint(int32(1))%32))), 4, 2))))
	v76 = v64
	v79 = v70 & int32(16383)
	goto L1
L3:
	;
	v64 = int32(-1)
	goto L2
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v32 = v30
	v35 = int32(0)
	goto L5
L5:
	;
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(8))), 0, 2))))
	if v40&int32(4095) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	if v35 != 0 {
		v64 = v35
		goto L2
	} else {
		goto L13
	}
L7:
	;
	goto L6
L8:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v45 == v22 {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v50 = v35 + int32(1)
	if v50 != v27 {
		v32 = v32 + int32(12)
		v35 = v50
		goto L5
	} else {
		goto L12
	}
L11:
	;
	goto L10
L12:
	;
	goto L3
L13:
	;
	v52 = int32(0)
	v76 = v52
	v79 = v52
	goto L1
L14:
	;
	v98 = v79 + l1
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))))
	if v99 == int32(6) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	if v88 == int32(49152) {
		v97 = int32(-2)
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v97 = v86&int32(16383) - v79
	goto L14
L17:
	;
	v103 = int32(0)
	if v97 == v103 {
		v127 = v103
		goto L21
	} else {
		goto L22
	}
L18:
	;
	goto L19
L19:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1, 1))))
	if v134 == int32(255) {
		goto L29
	} else {
		goto L30
	}
L20:
	;
	return base.B2i32(v127 != int32(0))
L21:
	;
	goto L20
L22:
	;
	v108 = v98
	v109 = int32(16877323)
	v110 = v97
	goto L23
L23:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	if v114 == v115 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v127 = v114 - v115
	goto L21
L25:
	;
	v117 = int32(1)
	v122 = v110 - v117
	if v122 != 0 {
		v108 = v108 + v117
		v109 = v109 + v117
		v110 = v122
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	v127 = v103
	goto L21
L29:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16877331, 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(3))), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16877334, 0, 4)))
	v150 = base.B2i32(v137^v139|(v143^v145) != int32(0))
	goto L31
L30:
	;
	v150 = int32(1)
	goto L31
L31:
	;
	return v150
}
func F__ZN12dict_index_t19clear_instant_alterEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v150 int64
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int64
	_ = v156
	var v158 int64
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4)))
	if v16 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v21 = int32(base.Ui32(v19) >> (uint(int32(20)) % 32))
	if (v21^v19)&int32(1023) == int32(0) {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 2))))
	v84 = v82 & int32(1023)
	if v84 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v27 = int32(1023)
	v28 = v21 & v27
	v30 = v19 & v27
	if base.Ui32(v28) < base.Ui32(v30) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v35 = v28 * int32(12)
	v36 = v28
	goto L9
L7:
	;
	v60 = v19
	v63 = v30
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v60&int32(-1072693249) | v63<<(uint(int32(20))%32)
	v80 = int32(base.Ui32(int32(base.Ui32(v60)>>(uint(int32(10))%32))&int32(1023)+int32(7)) >> (uint(int32(3)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))) = uint8(v80)
	goto L1
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v35)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 8))) = int64(-8589934592)
	v52 = v36 + int32(1)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v55 = v53 & int32(1023)
	if base.Ui32(v52) < base.Ui32(v55) {
		v35 = v35 + int32(12)
		v36 = v52
		goto L9
	} else {
		goto L11
	}
L10:
	;
	v60 = v53
	v63 = v55
	goto L8
L11:
	;
	goto L10
L12:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v99 = int32(1023)
	v101 = int32(12)
	v102 = v98 & v99 * v101
	v103 = v96 + v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v112 = int32(base.Ui32(v104)>>(uint(int32(10))%32))&v99*v101 + int32(24)
	v113 = v96 + v112
	if base.Ui32(v112) < base.Ui32(v102) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v96 = v87
	v97 = int32(0)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v90 = int32(12)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v84*v90-v90)), 0, 4)))
	v96 = v89
	v97 = v95
	goto L12
L16:
	;
	v116 = v113
	v117 = v103
	goto L19
L17:
	;
	v170 = v96
	v171 = v103
	v172 = v98
	v176 = v104
	goto L18
L18:
	;
	v181 = int32(1023)
	v186 = int32(base.Ui32(int32(base.Ui32(v172)>>(uint(int32(10))%32))&v181+int32(7)) >> (uint(int32(3)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))) = uint8(v186)
	v189 = int32(12)
	v190 = base.I32_div_s(v171-v170, v189)
	v192 = v190 & v181
	v197 = v192 << (uint(int32(20)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v192 | v172&int32(-1072694272) | v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v197 | v176&int32(-1072693249)
	v204 = int32(0)
	v210 = base.I32_div_s(v171-v113, v189)
	if v171 != v113 {
		goto L29
	} else {
		goto L30
	}
L19:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4)))
	v127 = int32(1023)
	if v126&v127 != v127 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v170 = v168
	v171 = v163
	v172 = v166
	v176 = v167
	goto L18
L21:
	;
	if base.Ui32(v162) < base.Ui32(v163) {
		v116 = v162
		v117 = v163
		goto L19
	} else {
		goto L28
	}
L22:
	;
	v162 = v116 + int32(12)
	v163 = v117
	goto L21
L23:
	;
	goto L24
L24:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 1, 1))))
	if v133&int32(1) == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v139 = int32(1047552)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = (v138+v139)&v139 | v138&int32(-1047553)
	goto L27
L26:
	;
	goto L27
L27:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v148
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = v150
	v153 = v117 - int32(12)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 7, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 7, 4))) = v154
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 8))) = v156
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 8))) = v158
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 23, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 7, 4))) = v160
	v162 = v116
	v163 = v153
	goto L21
L28:
	;
	goto L20
L29:
	;
	v217 = int32(62) - base.I32_clz(v210)<<(uint(int32(1))%32)
	goto L31
L30:
	;
	v217 = v204
	goto L31
L31:
	;
	F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyERZN12dict_index_t19clear_instant_alterEvEUlRK12dict_field_tS5_E_PS3_Lb0EEEvT1_S9_T0_NS_15iterator_traitsIS9_E15difference_typeEb(m, v113, v171, v13+int32(15), v217, int32(1))
	mBase = m.M
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v221 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 64, 4))) = v221
	if v97 == v221 {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v225 == v171 {
		v254 = v204
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 48, 2))))
	v267 = v264&int32(64512) | v254
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 48, 2))) = uint16(v267)
	goto L1
L34:
	;
	v228 = v204
	goto L36
L35:
	;
	if v171 == v237 {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	v237 = v228 + v225
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	if v238 == v97 {
		goto L35
	} else {
		goto L38
	}
L37:
	;
	v254 = int32(0)
	goto L33
L38:
	;
	v241 = v228 + int32(12)
	if v225+v241 != v171 {
		v228 = v241
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v254 = int32(0)
	goto L33
L41:
	;
	goto L42
L42:
	;
	v248 = base.I32_div_s(v228, int32(12))
	v254 = (v248 + int32(1)) & int32(1023)
	goto L33
}
func F__ZN12dict_table_t16stats_mutex_lockEv(m *base.Module, l0 int32) {
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	v6 = l0 + int32(280)
	v8 = int32(0)
	v12 = base.AtomicRmwCmpxchg32(m, v6, v8, v8, int32(2147483647))
	if v12 != 0 {
		F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v6)
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN12dict_table_t19deserialise_columnsEPKhm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v559 int32
	_ = v559
	var v561 int64
	_ = v561
	var v565 int32
	_ = v565
	var v576 int32
	_ = v576
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v595 int32
	_ = v595
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v665 int32
	_ = v665
	var v684 int32
	_ = v684
	var v689 int32
	_ = v689
	v3 = int32(0)
	v19 = int32(1)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = int32(8)
	v30 = int32(base.Ui32((v20^base.I32_rotr(v20, int32(16)))&int32(-16711936))>>(uint(v26)%32)) ^ base.I32_rotr(v20, v26)
	if base.Ui32(int32(1019)) < base.Ui32(v30) {
		v689 = v19
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v689
L2:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
	v35 = int32(1023)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 28, 4)))
	if base.Ui32(v30) < base.Ui32(v34&v35-int32(base.Ui32(v37)>>(uint(int32(10))%32))&v35-int32(2)) {
		v689 = v19
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(24))), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(36))), 0, 4)))
	v55 = v30 << (uint(int32(1)) % 32)
	v59 = (v55 + int32(6)) & int32(4088)
	v60 = v53 + v59
	if base.Ui32(v50) < base.Ui32(v60) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v20 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v63 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v46, v55)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v73 = v53
	v74 = v60
	v75 = v47
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(36))), 0, 4))) = v74
	v83 = v73 + v75
	goto L4
L8:
	;
	return int32(0)
L9:
	;
	if v63 == int32(0) {
		v83 = int32(0)
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(36))), 0, 4)))
	v73 = v71
	v74 = v71 + v59
	v75 = v63
	goto L7
L11:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 8, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+int32(24))), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+int32(36))), 0, 4)))
	v169 = v148 * int32(20)
	v173 = (v169 + int32(4)) & int32(-8)
	v174 = v167 + v173
	if base.Ui32(v164) < base.Ui32(v174) {
		goto L26
	} else {
		goto L27
	}
L12:
	;
	v148 = int32(0)
	goto L11
L13:
	;
	goto L14
L14:
	;
	v91 = l1 + int32(4)
	v92 = v83
	v96 = int32(0)
	v97 = v30
	goto L15
L15:
	;
	v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 2))))
	v109 = int32(8)
	v113 = v108<<(uint(v109)%32) | int32(base.Ui32(v108)>>(uint(v109)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))) = uint16(v113)
	v115 = base.I32_extend16_s(v113)
	if v115 < int32(0) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v148 = v135
	goto L11
L17:
	;
	v136 = int32(2)
	v141 = v97 - int32(1)
	if v141 != 0 {
		v91 = v91 + v136
		v92 = v92 + v136
		v96 = v135
		v97 = v141
		goto L15
	} else {
		goto L24
	}
L18:
	;
	return int32(1)
L19:
	;
	v121 = base.B2i32(base.Ui32(v115&int32(1022)) < base.Ui32(int32(770)))
	if v121 == int32(0) {
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if base.Ui32(v115) < base.Ui32(int32(base.Ui32(v125)>>(uint(int32(10))%32))&int32(1023)) {
		v135 = v96
		goto L17
	} else {
		goto L23
	}
L22:
	;
	v135 = v121 + v96
	goto L17
L23:
	;
	goto L18
L24:
	;
	goto L16
L25:
	;
	if v169 != 0 {
		goto L31
	} else {
		goto L32
	}
L26:
	;
	v177 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v160, v169)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L8
	} else {
		goto L29
	}
L27:
	;
	v185 = v161
	v186 = v167
	v187 = v174
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(36))), 0, 4))) = v187
	v195 = v185 + v186
	goto L25
L29:
	;
	if v177 == int32(0) {
		v195 = int32(0)
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(36))), 0, 4)))
	v185 = v177
	v186 = v183
	v187 = v183 + v173
	goto L28
L31:
	;
	base.MemoryFill(m, v195, int32(0), v169)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+int32(24))), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+int32(36))), 0, 4)))
	v207 = v205 + int32(16)
	if base.Ui32(v202) < base.Ui32(v207) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v210 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v198, int32(12))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L8
	} else {
		goto L37
	}
L35:
	;
	v217 = v199
	v218 = v205
	v219 = v207
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+int32(36))), 0, 4))) = v219
	v223 = v217 + v218
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = v148
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 4))) = v195
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 4))) = v83
	if v20 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+int32(36))), 0, 4)))
	v217 = v210
	v218 = v214
	v219 = v214 + int32(16)
	goto L36
L38:
	;
	v233 = v195
	v236 = v83
	v237 = v30
	goto L41
L39:
	;
	goto L40
L40:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 32, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 16, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 64, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	v324 = int32(1023)
	v325 = (v319 + v322) & v324
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 32, 4))) = v325 | v319&int32(-1024)
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 64, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 28, 4))) = (v331<<(uint(int32(20))%32)+v334)&int32(1072693248) | v334&int32(-1072693249)
	v345 = int32(base.Ui32(v334)>>(uint(int32(10))%32)) & v324
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 8, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+int32(24))), 0, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+int32(36))), 0, 4)))
	v355 = v325 * int32(12)
	v359 = (v355 + int32(4)) & int32(32760)
	v360 = v353 + v359
	if base.Ui32(v350) < base.Ui32(v360) {
		goto L58
	} else {
		goto L59
	}
L41:
	;
	v250 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 2))))
	if v250 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L40
L43:
	;
	if v250&int32(16384) != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v293 = v233
	goto L45
L45:
	;
	v299 = v237 - int32(1)
	if v299 != 0 {
		v233 = v293
		v236 = v236 + int32(2)
		v237 = v299
		goto L41
	} else {
		goto L56
	}
L46:
	;
	v257 = int32(1280)
	goto L48
L47:
	;
	v257 = int32(1024)
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v257
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 7, 1))))
	v261 = v259 << (uint(int32(24)) % 32)
	v263 = v250 & int32(1023)
	if base.Ui32(int32(2)) <= base.Ui32(v263) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 4, 4))) = v281 & int32(-1056964609)
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 8, 4))) = v285&int32(-8388608) | int32(1023)
	v293 = v233 + int32(20)
	goto L45
L50:
	;
	v268 = int32(16776960)
	v281 = (v263<<(uint(int32(8))%32)+v268)&v268 | v261 | int32(3)
	goto L49
L51:
	;
	goto L52
L52:
	;
	if v263 == int32(1) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v279 = int32(16776964)
	goto L55
L54:
	;
	v279 = int32(65284)
	goto L55
L55:
	;
	v281 = v261 | v279
	goto L49
L56:
	;
	goto L42
L57:
	;
	v689 = v684
	goto L1
L58:
	;
	v362 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v346, v355)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L8
	} else {
		goto L61
	}
L59:
	;
	v368 = v347
	v369 = v353
	v370 = v360
	goto L60
L60:
	;
	v372 = v345 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368+int32(36))), 0, 4))) = v370
	v376 = v368 + v369
	if v355 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+int32(36))), 0, 4)))
	v368 = v362
	v369 = v366
	v370 = v366 + v359
	goto L60
L62:
	;
	base.MemoryFill(m, v376, int32(0), v355)
	goto L64
L63:
	;
	goto L64
L64:
	;
	v380 = v372 * int32(12)
	if v380 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 40, 4)))
	base.MemoryCopy(m, v376, v381, v380)
	goto L67
L66:
	;
	goto L67
L67:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 32, 4))) = v383 & int32(-1047553)
	if base.Ui32(v372) < base.Ui32(v383&int32(1023)) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574696), int32(222))
	mBase = m.M
	v665 = m.ExcPending
	if v665 != 0 {
		goto L8
	} else {
		goto L103
	}
L69:
	;
	v684 = v641
	goto L57
L70:
	;
	v391 = v319 & int32(1023)
	v392 = int32(12)
	v393 = v391 * v392
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 16, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 36, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 64, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 8, 4)))
	v407 = v372
	v415 = v404
	v416 = v3
	v417 = v3
	goto L73
L71:
	;
	v637 = int32(0)
	goto L72
L72:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 36, 1))) = uint8(v637)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 40, 4))) = v376
	v641 = int32(0)
	goto L69
L73:
	;
	v425 = v376 + v407*int32(12)
	v426 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 2))))
	if v426 < int32(0) {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	v637 = int32(base.Ui32(v604+int32(7))>>(uint(int32(3))%32)) & int32(255)
	goto L72
L75:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 12, 8))) = int64(-8589934592)
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 32, 4)))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4)))
	v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 1, 1))))
	if v586&int32(1) != 0 {
		goto L99
	} else {
		goto L100
	}
L76:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 16, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 64, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 4, 4)))
	v434 = v431 + v417*int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4))) = v434
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434+int32(4))), 0, 4)))
	v440 = v438 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v440) {
		goto L68
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 40, 4)))
	v494 = v491 + v372*int32(12)
	if v372 == v391 {
		v527 = v494
		goto L89
	} else {
		goto L90
	}
L79:
	;
	v444 = int32(base.Ui32(v438) >> (uint(int32(8)) % 32))
	v446 = int32(1) << (uint(v440) % 32)
	if v446&int32(1868) != 0 {
		v470 = v444
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v477 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 8, 2))))
	v479 = v425 + int32(10)
	v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 1))))
	v481 = int32(16)
	v486 = v470&int32(1023)<<(uint(int32(12))%32) | (v477|v480<<(uint(v481)%32))&int32(12587007)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 8, 2))) = uint16(v486)
	v489 = int32(base.Ui32(v486) >> (uint(v481) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 1))) = uint8(v489)
	v565 = v434
	v576 = v417 + int32(1)
	goto L75
L81:
	;
	if v446&int32(22578) == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	if v440 != int32(13) {
		goto L68
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v470 = int32(0)
	goto L80
L85:
	;
	if (int32(base.Ui32(v438)>>(uint(int32(24))%32))^int32(base.Ui32(v438)>>(uint(int32(27))%32)))&int32(7) == int32(0) {
		v470 = v444
		goto L80
	} else {
		goto L86
	}
L86:
	;
	if v400&int32(1) == int32(0) {
		v470 = v444
		goto L80
	} else {
		goto L87
	}
L87:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4)))
	if v466&int32(1024) != 0 {
		v470 = v444
		goto L80
	} else {
		goto L88
	}
L88:
	;
	goto L84
L89:
	;
	v544 = int32(1)
	if base.Ui32(v491+v393) <= base.Ui32(v527) {
		v641 = v544
		goto L69
	} else {
		goto L95
	}
L90:
	;
	v498 = v393 - v345*v392 - int32(24)
	v499 = v494
	goto L91
L91:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 8, 4)))
	if v517&int32(1023) == v426&int32(1023) {
		v527 = v499
		goto L89
	} else {
		goto L93
	}
L92:
	;
	v684 = int32(1)
	goto L57
L93:
	;
	v521 = int32(12)
	v524 = v498 - v521
	if v524 != 0 {
		v498 = v524
		v499 = v499 + v521
		goto L91
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	v547 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 8, 2))))
	if v547&int32(4095) != 0 {
		v641 = v544
		goto L69
	} else {
		goto L96
	}
L96:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4)))
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 16, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 52, 4)))
	if v550 != v552+v426&int32(1023)*int32(20) {
		v641 = v544
		goto L69
	} else {
		goto L97
	}
L97:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 7, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 7, 4))) = v559
	v561 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 8))) = v561
	v565 = base.I32_wrap_i64(v561)
	v576 = v417
	goto L75
L98:
	;
	v608 = v407 + int32(1)
	if base.Ui32(v608) < base.Ui32(v603&int32(1023)) {
		v407 = v608
		v415 = v415 + int32(2)
		v416 = v604
		v417 = v576
		goto L73
	} else {
		goto L102
	}
L99:
	;
	v603 = v584
	v604 = v416
	goto L98
L100:
	;
	goto L101
L101:
	;
	v595 = (v584+int32(1024))&int32(1047552) | v584&int32(-1047553)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 32, 4))) = v595
	v603 = v595
	v604 = v416 + base.B2i32(base.Ui32(v407) < base.Ui32(int32(base.Ui32(v584)>>(uint(int32(20))%32))&int32(1023)))
	goto L98
L102:
	;
	goto L74
L103:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
