package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_DecodeRsaPssParams(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func F_RsaEnc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v10 = F_wc_RsaPublicEncrypt(m, l1, l2, l3, v8, l5, v9)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		if int32(0) < v10 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v10
			v18 = int32(0)
		} else {
			v18 = v10
		}
		return v18
	}
}
func F_RsaMGF(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v146 int32
	_ = v146
	v7 = int32(-173)
	v9 = l0 - int32(1)
	if base.Ui32(int32(25)) < base.Ui32(v9) {
		v146 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v146
L2:
	;
	if int32(base.Ui32(int32(33554495))>>(uint(v9)%32))&int32(1) == int32(0) {
		v146 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(15989288))), 0, 1))))
	v21 = int32(0)
	v29 = m.G0
	v31 = v29 - int32(1024)
	m.G0 = v31
	v33 = F_wc_HashGetDigestSize(m, v20)
	mBase = m.M
	if v33 < v21 {
		v135 = v33
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v146 = v135
	goto L1
L5:
	;
	m.G0 = v31 + int32(1024)
	goto L4
L6:
	;
	v36 = int32(68)
	v40 = l2 + int32(4)
	if base.B2i32(base.Ui32(v33) < base.Ui32(int32(69)))&base.B2i32(base.Ui32(v40) <= base.Ui32(v36)) != 0 {
		v49 = v36
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v50 = l2 + v31
	if v33 != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	if base.Ui32(v33) < base.Ui32(v40) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v45 = v40
	goto L11
L10:
	;
	v45 = v33
	goto L11
L11:
	;
	if base.Ui32(v45) <= base.Ui32(int32(1024)) {
		v49 = v45
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v135 = int32(-173)
	goto L5
L13:
	;
	v52 = v33 - int32(1)
	v60 = v21
	v61 = v21
	goto L16
L14:
	;
	goto L15
L15:
	;
	if l4 != 0 {
		goto L32
	} else {
		goto L33
	}
L16:
	;
	if l2 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v135 = int32(0)
	goto L5
L18:
	;
	base.MemoryCopy(m, v31, l1, l2)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v72 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(base.Ui32((v60^base.I32_rotr(v60, int32(16)))&int32(-16711936))>>(uint(v72)%32)) ^ base.I32_rotr(v60, v72)
	v78 = F_wc_Hash(m, v20, v31, v40, v31, v49)
	mBase = m.M
	if v78 != 0 {
		v135 = v78
		goto L5
	} else {
		goto L21
	}
L21:
	;
	if base.Ui32(v61) < base.Ui32(l4) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v84 = l4 + (v61 ^ int32(-1))
	if base.Ui32(v84) < base.Ui32(v52) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v93 = v61
	goto L24
L24:
	;
	if base.Ui32(v93) < base.Ui32(l4) {
		v60 = v60 + int32(1)
		v61 = v93
		goto L16
	} else {
		goto L31
	}
L25:
	;
	v86 = v84
	goto L27
L26:
	;
	v86 = v52
	goto L27
L27:
	;
	v88 = v86 + int32(1)
	if v88 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	base.MemoryCopy(m, l3+v61, v31, v88)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v93 = v88 + v61
	goto L24
L31:
	;
	goto L17
L32:
	;
	v103 = v21
	goto L35
L33:
	;
	goto L34
L34:
	;
	if l2 != 0 {
		goto L41
	} else {
		goto L42
	}
L35:
	;
	if l2 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v135 = v123
	goto L5
L37:
	;
	base.MemoryCopy(m, v31, l1, l2)
	goto L39
L38:
	;
	goto L39
L39:
	;
	v115 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(base.Ui32((v103^base.I32_rotr(v103, int32(16)))&int32(-16711936))>>(uint(v115)%32)) ^ base.I32_rotr(v103, v115)
	v123 = F_wc_Hash(m, v20, v31, v40, v31, v49)
	mBase = m.M
	if v123 == int32(0) {
		v103 = v103 + int32(1)
		goto L35
	} else {
		goto L40
	}
L40:
	;
	goto L36
L41:
	;
	base.MemoryCopy(m, v31, l1, l2)
	goto L43
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(0)
	v129 = F_wc_Hash(m, v20, v31, v40, v31, v49)
	mBase = m.M
	v135 = v129
	goto L5
}
func F_RsaPublicEncryptEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v294 int32
	_ = v294
	v18 = int32(-173)
	if l0 == int32(0) {
		v294 = v18
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v294
L2:
	;
	if l1 == int32(0) {
		v294 = v18
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v294 = v18
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l4 == int32(0) {
		v294 = v18
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v28 = int32(0)
	if l4 == v28 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if l3 < v88 {
		v294 = int32(-131)
		goto L1
	} else {
		goto L26
	}
L7:
	;
	v88 = int32(0)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if v34 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v88 = (v78 + int32(7)) >> (uint(int32(3)) % 32)
	goto L6
L11:
	;
	v78 = v28
	goto L10
L12:
	;
	goto L13
L13:
	;
	v46 = v34<<(uint(int32(2))%32) + l4 + int32(4)
	v48 = v34 << (uint(int32(5)) % 32)
	v49 = v34 + int32(1)
	goto L15
L14:
	;
	if base.Ui32(v50) <= base.Ui32(int32(65535)) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v50 != 0 {
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v78 = int32(0)
	goto L10
L17:
	;
	v56 = v49 - int32(1)
	if int32(2) <= v56 {
		v46 = v46 - int32(4)
		v48 = v48 - int32(32)
		v49 = v56
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v78 = v48 - base.I32_clz(v50)
	goto L10
L20:
	;
	goto L21
L21:
	;
	if v50 < int32(0) {
		v78 = v48
		goto L10
	} else {
		goto L22
	}
L22:
	;
	v67 = v50
	v68 = v48
	goto L23
L23:
	;
	v70 = int32(1)
	v71 = v68 - v70
	v73 = v67 << (uint(v70) % 32)
	if int32(0) <= v73 {
		v67 = v73
		v68 = v71
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v78 = v71
	goto L10
L25:
	;
	goto L24
L26:
	;
	if base.Ui32(v88-int32(1025)) < base.Ui32(int32(-1014)) {
		v294 = int32(-234)
		goto L1
	} else {
		goto L27
	}
L27:
	;
	v95 = int32(-131)
	if base.Ui32(v88-int32(11)) < base.Ui32(l1) {
		v294 = v95
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16492, 4)))
	switch v100 {
	case 0, 1:
		goto L33
	case 2:
		goto L32
	case 3:
		goto L31
	default:
		v192 = int32(-192)
		goto L29
	}
L29:
	;
	v193 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16492, 4))) = v193
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16484, 4)))
	if v195 == v193 {
		goto L62
	} else {
		goto L63
	}
L30:
	;
	v188 = int32(-108)
	if v187 == v188 {
		v294 = v188
		goto L1
	} else {
		goto L61
	}
L31:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16496, 4)))
	v187 = v186
	goto L30
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16496, 4))) = l3
	v174 = F_wc_RsaFunction_ex(m, l2, v88, l2, l4+int32(16496), l5, l4, l13, int32(1))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L55
	} else {
		goto L58
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16492, 4))) = int32(1)
	if l4 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v161 = F_wc_RsaPad_ex(m, l0, l1, l2, v88, l6, l13, l7, l8, l9, l10, l11, l12, v160, v95)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L55
	} else {
		goto L56
	}
L35:
	;
	v160 = int32(0)
	goto L34
L36:
	;
	goto L37
L37:
	;
	v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 2))))
	if v109 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v160 = int32(0)
	goto L34
L39:
	;
	goto L40
L40:
	;
	v122 = v109<<(uint(int32(2))%32) + l4 + int32(4)
	v124 = v109 << (uint(int32(5)) % 32)
	v125 = v109 + int32(1)
	goto L42
L41:
	;
	if base.Ui32(v126) <= base.Ui32(int32(65535)) {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	if v126 != 0 {
		goto L41
	} else {
		goto L44
	}
L43:
	;
	v160 = int32(0)
	goto L34
L44:
	;
	v132 = v125 - int32(1)
	if int32(2) <= v132 {
		v122 = v122 - int32(4)
		v124 = v124 - int32(32)
		v125 = v132
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v160 = v124 - base.I32_clz(v126)
	goto L34
L47:
	;
	goto L48
L48:
	;
	if int32(0) <= v126 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v143 = v126
	v144 = v124
	goto L52
L50:
	;
	v154 = v124
	goto L51
L51:
	;
	v160 = v154
	goto L34
L52:
	;
	v146 = int32(1)
	v147 = v144 - v146
	v149 = v143 << (uint(v146) % 32)
	if int32(0) <= v149 {
		v143 = v149
		v144 = v147
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v154 = v147
	goto L51
L54:
	;
	goto L53
L55:
	;
	return int32(0)
L56:
	;
	if v161 < int32(0) {
		v187 = v161
		goto L30
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16492, 4))) = int32(2)
	goto L32
L58:
	;
	if base.B2i32(v174 < int32(0))&base.B2i32(v174 != int32(-108)) != 0 {
		v187 = v174
		goto L30
	} else {
		goto L59
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16492, 4))) = int32(3)
	if v174 < int32(0) {
		v187 = v174
		goto L30
	} else {
		goto L60
	}
L60:
	;
	goto L31
L61:
	;
	v192 = v187
	goto L29
L62:
	;
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16504, 1))))
	if v280 != 0 {
		goto L89
	} else {
		goto L90
	}
L63:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16496, 4)))
	if v198 == int32(0) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16488, 4)))
	if v201&int32(-2) != int32(2) {
		goto L62
	} else {
		goto L65
	}
L65:
	;
	v206 = base.AtomicFence(m)
	if v195&int32(3) == int32(0) {
		v254 = v198
		v256 = v195
		goto L66
	} else {
		goto L67
	}
L66:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v254) {
		goto L80
	} else {
		goto L81
	}
L67:
	;
	v211 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))) = uint8(v211)
	v213 = int32(1)
	v214 = v198 - v213
	v216 = v195 + v213
	if v216&int32(3) == v211 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v254 = v214
	v256 = v216
	goto L66
L69:
	;
	goto L70
L70:
	;
	if v214 == int32(0) {
		goto L62
	} else {
		goto L71
	}
L71:
	;
	v223 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 1, 1))) = uint8(v223)
	v225 = int32(2)
	v226 = v198 - v225
	v228 = v195 + v225
	if v228&int32(3) == v223 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v254 = v226
	v256 = v228
	goto L66
L73:
	;
	goto L74
L74:
	;
	if v226 == int32(0) {
		goto L62
	} else {
		goto L75
	}
L75:
	;
	v235 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 2, 1))) = uint8(v235)
	v237 = int32(3)
	v238 = v198 - v237
	v240 = v195 + v237
	if v240&v237 == v235 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v254 = v238
	v256 = v240
	goto L66
L77:
	;
	goto L78
L78:
	;
	if v238 == int32(0) {
		goto L62
	} else {
		goto L79
	}
L79:
	;
	v247 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 3, 1))) = uint8(v247)
	v249 = int32(4)
	v254 = v198 - v249
	v256 = v195 + v249
	goto L66
L80:
	;
	v260 = v254 & int32(-4)
	if v260 != 0 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	v267 = v254
	v268 = v256
	goto L82
L82:
	;
	if v267 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	base.MemoryFill(m, v256, int32(0), v260)
	goto L85
L84:
	;
	goto L85
L85:
	;
	v267 = v254 & int32(3)
	v268 = v260 + v256
	goto L82
L86:
	;
	v275 = base.AtomicFence(m)
	goto L62
L87:
	;
	if v267 == int32(0) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	base.MemoryFill(m, v268, int32(0), v267)
	goto L86
L89:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16484, 4)))
	if v281 != 0 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L91
L91:
	;
	v287 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16496, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16484, 4))) = v287
	v294 = v192
	goto L1
L92:
	;
	F_wolfSSL_Free(m, v281)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L55
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v284 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16504, 1))) = uint8(v284)
	goto L91
L95:
	;
	goto L94
}
