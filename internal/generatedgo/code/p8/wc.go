package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_AesCbcEncryptWithKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	v7 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(336)
	m.G0 = v11
	if v11 == v7 {
		v23 = int32(-173)
	} else {
		v18 = int32(0)
		base.MemoryFill(m, v11, v18, int32(332))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 332, 4))) = v7
		v23 = v18
	}
	if v23 == int32(0) {
		v26 = int32(0)
		v28 = int32(-173)
		if v11 == v26 {
			v34 = v28
		} else {
			if base.Ui32(int32(240)) < base.Ui32(l4) {
				v34 = v28
			} else {
				v33 = F_wc_AesSetKeyLocal(m, v11, l3, l4, l5, v26)
				mBase = m.M
				v34 = v33
			}
		}
		if v34 == int32(0) {
			v37 = F_wc_AesCbcEncrypt(m, v11, l0, l1, l2)
			mBase = m.M
			v38 = v37
		} else {
			v38 = v34
		}
		if v11 != 0 {
			v41 = base.AtomicFence(m)
			v43 = v11 & int32(3)
			if v43 == int32(0) {
				base.MemoryFill(m, v11, int32(0), int32(336))
			} else {
				v50 = int32(4) - v43
				if v50 != 0 {
					base.MemoryFill(m, v11, int32(0), v50)
				} else {
				}
				v53 = v11 + v50
				v54 = int32(0)
				base.MemoryFill(m, v53, v54, int32(332))
				if v43 == v54 {
				} else {
					if v43 == int32(0) {
					} else {
						base.MemoryFill(m, v53+int32(332), int32(0), v43)
					}
				}
			}
			v67 = base.AtomicFence(m)
		} else {
		}
		v71 = v38
	} else {
		v71 = v23
	}
	m.G0 = v11 + int32(336)
	return v71
}
func F_wc_AesEncryptDirect(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	v6 = int32(-173)
	if l0 == int32(0) {
		v24 = v6
	} else {
		if l1 == int32(0) {
			v24 = v6
		} else {
			if l2 == int32(0) {
				v24 = v6
			} else {
				v13 = int32(-226)
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
				if base.Ui32(int32(15)) < base.Ui32(v14) {
					v24 = v13
				} else {
					v18 = int32(base.Ui32(v14) >> (uint(int32(1)) % 32))
					if v18 == int32(0) {
						v24 = v13
					} else {
						F_AesEncrypt_C(m, l0, l2, l1, v18, int32(18998072))
						mBase = m.M
						v24 = int32(0)
					}
				}
			}
		}
	}
	return v24
}
func F_wc_CertGetPubKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v217 int32
	_ = v217
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v244 int32
	_ = v244
	var v261 int32
	_ = v261
	v5 = int32(0)
	v15 = int32(-173)
	if l0 == v5 {
		v261 = v15
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v261
L2:
	;
	if l2 == int32(0) {
		v261 = v15
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l3 == int32(0) {
		v261 = v15
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v27 = v5
	v29 = v5
	v30 = v5
	goto L5
L5:
	;
	v36 = l0 + v30
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29<<(uint(int32(1))%32)+int32(15940832))), 0, 1))))
	if v37 != v42 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v234 != 0 {
		v261 = v234
		goto L1
	} else {
		goto L50
	}
L7:
	;
	if v29 != int32(2) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v49 = int32(-140)
	v51 = v30 + int32(2)
	if base.Ui32(l1) < base.Ui32(v51) {
		v261 = v49
		goto L1
	} else {
		goto L13
	}
L9:
	;
	if v234 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L10:
	;
	v48 = int32(-140)
	goto L12
L11:
	;
	v48 = int32(0)
	goto L12
L12:
	;
	v225 = v27
	v228 = v30
	v234 = v48
	goto L9
L13:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(1))), 0, 1))))
	v56 = base.I32_extend8_s(v55)
	if int32(0) <= v56 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if base.Ui32(l1) < base.Ui32(v201+v202) {
		v261 = v49
		goto L1
	} else {
		goto L42
	}
L15:
	;
	v201 = v55
	v202 = v51
	goto L14
L16:
	;
	goto L17
L17:
	;
	v60 = v55 & int32(127)
	if v56 != int32(-128) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	if v184 < int32(0) {
		v261 = v49
		goto L1
	} else {
		goto L40
	}
L19:
	;
	v84 = int32(3)
	v85 = v55 & v84
	if base.Ui32(v84) <= base.Ui32(v60-int32(1)) {
		goto L30
	} else {
		goto L31
	}
L20:
	;
	v80 = v30 + int32(3)
	if base.Ui32(l1) < base.Ui32(v80) {
		v261 = v49
		goto L1
	} else {
		goto L28
	}
L21:
	;
	if v60 == int32(1) {
		goto L20
	} else {
		goto L24
	}
L22:
	;
	v74 = int32(0)
	goto L23
L23:
	;
	v75 = v51 + v60
	if base.Ui32(l1) < base.Ui32(v75) {
		v261 = v49
		goto L1
	} else {
		goto L26
	}
L24:
	;
	if base.Ui32(int32(4)) < base.Ui32(v60) {
		v261 = v49
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v74 = int32(1) << (uint(v60<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L23
L26:
	;
	if v60 != 0 {
		v82 = v74
		v83 = v75
		goto L19
	} else {
		goto L27
	}
L27:
	;
	v184 = int32(0)
	v185 = v51
	v191 = v74
	goto L18
L28:
	;
	v82 = int32(128)
	v83 = v80
	goto L19
L29:
	;
	v184 = v170
	v185 = v83
	v191 = v82
	goto L18
L30:
	;
	v92 = v55 & int32(124)
	v95 = v30 + v92 + int32(2)
	v100 = v92
	goto L33
L31:
	;
	v133 = int32(0)
	v134 = v51
	goto L32
L32:
	;
	v147 = l0 + v134
	v148 = v133
	v153 = v85
	goto L37
L33:
	;
	v111 = v100 - int32(4)
	if v111 != 0 {
		v100 = v111
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v95-int32(4))), 0, 4)))
	v121 = int32(8)
	v125 = int32(base.Ui32((v115^base.I32_rotr(v115, int32(16)))&int32(-16711936))>>(uint(v121)%32)) ^ base.I32_rotr(v115, v121)
	if v85 == int32(0) {
		v170 = v125
		goto L29
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	v133 = v125
	v134 = v95
	goto L32
L37:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	v160 = v157 | v148<<(uint(int32(8))%32)
	v161 = int32(1)
	v164 = v153 - v161
	if v164 != 0 {
		v147 = v147 + v161
		v148 = v160
		v153 = v164
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v170 = v160
	goto L29
L39:
	;
	goto L38
L40:
	;
	if base.Ui32(v184) < base.Ui32(v191) {
		v261 = v49
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v201 = v184
	v202 = v185
	goto L14
L42:
	;
	if int32(1)<<(uint(v29)%32)&int32(1283) != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v217 = int32(0)
	goto L45
L44:
	;
	v217 = v201
	goto L45
L45:
	;
	v225 = v201
	v228 = v202 + v217
	v234 = int32(0)
	goto L9
L46:
	;
	if base.Ui32(v29) < base.Ui32(int32(10)) {
		v27 = v225
		v29 = v29 + int32(1)
		v30 = v228
		goto L5
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	goto L6
L49:
	;
	goto L48
L50:
	;
	v244 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0 + v228 + v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v225 - v244
	v261 = v234
	goto L1
}
func F_wc_Chacha_wordtobyte(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v55 int32
	_ = v55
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
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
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
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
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
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v31
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v33
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v35
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v37
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v39
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v41
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v43
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v45
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v66 = base.I32_wrap_i64(v35)
	v67 = base.I32_wrap_i64(v43)
	v68 = v57
	v69 = v61
	v70 = base.I32_wrap_i64(v31)
	v71 = base.I32_wrap_i64(v37)
	v72 = base.I32_wrap_i64(v39)
	v73 = base.I32_wrap_i64(v41)
	v74 = base.I32_wrap_i64(v45)
	v75 = v55
	v76 = v56
	v77 = v60
	v78 = v62
	v79 = base.I32_wrap_i64(v33)
	v80 = v58
	v81 = v59
	v82 = int32(-20)
	for {
		v94 = v68 + v80
		v96 = int32(16)
		v97 = base.I32_rotl(v76^v94, v96)
		v98 = v75 + v97
		v100 = int32(12)
		v101 = base.I32_rotl(v98^v68, v100)
		v102 = v101 + v94
		v103 = v67 + v74
		v106 = base.I32_rotl(v73^v103, v96)
		v107 = v72 + v106
		v110 = base.I32_rotl(v107^v67, v100)
		v111 = v110 + v103
		v113 = int32(8)
		v114 = base.I32_rotl(v111^v106, v113)
		v115 = v114 + v107
		v117 = int32(7)
		v118 = base.I32_rotl(v115^v110, v117)
		v119 = v102 + v118
		v120 = v66 + v71
		v123 = base.I32_rotl(v79^v120, v96)
		v124 = v70 + v123
		v127 = base.I32_rotl(v124^v66, v100)
		v128 = v127 + v120
		v131 = base.I32_rotl(v128^v123, v113)
		v134 = base.I32_rotl(v119^v131, v96)
		v135 = v69 + v78
		v138 = base.I32_rotl(v77^v135, v96)
		v139 = v81 + v138
		v142 = base.I32_rotl(v139^v69, v100)
		v143 = v142 + v135
		v146 = base.I32_rotl(v143^v138, v113)
		v147 = v146 + v139
		v148 = v134 + v147
		v151 = base.I32_rotl(v148^v118, v100)
		v152 = v151 + v119
		v155 = base.I32_rotl(v152^v134, v113)
		v156 = v155 + v148
		v159 = base.I32_rotl(v156^v151, v117)
		v162 = base.I32_rotl(v97^v102, v113)
		v163 = v162 + v98
		v166 = base.I32_rotl(v163^v101, v117)
		v167 = v166 + v128
		v170 = base.I32_rotl(v167^v146, v96)
		v171 = v170 + v115
		v174 = base.I32_rotl(v171^v166, v100)
		v175 = v174 + v167
		v178 = base.I32_rotl(v175^v170, v113)
		v179 = v178 + v171
		v182 = base.I32_rotl(v179^v174, v117)
		v183 = v124 + v131
		v186 = base.I32_rotl(v183^v127, v117)
		v187 = v186 + v143
		v190 = base.I32_rotl(v187^v114, v96)
		v191 = v163 + v190
		v194 = base.I32_rotl(v191^v186, v100)
		v195 = v194 + v187
		v198 = base.I32_rotl(v195^v190, v113)
		v199 = v198 + v191
		v202 = base.I32_rotl(v199^v194, v117)
		v205 = base.I32_rotl(v142^v147, v117)
		v206 = v205 + v111
		v209 = base.I32_rotl(v162^v206, v96)
		v210 = v209 + v183
		v213 = base.I32_rotl(v210^v205, v100)
		v214 = v213 + v206
		v217 = base.I32_rotl(v214^v209, v113)
		v218 = v217 + v210
		v221 = base.I32_rotl(v218^v213, v117)
		v223 = v82 + int32(2)
		if v223 != 0 {
			v66 = v202
			v67 = v159
			v68 = v182
			v69 = v221
			v70 = v218
			v71 = v175
			v72 = v179
			v73 = v198
			v74 = v214
			v75 = v199
			v76 = v217
			v77 = v178
			v78 = v195
			v79 = v155
			v80 = v152
			v81 = v156
			v82 = v223
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v214
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v179
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v178
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v221
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v202
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v218
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v152
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v199
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v240 + v214
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v243 + v195
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v246 + v175
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v249 + v152
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v252 + v159
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v255 + v221
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v258 + v202
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v261 + v182
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v264 + v179
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v267 + v156
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v270 + v218
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v273 + v199
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v276 + v198
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v279 + v178
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v282 + v155
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v285 + v217
	return
}
func F_wc_CheckPrivateKeyCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v6 = int32(-173)
	if l0 == int32(0) {
		v18 = v6
		return v18
	} else {
		if l2 == int32(0) {
			v18 = v6
			return v18
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
			v14 = F_wc_CheckPrivateKey(m, l0, l1, v11, v12, v13, l4)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				v18 = v14
				return v18
			}
		}
	}
}
func F_wc_DecodeRsaPssParams(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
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
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	v9 = m.G0
	v11 = v9 - int32(448)
	m.G0 = v11
	if l0 == int32(0) {
		v129 = int32(-173)
	} else {
		if l1 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(20)
			v129 = int32(0)
		} else {
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
			if v24 != int32(48) {
				v27 = int32(-140)
				if v24 != int32(5) {
					v129 = v27
				} else {
					if l1 == int32(1) {
						v129 = v27
					} else {
						v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
						if v32 != 0 {
							v129 = v27
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(26)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(20)
							v129 = int32(0)
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(26)
				v43 = int32(20)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v43)
				v46 = v11 + int32(16)
				v47 = int32(0)
				base.MemoryFill(m, v46, v47, int32(420))
				v50 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 376, 1))) = uint8(v50)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 284, 4))) = v47
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 228, 4))) = int32(21)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 116, 4))) = v47
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v47
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 360, 4))) = v11 + int32(14)
				v70 = F_GetASN_Items(m, int32(15942400), v46, int32(15), int32(1), l0, v11+int32(8), l1)
				mBase = m.M
				if v70 != 0 {
					v91 = v70
				} else {
					v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 125, 1))))
					if v71 == int32(0) {
						v91 = v70
					} else {
						v74 = int32(-140)
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 120, 4)))
						v77 = v75 - int32(2092137208)
						if base.Ui32(int32(6)) < base.Ui32(v77) {
							v91 = v74
						} else {
							if int32(base.Ui32(int32(75))>>(uint(v77)%32))&int32(1) == int32(0) {
								v91 = v74
							} else {
								v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+int32(15943116))), 0, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v88
								v91 = int32(0)
							}
						}
					}
				}
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 232, 4)))
				if v94 != int32(2025223210) {
					v97 = int32(-140)
				} else {
					v97 = v91
				}
				v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 237, 1))))
				if v98 != 0 {
					v99 = v97
				} else {
					v99 = v91
				}
				if v91 != 0 {
					v100 = v91
				} else {
					v100 = v99
				}
				if v100 != 0 {
					if v100 != 0 {
						v129 = v100
					} else {
						v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v122
						v129 = int32(0)
					}
				} else {
					v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 293, 1))))
					if v101 == int32(0) {
						if v100 != 0 {
							v129 = v100
						} else {
							v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v122
							v129 = int32(0)
						}
					} else {
						v104 = int32(-140)
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 288, 4)))
						v107 = v105 - int32(2092137208)
						if base.Ui32(int32(6)) < base.Ui32(v107) {
							v129 = v104
						} else {
							if int32(base.Ui32(int32(75))>>(uint(v107)%32))&int32(1) == int32(0) {
								v129 = v104
							} else {
								v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(15943124))), 0, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v118
								v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v122
								v129 = int32(0)
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v11 + int32(448)
	return v129
}
func F_wc_Des3_CbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v61 int32
	_ = v61
	var v71 int64
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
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
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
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
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v210 int32
	_ = v210
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v346 int32
	_ = v346
	var v347, v347__h uint64
	_, _ = v347, v347__h
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v350, v350__h uint64
	_, _ = v350, v350__h
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v469 int64
	_ = v469
	var v470 int64
	_ = v470
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v601 int32
	_ = v601
	var v624 int64
	_ = v624
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v643 int32
	_ = v643
	v23 = int32(-173)
	if l0 == int32(0) {
		v643 = v23
	} else {
		if l1 == int32(0) {
			v643 = v23
		} else {
			if l2 == int32(0) {
				v643 = v23
			} else {
				v30 = int32(0)
				v32 = int32(base.Ui32(l3) >> (uint(int32(3)) % 32))
				if v32 == v30 {
					v643 = v30
				} else {
					v38 = l0 + int32(387)
					v40 = l0 + int32(386)
					v42 = l0 + int32(385)
					v46 = l0 + int32(384)
					v48 = l0 + int32(392)
					v50 = l1
					v51 = l2
					v61 = v32
					for {
						v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v71
						v73 = base.I32_wrap_i64(v71)
						v76 = base.I32_wrap_i64(int64(base.Ui64(v71) >> (uint(int64(32)) % 64)))
						v79 = m.G0
						v80 = int32(16)
						v81 = v79 - v80
						m.G0 = v81
						v86 = int32(-16711936)
						v88 = int32(8)
						v94 = base.I32_rotl(int32(base.Ui32((v76^base.I32_rotr(v76, v80))&v86)>>(uint(v88)%32))^base.I32_rotr(v76, v88), int32(4))
						v104 = int32(base.Ui32((v73^base.I32_rotr(v73, v80))&v86)>>(uint(v88)%32)) ^ base.I32_rotr(v73, v88)
						v106 = int32(-252645136)
						v107 = (v94 ^ v104) & v106
						v109 = int32(12)
						v110 = base.I32_rotl(v107^v94, v109)
						v111 = v104 ^ v107
						v113 = int32(-65536)
						v114 = (v110 ^ v111) & v113
						v117 = base.I32_rotl(v114^v110, int32(14))
						v118 = v111 ^ v114
						v120 = int32(858993459)
						v121 = (v117 ^ v118) & v120
						v124 = base.I32_rotl(v121^v117, int32(26))
						v125 = v118 ^ v121
						v127 = int32(16711935)
						v128 = (v124 ^ v125) & v127
						v131 = base.I32_rotl(v128^v124, int32(9))
						v132 = v125 ^ v128
						v134 = int32(-1431655766)
						v135 = (v131 ^ v132) & v134
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4))) = v135 ^ v131
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4))) = base.I32_rotl(v132^v135, int32(1))
						v143 = v81 + v109
						v145 = v81 + v88
						F_DesRawProcessBlock(m, v143, v145, l0)
						mBase = m.M
						F_DesRawProcessBlock(m, v145, v143, l0+int32(128))
						mBase = m.M
						F_DesRawProcessBlock(m, v143, v145, l0+int32(256))
						mBase = m.M
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
						v164 = base.I32_rotl(v162, int32(31))
						v167 = (v161 ^ v164) & v134
						v170 = base.I32_rotl(v167^v161, int32(23))
						v171 = v167 ^ v164
						v174 = (v170 ^ v171) & v127
						v177 = base.I32_rotl(v174^v170, int32(6))
						v178 = v174 ^ v171
						v181 = (v177 ^ v178) & v120
						v184 = base.I32_rotl(v181^v177, int32(18))
						v185 = v181 ^ v178
						v188 = (v184 ^ v185) & v113
						v190 = int32(20)
						v191 = base.I32_rotl(v188^v184, v190)
						v192 = v188 ^ v185
						v195 = (v191 ^ v192) & v106
						v196 = v195 ^ v191
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = int32(base.Ui32((base.I32_rotl(v196, int32(28))^base.I32_rotr(v196, v190))&v86)>>(uint(v88)%32)) ^ base.I32_rotr(v196, v109)
						v210 = v195 ^ v192
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(base.Ui32((v210^base.I32_rotr(v210, v80))&v86)>>(uint(v88)%32)) ^ base.I32_rotr(v210, v88)
						m.G0 = v81 + v80
						if (v50|v46)&int32(3) == int32(0) {
							v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
							v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v230 ^ v231
							v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
							v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = v234 ^ v235
						} else {
							if (v46^v50)&int32(3) == int32(0) {
								if l1&int32(3) == int32(0) {
									v292 = v50
									v293 = v46
									v294 = int32(8)
									v295 = v48
								} else {
									v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
									v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
									v249 = v247 ^ v248
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v249)
									v252 = v50 + int32(1)
									if v252&int32(3) == int32(0) {
										v287 = v252
										v288 = int32(7)
										v289 = v42
									} else {
										v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1, 1))))
										v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
										v260 = v258 ^ v259
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1, 1))) = uint8(v260)
										v263 = v50 + int32(2)
										if v263&int32(3) == int32(0) {
											v287 = v263
											v288 = int32(6)
											v289 = v40
										} else {
											v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 1))))
											v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
											v271 = v269 ^ v270
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 1))) = uint8(v271)
											v273 = int32(3)
											v274 = v50 + v273
											if v274&v273 == int32(0) {
												v287 = v274
												v288 = int32(5)
												v289 = v38
											} else {
												v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3, 1))))
												v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
												v282 = v280 ^ v281
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3, 1))) = uint8(v282)
												v284 = int32(4)
												v287 = v50 + v284
												v288 = v284
												v289 = l0 + int32(388)
											}
										}
									}
									v292 = v287
									v293 = v289
									v294 = v288
									v295 = v289 + int32(4)
								}
								v299 = v293 + int32(4)
								if base.Ui32(v299) < base.Ui32(v295) {
									v301 = v295
								} else {
									v301 = v299
								}
								v302 = v293 ^ int32(-1) + v301
								if base.Ui32(v302) < base.Ui32(int32(28)) {
									v364 = v292
									v366 = v293
									v386 = v364
									v388 = v366
									for {
										v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
										v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = v405 ^ v406
										v409 = int32(4)
										v410 = v386 + v409
										v412 = v388 + v409
										if base.Ui32(v412) < base.Ui32(v295) {
											v386 = v410
											v388 = v412
											continue
										} else {
											break
										}
										break
									}
									v417 = v410
									v419 = v412
								} else {
									v306 = v302 & int32(-4)
									if base.B2i32(base.Ui32(v292) < base.Ui32(v299+v306))&base.B2i32(base.Ui32(v293) < base.Ui32(v292+v306+int32(4))) != 0 {
										v364 = v292
										v366 = v293
										v386 = v364
										v388 = v366
										for {
											v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
											v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = v405 ^ v406
											v409 = int32(4)
											v410 = v386 + v409
											v412 = v388 + v409
											if base.Ui32(v412) < base.Ui32(v295) {
												v386 = v410
												v388 = v412
												continue
											} else {
												break
											}
											break
										}
										v417 = v410
										v419 = v412
									} else {
										v314 = int32(2)
										v317 = int32(base.Ui32(v302)>>(uint(v314)%32)) + int32(1)
										v319 = v317 & int32(2147483644)
										v321 = v319 << (uint(v314) % 32)
										v322 = v293 + v321
										v323 = v321 + v292
										v328 = v292
										v331 = v293
										v334 = v319
										for {
											v346 = int32(0)
											base.Simd_p_fx40(m, v328, v331)
											v353 = int32(16)
											v358 = v334 - int32(4)
											if v358 != 0 {
												v328 = v328 + v353
												v331 = v331 + v353
												v334 = v358
												continue
											} else {
												break
											}
											break
										}
										if v319 == v317 {
											v417 = v323
											v419 = v322
										} else {
											v364 = v323
											v366 = v322
											v386 = v364
											v388 = v366
											for {
												v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
												v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = v405 ^ v406
												v409 = int32(4)
												v410 = v386 + v409
												v412 = v388 + v409
												if base.Ui32(v412) < base.Ui32(v295) {
													v386 = v410
													v388 = v412
													continue
												} else {
													break
												}
												break
											}
											v417 = v410
											v419 = v412
										}
									}
								}
								v437 = v294 & int32(3)
								if v437 == int32(0) {
								} else {
									v443 = v417
									v445 = v419
									v446 = v437
									if base.Ui32(v446) < base.Ui32(int32(8)) {
										v480 = v443
										v482 = v445
										v483 = v446
										v487 = v483 & int32(3)
										if v487 != 0 {
											v493 = v480
											v494 = v487
											v495 = v482
											for {
												v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))))
												v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))))
												v514 = v512 ^ v513
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))) = uint8(v514)
												v516 = int32(1)
												v517 = v493 + v516
												v519 = v495 + v516
												v521 = v494 - v516
												if v521 != 0 {
													v493 = v517
													v494 = v521
													v495 = v519
													continue
												} else {
													break
												}
												break
											}
											v525 = v517
											v527 = v519
											v528 = v483 & int32(12)
										} else {
											v525 = v480
											v527 = v482
											v528 = v483
										}
										if base.Ui32(v483-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v549 = v525
											v551 = v527
											v552 = v528
											for {
												v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))))
												v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 1))))
												v570 = v568 ^ v569
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))) = uint8(v570)
												v572 = int32(1)
												v573 = v549 + v572
												v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))))
												v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v572)), 0, 1))))
												v578 = v574 ^ v577
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))) = uint8(v578)
												v580 = int32(2)
												v581 = v549 + v580
												v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))))
												v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v580)), 0, 1))))
												v586 = v582 ^ v585
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))) = uint8(v586)
												v588 = int32(3)
												v589 = v549 + v588
												v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))))
												v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v588)), 0, 1))))
												v594 = v590 ^ v593
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))) = uint8(v594)
												v596 = int32(4)
												v601 = v552 - v596
												if v601 != 0 {
													v549 = v549 + v596
													v551 = v551 + v596
													v552 = v601
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										if base.B2i32(base.Ui32(v445) < base.Ui32(v443+v446))&base.B2i32(base.Ui32(v443) < base.Ui32(v445+v446)) != 0 {
											v480 = v443
											v482 = v445
											v483 = v446
											v487 = v483 & int32(3)
											if v487 != 0 {
												v493 = v480
												v494 = v487
												v495 = v482
												for {
													v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))))
													v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))))
													v514 = v512 ^ v513
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))) = uint8(v514)
													v516 = int32(1)
													v517 = v493 + v516
													v519 = v495 + v516
													v521 = v494 - v516
													if v521 != 0 {
														v493 = v517
														v494 = v521
														v495 = v519
														continue
													} else {
														break
													}
													break
												}
												v525 = v517
												v527 = v519
												v528 = v483 & int32(12)
											} else {
												v525 = v480
												v527 = v482
												v528 = v483
											}
											if base.Ui32(v483-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v549 = v525
												v551 = v527
												v552 = v528
												for {
													v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))))
													v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 1))))
													v570 = v568 ^ v569
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))) = uint8(v570)
													v572 = int32(1)
													v573 = v549 + v572
													v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))))
													v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v572)), 0, 1))))
													v578 = v574 ^ v577
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))) = uint8(v578)
													v580 = int32(2)
													v581 = v549 + v580
													v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))))
													v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v580)), 0, 1))))
													v586 = v582 ^ v585
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))) = uint8(v586)
													v588 = int32(3)
													v589 = v549 + v588
													v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))))
													v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v588)), 0, 1))))
													v594 = v590 ^ v593
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))) = uint8(v594)
													v596 = int32(4)
													v601 = v552 - v596
													if v601 != 0 {
														v549 = v549 + v596
														v551 = v551 + v596
														v552 = v601
														continue
													} else {
														break
													}
													break
												}
											}
										} else {
											v469 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 8)))
											v470 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 8))) = v469 ^ v470
											v474 = v446 & int32(8)
											if v446 == v474 {
											} else {
												v480 = v443 + v474
												v482 = v474 + v445
												v483 = v446 & int32(3)
												v487 = v483 & int32(3)
												if v487 != 0 {
													v493 = v480
													v494 = v487
													v495 = v482
													for {
														v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))))
														v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))))
														v514 = v512 ^ v513
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))) = uint8(v514)
														v516 = int32(1)
														v517 = v493 + v516
														v519 = v495 + v516
														v521 = v494 - v516
														if v521 != 0 {
															v493 = v517
															v494 = v521
															v495 = v519
															continue
														} else {
															break
														}
														break
													}
													v525 = v517
													v527 = v519
													v528 = v483 & int32(12)
												} else {
													v525 = v480
													v527 = v482
													v528 = v483
												}
												if base.Ui32(v483-int32(1)) < base.Ui32(int32(3)) {
												} else {
													v549 = v525
													v551 = v527
													v552 = v528
													for {
														v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))))
														v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 1))))
														v570 = v568 ^ v569
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))) = uint8(v570)
														v572 = int32(1)
														v573 = v549 + v572
														v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))))
														v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v572)), 0, 1))))
														v578 = v574 ^ v577
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))) = uint8(v578)
														v580 = int32(2)
														v581 = v549 + v580
														v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))))
														v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v580)), 0, 1))))
														v586 = v582 ^ v585
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))) = uint8(v586)
														v588 = int32(3)
														v589 = v549 + v588
														v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))))
														v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v588)), 0, 1))))
														v594 = v590 ^ v593
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))) = uint8(v594)
														v596 = int32(4)
														v601 = v552 - v596
														if v601 != 0 {
															v549 = v549 + v596
															v551 = v551 + v596
															v552 = v601
															continue
														} else {
															break
														}
														break
													}
												}
											}
										}
									}
								}
							} else {
								v443 = v50
								v445 = v46
								v446 = int32(8)
								if base.Ui32(v446) < base.Ui32(int32(8)) {
									v480 = v443
									v482 = v445
									v483 = v446
									v487 = v483 & int32(3)
									if v487 != 0 {
										v493 = v480
										v494 = v487
										v495 = v482
										for {
											v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))))
											v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))))
											v514 = v512 ^ v513
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))) = uint8(v514)
											v516 = int32(1)
											v517 = v493 + v516
											v519 = v495 + v516
											v521 = v494 - v516
											if v521 != 0 {
												v493 = v517
												v494 = v521
												v495 = v519
												continue
											} else {
												break
											}
											break
										}
										v525 = v517
										v527 = v519
										v528 = v483 & int32(12)
									} else {
										v525 = v480
										v527 = v482
										v528 = v483
									}
									if base.Ui32(v483-int32(1)) < base.Ui32(int32(3)) {
									} else {
										v549 = v525
										v551 = v527
										v552 = v528
										for {
											v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))))
											v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 1))))
											v570 = v568 ^ v569
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))) = uint8(v570)
											v572 = int32(1)
											v573 = v549 + v572
											v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))))
											v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v572)), 0, 1))))
											v578 = v574 ^ v577
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))) = uint8(v578)
											v580 = int32(2)
											v581 = v549 + v580
											v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))))
											v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v580)), 0, 1))))
											v586 = v582 ^ v585
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))) = uint8(v586)
											v588 = int32(3)
											v589 = v549 + v588
											v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))))
											v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v588)), 0, 1))))
											v594 = v590 ^ v593
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))) = uint8(v594)
											v596 = int32(4)
											v601 = v552 - v596
											if v601 != 0 {
												v549 = v549 + v596
												v551 = v551 + v596
												v552 = v601
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									if base.B2i32(base.Ui32(v445) < base.Ui32(v443+v446))&base.B2i32(base.Ui32(v443) < base.Ui32(v445+v446)) != 0 {
										v480 = v443
										v482 = v445
										v483 = v446
										v487 = v483 & int32(3)
										if v487 != 0 {
											v493 = v480
											v494 = v487
											v495 = v482
											for {
												v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))))
												v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))))
												v514 = v512 ^ v513
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))) = uint8(v514)
												v516 = int32(1)
												v517 = v493 + v516
												v519 = v495 + v516
												v521 = v494 - v516
												if v521 != 0 {
													v493 = v517
													v494 = v521
													v495 = v519
													continue
												} else {
													break
												}
												break
											}
											v525 = v517
											v527 = v519
											v528 = v483 & int32(12)
										} else {
											v525 = v480
											v527 = v482
											v528 = v483
										}
										if base.Ui32(v483-int32(1)) < base.Ui32(int32(3)) {
										} else {
											v549 = v525
											v551 = v527
											v552 = v528
											for {
												v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))))
												v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 1))))
												v570 = v568 ^ v569
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))) = uint8(v570)
												v572 = int32(1)
												v573 = v549 + v572
												v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))))
												v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v572)), 0, 1))))
												v578 = v574 ^ v577
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))) = uint8(v578)
												v580 = int32(2)
												v581 = v549 + v580
												v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))))
												v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v580)), 0, 1))))
												v586 = v582 ^ v585
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))) = uint8(v586)
												v588 = int32(3)
												v589 = v549 + v588
												v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))))
												v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v588)), 0, 1))))
												v594 = v590 ^ v593
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))) = uint8(v594)
												v596 = int32(4)
												v601 = v552 - v596
												if v601 != 0 {
													v549 = v549 + v596
													v551 = v551 + v596
													v552 = v601
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										v469 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 8)))
										v470 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 8))) = v469 ^ v470
										v474 = v446 & int32(8)
										if v446 == v474 {
										} else {
											v480 = v443 + v474
											v482 = v474 + v445
											v483 = v446 & int32(3)
											v487 = v483 & int32(3)
											if v487 != 0 {
												v493 = v480
												v494 = v487
												v495 = v482
												for {
													v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))))
													v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))))
													v514 = v512 ^ v513
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))) = uint8(v514)
													v516 = int32(1)
													v517 = v493 + v516
													v519 = v495 + v516
													v521 = v494 - v516
													if v521 != 0 {
														v493 = v517
														v494 = v521
														v495 = v519
														continue
													} else {
														break
													}
													break
												}
												v525 = v517
												v527 = v519
												v528 = v483 & int32(12)
											} else {
												v525 = v480
												v527 = v482
												v528 = v483
											}
											if base.Ui32(v483-int32(1)) < base.Ui32(int32(3)) {
											} else {
												v549 = v525
												v551 = v527
												v552 = v528
												for {
													v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))))
													v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 1))))
													v570 = v568 ^ v569
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 1))) = uint8(v570)
													v572 = int32(1)
													v573 = v549 + v572
													v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))))
													v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v572)), 0, 1))))
													v578 = v574 ^ v577
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 1))) = uint8(v578)
													v580 = int32(2)
													v581 = v549 + v580
													v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))))
													v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v580)), 0, 1))))
													v586 = v582 ^ v585
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))) = uint8(v586)
													v588 = int32(3)
													v589 = v549 + v588
													v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))))
													v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v588)), 0, 1))))
													v594 = v590 ^ v593
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 1))) = uint8(v594)
													v596 = int32(4)
													v601 = v552 - v596
													if v601 != 0 {
														v549 = v549 + v596
														v551 = v551 + v596
														v552 = v601
														continue
													} else {
														break
													}
													break
												}
											}
										}
									}
								}
							}
						}
						v624 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = v624
						v626 = int32(8)
						v631 = v61 - int32(1)
						if v631 != 0 {
							v50 = v50 + v626
							v51 = v51 + v626
							v61 = v631
							continue
						} else {
							break
						}
						break
					}
					v643 = v30
				}
			}
		}
	}
	return v643
}
func F_wc_DhCmpNamedKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	v9 = int32(0)
	if l0 != int32(256) {
		v50 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v50
L2:
	;
	if l1 == int32(0) {
		v50 = v9
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l3 != int32(256) {
		v50 = v9
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l5 != int32(1) {
		v50 = v9
		goto L1
	} else {
		goto L5
	}
L5:
	;
	goto L8
L6:
	;
	if v44 != 0 {
		v50 = v9
		goto L1
	} else {
		goto L15
	}
L7:
	;
	goto L6
L8:
	;
	v25 = l2
	v26 = int32(15956208)
	v27 = int32(256)
	goto L9
L9:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v31 == v32 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v44 = v31 - v32
	goto L7
L11:
	;
	v34 = int32(1)
	v39 = v27 - v34
	if v39 != 0 {
		v25 = v25 + v34
		v26 = v26 + v34
		v27 = v39
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	goto L10
L14:
	;
	v44 = int32(0)
	goto L7
L15:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	v50 = base.B2i32(v47 == int32(2))
	goto L1
}
func F_wc_EncryptedInfoGet(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	v4 = int32(-173)
	if l0 == int32(0) {
		v326 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v326
L2:
	;
	if l1 == int32(0) {
		v326 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941794, 0, 1))))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v13 == int32(0) {
		v36 = v12
		v37 = v13
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v37-v36 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	goto L4
L6:
	;
	if v12 != v13 {
		v36 = v12
		v37 = v13
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v21 = l1 + int32(1)
	v22 = int32(15941795)
	goto L8
L8:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	if v26 == int32(0) {
		v36 = v25
		v37 = v26
		goto L5
	} else {
		goto L10
	}
L9:
	;
	v36 = v25
	v37 = v26
	goto L5
L10:
	;
	v29 = int32(1)
	if v25 == v26 {
		v21 = v21 + v29
		v22 = v22 + v29
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(34359738376)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v44 != 0 {
		v326 = int32(0)
		goto L1
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941802, 0, 1))))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v53 == int32(0) {
		v76 = v52
		v77 = v53
		goto L17
	} else {
		goto L18
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(8)
	return int32(0)
L16:
	;
	if v77-v76 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L17:
	;
	goto L16
L18:
	;
	if v52 != v53 {
		v76 = v52
		v77 = v53
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v61 = l1 + int32(1)
	v62 = int32(15941803)
	goto L20
L20:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	if v66 == int32(0) {
		v76 = v65
		v77 = v66
		goto L17
	} else {
		goto L22
	}
L21:
	;
	v76 = v65
	v77 = v66
	goto L17
L22:
	;
	v69 = int32(1)
	if v65 == v66 {
		v61 = v61 + v69
		v62 = v62 + v69
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(103079215111)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v84 != 0 {
		v326 = int32(0)
		goto L1
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941815, 0, 1))))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v93 == int32(0) {
		v116 = v92
		v117 = v93
		goto L29
	} else {
		goto L30
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(8)
	return int32(0)
L28:
	;
	if v117-v116 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L29:
	;
	goto L28
L30:
	;
	if v92 != v93 {
		v116 = v92
		v117 = v93
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v101 = l1 + int32(1)
	v102 = int32(15941816)
	goto L32
L32:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	if v106 == int32(0) {
		v116 = v105
		v117 = v106
		goto L29
	} else {
		goto L34
	}
L33:
	;
	v116 = v105
	v117 = v106
	goto L29
L34:
	;
	v109 = int32(1)
	if v105 == v106 {
		v101 = v101 + v109
		v102 = v102 + v109
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(68719476738)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v124 != 0 {
		v326 = int32(0)
		goto L1
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941827, 0, 1))))
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v133 == int32(0) {
		v156 = v132
		v157 = v133
		goto L41
	} else {
		goto L42
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(16)
	return int32(0)
L40:
	;
	if v157-v156 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L41:
	;
	goto L40
L42:
	;
	if v132 != v133 {
		v156 = v132
		v157 = v133
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v141 = l1 + int32(1)
	v142 = int32(15941828)
	goto L44
L44:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
	if v146 == int32(0) {
		v156 = v145
		v157 = v146
		goto L41
	} else {
		goto L46
	}
L45:
	;
	v156 = v145
	v157 = v146
	goto L41
L46:
	;
	v149 = int32(1)
	if v145 == v146 {
		v141 = v141 + v149
		v142 = v142 + v149
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(103079215106)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v164 != 0 {
		v326 = int32(0)
		goto L1
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941839, 0, 1))))
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v173 == int32(0) {
		v196 = v172
		v197 = v173
		goto L53
	} else {
		goto L54
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(16)
	return int32(0)
L52:
	;
	if v197-v196 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L53:
	;
	goto L52
L54:
	;
	if v172 != v173 {
		v196 = v172
		v197 = v173
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v181 = l1 + int32(1)
	v182 = int32(15941840)
	goto L56
L56:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	if v186 == int32(0) {
		v196 = v185
		v197 = v186
		goto L53
	} else {
		goto L58
	}
L57:
	;
	v196 = v185
	v197 = v186
	goto L53
L58:
	;
	v189 = int32(1)
	if v185 == v186 {
		v181 = v181 + v189
		v182 = v182 + v189
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(137438953474)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v204 != 0 {
		v326 = int32(0)
		goto L1
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941851, 0, 1))))
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v213 == int32(0) {
		v236 = v212
		v237 = v213
		goto L65
	} else {
		goto L66
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(16)
	return int32(0)
L64:
	;
	if v237-v236 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L65:
	;
	goto L64
L66:
	;
	if v212 != v213 {
		v236 = v212
		v237 = v213
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v221 = l1 + int32(1)
	v222 = int32(15941852)
	goto L68
L68:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))))
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
	if v226 == int32(0) {
		v236 = v225
		v237 = v226
		goto L65
	} else {
		goto L70
	}
L69:
	;
	v236 = v225
	v237 = v226
	goto L65
L70:
	;
	v229 = int32(1)
	if v225 == v226 {
		v221 = v221 + v229
		v222 = v222 + v229
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(68719476740)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v244 != 0 {
		v326 = int32(0)
		goto L1
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941863, 0, 1))))
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v253 == int32(0) {
		v276 = v252
		v277 = v253
		goto L77
	} else {
		goto L78
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(16)
	return int32(0)
L76:
	;
	if v277-v276 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L77:
	;
	goto L76
L78:
	;
	if v252 != v253 {
		v276 = v252
		v277 = v253
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v261 = l1 + int32(1)
	v262 = int32(15941864)
	goto L80
L80:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))))
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))))
	if v266 == int32(0) {
		v276 = v265
		v277 = v266
		goto L77
	} else {
		goto L82
	}
L81:
	;
	v276 = v265
	v277 = v266
	goto L77
L82:
	;
	v269 = int32(1)
	if v265 == v266 {
		v261 = v261 + v269
		v262 = v262 + v269
		goto L80
	} else {
		goto L83
	}
L83:
	;
	goto L81
L84:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(103079215108)
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v284 != 0 {
		v326 = int32(0)
		goto L1
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15941875, 0, 1))))
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v294 == int32(0) {
		v317 = v293
		v318 = v294
		goto L89
	} else {
		goto L90
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(16)
	return int32(0)
L88:
	;
	if v318-v317 != 0 {
		v326 = int32(-174)
		goto L1
	} else {
		goto L96
	}
L89:
	;
	goto L88
L90:
	;
	if v293 != v294 {
		v317 = v293
		v318 = v294
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v302 = l1 + int32(1)
	v303 = int32(15941876)
	goto L92
L92:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))))
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 1))))
	if v307 == int32(0) {
		v317 = v306
		v318 = v307
		goto L89
	} else {
		goto L94
	}
L93:
	;
	v317 = v306
	v318 = v307
	goto L89
L94:
	;
	v310 = int32(1)
	if v306 == v307 {
		v302 = v302 + v310
		v303 = v303 + v310
		goto L92
	} else {
		goto L95
	}
L95:
	;
	goto L93
L96:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = int64(137438953476)
	v322 = int32(0)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v323 != 0 {
		v326 = v322
		goto L1
	} else {
		goto L97
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(16)
	v326 = v322
	goto L1
}
func F_wc_GenerateSeed(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int64
	_ = v48
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v56 int64
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int64
	_ = v95
	var v96 int64
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v112 int64
	_ = v112
	var v116 int64
	_ = v116
	var v121 int64
	_ = v121
	var v127 int32
	_ = v127
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	v4 = int32(0)
	if l0 == v4 {
		return int32(-173)
	} else {
		v13 = F___wrap_open(m, int32(8571381), int32(67108864), int32(0))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13
			if v13 != int32(-1) {
				v30 = v13
				if l2 == int32(0) {
					v146 = v4
				} else {
					v39 = m.G0
					v41 = v39 - int32(16)
					m.G0 = v41
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v44 != 0 {
						v46 = F___clock_gettime(m, int32(1), v41)
						mBase = m.M
						v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
						v51 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))))
						if v46 != 0 {
							v53 = int64(0)
						} else {
							v53 = v48*int64(-1000000000) - v51
						}
						v56 = v53
					} else {
						v56 = int64(0)
					}
					v57 = m.G0
					v59 = v57 - int32(16)
					m.G0 = v59
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4))) = l1
					v68 = F___wasi_fd_read(m, v30, v59+int32(8), int32(1), v59+int32(4))
					mBase = m.M
					if v68 != 0 {
						v69 = m.G1
						if v68 == int32(76) {
							v73 = int32(8)
						} else {
							v73 = v68
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v73
						v77 = int32(-1)
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
						v77 = v76
					}
					m.G0 = v59 + int32(16)
					v81 = m.G1
					if v77 < int32(0) {
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v85 == int32(0) {
						} else {
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(344))), 0, 4)))
							if v90 != 0 {
							} else {
								v91 = m.G1
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
								v94 = F___clock_gettime(m, int32(1), v41)
								mBase = m.M
								v95 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))))
								v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
								v98 = F___pthread_mutex_lock(m, int32(18774108))
								mBase = m.M
								if base.Ui32(int32(4095)) < base.Ui32(v30) {
								} else {
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30<<(uint(int32(2))%32))), 18873792, 4)))
									if v103 < int32(0) {
									} else {
										v107 = v103 * int32(440)
										v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 18831936, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 18831936, 8))) = v108 + base.I64_extend_i32_u(v77)
										v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 18831952, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 18831952, 8))) = v112 + int64(1)
										v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 18831968, 8)))
										if v94 != 0 {
											v121 = int64(0)
										} else {
											v121 = v96*int64(1000000000) + v95
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 18831968, 8))) = v116 + (v121 + v56)
									}
								}
								v127 = F___pthread_mutex_unlock(m, int32(18774108))
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = v92
							}
						}
					}
					m.G0 = v41 + int32(16)
					if v77 == int32(-1) {
						v146 = int32(-102)
					} else {
						if l2 != v77 {
							v144 = int32(-105)
						} else {
							v144 = int32(0)
						}
						v146 = v144
					}
				}
				v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v148 = F___wrap_close(m, v147)
				mBase = m.M
				return v146
			} else {
				v23 = F___wrap_open(m, int32(8571394), int32(67108864), int32(0))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23
					if v23 != int32(-1) {
						v30 = v23
						if l2 == int32(0) {
							v146 = v4
						} else {
							v39 = m.G0
							v41 = v39 - int32(16)
							m.G0 = v41
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v44 != 0 {
								v46 = F___clock_gettime(m, int32(1), v41)
								mBase = m.M
								v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
								v51 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))))
								if v46 != 0 {
									v53 = int64(0)
								} else {
									v53 = v48*int64(-1000000000) - v51
								}
								v56 = v53
							} else {
								v56 = int64(0)
							}
							v57 = m.G0
							v59 = v57 - int32(16)
							m.G0 = v59
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 12, 4))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4))) = l1
							v68 = F___wasi_fd_read(m, v30, v59+int32(8), int32(1), v59+int32(4))
							mBase = m.M
							if v68 != 0 {
								v69 = m.G1
								if v68 == int32(76) {
									v73 = int32(8)
								} else {
									v73 = v68
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v73
								v77 = int32(-1)
							} else {
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
								v77 = v76
							}
							m.G0 = v59 + int32(16)
							v81 = m.G1
							if v77 < int32(0) {
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v85 == int32(0) {
								} else {
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(344))), 0, 4)))
									if v90 != 0 {
									} else {
										v91 = m.G1
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
										v94 = F___clock_gettime(m, int32(1), v41)
										mBase = m.M
										v95 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))))
										v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
										v98 = F___pthread_mutex_lock(m, int32(18774108))
										mBase = m.M
										if base.Ui32(int32(4095)) < base.Ui32(v30) {
										} else {
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30<<(uint(int32(2))%32))), 18873792, 4)))
											if v103 < int32(0) {
											} else {
												v107 = v103 * int32(440)
												v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 18831936, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 18831936, 8))) = v108 + base.I64_extend_i32_u(v77)
												v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 18831952, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 18831952, 8))) = v112 + int64(1)
												v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 18831968, 8)))
												if v94 != 0 {
													v121 = int64(0)
												} else {
													v121 = v96*int64(1000000000) + v95
												}
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 18831968, 8))) = v116 + (v121 + v56)
											}
										}
										v127 = F___pthread_mutex_unlock(m, int32(18774108))
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = v92
									}
								}
							}
							m.G0 = v41 + int32(16)
							if v77 == int32(-1) {
								v146 = int32(-102)
							} else {
								if l2 != v77 {
									v144 = int32(-105)
								} else {
									v144 = int32(0)
								}
								v146 = v144
							}
						}
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v148 = F___wrap_close(m, v147)
						mBase = m.M
						return v146
					} else {
						return int32(-101)
					}
				}
			}
		}
	}
}
func F_wc_GetCTC_HashOID(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	if base.Ui32(l0-int32(1)) < base.Ui32(int32(20)) {
		v7 = l0
	} else {
		v7 = int32(0)
	}
	v11 = v7 - int32(1)
	if base.Ui32(v11) <= base.Ui32(int32(19)) {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11<<(uint(int32(2))%32)+int32(15990224))), 0, 4)))
		v19 = v18
	} else {
		v19 = int32(-173)
	}
	v20 = int32(0)
	if v20 < v19 {
		v23 = v19
	} else {
		v23 = v20
	}
	return v23
}
func F_wc_GetKeyOID(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v381 int32
	_ = v381
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v439 int32
	_ = v439
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	v7 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v7
	v16 = int32(-173)
	if l0 == v7 {
		v550 = v16
		m.G0 = v12 + int32(16)
		return v550
	} else {
		if l4 == int32(0) {
			v550 = v16
			m.G0 = v12 + int32(16)
			return v550
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
			v24 = F_wolfSSL_Malloc(m, int32(16508))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v24 == int32(0) {
					v550 = int32(-125)
					m.G0 = v12 + int32(16)
					return v550
				} else {
					if v24 == int32(0) {
						v72 = int32(-173)
					} else {
						v36 = int32(0)
						base.MemoryFill(m, v24, v36, int32(16508))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16480, 4))) = l5
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16488, 4))) = int32(-1)
						v43 = v24 + int32(2060)
						v48 = F_sp_init_multi(m, v24, v43, v36, v36, v36, v36)
						mBase = m.M
						if v48 != 0 {
							v67 = v48
						} else {
							v49 = int32(0)
							v62 = F_sp_init_multi(m, v24+int32(4120), v24+int32(6180), v24+int32(8240), v24+int32(10300), v24+int32(12360), v24+int32(14420))
							mBase = m.M
							if v62 == v49 {
								v67 = v49
							} else {
								F_sp_clear(m, v24)
								mBase = m.M
								F_sp_clear(m, v43)
								mBase = m.M
								v67 = v62
							}
						}
						v72 = v67
					}
					if v72 == int32(0) {
						v76 = v12 + int32(12)
						v79 = m.G0
						v81 = v79 - int32(304)
						m.G0 = v81
						v83 = int32(255)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 15, 1))) = uint8(v83)
						if l0 == int32(0) {
							v166 = int32(0)
							base.MemoryFill(m, v81+int32(16), v166, int32(280))
							v173 = int32(-173)
							v174 = base.B2i32(v24 != v166)
							v175 = int32(1)
						} else {
							if v76 == int32(0) {
								v166 = int32(0)
								base.MemoryFill(m, v81+int32(16), v166, int32(280))
								v173 = int32(-173)
								v174 = base.B2i32(v24 != v166)
								v175 = int32(1)
							} else {
								if v24 == int32(0) {
									v166 = int32(0)
									base.MemoryFill(m, v81+int32(16), v166, int32(280))
									v173 = int32(-173)
									v174 = base.B2i32(v24 != v166)
									v175 = int32(1)
								} else {
									v93 = int32(0)
									v94 = F_ToTraditionalInline_ex2(m, l0, v76, l1, v81+int32(8), v93)
									mBase = m.M
									base.MemoryFill(m, v81+int32(16), v93, int32(280))
									v100 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 1))) = uint8(v100)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 52, 4))) = v81 + int32(15)
									if v24 != 0 {
										v105 = int32(8)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 96, 1))) = uint8(v105)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 124, 1))) = uint8(v105)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 152, 1))) = uint8(v105)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 180, 1))) = uint8(v105)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 208, 1))) = uint8(v105)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 236, 1))) = uint8(v105)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 264, 1))) = uint8(v105)
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 80, 4))) = v24 + v120
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536612, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 108, 4))) = v24 + v124
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536616, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 136, 4))) = v24 + v128
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536620, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 164, 4))) = v24 + v132
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536624, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 192, 4))) = v24 + v136
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536628, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 220, 4))) = v24 + v140
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 292, 1))) = uint8(v105)
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536632, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 248, 4))) = v24 + v146
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536636, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 276, 4))) = v24 + v150
									} else {
									}
									v159 = int32(1)
									v160 = F_GetASN_Items(m, int32(15942032), v81+int32(16), int32(10), v159, l0, v76, l1)
									mBase = m.M
									v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 15, 1))))
									v173 = v160
									v174 = base.B2i32(v24 != int32(0))
									v175 = base.B2i32(base.Ui32(v159) < base.Ui32(v161))
								}
							}
						}
						if v175&int32(1) != 0 {
							v179 = int32(-140)
						} else {
							v179 = v173
						}
						if v173 != 0 {
							v180 = v173
						} else {
							v180 = v179
						}
						if v174 == int32(0) {
							if v180 != 0 {
							} else {
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 76, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v186
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 100, 4)))
								v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v188-v186))), 0, 1))))
								if v191 != 0 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v186 - int32(1)
								}
							}
						} else {
							if v180 != 0 {
								if v180 != 0 {
								} else {
									v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 76, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v186
									v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 100, 4)))
									v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+(v188-v186))), 0, 1))))
									if v191 != 0 {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v186 - int32(1)
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16488, 4))) = int32(1)
							}
						}
						m.G0 = v81 + int32(304)
						if v180 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2025223203)
						} else {
						}
						v204 = F_wc_FreeRsaKey(m, v24)
						mBase = m.M
						v205 = m.ExcPending
						if v205 != 0 {
							return int32(0)
						} else {
							F_wolfSSL_Free(m, v24)
							mBase = m.M
							v207 = m.ExcPending
							if v207 != 0 {
								return int32(0)
							} else {
								v208 = int32(1)
								v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								if v209 != 0 {
									v550 = v208
									m.G0 = v12 + int32(16)
									return v550
								} else {
									v211 = F_wolfSSL_Malloc(m, int32(8272))
									mBase = m.M
									v212 = m.ExcPending
									if v212 != 0 {
										return int32(0)
									} else {
										if v211 == int32(0) {
											v550 = int32(-125)
											m.G0 = v12 + int32(16)
											return v550
										} else {
											v216 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v216
											if v211 == v216 {
												v239 = int32(-173)
											} else {
												v222 = int32(0)
												base.MemoryFill(m, v211, v222, int32(8272))
												v235 = F_sp_init_multi(m, v211+int32(6208), v211+int32(24), v211+int32(2084), v211+int32(4144), v222, v222)
												mBase = m.M
												if v235 != 0 {
													v239 = int32(-125)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 20, 4))) = l5
													v239 = int32(0)
												}
											}
											if v239 == int32(0) {
												v243 = v12 + int32(12)
												v244 = int32(0)
												v247 = m.G0
												v249 = v247 - int32(256)
												m.G0 = v249
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 15, 1))) = uint8(v244)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4))) = v244
												v270 = F_ToTraditionalInline_ex2(m, l0, v243, l1, v249+int32(8), v249+int32(4))
												mBase = m.M
												if v244 <= v270 {
													v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
													v274 = int32(0)
													v276 = F_wc_ecc_get_oid(m, v273, v274, v274)
													mBase = m.M
													v277 = v276
												} else {
													v277 = v244
												}
												if base.B2i32(l0 != v244)&base.B2i32(v243 != v244)&base.B2i32(v211 != v244)&base.B2i32(l1 != v244) == int32(0) {
													v328 = int32(-173)
												} else {
													v282 = v249 + int32(16)
													base.MemoryFill(m, v282, int32(0), int32(224))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 144, 4))) = int32(3)
													v288 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 68, 1))) = uint8(v288)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 52, 4))) = v249 + int32(15)
													v298 = F_GetASN_Items(m, int32(15942176), v282, int32(8), v288, l0, v243, l1)
													mBase = m.M
													v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 15, 1))))
													if v300 != v288 {
														v303 = int32(-140)
													} else {
														v303 = v298
													}
													if v298 != 0 {
														v304 = v298
													} else {
														v304 = v303
													}
													if v304 != 0 {
														if v304 != 0 {
															v328 = v304
														} else {
															v322 = v277
															v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 80, 4)))
															v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 84, 4)))
															v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 220, 4)))
															v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 224, 4)))
															v327 = F_wc_ecc_import_private_key_ex(m, v323, v324, v325, v326, v211, v322)
															mBase = m.M
															v328 = v327
														}
													} else {
														v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 125, 1))))
														if v305 == int32(0) {
															if v304 != 0 {
																v328 = v304
															} else {
																v322 = v277
																v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 80, 4)))
																v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 84, 4)))
																v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 220, 4)))
																v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 224, 4)))
																v327 = F_wc_ecc_import_private_key_ex(m, v323, v324, v325, v326, v211, v322)
																mBase = m.M
																v328 = v327
															}
														} else {
															v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 153, 1))))
															if v308 == int32(0) {
																v328 = int32(-140)
															} else {
																v312 = int32(-172)
																v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 148, 4)))
																v314 = int32(0)
																v317 = F_wc_ecc_get_oid(m, v313, v314, v249+int32(252))
																mBase = m.M
																if v317 < v314 {
																	v328 = v312
																} else {
																	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 252, 4)))
																	if v320 != 0 {
																		v322 = v317
																		v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 80, 4)))
																		v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 84, 4)))
																		v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 220, 4)))
																		v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 224, 4)))
																		v327 = F_wc_ecc_import_private_key_ex(m, v323, v324, v325, v326, v211, v322)
																		mBase = m.M
																		v328 = v327
																	} else {
																		v328 = v312
																	}
																}
															}
														}
													}
												}
												m.G0 = v249 + int32(256)
												if v328 != 0 {
													if v211 != 0 {
														F_sp_clear(m, v211+int32(24))
														mBase = m.M
														F_sp_clear(m, v211+int32(2084))
														mBase = m.M
														F_sp_clear(m, v211+int32(4144))
														mBase = m.M
														F_sp_forcezero(m, v211+int32(6208))
														mBase = m.M
													} else {
													}
													F_wolfSSL_Free(m, v211)
													mBase = m.M
													v397 = m.ExcPending
													if v397 != 0 {
														return int32(0)
													} else {
														v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
														if v398 != 0 {
															v550 = v208
															m.G0 = v12 + int32(16)
															return v550
														} else {
															v401 = F_wolfSSL_Malloc(m, int32(104))
															mBase = m.M
															v402 = m.ExcPending
															if v402 != 0 {
																return int32(0)
															} else {
																if v401 == int32(0) {
																	v550 = int32(-125)
																	m.G0 = v12 + int32(16)
																	return v550
																} else {
																	v405 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v405
																	if v401 == v405 {
																		v416 = int32(-173)
																	} else {
																		v411 = int32(0)
																		base.MemoryFill(m, v401, v411, int32(100))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 100, 4))) = l5
																		v416 = v411
																	}
																	if v416 == int32(0) {
																		v420 = v12 + int32(12)
																		v424 = m.G0
																		v426 = v424 - int32(144)
																		m.G0 = v426
																		v428 = int32(-173)
																		if l0 == int32(0) {
																			v502 = v428
																		} else {
																			if v420 == int32(0) {
																				v502 = v428
																			} else {
																				if v401 == int32(0) {
																					v502 = v428
																				} else {
																					if l1 == int32(0) {
																						v502 = v428
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 140, 4))) = int32(2140104148)
																						v439 = int32(0)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 136, 4))) = v439
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 132, 4))) = v439
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 128, 4))) = v439
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 124, 4))) = v439
																						v459 = F_DecodeAsymKey_Assign(m, l0, v420, l1, v439, v439, v426+int32(136), v426+int32(128), v426+int32(132), v426+int32(124), v426+int32(140))
																						mBase = m.M
																						if v459 != 0 {
																							v502 = v459
																						} else {
																							v460 = int32(32)
																							v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 128, 4)))
																							v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 124, 4)))
																							v467 = base.B2i32(base.Ui32(v461) < base.Ui32(int32(33))) & base.B2i32(base.Ui32(v464) < base.Ui32(int32(66)))
																							if v467 == int32(0) {
																								v478 = v460
																								v479 = v467
																							} else {
																								v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 136, 4)))
																								if v470 == int32(0) {
																									v478 = v460
																									v479 = v467
																								} else {
																									if v461 != 0 {
																										base.MemoryCopy(m, v426+int32(80), v470, v461)
																									} else {
																									}
																									v478 = v461
																									v479 = int32(1)
																								}
																							}
																							if v479 == int32(0) {
																							} else {
																								v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 132, 4)))
																								if v482 == int32(0) {
																								} else {
																									if v464 == int32(0) {
																									} else {
																										base.MemoryCopy(m, v426, v482, v464)
																									}
																								}
																							}
																							if v479 != 0 {
																								if v467 != 0 {
																									if v464 != 0 {
																										v495 = v464
																										v498 = F_wc_ed25519_import_private_key(m, v426+int32(80), v478, v426, v495, v401)
																										mBase = m.M
																										v502 = v498
																									} else {
																										v494 = F_wc_ed25519_import_private_only(m, v426+int32(80), v478, v401)
																										mBase = m.M
																										v502 = v494
																									}
																								} else {
																									v502 = int32(-132)
																								}
																							} else {
																								if v467 != 0 {
																									v495 = int32(65)
																									v498 = F_wc_ed25519_import_private_key(m, v426+int32(80), v478, v426, v495, v401)
																									mBase = m.M
																									v502 = v498
																								} else {
																									v502 = int32(-132)
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																		m.G0 = v426 + int32(144)
																		if v502 == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2140104148)
																		} else {
																		}
																		if v401 != 0 {
																			v513 = base.AtomicFence(m)
																			v515 = v401 & int32(3)
																			if v515 == int32(0) {
																				base.MemoryFill(m, v401, int32(0), int32(104))
																			} else {
																				v522 = int32(4) - v515
																				if v522 != 0 {
																					base.MemoryFill(m, v401, int32(0), v522)
																				} else {
																				}
																				v525 = v401 + v522
																				v526 = int32(0)
																				base.MemoryFill(m, v525, v526, int32(100))
																				if v515 == v526 {
																				} else {
																					if v515 == int32(0) {
																					} else {
																						base.MemoryFill(m, v525+int32(100), int32(0), v515)
																					}
																				}
																			}
																			v539 = base.AtomicFence(m)
																		} else {
																		}
																	} else {
																	}
																	F_wolfSSL_Free(m, v401)
																	mBase = m.M
																	v544 = m.ExcPending
																	if v544 != 0 {
																		return int32(0)
																	} else {
																		v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																		if v547 != 0 {
																			v548 = int32(1)
																		} else {
																			v548 = int32(-173)
																		}
																		v550 = v548
																		m.G0 = v12 + int32(16)
																		return v550
																	}
																}
															}
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(826901527)
													v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 16, 4)))
													v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 44, 4)))
													if v336 <= int32(2131000839) {
														if v336 == int32(0) {
															v364 = int32(-173)
														} else {
															if v336 != int32(1229554967) {
																if v336 != int32(1246332183) {
																	v364 = int32(-174)
																} else {
																	v357 = int32(18537492)
																	if l3 != 0 {
																		v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 40, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v358
																	} else {
																	}
																	if l2 != 0 {
																		v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 36, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v360
																	} else {
																	}
																	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
																	v364 = v362
																}
															} else {
																v357 = int32(18537544)
																if l3 != 0 {
																	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 40, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v358
																} else {
																}
																if l2 != 0 {
																	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 36, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v360
																} else {
																}
																v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
																v364 = v362
															}
														}
													} else {
														switch v336 - int32(2131000840) {
														case 0:
															v357 = int32(18537648)
															if l3 != 0 {
																v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 40, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v358
															} else {
															}
															if l2 != 0 {
																v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 36, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v360
															} else {
															}
															v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
															v364 = v362
														case 1:
															v357 = int32(18537596)
															if l3 != 0 {
																v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 40, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v358
															} else {
															}
															if l2 != 0 {
																v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 36, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v360
															} else {
															}
															v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
															v364 = v362
														case 2:
															v357 = int32(18537440)
															if l3 != 0 {
																v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 40, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v358
															} else {
															}
															if l2 != 0 {
																v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 36, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v360
															} else {
															}
															v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
															v364 = v362
														default:
															v364 = int32(-174)
														}
													}
													if int32(0) <= v364 {
														if v211 != 0 {
															F_sp_clear(m, v211+int32(24))
															mBase = m.M
															F_sp_clear(m, v211+int32(2084))
															mBase = m.M
															F_sp_clear(m, v211+int32(4144))
															mBase = m.M
															F_sp_forcezero(m, v211+int32(6208))
															mBase = m.M
														} else {
														}
														F_wolfSSL_Free(m, v211)
														mBase = m.M
														v397 = m.ExcPending
														if v397 != 0 {
															return int32(0)
														} else {
															v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
															if v398 != 0 {
																v550 = v208
																m.G0 = v12 + int32(16)
																return v550
															} else {
																v401 = F_wolfSSL_Malloc(m, int32(104))
																mBase = m.M
																v402 = m.ExcPending
																if v402 != 0 {
																	return int32(0)
																} else {
																	if v401 == int32(0) {
																		v550 = int32(-125)
																		m.G0 = v12 + int32(16)
																		return v550
																	} else {
																		v405 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v405
																		if v401 == v405 {
																			v416 = int32(-173)
																		} else {
																			v411 = int32(0)
																			base.MemoryFill(m, v401, v411, int32(100))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 100, 4))) = l5
																			v416 = v411
																		}
																		if v416 == int32(0) {
																			v420 = v12 + int32(12)
																			v424 = m.G0
																			v426 = v424 - int32(144)
																			m.G0 = v426
																			v428 = int32(-173)
																			if l0 == int32(0) {
																				v502 = v428
																			} else {
																				if v420 == int32(0) {
																					v502 = v428
																				} else {
																					if v401 == int32(0) {
																						v502 = v428
																					} else {
																						if l1 == int32(0) {
																							v502 = v428
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 140, 4))) = int32(2140104148)
																							v439 = int32(0)
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 136, 4))) = v439
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 132, 4))) = v439
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 128, 4))) = v439
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 124, 4))) = v439
																							v459 = F_DecodeAsymKey_Assign(m, l0, v420, l1, v439, v439, v426+int32(136), v426+int32(128), v426+int32(132), v426+int32(124), v426+int32(140))
																							mBase = m.M
																							if v459 != 0 {
																								v502 = v459
																							} else {
																								v460 = int32(32)
																								v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 128, 4)))
																								v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 124, 4)))
																								v467 = base.B2i32(base.Ui32(v461) < base.Ui32(int32(33))) & base.B2i32(base.Ui32(v464) < base.Ui32(int32(66)))
																								if v467 == int32(0) {
																									v478 = v460
																									v479 = v467
																								} else {
																									v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 136, 4)))
																									if v470 == int32(0) {
																										v478 = v460
																										v479 = v467
																									} else {
																										if v461 != 0 {
																											base.MemoryCopy(m, v426+int32(80), v470, v461)
																										} else {
																										}
																										v478 = v461
																										v479 = int32(1)
																									}
																								}
																								if v479 == int32(0) {
																								} else {
																									v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 132, 4)))
																									if v482 == int32(0) {
																									} else {
																										if v464 == int32(0) {
																										} else {
																											base.MemoryCopy(m, v426, v482, v464)
																										}
																									}
																								}
																								if v479 != 0 {
																									if v467 != 0 {
																										if v464 != 0 {
																											v495 = v464
																											v498 = F_wc_ed25519_import_private_key(m, v426+int32(80), v478, v426, v495, v401)
																											mBase = m.M
																											v502 = v498
																										} else {
																											v494 = F_wc_ed25519_import_private_only(m, v426+int32(80), v478, v401)
																											mBase = m.M
																											v502 = v494
																										}
																									} else {
																										v502 = int32(-132)
																									}
																								} else {
																									if v467 != 0 {
																										v495 = int32(65)
																										v498 = F_wc_ed25519_import_private_key(m, v426+int32(80), v478, v426, v495, v401)
																										mBase = m.M
																										v502 = v498
																									} else {
																										v502 = int32(-132)
																									}
																								}
																							}
																						}
																					}
																				}
																			}
																			m.G0 = v426 + int32(144)
																			if v502 == int32(0) {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2140104148)
																			} else {
																			}
																			if v401 != 0 {
																				v513 = base.AtomicFence(m)
																				v515 = v401 & int32(3)
																				if v515 == int32(0) {
																					base.MemoryFill(m, v401, int32(0), int32(104))
																				} else {
																					v522 = int32(4) - v515
																					if v522 != 0 {
																						base.MemoryFill(m, v401, int32(0), v522)
																					} else {
																					}
																					v525 = v401 + v522
																					v526 = int32(0)
																					base.MemoryFill(m, v525, v526, int32(100))
																					if v515 == v526 {
																					} else {
																						if v515 == int32(0) {
																						} else {
																							base.MemoryFill(m, v525+int32(100), int32(0), v515)
																						}
																					}
																				}
																				v539 = base.AtomicFence(m)
																			} else {
																			}
																		} else {
																		}
																		F_wolfSSL_Free(m, v401)
																		mBase = m.M
																		v544 = m.ExcPending
																		if v544 != 0 {
																			return int32(0)
																		} else {
																			v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																			if v547 != 0 {
																				v548 = int32(1)
																			} else {
																				v548 = int32(-173)
																			}
																			v550 = v548
																			m.G0 = v12 + int32(16)
																			return v550
																		}
																	}
																}
															}
														}
													} else {
														if v211 != 0 {
															F_sp_clear(m, v211+int32(24))
															mBase = m.M
															F_sp_clear(m, v211+int32(2084))
															mBase = m.M
															F_sp_clear(m, v211+int32(4144))
															mBase = m.M
															F_sp_forcezero(m, v211+int32(6208))
															mBase = m.M
														} else {
														}
														F_wolfSSL_Free(m, v211)
														mBase = m.M
														v381 = m.ExcPending
														if v381 != 0 {
															return int32(0)
														} else {
															v550 = int32(-173)
															m.G0 = v12 + int32(16)
															return v550
														}
													}
												}
											} else {
												F_wolfSSL_Free(m, v211)
												mBase = m.M
												v397 = m.ExcPending
												if v397 != 0 {
													return int32(0)
												} else {
													v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
													if v398 != 0 {
														v550 = v208
														m.G0 = v12 + int32(16)
														return v550
													} else {
														v401 = F_wolfSSL_Malloc(m, int32(104))
														mBase = m.M
														v402 = m.ExcPending
														if v402 != 0 {
															return int32(0)
														} else {
															if v401 == int32(0) {
																v550 = int32(-125)
																m.G0 = v12 + int32(16)
																return v550
															} else {
																v405 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v405
																if v401 == v405 {
																	v416 = int32(-173)
																} else {
																	v411 = int32(0)
																	base.MemoryFill(m, v401, v411, int32(100))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 100, 4))) = l5
																	v416 = v411
																}
																if v416 == int32(0) {
																	v420 = v12 + int32(12)
																	v424 = m.G0
																	v426 = v424 - int32(144)
																	m.G0 = v426
																	v428 = int32(-173)
																	if l0 == int32(0) {
																		v502 = v428
																	} else {
																		if v420 == int32(0) {
																			v502 = v428
																		} else {
																			if v401 == int32(0) {
																				v502 = v428
																			} else {
																				if l1 == int32(0) {
																					v502 = v428
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 140, 4))) = int32(2140104148)
																					v439 = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 136, 4))) = v439
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 132, 4))) = v439
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 128, 4))) = v439
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 124, 4))) = v439
																					v459 = F_DecodeAsymKey_Assign(m, l0, v420, l1, v439, v439, v426+int32(136), v426+int32(128), v426+int32(132), v426+int32(124), v426+int32(140))
																					mBase = m.M
																					if v459 != 0 {
																						v502 = v459
																					} else {
																						v460 = int32(32)
																						v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 128, 4)))
																						v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 124, 4)))
																						v467 = base.B2i32(base.Ui32(v461) < base.Ui32(int32(33))) & base.B2i32(base.Ui32(v464) < base.Ui32(int32(66)))
																						if v467 == int32(0) {
																							v478 = v460
																							v479 = v467
																						} else {
																							v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 136, 4)))
																							if v470 == int32(0) {
																								v478 = v460
																								v479 = v467
																							} else {
																								if v461 != 0 {
																									base.MemoryCopy(m, v426+int32(80), v470, v461)
																								} else {
																								}
																								v478 = v461
																								v479 = int32(1)
																							}
																						}
																						if v479 == int32(0) {
																						} else {
																							v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 132, 4)))
																							if v482 == int32(0) {
																							} else {
																								if v464 == int32(0) {
																								} else {
																									base.MemoryCopy(m, v426, v482, v464)
																								}
																							}
																						}
																						if v479 != 0 {
																							if v467 != 0 {
																								if v464 != 0 {
																									v495 = v464
																									v498 = F_wc_ed25519_import_private_key(m, v426+int32(80), v478, v426, v495, v401)
																									mBase = m.M
																									v502 = v498
																								} else {
																									v494 = F_wc_ed25519_import_private_only(m, v426+int32(80), v478, v401)
																									mBase = m.M
																									v502 = v494
																								}
																							} else {
																								v502 = int32(-132)
																							}
																						} else {
																							if v467 != 0 {
																								v495 = int32(65)
																								v498 = F_wc_ed25519_import_private_key(m, v426+int32(80), v478, v426, v495, v401)
																								mBase = m.M
																								v502 = v498
																							} else {
																								v502 = int32(-132)
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																	m.G0 = v426 + int32(144)
																	if v502 == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2140104148)
																	} else {
																	}
																	if v401 != 0 {
																		v513 = base.AtomicFence(m)
																		v515 = v401 & int32(3)
																		if v515 == int32(0) {
																			base.MemoryFill(m, v401, int32(0), int32(104))
																		} else {
																			v522 = int32(4) - v515
																			if v522 != 0 {
																				base.MemoryFill(m, v401, int32(0), v522)
																			} else {
																			}
																			v525 = v401 + v522
																			v526 = int32(0)
																			base.MemoryFill(m, v525, v526, int32(100))
																			if v515 == v526 {
																			} else {
																				if v515 == int32(0) {
																				} else {
																					base.MemoryFill(m, v525+int32(100), int32(0), v515)
																				}
																			}
																		}
																		v539 = base.AtomicFence(m)
																	} else {
																	}
																} else {
																}
																F_wolfSSL_Free(m, v401)
																mBase = m.M
																v544 = m.ExcPending
																if v544 != 0 {
																	return int32(0)
																} else {
																	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																	if v547 != 0 {
																		v548 = int32(1)
																	} else {
																		v548 = int32(-173)
																	}
																	v550 = v548
																	m.G0 = v12 + int32(16)
																	return v550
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
					} else {
						F_wolfSSL_Free(m, v24)
						mBase = m.M
						v207 = m.ExcPending
						if v207 != 0 {
							return int32(0)
						} else {
							v208 = int32(1)
							v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							if v209 != 0 {
								v550 = v208
								m.G0 = v12 + int32(16)
								return v550
							} else {
								v211 = F_wolfSSL_Malloc(m, int32(8272))
								mBase = m.M
								v212 = m.ExcPending
								if v212 != 0 {
									return int32(0)
								} else {
									if v211 == int32(0) {
										v550 = int32(-125)
										m.G0 = v12 + int32(16)
										return v550
									} else {
										v216 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v216
										if v211 == v216 {
											v239 = int32(-173)
										} else {
											v222 = int32(0)
											base.MemoryFill(m, v211, v222, int32(8272))
											v235 = F_sp_init_multi(m, v211+int32(6208), v211+int32(24), v211+int32(2084), v211+int32(4144), v222, v222)
											mBase = m.M
											if v235 != 0 {
												v239 = int32(-125)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 20, 4))) = l5
												v239 = int32(0)
											}
										}
										if v239 == int32(0) {
											v243 = v12 + int32(12)
											v244 = int32(0)
											v247 = m.G0
											v249 = v247 - int32(256)
											m.G0 = v249
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 15, 1))) = uint8(v244)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4))) = v244
											v270 = F_ToTraditionalInline_ex2(m, l0, v243, l1, v249+int32(8), v249+int32(4))
											mBase = m.M
											if v244 <= v270 {
												v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
												v274 = int32(0)
												v276 = F_wc_ecc_get_oid(m, v273, v274, v274)
												mBase = m.M
												v277 = v276
											} else {
												v277 = v244
											}
											if base.B2i32(l0 != v244)&base.B2i32(v243 != v244)&base.B2i32(v211 != v244)&base.B2i32(l1 != v244) == int32(0) {
												v328 = int32(-173)
											} else {
												v282 = v249 + int32(16)
												base.MemoryFill(m, v282, int32(0), int32(224))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 144, 4))) = int32(3)
												v288 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 68, 1))) = uint8(v288)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 52, 4))) = v249 + int32(15)
												v298 = F_GetASN_Items(m, int32(15942176), v282, int32(8), v288, l0, v243, l1)
												mBase = m.M
												v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 15, 1))))
												if v300 != v288 {
													v303 = int32(-140)
												} else {
													v303 = v298
												}
												if v298 != 0 {
													v304 = v298
												} else {
													v304 = v303
												}
												if v304 != 0 {
													if v304 != 0 {
														v328 = v304
													} else {
														v322 = v277
														v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 80, 4)))
														v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 84, 4)))
														v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 220, 4)))
														v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 224, 4)))
														v327 = F_wc_ecc_import_private_key_ex(m, v323, v324, v325, v326, v211, v322)
														mBase = m.M
														v328 = v327
													}
												} else {
													v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 125, 1))))
													if v305 == int32(0) {
														if v304 != 0 {
															v328 = v304
														} else {
															v322 = v277
															v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 80, 4)))
															v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 84, 4)))
															v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 220, 4)))
															v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 224, 4)))
															v327 = F_wc_ecc_import_private_key_ex(m, v323, v324, v325, v326, v211, v322)
															mBase = m.M
															v328 = v327
														}
													} else {
														v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 153, 1))))
														if v308 == int32(0) {
															v328 = int32(-140)
														} else {
															v312 = int32(-172)
															v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 148, 4)))
															v314 = int32(0)
															v317 = F_wc_ecc_get_oid(m, v313, v314, v249+int32(252))
															mBase = m.M
															if v317 < v314 {
																v328 = v312
															} else {
																v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 252, 4)))
																if v320 != 0 {
																	v322 = v317
																	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 80, 4)))
																	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 84, 4)))
																	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 220, 4)))
																	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 224, 4)))
																	v327 = F_wc_ecc_import_private_key_ex(m, v323, v324, v325, v326, v211, v322)
																	mBase = m.M
																	v328 = v327
																} else {
																	v328 = v312
																}
															}
														}
													}
												}
											}
											m.G0 = v249 + int32(256)
											if v328 != 0 {
												if v211 != 0 {
													F_sp_clear(m, v211+int32(24))
													mBase = m.M
													F_sp_clear(m, v211+int32(2084))
													mBase = m.M
													F_sp_clear(m, v211+int32(4144))
													mBase = m.M
													F_sp_forcezero(m, v211+int32(6208))
													mBase = m.M
												} else {
												}
												F_wolfSSL_Free(m, v211)
												mBase = m.M
												v397 = m.ExcPending
												if v397 != 0 {
													return int32(0)
												} else {
													v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
													if v398 != 0 {
														v550 = v208
														m.G0 = v12 + int32(16)
														return v550
													} else {
														v401 = F_wolfSSL_Malloc(m, int32(104))
														mBase = m.M
														v402 = m.ExcPending
														if v402 != 0 {
															return int32(0)
														} else {
															if v401 == int32(0) {
																v550 = int32(-125)
																m.G0 = v12 + int32(16)
																return v550
															} else {
																v405 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v405
																if v401 == v405 {
																	v416 = int32(-173)
																} else {
																	v411 = int32(0)
																	base.MemoryFill(m, v401, v411, int32(100))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 100, 4))) = l5
																	v416 = v411
																}
																if v416 == int32(0) {
																	v420 = v12 + int32(12)
																	v424 = m.G0
																	v426 = v424 - int32(144)
																	m.G0 = v426
																	v428 = int32(-173)
																	if l0 == int32(0) {
																		v502 = v428
																	} else {
																		if v420 == int32(0) {
																			v502 = v428
																		} else {
																			if v401 == int32(0) {
																				v502 = v428
																			} else {
																				if l1 == int32(0) {
																					v502 = v428
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 140, 4))) = int32(2140104148)
																					v439 = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 136, 4))) = v439
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 132, 4))) = v439
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 128, 4))) = v439
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 124, 4))) = v439
																					v459 = F_DecodeAsymKey_Assign(m, l0, v420, l1, v439, v439, v426+int32(136), v426+int32(128), v426+int32(132), v426+int32(124), v426+int32(140))
																					mBase = m.M
																					if v459 != 0 {
																						v502 = v459
																					} else {
																						v460 = int32(32)
																						v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 128, 4)))
																						v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 124, 4)))
																						v467 = base.B2i32(base.Ui32(v461) < base.Ui32(int32(33))) & base.B2i32(base.Ui32(v464) < base.Ui32(int32(66)))
																						if v467 == int32(0) {
																							v478 = v460
																							v479 = v467
																						} else {
																							v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 136, 4)))
																							if v470 == int32(0) {
																								v478 = v460
																								v479 = v467
																							} else {
																								if v461 != 0 {
																									base.MemoryCopy(m, v426+int32(80), v470, v461)
																								} else {
																								}
																								v478 = v461
																								v479 = int32(1)
																							}
																						}
																						if v479 == int32(0) {
																						} else {
																							v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 132, 4)))
																							if v482 == int32(0) {
																							} else {
																								if v464 == int32(0) {
																								} else {
																									base.MemoryCopy(m, v426, v482, v464)
																								}
																							}
																						}
																						if v479 != 0 {
																							if v467 != 0 {
																								if v464 != 0 {
																									v495 = v464
																									v498 = F_wc_ed25519_import_private_key(m, v426+int32(80), v478, v426, v495, v401)
																									mBase = m.M
																									v502 = v498
																								} else {
																									v494 = F_wc_ed25519_import_private_only(m, v426+int32(80), v478, v401)
																									mBase = m.M
																									v502 = v494
																								}
																							} else {
																								v502 = int32(-132)
																							}
																						} else {
																							if v467 != 0 {
																								v495 = int32(65)
																								v498 = F_wc_ed25519_import_private_key(m, v426+int32(80), v478, v426, v495, v401)
																								mBase = m.M
																								v502 = v498
																							} else {
																								v502 = int32(-132)
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																	m.G0 = v426 + int32(144)
																	if v502 == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2140104148)
																	} else {
																	}
																	if v401 != 0 {
																		v513 = base.AtomicFence(m)
																		v515 = v401 & int32(3)
																		if v515 == int32(0) {
																			base.MemoryFill(m, v401, int32(0), int32(104))
																		} else {
																			v522 = int32(4) - v515
																			if v522 != 0 {
																				base.MemoryFill(m, v401, int32(0), v522)
																			} else {
																			}
																			v525 = v401 + v522
																			v526 = int32(0)
																			base.MemoryFill(m, v525, v526, int32(100))
																			if v515 == v526 {
																			} else {
																				if v515 == int32(0) {
																				} else {
																					base.MemoryFill(m, v525+int32(100), int32(0), v515)
																				}
																			}
																		}
																		v539 = base.AtomicFence(m)
																	} else {
																	}
																} else {
																}
																F_wolfSSL_Free(m, v401)
																mBase = m.M
																v544 = m.ExcPending
																if v544 != 0 {
																	return int32(0)
																} else {
																	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																	if v547 != 0 {
																		v548 = int32(1)
																	} else {
																		v548 = int32(-173)
																	}
																	v550 = v548
																	m.G0 = v12 + int32(16)
																	return v550
																}
															}
														}
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(826901527)
												v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 16, 4)))
												v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 44, 4)))
												if v336 <= int32(2131000839) {
													if v336 == int32(0) {
														v364 = int32(-173)
													} else {
														if v336 != int32(1229554967) {
															if v336 != int32(1246332183) {
																v364 = int32(-174)
															} else {
																v357 = int32(18537492)
																if l3 != 0 {
																	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 40, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v358
																} else {
																}
																if l2 != 0 {
																	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 36, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v360
																} else {
																}
																v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
																v364 = v362
															}
														} else {
															v357 = int32(18537544)
															if l3 != 0 {
																v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 40, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v358
															} else {
															}
															if l2 != 0 {
																v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 36, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v360
															} else {
															}
															v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
															v364 = v362
														}
													}
												} else {
													switch v336 - int32(2131000840) {
													case 0:
														v357 = int32(18537648)
														if l3 != 0 {
															v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 40, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v358
														} else {
														}
														if l2 != 0 {
															v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 36, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v360
														} else {
														}
														v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
														v364 = v362
													case 1:
														v357 = int32(18537596)
														if l3 != 0 {
															v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 40, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v358
														} else {
														}
														if l2 != 0 {
															v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 36, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v360
														} else {
														}
														v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
														v364 = v362
													case 2:
														v357 = int32(18537440)
														if l3 != 0 {
															v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 40, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v358
														} else {
														}
														if l2 != 0 {
															v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 36, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v360
														} else {
														}
														v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
														v364 = v362
													default:
														v364 = int32(-174)
													}
												}
												if int32(0) <= v364 {
													if v211 != 0 {
														F_sp_clear(m, v211+int32(24))
														mBase = m.M
														F_sp_clear(m, v211+int32(2084))
														mBase = m.M
														F_sp_clear(m, v211+int32(4144))
														mBase = m.M
														F_sp_forcezero(m, v211+int32(6208))
														mBase = m.M
													} else {
													}
													F_wolfSSL_Free(m, v211)
													mBase = m.M
													v397 = m.ExcPending
													if v397 != 0 {
														return int32(0)
													} else {
														v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
														if v398 != 0 {
															v550 = v208
															m.G0 = v12 + int32(16)
															return v550
														} else {
															v401 = F_wolfSSL_Malloc(m, int32(104))
															mBase = m.M
															v402 = m.ExcPending
															if v402 != 0 {
																return int32(0)
															} else {
																if v401 == int32(0) {
																	v550 = int32(-125)
																	m.G0 = v12 + int32(16)
																	return v550
																} else {
																	v405 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v405
																	if v401 == v405 {
																		v416 = int32(-173)
																	} else {
																		v411 = int32(0)
																		base.MemoryFill(m, v401, v411, int32(100))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 100, 4))) = l5
																		v416 = v411
																	}
																	if v416 == int32(0) {
																		v420 = v12 + int32(12)
																		v424 = m.G0
																		v426 = v424 - int32(144)
																		m.G0 = v426
																		v428 = int32(-173)
																		if l0 == int32(0) {
																			v502 = v428
																		} else {
																			if v420 == int32(0) {
																				v502 = v428
																			} else {
																				if v401 == int32(0) {
																					v502 = v428
																				} else {
																					if l1 == int32(0) {
																						v502 = v428
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 140, 4))) = int32(2140104148)
																						v439 = int32(0)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 136, 4))) = v439
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 132, 4))) = v439
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 128, 4))) = v439
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 124, 4))) = v439
																						v459 = F_DecodeAsymKey_Assign(m, l0, v420, l1, v439, v439, v426+int32(136), v426+int32(128), v426+int32(132), v426+int32(124), v426+int32(140))
																						mBase = m.M
																						if v459 != 0 {
																							v502 = v459
																						} else {
																							v460 = int32(32)
																							v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 128, 4)))
																							v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 124, 4)))
																							v467 = base.B2i32(base.Ui32(v461) < base.Ui32(int32(33))) & base.B2i32(base.Ui32(v464) < base.Ui32(int32(66)))
																							if v467 == int32(0) {
																								v478 = v460
																								v479 = v467
																							} else {
																								v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 136, 4)))
																								if v470 == int32(0) {
																									v478 = v460
																									v479 = v467
																								} else {
																									if v461 != 0 {
																										base.MemoryCopy(m, v426+int32(80), v470, v461)
																									} else {
																									}
																									v478 = v461
																									v479 = int32(1)
																								}
																							}
																							if v479 == int32(0) {
																							} else {
																								v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 132, 4)))
																								if v482 == int32(0) {
																								} else {
																									if v464 == int32(0) {
																									} else {
																										base.MemoryCopy(m, v426, v482, v464)
																									}
																								}
																							}
																							if v479 != 0 {
																								if v467 != 0 {
																									if v464 != 0 {
																										v495 = v464
																										v498 = F_wc_ed25519_import_private_key(m, v426+int32(80), v478, v426, v495, v401)
																										mBase = m.M
																										v502 = v498
																									} else {
																										v494 = F_wc_ed25519_import_private_only(m, v426+int32(80), v478, v401)
																										mBase = m.M
																										v502 = v494
																									}
																								} else {
																									v502 = int32(-132)
																								}
																							} else {
																								if v467 != 0 {
																									v495 = int32(65)
																									v498 = F_wc_ed25519_import_private_key(m, v426+int32(80), v478, v426, v495, v401)
																									mBase = m.M
																									v502 = v498
																								} else {
																									v502 = int32(-132)
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																		m.G0 = v426 + int32(144)
																		if v502 == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2140104148)
																		} else {
																		}
																		if v401 != 0 {
																			v513 = base.AtomicFence(m)
																			v515 = v401 & int32(3)
																			if v515 == int32(0) {
																				base.MemoryFill(m, v401, int32(0), int32(104))
																			} else {
																				v522 = int32(4) - v515
																				if v522 != 0 {
																					base.MemoryFill(m, v401, int32(0), v522)
																				} else {
																				}
																				v525 = v401 + v522
																				v526 = int32(0)
																				base.MemoryFill(m, v525, v526, int32(100))
																				if v515 == v526 {
																				} else {
																					if v515 == int32(0) {
																					} else {
																						base.MemoryFill(m, v525+int32(100), int32(0), v515)
																					}
																				}
																			}
																			v539 = base.AtomicFence(m)
																		} else {
																		}
																	} else {
																	}
																	F_wolfSSL_Free(m, v401)
																	mBase = m.M
																	v544 = m.ExcPending
																	if v544 != 0 {
																		return int32(0)
																	} else {
																		v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																		if v547 != 0 {
																			v548 = int32(1)
																		} else {
																			v548 = int32(-173)
																		}
																		v550 = v548
																		m.G0 = v12 + int32(16)
																		return v550
																	}
																}
															}
														}
													}
												} else {
													if v211 != 0 {
														F_sp_clear(m, v211+int32(24))
														mBase = m.M
														F_sp_clear(m, v211+int32(2084))
														mBase = m.M
														F_sp_clear(m, v211+int32(4144))
														mBase = m.M
														F_sp_forcezero(m, v211+int32(6208))
														mBase = m.M
													} else {
													}
													F_wolfSSL_Free(m, v211)
													mBase = m.M
													v381 = m.ExcPending
													if v381 != 0 {
														return int32(0)
													} else {
														v550 = int32(-173)
														m.G0 = v12 + int32(16)
														return v550
													}
												}
											}
										} else {
											F_wolfSSL_Free(m, v211)
											mBase = m.M
											v397 = m.ExcPending
											if v397 != 0 {
												return int32(0)
											} else {
												v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
												if v398 != 0 {
													v550 = v208
													m.G0 = v12 + int32(16)
													return v550
												} else {
													v401 = F_wolfSSL_Malloc(m, int32(104))
													mBase = m.M
													v402 = m.ExcPending
													if v402 != 0 {
														return int32(0)
													} else {
														if v401 == int32(0) {
															v550 = int32(-125)
															m.G0 = v12 + int32(16)
															return v550
														} else {
															v405 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v405
															if v401 == v405 {
																v416 = int32(-173)
															} else {
																v411 = int32(0)
																base.MemoryFill(m, v401, v411, int32(100))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 100, 4))) = l5
																v416 = v411
															}
															if v416 == int32(0) {
																v420 = v12 + int32(12)
																v424 = m.G0
																v426 = v424 - int32(144)
																m.G0 = v426
																v428 = int32(-173)
																if l0 == int32(0) {
																	v502 = v428
																} else {
																	if v420 == int32(0) {
																		v502 = v428
																	} else {
																		if v401 == int32(0) {
																			v502 = v428
																		} else {
																			if l1 == int32(0) {
																				v502 = v428
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 140, 4))) = int32(2140104148)
																				v439 = int32(0)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 136, 4))) = v439
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 132, 4))) = v439
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 128, 4))) = v439
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 124, 4))) = v439
																				v459 = F_DecodeAsymKey_Assign(m, l0, v420, l1, v439, v439, v426+int32(136), v426+int32(128), v426+int32(132), v426+int32(124), v426+int32(140))
																				mBase = m.M
																				if v459 != 0 {
																					v502 = v459
																				} else {
																					v460 = int32(32)
																					v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 128, 4)))
																					v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 124, 4)))
																					v467 = base.B2i32(base.Ui32(v461) < base.Ui32(int32(33))) & base.B2i32(base.Ui32(v464) < base.Ui32(int32(66)))
																					if v467 == int32(0) {
																						v478 = v460
																						v479 = v467
																					} else {
																						v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 136, 4)))
																						if v470 == int32(0) {
																							v478 = v460
																							v479 = v467
																						} else {
																							if v461 != 0 {
																								base.MemoryCopy(m, v426+int32(80), v470, v461)
																							} else {
																							}
																							v478 = v461
																							v479 = int32(1)
																						}
																					}
																					if v479 == int32(0) {
																					} else {
																						v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 132, 4)))
																						if v482 == int32(0) {
																						} else {
																							if v464 == int32(0) {
																							} else {
																								base.MemoryCopy(m, v426, v482, v464)
																							}
																						}
																					}
																					if v479 != 0 {
																						if v467 != 0 {
																							if v464 != 0 {
																								v495 = v464
																								v498 = F_wc_ed25519_import_private_key(m, v426+int32(80), v478, v426, v495, v401)
																								mBase = m.M
																								v502 = v498
																							} else {
																								v494 = F_wc_ed25519_import_private_only(m, v426+int32(80), v478, v401)
																								mBase = m.M
																								v502 = v494
																							}
																						} else {
																							v502 = int32(-132)
																						}
																					} else {
																						if v467 != 0 {
																							v495 = int32(65)
																							v498 = F_wc_ed25519_import_private_key(m, v426+int32(80), v478, v426, v495, v401)
																							mBase = m.M
																							v502 = v498
																						} else {
																							v502 = int32(-132)
																						}
																					}
																				}
																			}
																		}
																	}
																}
																m.G0 = v426 + int32(144)
																if v502 == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(2140104148)
																} else {
																}
																if v401 != 0 {
																	v513 = base.AtomicFence(m)
																	v515 = v401 & int32(3)
																	if v515 == int32(0) {
																		base.MemoryFill(m, v401, int32(0), int32(104))
																	} else {
																		v522 = int32(4) - v515
																		if v522 != 0 {
																			base.MemoryFill(m, v401, int32(0), v522)
																		} else {
																		}
																		v525 = v401 + v522
																		v526 = int32(0)
																		base.MemoryFill(m, v525, v526, int32(100))
																		if v515 == v526 {
																		} else {
																			if v515 == int32(0) {
																			} else {
																				base.MemoryFill(m, v525+int32(100), int32(0), v515)
																			}
																		}
																	}
																	v539 = base.AtomicFence(m)
																} else {
																}
															} else {
															}
															F_wolfSSL_Free(m, v401)
															mBase = m.M
															v544 = m.ExcPending
															if v544 != 0 {
																return int32(0)
															} else {
																v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
																if v547 != 0 {
																	v548 = int32(1)
																} else {
																	v548 = int32(-173)
																}
																v550 = v548
																m.G0 = v12 + int32(16)
																return v550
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
func F_wc_GmacUpdate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v12 = int32(0)
		v15 = F_wc_AesGcmEncrypt(m, l0, v12, v12, v12, l1, l2, l5, l6, l3, l4)
		return v15
	}
}
func F_wc_HashGetDigestSize(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v5 = l0 - int32(1)
	if base.Ui32(v5) <= base.Ui32(int32(19)) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5<<(uint(int32(2))%32)+int32(15990304))), 0, 4)))
		v13 = v12
	} else {
		v13 = int32(-173)
	}
	return v13
}
func F_wc_HashInit_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v75 int32
	_ = v75
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v89, v89__h uint64
	_, _ = v89, v89__h
	var v90 int32
	_ = v90
	var v95, v95__h uint64
	_, _ = v95, v95__h
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v118, v118__h uint64
	_, _ = v118, v118__h
	var v122, v122__h uint64
	_, _ = v122, v122__h
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v139, v139__h uint64
	_, _ = v139, v139__h
	var v142, v142__h uint64
	_, _ = v142, v142__h
	var v145, v145__h uint64
	_, _ = v145, v145__h
	var v149, v149__h uint64
	_, _ = v149, v149__h
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v163, v163__h uint64
	_, _ = v163, v163__h
	var v166, v166__h uint64
	_, _ = v166, v166__h
	var v169, v169__h uint64
	_, _ = v169, v169__h
	var v172, v172__h uint64
	_, _ = v172, v172__h
	var v176, v176__h uint64
	_, _ = v176, v176__h
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	if l0 == int32(0) {
		v183 = int32(-173)
		return v183
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = l1
		switch l1 - int32(1) {
		case 0, 1, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19:
			v183 = int32(-232)
			return v183
		case 2:
			if l0 == int32(0) {
				v26 = int32(-173)
			} else {
				v17, v17__h = 0xefcdab8967452301, 0x1032547698badcfe
				base.Simd_p_v128_store(m, l0, int32(76), v17, v17__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = l2
				v21 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v21
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
				v26 = v21
			}
			return v26
		case 3:
			if l0 == int32(0) {
				v41 = int32(-173)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(-1009589776)
				v33, v33__h = 0xefcdab8967452301, 0x1032547698badcfe
				v34 = int32(76)
				base.Simd_p_v128_store(m, l0, v34, v33, v33__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = l2
				v37 = int32(0)
				base.MemoryFill(m, l0, v37, v34)
				v41 = v37
			}
			return v41
		case 4:
			if l0 == int32(0) {
				v58 = int32(-173)
			} else {
				v46 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v46
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
				v50, v50__h = 0x68581511ffc00b31, 0xbefa4fa464f98fa7
				base.Simd_p_v128_store(m, l0, int32(16), v50, v50__h)
				v53, v53__h = 0x367cd507c1059ed8, 0xf70e59393070dd17
				base.Simd_p_v128_store(m, l0, v46, v53, v53__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l2
				v58 = v46
			}
			return v58
		case 5:
			if l0 == int32(0) {
				v75 = int32(-173)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l2
				v64 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v64
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
				v68, v68__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
				base.Simd_p_v128_store(m, l0, int32(16), v68, v68__h)
				v71, v71__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
				base.Simd_p_v128_store(m, l0, v64, v71, v71__h)
				v75 = v64
			}
			return v75
		case 6:
			if l0 == int32(0) {
				v99 = int32(-173)
			} else {
				v80, v80__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
				base.Simd_p_v128_store(m, l0, int32(48), v80, v80__h)
				v83, v83__h = 0x67332667ffc00b31, 0x8eb44a8768581511
				base.Simd_p_v128_store(m, l0, int32(32), v83, v83__h)
				v86, v86__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
				base.Simd_p_v128_store(m, l0, int32(16), v86, v86__h)
				v89, v89__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
				v90 = int32(0)
				base.Simd_p_v128_store(m, l0, v90, v89, v89__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v90
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = l2
				v95, v95__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(200), v95, v95__h)
				v99 = v90
			}
			return v99
		case 7:
			if l0 == int32(0) {
				v126 = int32(-173)
			} else {
				v106 = int32(0)
				base.MemoryFill(m, l0-int32(-64), v106, int32(160))
				v109, v109__h = 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179
				base.Simd_p_v128_store(m, l0, int32(48), v109, v109__h)
				v112, v112__h = 0x510e527fade682d1, 0x9b05688c2b3e6c1f
				base.Simd_p_v128_store(m, l0, int32(32), v112, v112__h)
				v115, v115__h = 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1
				base.Simd_p_v128_store(m, l0, int32(16), v115, v115__h)
				v118, v118__h = 0x6a09e667f3bcc908, 0xbb67ae8584caa73b
				base.Simd_p_v128_store(m, l0, v106, v118, v118__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = l2
				v122, v122__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(200), v122, v122__h)
				v126 = v106
			}
			return v126
		case 15:
			if l0 == int32(0) {
				v153 = int32(-173)
			} else {
				v133 = int32(0)
				base.MemoryFill(m, l0-int32(-64), v133, int32(160))
				v136, v136__h = 0x3f9d85a86a1d36c8, 0x1112e6ad91d692a1
				base.Simd_p_v128_store(m, l0, int32(48), v136, v136__h)
				v139, v139__h = 0xf6d2b697bd44da8, 0x77e36f7304c48942
				base.Simd_p_v128_store(m, l0, int32(32), v139, v139__h)
				v142, v142__h = 0x1dfab7ae32ff9c82, 0x679dd514582f9fcf
				base.Simd_p_v128_store(m, l0, int32(16), v142, v142__h)
				v145, v145__h = 0x8c3d37c819544da2, 0x73e1996689dcd4d6
				base.Simd_p_v128_store(m, l0, v133, v145, v145__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = l2
				v149, v149__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(200), v149, v149__h)
				v153 = v133
			}
			return v153
		case 16:
			if l0 == int32(0) {
				v180 = int32(-173)
			} else {
				v160 = int32(0)
				base.MemoryFill(m, l0-int32(-64), v160, int32(160))
				v163, v163__h = 0x2b0199fc2c85b8aa, 0xeb72ddc81c52ca2
				base.Simd_p_v128_store(m, l0, int32(48), v163, v163__h)
				v166, v166__h = 0x96283ee2a88effe3, 0xbe5e1e2553863992
				base.Simd_p_v128_store(m, l0, int32(32), v166, v166__h)
				v169, v169__h = 0x2393b86b6f53b151, 0x963877195940eabd
				base.Simd_p_v128_store(m, l0, int32(16), v169, v169__h)
				v172, v172__h = 0x22312194fc2bf72c, 0x9f555fa3c84c64c2
				base.Simd_p_v128_store(m, l0, v160, v172, v172__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4))) = l2
				v176, v176__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(200), v176, v176__h)
				v180 = v160
			}
			return v180
		default:
			v183 = int32(-173)
			return v183
		}
	}
}
func F_wc_Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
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
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	switch l0 - int32(1) {
	case 0, 1, 9, 10, 11, 12, 13, 14, 17, 18, 19:
		v215 = int32(-232)
		return v215
	case 2:
		v22 = int32(16)
		if base.Ui32(l4) < base.Ui32(v22) {
			v215 = int32(-132)
			return v215
		} else {
			switch l0 - int32(4) {
			case 0:
				v47 = m.G0
				v49 = v47 - int32(112)
				m.G0 = v49
				v51 = F_wc_InitSha_ex(m, v49, l5, l6)
				if v51 == int32(0) {
					v54 = F_wc_ShaUpdate(m, v49, l1, l2)
					if v54 == int32(0) {
						v57 = F_wc_ShaFinal(m, v49, l3)
						v58 = v57
					} else {
						v58 = v54
					}
					v59 = v58
				} else {
					v59 = v51
				}
				m.G0 = v49 + int32(112)
				return v59
			case 1:
				v65 = m.G0
				v67 = v65 - int32(112)
				m.G0 = v67
				v69 = F_wc_InitSha224_ex(m, v67, l5, l6)
				if v69 == int32(0) {
					v72 = F_wc_Sha256Update(m, v67, l1, l2)
					if v72 == int32(0) {
						v75 = F_wc_Sha224Final(m, v67, l3)
						v76 = v75
					} else {
						v76 = v72
					}
					F_wc_Sha224Free(m, v67)
					v78 = v76
				} else {
					v78 = v69
				}
				m.G0 = v67 + int32(112)
				return v78
			case 2:
				v84 = m.G0
				v86 = v84 - int32(112)
				m.G0 = v86
				v88 = F_wc_InitSha256_ex(m, v86, l5, l6)
				if v88 == int32(0) {
					v91 = F_wc_Sha256Update(m, v86, l1, l2)
					if v91 == int32(0) {
						v94 = F_wc_Sha256Final(m, v86, l3)
						v95 = v94
					} else {
						v95 = v91
					}
					F_wc_Sha224Free(m, v86)
					v97 = v95
				} else {
					v97 = v88
				}
				m.G0 = v86 + int32(112)
				return v97
			case 3:
				v103 = m.G0
				v105 = v103 - int32(224)
				m.G0 = v105
				v107 = F_wc_InitSha384_ex(m, v105, l5, l6)
				if v107 == int32(0) {
					v110 = F_wc_Sha512Update(m, v105, l1, l2)
					if v110 == int32(0) {
						v113 = F_wc_Sha384Final(m, v105, l3)
						v114 = v113
					} else {
						v114 = v110
					}
					F_wc_Sha512Free(m, v105)
					v116 = v114
				} else {
					v116 = v107
				}
				m.G0 = v105 + int32(224)
				return v116
			case 4:
				v122 = m.G0
				v124 = v122 - int32(224)
				m.G0 = v124
				v126 = F_wc_InitSha512_ex(m, v124, l5, l6)
				if v126 == int32(0) {
					v129 = F_wc_Sha512Update(m, v124, l1, l2)
					if v129 == int32(0) {
						v132 = F_wc_Sha512Final(m, v124, l3)
						v133 = v132
					} else {
						v133 = v129
					}
					F_wc_Sha512Free(m, v124)
					v135 = v133
				} else {
					v135 = v126
				}
				m.G0 = v124 + int32(224)
				return v135
			case 5:
				v179 = m.G0
				v181 = v179 - int32(96)
				m.G0 = v181
				v183 = F_wc_InitMd5_ex(m, v181, l5, l6)
				if v183 == int32(0) {
					v186 = F_wc_Md5Update(m, v181, l1, l2)
					if v186 == int32(0) {
						v189 = F_wc_Md5Final(m, v181, l3)
						v190 = v189
					} else {
						v190 = v186
					}
					v191 = v190
				} else {
					v191 = v183
				}
				m.G0 = v181 + int32(96)
				if v191 != 0 {
					v215 = v191
				} else {
					v198 = m.G0
					v200 = v198 - int32(112)
					m.G0 = v200
					v202 = F_wc_InitSha_ex(m, v200, l5, l6)
					if v202 == int32(0) {
						v205 = F_wc_ShaUpdate(m, v200, l1, l2)
						if v205 == int32(0) {
							v208 = F_wc_ShaFinal(m, v200, l3+int32(16))
							v209 = v208
						} else {
							v209 = v205
						}
						v210 = v209
					} else {
						v210 = v202
					}
					m.G0 = v200 + int32(112)
					v215 = v210
				}
				return v215
			case 6, 7, 8, 9, 10, 11:
				v215 = int32(-232)
				return v215
			case 12:
				v141 = m.G0
				v143 = v141 - int32(224)
				m.G0 = v143
				v145 = F_wc_InitSha512_224_ex(m, v143, l5, l6)
				if v145 == int32(0) {
					v148 = F_wc_Sha512Update(m, v143, l1, l2)
					if v148 == int32(0) {
						v151 = F_wc_Sha512_224Final(m, v143, l3)
						v152 = v151
					} else {
						v152 = v148
					}
					F_wc_Sha512_224Free(m, v143)
					v154 = v152
				} else {
					v154 = v145
				}
				m.G0 = v143 + int32(224)
				return v154
			case 13:
				v160 = m.G0
				v162 = v160 - int32(224)
				m.G0 = v162
				v164 = F_wc_InitSha512_256_ex(m, v162, l5, l6)
				if v164 == int32(0) {
					v167 = F_wc_Sha512Update(m, v162, l1, l2)
					if v167 == int32(0) {
						v170 = F_wc_Sha512_256Final(m, v162, l3)
						v171 = v170
					} else {
						v171 = v167
					}
					F_wc_Sha512_224Free(m, v162)
					v173 = v171
				} else {
					v173 = v164
				}
				m.G0 = v162 + int32(224)
				return v173
			default:
				v29 = m.G0
				v31 = v29 - int32(96)
				m.G0 = v31
				v33 = F_wc_InitMd5_ex(m, v31, l5, l6)
				if v33 == int32(0) {
					v36 = F_wc_Md5Update(m, v31, l1, l2)
					if v36 == int32(0) {
						v39 = F_wc_Md5Final(m, v31, l3)
						v40 = v39
					} else {
						v40 = v36
					}
					v41 = v40
				} else {
					v41 = v33
				}
				m.G0 = v31 + int32(96)
				return v41
			}
		}
	case 3:
		v22 = int32(20)
		if base.Ui32(l4) < base.Ui32(v22) {
			v215 = int32(-132)
			return v215
		} else {
			switch l0 - int32(4) {
			case 0:
				v47 = m.G0
				v49 = v47 - int32(112)
				m.G0 = v49
				v51 = F_wc_InitSha_ex(m, v49, l5, l6)
				if v51 == int32(0) {
					v54 = F_wc_ShaUpdate(m, v49, l1, l2)
					if v54 == int32(0) {
						v57 = F_wc_ShaFinal(m, v49, l3)
						v58 = v57
					} else {
						v58 = v54
					}
					v59 = v58
				} else {
					v59 = v51
				}
				m.G0 = v49 + int32(112)
				return v59
			case 1:
				v65 = m.G0
				v67 = v65 - int32(112)
				m.G0 = v67
				v69 = F_wc_InitSha224_ex(m, v67, l5, l6)
				if v69 == int32(0) {
					v72 = F_wc_Sha256Update(m, v67, l1, l2)
					if v72 == int32(0) {
						v75 = F_wc_Sha224Final(m, v67, l3)
						v76 = v75
					} else {
						v76 = v72
					}
					F_wc_Sha224Free(m, v67)
					v78 = v76
				} else {
					v78 = v69
				}
				m.G0 = v67 + int32(112)
				return v78
			case 2:
				v84 = m.G0
				v86 = v84 - int32(112)
				m.G0 = v86
				v88 = F_wc_InitSha256_ex(m, v86, l5, l6)
				if v88 == int32(0) {
					v91 = F_wc_Sha256Update(m, v86, l1, l2)
					if v91 == int32(0) {
						v94 = F_wc_Sha256Final(m, v86, l3)
						v95 = v94
					} else {
						v95 = v91
					}
					F_wc_Sha224Free(m, v86)
					v97 = v95
				} else {
					v97 = v88
				}
				m.G0 = v86 + int32(112)
				return v97
			case 3:
				v103 = m.G0
				v105 = v103 - int32(224)
				m.G0 = v105
				v107 = F_wc_InitSha384_ex(m, v105, l5, l6)
				if v107 == int32(0) {
					v110 = F_wc_Sha512Update(m, v105, l1, l2)
					if v110 == int32(0) {
						v113 = F_wc_Sha384Final(m, v105, l3)
						v114 = v113
					} else {
						v114 = v110
					}
					F_wc_Sha512Free(m, v105)
					v116 = v114
				} else {
					v116 = v107
				}
				m.G0 = v105 + int32(224)
				return v116
			case 4:
				v122 = m.G0
				v124 = v122 - int32(224)
				m.G0 = v124
				v126 = F_wc_InitSha512_ex(m, v124, l5, l6)
				if v126 == int32(0) {
					v129 = F_wc_Sha512Update(m, v124, l1, l2)
					if v129 == int32(0) {
						v132 = F_wc_Sha512Final(m, v124, l3)
						v133 = v132
					} else {
						v133 = v129
					}
					F_wc_Sha512Free(m, v124)
					v135 = v133
				} else {
					v135 = v126
				}
				m.G0 = v124 + int32(224)
				return v135
			case 5:
				v179 = m.G0
				v181 = v179 - int32(96)
				m.G0 = v181
				v183 = F_wc_InitMd5_ex(m, v181, l5, l6)
				if v183 == int32(0) {
					v186 = F_wc_Md5Update(m, v181, l1, l2)
					if v186 == int32(0) {
						v189 = F_wc_Md5Final(m, v181, l3)
						v190 = v189
					} else {
						v190 = v186
					}
					v191 = v190
				} else {
					v191 = v183
				}
				m.G0 = v181 + int32(96)
				if v191 != 0 {
					v215 = v191
				} else {
					v198 = m.G0
					v200 = v198 - int32(112)
					m.G0 = v200
					v202 = F_wc_InitSha_ex(m, v200, l5, l6)
					if v202 == int32(0) {
						v205 = F_wc_ShaUpdate(m, v200, l1, l2)
						if v205 == int32(0) {
							v208 = F_wc_ShaFinal(m, v200, l3+int32(16))
							v209 = v208
						} else {
							v209 = v205
						}
						v210 = v209
					} else {
						v210 = v202
					}
					m.G0 = v200 + int32(112)
					v215 = v210
				}
				return v215
			case 6, 7, 8, 9, 10, 11:
				v215 = int32(-232)
				return v215
			case 12:
				v141 = m.G0
				v143 = v141 - int32(224)
				m.G0 = v143
				v145 = F_wc_InitSha512_224_ex(m, v143, l5, l6)
				if v145 == int32(0) {
					v148 = F_wc_Sha512Update(m, v143, l1, l2)
					if v148 == int32(0) {
						v151 = F_wc_Sha512_224Final(m, v143, l3)
						v152 = v151
					} else {
						v152 = v148
					}
					F_wc_Sha512_224Free(m, v143)
					v154 = v152
				} else {
					v154 = v145
				}
				m.G0 = v143 + int32(224)
				return v154
			case 13:
				v160 = m.G0
				v162 = v160 - int32(224)
				m.G0 = v162
				v164 = F_wc_InitSha512_256_ex(m, v162, l5, l6)
				if v164 == int32(0) {
					v167 = F_wc_Sha512Update(m, v162, l1, l2)
					if v167 == int32(0) {
						v170 = F_wc_Sha512_256Final(m, v162, l3)
						v171 = v170
					} else {
						v171 = v167
					}
					F_wc_Sha512_224Free(m, v162)
					v173 = v171
				} else {
					v173 = v164
				}
				m.G0 = v162 + int32(224)
				return v173
			default:
				v29 = m.G0
				v31 = v29 - int32(96)
				m.G0 = v31
				v33 = F_wc_InitMd5_ex(m, v31, l5, l6)
				if v33 == int32(0) {
					v36 = F_wc_Md5Update(m, v31, l1, l2)
					if v36 == int32(0) {
						v39 = F_wc_Md5Final(m, v31, l3)
						v40 = v39
					} else {
						v40 = v36
					}
					v41 = v40
				} else {
					v41 = v33
				}
				m.G0 = v31 + int32(96)
				return v41
			}
		}
	case 4, 15:
		v22 = int32(28)
		if base.Ui32(l4) < base.Ui32(v22) {
			v215 = int32(-132)
			return v215
		} else {
			switch l0 - int32(4) {
			case 0:
				v47 = m.G0
				v49 = v47 - int32(112)
				m.G0 = v49
				v51 = F_wc_InitSha_ex(m, v49, l5, l6)
				if v51 == int32(0) {
					v54 = F_wc_ShaUpdate(m, v49, l1, l2)
					if v54 == int32(0) {
						v57 = F_wc_ShaFinal(m, v49, l3)
						v58 = v57
					} else {
						v58 = v54
					}
					v59 = v58
				} else {
					v59 = v51
				}
				m.G0 = v49 + int32(112)
				return v59
			case 1:
				v65 = m.G0
				v67 = v65 - int32(112)
				m.G0 = v67
				v69 = F_wc_InitSha224_ex(m, v67, l5, l6)
				if v69 == int32(0) {
					v72 = F_wc_Sha256Update(m, v67, l1, l2)
					if v72 == int32(0) {
						v75 = F_wc_Sha224Final(m, v67, l3)
						v76 = v75
					} else {
						v76 = v72
					}
					F_wc_Sha224Free(m, v67)
					v78 = v76
				} else {
					v78 = v69
				}
				m.G0 = v67 + int32(112)
				return v78
			case 2:
				v84 = m.G0
				v86 = v84 - int32(112)
				m.G0 = v86
				v88 = F_wc_InitSha256_ex(m, v86, l5, l6)
				if v88 == int32(0) {
					v91 = F_wc_Sha256Update(m, v86, l1, l2)
					if v91 == int32(0) {
						v94 = F_wc_Sha256Final(m, v86, l3)
						v95 = v94
					} else {
						v95 = v91
					}
					F_wc_Sha224Free(m, v86)
					v97 = v95
				} else {
					v97 = v88
				}
				m.G0 = v86 + int32(112)
				return v97
			case 3:
				v103 = m.G0
				v105 = v103 - int32(224)
				m.G0 = v105
				v107 = F_wc_InitSha384_ex(m, v105, l5, l6)
				if v107 == int32(0) {
					v110 = F_wc_Sha512Update(m, v105, l1, l2)
					if v110 == int32(0) {
						v113 = F_wc_Sha384Final(m, v105, l3)
						v114 = v113
					} else {
						v114 = v110
					}
					F_wc_Sha512Free(m, v105)
					v116 = v114
				} else {
					v116 = v107
				}
				m.G0 = v105 + int32(224)
				return v116
			case 4:
				v122 = m.G0
				v124 = v122 - int32(224)
				m.G0 = v124
				v126 = F_wc_InitSha512_ex(m, v124, l5, l6)
				if v126 == int32(0) {
					v129 = F_wc_Sha512Update(m, v124, l1, l2)
					if v129 == int32(0) {
						v132 = F_wc_Sha512Final(m, v124, l3)
						v133 = v132
					} else {
						v133 = v129
					}
					F_wc_Sha512Free(m, v124)
					v135 = v133
				} else {
					v135 = v126
				}
				m.G0 = v124 + int32(224)
				return v135
			case 5:
				v179 = m.G0
				v181 = v179 - int32(96)
				m.G0 = v181
				v183 = F_wc_InitMd5_ex(m, v181, l5, l6)
				if v183 == int32(0) {
					v186 = F_wc_Md5Update(m, v181, l1, l2)
					if v186 == int32(0) {
						v189 = F_wc_Md5Final(m, v181, l3)
						v190 = v189
					} else {
						v190 = v186
					}
					v191 = v190
				} else {
					v191 = v183
				}
				m.G0 = v181 + int32(96)
				if v191 != 0 {
					v215 = v191
				} else {
					v198 = m.G0
					v200 = v198 - int32(112)
					m.G0 = v200
					v202 = F_wc_InitSha_ex(m, v200, l5, l6)
					if v202 == int32(0) {
						v205 = F_wc_ShaUpdate(m, v200, l1, l2)
						if v205 == int32(0) {
							v208 = F_wc_ShaFinal(m, v200, l3+int32(16))
							v209 = v208
						} else {
							v209 = v205
						}
						v210 = v209
					} else {
						v210 = v202
					}
					m.G0 = v200 + int32(112)
					v215 = v210
				}
				return v215
			case 6, 7, 8, 9, 10, 11:
				v215 = int32(-232)
				return v215
			case 12:
				v141 = m.G0
				v143 = v141 - int32(224)
				m.G0 = v143
				v145 = F_wc_InitSha512_224_ex(m, v143, l5, l6)
				if v145 == int32(0) {
					v148 = F_wc_Sha512Update(m, v143, l1, l2)
					if v148 == int32(0) {
						v151 = F_wc_Sha512_224Final(m, v143, l3)
						v152 = v151
					} else {
						v152 = v148
					}
					F_wc_Sha512_224Free(m, v143)
					v154 = v152
				} else {
					v154 = v145
				}
				m.G0 = v143 + int32(224)
				return v154
			case 13:
				v160 = m.G0
				v162 = v160 - int32(224)
				m.G0 = v162
				v164 = F_wc_InitSha512_256_ex(m, v162, l5, l6)
				if v164 == int32(0) {
					v167 = F_wc_Sha512Update(m, v162, l1, l2)
					if v167 == int32(0) {
						v170 = F_wc_Sha512_256Final(m, v162, l3)
						v171 = v170
					} else {
						v171 = v167
					}
					F_wc_Sha512_224Free(m, v162)
					v173 = v171
				} else {
					v173 = v164
				}
				m.G0 = v162 + int32(224)
				return v173
			default:
				v29 = m.G0
				v31 = v29 - int32(96)
				m.G0 = v31
				v33 = F_wc_InitMd5_ex(m, v31, l5, l6)
				if v33 == int32(0) {
					v36 = F_wc_Md5Update(m, v31, l1, l2)
					if v36 == int32(0) {
						v39 = F_wc_Md5Final(m, v31, l3)
						v40 = v39
					} else {
						v40 = v36
					}
					v41 = v40
				} else {
					v41 = v33
				}
				m.G0 = v31 + int32(96)
				return v41
			}
		}
	case 5, 16:
		v22 = int32(32)
		if base.Ui32(l4) < base.Ui32(v22) {
			v215 = int32(-132)
			return v215
		} else {
			switch l0 - int32(4) {
			case 0:
				v47 = m.G0
				v49 = v47 - int32(112)
				m.G0 = v49
				v51 = F_wc_InitSha_ex(m, v49, l5, l6)
				if v51 == int32(0) {
					v54 = F_wc_ShaUpdate(m, v49, l1, l2)
					if v54 == int32(0) {
						v57 = F_wc_ShaFinal(m, v49, l3)
						v58 = v57
					} else {
						v58 = v54
					}
					v59 = v58
				} else {
					v59 = v51
				}
				m.G0 = v49 + int32(112)
				return v59
			case 1:
				v65 = m.G0
				v67 = v65 - int32(112)
				m.G0 = v67
				v69 = F_wc_InitSha224_ex(m, v67, l5, l6)
				if v69 == int32(0) {
					v72 = F_wc_Sha256Update(m, v67, l1, l2)
					if v72 == int32(0) {
						v75 = F_wc_Sha224Final(m, v67, l3)
						v76 = v75
					} else {
						v76 = v72
					}
					F_wc_Sha224Free(m, v67)
					v78 = v76
				} else {
					v78 = v69
				}
				m.G0 = v67 + int32(112)
				return v78
			case 2:
				v84 = m.G0
				v86 = v84 - int32(112)
				m.G0 = v86
				v88 = F_wc_InitSha256_ex(m, v86, l5, l6)
				if v88 == int32(0) {
					v91 = F_wc_Sha256Update(m, v86, l1, l2)
					if v91 == int32(0) {
						v94 = F_wc_Sha256Final(m, v86, l3)
						v95 = v94
					} else {
						v95 = v91
					}
					F_wc_Sha224Free(m, v86)
					v97 = v95
				} else {
					v97 = v88
				}
				m.G0 = v86 + int32(112)
				return v97
			case 3:
				v103 = m.G0
				v105 = v103 - int32(224)
				m.G0 = v105
				v107 = F_wc_InitSha384_ex(m, v105, l5, l6)
				if v107 == int32(0) {
					v110 = F_wc_Sha512Update(m, v105, l1, l2)
					if v110 == int32(0) {
						v113 = F_wc_Sha384Final(m, v105, l3)
						v114 = v113
					} else {
						v114 = v110
					}
					F_wc_Sha512Free(m, v105)
					v116 = v114
				} else {
					v116 = v107
				}
				m.G0 = v105 + int32(224)
				return v116
			case 4:
				v122 = m.G0
				v124 = v122 - int32(224)
				m.G0 = v124
				v126 = F_wc_InitSha512_ex(m, v124, l5, l6)
				if v126 == int32(0) {
					v129 = F_wc_Sha512Update(m, v124, l1, l2)
					if v129 == int32(0) {
						v132 = F_wc_Sha512Final(m, v124, l3)
						v133 = v132
					} else {
						v133 = v129
					}
					F_wc_Sha512Free(m, v124)
					v135 = v133
				} else {
					v135 = v126
				}
				m.G0 = v124 + int32(224)
				return v135
			case 5:
				v179 = m.G0
				v181 = v179 - int32(96)
				m.G0 = v181
				v183 = F_wc_InitMd5_ex(m, v181, l5, l6)
				if v183 == int32(0) {
					v186 = F_wc_Md5Update(m, v181, l1, l2)
					if v186 == int32(0) {
						v189 = F_wc_Md5Final(m, v181, l3)
						v190 = v189
					} else {
						v190 = v186
					}
					v191 = v190
				} else {
					v191 = v183
				}
				m.G0 = v181 + int32(96)
				if v191 != 0 {
					v215 = v191
				} else {
					v198 = m.G0
					v200 = v198 - int32(112)
					m.G0 = v200
					v202 = F_wc_InitSha_ex(m, v200, l5, l6)
					if v202 == int32(0) {
						v205 = F_wc_ShaUpdate(m, v200, l1, l2)
						if v205 == int32(0) {
							v208 = F_wc_ShaFinal(m, v200, l3+int32(16))
							v209 = v208
						} else {
							v209 = v205
						}
						v210 = v209
					} else {
						v210 = v202
					}
					m.G0 = v200 + int32(112)
					v215 = v210
				}
				return v215
			case 6, 7, 8, 9, 10, 11:
				v215 = int32(-232)
				return v215
			case 12:
				v141 = m.G0
				v143 = v141 - int32(224)
				m.G0 = v143
				v145 = F_wc_InitSha512_224_ex(m, v143, l5, l6)
				if v145 == int32(0) {
					v148 = F_wc_Sha512Update(m, v143, l1, l2)
					if v148 == int32(0) {
						v151 = F_wc_Sha512_224Final(m, v143, l3)
						v152 = v151
					} else {
						v152 = v148
					}
					F_wc_Sha512_224Free(m, v143)
					v154 = v152
				} else {
					v154 = v145
				}
				m.G0 = v143 + int32(224)
				return v154
			case 13:
				v160 = m.G0
				v162 = v160 - int32(224)
				m.G0 = v162
				v164 = F_wc_InitSha512_256_ex(m, v162, l5, l6)
				if v164 == int32(0) {
					v167 = F_wc_Sha512Update(m, v162, l1, l2)
					if v167 == int32(0) {
						v170 = F_wc_Sha512_256Final(m, v162, l3)
						v171 = v170
					} else {
						v171 = v167
					}
					F_wc_Sha512_224Free(m, v162)
					v173 = v171
				} else {
					v173 = v164
				}
				m.G0 = v162 + int32(224)
				return v173
			default:
				v29 = m.G0
				v31 = v29 - int32(96)
				m.G0 = v31
				v33 = F_wc_InitMd5_ex(m, v31, l5, l6)
				if v33 == int32(0) {
					v36 = F_wc_Md5Update(m, v31, l1, l2)
					if v36 == int32(0) {
						v39 = F_wc_Md5Final(m, v31, l3)
						v40 = v39
					} else {
						v40 = v36
					}
					v41 = v40
				} else {
					v41 = v33
				}
				m.G0 = v31 + int32(96)
				return v41
			}
		}
	case 6:
		v22 = int32(48)
		if base.Ui32(l4) < base.Ui32(v22) {
			v215 = int32(-132)
			return v215
		} else {
			switch l0 - int32(4) {
			case 0:
				v47 = m.G0
				v49 = v47 - int32(112)
				m.G0 = v49
				v51 = F_wc_InitSha_ex(m, v49, l5, l6)
				if v51 == int32(0) {
					v54 = F_wc_ShaUpdate(m, v49, l1, l2)
					if v54 == int32(0) {
						v57 = F_wc_ShaFinal(m, v49, l3)
						v58 = v57
					} else {
						v58 = v54
					}
					v59 = v58
				} else {
					v59 = v51
				}
				m.G0 = v49 + int32(112)
				return v59
			case 1:
				v65 = m.G0
				v67 = v65 - int32(112)
				m.G0 = v67
				v69 = F_wc_InitSha224_ex(m, v67, l5, l6)
				if v69 == int32(0) {
					v72 = F_wc_Sha256Update(m, v67, l1, l2)
					if v72 == int32(0) {
						v75 = F_wc_Sha224Final(m, v67, l3)
						v76 = v75
					} else {
						v76 = v72
					}
					F_wc_Sha224Free(m, v67)
					v78 = v76
				} else {
					v78 = v69
				}
				m.G0 = v67 + int32(112)
				return v78
			case 2:
				v84 = m.G0
				v86 = v84 - int32(112)
				m.G0 = v86
				v88 = F_wc_InitSha256_ex(m, v86, l5, l6)
				if v88 == int32(0) {
					v91 = F_wc_Sha256Update(m, v86, l1, l2)
					if v91 == int32(0) {
						v94 = F_wc_Sha256Final(m, v86, l3)
						v95 = v94
					} else {
						v95 = v91
					}
					F_wc_Sha224Free(m, v86)
					v97 = v95
				} else {
					v97 = v88
				}
				m.G0 = v86 + int32(112)
				return v97
			case 3:
				v103 = m.G0
				v105 = v103 - int32(224)
				m.G0 = v105
				v107 = F_wc_InitSha384_ex(m, v105, l5, l6)
				if v107 == int32(0) {
					v110 = F_wc_Sha512Update(m, v105, l1, l2)
					if v110 == int32(0) {
						v113 = F_wc_Sha384Final(m, v105, l3)
						v114 = v113
					} else {
						v114 = v110
					}
					F_wc_Sha512Free(m, v105)
					v116 = v114
				} else {
					v116 = v107
				}
				m.G0 = v105 + int32(224)
				return v116
			case 4:
				v122 = m.G0
				v124 = v122 - int32(224)
				m.G0 = v124
				v126 = F_wc_InitSha512_ex(m, v124, l5, l6)
				if v126 == int32(0) {
					v129 = F_wc_Sha512Update(m, v124, l1, l2)
					if v129 == int32(0) {
						v132 = F_wc_Sha512Final(m, v124, l3)
						v133 = v132
					} else {
						v133 = v129
					}
					F_wc_Sha512Free(m, v124)
					v135 = v133
				} else {
					v135 = v126
				}
				m.G0 = v124 + int32(224)
				return v135
			case 5:
				v179 = m.G0
				v181 = v179 - int32(96)
				m.G0 = v181
				v183 = F_wc_InitMd5_ex(m, v181, l5, l6)
				if v183 == int32(0) {
					v186 = F_wc_Md5Update(m, v181, l1, l2)
					if v186 == int32(0) {
						v189 = F_wc_Md5Final(m, v181, l3)
						v190 = v189
					} else {
						v190 = v186
					}
					v191 = v190
				} else {
					v191 = v183
				}
				m.G0 = v181 + int32(96)
				if v191 != 0 {
					v215 = v191
				} else {
					v198 = m.G0
					v200 = v198 - int32(112)
					m.G0 = v200
					v202 = F_wc_InitSha_ex(m, v200, l5, l6)
					if v202 == int32(0) {
						v205 = F_wc_ShaUpdate(m, v200, l1, l2)
						if v205 == int32(0) {
							v208 = F_wc_ShaFinal(m, v200, l3+int32(16))
							v209 = v208
						} else {
							v209 = v205
						}
						v210 = v209
					} else {
						v210 = v202
					}
					m.G0 = v200 + int32(112)
					v215 = v210
				}
				return v215
			case 6, 7, 8, 9, 10, 11:
				v215 = int32(-232)
				return v215
			case 12:
				v141 = m.G0
				v143 = v141 - int32(224)
				m.G0 = v143
				v145 = F_wc_InitSha512_224_ex(m, v143, l5, l6)
				if v145 == int32(0) {
					v148 = F_wc_Sha512Update(m, v143, l1, l2)
					if v148 == int32(0) {
						v151 = F_wc_Sha512_224Final(m, v143, l3)
						v152 = v151
					} else {
						v152 = v148
					}
					F_wc_Sha512_224Free(m, v143)
					v154 = v152
				} else {
					v154 = v145
				}
				m.G0 = v143 + int32(224)
				return v154
			case 13:
				v160 = m.G0
				v162 = v160 - int32(224)
				m.G0 = v162
				v164 = F_wc_InitSha512_256_ex(m, v162, l5, l6)
				if v164 == int32(0) {
					v167 = F_wc_Sha512Update(m, v162, l1, l2)
					if v167 == int32(0) {
						v170 = F_wc_Sha512_256Final(m, v162, l3)
						v171 = v170
					} else {
						v171 = v167
					}
					F_wc_Sha512_224Free(m, v162)
					v173 = v171
				} else {
					v173 = v164
				}
				m.G0 = v162 + int32(224)
				return v173
			default:
				v29 = m.G0
				v31 = v29 - int32(96)
				m.G0 = v31
				v33 = F_wc_InitMd5_ex(m, v31, l5, l6)
				if v33 == int32(0) {
					v36 = F_wc_Md5Update(m, v31, l1, l2)
					if v36 == int32(0) {
						v39 = F_wc_Md5Final(m, v31, l3)
						v40 = v39
					} else {
						v40 = v36
					}
					v41 = v40
				} else {
					v41 = v33
				}
				m.G0 = v31 + int32(96)
				return v41
			}
		}
	case 7:
		v22 = int32(64)
		if base.Ui32(l4) < base.Ui32(v22) {
			v215 = int32(-132)
			return v215
		} else {
			switch l0 - int32(4) {
			case 0:
				v47 = m.G0
				v49 = v47 - int32(112)
				m.G0 = v49
				v51 = F_wc_InitSha_ex(m, v49, l5, l6)
				if v51 == int32(0) {
					v54 = F_wc_ShaUpdate(m, v49, l1, l2)
					if v54 == int32(0) {
						v57 = F_wc_ShaFinal(m, v49, l3)
						v58 = v57
					} else {
						v58 = v54
					}
					v59 = v58
				} else {
					v59 = v51
				}
				m.G0 = v49 + int32(112)
				return v59
			case 1:
				v65 = m.G0
				v67 = v65 - int32(112)
				m.G0 = v67
				v69 = F_wc_InitSha224_ex(m, v67, l5, l6)
				if v69 == int32(0) {
					v72 = F_wc_Sha256Update(m, v67, l1, l2)
					if v72 == int32(0) {
						v75 = F_wc_Sha224Final(m, v67, l3)
						v76 = v75
					} else {
						v76 = v72
					}
					F_wc_Sha224Free(m, v67)
					v78 = v76
				} else {
					v78 = v69
				}
				m.G0 = v67 + int32(112)
				return v78
			case 2:
				v84 = m.G0
				v86 = v84 - int32(112)
				m.G0 = v86
				v88 = F_wc_InitSha256_ex(m, v86, l5, l6)
				if v88 == int32(0) {
					v91 = F_wc_Sha256Update(m, v86, l1, l2)
					if v91 == int32(0) {
						v94 = F_wc_Sha256Final(m, v86, l3)
						v95 = v94
					} else {
						v95 = v91
					}
					F_wc_Sha224Free(m, v86)
					v97 = v95
				} else {
					v97 = v88
				}
				m.G0 = v86 + int32(112)
				return v97
			case 3:
				v103 = m.G0
				v105 = v103 - int32(224)
				m.G0 = v105
				v107 = F_wc_InitSha384_ex(m, v105, l5, l6)
				if v107 == int32(0) {
					v110 = F_wc_Sha512Update(m, v105, l1, l2)
					if v110 == int32(0) {
						v113 = F_wc_Sha384Final(m, v105, l3)
						v114 = v113
					} else {
						v114 = v110
					}
					F_wc_Sha512Free(m, v105)
					v116 = v114
				} else {
					v116 = v107
				}
				m.G0 = v105 + int32(224)
				return v116
			case 4:
				v122 = m.G0
				v124 = v122 - int32(224)
				m.G0 = v124
				v126 = F_wc_InitSha512_ex(m, v124, l5, l6)
				if v126 == int32(0) {
					v129 = F_wc_Sha512Update(m, v124, l1, l2)
					if v129 == int32(0) {
						v132 = F_wc_Sha512Final(m, v124, l3)
						v133 = v132
					} else {
						v133 = v129
					}
					F_wc_Sha512Free(m, v124)
					v135 = v133
				} else {
					v135 = v126
				}
				m.G0 = v124 + int32(224)
				return v135
			case 5:
				v179 = m.G0
				v181 = v179 - int32(96)
				m.G0 = v181
				v183 = F_wc_InitMd5_ex(m, v181, l5, l6)
				if v183 == int32(0) {
					v186 = F_wc_Md5Update(m, v181, l1, l2)
					if v186 == int32(0) {
						v189 = F_wc_Md5Final(m, v181, l3)
						v190 = v189
					} else {
						v190 = v186
					}
					v191 = v190
				} else {
					v191 = v183
				}
				m.G0 = v181 + int32(96)
				if v191 != 0 {
					v215 = v191
				} else {
					v198 = m.G0
					v200 = v198 - int32(112)
					m.G0 = v200
					v202 = F_wc_InitSha_ex(m, v200, l5, l6)
					if v202 == int32(0) {
						v205 = F_wc_ShaUpdate(m, v200, l1, l2)
						if v205 == int32(0) {
							v208 = F_wc_ShaFinal(m, v200, l3+int32(16))
							v209 = v208
						} else {
							v209 = v205
						}
						v210 = v209
					} else {
						v210 = v202
					}
					m.G0 = v200 + int32(112)
					v215 = v210
				}
				return v215
			case 6, 7, 8, 9, 10, 11:
				v215 = int32(-232)
				return v215
			case 12:
				v141 = m.G0
				v143 = v141 - int32(224)
				m.G0 = v143
				v145 = F_wc_InitSha512_224_ex(m, v143, l5, l6)
				if v145 == int32(0) {
					v148 = F_wc_Sha512Update(m, v143, l1, l2)
					if v148 == int32(0) {
						v151 = F_wc_Sha512_224Final(m, v143, l3)
						v152 = v151
					} else {
						v152 = v148
					}
					F_wc_Sha512_224Free(m, v143)
					v154 = v152
				} else {
					v154 = v145
				}
				m.G0 = v143 + int32(224)
				return v154
			case 13:
				v160 = m.G0
				v162 = v160 - int32(224)
				m.G0 = v162
				v164 = F_wc_InitSha512_256_ex(m, v162, l5, l6)
				if v164 == int32(0) {
					v167 = F_wc_Sha512Update(m, v162, l1, l2)
					if v167 == int32(0) {
						v170 = F_wc_Sha512_256Final(m, v162, l3)
						v171 = v170
					} else {
						v171 = v167
					}
					F_wc_Sha512_224Free(m, v162)
					v173 = v171
				} else {
					v173 = v164
				}
				m.G0 = v162 + int32(224)
				return v173
			default:
				v29 = m.G0
				v31 = v29 - int32(96)
				m.G0 = v31
				v33 = F_wc_InitMd5_ex(m, v31, l5, l6)
				if v33 == int32(0) {
					v36 = F_wc_Md5Update(m, v31, l1, l2)
					if v36 == int32(0) {
						v39 = F_wc_Md5Final(m, v31, l3)
						v40 = v39
					} else {
						v40 = v36
					}
					v41 = v40
				} else {
					v41 = v33
				}
				m.G0 = v31 + int32(96)
				return v41
			}
		}
	case 8:
		v22 = int32(36)
		if base.Ui32(l4) < base.Ui32(v22) {
			v215 = int32(-132)
			return v215
		} else {
			switch l0 - int32(4) {
			case 0:
				v47 = m.G0
				v49 = v47 - int32(112)
				m.G0 = v49
				v51 = F_wc_InitSha_ex(m, v49, l5, l6)
				if v51 == int32(0) {
					v54 = F_wc_ShaUpdate(m, v49, l1, l2)
					if v54 == int32(0) {
						v57 = F_wc_ShaFinal(m, v49, l3)
						v58 = v57
					} else {
						v58 = v54
					}
					v59 = v58
				} else {
					v59 = v51
				}
				m.G0 = v49 + int32(112)
				return v59
			case 1:
				v65 = m.G0
				v67 = v65 - int32(112)
				m.G0 = v67
				v69 = F_wc_InitSha224_ex(m, v67, l5, l6)
				if v69 == int32(0) {
					v72 = F_wc_Sha256Update(m, v67, l1, l2)
					if v72 == int32(0) {
						v75 = F_wc_Sha224Final(m, v67, l3)
						v76 = v75
					} else {
						v76 = v72
					}
					F_wc_Sha224Free(m, v67)
					v78 = v76
				} else {
					v78 = v69
				}
				m.G0 = v67 + int32(112)
				return v78
			case 2:
				v84 = m.G0
				v86 = v84 - int32(112)
				m.G0 = v86
				v88 = F_wc_InitSha256_ex(m, v86, l5, l6)
				if v88 == int32(0) {
					v91 = F_wc_Sha256Update(m, v86, l1, l2)
					if v91 == int32(0) {
						v94 = F_wc_Sha256Final(m, v86, l3)
						v95 = v94
					} else {
						v95 = v91
					}
					F_wc_Sha224Free(m, v86)
					v97 = v95
				} else {
					v97 = v88
				}
				m.G0 = v86 + int32(112)
				return v97
			case 3:
				v103 = m.G0
				v105 = v103 - int32(224)
				m.G0 = v105
				v107 = F_wc_InitSha384_ex(m, v105, l5, l6)
				if v107 == int32(0) {
					v110 = F_wc_Sha512Update(m, v105, l1, l2)
					if v110 == int32(0) {
						v113 = F_wc_Sha384Final(m, v105, l3)
						v114 = v113
					} else {
						v114 = v110
					}
					F_wc_Sha512Free(m, v105)
					v116 = v114
				} else {
					v116 = v107
				}
				m.G0 = v105 + int32(224)
				return v116
			case 4:
				v122 = m.G0
				v124 = v122 - int32(224)
				m.G0 = v124
				v126 = F_wc_InitSha512_ex(m, v124, l5, l6)
				if v126 == int32(0) {
					v129 = F_wc_Sha512Update(m, v124, l1, l2)
					if v129 == int32(0) {
						v132 = F_wc_Sha512Final(m, v124, l3)
						v133 = v132
					} else {
						v133 = v129
					}
					F_wc_Sha512Free(m, v124)
					v135 = v133
				} else {
					v135 = v126
				}
				m.G0 = v124 + int32(224)
				return v135
			case 5:
				v179 = m.G0
				v181 = v179 - int32(96)
				m.G0 = v181
				v183 = F_wc_InitMd5_ex(m, v181, l5, l6)
				if v183 == int32(0) {
					v186 = F_wc_Md5Update(m, v181, l1, l2)
					if v186 == int32(0) {
						v189 = F_wc_Md5Final(m, v181, l3)
						v190 = v189
					} else {
						v190 = v186
					}
					v191 = v190
				} else {
					v191 = v183
				}
				m.G0 = v181 + int32(96)
				if v191 != 0 {
					v215 = v191
				} else {
					v198 = m.G0
					v200 = v198 - int32(112)
					m.G0 = v200
					v202 = F_wc_InitSha_ex(m, v200, l5, l6)
					if v202 == int32(0) {
						v205 = F_wc_ShaUpdate(m, v200, l1, l2)
						if v205 == int32(0) {
							v208 = F_wc_ShaFinal(m, v200, l3+int32(16))
							v209 = v208
						} else {
							v209 = v205
						}
						v210 = v209
					} else {
						v210 = v202
					}
					m.G0 = v200 + int32(112)
					v215 = v210
				}
				return v215
			case 6, 7, 8, 9, 10, 11:
				v215 = int32(-232)
				return v215
			case 12:
				v141 = m.G0
				v143 = v141 - int32(224)
				m.G0 = v143
				v145 = F_wc_InitSha512_224_ex(m, v143, l5, l6)
				if v145 == int32(0) {
					v148 = F_wc_Sha512Update(m, v143, l1, l2)
					if v148 == int32(0) {
						v151 = F_wc_Sha512_224Final(m, v143, l3)
						v152 = v151
					} else {
						v152 = v148
					}
					F_wc_Sha512_224Free(m, v143)
					v154 = v152
				} else {
					v154 = v145
				}
				m.G0 = v143 + int32(224)
				return v154
			case 13:
				v160 = m.G0
				v162 = v160 - int32(224)
				m.G0 = v162
				v164 = F_wc_InitSha512_256_ex(m, v162, l5, l6)
				if v164 == int32(0) {
					v167 = F_wc_Sha512Update(m, v162, l1, l2)
					if v167 == int32(0) {
						v170 = F_wc_Sha512_256Final(m, v162, l3)
						v171 = v170
					} else {
						v171 = v167
					}
					F_wc_Sha512_224Free(m, v162)
					v173 = v171
				} else {
					v173 = v164
				}
				m.G0 = v162 + int32(224)
				return v173
			default:
				v29 = m.G0
				v31 = v29 - int32(96)
				m.G0 = v31
				v33 = F_wc_InitMd5_ex(m, v31, l5, l6)
				if v33 == int32(0) {
					v36 = F_wc_Md5Update(m, v31, l1, l2)
					if v36 == int32(0) {
						v39 = F_wc_Md5Final(m, v31, l3)
						v40 = v39
					} else {
						v40 = v36
					}
					v41 = v40
				} else {
					v41 = v33
				}
				m.G0 = v31 + int32(96)
				return v41
			}
		}
	default:
		return int32(-173)
	}
}
func F_wc_InitDhKey(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v66 int32
	_ = v66
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6180, 8))) = int64(0)
		v9 = l0 + int32(2060)
		v11 = l0 + int32(4120)
		if l0 != 0 {
			v15 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v15)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v15
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v15)
			v21 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v21)
		} else {
		}
		if v9 != 0 {
			v23 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v23)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v23
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 1))) = uint8(v23)
			v29 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2, 2))) = uint16(v29)
		} else {
		}
		if v11 != 0 {
			v31 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v31)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v31
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 1))) = uint8(v31)
			v37 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))) = uint16(v37)
		} else {
		}
		v66 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6184, 4))) = v66
		return v66
	}
}
func F_wc_InitRng(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = int32(0)
	v5 = F__InitRng(m, l0, v2, v2, v2)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wc_InitRngNonce(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__InitRng(m, l0, l1, l2, int32(0))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F_wc_InitRsaKey_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	if l0 == int32(0) {
		return int32(-173)
	} else {
		base.MemoryFill(m, l0, int32(0), int32(16508))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16480, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16488, 4))) = int32(-1)
		v16 = l0 + int32(2060)
		if l0 != 0 {
			v21 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v21)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v21
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v21)
			v27 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v27)
		} else {
		}
		if v16 != 0 {
			v29 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v29
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))) = uint8(v29)
			v35 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2, 2))) = uint16(v35)
		} else {
		}
		v72 = l0 + int32(4120)
		v74 = l0 + int32(6180)
		v76 = l0 + int32(8240)
		v78 = l0 + int32(10300)
		v80 = l0 + int32(12360)
		v82 = l0 + int32(14420)
		if v72 != 0 {
			v83 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 2))) = uint16(v83)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = v83
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 1))) = uint8(v83)
			v89 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 2, 2))) = uint16(v89)
		} else {
		}
		if v74 != 0 {
			v91 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))) = uint16(v91)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v91
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 1))) = uint8(v91)
			v97 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))) = uint16(v97)
		} else {
		}
		if v76 != 0 {
			v99 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 2))) = uint16(v99)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = v99
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 1))) = uint8(v99)
			v105 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 2, 2))) = uint16(v105)
		} else {
		}
		if v78 != 0 {
			v107 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))) = uint16(v107)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4))) = v107
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 1))) = uint8(v107)
			v113 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 2, 2))) = uint16(v113)
		} else {
		}
		if v80 != 0 {
			v115 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 2))) = uint16(v115)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4))) = v115
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 1))) = uint8(v115)
			v121 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 2, 2))) = uint16(v121)
		} else {
		}
		if v82 != 0 {
			v123 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 2))) = uint16(v123)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4))) = v123
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 1))) = uint8(v123)
			v129 = int32(513)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 2, 2))) = uint16(v129)
		} else {
		}
		return int32(0)
	}
}
func F_wc_InitSha256_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	if l0 == int32(0) {
		return int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = l1
		v9 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v9
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
		v13, v13__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
		base.Simd_p_v128_store(m, l0, int32(16), v13, v13__h)
		v16, v16__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
		base.Simd_p_v128_store(m, l0, v9, v16, v16__h)
		return v9
	}
}
func F_wc_MakeRsaKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v270 int64
	_ = v270
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v303 int64
	_ = v303
	var v304 int64
	_ = v304
	var v306 int64
	_ = v306
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int64
	_ = v313
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v368 int32
	_ = v368
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v521 int32
	_ = v521
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v550 int64
	_ = v550
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v566 int32
	_ = v566
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v583 int64
	_ = v583
	var v584 int64
	_ = v584
	var v586 int64
	_ = v586
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int64
	_ = v593
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v617 int32
	_ = v617
	var v624 int32
	_ = v624
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v656 int32
	_ = v656
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v679 int32
	_ = v679
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v701 int32
	_ = v701
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v772 int32
	_ = v772
	var v778 int32
	_ = v778
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v805 int32
	_ = v805
	var v818 int32
	_ = v818
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v839 int32
	_ = v839
	var v843 int32
	_ = v843
	var v847 int64
	_ = v847
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v863 int32
	_ = v863
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v880 int64
	_ = v880
	var v881 int64
	_ = v881
	var v883 int64
	_ = v883
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int64
	_ = v890
	var v896 int32
	_ = v896
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v914 int32
	_ = v914
	var v921 int32
	_ = v921
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v944 int32
	_ = v944
	var v946 int32
	_ = v946
	var v953 int32
	_ = v953
	var v966 int32
	_ = v966
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v976 int32
	_ = v976
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v993 int32
	_ = v993
	var v998 int32
	_ = v998
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1017 int32
	_ = v1017
	var v1020 int32
	_ = v1020
	var v1028 int32
	_ = v1028
	var v1034 int32
	_ = v1034
	var v1049 int32
	_ = v1049
	var v1058 int32
	_ = v1058
	var v1065 int32
	_ = v1065
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1070 int32
	_ = v1070
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1082 int32
	_ = v1082
	var v1089 int32
	_ = v1089
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1101 int32
	_ = v1101
	var v1103 int32
	_ = v1103
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1113 int32
	_ = v1113
	var v1119 int32
	_ = v1119
	var v1120 int32
	_ = v1120
	var v1128 int32
	_ = v1128
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1136 int32
	_ = v1136
	var v1138 int32
	_ = v1138
	var v1146 int32
	_ = v1146
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1155 int32
	_ = v1155
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1161 int32
	_ = v1161
	var v1169 int32
	_ = v1169
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1178 int32
	_ = v1178
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1184 int32
	_ = v1184
	var v1189 int32
	_ = v1189
	var v1203 int32
	_ = v1203
	var v1211 int32
	_ = v1211
	var v1215 int32
	_ = v1215
	var v1226 int32
	_ = v1226
	var v1230 int32
	_ = v1230
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1256 int32
	_ = v1256
	var v1265 int32
	_ = v1265
	var v1267 int32
	_ = v1267
	var v1270 int32
	_ = v1270
	var v1273 int32
	_ = v1273
	var v1275 int32
	_ = v1275
	var v1276 int32
	_ = v1276
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1299 int32
	_ = v1299
	var v1308 int32
	_ = v1308
	var v1310 int32
	_ = v1310
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1342 int32
	_ = v1342
	var v1351 int32
	_ = v1351
	var v1353 int32
	_ = v1353
	var v1360 int32
	_ = v1360
	var v1362 int32
	_ = v1362
	var v1364 int32
	_ = v1364
	var v1366 int32
	_ = v1366
	var v1368 int32
	_ = v1368
	var v1374 int32
	_ = v1374
	var v1376 int32
	_ = v1376
	var v1382 int32
	_ = v1382
	var v1384 int32
	_ = v1384
	var v1390 int32
	_ = v1390
	var v1392 int32
	_ = v1392
	var v1398 int32
	_ = v1398
	var v1400 int32
	_ = v1400
	var v1406 int32
	_ = v1406
	var v1418 int32
	_ = v1418
	var v1420 int32
	_ = v1420
	var v1422 int32
	_ = v1422
	var v1426 int32
	_ = v1426
	var v1432 int32
	_ = v1432
	var v1434 int32
	_ = v1434
	var v1440 int32
	_ = v1440
	var v1442 int32
	_ = v1442
	var v1448 int32
	_ = v1448
	var v1476 int32
	_ = v1476
	var v1477 int32
	_ = v1477
	var v1479 int32
	_ = v1479
	var v1485 int32
	_ = v1485
	var v1490 int32
	_ = v1490
	var v1491 int32
	_ = v1491
	var v1492 int32
	_ = v1492
	var v1496 int32
	_ = v1496
	var v1498 int32
	_ = v1498
	var v1506 int32
	_ = v1506
	var v1508 int32
	_ = v1508
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1518 int32
	_ = v1518
	var v1520 int32
	_ = v1520
	var v1527 int32
	_ = v1527
	var v1529 int32
	_ = v1529
	var v1531 int32
	_ = v1531
	var v1535 int32
	_ = v1535
	var v1540 int32
	_ = v1540
	var v1542 int32
	_ = v1542
	var v1546 int32
	_ = v1546
	var v1548 int32
	_ = v1548
	var v1549 int32
	_ = v1549
	var v1561 int32
	_ = v1561
	var v1568 int32
	_ = v1568
	var v1569 int32
	_ = v1569
	var v1576 int32
	_ = v1576
	var v1579 int32
	_ = v1579
	var v1585 int32
	_ = v1585
	var v1590 int32
	_ = v1590
	var v1591 int32
	_ = v1591
	var v1593 int32
	_ = v1593
	var v1601 int32
	_ = v1601
	var v1603 int32
	_ = v1603
	var v1605 int32
	_ = v1605
	var v1609 int32
	_ = v1609
	var v1612 int32
	_ = v1612
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1624 int32
	_ = v1624
	var v1626 int32
	_ = v1626
	var v1633 int32
	_ = v1633
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1644 int32
	_ = v1644
	var v1655 int32
	_ = v1655
	var v1657 int32
	_ = v1657
	var v1664 int32
	_ = v1664
	var v1666 int32
	_ = v1666
	var v1673 int32
	_ = v1673
	var v1678 int32
	_ = v1678
	var v1679 int32
	_ = v1679
	var v1694 int32
	_ = v1694
	var v1698 int32
	_ = v1698
	var v1702 int32
	_ = v1702
	var v1714 int32
	_ = v1714
	var v1716 int32
	_ = v1716
	var v1718 int32
	_ = v1718
	var v1736 int32
	_ = v1736
	var v1748 int32
	_ = v1748
	var v1750 int32
	_ = v1750
	var v1751 int32
	_ = v1751
	var v1753 int32
	_ = v1753
	var v1759 int32
	_ = v1759
	var v1764 int32
	_ = v1764
	var v1765 int32
	_ = v1765
	var v1766 int32
	_ = v1766
	var v1770 int32
	_ = v1770
	var v1772 int32
	_ = v1772
	var v1780 int32
	_ = v1780
	var v1782 int32
	_ = v1782
	var v1786 int32
	_ = v1786
	var v1787 int32
	_ = v1787
	var v1792 int32
	_ = v1792
	var v1794 int32
	_ = v1794
	var v1801 int32
	_ = v1801
	var v1803 int32
	_ = v1803
	var v1805 int32
	_ = v1805
	var v1809 int32
	_ = v1809
	var v1814 int32
	_ = v1814
	var v1816 int32
	_ = v1816
	var v1820 int32
	_ = v1820
	var v1822 int32
	_ = v1822
	var v1823 int32
	_ = v1823
	var v1835 int32
	_ = v1835
	var v1842 int32
	_ = v1842
	var v1843 int32
	_ = v1843
	var v1850 int32
	_ = v1850
	var v1853 int32
	_ = v1853
	var v1859 int32
	_ = v1859
	var v1864 int32
	_ = v1864
	var v1865 int32
	_ = v1865
	var v1867 int32
	_ = v1867
	var v1875 int32
	_ = v1875
	var v1877 int32
	_ = v1877
	var v1879 int32
	_ = v1879
	var v1883 int32
	_ = v1883
	var v1886 int32
	_ = v1886
	var v1891 int32
	_ = v1891
	var v1892 int32
	_ = v1892
	var v1898 int32
	_ = v1898
	var v1900 int32
	_ = v1900
	var v1907 int32
	_ = v1907
	var v1914 int32
	_ = v1914
	var v1915 int32
	_ = v1915
	var v1918 int32
	_ = v1918
	var v1929 int32
	_ = v1929
	var v1931 int32
	_ = v1931
	var v1938 int32
	_ = v1938
	var v1940 int32
	_ = v1940
	var v1947 int32
	_ = v1947
	var v1952 int32
	_ = v1952
	var v1953 int32
	_ = v1953
	var v1968 int32
	_ = v1968
	var v1972 int32
	_ = v1972
	var v1976 int32
	_ = v1976
	var v1988 int32
	_ = v1988
	var v1990 int32
	_ = v1990
	var v1992 int32
	_ = v1992
	var v2010 int32
	_ = v2010
	var v2022 int32
	_ = v2022
	var v2024 int32
	_ = v2024
	var v2026 int32
	_ = v2026
	var v2028 int32
	_ = v2028
	var v2032 int32
	_ = v2032
	var v2039 int32
	_ = v2039
	var v2040 int32
	_ = v2040
	var v2041 int32
	_ = v2041
	var v2045 int32
	_ = v2045
	var v2048 int32
	_ = v2048
	var v2055 int32
	_ = v2055
	var v2056 int32
	_ = v2056
	var v2060 int32
	_ = v2060
	var v2061 int32
	_ = v2061
	var v2064 int32
	_ = v2064
	var v2067 int32
	_ = v2067
	var v2073 int32
	_ = v2073
	var v2080 int32
	_ = v2080
	var v2082 int32
	_ = v2082
	var v2086 int32
	_ = v2086
	var v2087 int32
	_ = v2087
	var v2088 int32
	_ = v2088
	var v2089 int32
	_ = v2089
	var v2091 int32
	_ = v2091
	var v2112 int32
	_ = v2112
	var v2118 int32
	_ = v2118
	var v2121 int32
	_ = v2121
	var v2125 int32
	_ = v2125
	var v2129 int32
	_ = v2129
	var v2130 int32
	_ = v2130
	var v2141 int32
	_ = v2141
	var v2149 int32
	_ = v2149
	var v2154 int32
	_ = v2154
	var v2155 int32
	_ = v2155
	var v2163 int32
	_ = v2163
	var v2174 int32
	_ = v2174
	var v2180 int32
	_ = v2180
	var v2186 int32
	_ = v2186
	var v2188 int32
	_ = v2188
	var v2189 int32
	_ = v2189
	var v2192 int32
	_ = v2192
	var v2193 int32
	_ = v2193
	var v2197 int32
	_ = v2197
	var v2198 int32
	_ = v2198
	var v2209 int32
	_ = v2209
	var v2217 int32
	_ = v2217
	var v2218 int32
	_ = v2218
	var v2222 int32
	_ = v2222
	var v2223 int32
	_ = v2223
	var v2231 int32
	_ = v2231
	var v2242 int32
	_ = v2242
	var v2245 int32
	_ = v2245
	var v2246 int32
	_ = v2246
	var v2249 int32
	_ = v2249
	var v2252 int32
	_ = v2252
	var v2256 int32
	_ = v2256
	var v2260 int32
	_ = v2260
	var v2261 int32
	_ = v2261
	var v2262 int32
	_ = v2262
	var v2263 int32
	_ = v2263
	var v2269 int32
	_ = v2269
	var v2276 int32
	_ = v2276
	var v2277 int32
	_ = v2277
	var v2278 int32
	_ = v2278
	var v2282 int32
	_ = v2282
	var v2285 int32
	_ = v2285
	var v2292 int32
	_ = v2292
	var v2293 int32
	_ = v2293
	var v2297 int32
	_ = v2297
	var v2298 int32
	_ = v2298
	var v2301 int32
	_ = v2301
	var v2304 int32
	_ = v2304
	var v2309 int32
	_ = v2309
	var v2311 int32
	_ = v2311
	var v2313 int32
	_ = v2313
	var v2323 int32
	_ = v2323
	var v2324 int32
	_ = v2324
	var v2325 int32
	_ = v2325
	var v2328 int32
	_ = v2328
	var v2329 int32
	_ = v2329
	var v2333 int32
	_ = v2333
	var v2340 int32
	_ = v2340
	var v2342 int32
	_ = v2342
	var v2344 int32
	_ = v2344
	var v2348 int32
	_ = v2348
	var v2355 int32
	_ = v2355
	var v2356 int32
	_ = v2356
	var v2357 int32
	_ = v2357
	var v2361 int32
	_ = v2361
	var v2364 int32
	_ = v2364
	var v2371 int32
	_ = v2371
	var v2372 int32
	_ = v2372
	var v2376 int32
	_ = v2376
	var v2377 int32
	_ = v2377
	var v2380 int32
	_ = v2380
	var v2383 int32
	_ = v2383
	var v2387 int32
	_ = v2387
	var v2390 int32
	_ = v2390
	var v2397 int32
	_ = v2397
	var v2402 int32
	_ = v2402
	var v2403 int32
	_ = v2403
	var v2408 int32
	_ = v2408
	var v2409 int32
	_ = v2409
	var v2411 int32
	_ = v2411
	var v2414 int32
	_ = v2414
	var v2415 int32
	_ = v2415
	var v2419 int32
	_ = v2419
	var v2421 int32
	_ = v2421
	var v2424 int32
	_ = v2424
	var v2431 int32
	_ = v2431
	var v2436 int32
	_ = v2436
	var v2437 int32
	_ = v2437
	var v2442 int32
	_ = v2442
	var v2443 int32
	_ = v2443
	var v2445 int32
	_ = v2445
	var v2448 int32
	_ = v2448
	var v2449 int32
	_ = v2449
	var v2453 int32
	_ = v2453
	var v2455 int32
	_ = v2455
	var v2456 int32
	_ = v2456
	var v2458 int32
	_ = v2458
	var v2464 int32
	_ = v2464
	var v2469 int32
	_ = v2469
	var v2470 int32
	_ = v2470
	var v2471 int32
	_ = v2471
	var v2475 int32
	_ = v2475
	var v2477 int32
	_ = v2477
	var v2485 int32
	_ = v2485
	var v2487 int32
	_ = v2487
	var v2491 int32
	_ = v2491
	var v2492 int32
	_ = v2492
	var v2497 int32
	_ = v2497
	var v2499 int32
	_ = v2499
	var v2506 int32
	_ = v2506
	var v2508 int32
	_ = v2508
	var v2510 int32
	_ = v2510
	var v2514 int32
	_ = v2514
	var v2519 int32
	_ = v2519
	var v2521 int32
	_ = v2521
	var v2525 int32
	_ = v2525
	var v2527 int32
	_ = v2527
	var v2528 int32
	_ = v2528
	var v2540 int32
	_ = v2540
	var v2547 int32
	_ = v2547
	var v2548 int32
	_ = v2548
	var v2555 int32
	_ = v2555
	var v2558 int32
	_ = v2558
	var v2564 int32
	_ = v2564
	var v2569 int32
	_ = v2569
	var v2570 int32
	_ = v2570
	var v2572 int32
	_ = v2572
	var v2580 int32
	_ = v2580
	var v2582 int32
	_ = v2582
	var v2584 int32
	_ = v2584
	var v2588 int32
	_ = v2588
	var v2591 int32
	_ = v2591
	var v2596 int32
	_ = v2596
	var v2597 int32
	_ = v2597
	var v2603 int32
	_ = v2603
	var v2605 int32
	_ = v2605
	var v2612 int32
	_ = v2612
	var v2619 int32
	_ = v2619
	var v2620 int32
	_ = v2620
	var v2623 int32
	_ = v2623
	var v2634 int32
	_ = v2634
	var v2636 int32
	_ = v2636
	var v2643 int32
	_ = v2643
	var v2645 int32
	_ = v2645
	var v2652 int32
	_ = v2652
	var v2657 int32
	_ = v2657
	var v2658 int32
	_ = v2658
	var v2673 int32
	_ = v2673
	var v2677 int32
	_ = v2677
	var v2681 int32
	_ = v2681
	var v2693 int32
	_ = v2693
	var v2695 int32
	_ = v2695
	var v2697 int32
	_ = v2697
	var v2715 int32
	_ = v2715
	var v2727 int32
	_ = v2727
	var v2729 int32
	_ = v2729
	var v2731 int32
	_ = v2731
	var v2733 int32
	_ = v2733
	var v2735 int32
	_ = v2735
	var v2744 int32
	_ = v2744
	var v2745 int32
	_ = v2745
	var v2746 int32
	_ = v2746
	var v2748 int32
	_ = v2748
	var v2749 int32
	_ = v2749
	var v2758 int32
	_ = v2758
	var v2759 int32
	_ = v2759
	var v2761 int32
	_ = v2761
	var v2762 int32
	_ = v2762
	var v2764 int32
	_ = v2764
	var v2765 int32
	_ = v2765
	var v2772 int32
	_ = v2772
	var v2781 int32
	_ = v2781
	var v2783 int32
	_ = v2783
	var v2786 int32
	_ = v2786
	var v2789 int32
	_ = v2789
	var v2790 int32
	_ = v2790
	var v2799 int32
	_ = v2799
	var v2800 int32
	_ = v2800
	var v2802 int32
	_ = v2802
	var v2803 int32
	_ = v2803
	var v2805 int32
	_ = v2805
	var v2806 int32
	_ = v2806
	var v2813 int32
	_ = v2813
	var v2822 int32
	_ = v2822
	var v2824 int32
	_ = v2824
	var v2827 int32
	_ = v2827
	var v2829 int32
	_ = v2829
	var v2838 int32
	_ = v2838
	var v2840 int32
	_ = v2840
	var v2848 int32
	_ = v2848
	var v2852 int32
	_ = v2852
	var v2854 int32
	_ = v2854
	var v2855 int32
	_ = v2855
	var v2857 int32
	_ = v2857
	var v2864 int32
	_ = v2864
	var v2867 int32
	_ = v2867
	var v2874 int32
	_ = v2874
	var v2877 int32
	_ = v2877
	var v2884 int32
	_ = v2884
	var v2887 int32
	_ = v2887
	var v2894 int32
	_ = v2894
	var v2900 int32
	_ = v2900
	var v2901 int32
	_ = v2901
	var v2905 int32
	_ = v2905
	var v2911 int32
	_ = v2911
	var v2912 int32
	_ = v2912
	var v2920 int32
	_ = v2920
	var v2924 int32
	_ = v2924
	var v2934 int32
	_ = v2934
	var v2938 int32
	_ = v2938
	var v2940 int32
	_ = v2940
	var v2941 int32
	_ = v2941
	var v2943 int32
	_ = v2943
	var v2950 int32
	_ = v2950
	var v2953 int32
	_ = v2953
	var v2960 int32
	_ = v2960
	var v2963 int32
	_ = v2963
	var v2970 int32
	_ = v2970
	var v2973 int32
	_ = v2973
	var v2980 int32
	_ = v2980
	var v2986 int32
	_ = v2986
	var v2987 int32
	_ = v2987
	var v2991 int32
	_ = v2991
	var v2997 int32
	_ = v2997
	var v2998 int32
	_ = v2998
	var v3006 int32
	_ = v3006
	var v3010 int32
	_ = v3010
	var v3020 int32
	_ = v3020
	var v3024 int32
	_ = v3024
	var v3026 int32
	_ = v3026
	var v3027 int32
	_ = v3027
	var v3029 int32
	_ = v3029
	var v3036 int32
	_ = v3036
	var v3039 int32
	_ = v3039
	var v3046 int32
	_ = v3046
	var v3049 int32
	_ = v3049
	var v3056 int32
	_ = v3056
	var v3059 int32
	_ = v3059
	var v3066 int32
	_ = v3066
	var v3072 int32
	_ = v3072
	var v3073 int32
	_ = v3073
	var v3077 int32
	_ = v3077
	var v3083 int32
	_ = v3083
	var v3084 int32
	_ = v3084
	var v3092 int32
	_ = v3092
	var v3096 int32
	_ = v3096
	var v3106 int32
	_ = v3106
	var v3110 int32
	_ = v3110
	var v3112 int32
	_ = v3112
	var v3113 int32
	_ = v3113
	var v3115 int32
	_ = v3115
	var v3122 int32
	_ = v3122
	var v3125 int32
	_ = v3125
	var v3132 int32
	_ = v3132
	var v3135 int32
	_ = v3135
	var v3142 int32
	_ = v3142
	var v3145 int32
	_ = v3145
	var v3152 int32
	_ = v3152
	var v3158 int32
	_ = v3158
	var v3159 int32
	_ = v3159
	var v3163 int32
	_ = v3163
	var v3169 int32
	_ = v3169
	var v3170 int32
	_ = v3170
	var v3178 int32
	_ = v3178
	var v3182 int32
	_ = v3182
	var v3192 int32
	_ = v3192
	var v3196 int32
	_ = v3196
	var v3198 int32
	_ = v3198
	var v3199 int32
	_ = v3199
	var v3201 int32
	_ = v3201
	var v3208 int32
	_ = v3208
	var v3211 int32
	_ = v3211
	var v3218 int32
	_ = v3218
	var v3221 int32
	_ = v3221
	var v3228 int32
	_ = v3228
	var v3231 int32
	_ = v3231
	var v3238 int32
	_ = v3238
	var v3244 int32
	_ = v3244
	var v3245 int32
	_ = v3245
	var v3249 int32
	_ = v3249
	var v3255 int32
	_ = v3255
	var v3256 int32
	_ = v3256
	var v3264 int32
	_ = v3264
	var v3268 int32
	_ = v3268
	var v3278 int32
	_ = v3278
	var v3279 int32
	_ = v3279
	var v3286 int32
	_ = v3286
	v15 = m.G0
	v17 = v15 - int32(10304)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
	v21 = int32(-173)
	if base.Ui32(l1-int32(8193)) < base.Ui32(int32(-6145)) {
		v3286 = v21
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(10304)
	return v3286
L2:
	;
	if l0 == int32(0) {
		v3286 = v21
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l3 == int32(0) {
		v3286 = v21
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l2 < int32(3) {
		v3286 = v21
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l2&int32(1) == int32(0) {
		v3286 = v21
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v36 = int32(0)
	v38 = v17 + int32(8244)
	v40 = v17 + int32(6184)
	v42 = v17 + int32(4124)
	v44 = v17 + int32(2064)
	v46 = v17 + int32(4)
	if v38 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v382|v392 != 0 {
		goto L82
	} else {
		goto L83
	}
L8:
	;
	goto L28
L9:
	;
	v48 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v48
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v48)
	v54 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 2))) = uint16(v54)
	goto L11
L10:
	;
	goto L11
L11:
	;
	if v40 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v56 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))) = uint16(v56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4))) = v56
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 1))) = uint8(v56)
	v62 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 2))) = uint16(v62)
	goto L14
L13:
	;
	goto L14
L14:
	;
	if v42 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v64 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v64
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 1))) = uint8(v64)
	v70 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 2))) = uint16(v70)
	goto L17
L16:
	;
	goto L17
L17:
	;
	if v44 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v72 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 2))) = uint16(v72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = v72
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 1))) = uint8(v72)
	v78 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2, 2))) = uint16(v78)
	goto L20
L19:
	;
	goto L20
L20:
	;
	if v46 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v80 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))) = uint16(v80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4))) = v80
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 1))) = uint8(v80)
	v86 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 2, 2))) = uint16(v86)
	goto L23
L22:
	;
	goto L23
L23:
	;
	goto L25
L25:
	;
	goto L26
L26:
	;
	goto L8
L28:
	;
	goto L29
L29:
	;
	v99 = int32(4)
	v100 = int32(base.Ui32(l1) >> (uint(v99) % 32))
	v102 = v17 + v99
	if v102 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v113 != 0 {
		v382 = v113
		v383 = v36
		goto L7
	} else {
		goto L34
	}
L31:
	;
	v113 = int32(-98)
	goto L30
L32:
	;
	goto L33
L33:
	;
	v106 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 1))) = uint8(v106)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4))) = l2
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))) = uint16(base.B2i32(l2 != v106))
	v113 = v106
	goto L30
L34:
	;
	v114 = F_wolfSSL_Malloc(m, v100)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	return int32(0)
L36:
	;
	if v114 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v382 = int32(-125)
	v383 = v36
	goto L7
L38:
	;
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
	v123 = F_wc_RNG_GenerateBlock(m, l3, v114, v100)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L35
	} else {
		goto L41
	}
L40:
	;
	v382 = v368
	v383 = v114
	goto L7
L41:
	;
	if v123 != 0 {
		v368 = v123
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v127 = v100 + v114 - int32(1)
	goto L43
L43:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	v144 = v142 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))) = uint8(v144)
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	v148 = v146 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))) = uint8(v148)
	v151 = v17 + int32(8244)
	v158 = m.G0
	v160 = v158 - int32(16)
	v161 = int32(-98)
	if v151 == int32(0) {
		v344 = v161
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v368 = v359
	goto L40
L45:
	;
	if v344 != 0 {
		v368 = v344
		goto L40
	} else {
		goto L74
	}
L46:
	;
	goto L45
L47:
	;
	if v100 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v165 = v114
	goto L50
L49:
	;
	v165 = int32(1)
	goto L50
L50:
	;
	if v165 == int32(0) {
		v344 = v161
		goto L46
	} else {
		goto L51
	}
L51:
	;
	v168 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 2, 2))))
	if base.Ui32(v168<<(uint(int32(2))%32)) < base.Ui32(v100) {
		v344 = v161
		goto L46
	} else {
		goto L52
	}
L52:
	;
	v173 = v100 + int32(3)
	v175 = int32(base.Ui32(v173) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))) = uint16(v175)
	v178 = v100 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v100) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v186 = v173
	v190 = v17 + int32(8252)
	goto L56
L54:
	;
	v220 = v178
	goto L55
L55:
	;
	v224 = int32(0)
	if v224 <= v220 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v186-int32(7))), 0, 4)))
	v201 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = int32(base.Ui32((v195^base.I32_rotr(v195, int32(16)))&int32(-16711936))>>(uint(v201)%32)) ^ base.I32_rotr(v195, v201)
	v207 = int32(4)
	v210 = v186 - v207
	if base.Ui32(int32(6)) < base.Ui32(v210) {
		v186 = v210
		v190 = v190 + v207
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v220 = v210 - int32(4)
	goto L55
L58:
	;
	goto L57
L59:
	;
	v228 = v17 + int32(8252)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v175<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v220 - int32(1) {
	case 0:
		goto L63
	case 1:
		goto L64
	default:
		goto L62
	}
L60:
	;
	v253 = v175
	goto L61
L61:
	;
	v254 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 14, 2))) = uint16(v254)
	v257 = v253 & v254
	if v257 == int32(0) {
		v337 = v224
		goto L65
	} else {
		goto L66
	}
L62:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+v178)), 0, 1))) = uint8(v249)
	v251 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))))
	v253 = v251
	goto L61
L63:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v228-int32(2))), 0, 1))) = uint8(v246)
	goto L62
L64:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v228-int32(3))), 0, 1))) = uint8(v241)
	goto L63
L65:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))) = uint16(v337)
	v344 = int32(0)
	goto L46
L66:
	;
	if v253&int32(1) != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 14, 2))))
	v266 = v257 - int32(1)
	v270 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(8252)+v266<<(uint(int32(2))%32))), 0, 4))))
	v276 = v262 & base.I32_wrap_i64(int64(base.Ui64(v270-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 14, 2))) = uint16(v276)
	v278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 14, 2))))
	v280 = v266
	v281 = v278 + v253
	goto L69
L68:
	;
	v280 = v257
	v281 = v253
	goto L69
L69:
	;
	if v253&int32(65535) == int32(1) {
		v337 = v281
		goto L65
	} else {
		goto L70
	}
L70:
	;
	v286 = int32(2)
	v294 = v151 + v280<<(uint(v286)%32)
	v296 = v280 + v286
	v298 = v281
	goto L71
L71:
	;
	v300 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 14, 2))))
	v303 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294+int32(4))), 0, 4))))
	v304 = int64(1)
	v306 = int64(32)
	v309 = v300 & base.I32_wrap_i64(int64(base.Ui64(v303-v304)>>(uint(v306)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 14, 2))) = uint16(v309)
	v311 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 14, 2))))
	v312 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 14, 2))))
	v313 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4))))
	v319 = v312 & base.I32_wrap_i64(int64(base.Ui64(v313-v304)>>(uint(v306)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 14, 2))) = uint16(v319)
	v323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 14, 2))))
	v325 = v323 + (v311 + v298)
	v326 = int32(2)
	v327 = v296 - v326
	if v326 < v327 {
		v294 = v294 - int32(8)
		v296 = v327
		v298 = v325
		goto L71
	} else {
		goto L73
	}
L72:
	;
	v337 = v325
	goto L65
L73:
	;
	goto L72
L74:
	;
	v355 = F__CheckProbablePrime(m, v17+int32(8244), int32(0), v17+int32(4), l1, v17, l3)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L35
	} else {
		goto L75
	}
L75:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v355|v357 != 0 {
		v368 = v355
		goto L40
	} else {
		goto L76
	}
L76:
	;
	v359 = F_wc_RNG_GenerateBlock(m, l3, v114, v100)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L35
	} else {
		goto L77
	}
L77:
	;
	if v359 == int32(0) {
		goto L43
	} else {
		goto L78
	}
L78:
	;
	goto L44
L79:
	;
	v2848 = v17 + int32(4124)
	if v2848 != 0 {
		goto L723
	} else {
		goto L724
	}
L80:
	;
	v1058 = base.AtomicFence(m)
	if v383&int32(3) == int32(0) {
		goto L220
	} else {
		goto L221
	}
L81:
	;
	if v383 != 0 {
		v1049 = v1034
		goto L80
	} else {
		goto L217
	}
L82:
	;
	v394 = v382
	goto L84
L83:
	;
	v394 = int32(-251)
	goto L84
L84:
	;
	if v394 != 0 {
		v1034 = v394
		goto L81
	} else {
		goto L85
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(0)
	v397 = int32(2)
	v400 = int32(base.Ui32(l1)>>(uint(v397)%32)) + int32(32)
	v403 = v383 + v100 - int32(1)
	if v397 <= l1 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	if v1017|v1020 != 0 {
		goto L214
	} else {
		goto L215
	}
L87:
	;
	goto L90
L88:
	;
	goto L89
L89:
	;
	v717 = F_wc_RNG_GenerateBlock(m, l3, v383, v100)
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L35
	} else {
		goto L154
	}
L90:
	;
	v420 = F_wc_RNG_GenerateBlock(m, l3, v383, v100)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L35
	} else {
		goto L92
	}
L92:
	;
	if v420 != 0 {
		v1034 = v420
		goto L81
	} else {
		goto L93
	}
L93:
	;
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 1))))
	v424 = v422 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 1))) = uint8(v424)
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	v428 = v426 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))) = uint8(v428)
	v431 = v17 + int32(6184)
	v438 = m.G0
	v440 = v438 - int32(16)
	v441 = int32(-98)
	if v431 == int32(0) {
		v624 = v441
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v624 != 0 {
		v1049 = v624
		goto L80
	} else {
		goto L123
	}
L95:
	;
	goto L94
L96:
	;
	if v100 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v445 = v383
	goto L99
L98:
	;
	v445 = int32(1)
	goto L99
L99:
	;
	if v445 == int32(0) {
		v624 = v441
		goto L95
	} else {
		goto L100
	}
L100:
	;
	v448 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 2, 2))))
	if base.Ui32(v448<<(uint(int32(2))%32)) < base.Ui32(v100) {
		v624 = v441
		goto L95
	} else {
		goto L101
	}
L101:
	;
	v453 = v100 + int32(3)
	v455 = int32(base.Ui32(v453) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 2))) = uint16(v455)
	v458 = v100 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v100) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v466 = v453
	v470 = v17 + int32(6192)
	goto L105
L103:
	;
	v500 = v458
	goto L104
L104:
	;
	v504 = int32(0)
	if v504 <= v500 {
		goto L108
	} else {
		goto L109
	}
L105:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383+v466-int32(7))), 0, 4)))
	v481 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 4))) = int32(base.Ui32((v475^base.I32_rotr(v475, int32(16)))&int32(-16711936))>>(uint(v481)%32)) ^ base.I32_rotr(v475, v481)
	v487 = int32(4)
	v490 = v466 - v487
	if base.Ui32(int32(6)) < base.Ui32(v490) {
		v466 = v490
		v470 = v470 + v487
		goto L105
	} else {
		goto L107
	}
L106:
	;
	v500 = v490 - int32(4)
	goto L104
L107:
	;
	goto L106
L108:
	;
	v508 = v17 + int32(6192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508+v455<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v500 - int32(1) {
	case 0:
		goto L112
	case 1:
		goto L113
	default:
		goto L111
	}
L109:
	;
	v533 = v455
	goto L110
L110:
	;
	v534 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 14, 2))) = uint16(v534)
	v537 = v533 & v534
	if v537 == int32(0) {
		v617 = v504
		goto L114
	} else {
		goto L115
	}
L111:
	;
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508+v458)), 0, 1))) = uint8(v529)
	v531 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 2))))
	v533 = v531
	goto L110
L112:
	;
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v508-int32(2))), 0, 1))) = uint8(v526)
	goto L111
L113:
	;
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v508-int32(3))), 0, 1))) = uint8(v521)
	goto L112
L114:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 2))) = uint16(v617)
	v624 = int32(0)
	goto L95
L115:
	;
	if v533&int32(1) != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v542 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 14, 2))))
	v546 = v537 - int32(1)
	v550 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(6192)+v546<<(uint(int32(2))%32))), 0, 4))))
	v556 = v542 & base.I32_wrap_i64(int64(base.Ui64(v550-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 14, 2))) = uint16(v556)
	v558 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 14, 2))))
	v560 = v546
	v561 = v558 + v533
	goto L118
L117:
	;
	v560 = v537
	v561 = v533
	goto L118
L118:
	;
	if v533&int32(65535) == int32(1) {
		v617 = v561
		goto L114
	} else {
		goto L119
	}
L119:
	;
	v566 = int32(2)
	v574 = v431 + v560<<(uint(v566)%32)
	v576 = v560 + v566
	v578 = v561
	goto L120
L120:
	;
	v580 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 14, 2))))
	v583 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574+int32(4))), 0, 4))))
	v584 = int64(1)
	v586 = int64(32)
	v589 = v580 & base.I32_wrap_i64(int64(base.Ui64(v583-v584)>>(uint(v586)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 14, 2))) = uint16(v589)
	v591 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 14, 2))))
	v592 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 14, 2))))
	v593 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 4))))
	v599 = v592 & base.I32_wrap_i64(int64(base.Ui64(v593-v584)>>(uint(v586)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 14, 2))) = uint16(v599)
	v603 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 14, 2))))
	v605 = v603 + (v591 + v578)
	v606 = int32(2)
	v607 = v576 - v606
	if v606 < v607 {
		v574 = v574 - int32(8)
		v576 = v607
		v578 = v605
		goto L120
	} else {
		goto L122
	}
L121:
	;
	v617 = v605
	goto L114
L122:
	;
	goto L121
L123:
	;
	v636 = F__CheckProbablePrime(m, v17+int32(8244), v17+int32(6184), v17+int32(4), l1, v17, l3)
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L35
	} else {
		goto L124
	}
L124:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v636 != 0 {
		v713 = v638
		goto L125
	} else {
		goto L126
	}
L125:
	;
	if v713|v636 == int32(0) {
		goto L90
	} else {
		goto L153
	}
L126:
	;
	if v638 == int32(0) {
		v713 = v638
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v647 = F_sp_sub(m, v17+int32(8244), v17+int32(6184), v17+int32(4124))
	mBase = m.M
	if v647 != 0 {
		v1049 = v647
		goto L80
	} else {
		goto L128
	}
L128:
	;
	v649 = v17 + int32(4124)
	if v649 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	if v400 < v707 {
		goto L150
	} else {
		goto L151
	}
L130:
	;
	v707 = int32(0)
	goto L129
L131:
	;
	goto L132
L132:
	;
	v656 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 0, 2))))
	if v656 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v707 = int32(0)
	goto L129
L134:
	;
	goto L135
L135:
	;
	v669 = v656<<(uint(int32(2))%32) + v649 + int32(4)
	v671 = v656 << (uint(int32(5)) % 32)
	v672 = v656 + int32(1)
	goto L137
L136:
	;
	if base.Ui32(v673) <= base.Ui32(int32(65535)) {
		goto L141
	} else {
		goto L142
	}
L137:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4)))
	if v673 != 0 {
		goto L136
	} else {
		goto L139
	}
L138:
	;
	v707 = int32(0)
	goto L129
L139:
	;
	v679 = v672 - int32(1)
	if int32(2) <= v679 {
		v669 = v669 - int32(4)
		v671 = v671 - int32(32)
		v672 = v679
		goto L137
	} else {
		goto L140
	}
L140:
	;
	goto L138
L141:
	;
	v707 = v671 - base.I32_clz(v673)
	goto L129
L142:
	;
	goto L143
L143:
	;
	if int32(0) <= v673 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v690 = v673
	v691 = v671
	goto L147
L145:
	;
	v701 = v671
	goto L146
L146:
	;
	v707 = v701
	goto L129
L147:
	;
	v693 = int32(1)
	v694 = v691 - v693
	v696 = v690 << (uint(v693) % 32)
	if int32(0) <= v696 {
		v690 = v696
		v691 = v694
		goto L147
	} else {
		goto L149
	}
L148:
	;
	v701 = v694
	goto L146
L149:
	;
	goto L148
L150:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v713 = v709
	goto L125
L151:
	;
	goto L152
L152:
	;
	v710 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v710
	v713 = v710
	goto L125
L153:
	;
	v1017 = v713
	v1020 = v636
	goto L86
L154:
	;
	if v717 != 0 {
		v1034 = v717
		goto L81
	} else {
		goto L155
	}
L155:
	;
	v719 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 1))))
	v721 = v719 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 1))) = uint8(v721)
	v723 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	v725 = v723 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))) = uint8(v725)
	v728 = v17 + int32(6184)
	v735 = m.G0
	v737 = v735 - int32(16)
	v738 = int32(-98)
	if v728 == int32(0) {
		v921 = v738
		goto L157
	} else {
		goto L158
	}
L156:
	;
	if v921 != 0 {
		v1049 = v921
		goto L80
	} else {
		goto L185
	}
L157:
	;
	goto L156
L158:
	;
	if v100 != 0 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v742 = v383
	goto L161
L160:
	;
	v742 = int32(1)
	goto L161
L161:
	;
	if v742 == int32(0) {
		v921 = v738
		goto L157
	} else {
		goto L162
	}
L162:
	;
	v745 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 2, 2))))
	if base.Ui32(v745<<(uint(int32(2))%32)) < base.Ui32(v100) {
		v921 = v738
		goto L157
	} else {
		goto L163
	}
L163:
	;
	v750 = v100 + int32(3)
	v752 = int32(base.Ui32(v750) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 2))) = uint16(v752)
	v755 = v100 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v100) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v763 = v750
	v767 = v17 + int32(6192)
	goto L167
L165:
	;
	v797 = v755
	goto L166
L166:
	;
	v801 = int32(0)
	if v801 <= v797 {
		goto L170
	} else {
		goto L171
	}
L167:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383+v763-int32(7))), 0, 4)))
	v778 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 0, 4))) = int32(base.Ui32((v772^base.I32_rotr(v772, int32(16)))&int32(-16711936))>>(uint(v778)%32)) ^ base.I32_rotr(v772, v778)
	v784 = int32(4)
	v787 = v763 - v784
	if base.Ui32(int32(6)) < base.Ui32(v787) {
		v763 = v787
		v767 = v767 + v784
		goto L167
	} else {
		goto L169
	}
L168:
	;
	v797 = v787 - int32(4)
	goto L166
L169:
	;
	goto L168
L170:
	;
	v805 = v17 + int32(6192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805+v752<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v797 - int32(1) {
	case 0:
		goto L174
	case 1:
		goto L175
	default:
		goto L173
	}
L171:
	;
	v830 = v752
	goto L172
L172:
	;
	v831 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 14, 2))) = uint16(v831)
	v834 = v830 & v831
	if v834 == int32(0) {
		v914 = v801
		goto L176
	} else {
		goto L177
	}
L173:
	;
	v826 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805+v755)), 0, 1))) = uint8(v826)
	v828 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 2))))
	v830 = v828
	goto L172
L174:
	;
	v823 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v805-int32(2))), 0, 1))) = uint8(v823)
	goto L173
L175:
	;
	v818 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v805-int32(3))), 0, 1))) = uint8(v818)
	goto L174
L176:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 2))) = uint16(v914)
	v921 = int32(0)
	goto L157
L177:
	;
	if v830&int32(1) != 0 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v839 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 14, 2))))
	v843 = v834 - int32(1)
	v847 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(6192)+v843<<(uint(int32(2))%32))), 0, 4))))
	v853 = v839 & base.I32_wrap_i64(int64(base.Ui64(v847-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 14, 2))) = uint16(v853)
	v855 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 14, 2))))
	v857 = v843
	v858 = v855 + v830
	goto L180
L179:
	;
	v857 = v834
	v858 = v830
	goto L180
L180:
	;
	if v830&int32(65535) == int32(1) {
		v914 = v858
		goto L176
	} else {
		goto L181
	}
L181:
	;
	v863 = int32(2)
	v871 = v728 + v857<<(uint(v863)%32)
	v873 = v857 + v863
	v875 = v858
	goto L182
L182:
	;
	v877 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 14, 2))))
	v880 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+int32(4))), 0, 4))))
	v881 = int64(1)
	v883 = int64(32)
	v886 = v877 & base.I32_wrap_i64(int64(base.Ui64(v880-v881)>>(uint(v883)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 14, 2))) = uint16(v886)
	v888 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 14, 2))))
	v889 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 14, 2))))
	v890 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 0, 4))))
	v896 = v889 & base.I32_wrap_i64(int64(base.Ui64(v890-v881)>>(uint(v883)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 14, 2))) = uint16(v896)
	v900 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 14, 2))))
	v902 = v900 + (v888 + v875)
	v903 = int32(2)
	v904 = v873 - v903
	if v903 < v904 {
		v871 = v871 - int32(8)
		v873 = v904
		v875 = v902
		goto L182
	} else {
		goto L184
	}
L183:
	;
	v914 = v902
	goto L176
L184:
	;
	goto L183
L185:
	;
	v933 = F__CheckProbablePrime(m, v17+int32(8244), v17+int32(6184), v17+int32(4), l1, v17, l3)
	mBase = m.M
	v934 = m.ExcPending
	if v934 != 0 {
		goto L35
	} else {
		goto L186
	}
L186:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v933 != 0 {
		v1017 = v935
		v1020 = v933
		goto L86
	} else {
		goto L187
	}
L187:
	;
	if v935 == int32(0) {
		v1017 = v935
		v1020 = v933
		goto L86
	} else {
		goto L188
	}
L188:
	;
	v944 = F_sp_sub(m, v17+int32(8244), v17+int32(6184), v17+int32(4124))
	mBase = m.M
	if v944 != 0 {
		v1049 = v944
		goto L80
	} else {
		goto L189
	}
L189:
	;
	v946 = v17 + int32(4124)
	if v946 == int32(0) {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	if v400 < v1004 {
		goto L211
	} else {
		goto L212
	}
L191:
	;
	v1004 = int32(0)
	goto L190
L192:
	;
	goto L193
L193:
	;
	v953 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v946)), 0, 2))))
	if v953 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v1004 = int32(0)
	goto L190
L195:
	;
	goto L196
L196:
	;
	v966 = v953<<(uint(int32(2))%32) + v946 + int32(4)
	v968 = v953 << (uint(int32(5)) % 32)
	v969 = v953 + int32(1)
	goto L198
L197:
	;
	if base.Ui32(v970) <= base.Ui32(int32(65535)) {
		goto L202
	} else {
		goto L203
	}
L198:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4)))
	if v970 != 0 {
		goto L197
	} else {
		goto L200
	}
L199:
	;
	v1004 = int32(0)
	goto L190
L200:
	;
	v976 = v969 - int32(1)
	if int32(2) <= v976 {
		v966 = v966 - int32(4)
		v968 = v968 - int32(32)
		v969 = v976
		goto L198
	} else {
		goto L201
	}
L201:
	;
	goto L199
L202:
	;
	v1004 = v968 - base.I32_clz(v970)
	goto L190
L203:
	;
	goto L204
L204:
	;
	if int32(0) <= v970 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v987 = v970
	v988 = v968
	goto L208
L206:
	;
	v998 = v968
	goto L207
L207:
	;
	v1004 = v998
	goto L190
L208:
	;
	v990 = int32(1)
	v991 = v988 - v990
	v993 = v987 << (uint(v990) % 32)
	if int32(0) <= v993 {
		v987 = v993
		v988 = v991
		goto L208
	} else {
		goto L210
	}
L209:
	;
	v998 = v991
	goto L207
L210:
	;
	goto L209
L211:
	;
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v1017 = v1007
	v1020 = int32(0)
	goto L86
L212:
	;
	goto L213
L213:
	;
	v1008 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v1008
	v1017 = v1008
	v1020 = v1008
	goto L86
L214:
	;
	v1028 = v1020
	goto L216
L215:
	;
	v1028 = int32(-251)
	goto L216
L216:
	;
	v1049 = v1028
	goto L80
L217:
	;
	v2838 = v1034
	v2840 = int32(0)
	goto L79
L218:
	;
	F_wolfSSL_Free(m, v383)
	mBase = m.M
	v1133 = m.ExcPending
	if v1133 != 0 {
		goto L35
	} else {
		goto L245
	}
L219:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1107) {
		goto L236
	} else {
		goto L237
	}
L220:
	;
	v1107 = v100
	v1108 = v383
	goto L219
L221:
	;
	goto L222
L222:
	;
	if v100 == int32(0) {
		goto L218
	} else {
		goto L223
	}
L223:
	;
	v1065 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 1))) = uint8(v1065)
	v1067 = int32(1)
	v1068 = v100 - v1067
	v1070 = v383 + v1067
	if v1070&int32(3) == v1065 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v1107 = v1068
	v1108 = v1070
	goto L219
L225:
	;
	goto L226
L226:
	;
	if v1068 == int32(0) {
		goto L218
	} else {
		goto L227
	}
L227:
	;
	v1077 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 1, 1))) = uint8(v1077)
	v1079 = int32(2)
	v1080 = v100 - v1079
	v1082 = v383 + v1079
	if v1082&int32(3) == v1077 {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v1107 = v1080
	v1108 = v1082
	goto L219
L229:
	;
	goto L230
L230:
	;
	if v1080 == int32(0) {
		goto L218
	} else {
		goto L231
	}
L231:
	;
	v1089 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 2, 1))) = uint8(v1089)
	v1091 = int32(3)
	v1092 = v100 - v1091
	v1094 = v383 + v1091
	if v1094&v1091 == v1089 {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v1107 = v1092
	v1108 = v1094
	goto L219
L233:
	;
	goto L234
L234:
	;
	if v1092 == int32(0) {
		goto L218
	} else {
		goto L235
	}
L235:
	;
	v1101 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 3, 1))) = uint8(v1101)
	v1103 = int32(4)
	v1107 = v100 - v1103
	v1108 = v383 + v1103
	goto L219
L236:
	;
	v1113 = v1107 & int32(-4)
	if v1113 != 0 {
		goto L239
	} else {
		goto L240
	}
L237:
	;
	v1119 = v1107
	v1120 = v1108
	goto L238
L238:
	;
	if v1119 == int32(0) {
		goto L242
	} else {
		goto L243
	}
L239:
	;
	base.MemoryFill(m, v1108, int32(0), v1113)
	goto L241
L240:
	;
	goto L241
L241:
	;
	v1119 = v1107 & int32(3)
	v1120 = v1108 + v1113
	goto L238
L242:
	;
	v1128 = base.AtomicFence(m)
	goto L218
L243:
	;
	if v1119 == int32(0) {
		goto L242
	} else {
		goto L244
	}
L244:
	;
	base.MemoryFill(m, v1120, int32(0), v1119)
	goto L242
L245:
	;
	v1134 = int32(0)
	if v1049 != 0 {
		v2838 = v1049
		v2840 = v1134
		goto L79
	} else {
		goto L246
	}
L246:
	;
	v1136 = v17 + int32(8244)
	v1138 = v17 + int32(6184)
	if v1136 == v1138 {
		goto L248
	} else {
		goto L249
	}
L247:
	;
	if v1226 < int32(0) {
		goto L273
	} else {
		goto L274
	}
L248:
	;
	v1226 = int32(0)
	goto L247
L249:
	;
	goto L250
L250:
	;
	v1146 = int32(-1)
	if v1136 == int32(0) {
		v1215 = v1146
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v1226 = v1215
	goto L247
L252:
	;
	if v1138 == int32(0) {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v1226 = int32(1)
	goto L247
L254:
	;
	goto L255
L255:
	;
	v1152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136)), 4, 1))))
	v1153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 4, 1))))
	if base.Ui32(v1153) < base.Ui32(v1152) {
		v1215 = v1146
		goto L251
	} else {
		goto L256
	}
L256:
	;
	v1155 = int32(1)
	if base.Ui32(v1152) < base.Ui32(v1153) {
		v1215 = v1155
		goto L251
	} else {
		goto L257
	}
L257:
	;
	v1157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136)), 0, 2))))
	v1158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 0, 2))))
	if base.Ui32(v1158) < base.Ui32(v1157) {
		v1203 = v1155
		goto L258
	} else {
		goto L259
	}
L258:
	;
	if v1152 == int32(1) {
		goto L270
	} else {
		goto L271
	}
L259:
	;
	if base.Ui32(v1157) < base.Ui32(v1158) {
		goto L260
	} else {
		goto L261
	}
L260:
	;
	v1203 = int32(-1)
	goto L258
L261:
	;
	v1161 = int32(0)
	if v1157 == v1161 {
		v1203 = v1161
		goto L258
	} else {
		goto L262
	}
L262:
	;
	v1169 = v1157<<(uint(int32(2))%32) + int32(4)
	v1172 = v1136 + v1169
	v1173 = v1138 + v1169
	v1178 = v1157 + int32(1)
	goto L263
L263:
	;
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1172)), 0, 4)))
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 0, 4)))
	if base.Ui32(v1180) < base.Ui32(v1179) {
		goto L265
	} else {
		goto L266
	}
L264:
	;
	v1203 = v1161
	goto L258
L265:
	;
	v1203 = int32(1)
	goto L258
L266:
	;
	goto L267
L267:
	;
	if base.Ui32(v1179) < base.Ui32(v1180) {
		goto L260
	} else {
		goto L268
	}
L268:
	;
	v1184 = int32(4)
	v1189 = v1178 - int32(1)
	if int32(2) <= v1189 {
		v1172 = v1172 - v1184
		v1173 = v1173 - v1184
		v1178 = v1189
		goto L263
	} else {
		goto L269
	}
L269:
	;
	goto L264
L270:
	;
	v1211 = int32(0) - v1203
	goto L272
L271:
	;
	v1211 = v1203
	goto L272
L272:
	;
	v1215 = v1211
	goto L251
L273:
	;
	v1230 = v17 + int32(8244)
	v1232 = v17 + int32(4124)
	v1233 = int32(0)
	v1242 = base.B2i32(v1230 == v1233) | base.B2i32(v1232 == v1233)
	if v1242 != 0 {
		goto L277
	} else {
		goto L278
	}
L274:
	;
	goto L275
L275:
	;
	v1360 = l0 + int32(2060)
	v1362 = l0 + int32(4120)
	v1364 = l0 + int32(6180)
	v1366 = l0 + int32(8240)
	if l0 != 0 {
		goto L327
	} else {
		goto L328
	}
L276:
	;
	if v1270 != 0 {
		v2838 = v1270
		v2840 = v1134
		goto L79
	} else {
		goto L292
	}
L277:
	;
	v1243 = int32(-98)
	goto L279
L278:
	;
	v1243 = v1233
	goto L279
L279:
	;
	v1245 = base.B2i32(v1230 == v1232)
	if v1230 == v1232 {
		goto L280
	} else {
		goto L281
	}
L280:
	;
	v1246 = v1243
	goto L282
L281:
	;
	v1246 = int32(-98)
	goto L282
L282:
	;
	if v1230 == v1232 {
		v1270 = v1246
		goto L283
	} else {
		goto L284
	}
L283:
	;
	goto L276
L284:
	;
	if v1242 != 0 {
		v1270 = v1246
		goto L283
	} else {
		goto L285
	}
L285:
	;
	v1248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1230)), 0, 2))))
	v1249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1232)), 2, 2))))
	if base.Ui32(v1249) < base.Ui32(v1248) {
		v1270 = int32(-98)
		goto L283
	} else {
		goto L286
	}
L286:
	;
	if v1248 == int32(0) {
		goto L288
	} else {
		goto L289
	}
L287:
	;
	v1265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1230)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1232)), 0, 2))) = uint16(v1265)
	v1267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1230)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1232)), 4, 1))) = uint8(v1267)
	v1270 = int32(0)
	goto L283
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1232)), 8, 4))) = int32(0)
	goto L287
L289:
	;
	goto L290
L290:
	;
	v1256 = v1248 << (uint(int32(2)) % 32)
	if v1256 == int32(0) {
		goto L287
	} else {
		goto L291
	}
L291:
	;
	base.MemoryCopy(m, v17+int32(4132), v17+int32(8252), v1256)
	goto L287
L292:
	;
	v1273 = v17 + int32(6184)
	v1275 = v17 + int32(8244)
	v1276 = int32(0)
	v1285 = base.B2i32(v1273 == v1276) | base.B2i32(v1275 == v1276)
	if v1285 != 0 {
		goto L294
	} else {
		goto L295
	}
L293:
	;
	if v1313 != 0 {
		v2838 = v1313
		v2840 = v1134
		goto L79
	} else {
		goto L309
	}
L294:
	;
	v1286 = int32(-98)
	goto L296
L295:
	;
	v1286 = v1276
	goto L296
L296:
	;
	v1288 = base.B2i32(v1273 == v1275)
	if v1273 == v1275 {
		goto L297
	} else {
		goto L298
	}
L297:
	;
	v1289 = v1286
	goto L299
L298:
	;
	v1289 = int32(-98)
	goto L299
L299:
	;
	if v1273 == v1275 {
		v1313 = v1289
		goto L300
	} else {
		goto L301
	}
L300:
	;
	goto L293
L301:
	;
	if v1285 != 0 {
		v1313 = v1289
		goto L300
	} else {
		goto L302
	}
L302:
	;
	v1291 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 0, 2))))
	v1292 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 2, 2))))
	if base.Ui32(v1292) < base.Ui32(v1291) {
		v1313 = int32(-98)
		goto L300
	} else {
		goto L303
	}
L303:
	;
	if v1291 == int32(0) {
		goto L305
	} else {
		goto L306
	}
L304:
	;
	v1308 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 0, 2))) = uint16(v1308)
	v1310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 4, 1))) = uint8(v1310)
	v1313 = int32(0)
	goto L300
L305:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 8, 4))) = int32(0)
	goto L304
L306:
	;
	goto L307
L307:
	;
	v1299 = v1291 << (uint(int32(2)) % 32)
	if v1299 == int32(0) {
		goto L304
	} else {
		goto L308
	}
L308:
	;
	base.MemoryCopy(m, v17+int32(8252), v17+int32(6192), v1299)
	goto L304
L309:
	;
	v1316 = v17 + int32(4124)
	v1318 = v17 + int32(6184)
	v1319 = int32(0)
	goto L311
L310:
	;
	goto L275
L311:
	;
	goto L313
L313:
	;
	goto L314
L314:
	;
	goto L316
L316:
	;
	if v1316 == v1318 {
		goto L317
	} else {
		goto L318
	}
L317:
	;
	goto L310
L318:
	;
	if base.B2i32(v1316 == v1319)|base.B2i32(v1318 == v1319) != 0 {
		goto L317
	} else {
		goto L319
	}
L319:
	;
	v1334 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316)), 0, 2))))
	v1335 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1318)), 2, 2))))
	if base.Ui32(v1335) < base.Ui32(v1334) {
		goto L317
	} else {
		goto L320
	}
L320:
	;
	if v1334 == int32(0) {
		goto L322
	} else {
		goto L323
	}
L321:
	;
	v1351 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1318)), 0, 2))) = uint16(v1351)
	v1353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1318)), 4, 1))) = uint8(v1353)
	goto L317
L322:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1318)), 8, 4))) = int32(0)
	goto L321
L323:
	;
	goto L324
L324:
	;
	v1342 = v1334 << (uint(int32(2)) % 32)
	if v1342 == int32(0) {
		goto L321
	} else {
		goto L325
	}
L325:
	;
	base.MemoryCopy(m, v17+int32(6192), v17+int32(4132), v1342)
	goto L321
L326:
	;
	goto L345
L327:
	;
	v1368 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v1368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v1368
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v1368)
	v1374 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v1374)
	goto L329
L328:
	;
	goto L329
L329:
	;
	if v1360 != 0 {
		goto L330
	} else {
		goto L331
	}
L330:
	;
	v1376 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 0, 2))) = uint16(v1376)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 8, 4))) = v1376
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 4, 1))) = uint8(v1376)
	v1382 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 2, 2))) = uint16(v1382)
	goto L332
L331:
	;
	goto L332
L332:
	;
	if v1362 != 0 {
		goto L333
	} else {
		goto L334
	}
L333:
	;
	v1384 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1362)), 0, 2))) = uint16(v1384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1362)), 8, 4))) = v1384
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1362)), 4, 1))) = uint8(v1384)
	v1390 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1362)), 2, 2))) = uint16(v1390)
	goto L335
L334:
	;
	goto L335
L335:
	;
	if v1364 != 0 {
		goto L336
	} else {
		goto L337
	}
L336:
	;
	v1392 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 0, 2))) = uint16(v1392)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 8, 4))) = v1392
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 4, 1))) = uint8(v1392)
	v1398 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 2, 2))) = uint16(v1398)
	goto L338
L337:
	;
	goto L338
L338:
	;
	if v1366 != 0 {
		goto L339
	} else {
		goto L340
	}
L339:
	;
	v1400 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 0, 2))) = uint16(v1400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 8, 4))) = v1400
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 4, 1))) = uint8(v1400)
	v1406 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 2, 2))) = uint16(v1406)
	goto L341
L340:
	;
	goto L341
L341:
	;
	goto L343
L343:
	;
	goto L344
L344:
	;
	goto L326
L345:
	;
	v1418 = l0 + int32(10300)
	v1420 = l0 + int32(12360)
	v1422 = l0 + int32(14420)
	if v1418 != 0 {
		goto L347
	} else {
		goto L348
	}
L346:
	;
	goto L365
L347:
	;
	v1426 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 0, 2))) = uint16(v1426)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 8, 4))) = v1426
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 4, 1))) = uint8(v1426)
	v1432 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 2, 2))) = uint16(v1432)
	goto L349
L348:
	;
	goto L349
L349:
	;
	if v1420 != 0 {
		goto L350
	} else {
		goto L351
	}
L350:
	;
	v1434 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 0, 2))) = uint16(v1434)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 8, 4))) = v1434
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 4, 1))) = uint8(v1434)
	v1440 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 2, 2))) = uint16(v1440)
	goto L352
L351:
	;
	goto L352
L352:
	;
	if v1422 != 0 {
		goto L353
	} else {
		goto L354
	}
L353:
	;
	v1442 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 0, 2))) = uint16(v1442)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 8, 4))) = v1442
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 4, 1))) = uint8(v1442)
	v1448 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 2, 2))) = uint16(v1448)
	goto L355
L354:
	;
	goto L355
L355:
	;
	goto L357
L357:
	;
	goto L358
L358:
	;
	goto L360
L360:
	;
	goto L361
L361:
	;
	goto L363
L363:
	;
	goto L364
L364:
	;
	goto L346
L365:
	;
	v1476 = v17 + int32(8244)
	v1477 = int32(1)
	v1479 = v17 + int32(4124)
	v1485 = int32(-98)
	if v1476 == int32(0) {
		v1736 = v1485
		goto L367
	} else {
		goto L368
	}
L366:
	;
	if v1748 != 0 {
		v2838 = v1748
		v2840 = v1134
		goto L79
	} else {
		goto L421
	}
L367:
	;
	v1748 = v1736
	goto L366
L368:
	;
	if v1479 == int32(0) {
		v1736 = v1485
		goto L367
	} else {
		goto L369
	}
L369:
	;
	v1490 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 2))))
	v1491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 4, 1))))
	switch v1491 {
	case 0:
		goto L372
	case 1:
		goto L373
	default:
		goto L371
	}
L370:
	;
	v1736 = int32(0)
	goto L367
L371:
	;
	if base.Ui32(v1490&int32(65535)) <= base.Ui32(int32(1)) {
		goto L395
	} else {
		goto L396
	}
L372:
	;
	v1593 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 2, 2))))
	if base.Ui32(v1593) < base.Ui32(v1490&int32(65535)) {
		v1736 = v1485
		goto L367
	} else {
		goto L393
	}
L373:
	;
	v1492 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 2, 2))))
	if base.Ui32(v1492) <= base.Ui32(v1490&int32(65535)) {
		v1736 = v1485
		goto L367
	} else {
		goto L374
	}
L374:
	;
	v1496 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 4, 1))) = uint8(v1496)
	v1498 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 2))))
	if v1498 == int32(0) {
		goto L375
	} else {
		goto L376
	}
L375:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 8, 4))) = v1477
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 0, 2))) = uint16(int32(1))
	v1748 = int32(0)
	goto L366
L376:
	;
	goto L377
L377:
	;
	v1506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 0, 2))) = uint16(v1498)
	v1508 = v1477 + v1506
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 8, 4))) = v1508
	if base.Ui32(v1506) <= base.Ui32(v1508) {
		v1561 = int32(0)
		goto L378
	} else {
		goto L379
	}
L378:
	;
	if v1476 == v1479 {
		goto L370
	} else {
		goto L388
	}
L379:
	;
	v1512 = int32(1)
	v1513 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 2))))
	if base.Ui32(v1513) < base.Ui32(int32(2)) {
		v1540 = v1512
		v1542 = v1513
		goto L380
	} else {
		goto L381
	}
L380:
	;
	if v1540 != v1542 {
		v1561 = v1540
		goto L378
	} else {
		goto L386
	}
L381:
	;
	v1518 = int32(12)
	v1520 = v1512
	goto L382
L382:
	;
	v1527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476+v1518)), 0, 4)))
	v1529 = v1527 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1518+v1479)), 0, 4))) = v1529
	v1531 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 2))))
	if v1529 != 0 {
		v1540 = v1520
		v1542 = v1531
		goto L380
	} else {
		goto L384
	}
L383:
	;
	v1540 = v1535
	v1542 = v1531
	goto L380
L384:
	;
	v1535 = v1520 + int32(1)
	if base.Ui32(v1535) < base.Ui32(v1531) {
		v1518 = v1518 + int32(4)
		v1520 = v1535
		goto L382
	} else {
		goto L385
	}
L385:
	;
	goto L383
L386:
	;
	v1546 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 2, 2))))
	if base.Ui32(v1546) <= base.Ui32(v1540) {
		v1736 = v1485
		goto L367
	} else {
		goto L387
	}
L387:
	;
	v1548 = int32(1)
	v1549 = v1498 + v1548
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 0, 2))) = uint16(v1549)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(4132)+v1540<<(uint(int32(2))%32))), 0, 4))) = v1548
	v1561 = v1540
	goto L378
L388:
	;
	v1568 = v1561 + int32(1)
	v1569 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 2))))
	if base.Ui32(v1569) <= base.Ui32(v1568) {
		goto L370
	} else {
		goto L389
	}
L389:
	;
	v1576 = v1568
	v1579 = v1561<<(uint(int32(2))%32) + int32(12)
	goto L390
L390:
	;
	v1585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476+v1579)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479+v1579)), 0, 4))) = v1585
	v1590 = v1576 + int32(1)
	v1591 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 2))))
	if base.Ui32(v1590) < base.Ui32(v1591) {
		v1576 = v1590
		v1579 = v1579 + int32(4)
		goto L390
	} else {
		goto L392
	}
L391:
	;
	goto L370
L392:
	;
	goto L391
L393:
	;
	goto L371
L394:
	;
	v1716 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 4, 1))) = uint8(v1716)
	v1718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 0, 2))) = uint16(v1716)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 8, 4))) = v1477 - v1718
	goto L370
L395:
	;
	v1601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 8, 4)))
	if base.Ui32(v1601) < base.Ui32(v1477) {
		goto L394
	} else {
		goto L398
	}
L396:
	;
	goto L397
L397:
	;
	v1603 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 4, 1))) = uint8(v1603)
	v1605 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 0, 2))) = uint16(v1605)
	if v1605 == v1603 {
		goto L399
	} else {
		goto L400
	}
L398:
	;
	goto L397
L399:
	;
	v1609 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 8, 4))) = v1609
	v1748 = v1609
	goto L366
L400:
	;
	goto L401
L401:
	;
	v1612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 8, 4))) = v1612 - v1477
	if base.Ui32(v1477) <= base.Ui32(v1612) {
		v1655 = int32(1)
		goto L402
	} else {
		goto L403
	}
L402:
	;
	if v1476 == v1479 {
		goto L410
	} else {
		goto L411
	}
L403:
	;
	v1617 = int32(2)
	v1618 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 2))))
	if base.Ui32(v1618) < base.Ui32(v1617) {
		v1655 = v1617
		goto L402
	} else {
		goto L404
	}
L404:
	;
	v1624 = int32(12)
	v1626 = int32(1)
	goto L405
L405:
	;
	v1633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476+v1624)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1624+v1479)), 0, 4))) = v1633 - int32(1)
	if v1633 != 0 {
		v1644 = v1626
		goto L407
	} else {
		goto L408
	}
L406:
	;
	v1655 = v1644 + int32(1)
	goto L402
L407:
	;
	goto L406
L408:
	;
	v1640 = v1626 + int32(1)
	v1641 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 2))))
	if base.Ui32(v1640) < base.Ui32(v1641) {
		v1624 = v1624 + int32(4)
		v1626 = v1640
		goto L405
	} else {
		goto L409
	}
L409:
	;
	v1644 = v1640
	goto L407
L410:
	;
	v1694 = v1605<<(uint(int32(2))%32) + v1479 + int32(4)
	v1698 = v1605
	goto L417
L411:
	;
	v1657 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 2))))
	if base.Ui32(v1657) <= base.Ui32(v1655) {
		goto L410
	} else {
		goto L412
	}
L412:
	;
	v1664 = v1655<<(uint(int32(2))%32) + int32(8)
	v1666 = v1655
	goto L413
L413:
	;
	v1673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476+v1664)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1664+v1479)), 0, 4))) = v1673
	v1678 = v1666 + int32(1)
	v1679 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 0, 2))))
	if base.Ui32(v1678) < base.Ui32(v1679) {
		v1664 = v1664 + int32(4)
		v1666 = v1678
		goto L413
	} else {
		goto L415
	}
L414:
	;
	goto L410
L415:
	;
	goto L414
L416:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 0, 2))) = uint16(v1714)
	goto L370
L417:
	;
	v1702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 0, 4)))
	if v1702 != 0 {
		v1714 = v1698
		goto L416
	} else {
		goto L419
	}
L418:
	;
	v1714 = int32(0)
	goto L416
L419:
	;
	if base.B2i32(v1698 < int32(2)) == int32(0) {
		v1694 = v1694 - int32(4)
		v1698 = v1698 - int32(1)
		goto L417
	} else {
		goto L420
	}
L420:
	;
	goto L418
L421:
	;
	v1750 = v17 + int32(6184)
	v1751 = int32(1)
	v1753 = v17 + int32(2064)
	v1759 = int32(-98)
	if v1750 == int32(0) {
		v2010 = v1759
		goto L423
	} else {
		goto L424
	}
L422:
	;
	if v2022 != 0 {
		v2838 = v2022
		v2840 = v1134
		goto L79
	} else {
		goto L477
	}
L423:
	;
	v2022 = v2010
	goto L422
L424:
	;
	if v1753 == int32(0) {
		v2010 = v1759
		goto L423
	} else {
		goto L425
	}
L425:
	;
	v1764 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 2))))
	v1765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 4, 1))))
	switch v1765 {
	case 0:
		goto L428
	case 1:
		goto L429
	default:
		goto L427
	}
L426:
	;
	v2010 = int32(0)
	goto L423
L427:
	;
	if base.Ui32(v1764&int32(65535)) <= base.Ui32(int32(1)) {
		goto L451
	} else {
		goto L452
	}
L428:
	;
	v1867 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 2, 2))))
	if base.Ui32(v1867) < base.Ui32(v1764&int32(65535)) {
		v2010 = v1759
		goto L423
	} else {
		goto L449
	}
L429:
	;
	v1766 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 2, 2))))
	if base.Ui32(v1766) <= base.Ui32(v1764&int32(65535)) {
		v2010 = v1759
		goto L423
	} else {
		goto L430
	}
L430:
	;
	v1770 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 4, 1))) = uint8(v1770)
	v1772 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 2))))
	if v1772 == int32(0) {
		goto L431
	} else {
		goto L432
	}
L431:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 8, 4))) = v1751
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 0, 2))) = uint16(int32(1))
	v2022 = int32(0)
	goto L422
L432:
	;
	goto L433
L433:
	;
	v1780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 0, 2))) = uint16(v1772)
	v1782 = v1751 + v1780
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 8, 4))) = v1782
	if base.Ui32(v1780) <= base.Ui32(v1782) {
		v1835 = int32(0)
		goto L434
	} else {
		goto L435
	}
L434:
	;
	if v1750 == v1753 {
		goto L426
	} else {
		goto L444
	}
L435:
	;
	v1786 = int32(1)
	v1787 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 2))))
	if base.Ui32(v1787) < base.Ui32(int32(2)) {
		v1814 = v1786
		v1816 = v1787
		goto L436
	} else {
		goto L437
	}
L436:
	;
	if v1814 != v1816 {
		v1835 = v1814
		goto L434
	} else {
		goto L442
	}
L437:
	;
	v1792 = int32(12)
	v1794 = v1786
	goto L438
L438:
	;
	v1801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750+v1792)), 0, 4)))
	v1803 = v1801 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1792+v1753)), 0, 4))) = v1803
	v1805 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 2))))
	if v1803 != 0 {
		v1814 = v1794
		v1816 = v1805
		goto L436
	} else {
		goto L440
	}
L439:
	;
	v1814 = v1809
	v1816 = v1805
	goto L436
L440:
	;
	v1809 = v1794 + int32(1)
	if base.Ui32(v1809) < base.Ui32(v1805) {
		v1792 = v1792 + int32(4)
		v1794 = v1809
		goto L438
	} else {
		goto L441
	}
L441:
	;
	goto L439
L442:
	;
	v1820 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 2, 2))))
	if base.Ui32(v1820) <= base.Ui32(v1814) {
		v2010 = v1759
		goto L423
	} else {
		goto L443
	}
L443:
	;
	v1822 = int32(1)
	v1823 = v1772 + v1822
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 0, 2))) = uint16(v1823)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(2072)+v1814<<(uint(int32(2))%32))), 0, 4))) = v1822
	v1835 = v1814
	goto L434
L444:
	;
	v1842 = v1835 + int32(1)
	v1843 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 2))))
	if base.Ui32(v1843) <= base.Ui32(v1842) {
		goto L426
	} else {
		goto L445
	}
L445:
	;
	v1850 = v1842
	v1853 = v1835<<(uint(int32(2))%32) + int32(12)
	goto L446
L446:
	;
	v1859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750+v1853)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753+v1853)), 0, 4))) = v1859
	v1864 = v1850 + int32(1)
	v1865 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 2))))
	if base.Ui32(v1864) < base.Ui32(v1865) {
		v1850 = v1864
		v1853 = v1853 + int32(4)
		goto L446
	} else {
		goto L448
	}
L447:
	;
	goto L426
L448:
	;
	goto L447
L449:
	;
	goto L427
L450:
	;
	v1990 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 4, 1))) = uint8(v1990)
	v1992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 0, 2))) = uint16(v1990)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 8, 4))) = v1751 - v1992
	goto L426
L451:
	;
	v1875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 8, 4)))
	if base.Ui32(v1875) < base.Ui32(v1751) {
		goto L450
	} else {
		goto L454
	}
L452:
	;
	goto L453
L453:
	;
	v1877 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 4, 1))) = uint8(v1877)
	v1879 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 0, 2))) = uint16(v1879)
	if v1879 == v1877 {
		goto L455
	} else {
		goto L456
	}
L454:
	;
	goto L453
L455:
	;
	v1883 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 8, 4))) = v1883
	v2022 = v1883
	goto L422
L456:
	;
	goto L457
L457:
	;
	v1886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 8, 4))) = v1886 - v1751
	if base.Ui32(v1751) <= base.Ui32(v1886) {
		v1929 = int32(1)
		goto L458
	} else {
		goto L459
	}
L458:
	;
	if v1750 == v1753 {
		goto L466
	} else {
		goto L467
	}
L459:
	;
	v1891 = int32(2)
	v1892 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 2))))
	if base.Ui32(v1892) < base.Ui32(v1891) {
		v1929 = v1891
		goto L458
	} else {
		goto L460
	}
L460:
	;
	v1898 = int32(12)
	v1900 = int32(1)
	goto L461
L461:
	;
	v1907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750+v1898)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1898+v1753)), 0, 4))) = v1907 - int32(1)
	if v1907 != 0 {
		v1918 = v1900
		goto L463
	} else {
		goto L464
	}
L462:
	;
	v1929 = v1918 + int32(1)
	goto L458
L463:
	;
	goto L462
L464:
	;
	v1914 = v1900 + int32(1)
	v1915 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 2))))
	if base.Ui32(v1914) < base.Ui32(v1915) {
		v1898 = v1898 + int32(4)
		v1900 = v1914
		goto L461
	} else {
		goto L465
	}
L465:
	;
	v1918 = v1914
	goto L463
L466:
	;
	v1968 = v1879<<(uint(int32(2))%32) + v1753 + int32(4)
	v1972 = v1879
	goto L473
L467:
	;
	v1931 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 2))))
	if base.Ui32(v1931) <= base.Ui32(v1929) {
		goto L466
	} else {
		goto L468
	}
L468:
	;
	v1938 = v1929<<(uint(int32(2))%32) + int32(8)
	v1940 = v1929
	goto L469
L469:
	;
	v1947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750+v1938)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1938+v1753)), 0, 4))) = v1947
	v1952 = v1940 + int32(1)
	v1953 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1750)), 0, 2))))
	if base.Ui32(v1952) < base.Ui32(v1953) {
		v1938 = v1938 + int32(4)
		v1940 = v1952
		goto L469
	} else {
		goto L471
	}
L470:
	;
	goto L466
L471:
	;
	goto L470
L472:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 0, 2))) = uint16(v1988)
	goto L426
L473:
	;
	v1976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1968)), 0, 4)))
	if v1976 != 0 {
		v1988 = v1972
		goto L472
	} else {
		goto L475
	}
L474:
	;
	v1988 = int32(0)
	goto L472
L475:
	;
	if base.B2i32(v1972 < int32(2)) == int32(0) {
		v1968 = v1968 - int32(4)
		v1972 = v1972 - int32(1)
		goto L473
	} else {
		goto L476
	}
L476:
	;
	goto L474
L477:
	;
	v2024 = v17 + int32(4124)
	v2026 = v17 + int32(2064)
	v2028 = v17 + int32(4)
	v2032 = int32(-98)
	if v2024 == int32(0) {
		v2067 = v2032
		goto L479
	} else {
		goto L480
	}
L478:
	;
	if v2067 != 0 {
		v2838 = v2067
		v2840 = v1134
		goto L79
	} else {
		goto L494
	}
L479:
	;
	goto L478
L480:
	;
	if v2026 == int32(0) {
		v2067 = v2032
		goto L479
	} else {
		goto L481
	}
L481:
	;
	if v2028 == int32(0) {
		v2067 = v2032
		goto L479
	} else {
		goto L482
	}
L482:
	;
	v2039 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2028)), 2, 2))))
	v2040 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2026)), 0, 2))))
	v2041 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2024)), 0, 2))))
	if base.Ui32(v2039) < base.Ui32(v2040+v2041) {
		v2067 = v2032
		goto L479
	} else {
		goto L483
	}
L483:
	;
	if v2040 != 0 {
		goto L485
	} else {
		goto L486
	}
L484:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2028)), 4, 1))) = uint8(v2064)
	v2067 = int32(0)
	goto L479
L485:
	;
	v2045 = v2041
	goto L487
L486:
	;
	v2045 = int32(0)
	goto L487
L487:
	;
	if v2045 == int32(0) {
		goto L488
	} else {
		goto L489
	}
L488:
	;
	v2048 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2028)), 0, 2))) = uint16(v2048)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2028)), 8, 4))) = v2048
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2028)), 4, 1))) = uint8(v2048)
	v2064 = v2048
	goto L484
L489:
	;
	goto L490
L490:
	;
	v2055 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2024)), 4, 1))))
	v2056 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2026)), 4, 1))))
	F__sp_mul(m, v2024, v2026, v2028)
	mBase = m.M
	v2060 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2028)), 0, 2))))
	if v2060 != 0 {
		goto L491
	} else {
		goto L492
	}
L491:
	;
	v2061 = v2055 ^ v2056
	goto L493
L492:
	;
	v2061 = int32(0)
	goto L493
L493:
	;
	v2064 = v2061
	goto L484
L494:
	;
	if v1360 == int32(0) {
		goto L496
	} else {
		goto L497
	}
L495:
	;
	if v2080 != 0 {
		v2838 = v2080
		v2840 = v1134
		goto L79
	} else {
		goto L499
	}
L496:
	;
	v2080 = int32(-98)
	goto L495
L497:
	;
	goto L498
L498:
	;
	v2073 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 4, 1))) = uint8(v2073)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 8, 4))) = l2
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 0, 2))) = uint16(base.B2i32(l2 != v2073))
	v2080 = v2073
	goto L495
L499:
	;
	v2082 = v17 + int32(4)
	if v2082 == int32(0) {
		goto L501
	} else {
		goto L502
	}
L500:
	;
	v2088 = F_mp_rand(m, v1364, v2087, l3)
	mBase = m.M
	v2089 = m.ExcPending
	if v2089 != 0 {
		goto L35
	} else {
		goto L504
	}
L501:
	;
	v2087 = int32(0)
	goto L500
L502:
	;
	goto L503
L503:
	;
	v2086 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2082)), 0, 2))))
	v2087 = v2086
	goto L500
L504:
	;
	if v2088 != 0 {
		v2838 = v2088
		v2840 = v1134
		goto L79
	} else {
		goto L505
	}
L505:
	;
	v2091 = l1 - int32(1)
	goto L506
L506:
	;
	v2112 = int32(-98)
	if v1364 == int32(0) {
		v2163 = v2112
		goto L509
	} else {
		goto L510
	}
L507:
	;
	v2269 = int32(-98)
	if v1364 == int32(0) {
		v2304 = v2269
		goto L545
	} else {
		goto L546
	}
L508:
	;
	if v2174 != 0 {
		v2838 = v2174
		v2840 = v1134
		goto L79
	} else {
		goto L519
	}
L509:
	;
	v2174 = v2163
	goto L508
L510:
	;
	goto L511
L511:
	;
	v2118 = int32(0)
	v2121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 2, 2))))
	if base.Ui32(v2121) <= base.Ui32(v2118) {
		v2163 = v2112
		goto L509
	} else {
		goto L512
	}
L512:
	;
	v2125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 0, 2))))
	if base.Ui32(v2118) < base.Ui32(v2125) {
		goto L513
	} else {
		goto L514
	}
L513:
	;
	v2129 = l0 + int32(6180)
	v2130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2129)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2129)), 8, 4))) = v2130 | int32(1)
	v2174 = int32(0)
	goto L508
L514:
	;
	goto L515
L515:
	;
	v2141 = (v2118-v2125)<<(uint(int32(2))%32) + int32(4)
	if v2141 != 0 {
		goto L516
	} else {
		goto L517
	}
L516:
	;
	base.MemoryFill(m, v1364+v2125<<(uint(int32(2))%32)+int32(8), int32(0), v2141)
	goto L518
L517:
	;
	goto L518
L518:
	;
	v2149 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 0, 2))) = uint16(v2149)
	v2154 = l0 + int32(6180)
	v2155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2154)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2154)), 8, 4))) = v2155 | v2149
	v2163 = int32(0)
	goto L509
L519:
	;
	v2180 = int32(-98)
	if v1364 == int32(0) {
		v2231 = v2180
		goto L521
	} else {
		goto L522
	}
L520:
	;
	if v2242 != 0 {
		v2838 = v2242
		v2840 = v1134
		goto L79
	} else {
		goto L531
	}
L521:
	;
	v2242 = v2231
	goto L520
L522:
	;
	if v2091 < int32(0) {
		v2231 = v2180
		goto L521
	} else {
		goto L523
	}
L523:
	;
	v2186 = int32(base.Ui32(v2091) >> (uint(int32(5)) % 32))
	v2188 = v2186 & int32(65535)
	v2189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 2, 2))))
	if base.Ui32(v2189) <= base.Ui32(v2188) {
		v2231 = v2180
		goto L521
	} else {
		goto L524
	}
L524:
	;
	v2192 = v2091 & int32(31)
	v2193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 0, 2))))
	if base.Ui32(v2188) < base.Ui32(v2193) {
		goto L525
	} else {
		goto L526
	}
L525:
	;
	v2197 = v1364 + v2188<<(uint(int32(2))%32)
	v2198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2197)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2197)), 8, 4))) = v2198 | int32(1)<<(uint(v2192)%32)
	v2242 = int32(0)
	goto L520
L526:
	;
	goto L527
L527:
	;
	v2209 = (v2188-v2193)<<(uint(int32(2))%32) + int32(4)
	if v2209 != 0 {
		goto L528
	} else {
		goto L529
	}
L528:
	;
	base.MemoryFill(m, v1364+v2193<<(uint(int32(2))%32)+int32(8), int32(0), v2209)
	goto L530
L529:
	;
	goto L530
L530:
	;
	v2217 = int32(1)
	v2218 = v2186 + v2217
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 0, 2))) = uint16(v2218)
	v2222 = v1364 + v2188<<(uint(int32(2))%32)
	v2223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2222)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2222)), 8, 4))) = v2223 | v2217<<(uint(v2192)%32)
	v2231 = int32(0)
	goto L521
L531:
	;
	v2245 = F_sp_gcd(m, v1364, v17+int32(4), v1366)
	mBase = m.M
	if v2245 != 0 {
		v2838 = v2245
		v2840 = v1134
		goto L79
	} else {
		goto L532
	}
L532:
	;
	v2246 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 0, 2))))
	if v2246 != int32(1) {
		goto L534
	} else {
		goto L535
	}
L533:
	;
	goto L507
L534:
	;
	v2256 = v17 + int32(4)
	if v2256 == int32(0) {
		goto L539
	} else {
		goto L540
	}
L535:
	;
	v2249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8248, 4)))
	if v2249 != int32(1) {
		goto L534
	} else {
		goto L536
	}
L536:
	;
	v2252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8244, 1))))
	if v2252 == int32(0) {
		goto L533
	} else {
		goto L537
	}
L537:
	;
	goto L534
L538:
	;
	v2262 = F_mp_rand(m, v1364, v2261, l3)
	mBase = m.M
	v2263 = m.ExcPending
	if v2263 != 0 {
		goto L35
	} else {
		goto L542
	}
L539:
	;
	v2261 = int32(0)
	goto L538
L540:
	;
	goto L541
L541:
	;
	v2260 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2256)), 0, 2))))
	v2261 = v2260
	goto L538
L542:
	;
	if v2262 == int32(0) {
		goto L506
	} else {
		goto L543
	}
L543:
	;
	v2838 = v2262
	v2840 = v1134
	goto L79
L544:
	;
	if v2304 != 0 {
		v2838 = v2304
		v2840 = v1134
		goto L79
	} else {
		goto L560
	}
L545:
	;
	goto L544
L546:
	;
	if v1360 == int32(0) {
		v2304 = v2269
		goto L545
	} else {
		goto L547
	}
L547:
	;
	if v1360 == int32(0) {
		v2304 = v2269
		goto L545
	} else {
		goto L548
	}
L548:
	;
	v2276 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 2, 2))))
	v2277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 0, 2))))
	v2278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 0, 2))))
	if base.Ui32(v2276) < base.Ui32(v2277+v2278) {
		v2304 = v2269
		goto L545
	} else {
		goto L549
	}
L549:
	;
	if v2277 != 0 {
		goto L551
	} else {
		goto L552
	}
L550:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 4, 1))) = uint8(v2301)
	v2304 = int32(0)
	goto L545
L551:
	;
	v2282 = v2278
	goto L553
L552:
	;
	v2282 = int32(0)
	goto L553
L553:
	;
	if v2282 == int32(0) {
		goto L554
	} else {
		goto L555
	}
L554:
	;
	v2285 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 0, 2))) = uint16(v2285)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 8, 4))) = v2285
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 4, 1))) = uint8(v2285)
	v2301 = v2285
	goto L550
L555:
	;
	goto L556
L556:
	;
	v2292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 4, 1))))
	v2293 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 4, 1))))
	F__sp_mul(m, v1364, v1360, v1360)
	mBase = m.M
	v2297 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 0, 2))))
	if v2297 != 0 {
		goto L557
	} else {
		goto L558
	}
L557:
	;
	v2298 = v2292 ^ v2293
	goto L559
L558:
	;
	v2298 = int32(0)
	goto L559
L559:
	;
	v2301 = v2298
	goto L550
L560:
	;
	v2309 = F_sp_invmod(m, v1360, v17+int32(4), v1362)
	mBase = m.M
	if v2309 != 0 {
		v2838 = v2309
		v2840 = v1134
		goto L79
	} else {
		goto L561
	}
L561:
	;
	v2311 = v17 + int32(4)
	v2313 = int32(-98)
	if v1362 == int32(0) {
		v2329 = v2313
		goto L563
	} else {
		goto L564
	}
L562:
	;
	if v2329 != 0 {
		v2838 = v2329
		v2840 = v1134
		goto L79
	} else {
		goto L572
	}
L563:
	;
	goto L562
L564:
	;
	if v1364 == int32(0) {
		v2329 = v2313
		goto L563
	} else {
		goto L565
	}
L565:
	;
	if v2311 == int32(0) {
		v2329 = v2313
		goto L563
	} else {
		goto L566
	}
L566:
	;
	if v1362 == int32(0) {
		v2329 = v2313
		goto L563
	} else {
		goto L567
	}
L567:
	;
	if v2311 != v1362 {
		goto L568
	} else {
		goto L569
	}
L568:
	;
	v2323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1362)), 2, 2))))
	v2324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 0, 2))))
	v2325 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1362)), 0, 2))))
	if base.Ui32(v2323) < base.Ui32(v2324+v2325) {
		v2329 = v2313
		goto L563
	} else {
		goto L571
	}
L569:
	;
	goto L570
L570:
	;
	v2328 = F__sp_mulmod(m, v1362, v1364, v2311, v1362)
	mBase = m.M
	v2329 = v2328
	goto L563
L571:
	;
	goto L570
L572:
	;
	if v1360 == int32(0) {
		goto L574
	} else {
		goto L575
	}
L573:
	;
	if v2340 != 0 {
		v2838 = v2340
		v2840 = v1134
		goto L79
	} else {
		goto L577
	}
L574:
	;
	v2340 = int32(-98)
	goto L573
L575:
	;
	goto L576
L576:
	;
	v2333 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 4, 1))) = uint8(v2333)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 8, 4))) = l2
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 0, 2))) = uint16(base.B2i32(l2 != v2333))
	v2340 = v2333
	goto L573
L577:
	;
	v2342 = v17 + int32(8244)
	v2344 = v17 + int32(6184)
	v2348 = int32(-98)
	if v2342 == int32(0) {
		v2383 = v2348
		goto L579
	} else {
		goto L580
	}
L578:
	;
	if v2383 != 0 {
		v2838 = v2383
		v2840 = v1134
		goto L79
	} else {
		goto L594
	}
L579:
	;
	goto L578
L580:
	;
	if v2344 == int32(0) {
		v2383 = v2348
		goto L579
	} else {
		goto L581
	}
L581:
	;
	if l0 == int32(0) {
		v2383 = v2348
		goto L579
	} else {
		goto L582
	}
L582:
	;
	v2355 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	v2356 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2344)), 0, 2))))
	v2357 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2342)), 0, 2))))
	if base.Ui32(v2355) < base.Ui32(v2356+v2357) {
		v2383 = v2348
		goto L579
	} else {
		goto L583
	}
L583:
	;
	if v2356 != 0 {
		goto L585
	} else {
		goto L586
	}
L584:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v2380)
	v2383 = int32(0)
	goto L579
L585:
	;
	v2361 = v2357
	goto L587
L586:
	;
	v2361 = int32(0)
	goto L587
L587:
	;
	if v2361 == int32(0) {
		goto L588
	} else {
		goto L589
	}
L588:
	;
	v2364 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v2364)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v2364
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v2364)
	v2380 = v2364
	goto L584
L589:
	;
	goto L590
L590:
	;
	v2371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2342)), 4, 1))))
	v2372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2344)), 4, 1))))
	F__sp_mul(m, v2342, v2344, l0)
	mBase = m.M
	v2376 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v2376 != 0 {
		goto L591
	} else {
		goto L592
	}
L591:
	;
	v2377 = v2371 ^ v2372
	goto L593
L592:
	;
	v2377 = int32(0)
	goto L593
L593:
	;
	v2380 = v2377
	goto L584
L594:
	;
	v2387 = v17 + int32(4124)
	v2390 = int32(-98)
	if v1362 == int32(0) {
		v2415 = v2390
		goto L596
	} else {
		goto L597
	}
L595:
	;
	if v2419 != 0 {
		v2838 = v2419
		v2840 = v1134
		goto L79
	} else {
		goto L609
	}
L596:
	;
	v2419 = v2415
	goto L595
L597:
	;
	if v2387 == int32(0) {
		v2415 = v2390
		goto L596
	} else {
		goto L598
	}
L598:
	;
	if v1418 == int32(0) {
		v2415 = v2390
		goto L596
	} else {
		goto L599
	}
L599:
	;
	v2397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1362)), 0, 2))))
	if v2387 == v1418 {
		goto L600
	} else {
		goto L601
	}
L600:
	;
	if base.Ui32(int32(512)) < base.Ui32(v2397) {
		v2415 = v2390
		goto L596
	} else {
		goto L608
	}
L601:
	;
	if base.Ui32(int32(512)) < base.Ui32(v2397) {
		goto L600
	} else {
		goto L602
	}
L602:
	;
	v2402 = F_sp_div_2(m, v1362, v2387, int32(0), v1418)
	mBase = m.M
	if v2402 != 0 {
		v2415 = v2402
		goto L596
	} else {
		goto L603
	}
L603:
	;
	v2403 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 0, 2))))
	if v2403 == int32(0) {
		goto L604
	} else {
		goto L605
	}
L604:
	;
	v2419 = int32(0)
	goto L595
L605:
	;
	goto L606
L606:
	;
	v2408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 4, 1))))
	v2409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2387)), 4, 1))))
	if v2408 == v2409 {
		v2415 = int32(0)
		goto L596
	} else {
		goto L607
	}
L607:
	;
	v2411 = F_sp_add(m, v1418, v2387, v1418)
	mBase = m.M
	v2419 = v2411
	goto L595
L608:
	;
	v2414 = F__sp_mod(m, v1362, v2387, v1418)
	mBase = m.M
	v2415 = v2414
	goto L596
L609:
	;
	v2421 = v17 + int32(2064)
	v2424 = int32(-98)
	if v1362 == int32(0) {
		v2449 = v2424
		goto L611
	} else {
		goto L612
	}
L610:
	;
	if v2453 != 0 {
		v2838 = v2453
		v2840 = v1134
		goto L79
	} else {
		goto L624
	}
L611:
	;
	v2453 = v2449
	goto L610
L612:
	;
	if v2421 == int32(0) {
		v2449 = v2424
		goto L611
	} else {
		goto L613
	}
L613:
	;
	if v1420 == int32(0) {
		v2449 = v2424
		goto L611
	} else {
		goto L614
	}
L614:
	;
	v2431 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1362)), 0, 2))))
	if v2421 == v1420 {
		goto L615
	} else {
		goto L616
	}
L615:
	;
	if base.Ui32(int32(512)) < base.Ui32(v2431) {
		v2449 = v2424
		goto L611
	} else {
		goto L623
	}
L616:
	;
	if base.Ui32(int32(512)) < base.Ui32(v2431) {
		goto L615
	} else {
		goto L617
	}
L617:
	;
	v2436 = F_sp_div_2(m, v1362, v2421, int32(0), v1420)
	mBase = m.M
	if v2436 != 0 {
		v2449 = v2436
		goto L611
	} else {
		goto L618
	}
L618:
	;
	v2437 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 0, 2))))
	if v2437 == int32(0) {
		goto L619
	} else {
		goto L620
	}
L619:
	;
	v2453 = int32(0)
	goto L610
L620:
	;
	goto L621
L621:
	;
	v2442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 4, 1))))
	v2443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2421)), 4, 1))))
	if v2442 == v2443 {
		v2449 = int32(0)
		goto L611
	} else {
		goto L622
	}
L622:
	;
	v2445 = F_sp_add(m, v1420, v2421, v1420)
	mBase = m.M
	v2453 = v2445
	goto L610
L623:
	;
	v2448 = F__sp_mod(m, v1362, v2421, v1420)
	mBase = m.M
	v2449 = v2448
	goto L611
L624:
	;
	v2455 = v17 + int32(8244)
	v2456 = int32(2)
	v2458 = v17 + int32(4)
	v2464 = int32(-98)
	if v2455 == int32(0) {
		v2715 = v2464
		goto L626
	} else {
		goto L627
	}
L625:
	;
	if v2727 != 0 {
		v2838 = v2727
		v2840 = v1134
		goto L79
	} else {
		goto L680
	}
L626:
	;
	v2727 = v2715
	goto L625
L627:
	;
	if v2458 == int32(0) {
		v2715 = v2464
		goto L626
	} else {
		goto L628
	}
L628:
	;
	v2469 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 0, 2))))
	v2470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 4, 1))))
	switch v2470 {
	case 0:
		goto L631
	case 1:
		goto L632
	default:
		goto L630
	}
L629:
	;
	v2715 = int32(0)
	goto L626
L630:
	;
	if base.Ui32(v2469&int32(65535)) <= base.Ui32(int32(1)) {
		goto L654
	} else {
		goto L655
	}
L631:
	;
	v2572 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 2, 2))))
	if base.Ui32(v2572) < base.Ui32(v2469&int32(65535)) {
		v2715 = v2464
		goto L626
	} else {
		goto L652
	}
L632:
	;
	v2471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 2, 2))))
	if base.Ui32(v2471) <= base.Ui32(v2469&int32(65535)) {
		v2715 = v2464
		goto L626
	} else {
		goto L633
	}
L633:
	;
	v2475 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 4, 1))) = uint8(v2475)
	v2477 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 0, 2))))
	if v2477 == int32(0) {
		goto L634
	} else {
		goto L635
	}
L634:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 8, 4))) = v2456
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 0, 2))) = uint16(int32(1))
	v2727 = int32(0)
	goto L625
L635:
	;
	goto L636
L636:
	;
	v2485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 0, 2))) = uint16(v2477)
	v2487 = v2456 + v2485
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 8, 4))) = v2487
	if base.Ui32(v2485) <= base.Ui32(v2487) {
		v2540 = int32(0)
		goto L637
	} else {
		goto L638
	}
L637:
	;
	if v2455 == v2458 {
		goto L629
	} else {
		goto L647
	}
L638:
	;
	v2491 = int32(1)
	v2492 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 0, 2))))
	if base.Ui32(v2492) < base.Ui32(int32(2)) {
		v2519 = v2491
		v2521 = v2492
		goto L639
	} else {
		goto L640
	}
L639:
	;
	if v2519 != v2521 {
		v2540 = v2519
		goto L637
	} else {
		goto L645
	}
L640:
	;
	v2497 = int32(12)
	v2499 = v2491
	goto L641
L641:
	;
	v2506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455+v2497)), 0, 4)))
	v2508 = v2506 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2497+v2458)), 0, 4))) = v2508
	v2510 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 0, 2))))
	if v2508 != 0 {
		v2519 = v2499
		v2521 = v2510
		goto L639
	} else {
		goto L643
	}
L642:
	;
	v2519 = v2514
	v2521 = v2510
	goto L639
L643:
	;
	v2514 = v2499 + int32(1)
	if base.Ui32(v2514) < base.Ui32(v2510) {
		v2497 = v2497 + int32(4)
		v2499 = v2514
		goto L641
	} else {
		goto L644
	}
L644:
	;
	goto L642
L645:
	;
	v2525 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 2, 2))))
	if base.Ui32(v2525) <= base.Ui32(v2519) {
		v2715 = v2464
		goto L626
	} else {
		goto L646
	}
L646:
	;
	v2527 = int32(1)
	v2528 = v2477 + v2527
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 0, 2))) = uint16(v2528)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(12)+v2519<<(uint(int32(2))%32))), 0, 4))) = v2527
	v2540 = v2519
	goto L637
L647:
	;
	v2547 = v2540 + int32(1)
	v2548 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 0, 2))))
	if base.Ui32(v2548) <= base.Ui32(v2547) {
		goto L629
	} else {
		goto L648
	}
L648:
	;
	v2555 = v2547
	v2558 = v2540<<(uint(int32(2))%32) + int32(12)
	goto L649
L649:
	;
	v2564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455+v2558)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458+v2558)), 0, 4))) = v2564
	v2569 = v2555 + int32(1)
	v2570 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 0, 2))))
	if base.Ui32(v2569) < base.Ui32(v2570) {
		v2555 = v2569
		v2558 = v2558 + int32(4)
		goto L649
	} else {
		goto L651
	}
L650:
	;
	goto L629
L651:
	;
	goto L650
L652:
	;
	goto L630
L653:
	;
	v2695 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 4, 1))) = uint8(v2695)
	v2697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 0, 2))) = uint16(v2695)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 8, 4))) = v2456 - v2697
	goto L629
L654:
	;
	v2580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 8, 4)))
	if base.Ui32(v2580) < base.Ui32(v2456) {
		goto L653
	} else {
		goto L657
	}
L655:
	;
	goto L656
L656:
	;
	v2582 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 4, 1))) = uint8(v2582)
	v2584 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 0, 2))) = uint16(v2584)
	if v2584 == v2582 {
		goto L658
	} else {
		goto L659
	}
L657:
	;
	goto L656
L658:
	;
	v2588 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 8, 4))) = v2588
	v2727 = v2588
	goto L625
L659:
	;
	goto L660
L660:
	;
	v2591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 8, 4))) = v2591 - v2456
	if base.Ui32(v2456) <= base.Ui32(v2591) {
		v2634 = int32(1)
		goto L661
	} else {
		goto L662
	}
L661:
	;
	if v2455 == v2458 {
		goto L669
	} else {
		goto L670
	}
L662:
	;
	v2596 = int32(2)
	v2597 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 0, 2))))
	if base.Ui32(v2597) < base.Ui32(v2596) {
		v2634 = v2596
		goto L661
	} else {
		goto L663
	}
L663:
	;
	v2603 = int32(12)
	v2605 = int32(1)
	goto L664
L664:
	;
	v2612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455+v2603)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2603+v2458)), 0, 4))) = v2612 - int32(1)
	if v2612 != 0 {
		v2623 = v2605
		goto L666
	} else {
		goto L667
	}
L665:
	;
	v2634 = v2623 + int32(1)
	goto L661
L666:
	;
	goto L665
L667:
	;
	v2619 = v2605 + int32(1)
	v2620 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 0, 2))))
	if base.Ui32(v2619) < base.Ui32(v2620) {
		v2603 = v2603 + int32(4)
		v2605 = v2619
		goto L664
	} else {
		goto L668
	}
L668:
	;
	v2623 = v2619
	goto L666
L669:
	;
	v2673 = v2584<<(uint(int32(2))%32) + v2458 + int32(4)
	v2677 = v2584
	goto L676
L670:
	;
	v2636 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 0, 2))))
	if base.Ui32(v2636) <= base.Ui32(v2634) {
		goto L669
	} else {
		goto L671
	}
L671:
	;
	v2643 = v2634<<(uint(int32(2))%32) + int32(8)
	v2645 = v2634
	goto L672
L672:
	;
	v2652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455+v2643)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2643+v2458)), 0, 4))) = v2652
	v2657 = v2645 + int32(1)
	v2658 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2455)), 0, 2))))
	if base.Ui32(v2657) < base.Ui32(v2658) {
		v2643 = v2643 + int32(4)
		v2645 = v2657
		goto L672
	} else {
		goto L674
	}
L673:
	;
	goto L669
L674:
	;
	goto L673
L675:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2458)), 0, 2))) = uint16(v2693)
	goto L629
L676:
	;
	v2681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2673)), 0, 4)))
	if v2681 != 0 {
		v2693 = v2677
		goto L675
	} else {
		goto L678
	}
L677:
	;
	v2693 = int32(0)
	goto L675
L678:
	;
	if base.B2i32(v2677 < int32(2)) == int32(0) {
		v2673 = v2673 - int32(4)
		v2677 = v2677 - int32(1)
		goto L676
	} else {
		goto L679
	}
L679:
	;
	goto L677
L680:
	;
	v2729 = v17 + int32(6184)
	v2731 = v17 + int32(4)
	v2733 = v17 + int32(8244)
	v2735 = int32(-98)
	if v2729 == int32(0) {
		v2746 = v2735
		goto L682
	} else {
		goto L683
	}
L681:
	;
	if v2746 != 0 {
		v2838 = v2746
		v2840 = v1134
		goto L79
	} else {
		goto L687
	}
L682:
	;
	goto L681
L683:
	;
	if v2731 == int32(0) {
		v2746 = v2735
		goto L682
	} else {
		goto L684
	}
L684:
	;
	if v2733 == int32(0) {
		v2746 = v2735
		goto L682
	} else {
		goto L685
	}
L685:
	;
	if v1422 == int32(0) {
		v2746 = v2735
		goto L682
	} else {
		goto L686
	}
L686:
	;
	v2744 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2731)), 0, 2))))
	v2745 = F_sp_exptmod_ex(m, v2729, v2731, v2744, v2733, v1422)
	mBase = m.M
	v2746 = v2745
	goto L682
L687:
	;
	v2748 = v17 + int32(8244)
	v2749 = int32(0)
	v2758 = base.B2i32(v2748 == v2749) | base.B2i32(v1364 == v2749)
	if v2758 != 0 {
		goto L689
	} else {
		goto L690
	}
L688:
	;
	if v2786 != 0 {
		v2838 = v2786
		v2840 = v1134
		goto L79
	} else {
		goto L704
	}
L689:
	;
	v2759 = int32(-98)
	goto L691
L690:
	;
	v2759 = v2749
	goto L691
L691:
	;
	v2761 = base.B2i32(v2748 == v1364)
	if v2748 == v1364 {
		goto L692
	} else {
		goto L693
	}
L692:
	;
	v2762 = v2759
	goto L694
L693:
	;
	v2762 = int32(-98)
	goto L694
L694:
	;
	if v2748 == v1364 {
		v2786 = v2762
		goto L695
	} else {
		goto L696
	}
L695:
	;
	goto L688
L696:
	;
	if v2758 != 0 {
		v2786 = v2762
		goto L695
	} else {
		goto L697
	}
L697:
	;
	v2764 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2748)), 0, 2))))
	v2765 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 2, 2))))
	if base.Ui32(v2765) < base.Ui32(v2764) {
		v2786 = int32(-98)
		goto L695
	} else {
		goto L698
	}
L698:
	;
	if v2764 == int32(0) {
		goto L700
	} else {
		goto L701
	}
L699:
	;
	v2781 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2748)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 0, 2))) = uint16(v2781)
	v2783 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2748)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 4, 1))) = uint8(v2783)
	v2786 = int32(0)
	goto L695
L700:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 8, 4))) = int32(0)
	goto L699
L701:
	;
	goto L702
L702:
	;
	v2772 = v2764 << (uint(int32(2)) % 32)
	if v2772 == int32(0) {
		goto L699
	} else {
		goto L703
	}
L703:
	;
	base.MemoryCopy(m, l0+int32(6188), v17+int32(8252), v2772)
	goto L699
L704:
	;
	v2789 = v17 + int32(6184)
	v2790 = int32(0)
	v2799 = base.B2i32(v2789 == v2790) | base.B2i32(v1366 == v2790)
	if v2799 != 0 {
		goto L706
	} else {
		goto L707
	}
L705:
	;
	if v2827 != 0 {
		v2838 = v2827
		v2840 = v1134
		goto L79
	} else {
		goto L721
	}
L706:
	;
	v2800 = int32(-98)
	goto L708
L707:
	;
	v2800 = v2790
	goto L708
L708:
	;
	v2802 = base.B2i32(v2789 == v1366)
	if v2789 == v1366 {
		goto L709
	} else {
		goto L710
	}
L709:
	;
	v2803 = v2800
	goto L711
L710:
	;
	v2803 = int32(-98)
	goto L711
L711:
	;
	if v2789 == v1366 {
		v2827 = v2803
		goto L712
	} else {
		goto L713
	}
L712:
	;
	goto L705
L713:
	;
	if v2799 != 0 {
		v2827 = v2803
		goto L712
	} else {
		goto L714
	}
L714:
	;
	v2805 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2789)), 0, 2))))
	v2806 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 2, 2))))
	if base.Ui32(v2806) < base.Ui32(v2805) {
		v2827 = int32(-98)
		goto L712
	} else {
		goto L715
	}
L715:
	;
	if v2805 == int32(0) {
		goto L717
	} else {
		goto L718
	}
L716:
	;
	v2822 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2789)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 0, 2))) = uint16(v2822)
	v2824 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2789)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 4, 1))) = uint8(v2824)
	v2827 = int32(0)
	goto L712
L717:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1366)), 8, 4))) = int32(0)
	goto L716
L718:
	;
	goto L719
L719:
	;
	v2813 = v2805 << (uint(int32(2)) % 32)
	if v2813 == int32(0) {
		goto L716
	} else {
		goto L720
	}
L720:
	;
	base.MemoryCopy(m, l0+int32(8248), v17+int32(6192), v2813)
	goto L716
L721:
	;
	v2829 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16488, 4))) = v2829
	v2838 = int32(0)
	v2840 = v2829
	goto L79
L722:
	;
	v2934 = v17 + int32(2064)
	if v2934 != 0 {
		goto L749
	} else {
		goto L750
	}
L723:
	;
	v2852 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2848)), 2, 2))))
	v2854 = v2852 << (uint(int32(2)) % 32)
	v2855 = base.AtomicFence(m)
	v2857 = v17 + int32(4132)
	if v2857&int32(3) == int32(0) {
		v2900 = v2854
		v2901 = v2857
		goto L727
	} else {
		goto L728
	}
L724:
	;
	goto L725
L725:
	;
	goto L722
L726:
	;
	v2924 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2848)), 0, 2))) = uint16(v2924)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2848)), 8, 4))) = v2924
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2848)), 4, 1))) = uint8(v2924)
	goto L725
L727:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2900) {
		goto L739
	} else {
		goto L740
	}
L728:
	;
	if v2852 == int32(0) {
		goto L726
	} else {
		goto L729
	}
L729:
	;
	v2864 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2848)), 8, 1))) = uint8(v2864)
	v2867 = v17 + int32(4133)
	if v2867&int32(3) == v2864 {
		goto L730
	} else {
		goto L731
	}
L730:
	;
	v2900 = v2854 - int32(1)
	v2901 = v2867
	goto L727
L731:
	;
	goto L732
L732:
	;
	v2874 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2848)), 9, 1))) = uint8(v2874)
	v2877 = v17 + int32(4134)
	if v2877&int32(3) == v2874 {
		goto L733
	} else {
		goto L734
	}
L733:
	;
	v2900 = v2854 - int32(2)
	v2901 = v2877
	goto L727
L734:
	;
	goto L735
L735:
	;
	v2884 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2848)), 10, 1))) = uint8(v2884)
	v2887 = v17 + int32(4135)
	if v2887&int32(3) == v2884 {
		goto L736
	} else {
		goto L737
	}
L736:
	;
	v2900 = v2854 - int32(3)
	v2901 = v2887
	goto L727
L737:
	;
	goto L738
L738:
	;
	v2894 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2848)), 11, 1))) = uint8(v2894)
	v2900 = v2854 - int32(4)
	v2901 = v17 + int32(4136)
	goto L727
L739:
	;
	v2905 = v2900 & int32(-4)
	if v2905 != 0 {
		goto L742
	} else {
		goto L743
	}
L740:
	;
	v2911 = v2900
	v2912 = v2901
	goto L741
L741:
	;
	if v2911 == int32(0) {
		goto L745
	} else {
		goto L746
	}
L742:
	;
	base.MemoryFill(m, v2901, int32(0), v2905)
	goto L744
L743:
	;
	goto L744
L744:
	;
	v2911 = v2900 & int32(3)
	v2912 = v2901 + v2905
	goto L741
L745:
	;
	v2920 = base.AtomicFence(m)
	goto L726
L746:
	;
	if v2911 == int32(0) {
		goto L745
	} else {
		goto L747
	}
L747:
	;
	base.MemoryFill(m, v2912, int32(0), v2911)
	goto L745
L748:
	;
	v3020 = v17 + int32(4)
	if v3020 != 0 {
		goto L775
	} else {
		goto L776
	}
L749:
	;
	v2938 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2934)), 2, 2))))
	v2940 = v2938 << (uint(int32(2)) % 32)
	v2941 = base.AtomicFence(m)
	v2943 = v17 + int32(2072)
	if v2943&int32(3) == int32(0) {
		v2986 = v2940
		v2987 = v2943
		goto L753
	} else {
		goto L754
	}
L750:
	;
	goto L751
L751:
	;
	goto L748
L752:
	;
	v3010 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2934)), 0, 2))) = uint16(v3010)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2934)), 8, 4))) = v3010
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2934)), 4, 1))) = uint8(v3010)
	goto L751
L753:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2986) {
		goto L765
	} else {
		goto L766
	}
L754:
	;
	if v2938 == int32(0) {
		goto L752
	} else {
		goto L755
	}
L755:
	;
	v2950 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2934)), 8, 1))) = uint8(v2950)
	v2953 = v17 + int32(2073)
	if v2953&int32(3) == v2950 {
		goto L756
	} else {
		goto L757
	}
L756:
	;
	v2986 = v2940 - int32(1)
	v2987 = v2953
	goto L753
L757:
	;
	goto L758
L758:
	;
	v2960 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2934)), 9, 1))) = uint8(v2960)
	v2963 = v17 + int32(2074)
	if v2963&int32(3) == v2960 {
		goto L759
	} else {
		goto L760
	}
L759:
	;
	v2986 = v2940 - int32(2)
	v2987 = v2963
	goto L753
L760:
	;
	goto L761
L761:
	;
	v2970 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2934)), 10, 1))) = uint8(v2970)
	v2973 = v17 + int32(2075)
	if v2973&int32(3) == v2970 {
		goto L762
	} else {
		goto L763
	}
L762:
	;
	v2986 = v2940 - int32(3)
	v2987 = v2973
	goto L753
L763:
	;
	goto L764
L764:
	;
	v2980 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2934)), 11, 1))) = uint8(v2980)
	v2986 = v2940 - int32(4)
	v2987 = v17 + int32(2076)
	goto L753
L765:
	;
	v2991 = v2986 & int32(-4)
	if v2991 != 0 {
		goto L768
	} else {
		goto L769
	}
L766:
	;
	v2997 = v2986
	v2998 = v2987
	goto L767
L767:
	;
	if v2997 == int32(0) {
		goto L771
	} else {
		goto L772
	}
L768:
	;
	base.MemoryFill(m, v2987, int32(0), v2991)
	goto L770
L769:
	;
	goto L770
L770:
	;
	v2997 = v2986 & int32(3)
	v2998 = v2987 + v2991
	goto L767
L771:
	;
	v3006 = base.AtomicFence(m)
	goto L752
L772:
	;
	if v2997 == int32(0) {
		goto L771
	} else {
		goto L773
	}
L773:
	;
	base.MemoryFill(m, v2998, int32(0), v2997)
	goto L771
L774:
	;
	v3106 = v17 + int32(8244)
	if v3106 != 0 {
		goto L801
	} else {
		goto L802
	}
L775:
	;
	v3024 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3020)), 2, 2))))
	v3026 = v3024 << (uint(int32(2)) % 32)
	v3027 = base.AtomicFence(m)
	v3029 = v17 + int32(12)
	if v3029&int32(3) == int32(0) {
		v3072 = v3026
		v3073 = v3029
		goto L779
	} else {
		goto L780
	}
L776:
	;
	goto L777
L777:
	;
	goto L774
L778:
	;
	v3096 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3020)), 0, 2))) = uint16(v3096)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3020)), 8, 4))) = v3096
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3020)), 4, 1))) = uint8(v3096)
	goto L777
L779:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v3072) {
		goto L791
	} else {
		goto L792
	}
L780:
	;
	if v3024 == int32(0) {
		goto L778
	} else {
		goto L781
	}
L781:
	;
	v3036 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3020)), 8, 1))) = uint8(v3036)
	v3039 = v17 + int32(13)
	if v3039&int32(3) == v3036 {
		goto L782
	} else {
		goto L783
	}
L782:
	;
	v3072 = v3026 - int32(1)
	v3073 = v3039
	goto L779
L783:
	;
	goto L784
L784:
	;
	v3046 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3020)), 9, 1))) = uint8(v3046)
	v3049 = v17 + int32(14)
	if v3049&int32(3) == v3046 {
		goto L785
	} else {
		goto L786
	}
L785:
	;
	v3072 = v3026 - int32(2)
	v3073 = v3049
	goto L779
L786:
	;
	goto L787
L787:
	;
	v3056 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3020)), 10, 1))) = uint8(v3056)
	v3059 = v17 + int32(15)
	if v3059&int32(3) == v3056 {
		goto L788
	} else {
		goto L789
	}
L788:
	;
	v3072 = v3026 - int32(3)
	v3073 = v3059
	goto L779
L789:
	;
	goto L790
L790:
	;
	v3066 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3020)), 11, 1))) = uint8(v3066)
	v3072 = v3026 - int32(4)
	v3073 = v17 + int32(16)
	goto L779
L791:
	;
	v3077 = v3072 & int32(-4)
	if v3077 != 0 {
		goto L794
	} else {
		goto L795
	}
L792:
	;
	v3083 = v3072
	v3084 = v3073
	goto L793
L793:
	;
	if v3083 == int32(0) {
		goto L797
	} else {
		goto L798
	}
L794:
	;
	base.MemoryFill(m, v3073, int32(0), v3077)
	goto L796
L795:
	;
	goto L796
L796:
	;
	v3083 = v3072 & int32(3)
	v3084 = v3073 + v3077
	goto L793
L797:
	;
	v3092 = base.AtomicFence(m)
	goto L778
L798:
	;
	if v3083 == int32(0) {
		goto L797
	} else {
		goto L799
	}
L799:
	;
	base.MemoryFill(m, v3084, int32(0), v3083)
	goto L797
L800:
	;
	v3192 = v17 + int32(6184)
	if v3192 != 0 {
		goto L827
	} else {
		goto L828
	}
L801:
	;
	v3110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3106)), 2, 2))))
	v3112 = v3110 << (uint(int32(2)) % 32)
	v3113 = base.AtomicFence(m)
	v3115 = v17 + int32(8252)
	if v3115&int32(3) == int32(0) {
		v3158 = v3112
		v3159 = v3115
		goto L805
	} else {
		goto L806
	}
L802:
	;
	goto L803
L803:
	;
	goto L800
L804:
	;
	v3182 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3106)), 0, 2))) = uint16(v3182)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3106)), 8, 4))) = v3182
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3106)), 4, 1))) = uint8(v3182)
	goto L803
L805:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v3158) {
		goto L817
	} else {
		goto L818
	}
L806:
	;
	if v3110 == int32(0) {
		goto L804
	} else {
		goto L807
	}
L807:
	;
	v3122 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3106)), 8, 1))) = uint8(v3122)
	v3125 = v17 + int32(8253)
	if v3125&int32(3) == v3122 {
		goto L808
	} else {
		goto L809
	}
L808:
	;
	v3158 = v3112 - int32(1)
	v3159 = v3125
	goto L805
L809:
	;
	goto L810
L810:
	;
	v3132 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3106)), 9, 1))) = uint8(v3132)
	v3135 = v17 + int32(8254)
	if v3135&int32(3) == v3132 {
		goto L811
	} else {
		goto L812
	}
L811:
	;
	v3158 = v3112 - int32(2)
	v3159 = v3135
	goto L805
L812:
	;
	goto L813
L813:
	;
	v3142 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3106)), 10, 1))) = uint8(v3142)
	v3145 = v17 + int32(8255)
	if v3145&int32(3) == v3142 {
		goto L814
	} else {
		goto L815
	}
L814:
	;
	v3158 = v3112 - int32(3)
	v3159 = v3145
	goto L805
L815:
	;
	goto L816
L816:
	;
	v3152 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3106)), 11, 1))) = uint8(v3152)
	v3158 = v3112 - int32(4)
	v3159 = v17 + int32(8256)
	goto L805
L817:
	;
	v3163 = v3158 & int32(-4)
	if v3163 != 0 {
		goto L820
	} else {
		goto L821
	}
L818:
	;
	v3169 = v3158
	v3170 = v3159
	goto L819
L819:
	;
	if v3169 == int32(0) {
		goto L823
	} else {
		goto L824
	}
L820:
	;
	base.MemoryFill(m, v3159, int32(0), v3163)
	goto L822
L821:
	;
	goto L822
L822:
	;
	v3169 = v3158 & int32(3)
	v3170 = v3159 + v3163
	goto L819
L823:
	;
	v3178 = base.AtomicFence(m)
	goto L804
L824:
	;
	if v3169 == int32(0) {
		goto L823
	} else {
		goto L825
	}
L825:
	;
	base.MemoryFill(m, v3170, int32(0), v3169)
	goto L823
L826:
	;
	if v2840 != 0 {
		v3286 = int32(0)
		goto L1
	} else {
		goto L852
	}
L827:
	;
	v3196 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3192)), 2, 2))))
	v3198 = v3196 << (uint(int32(2)) % 32)
	v3199 = base.AtomicFence(m)
	v3201 = v17 + int32(6192)
	if v3201&int32(3) == int32(0) {
		v3244 = v3198
		v3245 = v3201
		goto L831
	} else {
		goto L832
	}
L828:
	;
	goto L829
L829:
	;
	goto L826
L830:
	;
	v3268 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3192)), 0, 2))) = uint16(v3268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3192)), 8, 4))) = v3268
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3192)), 4, 1))) = uint8(v3268)
	goto L829
L831:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v3244) {
		goto L843
	} else {
		goto L844
	}
L832:
	;
	if v3196 == int32(0) {
		goto L830
	} else {
		goto L833
	}
L833:
	;
	v3208 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3192)), 8, 1))) = uint8(v3208)
	v3211 = v17 + int32(6193)
	if v3211&int32(3) == v3208 {
		goto L834
	} else {
		goto L835
	}
L834:
	;
	v3244 = v3198 - int32(1)
	v3245 = v3211
	goto L831
L835:
	;
	goto L836
L836:
	;
	v3218 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3192)), 9, 1))) = uint8(v3218)
	v3221 = v17 + int32(6194)
	if v3221&int32(3) == v3218 {
		goto L837
	} else {
		goto L838
	}
L837:
	;
	v3244 = v3198 - int32(2)
	v3245 = v3221
	goto L831
L838:
	;
	goto L839
L839:
	;
	v3228 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3192)), 10, 1))) = uint8(v3228)
	v3231 = v17 + int32(6195)
	if v3231&int32(3) == v3228 {
		goto L840
	} else {
		goto L841
	}
L840:
	;
	v3244 = v3198 - int32(3)
	v3245 = v3231
	goto L831
L841:
	;
	goto L842
L842:
	;
	v3238 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3192)), 11, 1))) = uint8(v3238)
	v3244 = v3198 - int32(4)
	v3245 = v17 + int32(6196)
	goto L831
L843:
	;
	v3249 = v3244 & int32(-4)
	if v3249 != 0 {
		goto L846
	} else {
		goto L847
	}
L844:
	;
	v3255 = v3244
	v3256 = v3245
	goto L845
L845:
	;
	if v3255 == int32(0) {
		goto L849
	} else {
		goto L850
	}
L846:
	;
	base.MemoryFill(m, v3245, int32(0), v3249)
	goto L848
L847:
	;
	goto L848
L848:
	;
	v3255 = v3244 & int32(3)
	v3256 = v3245 + v3249
	goto L845
L849:
	;
	v3264 = base.AtomicFence(m)
	goto L830
L850:
	;
	if v3255 == int32(0) {
		goto L849
	} else {
		goto L851
	}
L851:
	;
	base.MemoryFill(m, v3256, int32(0), v3255)
	goto L849
L852:
	;
	v3278 = F_wc_FreeRsaKey(m, l0)
	mBase = m.M
	v3279 = m.ExcPending
	if v3279 != 0 {
		goto L35
	} else {
		goto L853
	}
L853:
	;
	v3286 = v2838
	goto L1
}
func F_wc_Md5Transform(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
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
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v154 int32
	_ = v154
	var v163 int32
	_ = v163
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v263 int32
	_ = v263
	var v276 int32
	_ = v276
	var v285 int32
	_ = v285
	var v294 int32
	_ = v294
	var v303 int32
	_ = v303
	var v316 int32
	_ = v316
	var v325 int32
	_ = v325
	var v334 int32
	_ = v334
	var v343 int32
	_ = v343
	var v355 int32
	_ = v355
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v417 int32
	_ = v417
	var v428 int32
	_ = v428
	var v436 int32
	_ = v436
	var v446 int32
	_ = v446
	var v453 int32
	_ = v453
	var v464 int32
	_ = v464
	var v472 int32
	_ = v472
	var v482 int32
	_ = v482
	var v489 int32
	_ = v489
	var v500 int32
	_ = v500
	var v510 int32
	_ = v510
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v571 int32
	_ = v571
	var v585 int32
	_ = v585
	var v595 int32
	_ = v595
	var v605 int32
	_ = v605
	var v615 int32
	_ = v615
	var v629 int32
	_ = v629
	var v639 int32
	_ = v639
	var v649 int32
	_ = v649
	var v659 int32
	_ = v659
	var v672 int32
	_ = v672
	var v685 int32
	_ = v685
	var v702 int32
	_ = v702
	v4 = int32(-173)
	if l0 == int32(0) {
		v702 = v4
	} else {
		if l1 == int32(0) {
			v702 = v4
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v53 = int32(7)
			v55 = base.I32_rotl(v37+v42+(v44&(v45^v46)^v45)-int32(680876936), v53) + v44
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v68 = int32(12)
			v70 = base.I32_rotl(v40+v45+(v55&(v44^v46)^v46)-int32(389564586), v68) + v55
			v77 = int32(17)
			v79 = base.I32_rotl(v46+v59+(v70&(v55^v44)^v44)+int32(606105819), v77) + v70
			v86 = int32(22)
			v88 = base.I32_rotl(v44+v57+(v79&(v55^v70)^v55)-int32(1044525330), v86) + v79
			v97 = base.I32_rotl(v34+v55+(v88&(v70^v79)^v70)-int32(176418897), v53) + v88
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			v112 = base.I32_rotl(v70+v41+(v97&(v88^v79)^v79)+int32(1200080426), v68) + v97
			v121 = base.I32_rotl(v101+v79+(v112&(v88^v97)^v88)-int32(1473231341), v77) + v112
			v130 = base.I32_rotl(v99+v88+(v121&(v112^v97)^v97)-int32(45705983), v86) + v121
			v139 = base.I32_rotl(v35+v97+(v130&(v121^v112)^v112)+int32(1770035416), v53) + v130
			v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
			v154 = base.I32_rotl(v112+v38+(v139&(v121^v130)^v121)-int32(1958414417), v68) + v139
			v163 = base.I32_rotl(v143+v121+(v154&(v130^v139)^v130)-int32(42063), v77) + v154
			v172 = base.I32_rotl(v141+v130+(v163&(v154^v139)^v139)-int32(1990404162), v86) + v163
			v181 = base.I32_rotl(v36+v139+(v172&(v154^v163)^v154)+int32(1804603682), v53) + v172
			v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
			v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			v196 = base.I32_rotl(v154+v39+(v181&(v163^v172)^v163)-int32(40341101), v68) + v181
			v205 = base.I32_rotl(v185+v163+(v196&(v172^v181)^v172)-int32(1502002290), v77) + v196
			v214 = base.I32_rotl(v183+v172+(v205&(v181^v196)^v181)+int32(1236535329), v86) + v205
			v221 = int32(5)
			v223 = base.I32_rotl(v40+v181+((v214^v205)&v196^v205)-int32(165796510), v221) + v214
			v234 = int32(9)
			v236 = base.I32_rotl(v196+v101+((v214^v223)&v205^v214)-int32(1069501632), v234) + v223
			v243 = int32(14)
			v245 = base.I32_rotl(v205+v141+((v236^v223)&v214^v223)+int32(643717713), v243) + v236
			v252 = int32(20)
			v254 = base.I32_rotl(v214+v37+((v245^v236)&v223^v236)-int32(373897302), v252) + v245
			v263 = base.I32_rotl(v41+v223+((v254^v245)&v236^v245)-int32(701558691), v221) + v254
			v276 = base.I32_rotl(v236+v143+((v254^v263)&v245^v254)+int32(38016083), v234) + v263
			v285 = base.I32_rotl(v245+v183+((v276^v263)&v254^v263)-int32(660478335), v243) + v276
			v294 = base.I32_rotl(v254+v34+((v285^v276)&v263^v276)-int32(405537848), v252) + v285
			v303 = base.I32_rotl(v38+v263+((v294^v285)&v276^v285)+int32(568446438), v221) + v294
			v316 = base.I32_rotl(v276+v185+((v294^v303)&v285^v294)-int32(1019803690), v234) + v303
			v325 = base.I32_rotl(v285+v57+((v316^v303)&v294^v303)-int32(187363961), v243) + v316
			v334 = base.I32_rotl(v294+v35+((v325^v316)&v303^v316)+int32(1163531501), v252) + v325
			v343 = base.I32_rotl(v39+v303+((v334^v325)&v316^v325)-int32(1444681467), v221) + v334
			v355 = base.I32_rotl(v316+v59+((v334^v343)&v325^v334)-int32(51403784), v234) + v343
			v364 = base.I32_rotl(v325+v99+((v355^v343)&v334^v343)+int32(1735328473), v243) + v355
			v365 = v364 ^ v355
			v374 = base.I32_rotl(v334+v36+(v365&v343^v355)-int32(1926607734), v252) + v364
			v379 = int32(4)
			v381 = base.I32_rotl(v41+v343+(v365^v374)-int32(378558), v379) + v374
			v390 = int32(11)
			v392 = base.I32_rotl(v355+v35+(v374^v364^v381)-int32(2022574463), v390) + v381
			v398 = int32(16)
			v400 = base.I32_rotl(v364+v141+(v392^(v374^v381))+int32(1839030562), v398) + v392
			v408 = int32(23)
			v410 = base.I32_rotl(v374+v185+(v392^v381^v400)-int32(35309556), v408) + v400
			v417 = base.I32_rotl(v40+v381+(v400^v392^v410)-int32(1530992060), v379) + v410
			v428 = base.I32_rotl(v392+v34+(v410^v400^v417)+int32(1272893353), v390) + v417
			v436 = base.I32_rotl(v400+v99+(v428^(v410^v417))-int32(155497632), v398) + v428
			v446 = base.I32_rotl(v410+v143+(v428^v417^v436)-int32(1094730640), v408) + v436
			v453 = base.I32_rotl(v39+v417+(v436^v428^v446)+int32(681279174), v379) + v446
			v464 = base.I32_rotl(v428+v37+(v446^v436^v453)-int32(358537222), v390) + v453
			v472 = base.I32_rotl(v436+v57+(v464^(v446^v453))-int32(722521979), v398) + v464
			v482 = base.I32_rotl(v446+v101+(v464^v453^v472)+int32(76029189), v408) + v472
			v489 = base.I32_rotl(v38+v453+(v472^v464^v482)-int32(640364487), v379) + v482
			v500 = base.I32_rotl(v464+v36+(v482^v472^v489)-int32(421815835), v390) + v489
			v510 = base.I32_rotl(v472+v183+(v482^v489^v500)+int32(530742520), v398) + v500
			v517 = base.I32_rotl(v482+v59+(v500^v489^v510)-int32(995338651), v408) + v510
			v518 = int32(-1)
			v525 = int32(6)
			v527 = base.I32_rotl(v37+v489+(v517|(v500^v518)^v510)-int32(198630844), v525) + v517
			v539 = int32(10)
			v541 = base.I32_rotl(v500+v99+(v527|(v510^v518)^v517)+int32(1126891415), v539) + v527
			v549 = int32(15)
			v551 = base.I32_rotl(v510+v185+(v541|(v517^v518)^v527)-int32(1416354905), v549) + v541
			v559 = int32(21)
			v561 = base.I32_rotl(v517+v41+(v551|(v527^v518)^v541)-int32(57434055), v559) + v551
			v571 = base.I32_rotl(v36+v527+(v561|(v541^v518)^v551)+int32(1700485571), v525) + v561
			v585 = base.I32_rotl(v541+v57+(v571|(v551^v518)^v561)-int32(1894986606), v539) + v571
			v595 = base.I32_rotl(v551+v143+(v585|(v561^v518)^v571)-int32(1051523), v549) + v585
			v605 = base.I32_rotl(v561+v40+(v595|(v571^v518)^v585)-int32(2054922799), v559) + v595
			v615 = base.I32_rotl(v35+v571+(v605|(v585^v518)^v595)+int32(1873313359), v525) + v605
			v629 = base.I32_rotl(v585+v183+(v615|(v595^v518)^v605)-int32(30611744), v539) + v615
			v639 = base.I32_rotl(v595+v101+(v629|(v605^v518)^v615)-int32(1560198380), v549) + v629
			v649 = base.I32_rotl(v605+v39+(v639|(v615^v518)^v629)+int32(1309151649), v559) + v639
			v659 = base.I32_rotl(v34+v615+(v649|(v629^v518)^v639)-int32(145523070), v525) + v649
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v659 + v42
			v672 = base.I32_rotl(v629+v141+(v659|(v639^v518)^v649)-int32(1120210379), v539) + v659
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v45 + v672
			v685 = base.I32_rotl(v639+v59+(v672|(v649^v518)^v659)+int32(718787259), v549) + v672
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v46 + v685
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v685 + v44 + base.I32_rotl(v649+v38+(v685|(v659^v518)^v672)-int32(343485551), v559)
			v702 = int32(0)
		}
	}
	return v702
}
func F_wc_PBKDF2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v11 int32
	_ = v11
	v11 = F_wc_PBKDF2_ex(m, l0, l1, l2, l3, l4, l5, l6, l7, int32(0), int32(-2))
	return v11
}
func F_wc_PeekErrorNodeLineData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	v6 = int32(0)
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(8953159)
	goto L3
L2:
	;
	goto L3
L3:
	;
	if l3 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	goto L6
L5:
	;
	goto L6
L6:
	;
	v19 = F___pthread_mutex_lock(m, int32(18998096))
	mBase = m.M
	if v19 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v20 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v20 = int32(-106)
	goto L10
L9:
	;
	v20 = int32(0)
	goto L10
L10:
	;
	goto L7
L11:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4)))
	if v24 == int32(0) {
		v49 = v24
		v53 = v6
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v255 = int32(106)
	goto L13
L13:
	;
	return v255
L14:
	;
	if v49 != 0 {
		goto L21
	} else {
		goto L22
	}
L15:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998088, 0, 4)))
	if v24 == v29 {
		v49 = v24
		v53 = v6
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v33 = v24
	v37 = v6
	goto L17
L17:
	;
	v42 = v37 + int32(1)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if v43 == int32(0) {
		v49 = v43
		v53 = v42
		goto L14
	} else {
		goto L19
	}
L18:
	;
	v49 = v43
	v53 = v42
	goto L14
L19:
	;
	if v43 != v29 {
		v33 = v43
		v37 = v42
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v58 = v53
	goto L23
L22:
	;
	v58 = int32(0)
	goto L23
L23:
	;
	if l4 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v251 = F___pthread_mutex_unlock(m, int32(18998096))
	mBase = m.M
	goto L97
L25:
	;
	v64 = v24
	goto L28
L26:
	;
	goto L27
L27:
	;
	if v58 != 0 {
		goto L77
	} else {
		goto L78
	}
L28:
	;
	if v58 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v73 = v58
	v74 = v64
	goto L33
L31:
	;
	v90 = v64
	goto L32
L32:
	;
	v97 = int32(0)
	if v90 == v97 {
		v240 = v97
		goto L24
	} else {
		goto L39
	}
L33:
	;
	if v74 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v90 = v84
	goto L32
L35:
	;
	v240 = int32(0)
	goto L24
L36:
	;
	goto L37
L37:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v86 = v73 - int32(1)
	if v86 != 0 {
		v73 = v86
		v74 = v84
		goto L33
	} else {
		goto L38
	}
L38:
	;
	goto L34
L39:
	;
	if l0 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v90 + int32(92)
	goto L42
L41:
	;
	goto L42
L42:
	;
	if l1 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v103
	goto L45
L44:
	;
	goto L45
L45:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 172, 4)))
	switch v105 + int32(192) {
	case 0, 19:
		v240 = v97
		goto L24
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto L46
	default:
		goto L47
	}
L46:
	;
	v111 = v105 >> (uint(int32(31)) % 32)
	v113 = v105 ^ v111 - v111
	v114 = m.T0[l4].(func(*base.Module, int32) int32)(m, v113)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	if v105 == int32(-106) {
		v240 = v97
		goto L24
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	return int32(0)
L50:
	;
	if v114 == int32(0) {
		v240 = v113
		goto L24
	} else {
		goto L51
	}
L51:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4)))
	if v58 <= int32(0) {
		v146 = v121
		goto L52
	} else {
		goto L53
	}
L52:
	;
	if v146 == int32(0) {
		v64 = v121
		goto L28
	} else {
		goto L59
	}
L53:
	;
	if v121 == int32(0) {
		v146 = v121
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v126 = v53
	v129 = v121
	goto L55
L55:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	if v134 == int32(0) {
		v146 = v134
		goto L52
	} else {
		goto L57
	}
L56:
	;
	v146 = v134
	goto L52
L57:
	;
	v137 = int32(1)
	if base.Ui32(v137) < base.Ui32(v126) {
		v126 = v126 - v137
		v129 = v134
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 4)))
	if v154 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4))) = v153
	goto L62
L61:
	;
	goto L62
L62:
	;
	if v153 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4))) = v156
	goto L65
L64:
	;
	goto L65
L65:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4)))
	if v146 == v159 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4))) = v162
	goto L68
L67:
	;
	goto L68
L68:
	;
	if v121 == v146 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4))) = v166
	goto L71
L70:
	;
	goto L71
L71:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998088, 0, 4)))
	if v146 == v169 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998088, 0, 4))) = v172
	goto L74
L73:
	;
	goto L74
L74:
	;
	F_wolfSSL_Free(m, v146)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L49
	} else {
		goto L75
	}
L75:
	;
	v176 = int32(18998080)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998080, 0, 4)))
	v179 = v177 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998080, 0, 4))) = v179
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4)))
	if v179 != 0 {
		v64 = v182
		goto L28
	} else {
		goto L76
	}
L76:
	;
	v183 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998092, 0, 4))) = v183
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4))) = v183
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998088, 0, 4))) = v183
	v64 = v183
	goto L28
L77:
	;
	v198 = v24
	v202 = v58
	goto L80
L78:
	;
	v214 = v24
	goto L79
L79:
	;
	v221 = int32(0)
	if v214 == v221 {
		v240 = v221
		goto L24
	} else {
		goto L86
	}
L80:
	;
	if v198 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v214 = v208
	goto L79
L82:
	;
	v240 = int32(0)
	goto L24
L83:
	;
	goto L84
L84:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4)))
	v210 = v202 - int32(1)
	if v210 != 0 {
		v198 = v208
		v202 = v210
		goto L80
	} else {
		goto L85
	}
L85:
	;
	goto L81
L86:
	;
	if l0 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v214 + int32(92)
	goto L89
L88:
	;
	goto L89
L89:
	;
	if l1 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v227
	goto L92
L91:
	;
	goto L92
L92:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 172, 4)))
	switch v229 + int32(192) {
	case 0, 19:
		v240 = v221
		goto L24
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto L93
	default:
		goto L94
	}
L93:
	;
	v235 = v229 >> (uint(int32(31)) % 32)
	v240 = v229 ^ v235 - v235
	goto L24
L94:
	;
	if v229 == int32(-106) {
		v240 = v221
		goto L24
	} else {
		goto L95
	}
L95:
	;
	goto L93
L96:
	;
	v255 = v240
	goto L13
L97:
	;
	goto L99
L99:
	;
	goto L96
}
func F_wc_PemToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = F_PemToDer(m, l0, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		if l2 != int32(1) {
		} else {
			if v13 != 0 {
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v22 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v22
				if v21 == v22 {
				} else {
					v27 = v11 + int32(12)
					v30 = int32(0)
					v33 = m.G0
					v35 = v33 - int32(288)
					m.G0 = v35
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 31, 1))) = uint8(v30)
					v39 = int32(-173)
					if v21 == v30 {
						v146 = v39
					} else {
						if v27 == int32(0) {
							v146 = v39
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = v44
							v47 = v35 + int32(32)
							v48 = int32(0)
							base.MemoryFill(m, v47, v48, int32(252))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 160, 4))) = int32(3)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 132, 4))) = int32(2)
							v55 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 1))) = uint8(v55)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 4))) = v35 + int32(31)
							v67 = F_GetASN_Items(m, int32(15940496), v47, int32(9), v55, v21, v35+int32(24), v20)
							mBase = m.M
							v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 31, 1))))
							if base.Ui32(v55) < base.Ui32(v70) {
								v73 = int32(-140)
							} else {
								v73 = v48
							}
							if v67 != 0 {
								v74 = v67
							} else {
								v74 = v73
							}
							if v74 != 0 {
								v146 = v74
							} else {
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 136, 4)))
								if v67 != 0 {
									v77 = int32(9)
								} else {
									v77 = v76
								}
								if v77 <= int32(2058777634) {
									switch v77 - int32(2025223203) {
									case 0:
										v91 = int32(-140)
										v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 197, 1))))
										if v92 == int32(0) {
											v146 = v91
										} else {
											v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 169, 1))))
											if v95 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 4))) = v77
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v140 - v21
												v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
												v146 = v143
											} else {
												v146 = v91
											}
										}
									case 1, 2, 3, 4:
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 4))) = v77
										v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v140 - v21
										v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
										v146 = v143
									case 5:
										v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 225, 1))))
										if v99 == int32(0) {
											v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 197, 1))))
											if v104 != 0 {
												v105 = int32(-140)
											} else {
												v105 = int32(0)
											}
											if v105 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 4))) = v77
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v140 - v21
												v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
												v146 = v143
											} else {
												v146 = v105
											}
										} else {
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 200, 4)))
											v109 = v21 + v108
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 208, 4)))
											v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 204, 4)))
											v120 = F_DecodeRsaPssParams(m, v109, v110+(v111-v109), v35+int32(20), v35+int32(16), v35+int32(12))
											mBase = m.M
											if v120 != 0 {
												v146 = int32(-140)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 4))) = v77
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v140 - v21
												v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
												v146 = v143
											}
										}
									default:
										if v77 != int32(826901527) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 4))) = v77
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v140 - v21
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
											v146 = v143
										} else {
											v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 197, 1))))
											if v125 != 0 {
												v126 = int32(-140)
											} else {
												v126 = int32(0)
											}
											if v126 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 4))) = v77
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v140 - v21
												v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
												v146 = v143
											} else {
												v146 = v126
											}
										}
									}
								} else {
									if v77 == int32(2058777635) {
										v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 197, 1))))
										v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 169, 1))))
										if v131|v132 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 4))) = v77
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v140 - v21
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
											v146 = v143
										} else {
											v146 = int32(-140)
										}
									} else {
										if v77 != int32(2140104148) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 4))) = v77
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v140 - v21
											v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
											v146 = v143
										} else {
											v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 197, 1))))
											v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 169, 1))))
											if v86|v87 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 4))) = v77
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v140 - v21
												v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 240, 4)))
												v146 = v143
											} else {
												v146 = int32(-140)
											}
										}
									}
								}
							}
						}
					}
					m.G0 = v35 + int32(288)
					if v146 < int32(0) {
					} else {
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
						if base.Ui32(v20) < base.Ui32(v152+v146) {
						} else {
							if v146 != 0 {
								base.MemoryCopy(m, v21, v152+v21, v146)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v146
						}
					}
				}
			}
		}
		m.G0 = v11 + int32(16)
		return v13
	}
}
func F_wc_Poly1305Final(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v83 int32
	_ = v83
	var v86 int64
	_ = v86
	var v87 int32
	_ = v87
	var v90 int64
	_ = v90
	var v91 int64
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v136 int64
	_ = v136
	var v138 int32
	_ = v138
	var v142 int64
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v153 int64
	_ = v153
	var v158 int32
	_ = v158
	var v162 int64
	_ = v162
	var v168 int32
	_ = v168
	var v172 int64
	_ = v172
	var v210 int64
	_ = v210
	var v211 int64
	_ = v211
	var v213 int64
	_ = v213
	var v215 int64
	_ = v215
	var v220 int64
	_ = v220
	var v225 int64
	_ = v225
	var v230 int64
	_ = v230
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v270 int32
	_ = v270
	var v271 int64
	_ = v271
	var v272 int64
	_ = v272
	var v273 int32
	_ = v273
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
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v347 int32
	_ = v347
	var v353 int64
	_ = v353
	var v357 int32
	_ = v357
	var v365 int64
	_ = v365
	var v367 int64
	_ = v367
	var v385, v385__h uint64
	_, _ = v385, v385__h
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	v13, v13__h = 0x0, 0x0
	v19 = int32(-173)
	if l0 == int32(0) {
		v393 = v19
	} else {
		if l1 == int32(0) {
			v393 = v19
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
			if v24 != 0 {
				v26 = l0 + int32(60)
				v28 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v24)), 0, 1))) = uint8(v28)
				if base.Ui32(int32(15)) < base.Ui32(v24+v28) {
				} else {
					v35 = int32(15) - v24
					if v35 == int32(0) {
					} else {
						base.MemoryFill(m, l0+v24+int32(61), int32(0), v35)
					}
				}
				v44 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v44)
				v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
				if v73 != 0 {
					v74 = int32(0)
				} else {
					v74 = int32(16777216)
				}
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v76 = int32(5)
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v82 = base.I64_extend_i32_u(v79 * v76)
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v86 = base.I64_extend_i32_u(v83 * v76)
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v90 = base.I64_extend_i32_u(v87 * v76)
				v91 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v98 = base.I64_extend_i32_u(v83)
				v99 = base.I64_extend_i32_u(v79)
				v100 = base.I64_extend_i32_u(v75)
				v102 = v26
				v103 = int32(16)
				v110 = v96
				v114 = v92
				v115 = v93
				v116 = v94
				v117 = v95
				for {
					v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(3))), 0, 4)))
					v133 = int32(67108863)
					v136 = base.I64_extend_i32_u(int32(base.Ui32(v130)>>(uint(int32(2))%32))&v133 + v117)
					v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
					v142 = base.I64_extend_i32_u(v138&v133 + v110)
					v145 = int32(6)
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v145)), 0, 4)))
					v153 = base.I64_extend_i32_u(int32(base.Ui32(v147)>>(uint(int32(4))%32))&v133 + v116)
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(9))), 0, 4)))
					v162 = base.I64_extend_i32_u(int32(base.Ui32(v158)>>(uint(v145)%32)) + v115)
					v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(12))), 0, 4)))
					v172 = base.I64_extend_i32_u(v114 + v74 + int32(base.Ui32(v168)>>(uint(int32(8))%32)))
					v210 = v136*v90 + v142*v91 + v153*v86 + v162*v82 + v172*base.I64_extend_i32_u(v75*v76)
					v211 = int64(26)
					v213 = int64(4294967295)
					v215 = v136*v91 + v142*v100 + v153*v90 + v162*v86 + v172*v82 + int64(base.Ui64(v210)>>(uint(v211)%64))&v213
					v220 = v136*v100 + v142*v99 + v153*v91 + v162*v90 + v172*v86 + int64(base.Ui64(v215)>>(uint(v211)%64))&v213
					v225 = v136*v99 + v142*v98 + v153*v100 + v162*v91 + v172*v90 + int64(base.Ui64(v220)>>(uint(v211)%64))&v213
					v230 = v136*v98 + v142*base.I64_extend_i32_u(v87) + v153*v99 + v162*v100 + v172*v91 + int64(base.Ui64(v225)>>(uint(v211)%64))&v213
					v239 = base.I32_wrap_i64(int64(base.Ui64(v230)>>(uint(v211)%64)))*int32(5) + base.I32_wrap_i64(v210)&v133
					v245 = int32(base.Ui32(v239)>>(uint(int32(26))%32)) + base.I32_wrap_i64(v215)&v133
					v248 = base.I32_wrap_i64(v220) & v133
					v251 = base.I32_wrap_i64(v225) & v133
					v254 = base.I32_wrap_i64(v230) & v133
					v256 = v239 & v133
					v257 = int32(16)
					v260 = v103 - v257
					if base.Ui32(int32(15)) < base.Ui32(v260) {
						v102 = v102 + v257
						v103 = v260
						v110 = v256
						v114 = v254
						v115 = v251
						v116 = v248
						v117 = v245
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v254
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v251
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v248
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v245
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v256
			} else {
			}
			v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			v271 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))))
			v272 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))))
			v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v278 = int32(26)
			v280 = v276 + int32(base.Ui32(v277)>>(uint(v278)%32))
			v283 = v275 + int32(base.Ui32(v280)>>(uint(v278)%32))
			v286 = v274 + int32(base.Ui32(v283)>>(uint(v278)%32))
			v289 = int32(5)
			v291 = v273 + int32(base.Ui32(v286)>>(uint(v278)%32))*v289
			v292 = int32(67108863)
			v293 = v291 & v292
			v295 = v293 + v289
			v302 = v277&v292 + int32(base.Ui32(v291)>>(uint(v278)%32))
			v303 = int32(base.Ui32(v295)>>(uint(v278)%32)) + v302
			v307 = v280 & v292
			v308 = int32(base.Ui32(v303)>>(uint(v278)%32)) + v307
			v312 = v283 & v292
			v313 = int32(base.Ui32(v308)>>(uint(v278)%32)) + v312
			v318 = int32(base.Ui32(v313)>>(uint(v278)%32)) + v286&v292
			v320 = v318 - int32(67108864)
			v321 = int32(31)
			v322 = v320 >> (uint(v321) % 32)
			v327 = int32(base.Ui32(v320)>>(uint(v321)%32)) - int32(1)
			v329 = v327 & v292
			v331 = v322&v302 | v329&v303
			v337 = v331<<(uint(v278)%32) | (v329&v295 | v322&v293)
			v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v339 = v337 + v338
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v339
			v347 = v322&v307 | v329&v308
			v353 = base.I64_extend_i32_u(base.B2i32(base.Ui32(v339) < base.Ui32(v337))) + (v272 + base.I64_extend_i32_u(int32(base.Ui32(v331)>>(uint(int32(6))%32))|v347<<(uint(int32(20))%32)))
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = uint32(v353)
			v357 = v322&v312 | v329&v313
			v365 = int64(32)
			v367 = v271 + base.I64_extend_i32_u(v357<<(uint(int32(14))%32)|int32(base.Ui32(v347)>>(uint(int32(12))%32))) + int64(base.Ui64(v353)>>(uint(v365)%64))
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = uint32(v367)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = base.I32_wrap_i64(int64(base.Ui64(v367)>>(uint(v365)%64))) + (v270 + int32(base.Ui32(v357)>>(uint(int32(18))%32)) + (v327&v318|v322&v286)<<(uint(int32(8))%32))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
			v385, v385__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, int32(32), v385, v385__h)
			base.Simd_p_v128_store(m, l0, int32(16), v13, v13__h)
			v390 = int32(0)
			base.Simd_p_v128_store(m, l0, v390, v13, v13__h)
			v393 = v390
		}
	}
	return v393
}
func F_wc_RsaPrivateDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	if l4 == int32(0) {
		return int32(-173)
	} else {
		v10 = int32(0)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16500, 4)))
		v20 = F_RsaPrivateDecryptEx(m, l0, l1, l2, l3, v10, l4, int32(3), int32(2), v10, v10, v10, v10, v10, v10, v19)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			return v20
		}
	}
}
func F_wc_RsaPrivateDecrypt_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	if l4 == int32(0) {
		return int32(-173)
	} else {
		v15 = int32(0)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16500, 4)))
		v20 = F_RsaPrivateDecryptEx(m, l0, l1, l2, l3, v15, l4, int32(3), int32(2), l5, l6, l7, l8, l9, v15, v19)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			return v20
		}
	}
}
func F_wc_RsaPrivateKeyDecodeRaw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v173 int64
	_ = v173
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v206 int64
	_ = v206
	var v207 int64
	_ = v207
	var v209 int64
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int64
	_ = v216
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v373 int64
	_ = v373
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v406 int64
	_ = v406
	var v407 int64
	_ = v407
	var v409 int64
	_ = v409
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int64
	_ = v416
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v440 int32
	_ = v440
	var v447 int32
	_ = v447
	var v454 int32
	_ = v454
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v544 int32
	_ = v544
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v573 int64
	_ = v573
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v589 int32
	_ = v589
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v606 int64
	_ = v606
	var v607 int64
	_ = v607
	var v609 int64
	_ = v609
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int64
	_ = v616
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v640 int32
	_ = v640
	var v647 int32
	_ = v647
	var v654 int32
	_ = v654
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v689 int32
	_ = v689
	var v693 int32
	_ = v693
	var v698 int32
	_ = v698
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v723 int32
	_ = v723
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v744 int32
	_ = v744
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v773 int64
	_ = v773
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v789 int32
	_ = v789
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v806 int64
	_ = v806
	var v807 int64
	_ = v807
	var v809 int64
	_ = v809
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v816 int64
	_ = v816
	var v822 int32
	_ = v822
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v840 int32
	_ = v840
	var v847 int32
	_ = v847
	var v854 int32
	_ = v854
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v881 int32
	_ = v881
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v898 int32
	_ = v898
	var v904 int32
	_ = v904
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v923 int32
	_ = v923
	var v927 int32
	_ = v927
	var v931 int32
	_ = v931
	var v944 int32
	_ = v944
	var v949 int32
	_ = v949
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v965 int32
	_ = v965
	var v969 int32
	_ = v969
	var v973 int64
	_ = v973
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v989 int32
	_ = v989
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1006 int64
	_ = v1006
	var v1007 int64
	_ = v1007
	var v1009 int64
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1016 int64
	_ = v1016
	var v1022 int32
	_ = v1022
	var v1026 int32
	_ = v1026
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1040 int32
	_ = v1040
	var v1047 int32
	_ = v1047
	var v1054 int32
	_ = v1054
	var v1061 int32
	_ = v1061
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1068 int32
	_ = v1068
	var v1071 int32
	_ = v1071
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1081 int32
	_ = v1081
	var v1089 int32
	_ = v1089
	var v1093 int32
	_ = v1093
	var v1098 int32
	_ = v1098
	var v1104 int32
	_ = v1104
	var v1110 int32
	_ = v1110
	var v1113 int32
	_ = v1113
	var v1123 int32
	_ = v1123
	var v1127 int32
	_ = v1127
	var v1131 int32
	_ = v1131
	var v1144 int32
	_ = v1144
	var v1149 int32
	_ = v1149
	var v1152 int32
	_ = v1152
	var v1154 int32
	_ = v1154
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1160 int32
	_ = v1160
	var v1165 int32
	_ = v1165
	var v1169 int32
	_ = v1169
	var v1173 int64
	_ = v1173
	var v1179 int32
	_ = v1179
	var v1181 int32
	_ = v1181
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1189 int32
	_ = v1189
	var v1197 int32
	_ = v1197
	var v1199 int32
	_ = v1199
	var v1201 int32
	_ = v1201
	var v1203 int32
	_ = v1203
	var v1206 int64
	_ = v1206
	var v1207 int64
	_ = v1207
	var v1209 int64
	_ = v1209
	var v1212 int32
	_ = v1212
	var v1214 int32
	_ = v1214
	var v1215 int32
	_ = v1215
	var v1216 int64
	_ = v1216
	var v1222 int32
	_ = v1222
	var v1226 int32
	_ = v1226
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1240 int32
	_ = v1240
	var v1247 int32
	_ = v1247
	var v1254 int32
	_ = v1254
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1268 int32
	_ = v1268
	var v1271 int32
	_ = v1271
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1281 int32
	_ = v1281
	var v1289 int32
	_ = v1289
	var v1293 int32
	_ = v1293
	var v1298 int32
	_ = v1298
	var v1304 int32
	_ = v1304
	var v1310 int32
	_ = v1310
	var v1313 int32
	_ = v1313
	var v1323 int32
	_ = v1323
	var v1327 int32
	_ = v1327
	var v1331 int32
	_ = v1331
	var v1344 int32
	_ = v1344
	var v1349 int32
	_ = v1349
	var v1352 int32
	_ = v1352
	var v1354 int32
	_ = v1354
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1360 int32
	_ = v1360
	var v1365 int32
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1373 int64
	_ = v1373
	var v1379 int32
	_ = v1379
	var v1381 int32
	_ = v1381
	var v1383 int32
	_ = v1383
	var v1384 int32
	_ = v1384
	var v1389 int32
	_ = v1389
	var v1397 int32
	_ = v1397
	var v1399 int32
	_ = v1399
	var v1401 int32
	_ = v1401
	var v1403 int32
	_ = v1403
	var v1406 int64
	_ = v1406
	var v1407 int64
	_ = v1407
	var v1409 int64
	_ = v1409
	var v1412 int32
	_ = v1412
	var v1414 int32
	_ = v1414
	var v1415 int32
	_ = v1415
	var v1416 int64
	_ = v1416
	var v1422 int32
	_ = v1422
	var v1426 int32
	_ = v1426
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1440 int32
	_ = v1440
	var v1447 int32
	_ = v1447
	var v1456 int32
	_ = v1456
	var v1462 int32
	_ = v1462
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1472 int32
	_ = v1472
	var v1477 int32
	_ = v1477
	var v1478 int32
	_ = v1478
	var v1479 int32
	_ = v1479
	var v1483 int32
	_ = v1483
	var v1485 int32
	_ = v1485
	var v1493 int32
	_ = v1493
	var v1495 int32
	_ = v1495
	var v1499 int32
	_ = v1499
	var v1500 int32
	_ = v1500
	var v1505 int32
	_ = v1505
	var v1507 int32
	_ = v1507
	var v1514 int32
	_ = v1514
	var v1516 int32
	_ = v1516
	var v1518 int32
	_ = v1518
	var v1522 int32
	_ = v1522
	var v1527 int32
	_ = v1527
	var v1529 int32
	_ = v1529
	var v1533 int32
	_ = v1533
	var v1535 int32
	_ = v1535
	var v1536 int32
	_ = v1536
	var v1548 int32
	_ = v1548
	var v1555 int32
	_ = v1555
	var v1556 int32
	_ = v1556
	var v1563 int32
	_ = v1563
	var v1566 int32
	_ = v1566
	var v1572 int32
	_ = v1572
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1588 int32
	_ = v1588
	var v1590 int32
	_ = v1590
	var v1592 int32
	_ = v1592
	var v1596 int32
	_ = v1596
	var v1599 int32
	_ = v1599
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1611 int32
	_ = v1611
	var v1613 int32
	_ = v1613
	var v1620 int32
	_ = v1620
	var v1627 int32
	_ = v1627
	var v1628 int32
	_ = v1628
	var v1631 int32
	_ = v1631
	var v1642 int32
	_ = v1642
	var v1644 int32
	_ = v1644
	var v1651 int32
	_ = v1651
	var v1653 int32
	_ = v1653
	var v1660 int32
	_ = v1660
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1681 int32
	_ = v1681
	var v1685 int32
	_ = v1685
	var v1689 int32
	_ = v1689
	var v1701 int32
	_ = v1701
	var v1703 int32
	_ = v1703
	var v1705 int32
	_ = v1705
	var v1723 int32
	_ = v1723
	var v1735 int32
	_ = v1735
	var v1740 int32
	_ = v1740
	var v1747 int32
	_ = v1747
	var v1752 int32
	_ = v1752
	var v1753 int32
	_ = v1753
	var v1758 int32
	_ = v1758
	var v1759 int32
	_ = v1759
	var v1761 int32
	_ = v1761
	var v1764 int32
	_ = v1764
	var v1765 int32
	_ = v1765
	var v1769 int32
	_ = v1769
	var v1770 int32
	_ = v1770
	var v1774 int32
	_ = v1774
	var v1776 int32
	_ = v1776
	var v1777 int32
	_ = v1777
	var v1779 int32
	_ = v1779
	var v1786 int32
	_ = v1786
	var v1789 int32
	_ = v1789
	var v1796 int32
	_ = v1796
	var v1799 int32
	_ = v1799
	var v1806 int32
	_ = v1806
	var v1809 int32
	_ = v1809
	var v1816 int32
	_ = v1816
	var v1822 int32
	_ = v1822
	var v1823 int32
	_ = v1823
	var v1827 int32
	_ = v1827
	var v1833 int32
	_ = v1833
	var v1834 int32
	_ = v1834
	var v1842 int32
	_ = v1842
	var v1846 int32
	_ = v1846
	var v1855 int32
	_ = v1855
	var v1857 int32
	_ = v1857
	var v1864 int32
	_ = v1864
	var v1866 int32
	_ = v1866
	var v1867 int32
	_ = v1867
	var v1871 int32
	_ = v1871
	var v1874 int32
	_ = v1874
	var v1879 int32
	_ = v1879
	var v1881 int32
	_ = v1881
	var v1884 int32
	_ = v1884
	var v1892 int32
	_ = v1892
	var v1896 int32
	_ = v1896
	var v1901 int32
	_ = v1901
	var v1907 int32
	_ = v1907
	var v1913 int32
	_ = v1913
	var v1916 int32
	_ = v1916
	var v1926 int32
	_ = v1926
	var v1930 int32
	_ = v1930
	var v1934 int32
	_ = v1934
	var v1947 int32
	_ = v1947
	var v1952 int32
	_ = v1952
	var v1955 int32
	_ = v1955
	var v1957 int32
	_ = v1957
	var v1959 int32
	_ = v1959
	var v1960 int32
	_ = v1960
	var v1963 int32
	_ = v1963
	var v1968 int32
	_ = v1968
	var v1972 int32
	_ = v1972
	var v1976 int64
	_ = v1976
	var v1982 int32
	_ = v1982
	var v1984 int32
	_ = v1984
	var v1986 int32
	_ = v1986
	var v1987 int32
	_ = v1987
	var v1992 int32
	_ = v1992
	var v2000 int32
	_ = v2000
	var v2002 int32
	_ = v2002
	var v2004 int32
	_ = v2004
	var v2006 int32
	_ = v2006
	var v2009 int64
	_ = v2009
	var v2010 int64
	_ = v2010
	var v2012 int64
	_ = v2012
	var v2015 int32
	_ = v2015
	var v2017 int32
	_ = v2017
	var v2018 int32
	_ = v2018
	var v2019 int64
	_ = v2019
	var v2025 int32
	_ = v2025
	var v2029 int32
	_ = v2029
	var v2031 int32
	_ = v2031
	var v2032 int32
	_ = v2032
	var v2033 int32
	_ = v2033
	var v2043 int32
	_ = v2043
	var v2050 int32
	_ = v2050
	var v2059 int32
	_ = v2059
	var v2065 int32
	_ = v2065
	var v2068 int32
	_ = v2068
	var v2069 int32
	_ = v2069
	var v2075 int32
	_ = v2075
	var v2080 int32
	_ = v2080
	var v2081 int32
	_ = v2081
	var v2082 int32
	_ = v2082
	var v2086 int32
	_ = v2086
	var v2088 int32
	_ = v2088
	var v2096 int32
	_ = v2096
	var v2098 int32
	_ = v2098
	var v2102 int32
	_ = v2102
	var v2103 int32
	_ = v2103
	var v2108 int32
	_ = v2108
	var v2110 int32
	_ = v2110
	var v2117 int32
	_ = v2117
	var v2119 int32
	_ = v2119
	var v2121 int32
	_ = v2121
	var v2125 int32
	_ = v2125
	var v2130 int32
	_ = v2130
	var v2132 int32
	_ = v2132
	var v2136 int32
	_ = v2136
	var v2138 int32
	_ = v2138
	var v2139 int32
	_ = v2139
	var v2151 int32
	_ = v2151
	var v2158 int32
	_ = v2158
	var v2159 int32
	_ = v2159
	var v2166 int32
	_ = v2166
	var v2169 int32
	_ = v2169
	var v2175 int32
	_ = v2175
	var v2180 int32
	_ = v2180
	var v2181 int32
	_ = v2181
	var v2183 int32
	_ = v2183
	var v2191 int32
	_ = v2191
	var v2193 int32
	_ = v2193
	var v2195 int32
	_ = v2195
	var v2199 int32
	_ = v2199
	var v2202 int32
	_ = v2202
	var v2207 int32
	_ = v2207
	var v2208 int32
	_ = v2208
	var v2214 int32
	_ = v2214
	var v2216 int32
	_ = v2216
	var v2223 int32
	_ = v2223
	var v2230 int32
	_ = v2230
	var v2231 int32
	_ = v2231
	var v2234 int32
	_ = v2234
	var v2245 int32
	_ = v2245
	var v2247 int32
	_ = v2247
	var v2254 int32
	_ = v2254
	var v2256 int32
	_ = v2256
	var v2263 int32
	_ = v2263
	var v2268 int32
	_ = v2268
	var v2269 int32
	_ = v2269
	var v2284 int32
	_ = v2284
	var v2288 int32
	_ = v2288
	var v2292 int32
	_ = v2292
	var v2304 int32
	_ = v2304
	var v2306 int32
	_ = v2306
	var v2308 int32
	_ = v2308
	var v2326 int32
	_ = v2326
	var v2338 int32
	_ = v2338
	var v2343 int32
	_ = v2343
	var v2350 int32
	_ = v2350
	var v2355 int32
	_ = v2355
	var v2356 int32
	_ = v2356
	var v2361 int32
	_ = v2361
	var v2362 int32
	_ = v2362
	var v2364 int32
	_ = v2364
	var v2367 int32
	_ = v2367
	var v2368 int32
	_ = v2368
	var v2372 int32
	_ = v2372
	var v2373 int32
	_ = v2373
	var v2377 int32
	_ = v2377
	var v2379 int32
	_ = v2379
	var v2380 int32
	_ = v2380
	var v2382 int32
	_ = v2382
	var v2389 int32
	_ = v2389
	var v2392 int32
	_ = v2392
	var v2399 int32
	_ = v2399
	var v2402 int32
	_ = v2402
	var v2409 int32
	_ = v2409
	var v2412 int32
	_ = v2412
	var v2419 int32
	_ = v2419
	var v2425 int32
	_ = v2425
	var v2426 int32
	_ = v2426
	var v2430 int32
	_ = v2430
	var v2436 int32
	_ = v2436
	var v2437 int32
	_ = v2437
	var v2445 int32
	_ = v2445
	var v2449 int32
	_ = v2449
	var v2458 int32
	_ = v2458
	var v2462 int32
	_ = v2462
	var v2469 int32
	_ = v2469
	var v2471 int32
	_ = v2471
	var v2475 int32
	_ = v2475
	var v2483 int32
	_ = v2483
	var v2491 int32
	_ = v2491
	var v2493 int32
	_ = v2493
	var v2497 int32
	_ = v2497
	var v2505 int32
	_ = v2505
	var v2513 int32
	_ = v2513
	var v2517 int32
	_ = v2517
	var v2519 int32
	_ = v2519
	var v2520 int32
	_ = v2520
	var v2522 int32
	_ = v2522
	var v2529 int32
	_ = v2529
	var v2532 int32
	_ = v2532
	var v2539 int32
	_ = v2539
	var v2542 int32
	_ = v2542
	var v2549 int32
	_ = v2549
	var v2552 int32
	_ = v2552
	var v2559 int32
	_ = v2559
	var v2565 int32
	_ = v2565
	var v2566 int32
	_ = v2566
	var v2570 int32
	_ = v2570
	var v2576 int32
	_ = v2576
	var v2577 int32
	_ = v2577
	var v2585 int32
	_ = v2585
	var v2589 int32
	_ = v2589
	var v2599 int32
	_ = v2599
	var v2603 int32
	_ = v2603
	var v2605 int32
	_ = v2605
	var v2606 int32
	_ = v2606
	var v2608 int32
	_ = v2608
	var v2615 int32
	_ = v2615
	var v2618 int32
	_ = v2618
	var v2625 int32
	_ = v2625
	var v2628 int32
	_ = v2628
	var v2635 int32
	_ = v2635
	var v2638 int32
	_ = v2638
	var v2645 int32
	_ = v2645
	var v2651 int32
	_ = v2651
	var v2652 int32
	_ = v2652
	var v2656 int32
	_ = v2656
	var v2662 int32
	_ = v2662
	var v2663 int32
	_ = v2663
	var v2671 int32
	_ = v2671
	var v2675 int32
	_ = v2675
	var v2685 int32
	_ = v2685
	var v2689 int32
	_ = v2689
	var v2691 int32
	_ = v2691
	var v2692 int32
	_ = v2692
	var v2694 int32
	_ = v2694
	var v2701 int32
	_ = v2701
	var v2704 int32
	_ = v2704
	var v2711 int32
	_ = v2711
	var v2714 int32
	_ = v2714
	var v2721 int32
	_ = v2721
	var v2724 int32
	_ = v2724
	var v2731 int32
	_ = v2731
	var v2737 int32
	_ = v2737
	var v2738 int32
	_ = v2738
	var v2742 int32
	_ = v2742
	var v2748 int32
	_ = v2748
	var v2749 int32
	_ = v2749
	var v2757 int32
	_ = v2757
	var v2761 int32
	_ = v2761
	var v2771 int32
	_ = v2771
	var v2775 int32
	_ = v2775
	var v2777 int32
	_ = v2777
	var v2778 int32
	_ = v2778
	var v2780 int32
	_ = v2780
	var v2787 int32
	_ = v2787
	var v2790 int32
	_ = v2790
	var v2797 int32
	_ = v2797
	var v2800 int32
	_ = v2800
	var v2807 int32
	_ = v2807
	var v2810 int32
	_ = v2810
	var v2817 int32
	_ = v2817
	var v2823 int32
	_ = v2823
	var v2824 int32
	_ = v2824
	var v2828 int32
	_ = v2828
	var v2834 int32
	_ = v2834
	var v2835 int32
	_ = v2835
	var v2843 int32
	_ = v2843
	var v2847 int32
	_ = v2847
	var v2857 int32
	_ = v2857
	var v2861 int32
	_ = v2861
	var v2863 int32
	_ = v2863
	var v2864 int32
	_ = v2864
	var v2866 int32
	_ = v2866
	var v2873 int32
	_ = v2873
	var v2876 int32
	_ = v2876
	var v2883 int32
	_ = v2883
	var v2886 int32
	_ = v2886
	var v2893 int32
	_ = v2893
	var v2896 int32
	_ = v2896
	var v2903 int32
	_ = v2903
	var v2909 int32
	_ = v2909
	var v2910 int32
	_ = v2910
	var v2914 int32
	_ = v2914
	var v2920 int32
	_ = v2920
	var v2921 int32
	_ = v2921
	var v2929 int32
	_ = v2929
	var v2933 int32
	_ = v2933
	var v2943 int32
	_ = v2943
	var v2947 int32
	_ = v2947
	var v2949 int32
	_ = v2949
	var v2950 int32
	_ = v2950
	var v2952 int32
	_ = v2952
	var v2959 int32
	_ = v2959
	var v2962 int32
	_ = v2962
	var v2969 int32
	_ = v2969
	var v2972 int32
	_ = v2972
	var v2979 int32
	_ = v2979
	var v2982 int32
	_ = v2982
	var v2989 int32
	_ = v2989
	var v2995 int32
	_ = v2995
	var v2996 int32
	_ = v2996
	var v3000 int32
	_ = v3000
	var v3006 int32
	_ = v3006
	var v3007 int32
	_ = v3007
	var v3015 int32
	_ = v3015
	var v3019 int32
	_ = v3019
	var v3032 int32
	_ = v3032
	v20 = m.G0
	v22 = v20 - int32(2064)
	m.G0 = v22
	if l0 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v22 + int32(2064)
	return v3032
L2:
	;
	if l16 != 0 {
		goto L481
	} else {
		goto L482
	}
L3:
	;
	v2462 = int32(-173)
	if l16 == int32(0) {
		v3032 = v2462
		goto L1
	} else {
		goto L479
	}
L4:
	;
	if l1 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	if l2 == int32(0) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if l3 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	if l4 == int32(0) {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	if l5 == int32(0) {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	if l8 == int32(0) {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	if l9 == int32(0) {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	if l10 == int32(0) {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	if l11 == int32(0) {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	if l16 == int32(0) {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v46 = int32(-173)
	if l6 == int32(0) {
		v2469 = v46
		goto L2
	} else {
		goto L15
	}
L15:
	;
	if l7 == int32(0) {
		v2469 = v46
		goto L2
	} else {
		goto L16
	}
L16:
	;
	if l13 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v52 = int32(0)
	goto L19
L18:
	;
	v52 = l12
	goto L19
L19:
	;
	if v52 != 0 {
		v2469 = v46
		goto L2
	} else {
		goto L20
	}
L20:
	;
	if l15 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v54 = int32(0)
	goto L23
L22:
	;
	v54 = l14
	goto L23
L23:
	;
	if v54 != 0 {
		v2469 = v46
		goto L2
	} else {
		goto L24
	}
L24:
	;
	v61 = m.G0
	v63 = v61 - int32(16)
	v64 = int32(-98)
	if l16 == int32(0) {
		v247 = v64
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v247 != 0 {
		v2469 = v247
		goto L2
	} else {
		goto L54
	}
L26:
	;
	goto L25
L27:
	;
	if l1 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v68 = l0
	goto L30
L29:
	;
	v68 = int32(1)
	goto L30
L30:
	;
	if v68 == int32(0) {
		v247 = v64
		goto L26
	} else {
		goto L31
	}
L31:
	;
	v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16)), 2, 2))))
	if base.Ui32(v71<<(uint(int32(2))%32)) < base.Ui32(l1) {
		v247 = v64
		goto L26
	} else {
		goto L32
	}
L32:
	;
	v76 = l1 + int32(3)
	v78 = int32(base.Ui32(v76) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16)), 0, 2))) = uint16(v78)
	v81 = l1 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l1) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v89 = v76
	v93 = l16 + int32(8)
	goto L36
L34:
	;
	v123 = v81
	goto L35
L35:
	;
	v127 = int32(0)
	if v127 <= v123 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v89-int32(7))), 0, 4)))
	v104 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4))) = int32(base.Ui32((v98^base.I32_rotr(v98, int32(16)))&int32(-16711936))>>(uint(v104)%32)) ^ base.I32_rotr(v98, v104)
	v110 = int32(4)
	v113 = v89 - v110
	if base.Ui32(int32(6)) < base.Ui32(v113) {
		v89 = v113
		v93 = v93 + v110
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v123 = v113 - int32(4)
	goto L35
L38:
	;
	goto L37
L39:
	;
	v131 = l16 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v78<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v123 - int32(1) {
	case 0:
		goto L43
	case 1:
		goto L44
	default:
		goto L42
	}
L40:
	;
	v156 = v78
	goto L41
L41:
	;
	v157 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 14, 2))) = uint16(v157)
	v160 = v156 & v157
	if v160 == int32(0) {
		v240 = v127
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v81)), 0, 1))) = uint8(v152)
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16)), 0, 2))))
	v156 = v154
	goto L41
L43:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v131-int32(2))), 0, 1))) = uint8(v149)
	goto L42
L44:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v131-int32(3))), 0, 1))) = uint8(v144)
	goto L43
L45:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16)), 0, 2))) = uint16(v240)
	v247 = int32(0)
	goto L26
L46:
	;
	if v156&int32(1) != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 14, 2))))
	v169 = v160 - int32(1)
	v173 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16+int32(8)+v169<<(uint(int32(2))%32))), 0, 4))))
	v179 = v165 & base.I32_wrap_i64(int64(base.Ui64(v173-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 14, 2))) = uint16(v179)
	v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 14, 2))))
	v183 = v169
	v184 = v181 + v156
	goto L49
L48:
	;
	v183 = v160
	v184 = v156
	goto L49
L49:
	;
	if v156&int32(65535) == int32(1) {
		v240 = v184
		goto L45
	} else {
		goto L50
	}
L50:
	;
	v189 = int32(2)
	v197 = l16 + v183<<(uint(v189)%32)
	v199 = v183 + v189
	v201 = v184
	goto L51
L51:
	;
	v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 14, 2))))
	v206 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+int32(4))), 0, 4))))
	v207 = int64(1)
	v209 = int64(32)
	v212 = v203 & base.I32_wrap_i64(int64(base.Ui64(v206-v207)>>(uint(v209)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 14, 2))) = uint16(v212)
	v214 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 14, 2))))
	v215 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 14, 2))))
	v216 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))))
	v222 = v215 & base.I32_wrap_i64(int64(base.Ui64(v216-v207)>>(uint(v209)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 14, 2))) = uint16(v222)
	v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 14, 2))))
	v228 = v226 + (v214 + v201)
	v229 = int32(2)
	v230 = v199 - v229
	if v229 < v230 {
		v197 = v197 - int32(8)
		v199 = v230
		v201 = v228
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v240 = v228
	goto L45
L53:
	;
	goto L52
L54:
	;
	v254 = l16 + int32(2060)
	v261 = m.G0
	v263 = v261 - int32(16)
	v264 = int32(-98)
	if v254 == int32(0) {
		v447 = v264
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v447 != 0 {
		v2469 = v447
		goto L2
	} else {
		goto L84
	}
L56:
	;
	goto L55
L57:
	;
	if l3 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v268 = l2
	goto L60
L59:
	;
	v268 = int32(1)
	goto L60
L60:
	;
	if v268 == int32(0) {
		v447 = v264
		goto L56
	} else {
		goto L61
	}
L61:
	;
	v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 2, 2))))
	if base.Ui32(v271<<(uint(int32(2))%32)) < base.Ui32(l3) {
		v447 = v264
		goto L56
	} else {
		goto L62
	}
L62:
	;
	v276 = l3 + int32(3)
	v278 = int32(base.Ui32(v276) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 2))) = uint16(v278)
	v281 = l3 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l3) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v289 = v276
	v293 = l16 + int32(2068)
	goto L66
L64:
	;
	v323 = v281
	goto L65
L65:
	;
	v327 = int32(0)
	if v327 <= v323 {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v289-int32(7))), 0, 4)))
	v304 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = int32(base.Ui32((v298^base.I32_rotr(v298, int32(16)))&int32(-16711936))>>(uint(v304)%32)) ^ base.I32_rotr(v298, v304)
	v310 = int32(4)
	v313 = v289 - v310
	if base.Ui32(int32(6)) < base.Ui32(v313) {
		v289 = v313
		v293 = v293 + v310
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v323 = v313 - int32(4)
	goto L65
L68:
	;
	goto L67
L69:
	;
	v331 = l16 + int32(2068)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331+v278<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v323 - int32(1) {
	case 0:
		goto L73
	case 1:
		goto L74
	default:
		goto L72
	}
L70:
	;
	v356 = v278
	goto L71
L71:
	;
	v357 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 14, 2))) = uint16(v357)
	v360 = v356 & v357
	if v360 == int32(0) {
		v440 = v327
		goto L75
	} else {
		goto L76
	}
L72:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331+v281)), 0, 1))) = uint8(v352)
	v354 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 2))))
	v356 = v354
	goto L71
L73:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v331-int32(2))), 0, 1))) = uint8(v349)
	goto L72
L74:
	;
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v331-int32(3))), 0, 1))) = uint8(v344)
	goto L73
L75:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 2))) = uint16(v440)
	v447 = int32(0)
	goto L56
L76:
	;
	if v356&int32(1) != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 14, 2))))
	v369 = v360 - int32(1)
	v373 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16+int32(2068)+v369<<(uint(int32(2))%32))), 0, 4))))
	v379 = v365 & base.I32_wrap_i64(int64(base.Ui64(v373-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 14, 2))) = uint16(v379)
	v381 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 14, 2))))
	v383 = v369
	v384 = v381 + v356
	goto L79
L78:
	;
	v383 = v360
	v384 = v356
	goto L79
L79:
	;
	if v356&int32(65535) == int32(1) {
		v440 = v384
		goto L75
	} else {
		goto L80
	}
L80:
	;
	v389 = int32(2)
	v397 = v254 + v383<<(uint(v389)%32)
	v399 = v383 + v389
	v401 = v384
	goto L81
L81:
	;
	v403 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 14, 2))))
	v406 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397+int32(4))), 0, 4))))
	v407 = int64(1)
	v409 = int64(32)
	v412 = v403 & base.I32_wrap_i64(int64(base.Ui64(v406-v407)>>(uint(v409)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 14, 2))) = uint16(v412)
	v414 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 14, 2))))
	v415 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 14, 2))))
	v416 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4))))
	v422 = v415 & base.I32_wrap_i64(int64(base.Ui64(v416-v407)>>(uint(v409)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 14, 2))) = uint16(v422)
	v426 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 14, 2))))
	v428 = v426 + (v414 + v401)
	v429 = int32(2)
	v430 = v399 - v429
	if v429 < v430 {
		v397 = v397 - int32(8)
		v399 = v430
		v401 = v428
		goto L81
	} else {
		goto L83
	}
L82:
	;
	v440 = v428
	goto L75
L83:
	;
	goto L82
L84:
	;
	v454 = l16 + int32(4120)
	v461 = m.G0
	v463 = v461 - int32(16)
	v464 = int32(-98)
	if v454 == int32(0) {
		v647 = v464
		goto L86
	} else {
		goto L87
	}
L85:
	;
	if v647 != 0 {
		v2469 = v647
		goto L2
	} else {
		goto L114
	}
L86:
	;
	goto L85
L87:
	;
	if l5 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v468 = l4
	goto L90
L89:
	;
	v468 = int32(1)
	goto L90
L90:
	;
	if v468 == int32(0) {
		v647 = v464
		goto L86
	} else {
		goto L91
	}
L91:
	;
	v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 2, 2))))
	if base.Ui32(v471<<(uint(int32(2))%32)) < base.Ui32(l5) {
		v647 = v464
		goto L86
	} else {
		goto L92
	}
L92:
	;
	v476 = l5 + int32(3)
	v478 = int32(base.Ui32(v476) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 2))) = uint16(v478)
	v481 = l5 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l5) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v489 = v476
	v493 = l16 + int32(4128)
	goto L96
L94:
	;
	v523 = v481
	goto L95
L95:
	;
	v527 = int32(0)
	if v527 <= v523 {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v489-int32(7))), 0, 4)))
	v504 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4))) = int32(base.Ui32((v498^base.I32_rotr(v498, int32(16)))&int32(-16711936))>>(uint(v504)%32)) ^ base.I32_rotr(v498, v504)
	v510 = int32(4)
	v513 = v489 - v510
	if base.Ui32(int32(6)) < base.Ui32(v513) {
		v489 = v513
		v493 = v493 + v510
		goto L96
	} else {
		goto L98
	}
L97:
	;
	v523 = v513 - int32(4)
	goto L95
L98:
	;
	goto L97
L99:
	;
	v531 = l16 + int32(4128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531+v478<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v523 - int32(1) {
	case 0:
		goto L103
	case 1:
		goto L104
	default:
		goto L102
	}
L100:
	;
	v556 = v478
	goto L101
L101:
	;
	v557 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 14, 2))) = uint16(v557)
	v560 = v556 & v557
	if v560 == int32(0) {
		v640 = v527
		goto L105
	} else {
		goto L106
	}
L102:
	;
	v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531+v481)), 0, 1))) = uint8(v552)
	v554 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 2))))
	v556 = v554
	goto L101
L103:
	;
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v531-int32(2))), 0, 1))) = uint8(v549)
	goto L102
L104:
	;
	v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v531-int32(3))), 0, 1))) = uint8(v544)
	goto L103
L105:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 2))) = uint16(v640)
	v647 = int32(0)
	goto L86
L106:
	;
	if v556&int32(1) != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v565 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 14, 2))))
	v569 = v560 - int32(1)
	v573 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16+int32(4128)+v569<<(uint(int32(2))%32))), 0, 4))))
	v579 = v565 & base.I32_wrap_i64(int64(base.Ui64(v573-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 14, 2))) = uint16(v579)
	v581 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 14, 2))))
	v583 = v569
	v584 = v581 + v556
	goto L109
L108:
	;
	v583 = v560
	v584 = v556
	goto L109
L109:
	;
	if v556&int32(65535) == int32(1) {
		v640 = v584
		goto L105
	} else {
		goto L110
	}
L110:
	;
	v589 = int32(2)
	v597 = v454 + v583<<(uint(v589)%32)
	v599 = v583 + v589
	v601 = v584
	goto L111
L111:
	;
	v603 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 14, 2))))
	v606 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597+int32(4))), 0, 4))))
	v607 = int64(1)
	v609 = int64(32)
	v612 = v603 & base.I32_wrap_i64(int64(base.Ui64(v606-v607)>>(uint(v609)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 14, 2))) = uint16(v612)
	v614 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 14, 2))))
	v615 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 14, 2))))
	v616 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 4))))
	v622 = v615 & base.I32_wrap_i64(int64(base.Ui64(v616-v607)>>(uint(v609)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 14, 2))) = uint16(v622)
	v626 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 14, 2))))
	v628 = v626 + (v614 + v601)
	v629 = int32(2)
	v630 = v599 - v629
	if v629 < v630 {
		v597 = v597 - int32(8)
		v599 = v630
		v601 = v628
		goto L111
	} else {
		goto L113
	}
L112:
	;
	v640 = v628
	goto L105
L113:
	;
	goto L112
L114:
	;
	v654 = l16 + int32(6180)
	v661 = m.G0
	v663 = v661 - int32(16)
	v664 = int32(-98)
	if v654 == int32(0) {
		v847 = v664
		goto L116
	} else {
		goto L117
	}
L115:
	;
	if v847 != 0 {
		v2469 = v847
		goto L2
	} else {
		goto L144
	}
L116:
	;
	goto L115
L117:
	;
	if l9 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v668 = l8
	goto L120
L119:
	;
	v668 = int32(1)
	goto L120
L120:
	;
	if v668 == int32(0) {
		v847 = v664
		goto L116
	} else {
		goto L121
	}
L121:
	;
	v671 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 2, 2))))
	if base.Ui32(v671<<(uint(int32(2))%32)) < base.Ui32(l9) {
		v847 = v664
		goto L116
	} else {
		goto L122
	}
L122:
	;
	v676 = l9 + int32(3)
	v678 = int32(base.Ui32(v676) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))) = uint16(v678)
	v681 = l9 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l9) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v689 = v676
	v693 = l16 + int32(6188)
	goto L126
L124:
	;
	v723 = v681
	goto L125
L125:
	;
	v727 = int32(0)
	if v727 <= v723 {
		goto L129
	} else {
		goto L130
	}
L126:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+v689-int32(7))), 0, 4)))
	v704 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 0, 4))) = int32(base.Ui32((v698^base.I32_rotr(v698, int32(16)))&int32(-16711936))>>(uint(v704)%32)) ^ base.I32_rotr(v698, v704)
	v710 = int32(4)
	v713 = v689 - v710
	if base.Ui32(int32(6)) < base.Ui32(v713) {
		v689 = v713
		v693 = v693 + v710
		goto L126
	} else {
		goto L128
	}
L127:
	;
	v723 = v713 - int32(4)
	goto L125
L128:
	;
	goto L127
L129:
	;
	v731 = l16 + int32(6188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731+v678<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v723 - int32(1) {
	case 0:
		goto L133
	case 1:
		goto L134
	default:
		goto L132
	}
L130:
	;
	v756 = v678
	goto L131
L131:
	;
	v757 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 14, 2))) = uint16(v757)
	v760 = v756 & v757
	if v760 == int32(0) {
		v840 = v727
		goto L135
	} else {
		goto L136
	}
L132:
	;
	v752 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731+v681)), 0, 1))) = uint8(v752)
	v754 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))))
	v756 = v754
	goto L131
L133:
	;
	v749 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9+v731-int32(2))), 0, 1))) = uint8(v749)
	goto L132
L134:
	;
	v744 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9+v731-int32(3))), 0, 1))) = uint8(v744)
	goto L133
L135:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))) = uint16(v840)
	v847 = int32(0)
	goto L116
L136:
	;
	if v756&int32(1) != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v765 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 14, 2))))
	v769 = v760 - int32(1)
	v773 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16+int32(6188)+v769<<(uint(int32(2))%32))), 0, 4))))
	v779 = v765 & base.I32_wrap_i64(int64(base.Ui64(v773-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 14, 2))) = uint16(v779)
	v781 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 14, 2))))
	v783 = v769
	v784 = v781 + v756
	goto L139
L138:
	;
	v783 = v760
	v784 = v756
	goto L139
L139:
	;
	if v756&int32(65535) == int32(1) {
		v840 = v784
		goto L135
	} else {
		goto L140
	}
L140:
	;
	v789 = int32(2)
	v797 = v654 + v783<<(uint(v789)%32)
	v799 = v783 + v789
	v801 = v784
	goto L141
L141:
	;
	v803 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 14, 2))))
	v806 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797+int32(4))), 0, 4))))
	v807 = int64(1)
	v809 = int64(32)
	v812 = v803 & base.I32_wrap_i64(int64(base.Ui64(v806-v807)>>(uint(v809)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 14, 2))) = uint16(v812)
	v814 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 14, 2))))
	v815 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 14, 2))))
	v816 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 0, 4))))
	v822 = v815 & base.I32_wrap_i64(int64(base.Ui64(v816-v807)>>(uint(v809)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 14, 2))) = uint16(v822)
	v826 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 14, 2))))
	v828 = v826 + (v814 + v801)
	v829 = int32(2)
	v830 = v799 - v829
	if v829 < v830 {
		v797 = v797 - int32(8)
		v799 = v830
		v801 = v828
		goto L141
	} else {
		goto L143
	}
L142:
	;
	v840 = v828
	goto L135
L143:
	;
	goto L142
L144:
	;
	v854 = l16 + int32(8240)
	v861 = m.G0
	v863 = v861 - int32(16)
	v864 = int32(-98)
	if v854 == int32(0) {
		v1047 = v864
		goto L146
	} else {
		goto L147
	}
L145:
	;
	if v1047 != 0 {
		v2469 = v1047
		goto L2
	} else {
		goto L174
	}
L146:
	;
	goto L145
L147:
	;
	if l11 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v868 = l10
	goto L150
L149:
	;
	v868 = int32(1)
	goto L150
L150:
	;
	if v868 == int32(0) {
		v1047 = v864
		goto L146
	} else {
		goto L151
	}
L151:
	;
	v871 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 2, 2))))
	if base.Ui32(v871<<(uint(int32(2))%32)) < base.Ui32(l11) {
		v1047 = v864
		goto L146
	} else {
		goto L152
	}
L152:
	;
	v876 = l11 + int32(3)
	v878 = int32(base.Ui32(v876) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))) = uint16(v878)
	v881 = l11 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l11) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v889 = v876
	v893 = l16 + int32(8248)
	goto L156
L154:
	;
	v923 = v881
	goto L155
L155:
	;
	v927 = int32(0)
	if v927 <= v923 {
		goto L159
	} else {
		goto L160
	}
L156:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10+v889-int32(7))), 0, 4)))
	v904 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893)), 0, 4))) = int32(base.Ui32((v898^base.I32_rotr(v898, int32(16)))&int32(-16711936))>>(uint(v904)%32)) ^ base.I32_rotr(v898, v904)
	v910 = int32(4)
	v913 = v889 - v910
	if base.Ui32(int32(6)) < base.Ui32(v913) {
		v889 = v913
		v893 = v893 + v910
		goto L156
	} else {
		goto L158
	}
L157:
	;
	v923 = v913 - int32(4)
	goto L155
L158:
	;
	goto L157
L159:
	;
	v931 = l16 + int32(8248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v931+v878<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v923 - int32(1) {
	case 0:
		goto L163
	case 1:
		goto L164
	default:
		goto L162
	}
L160:
	;
	v956 = v878
	goto L161
L161:
	;
	v957 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 14, 2))) = uint16(v957)
	v960 = v956 & v957
	if v960 == int32(0) {
		v1040 = v927
		goto L165
	} else {
		goto L166
	}
L162:
	;
	v952 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v931+v881)), 0, 1))) = uint8(v952)
	v954 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))))
	v956 = v954
	goto L161
L163:
	;
	v949 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l11+v931-int32(2))), 0, 1))) = uint8(v949)
	goto L162
L164:
	;
	v944 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l11+v931-int32(3))), 0, 1))) = uint8(v944)
	goto L163
L165:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))) = uint16(v1040)
	v1047 = int32(0)
	goto L146
L166:
	;
	if v956&int32(1) != 0 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v965 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 14, 2))))
	v969 = v960 - int32(1)
	v973 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16+int32(8248)+v969<<(uint(int32(2))%32))), 0, 4))))
	v979 = v965 & base.I32_wrap_i64(int64(base.Ui64(v973-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 14, 2))) = uint16(v979)
	v981 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 14, 2))))
	v983 = v969
	v984 = v981 + v956
	goto L169
L168:
	;
	v983 = v960
	v984 = v956
	goto L169
L169:
	;
	if v956&int32(65535) == int32(1) {
		v1040 = v984
		goto L165
	} else {
		goto L170
	}
L170:
	;
	v989 = int32(2)
	v997 = v854 + v983<<(uint(v989)%32)
	v999 = v983 + v989
	v1001 = v984
	goto L171
L171:
	;
	v1003 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 14, 2))))
	v1006 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997+int32(4))), 0, 4))))
	v1007 = int64(1)
	v1009 = int64(32)
	v1012 = v1003 & base.I32_wrap_i64(int64(base.Ui64(v1006-v1007)>>(uint(v1009)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 14, 2))) = uint16(v1012)
	v1014 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 14, 2))))
	v1015 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 14, 2))))
	v1016 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 0, 4))))
	v1022 = v1015 & base.I32_wrap_i64(int64(base.Ui64(v1016-v1007)>>(uint(v1009)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 14, 2))) = uint16(v1022)
	v1026 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 14, 2))))
	v1028 = v1026 + (v1014 + v1001)
	v1029 = int32(2)
	v1030 = v999 - v1029
	if v1029 < v1030 {
		v997 = v997 - int32(8)
		v999 = v1030
		v1001 = v1028
		goto L171
	} else {
		goto L173
	}
L172:
	;
	v1040 = v1028
	goto L165
L173:
	;
	goto L172
L174:
	;
	v1054 = l16 + int32(14420)
	v1061 = m.G0
	v1063 = v1061 - int32(16)
	v1064 = int32(-98)
	if v1054 == int32(0) {
		v1247 = v1064
		goto L176
	} else {
		goto L177
	}
L175:
	;
	if v1247 != 0 {
		v2469 = v1247
		goto L2
	} else {
		goto L204
	}
L176:
	;
	goto L175
L177:
	;
	if l7 != 0 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v1068 = l6
	goto L180
L179:
	;
	v1068 = int32(1)
	goto L180
L180:
	;
	if v1068 == int32(0) {
		v1247 = v1064
		goto L176
	} else {
		goto L181
	}
L181:
	;
	v1071 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 2, 2))))
	if base.Ui32(v1071<<(uint(int32(2))%32)) < base.Ui32(l7) {
		v1247 = v1064
		goto L176
	} else {
		goto L182
	}
L182:
	;
	v1076 = l7 + int32(3)
	v1078 = int32(base.Ui32(v1076) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 0, 2))) = uint16(v1078)
	v1081 = l7 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l7) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v1089 = v1076
	v1093 = l16 + int32(14428)
	goto L186
L184:
	;
	v1123 = v1081
	goto L185
L185:
	;
	v1127 = int32(0)
	if v1127 <= v1123 {
		goto L189
	} else {
		goto L190
	}
L186:
	;
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v1089-int32(7))), 0, 4)))
	v1104 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1093)), 0, 4))) = int32(base.Ui32((v1098^base.I32_rotr(v1098, int32(16)))&int32(-16711936))>>(uint(v1104)%32)) ^ base.I32_rotr(v1098, v1104)
	v1110 = int32(4)
	v1113 = v1089 - v1110
	if base.Ui32(int32(6)) < base.Ui32(v1113) {
		v1089 = v1113
		v1093 = v1093 + v1110
		goto L186
	} else {
		goto L188
	}
L187:
	;
	v1123 = v1113 - int32(4)
	goto L185
L188:
	;
	goto L187
L189:
	;
	v1131 = l16 + int32(14428)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131+v1078<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v1123 - int32(1) {
	case 0:
		goto L193
	case 1:
		goto L194
	default:
		goto L192
	}
L190:
	;
	v1156 = v1078
	goto L191
L191:
	;
	v1157 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 14, 2))) = uint16(v1157)
	v1160 = v1156 & v1157
	if v1160 == int32(0) {
		v1240 = v1127
		goto L195
	} else {
		goto L196
	}
L192:
	;
	v1152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131+v1081)), 0, 1))) = uint8(v1152)
	v1154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 0, 2))))
	v1156 = v1154
	goto L191
L193:
	;
	v1149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+v1131-int32(2))), 0, 1))) = uint8(v1149)
	goto L192
L194:
	;
	v1144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+v1131-int32(3))), 0, 1))) = uint8(v1144)
	goto L193
L195:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 0, 2))) = uint16(v1240)
	v1247 = int32(0)
	goto L176
L196:
	;
	if v1156&int32(1) != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v1165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 14, 2))))
	v1169 = v1160 - int32(1)
	v1173 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16+int32(14428)+v1169<<(uint(int32(2))%32))), 0, 4))))
	v1179 = v1165 & base.I32_wrap_i64(int64(base.Ui64(v1173-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 14, 2))) = uint16(v1179)
	v1181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 14, 2))))
	v1183 = v1169
	v1184 = v1181 + v1156
	goto L199
L198:
	;
	v1183 = v1160
	v1184 = v1156
	goto L199
L199:
	;
	if v1156&int32(65535) == int32(1) {
		v1240 = v1184
		goto L195
	} else {
		goto L200
	}
L200:
	;
	v1189 = int32(2)
	v1197 = v1054 + v1183<<(uint(v1189)%32)
	v1199 = v1183 + v1189
	v1201 = v1184
	goto L201
L201:
	;
	v1203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 14, 2))))
	v1206 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197+int32(4))), 0, 4))))
	v1207 = int64(1)
	v1209 = int64(32)
	v1212 = v1203 & base.I32_wrap_i64(int64(base.Ui64(v1206-v1207)>>(uint(v1209)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 14, 2))) = uint16(v1212)
	v1214 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 14, 2))))
	v1215 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 14, 2))))
	v1216 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 0, 4))))
	v1222 = v1215 & base.I32_wrap_i64(int64(base.Ui64(v1216-v1207)>>(uint(v1209)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 14, 2))) = uint16(v1222)
	v1226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 14, 2))))
	v1228 = v1226 + (v1214 + v1201)
	v1229 = int32(2)
	v1230 = v1199 - v1229
	if v1229 < v1230 {
		v1197 = v1197 - int32(8)
		v1199 = v1230
		v1201 = v1228
		goto L201
	} else {
		goto L203
	}
L202:
	;
	v1240 = v1228
	goto L195
L203:
	;
	goto L202
L204:
	;
	v1254 = l16 + int32(10300)
	if l12 != 0 {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	if v1855 != 0 {
		v2469 = v1855
		goto L2
	} else {
		goto L341
	}
L206:
	;
	v1261 = m.G0
	v1263 = v1261 - int32(16)
	v1264 = int32(-98)
	if v1254 == int32(0) {
		v1447 = v1264
		goto L210
	} else {
		goto L211
	}
L207:
	;
	goto L208
L208:
	;
	if v22 == int32(0) {
		goto L239
	} else {
		goto L240
	}
L209:
	;
	v1855 = v1447
	goto L205
L210:
	;
	goto L209
L211:
	;
	if l13 != 0 {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v1268 = l12
	goto L214
L213:
	;
	v1268 = int32(1)
	goto L214
L214:
	;
	if v1268 == int32(0) {
		v1447 = v1264
		goto L210
	} else {
		goto L215
	}
L215:
	;
	v1271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 2, 2))))
	if base.Ui32(v1271<<(uint(int32(2))%32)) < base.Ui32(l13) {
		v1447 = v1264
		goto L210
	} else {
		goto L216
	}
L216:
	;
	v1276 = l13 + int32(3)
	v1278 = int32(base.Ui32(v1276) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 0, 2))) = uint16(v1278)
	v1281 = l13 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l13) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v1289 = v1276
	v1293 = l16 + int32(10308)
	goto L220
L218:
	;
	v1323 = v1281
	goto L219
L219:
	;
	v1327 = int32(0)
	if v1327 <= v1323 {
		goto L223
	} else {
		goto L224
	}
L220:
	;
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12+v1289-int32(7))), 0, 4)))
	v1304 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 0, 4))) = int32(base.Ui32((v1298^base.I32_rotr(v1298, int32(16)))&int32(-16711936))>>(uint(v1304)%32)) ^ base.I32_rotr(v1298, v1304)
	v1310 = int32(4)
	v1313 = v1289 - v1310
	if base.Ui32(int32(6)) < base.Ui32(v1313) {
		v1289 = v1313
		v1293 = v1293 + v1310
		goto L220
	} else {
		goto L222
	}
L221:
	;
	v1323 = v1313 - int32(4)
	goto L219
L222:
	;
	goto L221
L223:
	;
	v1331 = l16 + int32(10308)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331+v1278<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v1323 - int32(1) {
	case 0:
		goto L227
	case 1:
		goto L228
	default:
		goto L226
	}
L224:
	;
	v1356 = v1278
	goto L225
L225:
	;
	v1357 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 14, 2))) = uint16(v1357)
	v1360 = v1356 & v1357
	if v1360 == int32(0) {
		v1440 = v1327
		goto L229
	} else {
		goto L230
	}
L226:
	;
	v1352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331+v1281)), 0, 1))) = uint8(v1352)
	v1354 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 0, 2))))
	v1356 = v1354
	goto L225
L227:
	;
	v1349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l13+v1331-int32(2))), 0, 1))) = uint8(v1349)
	goto L226
L228:
	;
	v1344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l13+v1331-int32(3))), 0, 1))) = uint8(v1344)
	goto L227
L229:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 0, 2))) = uint16(v1440)
	v1447 = int32(0)
	goto L210
L230:
	;
	if v1356&int32(1) != 0 {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	v1365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 14, 2))))
	v1369 = v1360 - int32(1)
	v1373 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16+int32(10308)+v1369<<(uint(int32(2))%32))), 0, 4))))
	v1379 = v1365 & base.I32_wrap_i64(int64(base.Ui64(v1373-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 14, 2))) = uint16(v1379)
	v1381 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 14, 2))))
	v1383 = v1369
	v1384 = v1381 + v1356
	goto L233
L232:
	;
	v1383 = v1360
	v1384 = v1356
	goto L233
L233:
	;
	if v1356&int32(65535) == int32(1) {
		v1440 = v1384
		goto L229
	} else {
		goto L234
	}
L234:
	;
	v1389 = int32(2)
	v1397 = v1254 + v1383<<(uint(v1389)%32)
	v1399 = v1383 + v1389
	v1401 = v1384
	goto L235
L235:
	;
	v1403 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 14, 2))))
	v1406 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397+int32(4))), 0, 4))))
	v1407 = int64(1)
	v1409 = int64(32)
	v1412 = v1403 & base.I32_wrap_i64(int64(base.Ui64(v1406-v1407)>>(uint(v1409)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 14, 2))) = uint16(v1412)
	v1414 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 14, 2))))
	v1415 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 14, 2))))
	v1416 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 0, 4))))
	v1422 = v1415 & base.I32_wrap_i64(int64(base.Ui64(v1416-v1407)>>(uint(v1409)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 14, 2))) = uint16(v1422)
	v1426 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1263)), 14, 2))))
	v1428 = v1426 + (v1414 + v1401)
	v1429 = int32(2)
	v1430 = v1399 - v1429
	if v1429 < v1430 {
		v1397 = v1397 - int32(8)
		v1399 = v1430
		v1401 = v1428
		goto L235
	} else {
		goto L237
	}
L236:
	;
	v1440 = v1428
	goto L229
L237:
	;
	goto L236
L238:
	;
	if v1465 != 0 {
		v1855 = v1465
		goto L205
	} else {
		goto L242
	}
L239:
	;
	v1465 = int32(-98)
	goto L238
L240:
	;
	goto L241
L241:
	;
	v1456 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v1456)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v1456
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v1456)
	v1462 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))) = uint16(v1462)
	v1465 = v1456
	goto L238
L242:
	;
	v1466 = int32(1)
	v1472 = int32(-98)
	if v654 == int32(0) {
		v1723 = v1472
		goto L244
	} else {
		goto L245
	}
L243:
	;
	if v1735 == int32(0) {
		goto L298
	} else {
		goto L299
	}
L244:
	;
	v1735 = v1723
	goto L243
L245:
	;
	if v22 == int32(0) {
		v1723 = v1472
		goto L244
	} else {
		goto L246
	}
L246:
	;
	v1477 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))))
	v1478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 4, 1))))
	switch v1478 {
	case 0:
		goto L249
	case 1:
		goto L250
	default:
		goto L248
	}
L247:
	;
	v1723 = int32(0)
	goto L244
L248:
	;
	if base.Ui32(v1477&int32(65535)) <= base.Ui32(int32(1)) {
		goto L272
	} else {
		goto L273
	}
L249:
	;
	v1580 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
	if base.Ui32(v1580) < base.Ui32(v1477&int32(65535)) {
		v1723 = v1472
		goto L244
	} else {
		goto L270
	}
L250:
	;
	v1479 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
	if base.Ui32(v1479) <= base.Ui32(v1477&int32(65535)) {
		v1723 = v1472
		goto L244
	} else {
		goto L251
	}
L251:
	;
	v1483 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v1483)
	v1485 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))))
	if v1485 == int32(0) {
		goto L252
	} else {
		goto L253
	}
L252:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v1466
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(int32(1))
	v1735 = int32(0)
	goto L243
L253:
	;
	goto L254
L254:
	;
	v1493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v1485)
	v1495 = v1466 + v1493
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v1495
	if base.Ui32(v1493) <= base.Ui32(v1495) {
		v1548 = int32(0)
		goto L255
	} else {
		goto L256
	}
L255:
	;
	if v654 == v22 {
		goto L247
	} else {
		goto L265
	}
L256:
	;
	v1499 = int32(1)
	v1500 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))))
	if base.Ui32(v1500) < base.Ui32(int32(2)) {
		v1527 = v1499
		v1529 = v1500
		goto L257
	} else {
		goto L258
	}
L257:
	;
	if v1527 != v1529 {
		v1548 = v1527
		goto L255
	} else {
		goto L263
	}
L258:
	;
	v1505 = int32(12)
	v1507 = v1499
	goto L259
L259:
	;
	v1514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654+v1505)), 0, 4)))
	v1516 = v1514 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1505+v22)), 0, 4))) = v1516
	v1518 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))))
	if v1516 != 0 {
		v1527 = v1507
		v1529 = v1518
		goto L257
	} else {
		goto L261
	}
L260:
	;
	v1527 = v1522
	v1529 = v1518
	goto L257
L261:
	;
	v1522 = v1507 + int32(1)
	if base.Ui32(v1522) < base.Ui32(v1518) {
		v1505 = v1505 + int32(4)
		v1507 = v1522
		goto L259
	} else {
		goto L262
	}
L262:
	;
	goto L260
L263:
	;
	v1533 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
	if base.Ui32(v1533) <= base.Ui32(v1527) {
		v1723 = v1472
		goto L244
	} else {
		goto L264
	}
L264:
	;
	v1535 = int32(1)
	v1536 = v1485 + v1535
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v1536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(8)+v1527<<(uint(int32(2))%32))), 0, 4))) = v1535
	v1548 = v1527
	goto L255
L265:
	;
	v1555 = v1548 + int32(1)
	v1556 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))))
	if base.Ui32(v1556) <= base.Ui32(v1555) {
		goto L247
	} else {
		goto L266
	}
L266:
	;
	v1563 = v1555
	v1566 = v1548<<(uint(int32(2))%32) + int32(12)
	goto L267
L267:
	;
	v1572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654+v1566)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v1566)), 0, 4))) = v1572
	v1577 = v1563 + int32(1)
	v1578 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))))
	if base.Ui32(v1577) < base.Ui32(v1578) {
		v1563 = v1577
		v1566 = v1566 + int32(4)
		goto L267
	} else {
		goto L269
	}
L268:
	;
	goto L247
L269:
	;
	goto L268
L270:
	;
	goto L248
L271:
	;
	v1703 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v1703)
	v1705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v1703)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v1466 - v1705
	goto L247
L272:
	;
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 8, 4)))
	if base.Ui32(v1588) < base.Ui32(v1466) {
		goto L271
	} else {
		goto L275
	}
L273:
	;
	goto L274
L274:
	;
	v1590 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v1590)
	v1592 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v1592)
	if v1592 == v1590 {
		goto L276
	} else {
		goto L277
	}
L275:
	;
	goto L274
L276:
	;
	v1596 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v1596
	v1735 = v1596
	goto L243
L277:
	;
	goto L278
L278:
	;
	v1599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v1599 - v1466
	if base.Ui32(v1466) <= base.Ui32(v1599) {
		v1642 = int32(1)
		goto L279
	} else {
		goto L280
	}
L279:
	;
	if v654 == v22 {
		goto L287
	} else {
		goto L288
	}
L280:
	;
	v1604 = int32(2)
	v1605 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))))
	if base.Ui32(v1605) < base.Ui32(v1604) {
		v1642 = v1604
		goto L279
	} else {
		goto L281
	}
L281:
	;
	v1611 = int32(12)
	v1613 = int32(1)
	goto L282
L282:
	;
	v1620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654+v1611)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611+v22)), 0, 4))) = v1620 - int32(1)
	if v1620 != 0 {
		v1631 = v1613
		goto L284
	} else {
		goto L285
	}
L283:
	;
	v1642 = v1631 + int32(1)
	goto L279
L284:
	;
	goto L283
L285:
	;
	v1627 = v1613 + int32(1)
	v1628 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))))
	if base.Ui32(v1627) < base.Ui32(v1628) {
		v1611 = v1611 + int32(4)
		v1613 = v1627
		goto L282
	} else {
		goto L286
	}
L286:
	;
	v1631 = v1627
	goto L284
L287:
	;
	v1681 = v1592<<(uint(int32(2))%32) + v22 + int32(4)
	v1685 = v1592
	goto L294
L288:
	;
	v1644 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))))
	if base.Ui32(v1644) <= base.Ui32(v1642) {
		goto L287
	} else {
		goto L289
	}
L289:
	;
	v1651 = v1642<<(uint(int32(2))%32) + int32(8)
	v1653 = v1642
	goto L290
L290:
	;
	v1660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654+v1651)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1651+v22)), 0, 4))) = v1660
	v1665 = v1653 + int32(1)
	v1666 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 2))))
	if base.Ui32(v1665) < base.Ui32(v1666) {
		v1651 = v1651 + int32(4)
		v1653 = v1665
		goto L290
	} else {
		goto L292
	}
L291:
	;
	goto L287
L292:
	;
	goto L291
L293:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v1701)
	goto L247
L294:
	;
	v1689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1681)), 0, 4)))
	if v1689 != 0 {
		v1701 = v1685
		goto L293
	} else {
		goto L296
	}
L295:
	;
	v1701 = int32(0)
	goto L293
L296:
	;
	if base.B2i32(v1685 < int32(2)) == int32(0) {
		v1681 = v1681 - int32(4)
		v1685 = v1685 - int32(1)
		goto L294
	} else {
		goto L297
	}
L297:
	;
	goto L295
L298:
	;
	v1740 = int32(-98)
	if v454 == int32(0) {
		v1765 = v1740
		goto L302
	} else {
		goto L303
	}
L299:
	;
	v1770 = v1735
	goto L300
L300:
	;
	if v22 != 0 {
		goto L316
	} else {
		goto L317
	}
L301:
	;
	v1770 = v1769
	goto L300
L302:
	;
	v1769 = v1765
	goto L301
L303:
	;
	if v22 == int32(0) {
		v1765 = v1740
		goto L302
	} else {
		goto L304
	}
L304:
	;
	if v1254 == int32(0) {
		v1765 = v1740
		goto L302
	} else {
		goto L305
	}
L305:
	;
	v1747 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 2))))
	if v22 == v1254 {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1747) {
		v1765 = v1740
		goto L302
	} else {
		goto L314
	}
L307:
	;
	if base.Ui32(int32(512)) < base.Ui32(v1747) {
		goto L306
	} else {
		goto L308
	}
L308:
	;
	v1752 = F_sp_div_2(m, v454, v22, int32(0), v1254)
	mBase = m.M
	if v1752 != 0 {
		v1765 = v1752
		goto L302
	} else {
		goto L309
	}
L309:
	;
	v1753 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 0, 2))))
	if v1753 == int32(0) {
		goto L310
	} else {
		goto L311
	}
L310:
	;
	v1769 = int32(0)
	goto L301
L311:
	;
	goto L312
L312:
	;
	v1758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 4, 1))))
	v1759 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))))
	if v1758 == v1759 {
		v1765 = int32(0)
		goto L302
	} else {
		goto L313
	}
L313:
	;
	v1761 = F_sp_add(m, v1254, v22, v1254)
	mBase = m.M
	v1769 = v1761
	goto L301
L314:
	;
	v1764 = F__sp_mod(m, v454, v22, v1254)
	mBase = m.M
	v1765 = v1764
	goto L302
L315:
	;
	v1855 = v1770
	goto L205
L316:
	;
	v1774 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
	v1776 = v1774 << (uint(int32(2)) % 32)
	v1777 = base.AtomicFence(m)
	v1779 = v22 + int32(8)
	if v1779&int32(3) == int32(0) {
		v1822 = v1776
		v1823 = v1779
		goto L320
	} else {
		goto L321
	}
L317:
	;
	goto L318
L318:
	;
	goto L315
L319:
	;
	v1846 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v1846)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v1846
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v1846)
	goto L318
L320:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v1822) {
		goto L332
	} else {
		goto L333
	}
L321:
	;
	if v1774 == int32(0) {
		goto L319
	} else {
		goto L322
	}
L322:
	;
	v1786 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 1))) = uint8(v1786)
	v1789 = v22 + int32(9)
	if v1789&int32(3) == v1786 {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	v1822 = v1776 - int32(1)
	v1823 = v1789
	goto L320
L324:
	;
	goto L325
L325:
	;
	v1796 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 9, 1))) = uint8(v1796)
	v1799 = v22 + int32(10)
	if v1799&int32(3) == v1796 {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1822 = v1776 - int32(2)
	v1823 = v1799
	goto L320
L327:
	;
	goto L328
L328:
	;
	v1806 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 10, 1))) = uint8(v1806)
	v1809 = v22 + int32(11)
	if v1809&int32(3) == v1806 {
		goto L329
	} else {
		goto L330
	}
L329:
	;
	v1822 = v1776 - int32(3)
	v1823 = v1809
	goto L320
L330:
	;
	goto L331
L331:
	;
	v1816 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))) = uint8(v1816)
	v1822 = v1776 - int32(4)
	v1823 = v22 + int32(12)
	goto L320
L332:
	;
	v1827 = v1822 & int32(-4)
	if v1827 != 0 {
		goto L335
	} else {
		goto L336
	}
L333:
	;
	v1833 = v1822
	v1834 = v1823
	goto L334
L334:
	;
	if v1833 == int32(0) {
		goto L338
	} else {
		goto L339
	}
L335:
	;
	base.MemoryFill(m, v1823, int32(0), v1827)
	goto L337
L336:
	;
	goto L337
L337:
	;
	v1833 = v1822 & int32(3)
	v1834 = v1823 + v1827
	goto L334
L338:
	;
	v1842 = base.AtomicFence(m)
	goto L319
L339:
	;
	if v1833 == int32(0) {
		goto L338
	} else {
		goto L340
	}
L340:
	;
	base.MemoryFill(m, v1834, int32(0), v1833)
	goto L338
L341:
	;
	v1857 = l16 + int32(12360)
	if l14 != 0 {
		goto L343
	} else {
		goto L344
	}
L342:
	;
	if v2458 != 0 {
		v2469 = v2458
		goto L2
	} else {
		goto L478
	}
L343:
	;
	v1864 = m.G0
	v1866 = v1864 - int32(16)
	v1867 = int32(-98)
	if v1857 == int32(0) {
		v2050 = v1867
		goto L347
	} else {
		goto L348
	}
L344:
	;
	goto L345
L345:
	;
	if v22 == int32(0) {
		goto L376
	} else {
		goto L377
	}
L346:
	;
	v2458 = v2050
	goto L342
L347:
	;
	goto L346
L348:
	;
	if l15 != 0 {
		goto L349
	} else {
		goto L350
	}
L349:
	;
	v1871 = l14
	goto L351
L350:
	;
	v1871 = int32(1)
	goto L351
L351:
	;
	if v1871 == int32(0) {
		v2050 = v1867
		goto L347
	} else {
		goto L352
	}
L352:
	;
	v1874 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1857)), 2, 2))))
	if base.Ui32(v1874<<(uint(int32(2))%32)) < base.Ui32(l15) {
		v2050 = v1867
		goto L347
	} else {
		goto L353
	}
L353:
	;
	v1879 = l15 + int32(3)
	v1881 = int32(base.Ui32(v1879) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1857)), 0, 2))) = uint16(v1881)
	v1884 = l15 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l15) {
		goto L354
	} else {
		goto L355
	}
L354:
	;
	v1892 = v1879
	v1896 = l16 + int32(12368)
	goto L357
L355:
	;
	v1926 = v1884
	goto L356
L356:
	;
	v1930 = int32(0)
	if v1930 <= v1926 {
		goto L360
	} else {
		goto L361
	}
L357:
	;
	v1901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l14+v1892-int32(7))), 0, 4)))
	v1907 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1896)), 0, 4))) = int32(base.Ui32((v1901^base.I32_rotr(v1901, int32(16)))&int32(-16711936))>>(uint(v1907)%32)) ^ base.I32_rotr(v1901, v1907)
	v1913 = int32(4)
	v1916 = v1892 - v1913
	if base.Ui32(int32(6)) < base.Ui32(v1916) {
		v1892 = v1916
		v1896 = v1896 + v1913
		goto L357
	} else {
		goto L359
	}
L358:
	;
	v1926 = v1916 - int32(4)
	goto L356
L359:
	;
	goto L358
L360:
	;
	v1934 = l16 + int32(12368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1934+v1881<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v1926 - int32(1) {
	case 0:
		goto L364
	case 1:
		goto L365
	default:
		goto L363
	}
L361:
	;
	v1959 = v1881
	goto L362
L362:
	;
	v1960 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 14, 2))) = uint16(v1960)
	v1963 = v1959 & v1960
	if v1963 == int32(0) {
		v2043 = v1930
		goto L366
	} else {
		goto L367
	}
L363:
	;
	v1955 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l14)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1934+v1884)), 0, 1))) = uint8(v1955)
	v1957 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1857)), 0, 2))))
	v1959 = v1957
	goto L362
L364:
	;
	v1952 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l14)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l15+v1934-int32(2))), 0, 1))) = uint8(v1952)
	goto L363
L365:
	;
	v1947 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l14)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l15+v1934-int32(3))), 0, 1))) = uint8(v1947)
	goto L364
L366:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1857)), 0, 2))) = uint16(v2043)
	v2050 = int32(0)
	goto L347
L367:
	;
	if v1959&int32(1) != 0 {
		goto L368
	} else {
		goto L369
	}
L368:
	;
	v1968 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 14, 2))))
	v1972 = v1963 - int32(1)
	v1976 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16+int32(12368)+v1972<<(uint(int32(2))%32))), 0, 4))))
	v1982 = v1968 & base.I32_wrap_i64(int64(base.Ui64(v1976-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 14, 2))) = uint16(v1982)
	v1984 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 14, 2))))
	v1986 = v1972
	v1987 = v1984 + v1959
	goto L370
L369:
	;
	v1986 = v1963
	v1987 = v1959
	goto L370
L370:
	;
	if v1959&int32(65535) == int32(1) {
		v2043 = v1987
		goto L366
	} else {
		goto L371
	}
L371:
	;
	v1992 = int32(2)
	v2000 = v1857 + v1986<<(uint(v1992)%32)
	v2002 = v1986 + v1992
	v2004 = v1987
	goto L372
L372:
	;
	v2006 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 14, 2))))
	v2009 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000+int32(4))), 0, 4))))
	v2010 = int64(1)
	v2012 = int64(32)
	v2015 = v2006 & base.I32_wrap_i64(int64(base.Ui64(v2009-v2010)>>(uint(v2012)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 14, 2))) = uint16(v2015)
	v2017 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 14, 2))))
	v2018 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 14, 2))))
	v2019 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000)), 0, 4))))
	v2025 = v2018 & base.I32_wrap_i64(int64(base.Ui64(v2019-v2010)>>(uint(v2012)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 14, 2))) = uint16(v2025)
	v2029 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1866)), 14, 2))))
	v2031 = v2029 + (v2017 + v2004)
	v2032 = int32(2)
	v2033 = v2002 - v2032
	if v2032 < v2033 {
		v2000 = v2000 - int32(8)
		v2002 = v2033
		v2004 = v2031
		goto L372
	} else {
		goto L374
	}
L373:
	;
	v2043 = v2031
	goto L366
L374:
	;
	goto L373
L375:
	;
	if v2068 != 0 {
		v2458 = v2068
		goto L342
	} else {
		goto L379
	}
L376:
	;
	v2068 = int32(-98)
	goto L375
L377:
	;
	goto L378
L378:
	;
	v2059 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v2059)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v2059
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v2059)
	v2065 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))) = uint16(v2065)
	v2068 = v2059
	goto L375
L379:
	;
	v2069 = int32(1)
	v2075 = int32(-98)
	if v854 == int32(0) {
		v2326 = v2075
		goto L381
	} else {
		goto L382
	}
L380:
	;
	if v2338 == int32(0) {
		goto L435
	} else {
		goto L436
	}
L381:
	;
	v2338 = v2326
	goto L380
L382:
	;
	if v22 == int32(0) {
		v2326 = v2075
		goto L381
	} else {
		goto L383
	}
L383:
	;
	v2080 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))))
	v2081 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 4, 1))))
	switch v2081 {
	case 0:
		goto L386
	case 1:
		goto L387
	default:
		goto L385
	}
L384:
	;
	v2326 = int32(0)
	goto L381
L385:
	;
	if base.Ui32(v2080&int32(65535)) <= base.Ui32(int32(1)) {
		goto L409
	} else {
		goto L410
	}
L386:
	;
	v2183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
	if base.Ui32(v2183) < base.Ui32(v2080&int32(65535)) {
		v2326 = v2075
		goto L381
	} else {
		goto L407
	}
L387:
	;
	v2082 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
	if base.Ui32(v2082) <= base.Ui32(v2080&int32(65535)) {
		v2326 = v2075
		goto L381
	} else {
		goto L388
	}
L388:
	;
	v2086 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v2086)
	v2088 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))))
	if v2088 == int32(0) {
		goto L389
	} else {
		goto L390
	}
L389:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v2069
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(int32(1))
	v2338 = int32(0)
	goto L380
L390:
	;
	goto L391
L391:
	;
	v2096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v2088)
	v2098 = v2069 + v2096
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v2098
	if base.Ui32(v2096) <= base.Ui32(v2098) {
		v2151 = int32(0)
		goto L392
	} else {
		goto L393
	}
L392:
	;
	if v854 == v22 {
		goto L384
	} else {
		goto L402
	}
L393:
	;
	v2102 = int32(1)
	v2103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))))
	if base.Ui32(v2103) < base.Ui32(int32(2)) {
		v2130 = v2102
		v2132 = v2103
		goto L394
	} else {
		goto L395
	}
L394:
	;
	if v2130 != v2132 {
		v2151 = v2130
		goto L392
	} else {
		goto L400
	}
L395:
	;
	v2108 = int32(12)
	v2110 = v2102
	goto L396
L396:
	;
	v2117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854+v2108)), 0, 4)))
	v2119 = v2117 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2108+v22)), 0, 4))) = v2119
	v2121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))))
	if v2119 != 0 {
		v2130 = v2110
		v2132 = v2121
		goto L394
	} else {
		goto L398
	}
L397:
	;
	v2130 = v2125
	v2132 = v2121
	goto L394
L398:
	;
	v2125 = v2110 + int32(1)
	if base.Ui32(v2125) < base.Ui32(v2121) {
		v2108 = v2108 + int32(4)
		v2110 = v2125
		goto L396
	} else {
		goto L399
	}
L399:
	;
	goto L397
L400:
	;
	v2136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
	if base.Ui32(v2136) <= base.Ui32(v2130) {
		v2326 = v2075
		goto L381
	} else {
		goto L401
	}
L401:
	;
	v2138 = int32(1)
	v2139 = v2088 + v2138
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v2139)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(8)+v2130<<(uint(int32(2))%32))), 0, 4))) = v2138
	v2151 = v2130
	goto L392
L402:
	;
	v2158 = v2151 + int32(1)
	v2159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))))
	if base.Ui32(v2159) <= base.Ui32(v2158) {
		goto L384
	} else {
		goto L403
	}
L403:
	;
	v2166 = v2158
	v2169 = v2151<<(uint(int32(2))%32) + int32(12)
	goto L404
L404:
	;
	v2175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854+v2169)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v2169)), 0, 4))) = v2175
	v2180 = v2166 + int32(1)
	v2181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))))
	if base.Ui32(v2180) < base.Ui32(v2181) {
		v2166 = v2180
		v2169 = v2169 + int32(4)
		goto L404
	} else {
		goto L406
	}
L405:
	;
	goto L384
L406:
	;
	goto L405
L407:
	;
	goto L385
L408:
	;
	v2306 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v2306)
	v2308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v2306)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v2069 - v2308
	goto L384
L409:
	;
	v2191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 8, 4)))
	if base.Ui32(v2191) < base.Ui32(v2069) {
		goto L408
	} else {
		goto L412
	}
L410:
	;
	goto L411
L411:
	;
	v2193 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v2193)
	v2195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v2195)
	if v2195 == v2193 {
		goto L413
	} else {
		goto L414
	}
L412:
	;
	goto L411
L413:
	;
	v2199 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v2199
	v2338 = v2199
	goto L380
L414:
	;
	goto L415
L415:
	;
	v2202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v2202 - v2069
	if base.Ui32(v2069) <= base.Ui32(v2202) {
		v2245 = int32(1)
		goto L416
	} else {
		goto L417
	}
L416:
	;
	if v854 == v22 {
		goto L424
	} else {
		goto L425
	}
L417:
	;
	v2207 = int32(2)
	v2208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))))
	if base.Ui32(v2208) < base.Ui32(v2207) {
		v2245 = v2207
		goto L416
	} else {
		goto L418
	}
L418:
	;
	v2214 = int32(12)
	v2216 = int32(1)
	goto L419
L419:
	;
	v2223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854+v2214)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2214+v22)), 0, 4))) = v2223 - int32(1)
	if v2223 != 0 {
		v2234 = v2216
		goto L421
	} else {
		goto L422
	}
L420:
	;
	v2245 = v2234 + int32(1)
	goto L416
L421:
	;
	goto L420
L422:
	;
	v2230 = v2216 + int32(1)
	v2231 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))))
	if base.Ui32(v2230) < base.Ui32(v2231) {
		v2214 = v2214 + int32(4)
		v2216 = v2230
		goto L419
	} else {
		goto L423
	}
L423:
	;
	v2234 = v2230
	goto L421
L424:
	;
	v2284 = v2195<<(uint(int32(2))%32) + v22 + int32(4)
	v2288 = v2195
	goto L431
L425:
	;
	v2247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))))
	if base.Ui32(v2247) <= base.Ui32(v2245) {
		goto L424
	} else {
		goto L426
	}
L426:
	;
	v2254 = v2245<<(uint(int32(2))%32) + int32(8)
	v2256 = v2245
	goto L427
L427:
	;
	v2263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854+v2254)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2254+v22)), 0, 4))) = v2263
	v2268 = v2256 + int32(1)
	v2269 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 2))))
	if base.Ui32(v2268) < base.Ui32(v2269) {
		v2254 = v2254 + int32(4)
		v2256 = v2268
		goto L427
	} else {
		goto L429
	}
L428:
	;
	goto L424
L429:
	;
	goto L428
L430:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v2304)
	goto L384
L431:
	;
	v2292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2284)), 0, 4)))
	if v2292 != 0 {
		v2304 = v2288
		goto L430
	} else {
		goto L433
	}
L432:
	;
	v2304 = int32(0)
	goto L430
L433:
	;
	if base.B2i32(v2288 < int32(2)) == int32(0) {
		v2284 = v2284 - int32(4)
		v2288 = v2288 - int32(1)
		goto L431
	} else {
		goto L434
	}
L434:
	;
	goto L432
L435:
	;
	v2343 = int32(-98)
	if v454 == int32(0) {
		v2368 = v2343
		goto L439
	} else {
		goto L440
	}
L436:
	;
	v2373 = v2338
	goto L437
L437:
	;
	if v22 != 0 {
		goto L453
	} else {
		goto L454
	}
L438:
	;
	v2373 = v2372
	goto L437
L439:
	;
	v2372 = v2368
	goto L438
L440:
	;
	if v22 == int32(0) {
		v2368 = v2343
		goto L439
	} else {
		goto L441
	}
L441:
	;
	if v1857 == int32(0) {
		v2368 = v2343
		goto L439
	} else {
		goto L442
	}
L442:
	;
	v2350 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 2))))
	if v22 == v1857 {
		goto L443
	} else {
		goto L444
	}
L443:
	;
	if base.Ui32(int32(512)) < base.Ui32(v2350) {
		v2368 = v2343
		goto L439
	} else {
		goto L451
	}
L444:
	;
	if base.Ui32(int32(512)) < base.Ui32(v2350) {
		goto L443
	} else {
		goto L445
	}
L445:
	;
	v2355 = F_sp_div_2(m, v454, v22, int32(0), v1857)
	mBase = m.M
	if v2355 != 0 {
		v2368 = v2355
		goto L439
	} else {
		goto L446
	}
L446:
	;
	v2356 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1857)), 0, 2))))
	if v2356 == int32(0) {
		goto L447
	} else {
		goto L448
	}
L447:
	;
	v2372 = int32(0)
	goto L438
L448:
	;
	goto L449
L449:
	;
	v2361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1857)), 4, 1))))
	v2362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))))
	if v2361 == v2362 {
		v2368 = int32(0)
		goto L439
	} else {
		goto L450
	}
L450:
	;
	v2364 = F_sp_add(m, v1857, v22, v1857)
	mBase = m.M
	v2372 = v2364
	goto L438
L451:
	;
	v2367 = F__sp_mod(m, v454, v22, v1857)
	mBase = m.M
	v2368 = v2367
	goto L439
L452:
	;
	v2458 = v2373
	goto L342
L453:
	;
	v2377 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))))
	v2379 = v2377 << (uint(int32(2)) % 32)
	v2380 = base.AtomicFence(m)
	v2382 = v22 + int32(8)
	if v2382&int32(3) == int32(0) {
		v2425 = v2379
		v2426 = v2382
		goto L457
	} else {
		goto L458
	}
L454:
	;
	goto L455
L455:
	;
	goto L452
L456:
	;
	v2449 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v2449)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v2449
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v2449)
	goto L455
L457:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2425) {
		goto L469
	} else {
		goto L470
	}
L458:
	;
	if v2377 == int32(0) {
		goto L456
	} else {
		goto L459
	}
L459:
	;
	v2389 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 1))) = uint8(v2389)
	v2392 = v22 + int32(9)
	if v2392&int32(3) == v2389 {
		goto L460
	} else {
		goto L461
	}
L460:
	;
	v2425 = v2379 - int32(1)
	v2426 = v2392
	goto L457
L461:
	;
	goto L462
L462:
	;
	v2399 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 9, 1))) = uint8(v2399)
	v2402 = v22 + int32(10)
	if v2402&int32(3) == v2399 {
		goto L463
	} else {
		goto L464
	}
L463:
	;
	v2425 = v2379 - int32(2)
	v2426 = v2402
	goto L457
L464:
	;
	goto L465
L465:
	;
	v2409 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 10, 1))) = uint8(v2409)
	v2412 = v22 + int32(11)
	if v2412&int32(3) == v2409 {
		goto L466
	} else {
		goto L467
	}
L466:
	;
	v2425 = v2379 - int32(3)
	v2426 = v2412
	goto L457
L467:
	;
	goto L468
L468:
	;
	v2419 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 11, 1))) = uint8(v2419)
	v2425 = v2379 - int32(4)
	v2426 = v22 + int32(12)
	goto L457
L469:
	;
	v2430 = v2425 & int32(-4)
	if v2430 != 0 {
		goto L472
	} else {
		goto L473
	}
L470:
	;
	v2436 = v2425
	v2437 = v2426
	goto L471
L471:
	;
	if v2436 == int32(0) {
		goto L475
	} else {
		goto L476
	}
L472:
	;
	base.MemoryFill(m, v2426, int32(0), v2430)
	goto L474
L473:
	;
	goto L474
L474:
	;
	v2436 = v2425 & int32(3)
	v2437 = v2426 + v2430
	goto L471
L475:
	;
	v2445 = base.AtomicFence(m)
	goto L456
L476:
	;
	if v2436 == int32(0) {
		goto L475
	} else {
		goto L477
	}
L477:
	;
	base.MemoryFill(m, v2437, int32(0), v2436)
	goto L475
L478:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16)), 16488, 4))) = int32(1)
	v3032 = int32(0)
	goto L1
L479:
	;
	v2469 = v2462
	goto L2
L480:
	;
	v2491 = l16 + int32(2060)
	if v2491 != 0 {
		goto L488
	} else {
		goto L489
	}
L481:
	;
	v2471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16)), 0, 2))))
	if v2471 == int32(0) {
		goto L484
	} else {
		goto L485
	}
L482:
	;
	goto L483
L483:
	;
	goto L480
L484:
	;
	v2483 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16)), 0, 2))) = uint16(v2483)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16)), 8, 4))) = v2483
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l16)), 4, 1))) = uint8(v2483)
	goto L483
L485:
	;
	v2475 = v2471 << (uint(int32(2)) % 32)
	if v2475 == int32(0) {
		goto L484
	} else {
		goto L486
	}
L486:
	;
	base.MemoryFill(m, l16+int32(8), int32(0), v2475)
	goto L484
L487:
	;
	v2513 = l16 + int32(4120)
	if v2513 != 0 {
		goto L495
	} else {
		goto L496
	}
L488:
	;
	v2493 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2491)), 0, 2))))
	if v2493 == int32(0) {
		goto L491
	} else {
		goto L492
	}
L489:
	;
	goto L490
L490:
	;
	goto L487
L491:
	;
	v2505 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2491)), 0, 2))) = uint16(v2505)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2491)), 8, 4))) = v2505
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2491)), 4, 1))) = uint8(v2505)
	goto L490
L492:
	;
	v2497 = v2493 << (uint(int32(2)) % 32)
	if v2497 == int32(0) {
		goto L491
	} else {
		goto L493
	}
L493:
	;
	base.MemoryFill(m, l16+int32(2068), int32(0), v2497)
	goto L491
L494:
	;
	v2599 = l16 + int32(6180)
	if v2599 != 0 {
		goto L521
	} else {
		goto L522
	}
L495:
	;
	v2517 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 2, 2))))
	v2519 = v2517 << (uint(int32(2)) % 32)
	v2520 = base.AtomicFence(m)
	v2522 = l16 + int32(4128)
	if v2522&int32(3) == int32(0) {
		v2565 = v2519
		v2566 = v2522
		goto L499
	} else {
		goto L500
	}
L496:
	;
	goto L497
L497:
	;
	goto L494
L498:
	;
	v2589 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 0, 2))) = uint16(v2589)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 8, 4))) = v2589
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 4, 1))) = uint8(v2589)
	goto L497
L499:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2565) {
		goto L511
	} else {
		goto L512
	}
L500:
	;
	if v2517 == int32(0) {
		goto L498
	} else {
		goto L501
	}
L501:
	;
	v2529 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 8, 1))) = uint8(v2529)
	v2532 = l16 + int32(4129)
	if v2532&int32(3) == v2529 {
		goto L502
	} else {
		goto L503
	}
L502:
	;
	v2565 = v2519 - int32(1)
	v2566 = v2532
	goto L499
L503:
	;
	goto L504
L504:
	;
	v2539 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 9, 1))) = uint8(v2539)
	v2542 = l16 + int32(4130)
	if v2542&int32(3) == v2539 {
		goto L505
	} else {
		goto L506
	}
L505:
	;
	v2565 = v2519 - int32(2)
	v2566 = v2542
	goto L499
L506:
	;
	goto L507
L507:
	;
	v2549 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 10, 1))) = uint8(v2549)
	v2552 = l16 + int32(4131)
	if v2552&int32(3) == v2549 {
		goto L508
	} else {
		goto L509
	}
L508:
	;
	v2565 = v2519 - int32(3)
	v2566 = v2552
	goto L499
L509:
	;
	goto L510
L510:
	;
	v2559 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2513)), 11, 1))) = uint8(v2559)
	v2565 = v2519 - int32(4)
	v2566 = l16 + int32(4132)
	goto L499
L511:
	;
	v2570 = v2565 & int32(-4)
	if v2570 != 0 {
		goto L514
	} else {
		goto L515
	}
L512:
	;
	v2576 = v2565
	v2577 = v2566
	goto L513
L513:
	;
	if v2576 == int32(0) {
		goto L517
	} else {
		goto L518
	}
L514:
	;
	base.MemoryFill(m, v2566, int32(0), v2570)
	goto L516
L515:
	;
	goto L516
L516:
	;
	v2576 = v2565 & int32(3)
	v2577 = v2566 + v2570
	goto L513
L517:
	;
	v2585 = base.AtomicFence(m)
	goto L498
L518:
	;
	if v2576 == int32(0) {
		goto L517
	} else {
		goto L519
	}
L519:
	;
	base.MemoryFill(m, v2577, int32(0), v2576)
	goto L517
L520:
	;
	v2685 = l16 + int32(8240)
	if v2685 != 0 {
		goto L547
	} else {
		goto L548
	}
L521:
	;
	v2603 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2599)), 2, 2))))
	v2605 = v2603 << (uint(int32(2)) % 32)
	v2606 = base.AtomicFence(m)
	v2608 = l16 + int32(6188)
	if v2608&int32(3) == int32(0) {
		v2651 = v2605
		v2652 = v2608
		goto L525
	} else {
		goto L526
	}
L522:
	;
	goto L523
L523:
	;
	goto L520
L524:
	;
	v2675 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2599)), 0, 2))) = uint16(v2675)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2599)), 8, 4))) = v2675
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2599)), 4, 1))) = uint8(v2675)
	goto L523
L525:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2651) {
		goto L537
	} else {
		goto L538
	}
L526:
	;
	if v2603 == int32(0) {
		goto L524
	} else {
		goto L527
	}
L527:
	;
	v2615 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2599)), 8, 1))) = uint8(v2615)
	v2618 = l16 + int32(6189)
	if v2618&int32(3) == v2615 {
		goto L528
	} else {
		goto L529
	}
L528:
	;
	v2651 = v2605 - int32(1)
	v2652 = v2618
	goto L525
L529:
	;
	goto L530
L530:
	;
	v2625 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2599)), 9, 1))) = uint8(v2625)
	v2628 = l16 + int32(6190)
	if v2628&int32(3) == v2625 {
		goto L531
	} else {
		goto L532
	}
L531:
	;
	v2651 = v2605 - int32(2)
	v2652 = v2628
	goto L525
L532:
	;
	goto L533
L533:
	;
	v2635 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2599)), 10, 1))) = uint8(v2635)
	v2638 = l16 + int32(6191)
	if v2638&int32(3) == v2635 {
		goto L534
	} else {
		goto L535
	}
L534:
	;
	v2651 = v2605 - int32(3)
	v2652 = v2638
	goto L525
L535:
	;
	goto L536
L536:
	;
	v2645 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2599)), 11, 1))) = uint8(v2645)
	v2651 = v2605 - int32(4)
	v2652 = l16 + int32(6192)
	goto L525
L537:
	;
	v2656 = v2651 & int32(-4)
	if v2656 != 0 {
		goto L540
	} else {
		goto L541
	}
L538:
	;
	v2662 = v2651
	v2663 = v2652
	goto L539
L539:
	;
	if v2662 == int32(0) {
		goto L543
	} else {
		goto L544
	}
L540:
	;
	base.MemoryFill(m, v2652, int32(0), v2656)
	goto L542
L541:
	;
	goto L542
L542:
	;
	v2662 = v2651 & int32(3)
	v2663 = v2652 + v2656
	goto L539
L543:
	;
	v2671 = base.AtomicFence(m)
	goto L524
L544:
	;
	if v2662 == int32(0) {
		goto L543
	} else {
		goto L545
	}
L545:
	;
	base.MemoryFill(m, v2663, int32(0), v2662)
	goto L543
L546:
	;
	v2771 = l16 + int32(14420)
	if v2771 != 0 {
		goto L573
	} else {
		goto L574
	}
L547:
	;
	v2689 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2685)), 2, 2))))
	v2691 = v2689 << (uint(int32(2)) % 32)
	v2692 = base.AtomicFence(m)
	v2694 = l16 + int32(8248)
	if v2694&int32(3) == int32(0) {
		v2737 = v2691
		v2738 = v2694
		goto L551
	} else {
		goto L552
	}
L548:
	;
	goto L549
L549:
	;
	goto L546
L550:
	;
	v2761 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2685)), 0, 2))) = uint16(v2761)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2685)), 8, 4))) = v2761
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2685)), 4, 1))) = uint8(v2761)
	goto L549
L551:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2737) {
		goto L563
	} else {
		goto L564
	}
L552:
	;
	if v2689 == int32(0) {
		goto L550
	} else {
		goto L553
	}
L553:
	;
	v2701 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2685)), 8, 1))) = uint8(v2701)
	v2704 = l16 + int32(8249)
	if v2704&int32(3) == v2701 {
		goto L554
	} else {
		goto L555
	}
L554:
	;
	v2737 = v2691 - int32(1)
	v2738 = v2704
	goto L551
L555:
	;
	goto L556
L556:
	;
	v2711 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2685)), 9, 1))) = uint8(v2711)
	v2714 = l16 + int32(8250)
	if v2714&int32(3) == v2711 {
		goto L557
	} else {
		goto L558
	}
L557:
	;
	v2737 = v2691 - int32(2)
	v2738 = v2714
	goto L551
L558:
	;
	goto L559
L559:
	;
	v2721 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2685)), 10, 1))) = uint8(v2721)
	v2724 = l16 + int32(8251)
	if v2724&int32(3) == v2721 {
		goto L560
	} else {
		goto L561
	}
L560:
	;
	v2737 = v2691 - int32(3)
	v2738 = v2724
	goto L551
L561:
	;
	goto L562
L562:
	;
	v2731 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2685)), 11, 1))) = uint8(v2731)
	v2737 = v2691 - int32(4)
	v2738 = l16 + int32(8252)
	goto L551
L563:
	;
	v2742 = v2737 & int32(-4)
	if v2742 != 0 {
		goto L566
	} else {
		goto L567
	}
L564:
	;
	v2748 = v2737
	v2749 = v2738
	goto L565
L565:
	;
	if v2748 == int32(0) {
		goto L569
	} else {
		goto L570
	}
L566:
	;
	base.MemoryFill(m, v2738, int32(0), v2742)
	goto L568
L567:
	;
	goto L568
L568:
	;
	v2748 = v2737 & int32(3)
	v2749 = v2738 + v2742
	goto L565
L569:
	;
	v2757 = base.AtomicFence(m)
	goto L550
L570:
	;
	if v2748 == int32(0) {
		goto L569
	} else {
		goto L571
	}
L571:
	;
	base.MemoryFill(m, v2749, int32(0), v2748)
	goto L569
L572:
	;
	v2857 = l16 + int32(10300)
	if v2857 != 0 {
		goto L599
	} else {
		goto L600
	}
L573:
	;
	v2775 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 2, 2))))
	v2777 = v2775 << (uint(int32(2)) % 32)
	v2778 = base.AtomicFence(m)
	v2780 = l16 + int32(14428)
	if v2780&int32(3) == int32(0) {
		v2823 = v2777
		v2824 = v2780
		goto L577
	} else {
		goto L578
	}
L574:
	;
	goto L575
L575:
	;
	goto L572
L576:
	;
	v2847 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 0, 2))) = uint16(v2847)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 8, 4))) = v2847
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 4, 1))) = uint8(v2847)
	goto L575
L577:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2823) {
		goto L589
	} else {
		goto L590
	}
L578:
	;
	if v2775 == int32(0) {
		goto L576
	} else {
		goto L579
	}
L579:
	;
	v2787 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 8, 1))) = uint8(v2787)
	v2790 = l16 + int32(14429)
	if v2790&int32(3) == v2787 {
		goto L580
	} else {
		goto L581
	}
L580:
	;
	v2823 = v2777 - int32(1)
	v2824 = v2790
	goto L577
L581:
	;
	goto L582
L582:
	;
	v2797 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 9, 1))) = uint8(v2797)
	v2800 = l16 + int32(14430)
	if v2800&int32(3) == v2797 {
		goto L583
	} else {
		goto L584
	}
L583:
	;
	v2823 = v2777 - int32(2)
	v2824 = v2800
	goto L577
L584:
	;
	goto L585
L585:
	;
	v2807 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 10, 1))) = uint8(v2807)
	v2810 = l16 + int32(14431)
	if v2810&int32(3) == v2807 {
		goto L586
	} else {
		goto L587
	}
L586:
	;
	v2823 = v2777 - int32(3)
	v2824 = v2810
	goto L577
L587:
	;
	goto L588
L588:
	;
	v2817 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2771)), 11, 1))) = uint8(v2817)
	v2823 = v2777 - int32(4)
	v2824 = l16 + int32(14432)
	goto L577
L589:
	;
	v2828 = v2823 & int32(-4)
	if v2828 != 0 {
		goto L592
	} else {
		goto L593
	}
L590:
	;
	v2834 = v2823
	v2835 = v2824
	goto L591
L591:
	;
	if v2834 == int32(0) {
		goto L595
	} else {
		goto L596
	}
L592:
	;
	base.MemoryFill(m, v2824, int32(0), v2828)
	goto L594
L593:
	;
	goto L594
L594:
	;
	v2834 = v2823 & int32(3)
	v2835 = v2824 + v2828
	goto L591
L595:
	;
	v2843 = base.AtomicFence(m)
	goto L576
L596:
	;
	if v2834 == int32(0) {
		goto L595
	} else {
		goto L597
	}
L597:
	;
	base.MemoryFill(m, v2835, int32(0), v2834)
	goto L595
L598:
	;
	v2943 = l16 + int32(12360)
	if v2943 != 0 {
		goto L625
	} else {
		goto L626
	}
L599:
	;
	v2861 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2857)), 2, 2))))
	v2863 = v2861 << (uint(int32(2)) % 32)
	v2864 = base.AtomicFence(m)
	v2866 = l16 + int32(10308)
	if v2866&int32(3) == int32(0) {
		v2909 = v2863
		v2910 = v2866
		goto L603
	} else {
		goto L604
	}
L600:
	;
	goto L601
L601:
	;
	goto L598
L602:
	;
	v2933 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2857)), 0, 2))) = uint16(v2933)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2857)), 8, 4))) = v2933
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2857)), 4, 1))) = uint8(v2933)
	goto L601
L603:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2909) {
		goto L615
	} else {
		goto L616
	}
L604:
	;
	if v2861 == int32(0) {
		goto L602
	} else {
		goto L605
	}
L605:
	;
	v2873 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2857)), 8, 1))) = uint8(v2873)
	v2876 = l16 + int32(10309)
	if v2876&int32(3) == v2873 {
		goto L606
	} else {
		goto L607
	}
L606:
	;
	v2909 = v2863 - int32(1)
	v2910 = v2876
	goto L603
L607:
	;
	goto L608
L608:
	;
	v2883 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2857)), 9, 1))) = uint8(v2883)
	v2886 = l16 + int32(10310)
	if v2886&int32(3) == v2883 {
		goto L609
	} else {
		goto L610
	}
L609:
	;
	v2909 = v2863 - int32(2)
	v2910 = v2886
	goto L603
L610:
	;
	goto L611
L611:
	;
	v2893 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2857)), 10, 1))) = uint8(v2893)
	v2896 = l16 + int32(10311)
	if v2896&int32(3) == v2893 {
		goto L612
	} else {
		goto L613
	}
L612:
	;
	v2909 = v2863 - int32(3)
	v2910 = v2896
	goto L603
L613:
	;
	goto L614
L614:
	;
	v2903 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2857)), 11, 1))) = uint8(v2903)
	v2909 = v2863 - int32(4)
	v2910 = l16 + int32(10312)
	goto L603
L615:
	;
	v2914 = v2909 & int32(-4)
	if v2914 != 0 {
		goto L618
	} else {
		goto L619
	}
L616:
	;
	v2920 = v2909
	v2921 = v2910
	goto L617
L617:
	;
	if v2920 == int32(0) {
		goto L621
	} else {
		goto L622
	}
L618:
	;
	base.MemoryFill(m, v2910, int32(0), v2914)
	goto L620
L619:
	;
	goto L620
L620:
	;
	v2920 = v2909 & int32(3)
	v2921 = v2910 + v2914
	goto L617
L621:
	;
	v2929 = base.AtomicFence(m)
	goto L602
L622:
	;
	if v2920 == int32(0) {
		goto L621
	} else {
		goto L623
	}
L623:
	;
	base.MemoryFill(m, v2921, int32(0), v2920)
	goto L621
L624:
	;
	v3032 = v2469
	goto L1
L625:
	;
	v2947 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2943)), 2, 2))))
	v2949 = v2947 << (uint(int32(2)) % 32)
	v2950 = base.AtomicFence(m)
	v2952 = l16 + int32(12368)
	if v2952&int32(3) == int32(0) {
		v2995 = v2949
		v2996 = v2952
		goto L629
	} else {
		goto L630
	}
L626:
	;
	goto L627
L627:
	;
	goto L624
L628:
	;
	v3019 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2943)), 0, 2))) = uint16(v3019)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2943)), 8, 4))) = v3019
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2943)), 4, 1))) = uint8(v3019)
	goto L627
L629:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2995) {
		goto L641
	} else {
		goto L642
	}
L630:
	;
	if v2947 == int32(0) {
		goto L628
	} else {
		goto L631
	}
L631:
	;
	v2959 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2943)), 8, 1))) = uint8(v2959)
	v2962 = l16 + int32(12369)
	if v2962&int32(3) == v2959 {
		goto L632
	} else {
		goto L633
	}
L632:
	;
	v2995 = v2949 - int32(1)
	v2996 = v2962
	goto L629
L633:
	;
	goto L634
L634:
	;
	v2969 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2943)), 9, 1))) = uint8(v2969)
	v2972 = l16 + int32(12370)
	if v2972&int32(3) == v2969 {
		goto L635
	} else {
		goto L636
	}
L635:
	;
	v2995 = v2949 - int32(2)
	v2996 = v2972
	goto L629
L636:
	;
	goto L637
L637:
	;
	v2979 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2943)), 10, 1))) = uint8(v2979)
	v2982 = l16 + int32(12371)
	if v2982&int32(3) == v2979 {
		goto L638
	} else {
		goto L639
	}
L638:
	;
	v2995 = v2949 - int32(3)
	v2996 = v2982
	goto L629
L639:
	;
	goto L640
L640:
	;
	v2989 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2943)), 11, 1))) = uint8(v2989)
	v2995 = v2949 - int32(4)
	v2996 = l16 + int32(12372)
	goto L629
L641:
	;
	v3000 = v2995 & int32(-4)
	if v3000 != 0 {
		goto L644
	} else {
		goto L645
	}
L642:
	;
	v3006 = v2995
	v3007 = v2996
	goto L643
L643:
	;
	if v3006 == int32(0) {
		goto L647
	} else {
		goto L648
	}
L644:
	;
	base.MemoryFill(m, v2996, int32(0), v3000)
	goto L646
L645:
	;
	goto L646
L646:
	;
	v3006 = v2995 & int32(3)
	v3007 = v2996 + v3000
	goto L643
L647:
	;
	v3015 = base.AtomicFence(m)
	goto L628
L648:
	;
	if v3006 == int32(0) {
		goto L647
	} else {
		goto L649
	}
L649:
	;
	base.MemoryFill(m, v3007, int32(0), v3006)
	goto L647
}
func F_wc_RsaPublicKeyDecode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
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
	var v269 int32
	_ = v269
	var v273 int64
	_ = v273
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v306 int64
	_ = v306
	var v307 int64
	_ = v307
	var v309 int64
	_ = v309
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int64
	_ = v316
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v340 int32
	_ = v340
	var v347 int32
	_ = v347
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v487 int64
	_ = v487
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v520 int64
	_ = v520
	var v521 int64
	_ = v521
	var v523 int64
	_ = v523
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int64
	_ = v530
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v554 int32
	_ = v554
	var v561 int32
	_ = v561
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v583 int32
	_ = v583
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v605 int32
	_ = v605
	var v614 int32
	_ = v614
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v5
	if l2 == v5 {
		v614 = int32(-173)
	} else {
		v24 = v10 + int32(12)
		v26 = v10 + int32(4)
		v28 = v10 + int32(8)
		v29 = int32(0)
		v34 = m.G0
		v36 = v34 - int32(272)
		m.G0 = v36
		v38 = int32(-173)
		if l1 == v29 {
			v121 = v38
		} else {
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v44 = int32(0)
			base.MemoryFill(m, v36+int32(16), v44, int32(252))
			if l0 == v44 {
				v121 = v38
			} else {
				v54 = F_GetASN_Items(m, int32(15940680), v36+int32(184), int32(3), int32(0), l0, l1, l3)
				mBase = m.M
				if v54 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v41
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 4))) = int32(2)
					v63 = F_GetASN_Items(m, int32(15940656), v36+int32(16), int32(9), int32(1), l0, l1, l3)
					mBase = m.M
					v64 = v63
				} else {
					v64 = v29
				}
				v65 = int32(2025223203)
				if v64 != 0 {
					v75 = v64
					v76 = v65
					if v64 != 0 {
						v98 = v75
						if v98 != 0 {
							v121 = v98
						} else {
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 224, 4)))
							if base.Ui32(int32(5)) < base.Ui32(v99) {
								if v24 != 0 {
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
								} else {
								}
								if v26 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
								} else {
								}
								if v28 != 0 {
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
								} else {
								}
								v115 = int32(0)
								if v10 == v115 {
									v121 = v115
								} else {
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
									v121 = v115
								}
							} else {
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if base.Ui32(l3) <= base.Ui32(v102) {
									if v24 != 0 {
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
									} else {
									}
									if v26 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
									} else {
									}
									if v28 != 0 {
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
									} else {
									}
									v115 = int32(0)
									if v10 == v115 {
										v121 = v115
									} else {
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
										v121 = v115
									}
								} else {
									v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v102)), 0, 1))))
									if v105 != int32(2) {
										if v24 != 0 {
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
										} else {
										}
										if v26 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
										} else {
										}
										if v28 != 0 {
											v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
										} else {
										}
										v115 = int32(0)
										if v10 == v115 {
											v121 = v115
										} else {
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
											v121 = v115
										}
									} else {
										v121 = int32(-143)
									}
								}
							}
						}
					} else {
						v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 153, 1))))
						if v77 == int32(0) {
							v98 = v75
							if v98 != 0 {
								v121 = v98
							} else {
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 224, 4)))
								if base.Ui32(int32(5)) < base.Ui32(v99) {
									if v24 != 0 {
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
									} else {
									}
									if v26 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
									} else {
									}
									if v28 != 0 {
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
									} else {
									}
									v115 = int32(0)
									if v10 == v115 {
										v121 = v115
									} else {
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
										v121 = v115
									}
								} else {
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if base.Ui32(l3) <= base.Ui32(v102) {
										if v24 != 0 {
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
										} else {
										}
										if v26 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
										} else {
										}
										if v28 != 0 {
											v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
										} else {
										}
										v115 = int32(0)
										if v10 == v115 {
											v121 = v115
										} else {
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
											v121 = v115
										}
									} else {
										v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v102)), 0, 1))))
										if v105 != int32(2) {
											if v24 != 0 {
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
											} else {
											}
											if v26 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
											} else {
											}
											if v28 != 0 {
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
											} else {
											}
											v115 = int32(0)
											if v10 == v115 {
												v121 = v115
											} else {
												v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
												v121 = v115
											}
										} else {
											v121 = int32(-143)
										}
									}
								}
							}
						} else {
							v80 = int32(-140)
							if v76 != int32(2025223208) {
								v121 = v80
							} else {
								v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 125, 1))))
								if v83 != 0 {
									v121 = v80
								} else {
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 128, 4)))
									v85 = l0 + v84
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 136, 4)))
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 132, 4)))
									v96 = F_DecodeRsaPssParams(m, v85, v86+(v87-v85), v36+int32(12), v36+int32(8), v36+int32(4))
									mBase = m.M
									v98 = v96
									if v98 != 0 {
										v121 = v98
									} else {
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 224, 4)))
										if base.Ui32(int32(5)) < base.Ui32(v99) {
											if v24 != 0 {
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
											} else {
											}
											if v26 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
											} else {
											}
											if v28 != 0 {
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
											} else {
											}
											v115 = int32(0)
											if v10 == v115 {
												v121 = v115
											} else {
												v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
												v121 = v115
											}
										} else {
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if base.Ui32(l3) <= base.Ui32(v102) {
												if v24 != 0 {
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
												} else {
												}
												if v26 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
												} else {
												}
												if v28 != 0 {
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
												} else {
												}
												v115 = int32(0)
												if v10 == v115 {
													v121 = v115
												} else {
													v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
													v121 = v115
												}
											} else {
												v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v102)), 0, 1))))
												if v105 != int32(2) {
													if v24 != 0 {
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
													} else {
													}
													if v26 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
													} else {
													}
													if v28 != 0 {
														v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
													} else {
													}
													v115 = int32(0)
													if v10 == v115 {
														v121 = v115
													} else {
														v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
														v121 = v115
													}
												} else {
													v121 = int32(-143)
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 97, 1))))
					if v66 == int32(0) {
						v75 = v64
						v76 = v65
						if v64 != 0 {
							v98 = v75
							if v98 != 0 {
								v121 = v98
							} else {
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 224, 4)))
								if base.Ui32(int32(5)) < base.Ui32(v99) {
									if v24 != 0 {
										v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
									} else {
									}
									if v26 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
									} else {
									}
									if v28 != 0 {
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
									} else {
									}
									v115 = int32(0)
									if v10 == v115 {
										v121 = v115
									} else {
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
										v121 = v115
									}
								} else {
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if base.Ui32(l3) <= base.Ui32(v102) {
										if v24 != 0 {
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
										} else {
										}
										if v26 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
										} else {
										}
										if v28 != 0 {
											v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
										} else {
										}
										v115 = int32(0)
										if v10 == v115 {
											v121 = v115
										} else {
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
											v121 = v115
										}
									} else {
										v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v102)), 0, 1))))
										if v105 != int32(2) {
											if v24 != 0 {
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
											} else {
											}
											if v26 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
											} else {
											}
											if v28 != 0 {
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
											} else {
											}
											v115 = int32(0)
											if v10 == v115 {
												v121 = v115
											} else {
												v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
												v121 = v115
											}
										} else {
											v121 = int32(-143)
										}
									}
								}
							}
						} else {
							v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 153, 1))))
							if v77 == int32(0) {
								v98 = v75
								if v98 != 0 {
									v121 = v98
								} else {
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 224, 4)))
									if base.Ui32(int32(5)) < base.Ui32(v99) {
										if v24 != 0 {
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
										} else {
										}
										if v26 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
										} else {
										}
										if v28 != 0 {
											v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
										} else {
										}
										v115 = int32(0)
										if v10 == v115 {
											v121 = v115
										} else {
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
											v121 = v115
										}
									} else {
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if base.Ui32(l3) <= base.Ui32(v102) {
											if v24 != 0 {
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
											} else {
											}
											if v26 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
											} else {
											}
											if v28 != 0 {
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
											} else {
											}
											v115 = int32(0)
											if v10 == v115 {
												v121 = v115
											} else {
												v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
												v121 = v115
											}
										} else {
											v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v102)), 0, 1))))
											if v105 != int32(2) {
												if v24 != 0 {
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
												} else {
												}
												if v26 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
												} else {
												}
												if v28 != 0 {
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
												} else {
												}
												v115 = int32(0)
												if v10 == v115 {
													v121 = v115
												} else {
													v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
													v121 = v115
												}
											} else {
												v121 = int32(-143)
											}
										}
									}
								}
							} else {
								v80 = int32(-140)
								if v76 != int32(2025223208) {
									v121 = v80
								} else {
									v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 125, 1))))
									if v83 != 0 {
										v121 = v80
									} else {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 128, 4)))
										v85 = l0 + v84
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 136, 4)))
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 132, 4)))
										v96 = F_DecodeRsaPssParams(m, v85, v86+(v87-v85), v36+int32(12), v36+int32(8), v36+int32(4))
										mBase = m.M
										v98 = v96
										if v98 != 0 {
											v121 = v98
										} else {
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 224, 4)))
											if base.Ui32(int32(5)) < base.Ui32(v99) {
												if v24 != 0 {
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
												} else {
												}
												if v26 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
												} else {
												}
												if v28 != 0 {
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
												} else {
												}
												v115 = int32(0)
												if v10 == v115 {
													v121 = v115
												} else {
													v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
													v121 = v115
												}
											} else {
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												if base.Ui32(l3) <= base.Ui32(v102) {
													if v24 != 0 {
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
													} else {
													}
													if v26 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
													} else {
													}
													if v28 != 0 {
														v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
													} else {
													}
													v115 = int32(0)
													if v10 == v115 {
														v121 = v115
													} else {
														v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
														v121 = v115
													}
												} else {
													v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v102)), 0, 1))))
													if v105 != int32(2) {
														if v24 != 0 {
															v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
														} else {
														}
														if v26 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
														} else {
														}
														if v28 != 0 {
															v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
														} else {
														}
														v115 = int32(0)
														if v10 == v115 {
															v121 = v115
														} else {
															v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
															v121 = v115
														}
													} else {
														v121 = int32(-143)
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 92, 4)))
						switch v71 - int32(2025223203) {
						case 0, 5:
							v75 = int32(0)
							v76 = v71
							if v64 != 0 {
								v98 = v75
								if v98 != 0 {
									v121 = v98
								} else {
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 224, 4)))
									if base.Ui32(int32(5)) < base.Ui32(v99) {
										if v24 != 0 {
											v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
										} else {
										}
										if v26 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
										} else {
										}
										if v28 != 0 {
											v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
										} else {
										}
										v115 = int32(0)
										if v10 == v115 {
											v121 = v115
										} else {
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
											v121 = v115
										}
									} else {
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if base.Ui32(l3) <= base.Ui32(v102) {
											if v24 != 0 {
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
											} else {
											}
											if v26 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
											} else {
											}
											if v28 != 0 {
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
											} else {
											}
											v115 = int32(0)
											if v10 == v115 {
												v121 = v115
											} else {
												v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
												v121 = v115
											}
										} else {
											v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v102)), 0, 1))))
											if v105 != int32(2) {
												if v24 != 0 {
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
												} else {
												}
												if v26 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
												} else {
												}
												if v28 != 0 {
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
												} else {
												}
												v115 = int32(0)
												if v10 == v115 {
													v121 = v115
												} else {
													v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
													v121 = v115
												}
											} else {
												v121 = int32(-143)
											}
										}
									}
								}
							} else {
								v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 153, 1))))
								if v77 == int32(0) {
									v98 = v75
									if v98 != 0 {
										v121 = v98
									} else {
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 224, 4)))
										if base.Ui32(int32(5)) < base.Ui32(v99) {
											if v24 != 0 {
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
											} else {
											}
											if v26 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
											} else {
											}
											if v28 != 0 {
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
											} else {
											}
											v115 = int32(0)
											if v10 == v115 {
												v121 = v115
											} else {
												v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
												v121 = v115
											}
										} else {
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if base.Ui32(l3) <= base.Ui32(v102) {
												if v24 != 0 {
													v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
												} else {
												}
												if v26 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
												} else {
												}
												if v28 != 0 {
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
												} else {
												}
												v115 = int32(0)
												if v10 == v115 {
													v121 = v115
												} else {
													v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
													v121 = v115
												}
											} else {
												v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v102)), 0, 1))))
												if v105 != int32(2) {
													if v24 != 0 {
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
													} else {
													}
													if v26 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
													} else {
													}
													if v28 != 0 {
														v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
													} else {
													}
													v115 = int32(0)
													if v10 == v115 {
														v121 = v115
													} else {
														v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
														v121 = v115
													}
												} else {
													v121 = int32(-143)
												}
											}
										}
									}
								} else {
									v80 = int32(-140)
									if v76 != int32(2025223208) {
										v121 = v80
									} else {
										v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 125, 1))))
										if v83 != 0 {
											v121 = v80
										} else {
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 128, 4)))
											v85 = l0 + v84
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 136, 4)))
											v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 132, 4)))
											v96 = F_DecodeRsaPssParams(m, v85, v86+(v87-v85), v36+int32(12), v36+int32(8), v36+int32(4))
											mBase = m.M
											v98 = v96
											if v98 != 0 {
												v121 = v98
											} else {
												v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 224, 4)))
												if base.Ui32(int32(5)) < base.Ui32(v99) {
													if v24 != 0 {
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
													} else {
													}
													if v26 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
													} else {
													}
													if v28 != 0 {
														v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
													} else {
													}
													v115 = int32(0)
													if v10 == v115 {
														v121 = v115
													} else {
														v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
														v121 = v115
													}
												} else {
													v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													if base.Ui32(l3) <= base.Ui32(v102) {
														if v24 != 0 {
															v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
														} else {
														}
														if v26 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
														} else {
														}
														if v28 != 0 {
															v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
														} else {
														}
														v115 = int32(0)
														if v10 == v115 {
															v121 = v115
														} else {
															v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
															v121 = v115
														}
													} else {
														v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v102)), 0, 1))))
														if v105 != int32(2) {
															if v24 != 0 {
																v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 220, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v110
															} else {
															}
															if v26 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v99
															} else {
															}
															if v28 != 0 {
																v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 248, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v113
															} else {
															}
															v115 = int32(0)
															if v10 == v115 {
																v121 = v115
															} else {
																v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 252, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v118
																v121 = v115
															}
														} else {
															v121 = int32(-143)
														}
													}
												}
											}
										}
									}
								}
							}
						default:
							v121 = int32(-140)
						}
					}
				}
			}
		}
		m.G0 = v36 + int32(272)
		if v121 != 0 {
			v614 = v121
		} else {
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			if v128 == int32(0) {
				v614 = int32(-173)
			} else {
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
				if v133 == int32(0) {
					v614 = int32(-173)
				} else {
					v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
					v138 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16488, 4))) = v138
					if l2 == v138 {
						v152 = int32(-98)
					} else {
						v143 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v143)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v143
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v143)
						v149 = int32(513)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))) = uint16(v149)
						v152 = v143
					}
					if v152 != 0 {
						v614 = int32(-110)
					} else {
						v154 = int32(-142)
						v161 = m.G0
						v163 = v161 - int32(16)
						v164 = int32(-98)
						if l2 == int32(0) {
							v347 = v164
						} else {
							if v137 != 0 {
								v168 = v128
							} else {
								v168 = int32(1)
							}
							if v168 == int32(0) {
								v347 = v164
							} else {
								v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
								if base.Ui32(v171<<(uint(int32(2))%32)) < base.Ui32(v137) {
									v347 = v164
								} else {
									v176 = v137 + int32(3)
									v178 = int32(base.Ui32(v176) >> (uint(int32(2)) % 32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v178)
									v181 = v137 - int32(1)
									if base.Ui32(int32(4)) <= base.Ui32(v137) {
										v189 = v176
										v193 = l2 + int32(8)
										for {
											v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v189-int32(7))), 0, 4)))
											v204 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4))) = int32(base.Ui32((v198^base.I32_rotr(v198, int32(16)))&int32(-16711936))>>(uint(v204)%32)) ^ base.I32_rotr(v198, v204)
											v210 = int32(4)
											v213 = v189 - v210
											if base.Ui32(int32(6)) < base.Ui32(v213) {
												v189 = v213
												v193 = v193 + v210
												continue
											} else {
												break
											}
											break
										}
										v223 = v213 - int32(4)
									} else {
										v223 = v181
									}
									v227 = int32(0)
									if v227 <= v223 {
										v231 = l2 + int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+v178<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
										switch v223 - int32(1) {
										case 0:
											v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v231-int32(2))), 0, 1))) = uint8(v249)
										case 1:
											v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 2, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v231-int32(3))), 0, 1))) = uint8(v244)
											v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+v231-int32(2))), 0, 1))) = uint8(v249)
										default:
										}
										v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+v181)), 0, 1))) = uint8(v252)
										v254 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
										v256 = v254
									} else {
										v256 = v178
									}
									v257 = int32(65535)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 14, 2))) = uint16(v257)
									v260 = v256 & v257
									if v260 == int32(0) {
										v340 = v227
									} else {
										if v256&int32(1) != 0 {
											v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 14, 2))))
											v269 = v260 - int32(1)
											v273 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(8)+v269<<(uint(int32(2))%32))), 0, 4))))
											v279 = v265 & base.I32_wrap_i64(int64(base.Ui64(v273-int64(1))>>(uint(int64(32))%64)))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 14, 2))) = uint16(v279)
											v281 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 14, 2))))
											v283 = v269
											v284 = v281 + v256
										} else {
											v283 = v260
											v284 = v256
										}
										if v256&int32(65535) == int32(1) {
											v340 = v284
										} else {
											v289 = int32(2)
											v297 = l2 + v283<<(uint(v289)%32)
											v299 = v283 + v289
											v301 = v284
											for {
												v303 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 14, 2))))
												v306 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(4))), 0, 4))))
												v307 = int64(1)
												v309 = int64(32)
												v312 = v303 & base.I32_wrap_i64(int64(base.Ui64(v306-v307)>>(uint(v309)%64)))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 14, 2))) = uint16(v312)
												v314 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 14, 2))))
												v315 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 14, 2))))
												v316 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4))))
												v322 = v315 & base.I32_wrap_i64(int64(base.Ui64(v316-v307)>>(uint(v309)%64)))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 14, 2))) = uint16(v322)
												v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 14, 2))))
												v328 = v326 + (v314 + v301)
												v329 = int32(2)
												v330 = v299 - v329
												if v329 < v330 {
													v297 = v297 - int32(8)
													v299 = v330
													v301 = v328
													continue
												} else {
													break
												}
												break
											}
											v340 = v328
										}
									}
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v340)
									v347 = int32(0)
								}
							}
						}
						if v347 != 0 {
							v590 = l2
							v591 = v154
							if v590 != 0 {
								v593 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 2))))
								if v593 == int32(0) {
								} else {
									v597 = v593 << (uint(int32(2)) % 32)
									if v597 == int32(0) {
									} else {
										base.MemoryFill(m, v590+int32(8), int32(0), v597)
									}
								}
								v605 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 2))) = uint16(v605)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4))) = v605
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 4, 1))) = uint8(v605)
							} else {
							}
							v614 = v591
						} else {
							v354 = l2 + int32(2060)
							if v354 == int32(0) {
								v367 = int32(-98)
							} else {
								v358 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 2))) = uint16(v358)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 8, 4))) = v358
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 4, 1))) = uint8(v358)
								v364 = int32(513)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 2, 2))) = uint16(v364)
								v367 = v358
							}
							if v367 != 0 {
								v590 = l2
								v591 = int32(-110)
								if v590 != 0 {
									v593 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 2))))
									if v593 == int32(0) {
									} else {
										v597 = v593 << (uint(int32(2)) % 32)
										if v597 == int32(0) {
										} else {
											base.MemoryFill(m, v590+int32(8), int32(0), v597)
										}
									}
									v605 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 2))) = uint16(v605)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4))) = v605
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 4, 1))) = uint8(v605)
								} else {
								}
								v614 = v591
							} else {
								v375 = m.G0
								v377 = v375 - int32(16)
								v378 = int32(-98)
								if v354 == int32(0) {
									v561 = v378
								} else {
									if v136 != 0 {
										v382 = v133
									} else {
										v382 = int32(1)
									}
									if v382 == int32(0) {
										v561 = v378
									} else {
										v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 2, 2))))
										if base.Ui32(v385<<(uint(int32(2))%32)) < base.Ui32(v136) {
											v561 = v378
										} else {
											v390 = v136 + int32(3)
											v392 = int32(base.Ui32(v390) >> (uint(int32(2)) % 32))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 2))) = uint16(v392)
											v395 = v136 - int32(1)
											if base.Ui32(int32(4)) <= base.Ui32(v136) {
												v403 = v390
												v407 = l2 + int32(2068)
												for {
													v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v403-int32(7))), 0, 4)))
													v418 = int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4))) = int32(base.Ui32((v412^base.I32_rotr(v412, int32(16)))&int32(-16711936))>>(uint(v418)%32)) ^ base.I32_rotr(v412, v418)
													v424 = int32(4)
													v427 = v403 - v424
													if base.Ui32(int32(6)) < base.Ui32(v427) {
														v403 = v427
														v407 = v407 + v424
														continue
													} else {
														break
													}
													break
												}
												v437 = v427 - int32(4)
											} else {
												v437 = v395
											}
											v441 = int32(0)
											if v441 <= v437 {
												v445 = l2 + int32(2068)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445+v392<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
												switch v437 - int32(1) {
												case 0:
													v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v445-int32(2))), 0, 1))) = uint8(v463)
												case 1:
													v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 2, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v445-int32(3))), 0, 1))) = uint8(v458)
													v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v445-int32(2))), 0, 1))) = uint8(v463)
												default:
												}
												v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445+v395)), 0, 1))) = uint8(v466)
												v468 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 2))))
												v470 = v468
											} else {
												v470 = v392
											}
											v471 = int32(65535)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 14, 2))) = uint16(v471)
											v474 = v470 & v471
											if v474 == int32(0) {
												v554 = v441
											} else {
												if v470&int32(1) != 0 {
													v479 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 14, 2))))
													v483 = v474 - int32(1)
													v487 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(2068)+v483<<(uint(int32(2))%32))), 0, 4))))
													v493 = v479 & base.I32_wrap_i64(int64(base.Ui64(v487-int64(1))>>(uint(int64(32))%64)))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 14, 2))) = uint16(v493)
													v495 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 14, 2))))
													v497 = v483
													v498 = v495 + v470
												} else {
													v497 = v474
													v498 = v470
												}
												if v470&int32(65535) == int32(1) {
													v554 = v498
												} else {
													v503 = int32(2)
													v511 = v354 + v497<<(uint(v503)%32)
													v513 = v497 + v503
													v515 = v498
													for {
														v517 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 14, 2))))
														v520 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511+int32(4))), 0, 4))))
														v521 = int64(1)
														v523 = int64(32)
														v526 = v517 & base.I32_wrap_i64(int64(base.Ui64(v520-v521)>>(uint(v523)%64)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 14, 2))) = uint16(v526)
														v528 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 14, 2))))
														v529 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 14, 2))))
														v530 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4))))
														v536 = v529 & base.I32_wrap_i64(int64(base.Ui64(v530-v521)>>(uint(v523)%64)))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 14, 2))) = uint16(v536)
														v540 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 14, 2))))
														v542 = v540 + (v528 + v515)
														v543 = int32(2)
														v544 = v513 - v543
														if v543 < v544 {
															v511 = v511 - int32(8)
															v513 = v544
															v515 = v542
															continue
														} else {
															break
														}
														break
													}
													v554 = v542
												}
											}
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 2))) = uint16(v554)
											v561 = int32(0)
										}
									}
								}
								if v561 == int32(0) {
									v614 = int32(0)
								} else {
									if l2 != 0 {
										v571 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
										if v571 == int32(0) {
										} else {
											v575 = v571 << (uint(int32(2)) % 32)
											if v575 == int32(0) {
											} else {
												base.MemoryFill(m, l2+int32(8), int32(0), v575)
											}
										}
										v583 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v583)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v583
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v583)
									} else {
									}
									v590 = v354
									v591 = v154
									if v590 != 0 {
										v593 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 2))))
										if v593 == int32(0) {
										} else {
											v597 = v593 << (uint(int32(2)) % 32)
											if v597 == int32(0) {
											} else {
												base.MemoryFill(m, v590+int32(8), int32(0), v597)
											}
										}
										v605 = int32(0)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 2))) = uint16(v605)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 8, 4))) = v605
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 4, 1))) = uint8(v605)
									} else {
									}
									v614 = v591
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v10 + int32(16)
	return v614
}
func F_wc_RsaPublicKeyDecode_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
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
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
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
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	v8 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(272)
	m.G0 = v15
	v17 = int32(-173)
	if l1 == v8 {
		v227 = v17
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v23 = int32(0)
		base.MemoryFill(m, v15+int32(16), v23, int32(252))
		if l0 == v23 {
			v227 = v17
		} else {
			v33 = F_GetASN_Items(m, int32(15940680), v15+int32(184), int32(3), int32(0), l0, l1, l2)
			mBase = m.M
			if v33 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v20
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 4))) = int32(2)
				v42 = F_GetASN_Items(m, int32(15940656), v15+int32(16), int32(9), int32(1), l0, l1, l2)
				mBase = m.M
				v43 = v42
			} else {
				v43 = v8
			}
			v44 = int32(2025223203)
			if v43 != 0 {
				v54 = v43
				v55 = v44
				if v43 != 0 {
					v204 = v54
					if v204 != 0 {
						v227 = v204
					} else {
						v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
						if base.Ui32(int32(5)) < base.Ui32(v205) {
							if l3 != 0 {
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
							} else {
							}
							if l4 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
							} else {
							}
							if l5 != 0 {
								v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
							} else {
							}
							v221 = int32(0)
							if l6 == v221 {
								v227 = v221
							} else {
								v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
								v227 = v221
							}
						} else {
							v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if base.Ui32(l2) <= base.Ui32(v208) {
								if l3 != 0 {
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
								} else {
								}
								if l4 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
								} else {
								}
								if l5 != 0 {
									v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
								} else {
								}
								v221 = int32(0)
								if l6 == v221 {
									v227 = v221
								} else {
									v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
									v227 = v221
								}
							} else {
								v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v208)), 0, 1))))
								if v211 != int32(2) {
									if l3 != 0 {
										v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
									} else {
									}
									if l4 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
									} else {
									}
									if l5 != 0 {
										v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
									} else {
									}
									v221 = int32(0)
									if l6 == v221 {
										v227 = v221
									} else {
										v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
										v227 = v221
									}
								} else {
									v227 = int32(-143)
								}
							}
						}
					}
				} else {
					v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 153, 1))))
					if v56 == int32(0) {
						v204 = v54
						if v204 != 0 {
							v227 = v204
						} else {
							v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
							if base.Ui32(int32(5)) < base.Ui32(v205) {
								if l3 != 0 {
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
								} else {
								}
								if l4 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
								} else {
								}
								if l5 != 0 {
									v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
								} else {
								}
								v221 = int32(0)
								if l6 == v221 {
									v227 = v221
								} else {
									v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
									v227 = v221
								}
							} else {
								v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if base.Ui32(l2) <= base.Ui32(v208) {
									if l3 != 0 {
										v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
									} else {
									}
									if l4 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
									} else {
									}
									if l5 != 0 {
										v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
									} else {
									}
									v221 = int32(0)
									if l6 == v221 {
										v227 = v221
									} else {
										v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
										v227 = v221
									}
								} else {
									v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v208)), 0, 1))))
									if v211 != int32(2) {
										if l3 != 0 {
											v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
										} else {
										}
										if l4 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
										} else {
										}
										if l5 != 0 {
											v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
										} else {
										}
										v221 = int32(0)
										if l6 == v221 {
											v227 = v221
										} else {
											v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
											v227 = v221
										}
									} else {
										v227 = int32(-143)
									}
								}
							}
						}
					} else {
						v59 = int32(-140)
						if v55 != int32(2025223208) {
							v227 = v59
						} else {
							v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 125, 1))))
							if v62 != 0 {
								v227 = v59
							} else {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4)))
								v64 = l0 + v63
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4)))
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
								v68 = v65 + (v66 - v64)
								v70 = v15 + int32(12)
								v72 = v15 + int32(8)
								v74 = v15 + int32(4)
								v78 = m.G0
								v80 = v78 - int32(448)
								m.G0 = v80
								if v64 == int32(0) {
									v198 = int32(-173)
								} else {
									if v68 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(4)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(26)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(20)
										v198 = int32(0)
									} else {
										v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
										if v93 != int32(48) {
											v96 = int32(-140)
											if v93 != int32(5) {
												v198 = v96
											} else {
												if v68 == int32(1) {
													v198 = v96
												} else {
													v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 1, 1))))
													if v101 != 0 {
														v198 = v96
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(4)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(26)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(20)
														v198 = int32(0)
													}
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(4)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(26)
											v112 = int32(20)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 14, 2))) = uint16(v112)
											v115 = v80 + int32(16)
											v116 = int32(0)
											base.MemoryFill(m, v115, v116, int32(420))
											v119 = int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 376, 1))) = uint8(v119)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 284, 4))) = v116
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 228, 4))) = int32(21)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 116, 4))) = v116
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4))) = v116
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 360, 4))) = v80 + int32(14)
											v139 = F_GetASN_Items(m, int32(15942400), v115, int32(15), int32(1), v64, v80+int32(8), v68)
											mBase = m.M
											if v139 != 0 {
												v160 = v139
											} else {
												v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 125, 1))))
												if v140 == int32(0) {
													v160 = v139
												} else {
													v143 = int32(-140)
													v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 120, 4)))
													v146 = v144 - int32(2092137208)
													if base.Ui32(int32(6)) < base.Ui32(v146) {
														v160 = v143
													} else {
														if int32(base.Ui32(int32(75))>>(uint(v146)%32))&int32(1) == int32(0) {
															v160 = v143
														} else {
															v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(15943116))), 0, 1))))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v157
															v160 = int32(0)
														}
													}
												}
											}
											v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 232, 4)))
											if v163 != int32(2025223210) {
												v166 = int32(-140)
											} else {
												v166 = v160
											}
											v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 237, 1))))
											if v167 != 0 {
												v168 = v166
											} else {
												v168 = v160
											}
											if v160 != 0 {
												v169 = v160
											} else {
												v169 = v168
											}
											if v169 != 0 {
												if v169 != 0 {
													v198 = v169
												} else {
													v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 14, 2))))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v191
													v198 = int32(0)
												}
											} else {
												v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 293, 1))))
												if v170 == int32(0) {
													if v169 != 0 {
														v198 = v169
													} else {
														v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 14, 2))))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v191
														v198 = int32(0)
													}
												} else {
													v173 = int32(-140)
													v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 288, 4)))
													v176 = v174 - int32(2092137208)
													if base.Ui32(int32(6)) < base.Ui32(v176) {
														v198 = v173
													} else {
														if int32(base.Ui32(int32(75))>>(uint(v176)%32))&int32(1) == int32(0) {
															v198 = v173
														} else {
															v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+int32(15943124))), 0, 1))))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v187
															v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 14, 2))))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v191
															v198 = int32(0)
														}
													}
												}
											}
										}
									}
								}
								m.G0 = v80 + int32(448)
								v204 = v198
								if v204 != 0 {
									v227 = v204
								} else {
									v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
									if base.Ui32(int32(5)) < base.Ui32(v205) {
										if l3 != 0 {
											v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
										} else {
										}
										if l4 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
										} else {
										}
										if l5 != 0 {
											v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
										} else {
										}
										v221 = int32(0)
										if l6 == v221 {
											v227 = v221
										} else {
											v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
											v227 = v221
										}
									} else {
										v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if base.Ui32(l2) <= base.Ui32(v208) {
											if l3 != 0 {
												v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
											} else {
											}
											if l4 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
											} else {
											}
											if l5 != 0 {
												v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
											} else {
											}
											v221 = int32(0)
											if l6 == v221 {
												v227 = v221
											} else {
												v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
												v227 = v221
											}
										} else {
											v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v208)), 0, 1))))
											if v211 != int32(2) {
												if l3 != 0 {
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
												} else {
												}
												if l4 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
												} else {
												}
												if l5 != 0 {
													v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
												} else {
												}
												v221 = int32(0)
												if l6 == v221 {
													v227 = v221
												} else {
													v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
													v227 = v221
												}
											} else {
												v227 = int32(-143)
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 97, 1))))
				if v45 == int32(0) {
					v54 = v43
					v55 = v44
					if v43 != 0 {
						v204 = v54
						if v204 != 0 {
							v227 = v204
						} else {
							v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
							if base.Ui32(int32(5)) < base.Ui32(v205) {
								if l3 != 0 {
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
								} else {
								}
								if l4 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
								} else {
								}
								if l5 != 0 {
									v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
								} else {
								}
								v221 = int32(0)
								if l6 == v221 {
									v227 = v221
								} else {
									v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
									v227 = v221
								}
							} else {
								v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if base.Ui32(l2) <= base.Ui32(v208) {
									if l3 != 0 {
										v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
									} else {
									}
									if l4 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
									} else {
									}
									if l5 != 0 {
										v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
									} else {
									}
									v221 = int32(0)
									if l6 == v221 {
										v227 = v221
									} else {
										v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
										v227 = v221
									}
								} else {
									v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v208)), 0, 1))))
									if v211 != int32(2) {
										if l3 != 0 {
											v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
										} else {
										}
										if l4 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
										} else {
										}
										if l5 != 0 {
											v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
										} else {
										}
										v221 = int32(0)
										if l6 == v221 {
											v227 = v221
										} else {
											v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
											v227 = v221
										}
									} else {
										v227 = int32(-143)
									}
								}
							}
						}
					} else {
						v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 153, 1))))
						if v56 == int32(0) {
							v204 = v54
							if v204 != 0 {
								v227 = v204
							} else {
								v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
								if base.Ui32(int32(5)) < base.Ui32(v205) {
									if l3 != 0 {
										v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
									} else {
									}
									if l4 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
									} else {
									}
									if l5 != 0 {
										v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
									} else {
									}
									v221 = int32(0)
									if l6 == v221 {
										v227 = v221
									} else {
										v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
										v227 = v221
									}
								} else {
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if base.Ui32(l2) <= base.Ui32(v208) {
										if l3 != 0 {
											v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
										} else {
										}
										if l4 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
										} else {
										}
										if l5 != 0 {
											v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
										} else {
										}
										v221 = int32(0)
										if l6 == v221 {
											v227 = v221
										} else {
											v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
											v227 = v221
										}
									} else {
										v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v208)), 0, 1))))
										if v211 != int32(2) {
											if l3 != 0 {
												v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
											} else {
											}
											if l4 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
											} else {
											}
											if l5 != 0 {
												v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
											} else {
											}
											v221 = int32(0)
											if l6 == v221 {
												v227 = v221
											} else {
												v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
												v227 = v221
											}
										} else {
											v227 = int32(-143)
										}
									}
								}
							}
						} else {
							v59 = int32(-140)
							if v55 != int32(2025223208) {
								v227 = v59
							} else {
								v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 125, 1))))
								if v62 != 0 {
									v227 = v59
								} else {
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4)))
									v64 = l0 + v63
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4)))
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
									v68 = v65 + (v66 - v64)
									v70 = v15 + int32(12)
									v72 = v15 + int32(8)
									v74 = v15 + int32(4)
									v78 = m.G0
									v80 = v78 - int32(448)
									m.G0 = v80
									if v64 == int32(0) {
										v198 = int32(-173)
									} else {
										if v68 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(4)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(26)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(20)
											v198 = int32(0)
										} else {
											v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
											if v93 != int32(48) {
												v96 = int32(-140)
												if v93 != int32(5) {
													v198 = v96
												} else {
													if v68 == int32(1) {
														v198 = v96
													} else {
														v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 1, 1))))
														if v101 != 0 {
															v198 = v96
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(4)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(26)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(20)
															v198 = int32(0)
														}
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(4)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(26)
												v112 = int32(20)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 14, 2))) = uint16(v112)
												v115 = v80 + int32(16)
												v116 = int32(0)
												base.MemoryFill(m, v115, v116, int32(420))
												v119 = int32(2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 376, 1))) = uint8(v119)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 284, 4))) = v116
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 228, 4))) = int32(21)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 116, 4))) = v116
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4))) = v116
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 360, 4))) = v80 + int32(14)
												v139 = F_GetASN_Items(m, int32(15942400), v115, int32(15), int32(1), v64, v80+int32(8), v68)
												mBase = m.M
												if v139 != 0 {
													v160 = v139
												} else {
													v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 125, 1))))
													if v140 == int32(0) {
														v160 = v139
													} else {
														v143 = int32(-140)
														v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 120, 4)))
														v146 = v144 - int32(2092137208)
														if base.Ui32(int32(6)) < base.Ui32(v146) {
															v160 = v143
														} else {
															if int32(base.Ui32(int32(75))>>(uint(v146)%32))&int32(1) == int32(0) {
																v160 = v143
															} else {
																v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(15943116))), 0, 1))))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v157
																v160 = int32(0)
															}
														}
													}
												}
												v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 232, 4)))
												if v163 != int32(2025223210) {
													v166 = int32(-140)
												} else {
													v166 = v160
												}
												v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 237, 1))))
												if v167 != 0 {
													v168 = v166
												} else {
													v168 = v160
												}
												if v160 != 0 {
													v169 = v160
												} else {
													v169 = v168
												}
												if v169 != 0 {
													if v169 != 0 {
														v198 = v169
													} else {
														v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 14, 2))))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v191
														v198 = int32(0)
													}
												} else {
													v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 293, 1))))
													if v170 == int32(0) {
														if v169 != 0 {
															v198 = v169
														} else {
															v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 14, 2))))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v191
															v198 = int32(0)
														}
													} else {
														v173 = int32(-140)
														v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 288, 4)))
														v176 = v174 - int32(2092137208)
														if base.Ui32(int32(6)) < base.Ui32(v176) {
															v198 = v173
														} else {
															if int32(base.Ui32(int32(75))>>(uint(v176)%32))&int32(1) == int32(0) {
																v198 = v173
															} else {
																v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+int32(15943124))), 0, 1))))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v187
																v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 14, 2))))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v191
																v198 = int32(0)
															}
														}
													}
												}
											}
										}
									}
									m.G0 = v80 + int32(448)
									v204 = v198
									if v204 != 0 {
										v227 = v204
									} else {
										v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
										if base.Ui32(int32(5)) < base.Ui32(v205) {
											if l3 != 0 {
												v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
											} else {
											}
											if l4 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
											} else {
											}
											if l5 != 0 {
												v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
											} else {
											}
											v221 = int32(0)
											if l6 == v221 {
												v227 = v221
											} else {
												v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
												v227 = v221
											}
										} else {
											v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if base.Ui32(l2) <= base.Ui32(v208) {
												if l3 != 0 {
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
												} else {
												}
												if l4 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
												} else {
												}
												if l5 != 0 {
													v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
												} else {
												}
												v221 = int32(0)
												if l6 == v221 {
													v227 = v221
												} else {
													v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
													v227 = v221
												}
											} else {
												v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v208)), 0, 1))))
												if v211 != int32(2) {
													if l3 != 0 {
														v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
													} else {
													}
													if l4 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
													} else {
													}
													if l5 != 0 {
														v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
													} else {
													}
													v221 = int32(0)
													if l6 == v221 {
														v227 = v221
													} else {
														v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
														v227 = v221
													}
												} else {
													v227 = int32(-143)
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4)))
					switch v50 - int32(2025223203) {
					case 0, 5:
						v54 = int32(0)
						v55 = v50
						if v43 != 0 {
							v204 = v54
							if v204 != 0 {
								v227 = v204
							} else {
								v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
								if base.Ui32(int32(5)) < base.Ui32(v205) {
									if l3 != 0 {
										v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
									} else {
									}
									if l4 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
									} else {
									}
									if l5 != 0 {
										v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
									} else {
									}
									v221 = int32(0)
									if l6 == v221 {
										v227 = v221
									} else {
										v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
										v227 = v221
									}
								} else {
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if base.Ui32(l2) <= base.Ui32(v208) {
										if l3 != 0 {
											v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
										} else {
										}
										if l4 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
										} else {
										}
										if l5 != 0 {
											v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
										} else {
										}
										v221 = int32(0)
										if l6 == v221 {
											v227 = v221
										} else {
											v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
											v227 = v221
										}
									} else {
										v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v208)), 0, 1))))
										if v211 != int32(2) {
											if l3 != 0 {
												v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
											} else {
											}
											if l4 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
											} else {
											}
											if l5 != 0 {
												v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
											} else {
											}
											v221 = int32(0)
											if l6 == v221 {
												v227 = v221
											} else {
												v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
												v227 = v221
											}
										} else {
											v227 = int32(-143)
										}
									}
								}
							}
						} else {
							v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 153, 1))))
							if v56 == int32(0) {
								v204 = v54
								if v204 != 0 {
									v227 = v204
								} else {
									v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
									if base.Ui32(int32(5)) < base.Ui32(v205) {
										if l3 != 0 {
											v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
										} else {
										}
										if l4 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
										} else {
										}
										if l5 != 0 {
											v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
										} else {
										}
										v221 = int32(0)
										if l6 == v221 {
											v227 = v221
										} else {
											v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
											v227 = v221
										}
									} else {
										v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if base.Ui32(l2) <= base.Ui32(v208) {
											if l3 != 0 {
												v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
											} else {
											}
											if l4 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
											} else {
											}
											if l5 != 0 {
												v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
											} else {
											}
											v221 = int32(0)
											if l6 == v221 {
												v227 = v221
											} else {
												v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
												v227 = v221
											}
										} else {
											v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v208)), 0, 1))))
											if v211 != int32(2) {
												if l3 != 0 {
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
												} else {
												}
												if l4 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
												} else {
												}
												if l5 != 0 {
													v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
												} else {
												}
												v221 = int32(0)
												if l6 == v221 {
													v227 = v221
												} else {
													v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
													v227 = v221
												}
											} else {
												v227 = int32(-143)
											}
										}
									}
								}
							} else {
								v59 = int32(-140)
								if v55 != int32(2025223208) {
									v227 = v59
								} else {
									v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 125, 1))))
									if v62 != 0 {
										v227 = v59
									} else {
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4)))
										v64 = l0 + v63
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 4)))
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
										v68 = v65 + (v66 - v64)
										v70 = v15 + int32(12)
										v72 = v15 + int32(8)
										v74 = v15 + int32(4)
										v78 = m.G0
										v80 = v78 - int32(448)
										m.G0 = v80
										if v64 == int32(0) {
											v198 = int32(-173)
										} else {
											if v68 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(4)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(26)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(20)
												v198 = int32(0)
											} else {
												v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 1))))
												if v93 != int32(48) {
													v96 = int32(-140)
													if v93 != int32(5) {
														v198 = v96
													} else {
														if v68 == int32(1) {
															v198 = v96
														} else {
															v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 1, 1))))
															if v101 != 0 {
																v198 = v96
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(4)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(26)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(20)
																v198 = int32(0)
															}
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(4)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = int32(26)
													v112 = int32(20)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 14, 2))) = uint16(v112)
													v115 = v80 + int32(16)
													v116 = int32(0)
													base.MemoryFill(m, v115, v116, int32(420))
													v119 = int32(2)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 376, 1))) = uint8(v119)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 284, 4))) = v116
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 228, 4))) = int32(21)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 116, 4))) = v116
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4))) = v116
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 360, 4))) = v80 + int32(14)
													v139 = F_GetASN_Items(m, int32(15942400), v115, int32(15), int32(1), v64, v80+int32(8), v68)
													mBase = m.M
													if v139 != 0 {
														v160 = v139
													} else {
														v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 125, 1))))
														if v140 == int32(0) {
															v160 = v139
														} else {
															v143 = int32(-140)
															v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 120, 4)))
															v146 = v144 - int32(2092137208)
															if base.Ui32(int32(6)) < base.Ui32(v146) {
																v160 = v143
															} else {
																if int32(base.Ui32(int32(75))>>(uint(v146)%32))&int32(1) == int32(0) {
																	v160 = v143
																} else {
																	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(15943116))), 0, 1))))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v157
																	v160 = int32(0)
																}
															}
														}
													}
													v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 232, 4)))
													if v163 != int32(2025223210) {
														v166 = int32(-140)
													} else {
														v166 = v160
													}
													v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 237, 1))))
													if v167 != 0 {
														v168 = v166
													} else {
														v168 = v160
													}
													if v160 != 0 {
														v169 = v160
													} else {
														v169 = v168
													}
													if v169 != 0 {
														if v169 != 0 {
															v198 = v169
														} else {
															v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 14, 2))))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v191
															v198 = int32(0)
														}
													} else {
														v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 293, 1))))
														if v170 == int32(0) {
															if v169 != 0 {
																v198 = v169
															} else {
																v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 14, 2))))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v191
																v198 = int32(0)
															}
														} else {
															v173 = int32(-140)
															v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 288, 4)))
															v176 = v174 - int32(2092137208)
															if base.Ui32(int32(6)) < base.Ui32(v176) {
																v198 = v173
															} else {
																if int32(base.Ui32(int32(75))>>(uint(v176)%32))&int32(1) == int32(0) {
																	v198 = v173
																} else {
																	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+int32(15943124))), 0, 1))))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4))) = v187
																	v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 14, 2))))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v191
																	v198 = int32(0)
																}
															}
														}
													}
												}
											}
										}
										m.G0 = v80 + int32(448)
										v204 = v198
										if v204 != 0 {
											v227 = v204
										} else {
											v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 224, 4)))
											if base.Ui32(int32(5)) < base.Ui32(v205) {
												if l3 != 0 {
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
												} else {
												}
												if l4 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
												} else {
												}
												if l5 != 0 {
													v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
												} else {
												}
												v221 = int32(0)
												if l6 == v221 {
													v227 = v221
												} else {
													v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
													v227 = v221
												}
											} else {
												v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												if base.Ui32(l2) <= base.Ui32(v208) {
													if l3 != 0 {
														v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
													} else {
													}
													if l4 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
													} else {
													}
													if l5 != 0 {
														v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
													} else {
													}
													v221 = int32(0)
													if l6 == v221 {
														v227 = v221
													} else {
														v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
														v227 = v221
													}
												} else {
													v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v208)), 0, 1))))
													if v211 != int32(2) {
														if l3 != 0 {
															v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 220, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v216
														} else {
														}
														if l4 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v205
														} else {
														}
														if l5 != 0 {
															v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 248, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v219
														} else {
														}
														v221 = int32(0)
														if l6 == v221 {
															v227 = v221
														} else {
															v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v224
															v227 = v221
														}
													} else {
														v227 = int32(-143)
													}
												}
											}
										}
									}
								}
							}
						}
					default:
						v227 = int32(-140)
					}
				}
			}
		}
	}
	m.G0 = v15 + int32(272)
	return v227
}
func F_wc_RsaSSL_Verify_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	if l4 == int32(0) {
		return int32(-173)
	} else {
		v11 = int32(0)
		v12 = int32(1)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16500, 4)))
		v20 = F_RsaPrivateDecryptEx(m, l0, l1, l2, l3, v11, l4, v12, v12, l5, v11, v11, v11, v11, int32(-1), v19)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			return v20
		}
	}
}
func F_wc_SetSubjectBuffer(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	v4 = int32(0)
	if l0 == v4 {
		return int32(-173)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4468, 4)))
		if l1 != v9 {
			v11 = F_wc_SetCert_LoadDer(m, l0, l1, l2)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				if v11 < int32(0) {
					v35 = v11
					return v35
				} else {
					v17 = v11
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
					F_SetNameFromDcert(m, l0+int32(1116), v20)
					mBase = m.M
					v22 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4468, 4))) = v22
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
					if v24 == v22 {
						v35 = v17
						return v35
					} else {
						F_FreeDecodedCert(m, v24)
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							return int32(0)
						} else {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
							if v29 != 0 {
								F_wolfSSL_Free(m, v29)
								mBase = m.M
								v31 = m.ExcPending
								if v31 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4))) = int32(0)
									v35 = v17
									return v35
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4))) = int32(0)
								v35 = v17
								return v35
							}
						}
					}
				}
			}
		} else {
			v17 = v4
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
			F_SetNameFromDcert(m, l0+int32(1116), v20)
			mBase = m.M
			v22 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4468, 4))) = v22
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
			if v24 == v22 {
				v35 = v17
				return v35
			} else {
				F_FreeDecodedCert(m, v24)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4)))
					if v29 != 0 {
						F_wolfSSL_Free(m, v29)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4))) = int32(0)
							v35 = v17
							return v35
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4464, 4))) = int32(0)
						v35 = v17
						return v35
					}
				}
			}
		}
	}
}
func F_wc_ShaHash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	if v8 == v4 {
		v25 = int32(-173)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 92, 4))) = int32(-1009589776)
		v17, v17__h = 0xefcdab8967452301, 0x1032547698badcfe
		v18 = int32(76)
		base.Simd_p_v128_store(m, v8, v18, v17, v17__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = v4
		v21 = int32(0)
		base.MemoryFill(m, v8, v21, v18)
		v25 = v21
	}
	if v25 == int32(0) {
		v28 = F_wc_ShaUpdate(m, v8, l0, l1)
		mBase = m.M
		if v28 == int32(0) {
			v31 = F_wc_ShaFinal(m, v8, l2)
			mBase = m.M
			v32 = v31
		} else {
			v32 = v28
		}
		v33 = v32
	} else {
		v33 = v25
	}
	m.G0 = v8 + int32(112)
	return v33
}
func F_wc_Tls13_HKDF_Extract_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	switch l5 - int32(6) {
	case 0:
		v16 = int32(32)
		if l4 != 0 {
			v19 = l4
		} else {
			if v16 != 0 {
				base.MemoryFill(m, l3, int32(0), v16)
			} else {
			}
			v19 = v16
		}
		v22 = m.G0
		v24 = v22 - int32(624)
		m.G0 = v24
		v28 = l5 - int32(3)
		if base.Ui32(v28) <= base.Ui32(int32(5)) {
			if l1 == int32(0) {
				v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(15988472))), 0, 1))))
				if v35 != 0 {
					base.MemoryFill(m, v24+int32(560), int32(0), v35)
				} else {
				}
				v42 = v24 + int32(560)
				v43 = v35
			} else {
				v42 = l1
				v43 = l2
			}
			base.MemoryFill(m, v24, int32(0), int32(552))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 544, 4))) = l6
			v49 = F_wc_HmacSetKey_ex(m, v24, l5, v42, v43, int32(1))
			mBase = m.M
			if v49 != 0 {
				v52 = v49
			} else {
				v50 = F_wc_HmacUpdate(m, v24, l3, v19)
				mBase = m.M
				if v50 != 0 {
					v52 = v50
				} else {
					v51 = F_wc_HmacFinal(m, v24, l0)
					mBase = m.M
					v52 = v51
				}
			}
			F_wc_HmacFree(m, v24)
			mBase = m.M
			v56 = v52
		} else {
			v56 = int32(-173)
		}
		m.G0 = v24 + int32(624)
		v61 = v56
	case 1:
		v16 = int32(48)
		if l4 != 0 {
			v19 = l4
		} else {
			if v16 != 0 {
				base.MemoryFill(m, l3, int32(0), v16)
			} else {
			}
			v19 = v16
		}
		v22 = m.G0
		v24 = v22 - int32(624)
		m.G0 = v24
		v28 = l5 - int32(3)
		if base.Ui32(v28) <= base.Ui32(int32(5)) {
			if l1 == int32(0) {
				v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(15988472))), 0, 1))))
				if v35 != 0 {
					base.MemoryFill(m, v24+int32(560), int32(0), v35)
				} else {
				}
				v42 = v24 + int32(560)
				v43 = v35
			} else {
				v42 = l1
				v43 = l2
			}
			base.MemoryFill(m, v24, int32(0), int32(552))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 544, 4))) = l6
			v49 = F_wc_HmacSetKey_ex(m, v24, l5, v42, v43, int32(1))
			mBase = m.M
			if v49 != 0 {
				v52 = v49
			} else {
				v50 = F_wc_HmacUpdate(m, v24, l3, v19)
				mBase = m.M
				if v50 != 0 {
					v52 = v50
				} else {
					v51 = F_wc_HmacFinal(m, v24, l0)
					mBase = m.M
					v52 = v51
				}
			}
			F_wc_HmacFree(m, v24)
			mBase = m.M
			v56 = v52
		} else {
			v56 = int32(-173)
		}
		m.G0 = v24 + int32(624)
		v61 = v56
	default:
		v61 = int32(-173)
	}
	return v61
}
func F_wc_ValidateDateWithTime(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v42 int64
	_ = v42
	var v47 int64
	_ = v47
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v101 int64
	_ = v101
	var v103 int64
	_ = v103
	var v109 int64
	_ = v109
	var v122 int64
	_ = v122
	var v129 int64
	_ = v129
	var v139 int64
	_ = v139
	var v145 int32
	_ = v145
	var v146 int64
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v236 int32
	_ = v236
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(112)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v6
	if l3 != int64(0) {
		v47 = l3
		v53 = F_ExtractDate(m, l0, l1, v13+int32(56), v13+int32(52), l4)
		mBase = m.M
		if v53 == int32(0) {
			v236 = v6
		} else {
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4)))
			v57 = l0 + v56
			v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
			switch v58 - int32(43) {
			case 0, 2:
				v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(1))), 0, 1))))
				if base.Ui32((v66-int32(58))&int32(255)) < base.Ui32(int32(246)) {
					v236 = v6
				} else {
					v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(2))), 0, 1))))
					if base.Ui32((v75-int32(58))&int32(255)) < base.Ui32(int32(246)) {
						v236 = v6
					} else {
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(3))), 0, 1))))
						if base.Ui32((v84-int32(58))&int32(255)) < base.Ui32(int32(246)) {
							v236 = v6
						} else {
							v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(4))), 0, 1))))
							if base.Ui32((v93-int32(58))&int32(255)) < base.Ui32(int32(246)) {
								v236 = v6
							} else {
								v101 = int64(255)
								v103 = int64(10)
								v109 = int64(528)
								v122 = (base.I64_extend_i32_u(v66)&v101*v103+base.I64_extend_i32_u(v75)&v101-v109)*int64(60) + base.I64_extend_i32_u(v84)&v101*v103 + base.I64_extend_i32_u(v93)&v101
								if v58 == int32(43) {
									v129 = v122 - v109
								} else {
									v129 = v109 - v122
								}
								v139 = v129 * int64(257698037760) >> (uint(int64(32)) % 64)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 8))) = v47 - v139
								v145 = v13 + int32(4)
								v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(104))), 0, 8)))
								v147 = F___secs_to_tm(m, v146, v145)
								mBase = m.M
								if v147 < int32(0) {
									v150 = m.G1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = int32(61)
									v158 = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 40, 4))) = int32(15921811)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 8))) = int64(0)
									v158 = v145
								}
								if v158 == int32(0) {
									v236 = v6
								} else {
									v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
									if base.Ui32(int32(61)) < base.Ui32(v161) {
										v236 = v6
									} else {
										v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
										if base.Ui32(int32(59)) < base.Ui32(v164) {
											v236 = v6
										} else {
											v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4)))
											if base.Ui32(int32(23)) < base.Ui32(v167) {
												v236 = v6
											} else {
												v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4)))
												if base.Ui32(int32(30)) < base.Ui32(v170-int32(1)) {
													v236 = v6
												} else {
													v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4)))
													if base.Ui32(int32(11)) < base.Ui32(v175) {
														v236 = v6
													} else {
														v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 24, 4)))
														if base.Ui32(int32(6)) < base.Ui32(v178) {
															v236 = v6
														} else {
															v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 28, 4)))
															if base.Ui32(int32(365)) < base.Ui32(v181) {
																v236 = v6
															} else {
																if l2 == int32(0) {
																	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
																	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
																	if v187 < v186 {
																		v236 = int32(0)
																	} else {
																		v189 = int32(1)
																		if v187 != v186 {
																			v236 = v189
																		} else {
																			v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
																			if v175 < v191 {
																				v236 = int32(0)
																			} else {
																				if v191 != v175 {
																					v236 = v189
																				} else {
																					v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
																					if v170 < v194 {
																						v236 = int32(0)
																					} else {
																						if v194 != v170 {
																							v236 = v189
																						} else {
																							v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
																							if v167 < v197 {
																								v236 = int32(0)
																							} else {
																								if v197 != v167 {
																									v236 = v189
																								} else {
																									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																									if v164 < v200 {
																										v236 = int32(0)
																									} else {
																										if v200 != v164 {
																											v236 = v189
																										} else {
																											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
																											if v161 < v203 {
																												v236 = int32(0)
																											} else {
																												v236 = v189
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
																} else {
																	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
																	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
																	if v206 < v205 {
																		v236 = int32(0)
																	} else {
																		v208 = int32(1)
																		if v205 != v206 {
																			v236 = v208
																		} else {
																			v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
																			if v210 < v175 {
																				v236 = int32(0)
																			} else {
																				if v210 != v175 {
																					v236 = v208
																				} else {
																					v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
																					if v213 < v170 {
																						v236 = int32(0)
																					} else {
																						if v213 != v170 {
																							v236 = v208
																						} else {
																							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
																							if v216 < v167 {
																								v236 = int32(0)
																							} else {
																								if v216 != v167 {
																									v236 = v208
																								} else {
																									v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																									if v219 < v164 {
																										v236 = int32(0)
																									} else {
																										v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																										if v164 != v221 {
																											v236 = v208
																										} else {
																											v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
																											if v161 <= v223 {
																												v236 = v208
																											} else {
																												v236 = int32(0)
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
										}
									}
								}
							}
						}
					}
				}
			case 1:
				v236 = v6
			default:
				if v58 == int32(90) {
					v139 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 8))) = v47 - v139
					v145 = v13 + int32(4)
					v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(104))), 0, 8)))
					v147 = F___secs_to_tm(m, v146, v145)
					mBase = m.M
					if v147 < int32(0) {
						v150 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = int32(61)
						v158 = int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 40, 4))) = int32(15921811)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 8))) = int64(0)
						v158 = v145
					}
					if v158 == int32(0) {
						v236 = v6
					} else {
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
						if base.Ui32(int32(61)) < base.Ui32(v161) {
							v236 = v6
						} else {
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
							if base.Ui32(int32(59)) < base.Ui32(v164) {
								v236 = v6
							} else {
								v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4)))
								if base.Ui32(int32(23)) < base.Ui32(v167) {
									v236 = v6
								} else {
									v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4)))
									if base.Ui32(int32(30)) < base.Ui32(v170-int32(1)) {
										v236 = v6
									} else {
										v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4)))
										if base.Ui32(int32(11)) < base.Ui32(v175) {
											v236 = v6
										} else {
											v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 24, 4)))
											if base.Ui32(int32(6)) < base.Ui32(v178) {
												v236 = v6
											} else {
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 28, 4)))
												if base.Ui32(int32(365)) < base.Ui32(v181) {
													v236 = v6
												} else {
													if l2 == int32(0) {
														v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
														v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
														if v187 < v186 {
															v236 = int32(0)
														} else {
															v189 = int32(1)
															if v187 != v186 {
																v236 = v189
															} else {
																v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
																if v175 < v191 {
																	v236 = int32(0)
																} else {
																	if v191 != v175 {
																		v236 = v189
																	} else {
																		v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
																		if v170 < v194 {
																			v236 = int32(0)
																		} else {
																			if v194 != v170 {
																				v236 = v189
																			} else {
																				v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
																				if v167 < v197 {
																					v236 = int32(0)
																				} else {
																					if v197 != v167 {
																						v236 = v189
																					} else {
																						v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																						if v164 < v200 {
																							v236 = int32(0)
																						} else {
																							if v200 != v164 {
																								v236 = v189
																							} else {
																								v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
																								if v161 < v203 {
																									v236 = int32(0)
																								} else {
																									v236 = v189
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
													} else {
														v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
														v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
														if v206 < v205 {
															v236 = int32(0)
														} else {
															v208 = int32(1)
															if v205 != v206 {
																v236 = v208
															} else {
																v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
																if v210 < v175 {
																	v236 = int32(0)
																} else {
																	if v210 != v175 {
																		v236 = v208
																	} else {
																		v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
																		if v213 < v170 {
																			v236 = int32(0)
																		} else {
																			if v213 != v170 {
																				v236 = v208
																			} else {
																				v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
																				if v216 < v167 {
																					v236 = int32(0)
																				} else {
																					if v216 != v167 {
																						v236 = v208
																					} else {
																						v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																						if v219 < v164 {
																							v236 = int32(0)
																						} else {
																							v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																							if v164 != v221 {
																								v236 = v208
																							} else {
																								v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
																								if v161 <= v223 {
																									v236 = v208
																								} else {
																									v236 = int32(0)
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
							}
						}
					}
				} else {
					v236 = v6
				}
			}
		}
		m.G0 = v13 + int32(112)
		return v236
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998076, 0, 4)))
		if v20 != 0 {
			v22 = m.T0[v20].(func(*base.Module, int32) int64)(m, int32(0))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v47 = v22
				v53 = F_ExtractDate(m, l0, l1, v13+int32(56), v13+int32(52), l4)
				mBase = m.M
				if v53 == int32(0) {
					v236 = v6
				} else {
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4)))
					v57 = l0 + v56
					v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
					switch v58 - int32(43) {
					case 0, 2:
						v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(1))), 0, 1))))
						if base.Ui32((v66-int32(58))&int32(255)) < base.Ui32(int32(246)) {
							v236 = v6
						} else {
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(2))), 0, 1))))
							if base.Ui32((v75-int32(58))&int32(255)) < base.Ui32(int32(246)) {
								v236 = v6
							} else {
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(3))), 0, 1))))
								if base.Ui32((v84-int32(58))&int32(255)) < base.Ui32(int32(246)) {
									v236 = v6
								} else {
									v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(4))), 0, 1))))
									if base.Ui32((v93-int32(58))&int32(255)) < base.Ui32(int32(246)) {
										v236 = v6
									} else {
										v101 = int64(255)
										v103 = int64(10)
										v109 = int64(528)
										v122 = (base.I64_extend_i32_u(v66)&v101*v103+base.I64_extend_i32_u(v75)&v101-v109)*int64(60) + base.I64_extend_i32_u(v84)&v101*v103 + base.I64_extend_i32_u(v93)&v101
										if v58 == int32(43) {
											v129 = v122 - v109
										} else {
											v129 = v109 - v122
										}
										v139 = v129 * int64(257698037760) >> (uint(int64(32)) % 64)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 8))) = v47 - v139
										v145 = v13 + int32(4)
										v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(104))), 0, 8)))
										v147 = F___secs_to_tm(m, v146, v145)
										mBase = m.M
										if v147 < int32(0) {
											v150 = m.G1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = int32(61)
											v158 = int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 40, 4))) = int32(15921811)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 8))) = int64(0)
											v158 = v145
										}
										if v158 == int32(0) {
											v236 = v6
										} else {
											v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
											if base.Ui32(int32(61)) < base.Ui32(v161) {
												v236 = v6
											} else {
												v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
												if base.Ui32(int32(59)) < base.Ui32(v164) {
													v236 = v6
												} else {
													v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4)))
													if base.Ui32(int32(23)) < base.Ui32(v167) {
														v236 = v6
													} else {
														v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4)))
														if base.Ui32(int32(30)) < base.Ui32(v170-int32(1)) {
															v236 = v6
														} else {
															v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4)))
															if base.Ui32(int32(11)) < base.Ui32(v175) {
																v236 = v6
															} else {
																v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 24, 4)))
																if base.Ui32(int32(6)) < base.Ui32(v178) {
																	v236 = v6
																} else {
																	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 28, 4)))
																	if base.Ui32(int32(365)) < base.Ui32(v181) {
																		v236 = v6
																	} else {
																		if l2 == int32(0) {
																			v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
																			v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
																			if v187 < v186 {
																				v236 = int32(0)
																			} else {
																				v189 = int32(1)
																				if v187 != v186 {
																					v236 = v189
																				} else {
																					v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
																					if v175 < v191 {
																						v236 = int32(0)
																					} else {
																						if v191 != v175 {
																							v236 = v189
																						} else {
																							v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
																							if v170 < v194 {
																								v236 = int32(0)
																							} else {
																								if v194 != v170 {
																									v236 = v189
																								} else {
																									v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
																									if v167 < v197 {
																										v236 = int32(0)
																									} else {
																										if v197 != v167 {
																											v236 = v189
																										} else {
																											v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																											if v164 < v200 {
																												v236 = int32(0)
																											} else {
																												if v200 != v164 {
																													v236 = v189
																												} else {
																													v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
																													if v161 < v203 {
																														v236 = int32(0)
																													} else {
																														v236 = v189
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
																		} else {
																			v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
																			v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
																			if v206 < v205 {
																				v236 = int32(0)
																			} else {
																				v208 = int32(1)
																				if v205 != v206 {
																					v236 = v208
																				} else {
																					v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
																					if v210 < v175 {
																						v236 = int32(0)
																					} else {
																						if v210 != v175 {
																							v236 = v208
																						} else {
																							v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
																							if v213 < v170 {
																								v236 = int32(0)
																							} else {
																								if v213 != v170 {
																									v236 = v208
																								} else {
																									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
																									if v216 < v167 {
																										v236 = int32(0)
																									} else {
																										if v216 != v167 {
																											v236 = v208
																										} else {
																											v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																											if v219 < v164 {
																												v236 = int32(0)
																											} else {
																												v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																												if v164 != v221 {
																													v236 = v208
																												} else {
																													v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
																													if v161 <= v223 {
																														v236 = v208
																													} else {
																														v236 = int32(0)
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
												}
											}
										}
									}
								}
							}
						}
					case 1:
						v236 = v6
					default:
						if v58 == int32(90) {
							v139 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 8))) = v47 - v139
							v145 = v13 + int32(4)
							v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(104))), 0, 8)))
							v147 = F___secs_to_tm(m, v146, v145)
							mBase = m.M
							if v147 < int32(0) {
								v150 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = int32(61)
								v158 = int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 40, 4))) = int32(15921811)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 8))) = int64(0)
								v158 = v145
							}
							if v158 == int32(0) {
								v236 = v6
							} else {
								v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
								if base.Ui32(int32(61)) < base.Ui32(v161) {
									v236 = v6
								} else {
									v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
									if base.Ui32(int32(59)) < base.Ui32(v164) {
										v236 = v6
									} else {
										v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4)))
										if base.Ui32(int32(23)) < base.Ui32(v167) {
											v236 = v6
										} else {
											v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4)))
											if base.Ui32(int32(30)) < base.Ui32(v170-int32(1)) {
												v236 = v6
											} else {
												v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4)))
												if base.Ui32(int32(11)) < base.Ui32(v175) {
													v236 = v6
												} else {
													v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 24, 4)))
													if base.Ui32(int32(6)) < base.Ui32(v178) {
														v236 = v6
													} else {
														v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 28, 4)))
														if base.Ui32(int32(365)) < base.Ui32(v181) {
															v236 = v6
														} else {
															if l2 == int32(0) {
																v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
																v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
																if v187 < v186 {
																	v236 = int32(0)
																} else {
																	v189 = int32(1)
																	if v187 != v186 {
																		v236 = v189
																	} else {
																		v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
																		if v175 < v191 {
																			v236 = int32(0)
																		} else {
																			if v191 != v175 {
																				v236 = v189
																			} else {
																				v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
																				if v170 < v194 {
																					v236 = int32(0)
																				} else {
																					if v194 != v170 {
																						v236 = v189
																					} else {
																						v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
																						if v167 < v197 {
																							v236 = int32(0)
																						} else {
																							if v197 != v167 {
																								v236 = v189
																							} else {
																								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																								if v164 < v200 {
																									v236 = int32(0)
																								} else {
																									if v200 != v164 {
																										v236 = v189
																									} else {
																										v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
																										if v161 < v203 {
																											v236 = int32(0)
																										} else {
																											v236 = v189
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
															} else {
																v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
																v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
																if v206 < v205 {
																	v236 = int32(0)
																} else {
																	v208 = int32(1)
																	if v205 != v206 {
																		v236 = v208
																	} else {
																		v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
																		if v210 < v175 {
																			v236 = int32(0)
																		} else {
																			if v210 != v175 {
																				v236 = v208
																			} else {
																				v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
																				if v213 < v170 {
																					v236 = int32(0)
																				} else {
																					if v213 != v170 {
																						v236 = v208
																					} else {
																						v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
																						if v216 < v167 {
																							v236 = int32(0)
																						} else {
																							if v216 != v167 {
																								v236 = v208
																							} else {
																								v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																								if v219 < v164 {
																									v236 = int32(0)
																								} else {
																									v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																									if v164 != v221 {
																										v236 = v208
																									} else {
																										v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
																										if v161 <= v223 {
																											v236 = v208
																										} else {
																											v236 = int32(0)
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
									}
								}
							}
						} else {
							v236 = v6
						}
					}
				}
				m.G0 = v13 + int32(112)
				return v236
			}
		} else {
			v29 = m.G0
			v31 = v29 - int32(16)
			m.G0 = v31
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 8))) = int64(0)
			v36 = int64(1000000000)
			v39 = F___wasi_clock_time_get(m, int32(0), v36, v31+int32(8))
			mBase = m.M
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 8)))
			v42 = base.I64_div_u_s(v40, v36)
			m.G0 = v31 + int32(16)
			v47 = v42
			v53 = F_ExtractDate(m, l0, l1, v13+int32(56), v13+int32(52), l4)
			mBase = m.M
			if v53 == int32(0) {
				v236 = v6
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4)))
				v57 = l0 + v56
				v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
				switch v58 - int32(43) {
				case 0, 2:
					v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(1))), 0, 1))))
					if base.Ui32((v66-int32(58))&int32(255)) < base.Ui32(int32(246)) {
						v236 = v6
					} else {
						v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(2))), 0, 1))))
						if base.Ui32((v75-int32(58))&int32(255)) < base.Ui32(int32(246)) {
							v236 = v6
						} else {
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(3))), 0, 1))))
							if base.Ui32((v84-int32(58))&int32(255)) < base.Ui32(int32(246)) {
								v236 = v6
							} else {
								v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(4))), 0, 1))))
								if base.Ui32((v93-int32(58))&int32(255)) < base.Ui32(int32(246)) {
									v236 = v6
								} else {
									v101 = int64(255)
									v103 = int64(10)
									v109 = int64(528)
									v122 = (base.I64_extend_i32_u(v66)&v101*v103+base.I64_extend_i32_u(v75)&v101-v109)*int64(60) + base.I64_extend_i32_u(v84)&v101*v103 + base.I64_extend_i32_u(v93)&v101
									if v58 == int32(43) {
										v129 = v122 - v109
									} else {
										v129 = v109 - v122
									}
									v139 = v129 * int64(257698037760) >> (uint(int64(32)) % 64)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 8))) = v47 - v139
									v145 = v13 + int32(4)
									v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(104))), 0, 8)))
									v147 = F___secs_to_tm(m, v146, v145)
									mBase = m.M
									if v147 < int32(0) {
										v150 = m.G1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = int32(61)
										v158 = int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 40, 4))) = int32(15921811)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 8))) = int64(0)
										v158 = v145
									}
									if v158 == int32(0) {
										v236 = v6
									} else {
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
										if base.Ui32(int32(61)) < base.Ui32(v161) {
											v236 = v6
										} else {
											v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
											if base.Ui32(int32(59)) < base.Ui32(v164) {
												v236 = v6
											} else {
												v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4)))
												if base.Ui32(int32(23)) < base.Ui32(v167) {
													v236 = v6
												} else {
													v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4)))
													if base.Ui32(int32(30)) < base.Ui32(v170-int32(1)) {
														v236 = v6
													} else {
														v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4)))
														if base.Ui32(int32(11)) < base.Ui32(v175) {
															v236 = v6
														} else {
															v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 24, 4)))
															if base.Ui32(int32(6)) < base.Ui32(v178) {
																v236 = v6
															} else {
																v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 28, 4)))
																if base.Ui32(int32(365)) < base.Ui32(v181) {
																	v236 = v6
																} else {
																	if l2 == int32(0) {
																		v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
																		v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
																		if v187 < v186 {
																			v236 = int32(0)
																		} else {
																			v189 = int32(1)
																			if v187 != v186 {
																				v236 = v189
																			} else {
																				v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
																				if v175 < v191 {
																					v236 = int32(0)
																				} else {
																					if v191 != v175 {
																						v236 = v189
																					} else {
																						v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
																						if v170 < v194 {
																							v236 = int32(0)
																						} else {
																							if v194 != v170 {
																								v236 = v189
																							} else {
																								v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
																								if v167 < v197 {
																									v236 = int32(0)
																								} else {
																									if v197 != v167 {
																										v236 = v189
																									} else {
																										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																										if v164 < v200 {
																											v236 = int32(0)
																										} else {
																											if v200 != v164 {
																												v236 = v189
																											} else {
																												v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
																												if v161 < v203 {
																													v236 = int32(0)
																												} else {
																													v236 = v189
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
																	} else {
																		v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
																		v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
																		if v206 < v205 {
																			v236 = int32(0)
																		} else {
																			v208 = int32(1)
																			if v205 != v206 {
																				v236 = v208
																			} else {
																				v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
																				if v210 < v175 {
																					v236 = int32(0)
																				} else {
																					if v210 != v175 {
																						v236 = v208
																					} else {
																						v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
																						if v213 < v170 {
																							v236 = int32(0)
																						} else {
																							if v213 != v170 {
																								v236 = v208
																							} else {
																								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
																								if v216 < v167 {
																									v236 = int32(0)
																								} else {
																									if v216 != v167 {
																										v236 = v208
																									} else {
																										v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																										if v219 < v164 {
																											v236 = int32(0)
																										} else {
																											v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																											if v164 != v221 {
																												v236 = v208
																											} else {
																												v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
																												if v161 <= v223 {
																													v236 = v208
																												} else {
																													v236 = int32(0)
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
											}
										}
									}
								}
							}
						}
					}
				case 1:
					v236 = v6
				default:
					if v58 == int32(90) {
						v139 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 8))) = v47 - v139
						v145 = v13 + int32(4)
						v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(104))), 0, 8)))
						v147 = F___secs_to_tm(m, v146, v145)
						mBase = m.M
						if v147 < int32(0) {
							v150 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = int32(61)
							v158 = int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 40, 4))) = int32(15921811)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 8))) = int64(0)
							v158 = v145
						}
						if v158 == int32(0) {
							v236 = v6
						} else {
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
							if base.Ui32(int32(61)) < base.Ui32(v161) {
								v236 = v6
							} else {
								v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
								if base.Ui32(int32(59)) < base.Ui32(v164) {
									v236 = v6
								} else {
									v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4)))
									if base.Ui32(int32(23)) < base.Ui32(v167) {
										v236 = v6
									} else {
										v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4)))
										if base.Ui32(int32(30)) < base.Ui32(v170-int32(1)) {
											v236 = v6
										} else {
											v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 16, 4)))
											if base.Ui32(int32(11)) < base.Ui32(v175) {
												v236 = v6
											} else {
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 24, 4)))
												if base.Ui32(int32(6)) < base.Ui32(v178) {
													v236 = v6
												} else {
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 28, 4)))
													if base.Ui32(int32(365)) < base.Ui32(v181) {
														v236 = v6
													} else {
														if l2 == int32(0) {
															v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
															v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
															if v187 < v186 {
																v236 = int32(0)
															} else {
																v189 = int32(1)
																if v187 != v186 {
																	v236 = v189
																} else {
																	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
																	if v175 < v191 {
																		v236 = int32(0)
																	} else {
																		if v191 != v175 {
																			v236 = v189
																		} else {
																			v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
																			if v170 < v194 {
																				v236 = int32(0)
																			} else {
																				if v194 != v170 {
																					v236 = v189
																				} else {
																					v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
																					if v167 < v197 {
																						v236 = int32(0)
																					} else {
																						if v197 != v167 {
																							v236 = v189
																						} else {
																							v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																							if v164 < v200 {
																								v236 = int32(0)
																							} else {
																								if v200 != v164 {
																									v236 = v189
																								} else {
																									v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
																									if v161 < v203 {
																										v236 = int32(0)
																									} else {
																										v236 = v189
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
														} else {
															v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
															v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4)))
															if v206 < v205 {
																v236 = int32(0)
															} else {
																v208 = int32(1)
																if v205 != v206 {
																	v236 = v208
																} else {
																	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4)))
																	if v210 < v175 {
																		v236 = int32(0)
																	} else {
																		if v210 != v175 {
																			v236 = v208
																		} else {
																			v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
																			if v213 < v170 {
																				v236 = int32(0)
																			} else {
																				if v213 != v170 {
																					v236 = v208
																				} else {
																					v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
																					if v216 < v167 {
																						v236 = int32(0)
																					} else {
																						if v216 != v167 {
																							v236 = v208
																						} else {
																							v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																							if v219 < v164 {
																								v236 = int32(0)
																							} else {
																								v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
																								if v164 != v221 {
																									v236 = v208
																								} else {
																									v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
																									if v161 <= v223 {
																										v236 = v208
																									} else {
																										v236 = int32(0)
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
								}
							}
						}
					} else {
						v236 = v6
					}
				}
			}
			m.G0 = v13 + int32(112)
			return v236
		}
	}
}
func F_wc_ed25519ctx_verify_msg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	v10 = F_wc_ed25519_verify_msg_ex(m, l0, l1, l2, l3, l4, l5, int32(0), l6, l7)
	return v10
}
func F_wc_strsep(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	v3 = int32(0)
	if l0 == v3 {
		v68 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v68
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v12 == int32(0) {
		v68 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if v15 == int32(0) {
		v61 = v3
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v61
	v68 = v12
	goto L1
L5:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v18 == int32(0) {
		v61 = v3
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v25 = v15
	v26 = v12
	goto L7
L7:
	;
	v35 = l1 + int32(1)
	v36 = v18
	goto L10
L8:
	;
	v61 = v3
	goto L4
L9:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	if v53 != 0 {
		v25 = v53
		v26 = v26 + int32(1)
		goto L7
	} else {
		goto L16
	}
L10:
	;
	if v36&int32(255) != v25&int32(255) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v49 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v49)
	v61 = v26 + int32(1)
	goto L4
L12:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v46 != 0 {
		v35 = v35 + int32(1)
		v36 = v46
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	goto L9
L16:
	;
	goto L8
}
