package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7ha_heap10delete_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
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
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 1))))
	if v10&int32(2) == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v141
L2:
	;
	if v141 != 0 {
		goto L1
	} else {
		goto L32
	}
L3:
	;
	v15 = m.G1
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(368))), 0, 4)))
	goto L6
L4:
	;
	goto L5
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 1))))
	if v23&int32(4) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(133)
	v141 = int32(-1)
	goto L2
L7:
	;
	v47 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 160, 4))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 4)))
	v51 = v49 - v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 4))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4)))
	v55 = int32(base.Ui32(v53) >> (uint(v47) % 32))
	if base.Ui32(v51) < base.Ui32(v55) {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 152, 4)))
	v31 = F_memcmp(m, v28, l1, v30)
	mBase = m.M
	if v31 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v39 == int32(0) {
		goto L7
	} else {
		goto L13
	}
L10:
	;
	v39 = int32(0)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v35 = F__my_thread_var(m)
	mBase = m.M
	v36 = int32(123)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v36
	v39 = v36
	goto L9
L13:
	;
	v42 = m.G1
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(368))), 0, 4)))
	goto L14
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v141 = v46
	goto L2
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4))) = v55
	goto L17
L16:
	;
	goto L17
L17:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 164, 4)))
	if v59 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = int32(8)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 180, 4))) = v58
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 156, 4)))
	v122 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v120)), 0, 1))) = uint8(v122)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 136, 4)))
	v125 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 136, 4))) = v124 + v125
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 144, 4))) = v128 + v125
	v141 = v122
	goto L2
L19:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
	v63 = int32(464)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	v72 = v62
	v74 = v66 * v63
	goto L20
L20:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(456))), 0, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v9, v72, l1, v58, base.B2i32(v74 == int32(0)))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 4)))
	v95 = v93 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 4))) = v95
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4)))
	if v97 == v95 {
		goto L28
	} else {
		goto L29
	}
L22:
	;
	return int32(0)
L23:
	;
	if v82 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v88 = int32(464)
	v91 = v72 + v88
	if base.Ui32(v91) < base.Ui32(v62+v59*v63) {
		v72 = v91
		v74 = v74 - v88
		goto L20
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	goto L21
L27:
	;
	goto L18
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4))) = v95 << (uint(int32(1)) % 32)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v102 = m.G1
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(368))), 0, 4)))
	goto L31
L31:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v141 = v106
	goto L2
L32:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 552, 4)))
	if v144 != 0 {
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1256, 4)))
	v147 = v145 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1256, 4))) = v147
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 128, 4)))
	if base.Ui32(v147*int32(10)) <= base.Ui32(v153) {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1256, 4))) = int32(0)
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 140, 4))) = v158 + int32(1)
	goto L1
}
func F__ZN7ha_heap12rename_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	v5 = F___pthread_mutex_lock(m, int32(18966540))
	mBase = m.M
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748296, 0, 4)))
	if v9 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v52
L2:
	;
	if v26 != 0 {
		goto L11
	} else {
		goto L12
	}
L3:
	;
	v26 = int32(0)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v14 = v9
	goto L7
L6:
	;
	v26 = v16
	goto L2
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 184, 4)))
	v18 = F_strcmp(m, l1, v17)
	mBase = m.M
	if v18 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L8:
	;
	v26 = int32(0)
	goto L2
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v21 != 0 {
		v14 = v21
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748300, 0, 4)))
	v30 = F_my_strdup(m, l2, int32(16))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v49 = F___pthread_mutex_unlock(m, int32(18966540))
	mBase = m.M
	v52 = int32(0)
	goto L1
L14:
	;
	return int32(0)
L15:
	;
	if v30 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v37 = F___pthread_mutex_unlock(m, int32(18966540))
	mBase = m.M
	v38 = m.G1
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
	goto L19
L17:
	;
	goto L18
L18:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 184, 4)))
	F_my_free(m, v43)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L14
	} else {
		goto L20
	}
L19:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v52 = v42
	goto L1
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 184, 4))) = v30
	goto L13
}
func F__ZN7ha_tina10delete_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v9 int64
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	v4 = F__ZN7ha_tina12chain_appendEv(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			v27 = int32(-1)
		} else {
			v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
			v9 = int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v8 - v9
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
			v13 = int32(536)
			v15 = F___pthread_mutex_lock(m, v12+v13)
			mBase = m.M
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
			v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 696, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 696, 8))) = v17 - v9
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
			v24 = F___pthread_mutex_unlock(m, v21+v13)
			mBase = m.M
			v27 = int32(0)
		}
		return v27
	}
}
func F__ZN7ha_tina4openEPKcij(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v141 int32
	_ = v141
	var v146 int64
	_ = v146
	var v150 int64
	_ = v150
	var v154 int64
	_ = v154
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v172 int64
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int64
	_ = v182
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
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
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v287 int32
	_ = v287
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	v7 = m.G0
	v9 = v7 - int32(752)
	m.G0 = v9
	v12 = F___pthread_mutex_lock(m, int32(27748200))
	mBase = m.M
	v14 = F_strlen(m, l1)
	mBase = m.M
	v15 = F_my_hash_search(m, int32(27748228), l1, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4))) = v15
		if v15 != 0 {
			v216 = v15
			v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 520, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 520, 4))) = v217 + int32(1)
			v222 = F___pthread_mutex_unlock(m, int32(27748200))
			mBase = m.M
			v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = v223
			if v223 == int32(0) {
				v305 = int32(128)
				m.G0 = v9 + int32(752)
				return v305
			} else {
				if l3&int32(32) != 0 {
					v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 704, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13664, 4))) = v242
					v248 = F_my_open(m, v223+int32(4), int32(67108864), int32(16))
					mBase = m.M
					v249 = m.ExcPending
					if v249 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v248
						v251 = int32(-1)
						v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
						if v248 == v251 {
							v255 = F__ZL10free_shareP13st_tina_share(m, v252)
							mBase = m.M
							v256 = m.ExcPending
							if v256 != 0 {
								return int32(0)
							} else {
								v257 = m.G1
								v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(368))), 0, 4)))
								v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
								if v261 == int32(0) {
									v305 = v251
								} else {
									v264 = m.G1
									v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(368))), 0, 4)))
									v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
									v305 = v268
								}
								m.G0 = v9 + int32(752)
								return v305
							}
						} else {
							v272 = l0 + int32(1240)
							v273 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4))) = v273
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = v252 + int32(564)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v273
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 40, 4))) = v273
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v273
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 24, 4))) = v273
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
							v287 = int32(0)
							F_init_alloc_root(m, v287, l0+int32(13672), int32(8192), v287, v287)
							mBase = m.M
							v295 = m.ExcPending
							if v295 != 0 {
								return int32(0)
							} else {
								v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 644, 4))) = int32(12916)
								v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 652, 4))) = int32(12917)
								v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 664, 4))) = int32(12918)
								v305 = v287
								m.G0 = v9 + int32(752)
								return v305
							}
						}
					}
				} else {
					v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 692, 1))))
					if v230&int32(1) == int32(0) {
						v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 704, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13664, 4))) = v242
						v248 = F_my_open(m, v223+int32(4), int32(67108864), int32(16))
						mBase = m.M
						v249 = m.ExcPending
						if v249 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v248
							v251 = int32(-1)
							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
							if v248 == v251 {
								v255 = F__ZL10free_shareP13st_tina_share(m, v252)
								mBase = m.M
								v256 = m.ExcPending
								if v256 != 0 {
									return int32(0)
								} else {
									v257 = m.G1
									v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(368))), 0, 4)))
									v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
									if v261 == int32(0) {
										v305 = v251
									} else {
										v264 = m.G1
										v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(368))), 0, 4)))
										v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
										v305 = v268
									}
									m.G0 = v9 + int32(752)
									return v305
								}
							} else {
								v272 = l0 + int32(1240)
								v273 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4))) = v273
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = v252 + int32(564)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4))) = l0
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v273
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 40, 4))) = v273
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v273
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 24, 4))) = v273
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
								v287 = int32(0)
								F_init_alloc_root(m, v287, l0+int32(13672), int32(8192), v287, v287)
								mBase = m.M
								v295 = m.ExcPending
								if v295 != 0 {
									return int32(0)
								} else {
									v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 644, 4))) = int32(12916)
									v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 652, 4))) = int32(12917)
									v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 664, 4))) = int32(12918)
									v305 = v287
									m.G0 = v9 + int32(752)
									return v305
								}
							}
						}
					} else {
						v235 = F__ZL10free_shareP13st_tina_share(m, v223)
						mBase = m.M
						v236 = m.ExcPending
						if v236 != 0 {
							return int32(0)
						} else {
							v237 = m.G1
							v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+int32(368))), 0, 4)))
							v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
							v305 = v241
							m.G0 = v9 + int32(752)
							return v305
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(16))), 0, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(712)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v14 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v9 + int32(28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v9 + int32(700)
			v36 = F_my_multi_malloc(m, int32(48), v9)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				if v36 == int32(0) {
					v41 = F___pthread_mutex_unlock(m, int32(27748200))
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = int32(0)
					v305 = int32(128)
					m.G0 = v9 + int32(752)
					return v305
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v43
					v45 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 524, 1))) = uint8(v45)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 520, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 516, 4))) = v14
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 696, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 692, 1))) = uint8(v45)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 704, 4))) = v45
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 680, 2))) = uint16(v45)
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
					v60 = F___stpcpy(m, v59, l1)
					mBase = m.M
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
					v67 = F_fn_format(m, v61+int32(4), l1, int32(8951523), int32(8722027), int32(6))
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return int32(0)
					} else {
						v74 = F_fn_format(m, v9+int32(176), l1, int32(8951523), int32(8757367), int32(6))
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
							v82 = F_my_stat(m, v76+int32(4), v9+int32(32), int32(16))
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								if v82 == int32(0) {
									v202 = F___pthread_mutex_unlock(m, int32(27748200))
									mBase = m.M
									v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
									F_my_free(m, v203)
									mBase = m.M
									v205 = m.ExcPending
									if v205 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = int32(0)
										v305 = int32(128)
										m.G0 = v9 + int32(752)
										return v305
									}
								} else {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
									v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 528, 8))) = v87
									v90 = F_my_hash_insert(m, int32(27748228), v86)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										return int32(0)
									} else {
										if v90 != 0 {
											v202 = F___pthread_mutex_unlock(m, int32(27748200))
											mBase = m.M
											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
											F_my_free(m, v203)
											mBase = m.M
											v205 = m.ExcPending
											if v205 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = int32(0)
												v305 = int32(128)
												m.G0 = v9 + int32(752)
												return v305
											}
										} else {
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
											v94 = v92 + int32(564)
											v95 = int32(0)
											base.MemoryFill(m, v94, v95, int32(116))
											v101 = F_pthread_mutex_init(m, v92+int32(576), v95)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 68, 4))) = v94 - int32(-64)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 60, 4))) = v92 + int32(620)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 44, 4))) = v92 + int32(604)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 52, 4))) = v92 + int32(612)
											v114 = int32(18966456)
											v115 = F___pthread_mutex_lock(m, v114)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4))) = v94
											v117 = int32(18997688)
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4)))
											v120 = F_list_add(m, v119, v94)
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4))) = v120
											v123 = F___pthread_mutex_unlock(m, v114)
											mBase = m.M
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 560, 4))) = int32(0)
											v133 = m.G0
											v135 = v133 - int32(32)
											v137 = v135 + int32(16)
											v138 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8))) = v138
											v141 = v135 + int32(24)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 8))) = v138
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 8))) = v138
											v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(536))), 0, 8))) = v146
											v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(544))), 0, 8))) = v150
											v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(552))), 0, 8))) = v154
											v163 = F_my_open(m, v9+int32(176), int32(335548416), int32(16))
											mBase = m.M
											v164 = m.ExcPending
											if v164 != 0 {
												return int32(0)
											} else {
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 684, 4))) = v163
												if v163 != int32(-1) {
													v170 = int32(0)
													v172 = F_my_seek(m, v163, int64(0), v170, v170)
													mBase = m.M
													v173 = m.ExcPending
													if v173 != 0 {
														return int32(0)
													} else {
														v178 = F_my_read(m, v163, v9+int32(704), int32(35), int32(0))
														mBase = m.M
														v179 = m.ExcPending
														if v179 != 0 {
															return int32(0)
														} else {
															if v178 != int32(35) {
																v190 = m.G1
																v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+int32(368))), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = int32(145)
																v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
																v197 = v196
																v198 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 692, 1))) = uint8(v198)
																v216 = v197
																v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 520, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 520, 4))) = v217 + int32(1)
																v222 = F___pthread_mutex_unlock(m, int32(27748200))
																mBase = m.M
																v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = v223
																if v223 == int32(0) {
																	v305 = int32(128)
																	m.G0 = v9 + int32(752)
																	return v305
																} else {
																	if l3&int32(32) != 0 {
																		v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 704, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13664, 4))) = v242
																		v248 = F_my_open(m, v223+int32(4), int32(67108864), int32(16))
																		mBase = m.M
																		v249 = m.ExcPending
																		if v249 != 0 {
																			return int32(0)
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v248
																			v251 = int32(-1)
																			v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																			if v248 == v251 {
																				v255 = F__ZL10free_shareP13st_tina_share(m, v252)
																				mBase = m.M
																				v256 = m.ExcPending
																				if v256 != 0 {
																					return int32(0)
																				} else {
																					v257 = m.G1
																					v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(368))), 0, 4)))
																					v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																					if v261 == int32(0) {
																						v305 = v251
																					} else {
																						v264 = m.G1
																						v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(368))), 0, 4)))
																						v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
																						v305 = v268
																					}
																					m.G0 = v9 + int32(752)
																					return v305
																				}
																			} else {
																				v272 = l0 + int32(1240)
																				v273 = int32(0)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4))) = v273
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = v252 + int32(564)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4))) = l0
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v273
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 40, 4))) = v273
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v273
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 24, 4))) = v273
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
																				v287 = int32(0)
																				F_init_alloc_root(m, v287, l0+int32(13672), int32(8192), v287, v287)
																				mBase = m.M
																				v295 = m.ExcPending
																				if v295 != 0 {
																					return int32(0)
																				} else {
																					v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 644, 4))) = int32(12916)
																					v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 652, 4))) = int32(12917)
																					v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 664, 4))) = int32(12918)
																					v305 = v287
																					m.G0 = v9 + int32(752)
																					return v305
																				}
																			}
																		}
																	} else {
																		v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 692, 1))))
																		if v230&int32(1) == int32(0) {
																			v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 704, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13664, 4))) = v242
																			v248 = F_my_open(m, v223+int32(4), int32(67108864), int32(16))
																			mBase = m.M
																			v249 = m.ExcPending
																			if v249 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v248
																				v251 = int32(-1)
																				v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																				if v248 == v251 {
																					v255 = F__ZL10free_shareP13st_tina_share(m, v252)
																					mBase = m.M
																					v256 = m.ExcPending
																					if v256 != 0 {
																						return int32(0)
																					} else {
																						v257 = m.G1
																						v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(368))), 0, 4)))
																						v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																						if v261 == int32(0) {
																							v305 = v251
																						} else {
																							v264 = m.G1
																							v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(368))), 0, 4)))
																							v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
																							v305 = v268
																						}
																						m.G0 = v9 + int32(752)
																						return v305
																					}
																				} else {
																					v272 = l0 + int32(1240)
																					v273 = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4))) = v273
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = v252 + int32(564)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4))) = l0
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v273
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 40, 4))) = v273
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v273
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 24, 4))) = v273
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
																					v287 = int32(0)
																					F_init_alloc_root(m, v287, l0+int32(13672), int32(8192), v287, v287)
																					mBase = m.M
																					v295 = m.ExcPending
																					if v295 != 0 {
																						return int32(0)
																					} else {
																						v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 644, 4))) = int32(12916)
																						v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 652, 4))) = int32(12917)
																						v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 664, 4))) = int32(12918)
																						v305 = v287
																						m.G0 = v9 + int32(752)
																						return v305
																					}
																				}
																			}
																		} else {
																			v235 = F__ZL10free_shareP13st_tina_share(m, v223)
																			mBase = m.M
																			v236 = m.ExcPending
																			if v236 != 0 {
																				return int32(0)
																			} else {
																				v237 = m.G1
																				v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+int32(368))), 0, 4)))
																				v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
																				v305 = v241
																				m.G0 = v9 + int32(752)
																				return v305
																			}
																		}
																	}
																}
															} else {
																v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 706, 8)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 696, 8))) = v182
																v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 704, 1))))
																if v184 != int32(254) {
																	v190 = m.G1
																	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+int32(368))), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = int32(145)
																	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
																	v197 = v196
																	v198 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 692, 1))) = uint8(v198)
																	v216 = v197
																	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 520, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 520, 4))) = v217 + int32(1)
																	v222 = F___pthread_mutex_unlock(m, int32(27748200))
																	mBase = m.M
																	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = v223
																	if v223 == int32(0) {
																		v305 = int32(128)
																		m.G0 = v9 + int32(752)
																		return v305
																	} else {
																		if l3&int32(32) != 0 {
																			v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 704, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13664, 4))) = v242
																			v248 = F_my_open(m, v223+int32(4), int32(67108864), int32(16))
																			mBase = m.M
																			v249 = m.ExcPending
																			if v249 != 0 {
																				return int32(0)
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v248
																				v251 = int32(-1)
																				v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																				if v248 == v251 {
																					v255 = F__ZL10free_shareP13st_tina_share(m, v252)
																					mBase = m.M
																					v256 = m.ExcPending
																					if v256 != 0 {
																						return int32(0)
																					} else {
																						v257 = m.G1
																						v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(368))), 0, 4)))
																						v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																						if v261 == int32(0) {
																							v305 = v251
																						} else {
																							v264 = m.G1
																							v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(368))), 0, 4)))
																							v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
																							v305 = v268
																						}
																						m.G0 = v9 + int32(752)
																						return v305
																					}
																				} else {
																					v272 = l0 + int32(1240)
																					v273 = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4))) = v273
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = v252 + int32(564)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4))) = l0
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v273
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 40, 4))) = v273
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v273
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 24, 4))) = v273
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
																					v287 = int32(0)
																					F_init_alloc_root(m, v287, l0+int32(13672), int32(8192), v287, v287)
																					mBase = m.M
																					v295 = m.ExcPending
																					if v295 != 0 {
																						return int32(0)
																					} else {
																						v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 644, 4))) = int32(12916)
																						v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 652, 4))) = int32(12917)
																						v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 664, 4))) = int32(12918)
																						v305 = v287
																						m.G0 = v9 + int32(752)
																						return v305
																					}
																				}
																			}
																		} else {
																			v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 692, 1))))
																			if v230&int32(1) == int32(0) {
																				v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 704, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13664, 4))) = v242
																				v248 = F_my_open(m, v223+int32(4), int32(67108864), int32(16))
																				mBase = m.M
																				v249 = m.ExcPending
																				if v249 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v248
																					v251 = int32(-1)
																					v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																					if v248 == v251 {
																						v255 = F__ZL10free_shareP13st_tina_share(m, v252)
																						mBase = m.M
																						v256 = m.ExcPending
																						if v256 != 0 {
																							return int32(0)
																						} else {
																							v257 = m.G1
																							v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(368))), 0, 4)))
																							v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																							if v261 == int32(0) {
																								v305 = v251
																							} else {
																								v264 = m.G1
																								v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(368))), 0, 4)))
																								v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
																								v305 = v268
																							}
																							m.G0 = v9 + int32(752)
																							return v305
																						}
																					} else {
																						v272 = l0 + int32(1240)
																						v273 = int32(0)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4))) = v273
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = v252 + int32(564)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4))) = l0
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v273
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 40, 4))) = v273
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v273
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 24, 4))) = v273
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
																						v287 = int32(0)
																						F_init_alloc_root(m, v287, l0+int32(13672), int32(8192), v287, v287)
																						mBase = m.M
																						v295 = m.ExcPending
																						if v295 != 0 {
																							return int32(0)
																						} else {
																							v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 644, 4))) = int32(12916)
																							v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 652, 4))) = int32(12917)
																							v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 664, 4))) = int32(12918)
																							v305 = v287
																							m.G0 = v9 + int32(752)
																							return v305
																						}
																					}
																				}
																			} else {
																				v235 = F__ZL10free_shareP13st_tina_share(m, v223)
																				mBase = m.M
																				v236 = m.ExcPending
																				if v236 != 0 {
																					return int32(0)
																				} else {
																					v237 = m.G1
																					v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+int32(368))), 0, 4)))
																					v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
																					v305 = v241
																					m.G0 = v9 + int32(752)
																					return v305
																				}
																			}
																		}
																	}
																} else {
																	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 738, 1))))
																	if v187 == int32(0) {
																		v212 = F_my_sync(m, v163, int32(16))
																		mBase = m.M
																		v213 = m.ExcPending
																		if v213 != 0 {
																			return int32(0)
																		} else {
																			v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
																			v216 = v214
																			v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 520, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 520, 4))) = v217 + int32(1)
																			v222 = F___pthread_mutex_unlock(m, int32(27748200))
																			mBase = m.M
																			v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = v223
																			if v223 == int32(0) {
																				v305 = int32(128)
																				m.G0 = v9 + int32(752)
																				return v305
																			} else {
																				if l3&int32(32) != 0 {
																					v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 704, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13664, 4))) = v242
																					v248 = F_my_open(m, v223+int32(4), int32(67108864), int32(16))
																					mBase = m.M
																					v249 = m.ExcPending
																					if v249 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v248
																						v251 = int32(-1)
																						v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																						if v248 == v251 {
																							v255 = F__ZL10free_shareP13st_tina_share(m, v252)
																							mBase = m.M
																							v256 = m.ExcPending
																							if v256 != 0 {
																								return int32(0)
																							} else {
																								v257 = m.G1
																								v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(368))), 0, 4)))
																								v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																								if v261 == int32(0) {
																									v305 = v251
																								} else {
																									v264 = m.G1
																									v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(368))), 0, 4)))
																									v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
																									v305 = v268
																								}
																								m.G0 = v9 + int32(752)
																								return v305
																							}
																						} else {
																							v272 = l0 + int32(1240)
																							v273 = int32(0)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4))) = v273
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = v252 + int32(564)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4))) = l0
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v273
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 40, 4))) = v273
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v273
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 24, 4))) = v273
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
																							v287 = int32(0)
																							F_init_alloc_root(m, v287, l0+int32(13672), int32(8192), v287, v287)
																							mBase = m.M
																							v295 = m.ExcPending
																							if v295 != 0 {
																								return int32(0)
																							} else {
																								v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 644, 4))) = int32(12916)
																								v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 652, 4))) = int32(12917)
																								v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 664, 4))) = int32(12918)
																								v305 = v287
																								m.G0 = v9 + int32(752)
																								return v305
																							}
																						}
																					}
																				} else {
																					v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 692, 1))))
																					if v230&int32(1) == int32(0) {
																						v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 704, 4)))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13664, 4))) = v242
																						v248 = F_my_open(m, v223+int32(4), int32(67108864), int32(16))
																						mBase = m.M
																						v249 = m.ExcPending
																						if v249 != 0 {
																							return int32(0)
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v248
																							v251 = int32(-1)
																							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																							if v248 == v251 {
																								v255 = F__ZL10free_shareP13st_tina_share(m, v252)
																								mBase = m.M
																								v256 = m.ExcPending
																								if v256 != 0 {
																									return int32(0)
																								} else {
																									v257 = m.G1
																									v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(368))), 0, 4)))
																									v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																									if v261 == int32(0) {
																										v305 = v251
																									} else {
																										v264 = m.G1
																										v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(368))), 0, 4)))
																										v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
																										v305 = v268
																									}
																									m.G0 = v9 + int32(752)
																									return v305
																								}
																							} else {
																								v272 = l0 + int32(1240)
																								v273 = int32(0)
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4))) = v273
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = v252 + int32(564)
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4))) = l0
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v273
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 40, 4))) = v273
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v273
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 24, 4))) = v273
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
																								v287 = int32(0)
																								F_init_alloc_root(m, v287, l0+int32(13672), int32(8192), v287, v287)
																								mBase = m.M
																								v295 = m.ExcPending
																								if v295 != 0 {
																									return int32(0)
																								} else {
																									v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 644, 4))) = int32(12916)
																									v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 652, 4))) = int32(12917)
																									v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 664, 4))) = int32(12918)
																									v305 = v287
																									m.G0 = v9 + int32(752)
																									return v305
																								}
																							}
																						}
																					} else {
																						v235 = F__ZL10free_shareP13st_tina_share(m, v223)
																						mBase = m.M
																						v236 = m.ExcPending
																						if v236 != 0 {
																							return int32(0)
																						} else {
																							v237 = m.G1
																							v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+int32(368))), 0, 4)))
																							v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
																							v305 = v241
																							m.G0 = v9 + int32(752)
																							return v305
																						}
																					}
																				}
																			}
																		}
																	} else {
																		v190 = m.G1
																		v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+int32(368))), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = int32(145)
																		v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
																		v197 = v196
																		v198 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 692, 1))) = uint8(v198)
																		v216 = v197
																		v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 520, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 520, 4))) = v217 + int32(1)
																		v222 = F___pthread_mutex_unlock(m, int32(27748200))
																		mBase = m.M
																		v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = v223
																		if v223 == int32(0) {
																			v305 = int32(128)
																			m.G0 = v9 + int32(752)
																			return v305
																		} else {
																			if l3&int32(32) != 0 {
																				v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 704, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13664, 4))) = v242
																				v248 = F_my_open(m, v223+int32(4), int32(67108864), int32(16))
																				mBase = m.M
																				v249 = m.ExcPending
																				if v249 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v248
																					v251 = int32(-1)
																					v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																					if v248 == v251 {
																						v255 = F__ZL10free_shareP13st_tina_share(m, v252)
																						mBase = m.M
																						v256 = m.ExcPending
																						if v256 != 0 {
																							return int32(0)
																						} else {
																							v257 = m.G1
																							v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(368))), 0, 4)))
																							v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																							if v261 == int32(0) {
																								v305 = v251
																							} else {
																								v264 = m.G1
																								v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(368))), 0, 4)))
																								v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
																								v305 = v268
																							}
																							m.G0 = v9 + int32(752)
																							return v305
																						}
																					} else {
																						v272 = l0 + int32(1240)
																						v273 = int32(0)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4))) = v273
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = v252 + int32(564)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4))) = l0
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v273
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 40, 4))) = v273
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v273
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 24, 4))) = v273
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
																						v287 = int32(0)
																						F_init_alloc_root(m, v287, l0+int32(13672), int32(8192), v287, v287)
																						mBase = m.M
																						v295 = m.ExcPending
																						if v295 != 0 {
																							return int32(0)
																						} else {
																							v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 644, 4))) = int32(12916)
																							v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 652, 4))) = int32(12917)
																							v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 664, 4))) = int32(12918)
																							v305 = v287
																							m.G0 = v9 + int32(752)
																							return v305
																						}
																					}
																				}
																			} else {
																				v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 692, 1))))
																				if v230&int32(1) == int32(0) {
																					v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 704, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13664, 4))) = v242
																					v248 = F_my_open(m, v223+int32(4), int32(67108864), int32(16))
																					mBase = m.M
																					v249 = m.ExcPending
																					if v249 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v248
																						v251 = int32(-1)
																						v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																						if v248 == v251 {
																							v255 = F__ZL10free_shareP13st_tina_share(m, v252)
																							mBase = m.M
																							v256 = m.ExcPending
																							if v256 != 0 {
																								return int32(0)
																							} else {
																								v257 = m.G1
																								v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(368))), 0, 4)))
																								v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																								if v261 == int32(0) {
																									v305 = v251
																								} else {
																									v264 = m.G1
																									v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(368))), 0, 4)))
																									v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
																									v305 = v268
																								}
																								m.G0 = v9 + int32(752)
																								return v305
																							}
																						} else {
																							v272 = l0 + int32(1240)
																							v273 = int32(0)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4))) = v273
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = v252 + int32(564)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4))) = l0
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v273
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 40, 4))) = v273
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v273
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 24, 4))) = v273
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
																							v287 = int32(0)
																							F_init_alloc_root(m, v287, l0+int32(13672), int32(8192), v287, v287)
																							mBase = m.M
																							v295 = m.ExcPending
																							if v295 != 0 {
																								return int32(0)
																							} else {
																								v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 644, 4))) = int32(12916)
																								v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 652, 4))) = int32(12917)
																								v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 664, 4))) = int32(12918)
																								v305 = v287
																								m.G0 = v9 + int32(752)
																								return v305
																							}
																						}
																					}
																				} else {
																					v235 = F__ZL10free_shareP13st_tina_share(m, v223)
																					mBase = m.M
																					v236 = m.ExcPending
																					if v236 != 0 {
																						return int32(0)
																					} else {
																						v237 = m.G1
																						v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+int32(368))), 0, 4)))
																						v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
																						v305 = v241
																						m.G0 = v9 + int32(752)
																						return v305
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													v197 = v165
													v198 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 692, 1))) = uint8(v198)
													v216 = v197
													v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 520, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 520, 4))) = v217 + int32(1)
													v222 = F___pthread_mutex_unlock(m, int32(27748200))
													mBase = m.M
													v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 700, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = v223
													if v223 == int32(0) {
														v305 = int32(128)
														m.G0 = v9 + int32(752)
														return v305
													} else {
														if l3&int32(32) != 0 {
															v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 704, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13664, 4))) = v242
															v248 = F_my_open(m, v223+int32(4), int32(67108864), int32(16))
															mBase = m.M
															v249 = m.ExcPending
															if v249 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v248
																v251 = int32(-1)
																v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																if v248 == v251 {
																	v255 = F__ZL10free_shareP13st_tina_share(m, v252)
																	mBase = m.M
																	v256 = m.ExcPending
																	if v256 != 0 {
																		return int32(0)
																	} else {
																		v257 = m.G1
																		v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(368))), 0, 4)))
																		v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																		if v261 == int32(0) {
																			v305 = v251
																		} else {
																			v264 = m.G1
																			v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(368))), 0, 4)))
																			v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
																			v305 = v268
																		}
																		m.G0 = v9 + int32(752)
																		return v305
																	}
																} else {
																	v272 = l0 + int32(1240)
																	v273 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4))) = v273
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = v252 + int32(564)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4))) = l0
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v273
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 40, 4))) = v273
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v273
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 24, 4))) = v273
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
																	v287 = int32(0)
																	F_init_alloc_root(m, v287, l0+int32(13672), int32(8192), v287, v287)
																	mBase = m.M
																	v295 = m.ExcPending
																	if v295 != 0 {
																		return int32(0)
																	} else {
																		v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 644, 4))) = int32(12916)
																		v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 652, 4))) = int32(12917)
																		v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 664, 4))) = int32(12918)
																		v305 = v287
																		m.G0 = v9 + int32(752)
																		return v305
																	}
																}
															}
														} else {
															v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 692, 1))))
															if v230&int32(1) == int32(0) {
																v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 704, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13664, 4))) = v242
																v248 = F_my_open(m, v223+int32(4), int32(67108864), int32(16))
																mBase = m.M
																v249 = m.ExcPending
																if v249 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5420, 4))) = v248
																	v251 = int32(-1)
																	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																	if v248 == v251 {
																		v255 = F__ZL10free_shareP13st_tina_share(m, v252)
																		mBase = m.M
																		v256 = m.ExcPending
																		if v256 != 0 {
																			return int32(0)
																		} else {
																			v257 = m.G1
																			v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257+int32(368))), 0, 4)))
																			v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																			if v261 == int32(0) {
																				v305 = v251
																			} else {
																				v264 = m.G1
																				v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+int32(368))), 0, 4)))
																				v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
																				v305 = v268
																			}
																			m.G0 = v9 + int32(752)
																			return v305
																		}
																	} else {
																		v272 = l0 + int32(1240)
																		v273 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4))) = v273
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = v252 + int32(564)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 20, 4))) = l0
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v273
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 40, 4))) = v273
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 4))) = v273
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 24, 4))) = v273
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
																		v287 = int32(0)
																		F_init_alloc_root(m, v287, l0+int32(13672), int32(8192), v287, v287)
																		mBase = m.M
																		v295 = m.ExcPending
																		if v295 != 0 {
																			return int32(0)
																		} else {
																			v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 644, 4))) = int32(12916)
																			v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 652, 4))) = int32(12917)
																			v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 664, 4))) = int32(12918)
																			v305 = v287
																			m.G0 = v9 + int32(752)
																			return v305
																		}
																	}
																}
															} else {
																v235 = F__ZL10free_shareP13st_tina_share(m, v223)
																mBase = m.M
																v236 = m.ExcPending
																if v236 != 0 {
																	return int32(0)
																} else {
																	v237 = m.G1
																	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+int32(368))), 0, 4)))
																	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
																	v305 = v241
																	m.G0 = v9 + int32(752)
																	return v305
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
						}
					}
				}
			}
		}
	}
}
func F__ZN7ha_tina8positionEPKh(m *base.Module, l0 int32, l1 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v27 int32
	_ = v27
	var v42 int32
	_ = v42
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v142 int32
	_ = v142
	var v146 int64
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 8)))
	switch v4 - int32(1) {
	case 0:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v5)
	case 1:
		v157 = base.I32_wrap_i64(v5)
		v158 = int32(8)
		v164 = v157<<(uint(v158)%32) | int32(base.Ui32(v157&int32(65280))>>(uint(v158)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 2))) = uint16(v164)
	case 2:
		v146 = int64(base.Ui64(v5) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v146)
		v148 = base.I32_wrap_i64(v5)
		v149 = int32(8)
		v155 = v148<<(uint(v149)%32) | int32(base.Ui32(v148&int32(65280))>>(uint(v149)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1, 2))) = uint16(v155)
	case 3:
		v128 = base.I32_wrap_i64(v5)
		v142 = int32(0)
		__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v128) >> (uint(int32(24)) % 32)))
		__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v128)>>(uint(int32(16))%32)))
		__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v128)>>(uint(int32(8))%32)))
		__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v128)
		base.Simd_p_v128_store32_lane(m, v3, v142, v142, __sv1, __sv1__h)
	case 4:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v5)
		v112 = base.I32_wrap_i64(v5)
		v125 = int32(0)
		__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v5) >> (uint(int64(32)) % 64))))
		__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v112)>>(uint(int32(24))%32)))
		__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v112)>>(uint(int32(16))%32)))
		__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v112)>>(uint(int32(8))%32)))
		base.Simd_p_v128_store32_lane(m, v3, v125, v125, __sv5, __sv5__h)
	case 5:
		v78 = base.I32_wrap_i64(v5)
		v79 = int32(8)
		v85 = v78<<(uint(v79)%32) | int32(base.Ui32(v78&int32(65280))>>(uint(v79)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 2))) = uint16(v85)
		v104 = int32(0)
		__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v5) >> (uint(int64(40)) % 64))))
		__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v5)>>(uint(int64(32))%64))))
		__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), int32(base.Ui32(v78)>>(uint(int32(24))%32)))
		__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v78)>>(uint(int32(16))%32)))
		base.Simd_p_v128_store32_lane(m, v3, v104, v104, __sv9, __sv9__h)
	case 6:
		v46 = int64(base.Ui64(v5) >> (uint(int64(16)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v46)
		v48 = base.I32_wrap_i64(v5)
		v49 = int32(8)
		v55 = v48<<(uint(v49)%32) | int32(base.Ui32(v48&int32(65280))>>(uint(v49)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 5, 2))) = uint16(v55)
		v75 = int32(0)
		__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v5) >> (uint(int64(48)) % 64))))
		__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v5)>>(uint(int64(40))%64))))
		__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v5)>>(uint(int64(32))%64))))
		__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), int32(base.Ui32(v48)>>(uint(int32(24))%32)))
		base.Simd_p_v128_store32_lane(m, v3, v75, v75, __sv13, __sv13__h)
	case 7:
		v27 = base.I32_wrap_i64(v5)
		v42 = int32(0)
		__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v5) >> (uint(int64(56)) % 64))))
		__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v5)>>(uint(int64(48))%64))))
		__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v5)>>(uint(int64(40))%64))))
		__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v5)>>(uint(int64(32))%64))))
		__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v27)>>(uint(int32(24))%32)))
		__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v27)>>(uint(int32(16))%32)))
		__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v27)>>(uint(int32(8))%32)))
		__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v27)
		base.Simd_p_v128_store64_lane(m, v3, v42, v42, __sv17, __sv17__h)
	default:
	}
	return
}
