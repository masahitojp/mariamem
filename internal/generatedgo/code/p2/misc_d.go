package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_DecodeExtKeyUsage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v217 int32
	_ = v217
	var v219, v219__h uint64
	_, _ = v219, v219__h
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v292 int32
	_ = v292
	v8 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(32)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v8
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v8)
	v27 = int32(-140)
	if l1 == v8 {
		v292 = v27
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(32)
	return v292
L2:
	;
	if l1 == int32(1) {
		v292 = v27
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v32 != int32(48) {
		v292 = v27
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v35 = int32(2)
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	v37 = base.I32_extend8_s(v36)
	if v37 < int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v41 = v36 & int32(127)
	if v37 != int32(-128) {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	v186 = v35
	v187 = v36
	goto L7
L7:
	;
	if v186+v187 != l1 {
		v292 = v27
		goto L1
	} else {
		goto L33
	}
L8:
	;
	if v170 < int32(0) {
		v292 = v27
		goto L1
	} else {
		goto L31
	}
L9:
	;
	v65 = int32(3)
	v66 = v36 & v65
	if base.Ui32(v41-int32(1)) < base.Ui32(v65) {
		goto L21
	} else {
		goto L22
	}
L10:
	;
	v59 = int32(3)
	if base.Ui32(l1) < base.Ui32(v59) {
		v292 = v27
		goto L1
	} else {
		goto L18
	}
L11:
	;
	if v41 == int32(1) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	v54 = v8
	goto L13
L13:
	;
	v56 = v41 + int32(2)
	if base.Ui32(l1) < base.Ui32(v56) {
		v292 = v27
		goto L1
	} else {
		goto L16
	}
L14:
	;
	if base.Ui32(int32(4)) < base.Ui32(v41) {
		v292 = v27
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v54 = int32(1) << (uint(v41<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L13
L16:
	;
	if v41 != 0 {
		v63 = v54
		v64 = v56
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v169 = v35
	v170 = int32(0)
	v175 = v54
	goto L8
L18:
	;
	v63 = int32(128)
	v64 = v59
	goto L9
L19:
	;
	v169 = v64
	v170 = v156
	v175 = v63
	goto L8
L20:
	;
	v133 = v125 + l0
	v134 = v118
	v138 = v66
	goto L28
L21:
	;
	v118 = int32(0)
	v125 = int32(2)
	goto L20
L22:
	;
	goto L23
L23:
	;
	v82 = int32(0)
	goto L24
L24:
	;
	v91 = v82 + int32(4)
	if v36&int32(124) != v91 {
		v82 = v91
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v91-int32(2))), 0, 4)))
	v102 = int32(8)
	v106 = int32(base.Ui32((v96^base.I32_rotr(v96, int32(16)))&int32(-16711936))>>(uint(v102)%32)) ^ base.I32_rotr(v96, v102)
	if v66 == int32(0) {
		v156 = v106
		goto L19
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	v118 = v106
	v125 = v82 + int32(6)
	goto L20
L28:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	v144 = v141 | v134<<(uint(int32(8))%32)
	v145 = int32(1)
	v148 = v138 - v145
	if v148 != 0 {
		v133 = v133 + v145
		v134 = v144
		v138 = v148
		goto L28
	} else {
		goto L30
	}
L29:
	;
	v156 = v144
	goto L19
L30:
	;
	goto L29
L31:
	;
	if base.Ui32(v170) < base.Ui32(v175) {
		v292 = v27
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v186 = v169
	v187 = v170
	goto L7
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = v186
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l0 + v186
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v187
	if base.Ui32(v186) < base.Ui32(l1) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	goto L37
L35:
	;
	goto L36
L36:
	;
	v292 = int32(0)
	goto L1
L37:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = int64(0)
	v217 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = v217
	v219, v219__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v17, v217, v219, v219__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(21)
	v229 = F_GetASN_Items(m, int32(15940818), v17, int32(1), v217, l0, v17+int32(28), l1)
	mBase = m.M
	if v229 != int32(-148) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L36
L39:
	;
	if v229 != 0 {
		v292 = v229
		goto L1
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	if base.Ui32(v267) < base.Ui32(l1) {
		goto L37
	} else {
		goto L61
	}
L42:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	if v232 <= int32(100794669) {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v262 + int32(1)
	goto L41
L44:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	v260 = v258 | v259
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v260)
	goto L43
L45:
	;
	v258 = int32(64)
	goto L44
L46:
	;
	v258 = int32(16)
	goto L44
L47:
	;
	if v232 == int32(14294442) {
		v258 = int32(1)
		goto L44
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if v232 <= int32(201457965) {
		goto L54
	} else {
		goto L55
	}
L50:
	;
	if v232 == int32(16908590) {
		goto L46
	} else {
		goto L51
	}
L51:
	;
	if v232 != int32(67240238) {
		goto L43
	} else {
		goto L52
	}
L52:
	;
	v258 = int32(2)
	goto L44
L53:
	;
	v258 = int32(8)
	goto L44
L54:
	;
	if v232 == int32(100794670) {
		goto L53
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	if v232 == int32(201457966) {
		goto L45
	} else {
		goto L59
	}
L57:
	;
	if v232 != int32(117571886) {
		goto L43
	} else {
		goto L58
	}
L58:
	;
	v258 = int32(4)
	goto L44
L59:
	;
	if v232 != int32(218235182) {
		goto L43
	} else {
		goto L60
	}
L60:
	;
	v258 = int32(32)
	goto L44
L61:
	;
	goto L38
}
func F_DecodePolicyOID(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	v5 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	v17 = int32(-173)
	if base.Ui32(l1) < base.Ui32(int32(4)) {
		v127 = v17
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(32)
	return v127
L2:
	;
	if l0 == int32(0) {
		v127 = v17
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v127 = v17
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if base.Ui32(l3-int32(128)) < base.Ui32(int32(-126)) {
		v127 = v17
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v29 = int32(40)
	v30 = base.I32_div_u_s(v28, v29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = (v28 - v30*v29) & int32(255)
	v38 = int32(-132)
	v42 = F_snprintf(m, l0, l1, int32(8429337), v15+int32(16))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	if v42 < int32(0) {
		v127 = v38
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if base.Ui32(l1) <= base.Ui32(v42) {
		v106 = v42
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v115 = v106 - base.B2i32(l1 == v106)
	v117 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v115)), 0, 1))) = uint8(v117)
	v127 = v115
	goto L1
L10:
	;
	v54 = v42
	v56 = int32(2)
	v57 = v5
	v59 = v5
	goto L11
L11:
	;
	v65 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v56-int32(1))), 0, 1))))
	v67 = v65 & int32(255)
	if v65 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v106 = v93
	goto L9
L13:
	;
	if base.Ui32(l3) <= base.Ui32(v56) {
		v106 = v93
		goto L9
	} else {
		goto L23
	}
L14:
	;
	if v59 == int32(4) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v57 + v67
	v83 = l1 - v54
	v85 = F_snprintf(m, l0+v54, v83, int32(8429339), v15)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L6
	} else {
		goto L20
	}
L17:
	;
	v127 = int32(-144)
	goto L1
L18:
	;
	goto L19
L19:
	;
	v93 = v54
	v95 = v59 + int32(1)
	v97 = (v67&int32(127) + v57) << (uint(int32(7)) % 32)
	goto L13
L20:
	;
	if v85 < int32(0) {
		v127 = v38
		goto L1
	} else {
		goto L21
	}
L21:
	;
	if base.Ui32(v83) < base.Ui32(v85) {
		v127 = v38
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v91 = int32(0)
	v93 = v54 + v85
	v95 = v91
	v97 = v91
	goto L13
L23:
	;
	if base.Ui32(v93) < base.Ui32(l1) {
		v54 = v93
		v56 = v56 + int32(1)
		v57 = v97
		v59 = v95
		goto L11
	} else {
		goto L24
	}
L24:
	;
	goto L12
}
func F_DeriveHandshakeSecret(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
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
	var v123 int32
	_ = v123
	var v124, v124__h uint64
	_, _ = v124, v124__h
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	v5, v5__h = 0x0, 0x0
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = int32(-173)
	if l0 == int32(0) {
		v134 = v10
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		if v13 == int32(0) {
			v134 = v10
		} else {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
			v22 = m.G0
			v24 = v22 - int32(288)
			m.G0 = v24
			switch v18 - int32(4) {
			case 0:
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
				v31 = F_wc_InitSha256_ex(m, v24, v29, v30)
				mBase = m.M
				if v31 != 0 {
					v80 = v31
				} else {
					v32 = int32(0)
					v34 = F_wc_Sha256Update(m, v24, v32, v32)
					mBase = m.M
					if v34 == v32 {
						v39 = F_wc_Sha256Final(m, v24, v24+int32(224))
						mBase = m.M
						v40 = v39
					} else {
						v40 = v34
					}
					F_wc_Sha224Free(m, v24)
					mBase = m.M
					v59 = v40
					v60 = int32(6)
					v61 = int32(32)
					if v59 != 0 {
						v80 = v59
					} else {
						v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
						if v62 != int32(4) {
							v80 = int32(-326)
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
							v78 = F_wc_Tls13_HKDF_Expand_Label_ex(m, v8, v61, v13+int32(117), v61, int32(15930920), int32(6), int32(15930927), int32(7), v24+int32(224), v61, v60, v74, v77)
							mBase = m.M
							v80 = v78
						}
					}
				}
			case 1:
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
				v46 = F_wc_InitSha384_ex(m, v24, v44, v45)
				mBase = m.M
				if v46 != 0 {
					v80 = v46
				} else {
					v47 = int32(0)
					v49 = F_wc_Sha512Update(m, v24, v47, v47)
					mBase = m.M
					if v49 == v47 {
						v54 = F_wc_Sha384Final(m, v24, v24+int32(224))
						mBase = m.M
						v55 = v54
					} else {
						v55 = v49
					}
					F_wc_Sha512Free(m, v24)
					mBase = m.M
					v59 = v55
					v60 = int32(7)
					v61 = int32(48)
					if v59 != 0 {
						v80 = v59
					} else {
						v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
						if v62 != int32(4) {
							v80 = int32(-326)
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
							v78 = F_wc_Tls13_HKDF_Expand_Label_ex(m, v8, v61, v13+int32(117), v61, int32(15930920), int32(6), int32(15930927), int32(7), v24+int32(224), v61, v60, v74, v77)
							mBase = m.M
							v80 = v78
						}
					}
				}
			default:
				v80 = int32(-232)
			}
			m.G0 = v24 + int32(288)
			if v80 == int32(0) {
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
				v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
				v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
				if v94 == int32(5) {
					v97 = int32(7)
				} else {
					v97 = int32(0)
				}
				if v94 == int32(4) {
					v100 = int32(6)
				} else {
					v100 = v97
				}
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
				switch v100 - int32(6) {
				case 0:
					v114 = int32(32)
					if v90 != 0 {
						v117 = v90
					} else {
						if v114 != 0 {
							base.MemoryFill(m, v88, int32(0), v114)
						} else {
						}
						v117 = v114
					}
					v118 = F_wc_HKDF_Extract_ex(m, v100, v8, v89, v88, v117, v88, v103, v106)
					mBase = m.M
					v120 = v118
				case 1:
					v114 = int32(48)
					if v90 != 0 {
						v117 = v90
					} else {
						if v114 != 0 {
							base.MemoryFill(m, v88, int32(0), v114)
						} else {
						}
						v117 = v114
					}
					v118 = F_wc_HKDF_Extract_ex(m, v100, v8, v89, v88, v117, v88, v103, v106)
					mBase = m.M
					v120 = v118
				default:
					v120 = int32(-173)
				}
				v121 = v120
			} else {
				v121 = v80
			}
			v123 = base.AtomicFence(m)
			v124, v124__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v8, int32(48), v124, v124__h)
			base.Simd_p_v128_store(m, v8, int32(32), v5, v5__h)
			base.Simd_p_v128_store(m, v8, int32(16), v5, v5__h)
			base.Simd_p_v128_store(m, v8, int32(0), v5, v5__h)
			v133 = base.AtomicFence(m)
			v134 = v121
		}
	}
	m.G0 = v8 - int32(-64)
	return v134
}
func F_DhAgree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	if l1 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v173
L2:
	;
	if v128 != 0 {
		goto L44
	} else {
		goto L45
	}
L3:
	;
	v19 = int32(0)
	v22 = int32(-98)
	if l5 == v19 {
		v119 = v22
		goto L11
	} else {
		goto L12
	}
L4:
	;
	if l9 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v14 = l8
	goto L7
L6:
	;
	v14 = int32(0)
	goto L7
L7:
	;
	if v14 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v15 = int32(0)
	v18 = F__ffc_validate_public_key(m, l1, l4, l5, v15, v15, int32(1))
	mBase = m.M
	goto L9
L9:
	;
	v128 = v18
	goto L2
L10:
	;
	v128 = v127
	goto L2
L11:
	;
	v127 = v119
	goto L10
L12:
	;
	v29 = v19
	goto L13
L13:
	;
	v32 = l4 + v29
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v33 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if l5 == v29 {
		v119 = v22
		goto L11
	} else {
		goto L19
	}
L15:
	;
	v37 = v29 + int32(1)
	if l5 != v37 {
		v29 = v37
		goto L13
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	goto L14
L18:
	;
	v119 = v22
	goto L11
L19:
	;
	if v29 == l5-int32(1) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v43 == int32(1) {
		v119 = v22
		goto L11
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if v29 == l5-l9 {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	goto L22
L24:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v100+v29)), 0, 1))))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+v100)), 0, 1))))
	if base.Ui32(v110) < base.Ui32(v108) {
		goto L41
	} else {
		goto L42
	}
L25:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+l4+v29)), 0, 1))))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+v50)), 0, 1))))
	if v90 == v92 {
		v119 = v22
		goto L11
	} else {
		goto L39
	}
L26:
	;
	if v50 != v76 {
		v100 = v76
		goto L24
	} else {
		goto L38
	}
L27:
	;
	v48 = int32(0)
	v50 = l9 - int32(1)
	if v50 == v48 {
		v76 = v48
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	if base.Ui32(l9) < base.Ui32(l5-v29) {
		goto L35
	} else {
		goto L36
	}
L30:
	;
	v56 = v48
	goto L31
L31:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v32)), 0, 1))))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+v56)), 0, 1))))
	if v61 != v63 {
		v76 = v56
		goto L26
	} else {
		goto L33
	}
L32:
	;
	v84 = v50
	goto L25
L33:
	;
	v66 = v56 + int32(1)
	if v50 != v66 {
		v56 = v66
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v72 = int32(-98)
	goto L37
L36:
	;
	v72 = int32(0)
	goto L37
L37:
	;
	v119 = v72
	goto L11
L38:
	;
	v84 = v76
	goto L25
L39:
	;
	if v92-int32(1) == v90 {
		v119 = v22
		goto L11
	} else {
		goto L40
	}
L40:
	;
	v100 = v84
	goto L24
L41:
	;
	v112 = int32(-98)
	goto L43
L42:
	;
	v112 = int32(0)
	goto L43
L43:
	;
	v127 = v112
	goto L10
L44:
	;
	v129 = int32(-342)
	if l0 == int32(0) {
		v173 = v129
		goto L1
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v159 = int32(-173)
	if l1 == int32(0) {
		v172 = v159
		goto L56
	} else {
		goto L57
	}
L47:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
	if v132 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v154 = F_SendAlert_ex(m, l0, int32(2), int32(47))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L50
	} else {
		goto L54
	}
L49:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
	v138 = F_SendAlert_ex(m, l0, v132, v135)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	return int32(0)
L51:
	;
	if v138 == int32(0) {
		goto L48
	} else {
		goto L52
	}
L52:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
	if v144 == int32(2) {
		v173 = v129
		goto L1
	} else {
		goto L53
	}
L53:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934639)
	return int32(-342)
L54:
	;
	return int32(-342)
L55:
	;
	v173 = v172
	goto L1
L56:
	;
	goto L55
L57:
	;
	if l6 == int32(0) {
		v172 = v159
		goto L56
	} else {
		goto L58
	}
L58:
	;
	if l7 == int32(0) {
		v172 = v159
		goto L56
	} else {
		goto L59
	}
L59:
	;
	if l2 == int32(0) {
		v172 = v159
		goto L56
	} else {
		goto L60
	}
L60:
	;
	if l4 == int32(0) {
		v172 = v159
		goto L56
	} else {
		goto L61
	}
L61:
	;
	v171 = F_wc_DhAgree_Sync(m, l1, l6, l7, l2, l3, l4, l5, int32(0))
	mBase = m.M
	v172 = v171
	goto L56
}
func F_DhGenKeyPair(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v8 = int32(-173)
	if l0 == int32(0) {
		v18 = v8
		return v18
	} else {
		if l1 == int32(0) {
			v18 = v8
			return v18
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v14 = F_wc_DhGenerateKeyPair(m, l1, v13, l2, l3, l4, l5)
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
func F__DhSetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v182 int64
	_ = v182
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int64
	_ = v215
	var v216 int64
	_ = v216
	var v218 int64
	_ = v218
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int64
	_ = v225
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v400 int32
	_ = v400
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v469 int64
	_ = v469
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v485 int32
	_ = v485
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v502 int64
	_ = v502
	var v503 int64
	_ = v503
	var v505 int64
	_ = v505
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int64
	_ = v512
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v536 int32
	_ = v536
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v619 int32
	_ = v619
	var v625 int32
	_ = v625
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v652 int32
	_ = v652
	var v665 int32
	_ = v665
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v694 int64
	_ = v694
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v710 int32
	_ = v710
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v727 int64
	_ = v727
	var v728 int64
	_ = v728
	var v730 int64
	_ = v730
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int64
	_ = v737
	var v743 int32
	_ = v743
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v761 int32
	_ = v761
	var v768 int32
	_ = v768
	var v776 int32
	_ = v776
	var v782 int32
	_ = v782
	var v786 int32
	_ = v786
	var v794 int32
	_ = v794
	var v801 int32
	_ = v801
	var v805 int32
	_ = v805
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v823 int32
	_ = v823
	var v830 int32
	_ = v830
	v10 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = int32(-173)
	if l0 == v10 {
		v266 = l1
		v267 = l2
		v268 = l3
		v269 = l4
		v270 = l5
		v271 = l6
		v272 = v18
		v273 = v10
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l7|v272 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L2:
	;
	if l4 == int32(0) {
		v266 = l1
		v267 = l2
		v268 = l3
		v269 = l4
		v270 = l5
		v271 = l6
		v272 = v18
		v273 = v10
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v266 = l1
		v267 = l2
		v268 = l3
		v269 = l4
		v270 = l5
		v271 = l6
		v272 = v18
		v273 = v10
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l1 == int32(0) {
		v266 = l1
		v267 = l2
		v268 = l3
		v269 = l4
		v270 = l5
		v271 = l6
		v272 = v18
		v273 = v10
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l3 == int32(0) {
		v266 = l1
		v267 = l2
		v268 = l3
		v269 = l4
		v270 = l5
		v271 = l6
		v272 = v18
		v273 = v10
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v30 = int32(0)
	v31 = base.B2i32(v29 == v30)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v34 = base.B2i32(v32 == v30)
	if l5 == v30 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v45 = l4 - v31
	v46 = l3 + v31
	v47 = l1 + v34
	v48 = l2 - v34
	if l0 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v43 = int32(0)
	v44 = l6
	goto L7
L9:
	;
	goto L10
L10:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	if v38 != 0 {
		v43 = l5
		v44 = l6
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v39 = int32(1)
	v43 = l5 + v39
	v44 = l6 - v39
	goto L7
L12:
	;
	if v62 != 0 {
		v266 = v47
		v267 = v48
		v268 = v46
		v269 = v45
		v270 = v43
		v271 = v44
		v272 = int32(-110)
		v273 = v10
		goto L1
	} else {
		goto L16
	}
L13:
	;
	v62 = int32(-98)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v53 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v53)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v53
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v53)
	v59 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))) = uint16(v59)
	v62 = v53
	goto L12
L16:
	;
	v63 = int32(0)
	v70 = m.G0
	v72 = v70 - int32(16)
	v73 = int32(-98)
	if l0 == v63 {
		v256 = v73
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v256 != 0 {
		goto L46
	} else {
		goto L47
	}
L18:
	;
	goto L17
L19:
	;
	if v48 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v77 = v47
	goto L22
L21:
	;
	v77 = int32(1)
	goto L22
L22:
	;
	if v77 == int32(0) {
		v256 = v73
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	if base.Ui32(v80<<(uint(int32(2))%32)) < base.Ui32(v48) {
		v256 = v73
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v85 = v48 + int32(3)
	v87 = int32(base.Ui32(v85) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v87)
	v90 = v48 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v48) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v98 = v85
	v102 = l0 + int32(8)
	goto L28
L26:
	;
	v132 = v90
	goto L27
L27:
	;
	v136 = int32(0)
	if v136 <= v132 {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v98-int32(7))), 0, 4)))
	v113 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = int32(base.Ui32((v107^base.I32_rotr(v107, int32(16)))&int32(-16711936))>>(uint(v113)%32)) ^ base.I32_rotr(v107, v113)
	v119 = int32(4)
	v122 = v98 - v119
	if base.Ui32(int32(6)) < base.Ui32(v122) {
		v98 = v122
		v102 = v102 + v119
		goto L28
	} else {
		goto L30
	}
L29:
	;
	v132 = v122 - int32(4)
	goto L27
L30:
	;
	goto L29
L31:
	;
	v140 = l0 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v87<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v132 - int32(1) {
	case 0:
		goto L35
	case 1:
		goto L36
	default:
		goto L34
	}
L32:
	;
	v165 = v87
	goto L33
L33:
	;
	v166 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 14, 2))) = uint16(v166)
	v169 = v165 & v166
	if v169 == int32(0) {
		v249 = v136
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+v90)), 0, 1))) = uint8(v161)
	v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v165 = v163
	goto L33
L35:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v140-int32(2))), 0, 1))) = uint8(v158)
	goto L34
L36:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v140-int32(3))), 0, 1))) = uint8(v153)
	goto L35
L37:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v249)
	v256 = int32(0)
	goto L18
L38:
	;
	if v165&int32(1) != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 14, 2))))
	v178 = v169 - int32(1)
	v182 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8)+v178<<(uint(int32(2))%32))), 0, 4))))
	v188 = v174 & base.I32_wrap_i64(int64(base.Ui64(v182-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 14, 2))) = uint16(v188)
	v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 14, 2))))
	v192 = v178
	v193 = v190 + v165
	goto L41
L40:
	;
	v192 = v169
	v193 = v165
	goto L41
L41:
	;
	if v165&int32(65535) == int32(1) {
		v249 = v193
		goto L37
	} else {
		goto L42
	}
L42:
	;
	v198 = int32(2)
	v206 = l0 + v192<<(uint(v198)%32)
	v208 = v192 + v198
	v210 = v193
	goto L43
L43:
	;
	v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 14, 2))))
	v215 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+int32(4))), 0, 4))))
	v216 = int64(1)
	v218 = int64(32)
	v221 = v212 & base.I32_wrap_i64(int64(base.Ui64(v215-v216)>>(uint(v218)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 14, 2))) = uint16(v221)
	v223 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 14, 2))))
	v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 14, 2))))
	v225 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))))
	v231 = v224 & base.I32_wrap_i64(int64(base.Ui64(v225-v216)>>(uint(v218)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 14, 2))) = uint16(v231)
	v235 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 14, 2))))
	v237 = v235 + (v223 + v210)
	v238 = int32(2)
	v239 = v208 - v238
	if v238 < v239 {
		v206 = v206 - int32(8)
		v208 = v239
		v210 = v237
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v249 = v237
	goto L37
L45:
	;
	goto L44
L46:
	;
	v262 = v63
	goto L48
L47:
	;
	v262 = l0
	goto L48
L48:
	;
	if v256 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v265 = int32(-158)
	goto L51
L50:
	;
	v265 = int32(0)
	goto L51
L51:
	;
	v266 = v47
	v267 = v48
	v268 = v46
	v269 = v45
	v270 = v43
	v271 = v44
	v272 = v265
	v273 = v262
	goto L1
L52:
	;
	m.G0 = v16 + int32(16)
	return v830
L53:
	;
	if v273 == int32(0) {
		v830 = v805
		goto L52
	} else {
		goto L169
	}
L54:
	;
	if l0 == int32(0) {
		v830 = v801
		goto L52
	} else {
		goto L168
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = int32(0)
	if v267 != int32(256) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v332 = v272
	goto L57
L57:
	;
	if v332 != 0 {
		v801 = v332
		goto L54
	} else {
		goto L77
	}
L58:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if v325|v327 == int32(0) {
		v801 = int32(-243)
		goto L54
	} else {
		goto L76
	}
L59:
	;
	if l8 != 0 {
		goto L71
	} else {
		goto L72
	}
L60:
	;
	goto L63
L61:
	;
	if v308 != 0 {
		goto L59
	} else {
		goto L70
	}
L62:
	;
	goto L61
L63:
	;
	v289 = v266
	v290 = int32(15956208)
	v291 = int32(256)
	goto L64
L64:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 1))))
	if v295 == v296 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v308 = v295 - v296
	goto L62
L66:
	;
	v298 = int32(1)
	v303 = v291 - v298
	if v303 != 0 {
		v289 = v289 + v298
		v290 = v290 + v298
		v291 = v303
		goto L64
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	goto L65
L69:
	;
	v308 = int32(0)
	goto L62
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = int32(1)
	v325 = int32(0)
	goto L58
L71:
	;
	v317 = F_sp_prime_is_prime_ex(m, v273, int32(8), v16+int32(12), l8)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L73
L73:
	;
	v324 = F_sp_prime_is_prime(m, v273, int32(8), v16+int32(12))
	mBase = m.M
	v325 = v324
	goto L58
L74:
	;
	return int32(0)
L75:
	;
	v325 = v317
	goto L58
L76:
	;
	v332 = v325
	goto L57
L77:
	;
	v335 = l0 + int32(2060)
	if v335 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if v348 != 0 {
		v805 = int32(-110)
		goto L53
	} else {
		goto L82
	}
L79:
	;
	v348 = int32(-98)
	goto L78
L80:
	;
	goto L81
L81:
	;
	v339 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))) = uint16(v339)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 8, 4))) = v339
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 1))) = uint8(v339)
	v345 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 2, 2))) = uint16(v345)
	v348 = v339
	goto L78
L82:
	;
	v350 = int32(0)
	v357 = m.G0
	v359 = v357 - int32(16)
	v360 = int32(-98)
	if v335 == v350 {
		v543 = v360
		goto L84
	} else {
		goto L85
	}
L83:
	;
	if v543 != 0 {
		goto L112
	} else {
		goto L113
	}
L84:
	;
	goto L83
L85:
	;
	if v269 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v364 = v268
	goto L88
L87:
	;
	v364 = int32(1)
	goto L88
L88:
	;
	if v364 == int32(0) {
		v543 = v360
		goto L84
	} else {
		goto L89
	}
L89:
	;
	v367 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 2, 2))))
	if base.Ui32(v367<<(uint(int32(2))%32)) < base.Ui32(v269) {
		v543 = v360
		goto L84
	} else {
		goto L90
	}
L90:
	;
	v372 = v269 + int32(3)
	v374 = int32(base.Ui32(v372) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))) = uint16(v374)
	v377 = v269 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v269) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v385 = v372
	v389 = l0 + int32(2068)
	goto L94
L92:
	;
	v419 = v377
	goto L93
L93:
	;
	v423 = int32(0)
	if v423 <= v419 {
		goto L97
	} else {
		goto L98
	}
L94:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+v385-int32(7))), 0, 4)))
	v400 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4))) = int32(base.Ui32((v394^base.I32_rotr(v394, int32(16)))&int32(-16711936))>>(uint(v400)%32)) ^ base.I32_rotr(v394, v400)
	v406 = int32(4)
	v409 = v385 - v406
	if base.Ui32(int32(6)) < base.Ui32(v409) {
		v385 = v409
		v389 = v389 + v406
		goto L94
	} else {
		goto L96
	}
L95:
	;
	v419 = v409 - int32(4)
	goto L93
L96:
	;
	goto L95
L97:
	;
	v427 = l0 + int32(2068)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+v374<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v419 - int32(1) {
	case 0:
		goto L101
	case 1:
		goto L102
	default:
		goto L100
	}
L98:
	;
	v452 = v374
	goto L99
L99:
	;
	v453 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 14, 2))) = uint16(v453)
	v456 = v452 & v453
	if v456 == int32(0) {
		v536 = v423
		goto L103
	} else {
		goto L104
	}
L100:
	;
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+v377)), 0, 1))) = uint8(v448)
	v450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))))
	v452 = v450
	goto L99
L101:
	;
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+v427-int32(2))), 0, 1))) = uint8(v445)
	goto L100
L102:
	;
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+v427-int32(3))), 0, 1))) = uint8(v440)
	goto L101
L103:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))) = uint16(v536)
	v543 = int32(0)
	goto L84
L104:
	;
	if v452&int32(1) != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v461 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 14, 2))))
	v465 = v456 - int32(1)
	v469 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(2068)+v465<<(uint(int32(2))%32))), 0, 4))))
	v475 = v461 & base.I32_wrap_i64(int64(base.Ui64(v469-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 14, 2))) = uint16(v475)
	v477 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 14, 2))))
	v479 = v465
	v480 = v477 + v452
	goto L107
L106:
	;
	v479 = v456
	v480 = v452
	goto L107
L107:
	;
	if v452&int32(65535) == int32(1) {
		v536 = v480
		goto L103
	} else {
		goto L108
	}
L108:
	;
	v485 = int32(2)
	v493 = v335 + v479<<(uint(v485)%32)
	v495 = v479 + v485
	v497 = v480
	goto L109
L109:
	;
	v499 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 14, 2))))
	v502 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+int32(4))), 0, 4))))
	v503 = int64(1)
	v505 = int64(32)
	v508 = v499 & base.I32_wrap_i64(int64(base.Ui64(v502-v503)>>(uint(v505)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 14, 2))) = uint16(v508)
	v510 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 14, 2))))
	v511 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 14, 2))))
	v512 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4))))
	v518 = v511 & base.I32_wrap_i64(int64(base.Ui64(v512-v503)>>(uint(v505)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 14, 2))) = uint16(v518)
	v522 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 14, 2))))
	v524 = v522 + (v510 + v497)
	v525 = int32(2)
	v526 = v495 - v525
	if v525 < v526 {
		v493 = v493 - int32(8)
		v495 = v526
		v497 = v524
		goto L109
	} else {
		goto L111
	}
L110:
	;
	v536 = v524
	goto L103
L111:
	;
	goto L110
L112:
	;
	v549 = int32(-158)
	goto L114
L113:
	;
	v549 = v350
	goto L114
L114:
	;
	if v543 != 0 {
		v570 = v549
		goto L115
	} else {
		goto L116
	}
L115:
	;
	if v570 != 0 {
		v776 = v570
		goto L125
	} else {
		goto L126
	}
L116:
	;
	if v270 == int32(0) {
		v570 = v549
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v553 = int32(0)
	v555 = l0 + int32(4120)
	if v555 == v553 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	if v568 != 0 {
		goto L122
	} else {
		goto L123
	}
L119:
	;
	v568 = int32(-98)
	goto L118
L120:
	;
	goto L121
L121:
	;
	v559 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 2))) = uint16(v559)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 8, 4))) = v559
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 4, 1))) = uint8(v559)
	v565 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 2, 2))) = uint16(v565)
	v568 = v559
	goto L118
L122:
	;
	v569 = int32(-110)
	goto L124
L123:
	;
	v569 = v553
	goto L124
L124:
	;
	v570 = v569
	goto L115
L125:
	;
	if l0 == int32(0) {
		v830 = v776
		goto L52
	} else {
		goto L158
	}
L126:
	;
	if v270 == int32(0) {
		v776 = v570
		goto L125
	} else {
		goto L127
	}
L127:
	;
	v575 = l0 + int32(4120)
	v582 = m.G0
	v584 = v582 - int32(16)
	v585 = int32(-98)
	if v575 == int32(0) {
		v768 = v585
		goto L129
	} else {
		goto L130
	}
L128:
	;
	if v768 != 0 {
		v776 = int32(-110)
		goto L125
	} else {
		goto L157
	}
L129:
	;
	goto L128
L130:
	;
	if v271 != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v589 = v270
	goto L133
L132:
	;
	v589 = int32(1)
	goto L133
L133:
	;
	if v589 == int32(0) {
		v768 = v585
		goto L129
	} else {
		goto L134
	}
L134:
	;
	v592 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 2, 2))))
	if base.Ui32(v592<<(uint(int32(2))%32)) < base.Ui32(v271) {
		v768 = v585
		goto L129
	} else {
		goto L135
	}
L135:
	;
	v597 = v271 + int32(3)
	v599 = int32(base.Ui32(v597) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 2))) = uint16(v599)
	v602 = v271 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(v271) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v610 = v597
	v614 = l0 + int32(4128)
	goto L139
L137:
	;
	v644 = v602
	goto L138
L138:
	;
	v648 = int32(0)
	if v648 <= v644 {
		goto L142
	} else {
		goto L143
	}
L139:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v610-int32(7))), 0, 4)))
	v625 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 0, 4))) = int32(base.Ui32((v619^base.I32_rotr(v619, int32(16)))&int32(-16711936))>>(uint(v625)%32)) ^ base.I32_rotr(v619, v625)
	v631 = int32(4)
	v634 = v610 - v631
	if base.Ui32(int32(6)) < base.Ui32(v634) {
		v610 = v634
		v614 = v614 + v631
		goto L139
	} else {
		goto L141
	}
L140:
	;
	v644 = v634 - int32(4)
	goto L138
L141:
	;
	goto L140
L142:
	;
	v652 = l0 + int32(4128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652+v599<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v644 - int32(1) {
	case 0:
		goto L146
	case 1:
		goto L147
	default:
		goto L145
	}
L143:
	;
	v677 = v599
	goto L144
L144:
	;
	v678 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 14, 2))) = uint16(v678)
	v681 = v677 & v678
	if v681 == int32(0) {
		v761 = v648
		goto L148
	} else {
		goto L149
	}
L145:
	;
	v673 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652+v602)), 0, 1))) = uint8(v673)
	v675 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 2))))
	v677 = v675
	goto L144
L146:
	;
	v670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v652-int32(2))), 0, 1))) = uint8(v670)
	goto L145
L147:
	;
	v665 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v652-int32(3))), 0, 1))) = uint8(v665)
	goto L146
L148:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 2))) = uint16(v761)
	v768 = int32(0)
	goto L129
L149:
	;
	if v677&int32(1) != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v686 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 14, 2))))
	v690 = v681 - int32(1)
	v694 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4128)+v690<<(uint(int32(2))%32))), 0, 4))))
	v700 = v686 & base.I32_wrap_i64(int64(base.Ui64(v694-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 14, 2))) = uint16(v700)
	v702 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 14, 2))))
	v704 = v690
	v705 = v702 + v677
	goto L152
L151:
	;
	v704 = v681
	v705 = v677
	goto L152
L152:
	;
	if v677&int32(65535) == int32(1) {
		v761 = v705
		goto L148
	} else {
		goto L153
	}
L153:
	;
	v710 = int32(2)
	v718 = v575 + v704<<(uint(v710)%32)
	v720 = v704 + v710
	v722 = v705
	goto L154
L154:
	;
	v724 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 14, 2))))
	v727 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718+int32(4))), 0, 4))))
	v728 = int64(1)
	v730 = int64(32)
	v733 = v724 & base.I32_wrap_i64(int64(base.Ui64(v727-v728)>>(uint(v730)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 14, 2))) = uint16(v733)
	v735 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 14, 2))))
	v736 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 14, 2))))
	v737 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 4))))
	v743 = v736 & base.I32_wrap_i64(int64(base.Ui64(v737-v728)>>(uint(v730)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 14, 2))) = uint16(v743)
	v747 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 14, 2))))
	v749 = v747 + (v735 + v722)
	v750 = int32(2)
	v751 = v720 - v750
	if v750 < v751 {
		v718 = v718 - int32(8)
		v720 = v751
		v722 = v749
		goto L154
	} else {
		goto L156
	}
L155:
	;
	v761 = v749
	goto L148
L156:
	;
	goto L155
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6184, 4))) = l7
	v830 = int32(0)
	goto L52
L158:
	;
	if v776 == int32(0) {
		v830 = v776
		goto L52
	} else {
		goto L159
	}
L159:
	;
	if v543 != 0 {
		v805 = v776
		goto L53
	} else {
		goto L160
	}
L160:
	;
	if v335 != 0 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	v805 = v776
	goto L53
L162:
	;
	v782 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))))
	if v782 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L163:
	;
	goto L164
L164:
	;
	goto L161
L165:
	;
	v794 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))) = uint16(v794)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 8, 4))) = v794
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 1))) = uint8(v794)
	goto L164
L166:
	;
	v786 = v782 << (uint(int32(2)) % 32)
	if v786 == int32(0) {
		goto L165
	} else {
		goto L167
	}
L167:
	;
	base.MemoryFill(m, l0+int32(2068), int32(0), v786)
	goto L165
L168:
	;
	v805 = v801
	goto L53
L169:
	;
	if v273 != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	v830 = v805
	goto L52
L171:
	;
	v811 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 2))))
	if v811 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L172:
	;
	goto L173
L173:
	;
	goto L170
L174:
	;
	v823 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 2))) = uint16(v823)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 8, 4))) = v823
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 1))) = uint8(v823)
	goto L173
L175:
	;
	v815 = v811 << (uint(int32(2)) % 32)
	if v815 == int32(0) {
		goto L174
	} else {
		goto L176
	}
L176:
	;
	base.MemoryFill(m, v273+int32(8), int32(0), v815)
	goto L174
}
func F__downheap(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v168 int32
	_ = v168
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+l1<<(uint(int32(2))%32))), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v21 = int32(base.Ui32(v19) >> (uint(int32(1)) % 32))
	if base.Ui32(v21) < base.Ui32(l1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v158<<(uint(int32(2))%32))), 0, 4))) = v17
	if v18 != 0 {
		goto L37
	} else {
		goto L38
	}
L2:
	;
	v158 = l1
	goto L1
L3:
	;
	goto L4
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v24 = v17 + v23
	if v18 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v26 = l1
	goto L8
L6:
	;
	goto L7
L7:
	;
	v95 = l1
	goto L23
L8:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v39 = v26 << (uint(int32(1)) % 32)
	if base.Ui32(v39) < base.Ui32(v19) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v42 = v39 | int32(1)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v44 = int32(2)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v39<<(uint(v44)%32))), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v42<<(uint(v44)%32))), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32, int32) int32)(m, v43, v47+v23, v52+v23)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v63 = v39
	v64 = v37
	goto L12
L12:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v68 = v63 << (uint(int32(2)) % 32)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v68)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32, int32, int32) int32)(m, v66, v70+v23, v24)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L13
	} else {
		goto L18
	}
L13:
	;
	return
L14:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if int32(0) < v55*v57 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v61 = v42
	goto L17
L16:
	;
	v61 = v39
	goto L17
L17:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v63 = v61
	v64 = v62
	goto L12
L18:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if int32(0) <= v73*v75 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v158 = v26
	goto L1
L20:
	;
	goto L21
L21:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v81 = v26 << (uint(int32(2)) % 32)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v68)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+v81)), 0, 4))) = v84
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v81)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v18-int32(1))), 0, 4))) = v26
	if base.Ui32(v63) <= base.Ui32(v21) {
		v26 = v63
		goto L8
	} else {
		goto L22
	}
L22:
	;
	v158 = v63
	goto L1
L23:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v108 = v95 << (uint(int32(1)) % 32)
	if base.Ui32(v108) < base.Ui32(v19) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v158 = v132
	goto L1
L25:
	;
	v111 = v108 | int32(1)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v113 = int32(2)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v108<<(uint(v113)%32))), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v111<<(uint(v113)%32))), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v124 = m.T0[v123].(func(*base.Module, int32, int32, int32) int32)(m, v112, v116+v23, v121+v23)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L13
	} else {
		goto L28
	}
L26:
	;
	v132 = v108
	v133 = v106
	goto L27
L27:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v137 = v132 << (uint(int32(2)) % 32)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v137)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v142 = m.T0[v141].(func(*base.Module, int32, int32, int32) int32)(m, v135, v139+v23, v24)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L13
	} else {
		goto L32
	}
L28:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if int32(0) < v124*v126 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v130 = v111
	goto L31
L30:
	;
	v130 = v108
	goto L31
L31:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v132 = v130
	v133 = v131
	goto L27
L32:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if int32(0) <= v142*v144 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v158 = v95
	goto L1
L34:
	;
	goto L35
L35:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v137)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v95<<(uint(int32(2))%32))), 0, 4))) = v153
	if base.Ui32(v132) <= base.Ui32(v21) {
		v95 = v132
		goto L23
	} else {
		goto L36
	}
L36:
	;
	goto L24
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v17-int32(1))), 0, 4))) = v158
	goto L39
L38:
	;
	goto L39
L39:
	;
	return
}
func F_d_search_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int64
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int64
	_ = v122
	var v123 int64
	_ = v123
	var v125 int64
	_ = v125
	var v127 int64
	_ = v127
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v136 int64
	_ = v136
	var v158 int64
	_ = v158
	var v167 int64
	_ = v167
	var v175 int64
	_ = v175
	var v181 int64
	_ = v181
	var v187 int64
	_ = v187
	var v197 int64
	_ = v197
	var v208 int64
	_ = v208
	var v220 int64
	_ = v220
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v238 int64
	_ = v238
	var v239 int64
	_ = v239
	var v243 int64
	_ = v243
	var v247 int64
	_ = v247
	var v251 int64
	_ = v251
	var v252 int64
	_ = v252
	var v256 int64
	_ = v256
	var v260 int64
	_ = v260
	var v261 int64
	_ = v261
	var v266 int64
	_ = v266
	var v267 int32
	_ = v267
	var v270 int64
	_ = v270
	var v272 int64
	_ = v272
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int64
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int64
	_ = v339
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int64
	_ = v347
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v367 int64
	_ = v367
	var v374 int64
	_ = v374
	var v382 int64
	_ = v382
	var v388 int64
	_ = v388
	var v396 int64
	_ = v396
	var v406 int64
	_ = v406
	var v417 int64
	_ = v417
	var v433 int32
	_ = v433
	var v439 int32
	_ = v439
	var v447 int64
	_ = v447
	var v451 int64
	_ = v451
	var v454 int64
	_ = v454
	var v458 int64
	_ = v458
	var v462 int64
	_ = v462
	var v466 int64
	_ = v466
	var v469 int64
	_ = v469
	var v473 int64
	_ = v473
	var v477 int64
	_ = v477
	var v480 int64
	_ = v480
	var v484 int64
	_ = v484
	var v487 int64
	_ = v487
	var v490 int64
	_ = v490
	var v491 int32
	_ = v491
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int64
	_ = v516
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v555 int64
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v564 int64
	_ = v564
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v641 int32
	_ = v641
	v13 = int64(0)
	v17 = m.G0
	v19 = v17 - int32(1232)
	m.G0 = v19
	if l2&int32(1) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v19 + int32(1232)
	return v641
L2:
	;
	v24 = l4
	goto L4
L3:
	;
	v24 = int32(2416)
	goto L4
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l6, l3, v24, l2, v19+int32(1220), v19, v19+int32(1227))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v30 == int32(2147483647) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v641 = int32(-1)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v37 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))))
	if v37 < int32(0) {
		goto L18
	} else {
		goto L19
	}
L10:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 464, 4)))
	F_mi_report_error(m, int32(126), v630)
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L5
	} else {
		goto L117
	}
L11:
	;
	if v592 != 0 {
		v611 = v592
		v612 = v594
		goto L110
	} else {
		goto L111
	}
L12:
	;
	if v568 <= int32(0) {
		v592 = v568
		v594 = v560
		goto L11
	} else {
		goto L100
	}
L13:
	;
	v520 = int32(-1)
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1220, 4)))
	v522 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1, 1))))
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))))
	v528 = v522 | v523<<(uint(int32(8))%32)&int32(32512)
	v532 = F_remove_key_1(m, l1, v514, v521, v19, l6+v528, v19+int32(1208))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L5
	} else {
		goto L86
	}
L14:
	;
	if v354 != 0 {
		v513 = v496
		v514 = v355
		v515 = v498
		v516 = v490
		goto L13
	} else {
		goto L84
	}
L15:
	;
	if v345 == int32(0) {
		goto L10
	} else {
		goto L83
	}
L16:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1220, 4)))
	v363 = v361 - v355
	switch v355 - int32(1) {
	case 0:
		goto L74
	case 1:
		goto L75
	case 2:
		goto L76
	case 3:
		goto L77
	case 4:
		goto L78
	case 5:
		goto L79
	case 6:
		goto L80
	default:
		v487 = int64(-1)
		goto L73
	}
L17:
	;
	v48 = int32(1)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
	if v49 != int32(4) {
		v344 = l2
		v345 = v48
		v347 = v13
		goto L24
	} else {
		goto L25
	}
L18:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 300, 4)))
	if v30 == int32(0) {
		v47 = v41
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if v30 != 0 {
		goto L10
	} else {
		goto L23
	}
L21:
	;
	if v41 != 0 {
		v353 = l2
		v354 = int32(0)
		v355 = v41
		goto L16
	} else {
		goto L22
	}
L22:
	;
	goto L10
L23:
	;
	v47 = int32(0)
	goto L17
L24:
	;
	if v47 == int32(0) {
		goto L15
	} else {
		goto L71
	}
L25:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v52 != int32(255) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v344 = int32(4)
	v345 = v48
	v347 = v339
	goto L24
L27:
	;
	v65 = v64 + v19
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	v68 = v66 << (uint(int32(24)) % 32)
	if int32(0) <= v68 {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v64 = v52 + int32(1)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2, 1))))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	v64 = v57 | v58<<(uint(int32(8))%32) + int32(3)
	goto L27
L31:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v71 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 1))))
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 1))))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 3, 1))))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4))) = v92
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v47, v19+int32(1228), v19)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L5
	} else {
		goto L40
	}
L34:
	;
	v72 = F_insert_dynamic(m, v71, v65)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L5
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v77 = int32(4)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l6, l3, int32(2416), v77, v19+int32(1220), v19, v19+int32(1227))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L5
	} else {
		goto L39
	}
L37:
	;
	if v72 == int32(0) {
		v339 = v13
		goto L26
	} else {
		goto L38
	}
L38:
	;
	v641 = int32(-1)
	goto L1
L39:
	;
	v344 = v77
	v345 = base.B2i32(v85 == int32(0))
	v347 = v13
	goto L24
L40:
	;
	if v97 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 464, 4)))
	F_mi_report_error(m, int32(126), v103)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L5
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 576, 4)))
	v119 = v113 - (v47 + v117)
	switch v117 - int32(2) {
	case 0:
		goto L48
	case 1:
		goto L49
	case 2:
		goto L50
	case 3:
		goto L51
	case 4:
		goto L52
	case 5:
		goto L53
	case 6:
		goto L54
	default:
		v266 = int64(0)
		goto L47
	}
L44:
	;
	v106 = m.G1
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(368))), 0, 4)))
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(126)
	v641 = int32(-1)
	goto L1
L46:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1208, 8))) = v272
	v274 = int32(-1)
	v281 = v90<<(uint(int32(8))%32) | v91 | v89<<(uint(int32(16))%32) | v68
	if v281 != v274 {
		goto L58
	} else {
		goto L59
	}
L47:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 560, 1))))
	if v267&int32(5) != 0 {
		goto L55
	} else {
		goto L56
	}
L48:
	;
	v260 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1, 1))))
	v261 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	v266 = v260 | v261<<(uint(int64(8))%64)
	goto L47
L49:
	;
	v251 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 2, 1))))
	v252 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1, 1))))
	v256 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	v266 = v251 | v252<<(uint(int64(8))%64) | v256<<(uint(int64(16))%64)
	goto L47
L50:
	;
	v238 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 3, 1))))
	v239 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 2, 1))))
	v243 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 1, 1))))
	v247 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	v266 = v238 | v239<<(uint(int64(8))%64) | v243<<(uint(int64(16))%64) | v247<<(uint(int64(24))%64)
	goto L47
L51:
	;
	v220 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(1))), 0, 4)))
	v231 = int32(8)
	v266 = v220<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v225^base.I32_rotr(v225, int32(16)))&int32(-16711936))>>(uint(v231)%32))^base.I32_rotr(v225, v231))
	goto L47
L52:
	;
	v187 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))))
	v197 = int64(8)
	v208 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(4))), 0, 2))))
	v266 = v187<<(uint(int64(40))%64)&int64(280375465082880) | v187<<(uint(int64(24))%64)&int64(1095216660480) | (v187<<(uint(v197)%64)&int64(4278190080) | int64(base.Ui64(v187)>>(uint(v197)%64))&int64(16711680) | (v208<<(uint(v197)%64)&int64(65280) | int64(base.Ui64(v208<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	goto L47
L53:
	;
	v158 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))))
	v167 = int64(16)
	v175 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 2))))
	v181 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 6, 1))))
	v266 = v158<<(uint(int64(48))%64)&int64(71776119061217280) | (v158<<(uint(int64(32))%64)&int64(280375465082880) | v158<<(uint(v167)%64)&int64(1095216660480)) | (v158&int64(4278190080) | v175<<(uint(v167)%64)&int64(16711680) | (v181 | v175&int64(65280)))
	goto L47
L54:
	;
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 8)))
	v123 = int64(56)
	v125 = int64(65280)
	v127 = int64(40)
	v130 = int64(16711680)
	v132 = int64(24)
	v134 = int64(4278190080)
	v136 = int64(8)
	v266 = v122<<(uint(v123)%64) | v122&v125<<(uint(v127)%64) | (v122&v130<<(uint(v132)%64) | v122&v134<<(uint(v136)%64)) | (int64(base.Ui64(v122)>>(uint(v136)%64))&v134 | int64(base.Ui64(v122)>>(uint(v132)%64))&v130 | (int64(base.Ui64(v122)>>(uint(v127)%64))&v125 | int64(base.Ui64(v122)>>(uint(v123)%64))))
	goto L47
L55:
	;
	v272 = v266
	goto L57
L56:
	;
	v270 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 272, 4))))
	v272 = v266 * v270
	goto L57
L57:
	;
	goto L46
L58:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v286 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 366, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4))) = v284 - (v47 + v286)
	v291 = v285 + int32(352)
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v292 != int32(255) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	goto L60
L60:
	;
	v335 = F__mi_dispose(m, l0, l1, v272)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L5
	} else {
		goto L69
	}
L61:
	;
	v309 = F__mi_ck_real_delete(m, l0, v291, v304+l3, int32(4), v19+int32(1208))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L5
	} else {
		goto L65
	}
L62:
	;
	v304 = v292 + int32(1)
	goto L61
L63:
	;
	goto L64
L64:
	;
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 1))))
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	v304 = v297 | v298<<(uint(int32(8))%32) + int32(3)
	goto L61
L65:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
	v314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1208, 8)))
	F__mi_dpointer(m, l0, v311+int32(4), v314)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L5
	} else {
		goto L66
	}
L66:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
	v319 = v281 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 3, 1))) = uint8(v319)
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
	v323 = int32(base.Ui32(v319) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 2, 1))) = uint8(v323)
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
	v327 = int32(base.Ui32(v319) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 1, 1))) = uint8(v327)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4)))
	v331 = int32(base.Ui32(v319) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 1))) = uint8(v331)
	if v309 != 0 {
		v641 = v309
		goto L1
	} else {
		goto L67
	}
L67:
	;
	v333 = F__mi_write_keypage(m, l0, v291, l5, l6)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L5
	} else {
		goto L68
	}
L68:
	;
	v641 = v333
	goto L1
L69:
	;
	if v335 != 0 {
		v641 = v274
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v339 = v272
	goto L26
L71:
	;
	v353 = v344
	v354 = v345
	v355 = v47
	goto L16
L72:
	;
	v491 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
	v496 = v19 - (v491+int32(2431))&int32(131056)
	m.G0 = v496
	v498 = int32(0)
	v500 = F__mi_fetch_keypage(m, l0, l1, v490, v496, v498)
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L5
	} else {
		goto L81
	}
L73:
	;
	v490 = v487
	goto L72
L74:
	;
	v484 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))))
	v487 = v484 << (uint(int64(10)) % 64)
	goto L73
L75:
	;
	v477 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))))
	v480 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 1, 1))))
	v490 = v477<<(uint(int64(18))%64) | v480<<(uint(int64(10))%64)
	goto L72
L76:
	;
	v466 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 1, 1))))
	v469 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 2, 1))))
	v473 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))))
	v490 = v466<<(uint(int64(18))%64) | v469<<(uint(int64(10))%64) | v473<<(uint(int64(26))%64)
	goto L72
L77:
	;
	v451 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 2, 1))))
	v454 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 3, 1))))
	v458 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 1, 1))))
	v462 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))))
	v490 = v451<<(uint(int64(18))%64) | v454<<(uint(int64(10))%64) | v458<<(uint(int64(26))%64) | v462<<(uint(int64(34))%64)
	goto L72
L78:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+int32(1))), 0, 4)))
	v439 = int32(8)
	v447 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))))
	v490 = base.I64_extend_i32_u(int32(base.Ui32((v433^base.I32_rotr(v433, int32(16)))&int32(-16711936))>>(uint(v439)%32))^base.I32_rotr(v433, v439))<<(uint(int64(10))%64) | v447<<(uint(int64(42))%64)
	goto L72
L79:
	;
	v396 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4))))
	v406 = int64(8)
	v417 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363+int32(4))), 0, 2))))
	v490 = (v396<<(uint(int64(40))%64)&int64(280375465082880) | v396<<(uint(int64(24))%64)&int64(1095216660480) | (v396<<(uint(v406)%64)&int64(4278190080) | int64(base.Ui64(v396)>>(uint(v406)%64))&int64(16711680) | (v417<<(uint(v406)%64)&int64(65280) | int64(base.Ui64(v417<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L72
L80:
	;
	v367 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4))))
	v374 = int64(16)
	v382 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 2))))
	v388 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 6, 1))))
	v490 = (v367<<(uint(int64(48))%64) | (v367<<(uint(int64(32))%64)&int64(280375465082880) | v367<<(uint(v374)%64)&int64(1095216660480)) | (v367&int64(4278190080) | v382<<(uint(v374)%64)&int64(16711680) | (v388 | v382&int64(65280)))) << (uint(int64(10)) % 64)
	goto L72
L81:
	;
	if v500 != 0 {
		goto L14
	} else {
		goto L82
	}
L82:
	;
	v641 = int32(-1)
	goto L1
L83:
	;
	v505 = int32(0)
	v513 = v505
	v514 = v505
	v515 = int32(1)
	v516 = v347
	goto L13
L84:
	;
	v509 = F_d_search_1(m, l0, l1, v353, l3, l4, v490, v496)
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L5
	} else {
		goto L85
	}
L85:
	;
	v560 = int32(0)
	v561 = v496
	v564 = v490
	v568 = v509
	goto L12
L86:
	;
	if v532 == int32(0) {
		v641 = v520
		goto L1
	} else {
		goto L87
	}
L87:
	;
	v536 = v528 - v532
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1, 1))) = uint8(v536)
	if v515 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v540 = int32(0)
	goto L90
L89:
	;
	v540 = int32(32768)
	goto L90
L90:
	;
	v543 = int32(base.Ui32(v536+v540) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))) = uint8(v543)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1228, 4))) = v536
	if v515 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v546 = F__mi_write_keypage(m, l0, l1, l5, l6)
	mBase = m.M
	v547 = m.ExcPending
	if v547 != 0 {
		goto L5
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1220, 4)))
	v555 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1208, 8)))
	v556 = F_del_1(m, l0, l1, l3, l6, v516, v513, v554, v555, v19)
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L5
	} else {
		goto L99
	}
L94:
	;
	if v546 != 0 {
		v641 = v520
		goto L1
	} else {
		goto L95
	}
L95:
	;
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 1))))
	if v549 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v551 = int32(50)
	goto L98
L97:
	;
	v550 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))))
	v551 = v550
	goto L98
L98:
	;
	v641 = base.B2i32(base.Ui32(v536) <= base.Ui32(v551))
	goto L1
L99:
	;
	v560 = int32(1)
	v561 = v513
	v564 = v516
	v568 = v556
	goto L12
L100:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1220, 4)))
	if v568 == int32(1) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v575 = F_underflow_1(m, l0, l1, l6, v564, v561, v571)
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L5
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v579 = F__mi_get_last_key(m, l0, l1, l6, v19, v571, v19+int32(1228))
	mBase = m.M
	v580 = m.ExcPending
	if v580 != 0 {
		goto L5
	} else {
		goto L105
	}
L104:
	;
	v592 = v575
	v594 = int32(1)
	goto L11
L105:
	;
	if v579 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v641 = int32(-1)
	goto L1
L107:
	;
	goto L108
L108:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1220, 4)))
	v586 = int32(0)
	v590 = F__mi_insert(m, l0, l1, l3, l6, v585, v19, v586, v586, int64(0), v586)
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L5
	} else {
		goto L109
	}
L109:
	;
	v592 = v590
	v594 = int32(1)
	goto L11
L110:
	;
	if v612 == int32(0) {
		v641 = v611
		goto L1
	} else {
		goto L114
	}
L111:
	;
	v596 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
	v597 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1, 1))))
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))))
	if base.Ui32(v597|v598<<(uint(int32(8))%32)&int32(32512)) <= base.Ui32(v596) {
		v611 = int32(0)
		v612 = v594
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v606 = F__mi_split_page(m, l0, l1, l3, l6, v19, int32(0))
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L5
	} else {
		goto L113
	}
L113:
	;
	v611 = v606 | int32(2)
	v612 = int32(1)
	goto L110
L114:
	;
	if v611 == int32(1) {
		v641 = v611
		goto L1
	} else {
		goto L115
	}
L115:
	;
	v617 = F__mi_write_keypage(m, l0, l1, l5, l6)
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L5
	} else {
		goto L116
	}
L116:
	;
	v641 = v617 | v611
	goto L1
L117:
	;
	v633 = m.G1
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633+int32(368))), 0, 4)))
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4))) = int32(126)
	v641 = int32(-1)
	goto L1
}
func F_decimal2string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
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
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v345 int32
	_ = v345
	var v355 int32
	_ = v355
	var v364 int32
	_ = v364
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v407 int32
	_ = v407
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	v15 = m.G0
	v16 = int32(16)
	v17 = v15 - v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v23 = base.I32_rem_s(v19-int32(1), int32(9))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v16)), 0, 4)))
	if v19 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v146 = l3 - l4
	v149 = v138 & int32(65535)
	if int32(0)-v149 == v18 {
		goto L26
	} else {
		goto L27
	}
L2:
	;
	v138 = int32(0)
	v143 = v26
	goto L1
L3:
	;
	goto L4
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if v30 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v89 = base.I32_rem_u_s((v76-int32(1))&int32(65535), int32(9))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89<<(uint(int32(2))%32))), 16037152, 4)))
	if v80 < v92 {
		goto L20
	} else {
		goto L21
	}
L6:
	;
	v76 = v19
	v78 = v26
	v80 = v30
	goto L5
L7:
	;
	goto L8
L8:
	;
	v32 = v26 + int32(4)
	v35 = v19 + (v23 ^ int32(-1))
	v37 = v35 & int32(65535)
	if v37 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v138 = int32(0)
	v143 = v32
	goto L1
L10:
	;
	goto L11
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v41 != 0 {
		v76 = v35
		v78 = v32
		v80 = v41
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v51 = v37
	v55 = v26 + int32(8)
	goto L14
L13:
	;
	v76 = v59
	v78 = v64 - int32(4)
	v80 = v62
	goto L5
L14:
	;
	v59 = v51 - int32(9)
	v61 = v59 & int32(65535)
	if v61 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v138 = int32(0)
	v143 = v55
	goto L1
L16:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v64 = v55 + int32(4)
	if v62 == int32(0) {
		v51 = v61
		v55 = v64
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	goto L13
L20:
	;
	v100 = v76
	v101 = v89
	goto L23
L21:
	;
	v124 = v76
	goto L22
L22:
	;
	v138 = v124
	v143 = v78
	goto L1
L23:
	;
	v108 = int32(1)
	v109 = v100 - v108
	v111 = v101 - v108
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	if v80 < v116 {
		v100 = v109
		v101 = v111
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v124 = v109
	goto L22
L25:
	;
	goto L24
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = int32(0)
	v157 = int32(1)
	v158 = v17 + int32(12)
	goto L28
L27:
	;
	v157 = v149
	v158 = v143
	goto L28
L28:
	;
	v160 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if l3 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v162 = v146
	goto L31
L30:
	;
	v162 = v157
	goto L31
L31:
	;
	if base.Ui32(v162) <= base.Ui32(int32(1)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v165 = int32(1)
	goto L34
L33:
	;
	v165 = v162
	goto L34
L34:
	;
	if l3 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v168 = l4
	goto L37
L36:
	;
	v168 = v18
	goto L37
L37:
	;
	v171 = v160 + (v165 + (base.B2i32(v18 != int32(0)) + v168))
	if l3 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v214
	v222 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v214)), 0, 1))) = uint8(v222)
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if v224 != 0 {
		goto L66
	} else {
		goto L67
	}
L39:
	;
	if v146 < v157 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v182 = v180 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v182
	if v171 < v180 {
		goto L51
	} else {
		goto L52
	}
L42:
	;
	v175 = int32(2)
	goto L44
L43:
	;
	v175 = base.B2i32(l4 < v18)
	goto L44
L44:
	;
	if v157 < v146 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v177 = v157
	goto L47
L46:
	;
	v177 = v146
	goto L47
L47:
	;
	if v18 < l4 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v179 = v18
	goto L50
L49:
	;
	v179 = l4
	goto L50
L50:
	;
	v213 = l4
	v214 = v171
	v216 = v177
	v217 = v179
	v219 = v175
	goto L38
L51:
	;
	v213 = v18
	v214 = v171
	v216 = v157
	v217 = v18
	v219 = int32(0)
	goto L38
L52:
	;
	goto L53
L53:
	;
	v185 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v186 = int32(0)
	v187 = v171 - v182
	v192 = v187 - base.B2i32(v18 != v186)&base.B2i32(v18 < v187)
	v193 = v18 - v192
	v194 = base.B2i32(v18 < v192)
	if v18 < v192 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v195 = v186
	goto L56
L55:
	;
	v195 = v193
	goto L56
L56:
	;
	v197 = int32(0)
	if v18 < v192 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v202 = v193
	goto L59
L58:
	;
	v202 = v197
	goto L59
L59:
	;
	v204 = int32(1)
	if v187 <= v18+v204 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v209 = v204
	goto L62
L61:
	;
	v209 = int32(2)
	goto L62
L62:
	;
	if v18 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v211 = v209
	goto L65
L64:
	;
	v211 = int32(2)
	goto L65
L65:
	;
	v213 = v195
	v214 = v185 + (v195 + v165 + base.B2i32(v195 != v197))
	v216 = v202 + v157
	v217 = v195
	v219 = v211
	goto L38
L66:
	;
	v225 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v225)
	v229 = l1 + int32(1)
	goto L68
L67:
	;
	v229 = l1
	goto L68
L68:
	;
	if v217 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v385 = v165 - v216 - base.B2i32(v216 == int32(0))
	if v385 != 0 {
		goto L94
	} else {
		goto L95
	}
L70:
	;
	v232 = v229 + v165
	v233 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))) = uint8(v233)
	v236 = v232 + int32(1)
	if int32(0) < v217 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v240 = int32(0)
	if v240 < v216 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v355 = v236
	goto L73
L73:
	;
	if v213 == v217 {
		goto L69
	} else {
		goto L92
	}
L74:
	;
	v243 = int32(8)
	goto L76
L75:
	;
	v243 = v240
	goto L76
L76:
	;
	v246 = base.I32_div_s(v243+v216, int32(9))
	v252 = v158 + v246<<(uint(int32(2))%32)
	v253 = v217
	v256 = v236
	goto L77
L77:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	v265 = int32(9)
	if base.Ui32(v265) <= base.Ui32(v253) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v355 = v335
	goto L73
L79:
	;
	v268 = v265
	goto L81
L80:
	;
	v268 = v253
	goto L81
L81:
	;
	if v268&int32(1) != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v272 = base.I32_div_s(v264, int32(100000000))
	v274 = v272 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))) = uint8(v274)
	v276 = int32(1)
	v286 = v256 + v276
	v287 = (v272*int32(-100000000) + v264) * int32(10)
	v288 = v268 - v276
	goto L84
L83:
	;
	v286 = v256
	v287 = v264
	v288 = v268
	goto L84
L84:
	;
	if v253 != int32(1) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v297 = v286
	v298 = v287
	v301 = v288
	goto L88
L86:
	;
	v335 = v286
	goto L87
L87:
	;
	v345 = int32(9)
	if v345 < v253 {
		v252 = v252 + int32(4)
		v253 = v253 - v345
		v256 = v335
		goto L77
	} else {
		goto L91
	}
L88:
	;
	v306 = base.I32_div_s(v298, int32(100000000))
	v307 = int32(48)
	v308 = v306 + v307
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))) = uint8(v308)
	v314 = v306*int32(-100000000) + v298
	v316 = base.I32_div_s(v314, int32(10000000))
	v318 = v316 + v307
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(1))), 0, 1))) = uint8(v318)
	v325 = int32(2)
	v326 = v297 + v325
	v328 = v301 - v325
	if v328 != 0 {
		v297 = v326
		v298 = v316*int32(-1000000000) + v314*int32(100)
		v301 = v328
		goto L88
	} else {
		goto L90
	}
L89:
	;
	v335 = v326
	goto L87
L90:
	;
	goto L89
L91:
	;
	goto L78
L92:
	;
	v364 = v213 - v217
	if v364 == int32(0) {
		goto L69
	} else {
		goto L93
	}
L93:
	;
	base.MemoryFill(m, v355, l5, v364)
	goto L69
L94:
	;
	if v385 != 0 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	v388 = v229
	goto L96
L96:
	;
	if v216 != 0 {
		goto L101
	} else {
		goto L102
	}
L97:
	;
	base.MemoryFill(m, v229, l5, v385)
	goto L99
L98:
	;
	goto L99
L99:
	;
	v388 = v229 + v385
	goto L96
L100:
	;
	return v219
L101:
	;
	if v216 <= int32(0) {
		goto L100
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v499 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))) = uint8(v499)
	goto L100
L104:
	;
	v395 = base.I32_div_u_s(v216+int32(8), int32(9))
	v399 = v388 + v216
	v401 = v158 + v395<<(uint(int32(2))%32)
	v407 = v216
	goto L105
L105:
	;
	v414 = v401 - int32(4)
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4)))
	v416 = int32(9)
	if base.Ui32(v416) <= base.Ui32(v407) {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	goto L100
L107:
	;
	if v407 != int32(1) {
		goto L114
	} else {
		goto L115
	}
L108:
	;
	v419 = v416
	goto L110
L109:
	;
	v419 = v407
	goto L110
L110:
	;
	if v419&int32(1) == int32(0) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v436 = v399
	v437 = v415
	v438 = v419
	goto L107
L112:
	;
	goto L113
L113:
	;
	v424 = int32(1)
	v425 = v399 - v424
	v427 = base.I32_div_s(v415, int32(10))
	v432 = v427*int32(246) + v415 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 1))) = uint8(v432)
	v436 = v425
	v437 = v427
	v438 = v419 - v424
	goto L107
L114:
	;
	v449 = v437
	v450 = v436 - int32(2)
	v453 = v438
	goto L117
L115:
	;
	v481 = v436
	goto L116
L116:
	;
	v495 = int32(9)
	if v495 < v407 {
		v399 = v481
		v401 = v414
		v407 = v407 - v495
		goto L105
	} else {
		goto L120
	}
L117:
	;
	v458 = base.I32_div_s(v449, int32(10))
	v460 = base.I32_div_s(v449, int32(100))
	v461 = int32(246)
	v464 = int32(48)
	v465 = v458 + v460*v461 + v464
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 1))) = uint8(v465)
	v473 = v458*v461 + v449 + v464
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450+int32(1))), 0, 1))) = uint8(v473)
	v475 = int32(2)
	v476 = v450 - v475
	v478 = v453 - v475
	if v478 != 0 {
		v449 = v460
		v450 = v476
		v453 = v478
		goto L117
	} else {
		goto L119
	}
L118:
	;
	v481 = v476 + int32(2)
	goto L116
L119:
	;
	goto L118
L120:
	;
	goto L106
}
func F_deflateEnd(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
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
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	v6 = int32(-2)
	if l0 == int32(0) {
		v72 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v72
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v9 == int32(0) {
		v72 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v12 == int32(0) {
		v72 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v15 == int32(0) {
		v72 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v18 != l0 {
		v72 = v6
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	switch v20 - int32(57) {
	case 0, 12, 16, 34, 46, 56:
		goto L7
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		v72 = v6
		goto L1
	default:
		goto L8
	}
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	if v27 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	if v20 == int32(666) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if v20 != int32(42) {
		v72 = v6
		goto L1
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	m.T0[v12].(func(*base.Module, int32, int32))(m, v28, v27)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v35 = v15
	v36 = v12
	goto L13
L13:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 4)))
	if v37 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	return int32(0)
L15:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v35 = v34
	v36 = v33
	goto L13
L16:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	m.T0[v36].(func(*base.Module, int32, int32))(m, v38, v37)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L14
	} else {
		goto L19
	}
L17:
	;
	v43 = v35
	v44 = v36
	goto L18
L18:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 64, 4)))
	if v45 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v43 = v42
	v44 = v41
	goto L18
L20:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	m.T0[v44].(func(*base.Module, int32, int32))(m, v46, v45)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L14
	} else {
		goto L23
	}
L21:
	;
	v51 = v43
	v52 = v44
	goto L22
L22:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 56, 4)))
	if v53 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v51 = v50
	v52 = v49
	goto L22
L24:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	m.T0[v52].(func(*base.Module, int32, int32))(m, v54, v53)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L14
	} else {
		goto L27
	}
L25:
	;
	v59 = v51
	v60 = v52
	goto L26
L26:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	m.T0[v60].(func(*base.Module, int32, int32))(m, v61, v59)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L14
	} else {
		goto L28
	}
L27:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v59 = v58
	v60 = v57
	goto L26
L28:
	;
	v64 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v64
	if v20 == int32(113) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v70 = int32(-3)
	goto L31
L30:
	;
	v70 = v64
	goto L31
L31:
	;
	v72 = v70
	goto L1
}
func F_deflateInit2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8818096, 0, 1))))
	if v12 != int32(49) {
		v189 = int32(-6)
		return v189
	} else {
		v15 = int32(-2)
		if l0 == int32(0) {
			v189 = v15
			return v189
		} else {
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v18
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if v20 == v18 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
				v25 = int32(3007)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v25
				v28 = v25
			} else {
				v28 = v20
			}
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			if v29 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(3008)
			} else {
			}
			if l2 < int32(0) {
				if base.Ui32(l2) < base.Ui32(int32(-15)) {
					v189 = v15
					return v189
				} else {
					v47 = int32(0)
					v48 = int32(0) - l2
					v50 = v48
					v51 = v47
					v52 = int32(1)
					if base.Ui32(int32(4)) < base.Ui32(l4) {
						v189 = v15
						return v189
					} else {
						if l1 == int32(-1) {
							v58 = int32(6)
						} else {
							v58 = l1
						}
						if base.Ui32(int32(9)) < base.Ui32(v58) {
							v189 = v15
							return v189
						} else {
							if base.Ui32(l3-int32(10)) < base.Ui32(int32(-9)) {
								v189 = v15
								return v189
							} else {
								if base.Ui32(v50-int32(16)) < base.Ui32(int32(-8)) {
									v189 = v15
									return v189
								} else {
									if base.B2i32(v50 == int32(8))&v52 != 0 {
										v189 = v15
										return v189
									} else {
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
										v76 = m.T0[v28].(func(*base.Module, int32, int32, int32) int32)(m, v73, int32(1), int32(5836))
										mBase = m.M
										v79 = m.ExcPending
										if v79 != 0 {
											return int32(0)
										} else {
											if v76 == int32(0) {
												v189 = int32(-4)
												return v189
											} else {
												v82 = int32(8)
												base.MemoryFill(m, v76+v82, int32(0), int32(5828))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v76
												if v50 == v82 {
													v91 = int32(9)
												} else {
													v91 = v50
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 48, 4))) = v91
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 28, 4))) = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 24, 4))) = v51
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(42)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = l0
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 80, 4))) = l3 + int32(7)
												v102 = int32(1)
												v103 = v102 << (uint(v91) % 32)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 44, 4))) = v103
												v110 = base.I32_div_u_s((l3+int32(9))&int32(255), int32(3))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 88, 4))) = v110
												v113 = int32(128) << (uint(l3) % 32)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 84, 4))) = v113 - v102
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 76, 4))) = v113
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 52, 4))) = v103 - v102
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
												v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
												v124 = m.T0[v123].(func(*base.Module, int32, int32, int32) int32)(m, v121, v103, int32(2))
												mBase = m.M
												v125 = m.ExcPending
												if v125 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 56, 4))) = v124
													v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
													v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 44, 4)))
													v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
													v131 = m.T0[v130].(func(*base.Module, int32, int32, int32) int32)(m, v127, v128, int32(2))
													mBase = m.M
													v132 = m.ExcPending
													if v132 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 64, 4))) = v131
														v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
														v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 76, 4)))
														v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
														v138 = m.T0[v137].(func(*base.Module, int32, int32, int32) int32)(m, v134, v135, int32(2))
														mBase = m.M
														v139 = m.ExcPending
														if v139 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 5828, 4))) = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 68, 4))) = v138
															v144 = int32(64) << (uint(l3) % 32)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 5788, 4))) = v144
															v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
															v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
															v149 = m.T0[v148].(func(*base.Module, int32, int32, int32) int32)(m, v146, v144, int32(4))
															mBase = m.M
															v150 = m.ExcPending
															if v150 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = v149
																v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 5788, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4))) = v152 << (uint(int32(2)) % 32)
																v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 56, 4)))
																if v156 == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(666)
																	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16063224, 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v168
																	v170 = F_deflateEnd(m, l0)
																	mBase = m.M
																	v171 = m.ExcPending
																	if v171 != 0 {
																		return int32(0)
																	} else {
																		return int32(-4)
																	}
																} else {
																	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 64, 4)))
																	if v159 == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(666)
																		v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16063224, 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v168
																		v170 = F_deflateEnd(m, l0)
																		mBase = m.M
																		v171 = m.ExcPending
																		if v171 != 0 {
																			return int32(0)
																		} else {
																			return int32(-4)
																		}
																	} else {
																		v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 68, 4)))
																		if v162 == int32(0) {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(666)
																			v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16063224, 0, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v168
																			v170 = F_deflateEnd(m, l0)
																			mBase = m.M
																			v171 = m.ExcPending
																			if v171 != 0 {
																				return int32(0)
																			} else {
																				return int32(-4)
																			}
																		} else {
																			if v149 != 0 {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 136, 4))) = l4
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 132, 4))) = v58
																				v176 = int32(8)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 36, 1))) = uint8(v176)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 5784, 4))) = v152 + v149
																				v180 = int32(3)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 5796, 4))) = v152*v180 - v180
																				v185 = F_deflateReset(m, l0)
																				mBase = m.M
																				v189 = v185
																				return v189
																			} else {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(666)
																				v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16063224, 0, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v168
																				v170 = F_deflateEnd(m, l0)
																				mBase = m.M
																				v171 = m.ExcPending
																				if v171 != 0 {
																					return int32(0)
																				} else {
																					return int32(-4)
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
				if base.Ui32(l2) < base.Ui32(int32(16)) {
					v50 = l2
					v51 = int32(1)
					v52 = int32(0)
				} else {
					v47 = int32(2)
					v48 = l2 - int32(16)
					v50 = v48
					v51 = v47
					v52 = int32(1)
				}
				if base.Ui32(int32(4)) < base.Ui32(l4) {
					v189 = v15
					return v189
				} else {
					if l1 == int32(-1) {
						v58 = int32(6)
					} else {
						v58 = l1
					}
					if base.Ui32(int32(9)) < base.Ui32(v58) {
						v189 = v15
						return v189
					} else {
						if base.Ui32(l3-int32(10)) < base.Ui32(int32(-9)) {
							v189 = v15
							return v189
						} else {
							if base.Ui32(v50-int32(16)) < base.Ui32(int32(-8)) {
								v189 = v15
								return v189
							} else {
								if base.B2i32(v50 == int32(8))&v52 != 0 {
									v189 = v15
									return v189
								} else {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
									v76 = m.T0[v28].(func(*base.Module, int32, int32, int32) int32)(m, v73, int32(1), int32(5836))
									mBase = m.M
									v79 = m.ExcPending
									if v79 != 0 {
										return int32(0)
									} else {
										if v76 == int32(0) {
											v189 = int32(-4)
											return v189
										} else {
											v82 = int32(8)
											base.MemoryFill(m, v76+v82, int32(0), int32(5828))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v76
											if v50 == v82 {
												v91 = int32(9)
											} else {
												v91 = v50
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 48, 4))) = v91
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 28, 4))) = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 24, 4))) = v51
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(42)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = l0
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 80, 4))) = l3 + int32(7)
											v102 = int32(1)
											v103 = v102 << (uint(v91) % 32)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 44, 4))) = v103
											v110 = base.I32_div_u_s((l3+int32(9))&int32(255), int32(3))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 88, 4))) = v110
											v113 = int32(128) << (uint(l3) % 32)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 84, 4))) = v113 - v102
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 76, 4))) = v113
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 52, 4))) = v103 - v102
											v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
											v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
											v124 = m.T0[v123].(func(*base.Module, int32, int32, int32) int32)(m, v121, v103, int32(2))
											mBase = m.M
											v125 = m.ExcPending
											if v125 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 56, 4))) = v124
												v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
												v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 44, 4)))
												v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
												v131 = m.T0[v130].(func(*base.Module, int32, int32, int32) int32)(m, v127, v128, int32(2))
												mBase = m.M
												v132 = m.ExcPending
												if v132 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 64, 4))) = v131
													v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
													v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 76, 4)))
													v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
													v138 = m.T0[v137].(func(*base.Module, int32, int32, int32) int32)(m, v134, v135, int32(2))
													mBase = m.M
													v139 = m.ExcPending
													if v139 != 0 {
														return int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 5828, 4))) = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 68, 4))) = v138
														v144 = int32(64) << (uint(l3) % 32)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 5788, 4))) = v144
														v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
														v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
														v149 = m.T0[v148].(func(*base.Module, int32, int32, int32) int32)(m, v146, v144, int32(4))
														mBase = m.M
														v150 = m.ExcPending
														if v150 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = v149
															v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 5788, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4))) = v152 << (uint(int32(2)) % 32)
															v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 56, 4)))
															if v156 == int32(0) {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(666)
																v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16063224, 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v168
																v170 = F_deflateEnd(m, l0)
																mBase = m.M
																v171 = m.ExcPending
																if v171 != 0 {
																	return int32(0)
																} else {
																	return int32(-4)
																}
															} else {
																v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 64, 4)))
																if v159 == int32(0) {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(666)
																	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16063224, 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v168
																	v170 = F_deflateEnd(m, l0)
																	mBase = m.M
																	v171 = m.ExcPending
																	if v171 != 0 {
																		return int32(0)
																	} else {
																		return int32(-4)
																	}
																} else {
																	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 68, 4)))
																	if v162 == int32(0) {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(666)
																		v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16063224, 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v168
																		v170 = F_deflateEnd(m, l0)
																		mBase = m.M
																		v171 = m.ExcPending
																		if v171 != 0 {
																			return int32(0)
																		} else {
																			return int32(-4)
																		}
																	} else {
																		if v149 != 0 {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 136, 4))) = l4
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 132, 4))) = v58
																			v176 = int32(8)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 36, 1))) = uint8(v176)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 5784, 4))) = v152 + v149
																			v180 = int32(3)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 5796, 4))) = v152*v180 - v180
																			v185 = F_deflateReset(m, l0)
																			mBase = m.M
																			v189 = v185
																			return v189
																		} else {
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(666)
																			v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16063224, 0, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v168
																			v170 = F_deflateEnd(m, l0)
																			mBase = m.M
																			v171 = m.ExcPending
																			if v171 != 0 {
																				return int32(0)
																			} else {
																				return int32(-4)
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
func F_deflateInit_(m *base.Module, l0 int32, l1 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F_deflateInit2_(m, l0, l1, int32(15), int32(8), int32(0))
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_deflate_fast(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v169 int32
	_ = v169
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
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
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v513 int32
	_ = v513
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v656 int32
	_ = v656
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v698 int32
	_ = v698
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	goto L2
L1:
	;
	v609 = int32(2)
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if base.Ui32(v609) <= base.Ui32(v610) {
		goto L93
	} else {
		goto L94
	}
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if base.Ui32(v27) <= base.Ui32(int32(261)) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	return int32(0)
L4:
	;
	if base.Ui32(int32(3)) <= base.Ui32(v317) {
		goto L59
	} else {
		goto L60
	}
L5:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v317 = v316
	goto L4
L6:
	;
	F_fill_window(m, l0)
	mBase = m.M
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if l1 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v43+int32(2))), 0, 1))))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v52 = v41 & (v47 ^ v48<<(uint(v49)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v52
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v57 = int32(1)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v52<<(uint(v57)%32))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v42&v55<<(uint(v57)%32))), 0, 2))) = uint16(v64)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+v67<<(uint(v57)%32))), 0, 2))) = uint16(v71)
	if v64 == int32(0) {
		goto L5
	} else {
		goto L14
	}
L9:
	;
	if v31 == int32(0) {
		goto L1
	} else {
		goto L12
	}
L10:
	;
	if base.Ui32(int32(262)) <= base.Ui32(v31) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	return int32(0)
L12:
	;
	if base.Ui32(v31) < base.Ui32(int32(3)) {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	goto L8
L14:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	if base.Ui32(v75-int32(262)) < base.Ui32(v78-v64) {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if base.Ui32(v101) < base.Ui32(v102) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v312
	v317 = v312
	goto L4
L17:
	;
	v104 = v98
	goto L19
L18:
	;
	v104 = int32(base.Ui32(v98) >> (uint(int32(2)) % 32))
	goto L19
L19:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v109 = v105 - v106 + int32(262)
	if base.Ui32(v109) <= base.Ui32(v105) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v112 = v109
	goto L22
L21:
	;
	v112 = int32(0)
	goto L22
L22:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if base.Ui32(v113) < base.Ui32(v114) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v116 = v113
	goto L25
L24:
	;
	v116 = v114
	goto L25
L25:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v118 = v117 + v105
	v121 = v101 + v118
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121-int32(1))), 0, 1))))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v129 = v64
	v133 = v101
	v138 = v104
	v139 = v122
	v140 = v125
	goto L26
L26:
	;
	v147 = v129 + v117
	v148 = v147 + v133
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	if v149 != v139 {
		v270 = v133
		v276 = v139
		v277 = v140
		goto L29
	} else {
		goto L30
	}
L27:
	;
	if base.Ui32(v297) < base.Ui32(v114) {
		goto L54
	} else {
		goto L55
	}
L28:
	;
	goto L27
L29:
	;
	v288 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v129&v126<<(uint(int32(1))%32))), 0, 2))))
	if base.Ui32(v288) <= base.Ui32(v112) {
		v297 = v270
		goto L28
	} else {
		goto L52
	}
L30:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148-int32(1))), 0, 1))))
	if v153 != v140 {
		v270 = v133
		v276 = v139
		v277 = v140
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	if v155 != v156 {
		v270 = v133
		v276 = v139
		v277 = v140
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1, 1))))
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 1, 1))))
	if v158 != v159 {
		v270 = v133
		v276 = v139
		v277 = v140
		goto L29
	} else {
		goto L33
	}
L33:
	;
	v169 = int32(0)
	goto L35
L34:
	;
	v253 = v251 - (v118 + int32(258))
	v255 = v253 + int32(258)
	if v255 <= v133 {
		v270 = v133
		v276 = v139
		v277 = v140
		goto L29
	} else {
		goto L48
	}
L35:
	;
	v181 = v118 + v169
	v182 = int32(3)
	v183 = v181 + v182
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	v185 = v169 + v147
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v182)), 0, 1))))
	if v184 != v188 {
		v251 = v183
		goto L34
	} else {
		goto L37
	}
L36:
	;
	v251 = v233 + v118 + int32(2)
	goto L34
L37:
	;
	v190 = int32(4)
	v191 = v181 + v190
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v190)), 0, 1))))
	if v192 != v195 {
		v251 = v191
		goto L34
	} else {
		goto L38
	}
L38:
	;
	v197 = int32(5)
	v198 = v181 + v197
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v197)), 0, 1))))
	if v199 != v202 {
		v251 = v198
		goto L34
	} else {
		goto L39
	}
L39:
	;
	v204 = int32(6)
	v205 = v181 + v204
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 1))))
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v204)), 0, 1))))
	if v206 != v209 {
		v251 = v205
		goto L34
	} else {
		goto L40
	}
L40:
	;
	v211 = int32(7)
	v212 = v181 + v211
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))))
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v211)), 0, 1))))
	if v213 != v216 {
		v251 = v212
		goto L34
	} else {
		goto L41
	}
L41:
	;
	v218 = int32(8)
	v219 = v181 + v218
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v218)), 0, 1))))
	if v220 != v223 {
		v251 = v219
		goto L34
	} else {
		goto L42
	}
L42:
	;
	v225 = int32(9)
	v226 = v181 + v225
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))))
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v225)), 0, 1))))
	if v227 != v230 {
		v251 = v226
		goto L34
	} else {
		goto L43
	}
L43:
	;
	v233 = v169 + int32(8)
	v234 = int32(10)
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+v234)), 0, 1))))
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+v234)), 0, 1))))
	if v236 == v239 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	if base.Ui32(v169+int32(2)) < base.Ui32(int32(250)) {
		v169 = v233
		goto L35
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	goto L36
L47:
	;
	goto L46
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v129
	if v116 <= v255 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v297 = v255
	goto L28
L50:
	;
	goto L51
L51:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255+v118)), 0, 1))))
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+v118+int32(257))), 0, 1))))
	v270 = v255
	v276 = v260
	v277 = v264
	goto L29
L52:
	;
	v291 = v138 - int32(1)
	if v291 != 0 {
		v129 = v288
		v133 = v270
		v138 = v291
		v139 = v276
		v140 = v277
		goto L26
	} else {
		goto L53
	}
L53:
	;
	v297 = v270
	goto L28
L54:
	;
	v312 = v297
	goto L56
L55:
	;
	v312 = v114
	goto L56
L56:
	;
	goto L16
L57:
	;
	v521 = int32(0)
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v521 <= v522 {
		goto L73
	} else {
		goto L74
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(0)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v495 = v494 + v381
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v495
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v498 = v497 + v495
	v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v499
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498+int32(1))), 0, 1))))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v501 & (v504 ^ v499<<(uint(v505)%32))
	if v384 != v385 {
		goto L2
	} else {
		goto L72
	}
L59:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4)))
	v322 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4))) = v321 + v322
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5784, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v329 = v327 - v328
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+v325)), 0, 1))) = uint8(v329)
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4))) = v331 + v322
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5784, 4)))
	v338 = int32(base.Ui32(v329) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331+v335)), 0, 1))) = uint8(v338)
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4))) = v340 + v322
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5784, 4)))
	v347 = v317 - int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+v344)), 0, 1))) = uint8(v347)
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347&int32(255))), 16063760, 1))))
	v354 = l0 + int32(1176) + v351<<(uint(int32(2))%32)
	v355 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 2))))
	v357 = v355 + v322
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 2))) = uint16(v357)
	v362 = (v329 - v322) & int32(65535)
	if base.Ui32(v362) < base.Ui32(int32(256)) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L61
L61:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447+v448)), 0, 1))))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4)))
	v452 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4))) = v451 + v452
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5784, 4)))
	v457 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+v455)), 0, 1))) = uint8(v457)
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4))) = v459 + v452
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5784, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459+v463)), 0, 1))) = uint8(v457)
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4))) = v467 + v452
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5784, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467+v471)), 0, 1))) = uint8(v450)
	v476 = l0 + int32(148) + v450<<(uint(int32(2))%32)
	v477 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 2))))
	v479 = v477 + v452
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 2))) = uint16(v479)
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v481 - v452
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v487 = v485 + v452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v487
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5796, 4)))
	if v489 != v490 {
		goto L2
	} else {
		goto L71
	}
L62:
	;
	v371 = v362 + int32(16063248)
	goto L64
L63:
	;
	v371 = int32(base.Ui32(v362)>>(uint(int32(7))%32)) + int32(16063504)
	goto L64
L64:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	v375 = l0 + int32(2440) + v372<<(uint(int32(2))%32)
	v376 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 2))))
	v378 = v376 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 2))) = uint16(v378)
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v382 = v380 - v381
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v382
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5796, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if base.Ui32(v386) < base.Ui32(v381) {
		goto L58
	} else {
		goto L65
	}
L65:
	;
	if base.Ui32(v382) < base.Ui32(int32(3)) {
		goto L58
	} else {
		goto L66
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v381 - int32(1)
	goto L67
L67:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v404 = int32(1)
	v405 = v403 + v404
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v405
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403+v408+int32(3))), 0, 1))))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v417 = v407 & (v412 ^ v413<<(uint(v414)%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v417
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425+v417<<(uint(v404)%32))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419+v420&v405<<(uint(v404)%32))), 0, 2))) = uint16(v429)
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431+v432<<(uint(v404)%32))), 0, 2))) = uint16(v436)
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v440 = v438 - v404
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v440
	if v440 != 0 {
		goto L67
	} else {
		goto L69
	}
L68:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v444 = v442 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v444
	if v384 != v385 {
		goto L2
	} else {
		goto L70
	}
L69:
	;
	goto L68
L70:
	;
	v513 = v444
	goto L57
L71:
	;
	v513 = v487
	goto L57
L72:
	;
	v513 = v495
	goto L57
L73:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v527 = v525 + v522
	goto L75
L74:
	;
	v527 = v521
	goto L75
L75:
	;
	F__tr_flush_block(m, l0, v527, v513-v522, int32(0))
	mBase = m.M
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v531
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 28, 4)))
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 5820, 4)))
	if v536 == int32(16) {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 20, 4)))
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 16, 4)))
	if base.Ui32(v577) < base.Ui32(v578) {
		goto L84
	} else {
		goto L85
	}
L77:
	;
	goto L76
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 5820, 4))) = v574
	goto L77
L79:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 20, 4)))
	v540 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 20, 4))) = v539 + v540
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 8, 4)))
	v545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 5816, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539+v543)), 0, 1))) = uint8(v545)
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 20, 4))) = v547 + v540
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 8, 4)))
	v553 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 5817, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547+v551)), 0, 1))) = uint8(v553)
	v555 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 5816, 2))) = uint16(v555)
	v574 = v555
	goto L78
L80:
	;
	goto L81
L81:
	;
	if v536 < int32(8) {
		goto L77
	} else {
		goto L82
	}
L82:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 20, 4))) = v560 + int32(1)
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 8, 4)))
	v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 5816, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+v564)), 0, 1))) = uint8(v566)
	v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 5817, 1))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 5816, 2))) = uint16(v568)
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 5820, 4)))
	v574 = v570 - int32(8)
	goto L78
L83:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 16, 4)))
	if v606 != 0 {
		goto L2
	} else {
		goto L92
	}
L84:
	;
	v580 = v577
	goto L86
L85:
	;
	v580 = v578
	goto L86
L86:
	;
	if v580 == int32(0) {
		goto L83
	} else {
		goto L87
	}
L87:
	;
	if v580 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 12, 4)))
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 16, 4)))
	base.MemoryCopy(m, v583, v584, v580)
	goto L90
L89:
	;
	goto L90
L90:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 12, 4))) = v586 + v580
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 16, 4))) = v589 + v580
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 20, 4))) = v592 + v580
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 16, 4))) = v595 - v580
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 20, 4))) = v598 - v580
	if v598 != v580 {
		goto L83
	} else {
		goto L91
	}
L91:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 16, 4))) = v602
	goto L83
L92:
	;
	goto L3
L93:
	;
	v613 = v609
	goto L95
L94:
	;
	v613 = v610
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5812, 4))) = v613
	if l1 == int32(4) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v617 = int32(0)
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v617 <= v618 {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	goto L98
L98:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4)))
	if v707 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L99:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v623 = v621 + v618
	goto L101
L100:
	;
	v623 = v617
	goto L101
L101:
	;
	F__tr_flush_block(m, l0, v623, v610-v618, int32(1))
	mBase = m.M
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v627
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 28, 4)))
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 5820, 4)))
	if v632 == int32(16) {
		goto L105
	} else {
		goto L106
	}
L102:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 20, 4)))
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 16, 4)))
	if base.Ui32(v673) < base.Ui32(v674) {
		goto L110
	} else {
		goto L111
	}
L103:
	;
	goto L102
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 5820, 4))) = v670
	goto L103
L105:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 20, 4)))
	v636 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 20, 4))) = v635 + v636
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 8, 4)))
	v641 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 5816, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+v639)), 0, 1))) = uint8(v641)
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 20, 4))) = v643 + v636
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 8, 4)))
	v649 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 5817, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643+v647)), 0, 1))) = uint8(v649)
	v651 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 5816, 2))) = uint16(v651)
	v670 = v651
	goto L104
L106:
	;
	goto L107
L107:
	;
	if v632 < int32(8) {
		goto L103
	} else {
		goto L108
	}
L108:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 20, 4))) = v656 + int32(1)
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 8, 4)))
	v662 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 5816, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656+v660)), 0, 1))) = uint8(v662)
	v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 5817, 1))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 5816, 2))) = uint16(v664)
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 5820, 4)))
	v670 = v666 - int32(8)
	goto L104
L109:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 16, 4)))
	if v704 != 0 {
		goto L118
	} else {
		goto L119
	}
L110:
	;
	v676 = v673
	goto L112
L111:
	;
	v676 = v674
	goto L112
L112:
	;
	if v676 == int32(0) {
		goto L109
	} else {
		goto L113
	}
L113:
	;
	if v676 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 12, 4)))
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 16, 4)))
	base.MemoryCopy(m, v679, v680, v676)
	goto L116
L115:
	;
	goto L116
L116:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 12, 4))) = v682 + v676
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 16, 4))) = v685 + v676
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 20, 4))) = v688 + v676
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 16, 4))) = v691 - v676
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 20, 4))) = v694 - v676
	if v694 != v676 {
		goto L109
	} else {
		goto L117
	}
L117:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 16, 4))) = v698
	goto L109
L118:
	;
	v705 = int32(3)
	goto L120
L119:
	;
	v705 = int32(2)
	goto L120
L120:
	;
	return v705
L121:
	;
	return int32(1)
L122:
	;
	v710 = int32(0)
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v710 <= v711 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v716 = v714 + v711
	goto L125
L124:
	;
	v716 = v710
	goto L125
L125:
	;
	F__tr_flush_block(m, l0, v716, v610-v711, int32(0))
	mBase = m.M
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v720
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 28, 4)))
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 5820, 4)))
	if v725 == int32(16) {
		goto L129
	} else {
		goto L130
	}
L126:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 20, 4)))
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 16, 4)))
	if base.Ui32(v766) < base.Ui32(v767) {
		goto L134
	} else {
		goto L135
	}
L127:
	;
	goto L126
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 5820, 4))) = v763
	goto L127
L129:
	;
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 20, 4)))
	v729 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 20, 4))) = v728 + v729
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 8, 4)))
	v734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 5816, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728+v732)), 0, 1))) = uint8(v734)
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 20, 4))) = v736 + v729
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 8, 4)))
	v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 5817, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736+v740)), 0, 1))) = uint8(v742)
	v744 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 5816, 2))) = uint16(v744)
	v763 = v744
	goto L128
L130:
	;
	goto L131
L131:
	;
	if v725 < int32(8) {
		goto L127
	} else {
		goto L132
	}
L132:
	;
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 20, 4))) = v749 + int32(1)
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 8, 4)))
	v755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 5816, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749+v753)), 0, 1))) = uint8(v755)
	v757 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 5817, 1))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 5816, 2))) = uint16(v757)
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 5820, 4)))
	v763 = v759 - int32(8)
	goto L128
L133:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 16, 4)))
	if v795 != 0 {
		goto L121
	} else {
		goto L142
	}
L134:
	;
	v769 = v766
	goto L136
L135:
	;
	v769 = v767
	goto L136
L136:
	;
	if v769 == int32(0) {
		goto L133
	} else {
		goto L137
	}
L137:
	;
	if v769 != 0 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 12, 4)))
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 16, 4)))
	base.MemoryCopy(m, v772, v773, v769)
	goto L140
L139:
	;
	goto L140
L140:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 12, 4))) = v775 + v769
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 16, 4))) = v778 + v769
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 20, 4))) = v781 + v769
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 16, 4))) = v784 - v769
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 20, 4))) = v787 - v769
	if v787 != v769 {
		goto L133
	} else {
		goto L141
	}
L141:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 16, 4))) = v791
	goto L133
L142:
	;
	return int32(0)
}
func F_del_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v79 int64
	_ = v79
	var v80 int64
	_ = v80
	var v89 int64
	_ = v89
	var v97 int64
	_ = v97
	var v103 int64
	_ = v103
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v122 int64
	_ = v122
	var v133 int64
	_ = v133
	var v147 int64
	_ = v147
	var v148 int64
	_ = v148
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v168 int64
	_ = v168
	var v169 int64
	_ = v169
	var v170 int64
	_ = v170
	var v174 int64
	_ = v174
	var v178 int64
	_ = v178
	var v184 int64
	_ = v184
	var v185 int64
	_ = v185
	var v186 int64
	_ = v186
	var v190 int64
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int64
	_ = v209
	var v212 int64
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v325 int32
	_ = v325
	var v332 int32
	_ = v332
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344, v344__h uint64
	_, _ = v344, v344__h
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v441 int32
	_ = v441
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	v22 = m.G0
	v24 = v22 - int32(112)
	m.G0 = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100, 4))) = l4
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v32 = v24 + int32(104) - v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 2))))
	if base.Ui32(v32) <= base.Ui32(v34+int32(32768)) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v24 + int32(112)
	return v635
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))) = v58
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v68 = v66 + v67
	v69 = F__ma_get_last_key(m, v24+int32(20), l3, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L6
	} else {
		goto L11
	}
L3:
	;
	v52 = F_my_malloc(m, v34, int32(65552))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	if base.B2i32(base.Ui32(v32) <= base.Ui32(v34|int32(65536)))&base.B2i32(base.Ui32(int32(4097)) <= base.Ui32(v34)) != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v48 = v24 - (v34+int32(15))&int32(131056)
	m.G0 = v48
	v57 = v48
	v58 = v48
	v59 = int32(1)
	goto L2
L6:
	;
	return int32(0)
L7:
	;
	if v52 != 0 {
		v57 = v24
		v58 = v52
		v59 = int32(0)
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v635 = int32(1)
	goto L1
L9:
	;
	F_my_free(m, v58)
	mBase = m.M
	v630 = m.ExcPending
	if v630 != 0 {
		goto L6
	} else {
		goto L134
	}
L10:
	;
	v617 = int32(-1)
	if v59 != 0 {
		v635 = v617
		goto L1
	} else {
		goto L133
	}
L11:
	;
	if v69 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	if v62 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	F_my_free(m, v601)
	mBase = m.M
	v605 = m.ExcPending
	if v605 != 0 {
		goto L6
	} else {
		goto L132
	}
L14:
	;
	v516 = F__ma_fetch_keypage(m, v24+int32(40), l0, v33, v212, int32(4), v511)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L6
	} else {
		goto L104
	}
L15:
	;
	v74 = v68 - v62
	switch v62 - int32(1) {
	case 0:
		goto L20
	case 1:
		goto L21
	case 2:
		goto L22
	case 3:
		goto L23
	case 4:
		goto L24
	case 5:
		goto L25
	case 6:
		goto L26
	default:
		v209 = int64(-1)
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v246 = v69 - v245
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = v246
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v248-int32(1))), 0, 1))) = uint8(v246)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1380, 4)))
	v259 = int32(base.Ui32(v246) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+v254-int32(2))), 0, 1))) = uint8(v259)
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1543, 1))))
	if v261 != 0 {
		goto L32
	} else {
		goto L33
	}
L18:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 8))) = v212
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4)))
	v218 = v24 + int32(108) - v217
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 46, 2))))
	v220 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 56, 2))))
	v223 = v219 + v220<<(uint(int32(1))%32)
	if base.Ui32(v218) <= base.Ui32(v223+int32(32768)) {
		goto L27
	} else {
		goto L28
	}
L19:
	;
	v212 = v209
	goto L18
L20:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	v209 = base.I64_extend_i32_u(v205 * v206)
	goto L19
L21:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1, 1))))
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	v212 = base.I64_extend_i32_u(v196 * (v197 | v198<<(uint(int32(8))%32)))
	goto L18
L22:
	;
	v184 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v185 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 1))))
	v186 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1, 1))))
	v190 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	v212 = v184 * (v185 | v186<<(uint(int64(8))%64) | v190<<(uint(int64(16))%64))
	goto L18
L23:
	;
	v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v169 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 3, 1))))
	v170 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 1))))
	v174 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1, 1))))
	v178 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	v212 = v168 * (v169 | v170<<(uint(int64(8))%64) | v174<<(uint(int64(16))%64) | v178<<(uint(int64(24))%64))
	goto L18
L24:
	;
	v147 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v148 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(1))), 0, 4)))
	v159 = int32(8)
	v212 = v147 * (v148<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v153^base.I32_rotr(v153, int32(16)))&int32(-16711936))>>(uint(v159)%32))^base.I32_rotr(v153, v159)))
	goto L18
L25:
	;
	v111 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v112 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))))
	v122 = int64(8)
	v133 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(4))), 0, 2))))
	v212 = v111 * (v112<<(uint(int64(40))%64)&int64(280375465082880) | v112<<(uint(int64(24))%64)&int64(1095216660480) | (v112<<(uint(v122)%64)&int64(4278190080) | int64(base.Ui64(v112)>>(uint(v122)%64))&int64(16711680) | (v133<<(uint(v122)%64)&int64(65280) | int64(base.Ui64(v133<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L18
L26:
	;
	v79 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v80 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))))
	v89 = int64(16)
	v97 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 2))))
	v103 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 6, 1))))
	v212 = v79 * (v80<<(uint(int64(48))%64)&int64(71776119061217280) | (v80<<(uint(int64(32))%64)&int64(280375465082880) | v80<<(uint(v89)%64)&int64(1095216660480)) | (v80&int64(4278190080) | v97<<(uint(v89)%64)&int64(16711680) | (v103 | v97&int64(65280))))
	goto L18
L27:
	;
	v242 = F_my_malloc(m, v223, int32(65552))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L6
	} else {
		goto L30
	}
L28:
	;
	if base.B2i32(base.Ui32(int32(4096)) < base.Ui32(v223))&base.B2i32(base.Ui32(v218) <= base.Ui32(v223+int32(65536))) != 0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v237 = v57 - (v223+int32(15))&int32(524272)
	m.G0 = v237
	v511 = v237
	v512 = int32(1)
	goto L14
L30:
	;
	if v242 != 0 {
		v511 = v242
		v512 = int32(0)
		goto L14
	} else {
		goto L31
	}
L31:
	;
	v601 = int32(0)
	goto L13
L32:
	;
	v262 = F__ma_log_suffix(m, l3, v66, v246)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L6
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v269 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v265<<(uint(int32(4))%32))), 12, 1))) = uint8(v269)
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1114, 1))))
	if v272 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	if v262 != 0 {
		goto L10
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v274 = int32(50)
	goto L39
L38:
	;
	v273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 48, 2))))
	v274 = v273
	goto L39
L39:
	;
	if base.Ui32(v274) < base.Ui32(v246) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v278 = F__ma_write_keypage(m, l3, int32(2), int32(3))
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L6
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = l6
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 888, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1380, 4)))
	if v284+(v285+v286) != l4 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	if v278 != 0 {
		goto L10
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v290 = F__ma_get_last_key(m, v24, l2, l4)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L6
	} else {
		goto L48
	}
L46:
	;
	v296 = int32(0)
	v297 = v284
	goto L47
L47:
	;
	v301 = v285 + v282
	if l4 != v301 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	if v290 == int32(0) {
		goto L10
	} else {
		goto L49
	}
L49:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 888, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v296 = v295
	v297 = v294
	goto L47
L50:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 100, 4)))
	m.T0[v449].(func(*base.Module, int32, int32, int32))(m, v33, l4, v24+int32(40))
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L6
	} else {
		goto L83
	}
L51:
	;
	v303 = l4
	goto L53
L52:
	;
	v303 = int32(0)
	goto L53
L53:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 96, 4)))
	v307 = m.T0[v306].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v24+int32(20), v297, v303, v296, v296, v24+int32(40))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L6
	} else {
		goto L54
	}
L54:
	;
	if int32(0) < v307 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v311 = v301 + v307
	v312 = v301 - l4
	if v312 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	goto L57
L57:
	;
	v441 = v301 + v307 - l4
	if v441 == int32(0) {
		goto L50
	} else {
		goto L82
	}
L58:
	;
	goto L50
L59:
	;
	goto L58
L60:
	;
	if base.Ui32(v312) < base.Ui32(int32(16)) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v365 = v359 & int32(3)
	if v365 != 0 {
		goto L72
	} else {
		goto L73
	}
L62:
	;
	v354 = v311
	v355 = v301
	v359 = v312
	goto L61
L63:
	;
	goto L64
L64:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v311-v301) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v354 = v311
	v355 = v301
	v359 = v312
	goto L61
L66:
	;
	goto L67
L67:
	;
	v325 = int32(16)
	v332 = v312 & int32(-16)
	v338 = v301 - v325
	v339 = v311 - v325
	v342 = v332
	goto L68
L68:
	;
	v343 = int32(0)
	base.Simd_p_fx0(m, v338, v339)
	v347 = int32(16)
	v352 = v342 - v347
	if v352 != 0 {
		v338 = v338 - v347
		v339 = v339 - v347
		v342 = v352
		goto L68
	} else {
		goto L70
	}
L69:
	;
	if v312 == v332 {
		goto L59
	} else {
		goto L71
	}
L70:
	;
	goto L69
L71:
	;
	v354 = v311 - v332
	v355 = v301 - v332
	v359 = v312 & int32(15)
	goto L61
L72:
	;
	v368 = v354
	v369 = v355
	v371 = v365
	goto L75
L73:
	;
	v384 = v354
	v385 = v355
	v389 = v359
	goto L74
L74:
	;
	if base.Ui32(v359-int32(1)) < base.Ui32(int32(3)) {
		goto L59
	} else {
		goto L78
	}
L75:
	;
	v376 = int32(1)
	v377 = v368 - v376
	v379 = v369 - v376
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))) = uint8(v380)
	v383 = v371 - v376
	if v383 != 0 {
		v368 = v377
		v369 = v379
		v371 = v383
		goto L75
	} else {
		goto L77
	}
L76:
	;
	v384 = v377
	v385 = v379
	v389 = v359 & int32(-4)
	goto L74
L77:
	;
	goto L76
L78:
	;
	v394 = int32(4)
	v401 = v384 - v394
	v402 = v385 - v394
	v403 = v389
	goto L79
L79:
	;
	v406 = int32(3)
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402+v406)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+v406)), 0, 1))) = uint8(v410)
	v412 = int32(2)
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402+v412)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+v412)), 0, 1))) = uint8(v416)
	v418 = int32(1)
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402+v418)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+v418)), 0, 1))) = uint8(v422)
	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))) = uint8(v424)
	v426 = int32(4)
	v431 = v403 - v426
	if v431 != 0 {
		v401 = v401 - v426
		v402 = v402 - v426
		v403 = v431
		goto L79
	} else {
		goto L81
	}
L80:
	;
	goto L59
L81:
	;
	goto L80
L82:
	;
	base.MemoryCopy(m, l4, l4-v307, v441)
	goto L50
L83:
	;
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 38, 1))))
	if v452&int32(24) != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v457 = v455 | int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4))) = v457
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459+v460-int32(3))), 0, 1))) = uint8(v457)
	goto L86
L85:
	;
	goto L86
L86:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 888, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 88, 4)))
	v470 = m.T0[v469].(func(*base.Module, int32, int32, int32, int32) int32)(m, v24, v63, v466, v24+int32(100))
	mBase = m.M
	v471 = m.ExcPending
	if v471 != 0 {
		goto L6
	} else {
		goto L87
	}
L87:
	;
	if v470 == int32(0) {
		goto L10
	} else {
		goto L88
	}
L88:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100, 4)))
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 888, 4)))
	F__ma_kpointer(m, l0, v474-v475, l5)
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L6
	} else {
		goto L89
	}
L89:
	;
	v479 = v307 + v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v479
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481+v482-int32(1))), 0, 1))) = uint8(v479)
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1380, 4)))
	v493 = int32(base.Ui32(v479) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487+v488-int32(2))), 0, 1))) = uint8(v493)
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1543, 1))))
	if v495 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4)))
	v498 = F__ma_log_add(m, l2, l4, v496, v497)
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L6
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	if v59 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	if v498 != 0 {
		goto L10
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	F_my_free(m, v58)
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L6
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1114, 1))))
	if v507 != 0 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L97
L99:
	;
	v509 = int32(50)
	goto L101
L100:
	;
	v508 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 48, 2))))
	v509 = v508
	goto L101
L101:
	;
	v635 = base.B2i32(base.Ui32(v246) <= base.Ui32(v509))
	goto L1
L102:
	;
	if v512 != 0 {
		goto L10
	} else {
		goto L131
	}
L103:
	;
	if v512 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L104:
	;
	if v516 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v588 = int32(-1)
	goto L103
L106:
	;
	goto L107
L107:
	;
	v521 = F_del_2(m, l0, l1, l2, v24+int32(40), l4, l5, l6)
	mBase = m.M
	v522 = m.ExcPending
	if v522 != 0 {
		goto L6
	} else {
		goto L109
	}
L108:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v580 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575+v576<<(uint(int32(4))%32))), 12, 1))) = uint8(v580)
	if v573 != 0 {
		v588 = v573
		goto L103
	} else {
		goto L123
	}
L109:
	;
	if v521 <= int32(0) {
		v573 = v521
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v527 = v525 + v526
	if v521 == int32(1) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v532 = F_underflow_2(m, l0, v33, l3, v24+int32(40), v527)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L6
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	v558 = F__ma_write_keypage(m, v24+int32(40), int32(2), int32(3))
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L6
	} else {
		goto L118
	}
L114:
	;
	if v532 < int32(0) {
		goto L102
	} else {
		goto L115
	}
L115:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1468, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if base.Ui32(v537) <= base.Ui32(v536) {
		v573 = v532
		goto L108
	} else {
		goto L116
	}
L116:
	;
	v539 = int32(0)
	v543 = F__ma_split_page(m, l0, l1, l3, v536, v539, v539, v539, l6, v539)
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L6
	} else {
		goto L117
	}
L117:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v550 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545+v546<<(uint(int32(4))%32))), 12, 1))) = uint8(v550)
	v588 = v543 | int32(2)
	goto L103
L118:
	;
	if v558 != 0 {
		goto L102
	} else {
		goto L119
	}
L119:
	;
	v562 = F__ma_get_last_key(m, v24+int32(20), l3, v527)
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L6
	} else {
		goto L120
	}
L120:
	;
	if v562 == int32(0) {
		goto L102
	} else {
		goto L121
	}
L121:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	v567 = int32(0)
	v570 = F__ma_insert(m, l0, l1, l3, v527, v566, v567, v567, v567)
	mBase = m.M
	v571 = m.ExcPending
	if v571 != 0 {
		goto L6
	} else {
		goto L122
	}
L122:
	;
	v573 = v570
	goto L108
L123:
	;
	v584 = F__ma_write_keypage(m, l3, int32(2), int32(3))
	mBase = m.M
	v585 = m.ExcPending
	if v585 != 0 {
		goto L6
	} else {
		goto L124
	}
L124:
	;
	if v584 != 0 {
		goto L102
	} else {
		goto L125
	}
L125:
	;
	v588 = int32(0)
	goto L103
L126:
	;
	F_my_free(m, v511)
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		goto L6
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	if v59 == int32(0) {
		v622 = v588
		goto L9
	} else {
		goto L130
	}
L129:
	;
	goto L128
L130:
	;
	v635 = v588
	goto L1
L131:
	;
	v601 = v511
	goto L13
L132:
	;
	goto L10
L133:
	;
	v622 = v617
	goto L9
L134:
	;
	v635 = v622
	goto L1
}
func F_delete_queue(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F_my_free(m, v2)
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
		return
	}
}
func F_der_to_enc_pem_alloc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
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
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	v9 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v9
	if l2 == v9 {
		v147 = l1
		v148 = l0
		v149 = int32(0)
		v150 = int32(0)
		v152 = F_wc_DerToPemEx(m, v148, v147, v150, v150, v149, l5)
		mBase = m.M
		if v152 <= v150 {
			v177 = v149
			v179 = v148
			v180 = int32(0)
			if v177 != 0 {
				F_wolfSSL_Free(m, v177)
				mBase = m.M
				v182 = m.ExcPending
				if v182 != 0 {
					return int32(0)
				} else {
					v183 = v179
					v184 = v180
					if v183 != 0 {
						F_wolfSSL_Free(m, v183)
						mBase = m.M
						v189 = m.ExcPending
						if v189 != 0 {
							return int32(0)
						} else {
							m.G0 = v13 + int32(16)
							return v184
						}
					} else {
						m.G0 = v13 + int32(16)
						return v184
					}
				}
			} else {
				v183 = v179
				v184 = v180
				if v183 != 0 {
					F_wolfSSL_Free(m, v183)
					mBase = m.M
					v189 = m.ExcPending
					if v189 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(16)
						return v184
					}
				} else {
					m.G0 = v13 + int32(16)
					return v184
				}
			}
		} else {
			v157 = F_wolfSSL_Malloc(m, v152+int32(1))
			mBase = m.M
			v158 = m.ExcPending
			if v158 != 0 {
				return int32(0)
			} else {
				if v157 == int32(0) {
					v177 = v149
					v179 = v148
					v180 = int32(0)
					if v177 != 0 {
						F_wolfSSL_Free(m, v177)
						mBase = m.M
						v182 = m.ExcPending
						if v182 != 0 {
							return int32(0)
						} else {
							v183 = v179
							v184 = v180
							if v183 != 0 {
								F_wolfSSL_Free(m, v183)
								mBase = m.M
								v189 = m.ExcPending
								if v189 != 0 {
									return int32(0)
								} else {
									m.G0 = v13 + int32(16)
									return v184
								}
							} else {
								m.G0 = v13 + int32(16)
								return v184
							}
						}
					} else {
						v183 = v179
						v184 = v180
						if v183 != 0 {
							F_wolfSSL_Free(m, v183)
							mBase = m.M
							v189 = m.ExcPending
							if v189 != 0 {
								return int32(0)
							} else {
								m.G0 = v13 + int32(16)
								return v184
							}
						} else {
							m.G0 = v13 + int32(16)
							return v184
						}
					}
				} else {
					v161 = F_wc_DerToPemEx(m, v148, v147, v157, v152, v149, l5)
					mBase = m.M
					if int32(0) < v161 {
						v165 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v157)), 0, 1))) = uint8(v165)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v157
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v161
						v177 = v149
						v179 = v148
						v180 = int32(1)
						if v177 != 0 {
							F_wolfSSL_Free(m, v177)
							mBase = m.M
							v182 = m.ExcPending
							if v182 != 0 {
								return int32(0)
							} else {
								v183 = v179
								v184 = v180
								if v183 != 0 {
									F_wolfSSL_Free(m, v183)
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return int32(0)
									} else {
										m.G0 = v13 + int32(16)
										return v184
									}
								} else {
									m.G0 = v13 + int32(16)
									return v184
								}
							}
						} else {
							v183 = v179
							v184 = v180
							if v183 != 0 {
								F_wolfSSL_Free(m, v183)
								mBase = m.M
								v189 = m.ExcPending
								if v189 != 0 {
									return int32(0)
								} else {
									m.G0 = v13 + int32(16)
									return v184
								}
							} else {
								m.G0 = v13 + int32(16)
								return v184
							}
						}
					} else {
						F_wolfSSL_Free(m, v157)
						mBase = m.M
						v171 = m.ExcPending
						if v171 != 0 {
							return int32(0)
						} else {
							v177 = v149
							v179 = v148
							v180 = int32(0)
							if v177 != 0 {
								F_wolfSSL_Free(m, v177)
								mBase = m.M
								v182 = m.ExcPending
								if v182 != 0 {
									return int32(0)
								} else {
									v183 = v179
									v184 = v180
									if v183 != 0 {
										F_wolfSSL_Free(m, v183)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return int32(0)
										} else {
											m.G0 = v13 + int32(16)
											return v184
										}
									} else {
										m.G0 = v13 + int32(16)
										return v184
									}
								}
							} else {
								v183 = v179
								v184 = v180
								if v183 != 0 {
									F_wolfSSL_Free(m, v183)
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return int32(0)
									} else {
										m.G0 = v13 + int32(16)
										return v184
									}
								} else {
									m.G0 = v13 + int32(16)
									return v184
								}
							}
						}
					}
				}
			}
		}
	} else {
		if l3 == int32(0) {
			v147 = l1
			v148 = l0
			v149 = int32(0)
			v150 = int32(0)
			v152 = F_wc_DerToPemEx(m, v148, v147, v150, v150, v149, l5)
			mBase = m.M
			if v152 <= v150 {
				v177 = v149
				v179 = v148
				v180 = int32(0)
				if v177 != 0 {
					F_wolfSSL_Free(m, v177)
					mBase = m.M
					v182 = m.ExcPending
					if v182 != 0 {
						return int32(0)
					} else {
						v183 = v179
						v184 = v180
						if v183 != 0 {
							F_wolfSSL_Free(m, v183)
							mBase = m.M
							v189 = m.ExcPending
							if v189 != 0 {
								return int32(0)
							} else {
								m.G0 = v13 + int32(16)
								return v184
							}
						} else {
							m.G0 = v13 + int32(16)
							return v184
						}
					}
				} else {
					v183 = v179
					v184 = v180
					if v183 != 0 {
						F_wolfSSL_Free(m, v183)
						mBase = m.M
						v189 = m.ExcPending
						if v189 != 0 {
							return int32(0)
						} else {
							m.G0 = v13 + int32(16)
							return v184
						}
					} else {
						m.G0 = v13 + int32(16)
						return v184
					}
				}
			} else {
				v157 = F_wolfSSL_Malloc(m, v152+int32(1))
				mBase = m.M
				v158 = m.ExcPending
				if v158 != 0 {
					return int32(0)
				} else {
					if v157 == int32(0) {
						v177 = v149
						v179 = v148
						v180 = int32(0)
						if v177 != 0 {
							F_wolfSSL_Free(m, v177)
							mBase = m.M
							v182 = m.ExcPending
							if v182 != 0 {
								return int32(0)
							} else {
								v183 = v179
								v184 = v180
								if v183 != 0 {
									F_wolfSSL_Free(m, v183)
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return int32(0)
									} else {
										m.G0 = v13 + int32(16)
										return v184
									}
								} else {
									m.G0 = v13 + int32(16)
									return v184
								}
							}
						} else {
							v183 = v179
							v184 = v180
							if v183 != 0 {
								F_wolfSSL_Free(m, v183)
								mBase = m.M
								v189 = m.ExcPending
								if v189 != 0 {
									return int32(0)
								} else {
									m.G0 = v13 + int32(16)
									return v184
								}
							} else {
								m.G0 = v13 + int32(16)
								return v184
							}
						}
					} else {
						v161 = F_wc_DerToPemEx(m, v148, v147, v157, v152, v149, l5)
						mBase = m.M
						if int32(0) < v161 {
							v165 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v157)), 0, 1))) = uint8(v165)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v157
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v161
							v177 = v149
							v179 = v148
							v180 = int32(1)
							if v177 != 0 {
								F_wolfSSL_Free(m, v177)
								mBase = m.M
								v182 = m.ExcPending
								if v182 != 0 {
									return int32(0)
								} else {
									v183 = v179
									v184 = v180
									if v183 != 0 {
										F_wolfSSL_Free(m, v183)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return int32(0)
										} else {
											m.G0 = v13 + int32(16)
											return v184
										}
									} else {
										m.G0 = v13 + int32(16)
										return v184
									}
								}
							} else {
								v183 = v179
								v184 = v180
								if v183 != 0 {
									F_wolfSSL_Free(m, v183)
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return int32(0)
									} else {
										m.G0 = v13 + int32(16)
										return v184
									}
								} else {
									m.G0 = v13 + int32(16)
									return v184
								}
							}
						} else {
							F_wolfSSL_Free(m, v157)
							mBase = m.M
							v171 = m.ExcPending
							if v171 != 0 {
								return int32(0)
							} else {
								v177 = v149
								v179 = v148
								v180 = int32(0)
								if v177 != 0 {
									F_wolfSSL_Free(m, v177)
									mBase = m.M
									v182 = m.ExcPending
									if v182 != 0 {
										return int32(0)
									} else {
										v183 = v179
										v184 = v180
										if v183 != 0 {
											F_wolfSSL_Free(m, v183)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return int32(0)
											} else {
												m.G0 = v13 + int32(16)
												return v184
											}
										} else {
											m.G0 = v13 + int32(16)
											return v184
										}
									}
								} else {
									v183 = v179
									v184 = v180
									if v183 != 0 {
										F_wolfSSL_Free(m, v183)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return int32(0)
										} else {
											m.G0 = v13 + int32(16)
											return v184
										}
									} else {
										m.G0 = v13 + int32(16)
										return v184
									}
								}
							}
						}
					}
				}
			}
		} else {
			if l4 <= int32(0) {
				v147 = l1
				v148 = l0
				v149 = int32(0)
				v150 = int32(0)
				v152 = F_wc_DerToPemEx(m, v148, v147, v150, v150, v149, l5)
				mBase = m.M
				if v152 <= v150 {
					v177 = v149
					v179 = v148
					v180 = int32(0)
					if v177 != 0 {
						F_wolfSSL_Free(m, v177)
						mBase = m.M
						v182 = m.ExcPending
						if v182 != 0 {
							return int32(0)
						} else {
							v183 = v179
							v184 = v180
							if v183 != 0 {
								F_wolfSSL_Free(m, v183)
								mBase = m.M
								v189 = m.ExcPending
								if v189 != 0 {
									return int32(0)
								} else {
									m.G0 = v13 + int32(16)
									return v184
								}
							} else {
								m.G0 = v13 + int32(16)
								return v184
							}
						}
					} else {
						v183 = v179
						v184 = v180
						if v183 != 0 {
							F_wolfSSL_Free(m, v183)
							mBase = m.M
							v189 = m.ExcPending
							if v189 != 0 {
								return int32(0)
							} else {
								m.G0 = v13 + int32(16)
								return v184
							}
						} else {
							m.G0 = v13 + int32(16)
							return v184
						}
					}
				} else {
					v157 = F_wolfSSL_Malloc(m, v152+int32(1))
					mBase = m.M
					v158 = m.ExcPending
					if v158 != 0 {
						return int32(0)
					} else {
						if v157 == int32(0) {
							v177 = v149
							v179 = v148
							v180 = int32(0)
							if v177 != 0 {
								F_wolfSSL_Free(m, v177)
								mBase = m.M
								v182 = m.ExcPending
								if v182 != 0 {
									return int32(0)
								} else {
									v183 = v179
									v184 = v180
									if v183 != 0 {
										F_wolfSSL_Free(m, v183)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return int32(0)
										} else {
											m.G0 = v13 + int32(16)
											return v184
										}
									} else {
										m.G0 = v13 + int32(16)
										return v184
									}
								}
							} else {
								v183 = v179
								v184 = v180
								if v183 != 0 {
									F_wolfSSL_Free(m, v183)
									mBase = m.M
									v189 = m.ExcPending
									if v189 != 0 {
										return int32(0)
									} else {
										m.G0 = v13 + int32(16)
										return v184
									}
								} else {
									m.G0 = v13 + int32(16)
									return v184
								}
							}
						} else {
							v161 = F_wc_DerToPemEx(m, v148, v147, v157, v152, v149, l5)
							mBase = m.M
							if int32(0) < v161 {
								v165 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v157)), 0, 1))) = uint8(v165)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v157
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v161
								v177 = v149
								v179 = v148
								v180 = int32(1)
								if v177 != 0 {
									F_wolfSSL_Free(m, v177)
									mBase = m.M
									v182 = m.ExcPending
									if v182 != 0 {
										return int32(0)
									} else {
										v183 = v179
										v184 = v180
										if v183 != 0 {
											F_wolfSSL_Free(m, v183)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return int32(0)
											} else {
												m.G0 = v13 + int32(16)
												return v184
											}
										} else {
											m.G0 = v13 + int32(16)
											return v184
										}
									}
								} else {
									v183 = v179
									v184 = v180
									if v183 != 0 {
										F_wolfSSL_Free(m, v183)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return int32(0)
										} else {
											m.G0 = v13 + int32(16)
											return v184
										}
									} else {
										m.G0 = v13 + int32(16)
										return v184
									}
								}
							} else {
								F_wolfSSL_Free(m, v157)
								mBase = m.M
								v171 = m.ExcPending
								if v171 != 0 {
									return int32(0)
								} else {
									v177 = v149
									v179 = v148
									v180 = int32(0)
									if v177 != 0 {
										F_wolfSSL_Free(m, v177)
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
											return int32(0)
										} else {
											v183 = v179
											v184 = v180
											if v183 != 0 {
												F_wolfSSL_Free(m, v183)
												mBase = m.M
												v189 = m.ExcPending
												if v189 != 0 {
													return int32(0)
												} else {
													m.G0 = v13 + int32(16)
													return v184
												}
											} else {
												m.G0 = v13 + int32(16)
												return v184
											}
										}
									} else {
										v183 = v179
										v184 = v180
										if v183 != 0 {
											F_wolfSSL_Free(m, v183)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return int32(0)
											} else {
												m.G0 = v13 + int32(16)
												return v184
											}
										} else {
											m.G0 = v13 + int32(16)
											return v184
										}
									}
								}
							}
						}
					}
				}
			} else {
				if l2 == int32(0) {
					v117 = int32(0)
				} else {
					v28 = F_strcmp(m, l2, int32(15929477))
					mBase = m.M
					if v28 == int32(0) {
						v117 = int32(10)
					} else {
						v33 = F_strcmp(m, l2, int32(15929485))
						mBase = m.M
						if v33 == int32(0) {
							v117 = int32(12)
						} else {
							v38 = F_strcmp(m, l2, int32(15921872))
							mBase = m.M
							if v38 == int32(0) {
								v117 = int32(11)
							} else {
								v43 = F_strcmp(m, l2, int32(15921880))
								mBase = m.M
								if v43 == int32(0) {
									v117 = int32(13)
								} else {
									v48 = F_strcmp(m, l2, int32(15929441))
									mBase = m.M
									if v48 == int32(0) {
										v117 = int32(1)
									} else {
										v53 = F_strcmp(m, l2, int32(15929453))
										mBase = m.M
										if v53 == int32(0) {
											v117 = int32(2)
										} else {
											v58 = F_strcmp(m, l2, int32(15929465))
											mBase = m.M
											if v58 == int32(0) {
												v117 = int32(3)
											} else {
												v63 = F_strcmp(m, l2, int32(15921893))
												mBase = m.M
												if v63 == int32(0) {
													v117 = int32(21)
												} else {
													v68 = F_strcmp(m, l2, int32(15921905))
													mBase = m.M
													if v68 == int32(0) {
														v117 = int32(22)
													} else {
														v73 = F_strcmp(m, l2, int32(15921917))
														mBase = m.M
														if v73 == int32(0) {
															v117 = int32(23)
														} else {
															v78 = F_strcmp(m, l2, int32(15921929))
															mBase = m.M
															if v78 == int32(0) {
																v117 = int32(4)
															} else {
																v83 = F_strcmp(m, l2, int32(15921941))
																mBase = m.M
																if v83 == int32(0) {
																	v117 = int32(5)
																} else {
																	v88 = F_strcmp(m, l2, int32(15921953))
																	mBase = m.M
																	if v88 == int32(0) {
																		v117 = int32(6)
																	} else {
																		v93 = F_strcmp(m, l2, int32(15921965))
																		mBase = m.M
																		if v93 == int32(0) {
																			v117 = int32(7)
																		} else {
																			v98 = F_strcmp(m, l2, int32(15921977))
																			mBase = m.M
																			if v98 == int32(0) {
																				v117 = int32(8)
																			} else {
																				v103 = F_strcmp(m, l2, int32(15921989))
																				mBase = m.M
																				if v103 == int32(0) {
																					v117 = int32(9)
																				} else {
																					v108 = F_strcmp(m, l2, int32(15922016))
																					mBase = m.M
																					if v108 == int32(0) {
																						v117 = int32(38)
																					} else {
																						v115 = F_strcmp(m, l2, int32(15922034))
																						mBase = m.M
																						if v115 != 0 {
																							v116 = int32(0)
																						} else {
																							v116 = int32(39)
																						}
																						v117 = v116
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
				v119 = v117 - int32(1)
				if base.Ui32(v119) <= base.Ui32(int32(38)) {
					v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(15930320))), 0, 1))))
					v126 = v124
				} else {
					v126 = int32(0)
				}
				v127 = l1 + v126
				v128 = F_wolfSSL_Realloc(m, l0, v127)
				mBase = m.M
				v131 = m.ExcPending
				if v131 != 0 {
					return int32(0)
				} else {
					if v128 == int32(0) {
						v183 = l0
						v184 = int32(0)
						if v183 != 0 {
							F_wolfSSL_Free(m, v183)
							mBase = m.M
							v189 = m.ExcPending
							if v189 != 0 {
								return int32(0)
							} else {
								m.G0 = v13 + int32(16)
								return v184
							}
						} else {
							m.G0 = v13 + int32(16)
							return v184
						}
					} else {
						v140 = F_EncryptDerKey(m, v128, v13+int32(12), l2, l3, l4, v13+int32(8), v127, int32(3))
						mBase = m.M
						v141 = m.ExcPending
						if v141 != 0 {
							return int32(0)
						} else {
							if v140 != 0 {
								v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v147 = v142
								v148 = v128
								v149 = v143
								v150 = int32(0)
								v152 = F_wc_DerToPemEx(m, v148, v147, v150, v150, v149, l5)
								mBase = m.M
								if v152 <= v150 {
									v177 = v149
									v179 = v148
									v180 = int32(0)
									if v177 != 0 {
										F_wolfSSL_Free(m, v177)
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
											return int32(0)
										} else {
											v183 = v179
											v184 = v180
											if v183 != 0 {
												F_wolfSSL_Free(m, v183)
												mBase = m.M
												v189 = m.ExcPending
												if v189 != 0 {
													return int32(0)
												} else {
													m.G0 = v13 + int32(16)
													return v184
												}
											} else {
												m.G0 = v13 + int32(16)
												return v184
											}
										}
									} else {
										v183 = v179
										v184 = v180
										if v183 != 0 {
											F_wolfSSL_Free(m, v183)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return int32(0)
											} else {
												m.G0 = v13 + int32(16)
												return v184
											}
										} else {
											m.G0 = v13 + int32(16)
											return v184
										}
									}
								} else {
									v157 = F_wolfSSL_Malloc(m, v152+int32(1))
									mBase = m.M
									v158 = m.ExcPending
									if v158 != 0 {
										return int32(0)
									} else {
										if v157 == int32(0) {
											v177 = v149
											v179 = v148
											v180 = int32(0)
											if v177 != 0 {
												F_wolfSSL_Free(m, v177)
												mBase = m.M
												v182 = m.ExcPending
												if v182 != 0 {
													return int32(0)
												} else {
													v183 = v179
													v184 = v180
													if v183 != 0 {
														F_wolfSSL_Free(m, v183)
														mBase = m.M
														v189 = m.ExcPending
														if v189 != 0 {
															return int32(0)
														} else {
															m.G0 = v13 + int32(16)
															return v184
														}
													} else {
														m.G0 = v13 + int32(16)
														return v184
													}
												}
											} else {
												v183 = v179
												v184 = v180
												if v183 != 0 {
													F_wolfSSL_Free(m, v183)
													mBase = m.M
													v189 = m.ExcPending
													if v189 != 0 {
														return int32(0)
													} else {
														m.G0 = v13 + int32(16)
														return v184
													}
												} else {
													m.G0 = v13 + int32(16)
													return v184
												}
											}
										} else {
											v161 = F_wc_DerToPemEx(m, v148, v147, v157, v152, v149, l5)
											mBase = m.M
											if int32(0) < v161 {
												v165 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v157)), 0, 1))) = uint8(v165)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v157
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v161
												v177 = v149
												v179 = v148
												v180 = int32(1)
												if v177 != 0 {
													F_wolfSSL_Free(m, v177)
													mBase = m.M
													v182 = m.ExcPending
													if v182 != 0 {
														return int32(0)
													} else {
														v183 = v179
														v184 = v180
														if v183 != 0 {
															F_wolfSSL_Free(m, v183)
															mBase = m.M
															v189 = m.ExcPending
															if v189 != 0 {
																return int32(0)
															} else {
																m.G0 = v13 + int32(16)
																return v184
															}
														} else {
															m.G0 = v13 + int32(16)
															return v184
														}
													}
												} else {
													v183 = v179
													v184 = v180
													if v183 != 0 {
														F_wolfSSL_Free(m, v183)
														mBase = m.M
														v189 = m.ExcPending
														if v189 != 0 {
															return int32(0)
														} else {
															m.G0 = v13 + int32(16)
															return v184
														}
													} else {
														m.G0 = v13 + int32(16)
														return v184
													}
												}
											} else {
												F_wolfSSL_Free(m, v157)
												mBase = m.M
												v171 = m.ExcPending
												if v171 != 0 {
													return int32(0)
												} else {
													v177 = v149
													v179 = v148
													v180 = int32(0)
													if v177 != 0 {
														F_wolfSSL_Free(m, v177)
														mBase = m.M
														v182 = m.ExcPending
														if v182 != 0 {
															return int32(0)
														} else {
															v183 = v179
															v184 = v180
															if v183 != 0 {
																F_wolfSSL_Free(m, v183)
																mBase = m.M
																v189 = m.ExcPending
																if v189 != 0 {
																	return int32(0)
																} else {
																	m.G0 = v13 + int32(16)
																	return v184
																}
															} else {
																m.G0 = v13 + int32(16)
																return v184
															}
														}
													} else {
														v183 = v179
														v184 = v180
														if v183 != 0 {
															F_wolfSSL_Free(m, v183)
															mBase = m.M
															v189 = m.ExcPending
															if v189 != 0 {
																return int32(0)
															} else {
																m.G0 = v13 + int32(16)
																return v184
															}
														} else {
															m.G0 = v13 + int32(16)
															return v184
														}
													}
												}
											}
										}
									}
								}
							} else {
								v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
								v177 = v144
								v179 = v128
								v180 = int32(0)
								if v177 != 0 {
									F_wolfSSL_Free(m, v177)
									mBase = m.M
									v182 = m.ExcPending
									if v182 != 0 {
										return int32(0)
									} else {
										v183 = v179
										v184 = v180
										if v183 != 0 {
											F_wolfSSL_Free(m, v183)
											mBase = m.M
											v189 = m.ExcPending
											if v189 != 0 {
												return int32(0)
											} else {
												m.G0 = v13 + int32(16)
												return v184
											}
										} else {
											m.G0 = v13 + int32(16)
											return v184
										}
									}
								} else {
									v183 = v179
									v184 = v180
									if v183 != 0 {
										F_wolfSSL_Free(m, v183)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return int32(0)
										} else {
											m.G0 = v13 + int32(16)
											return v184
										}
									} else {
										m.G0 = v13 + int32(16)
										return v184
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
func F_do_callout(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int64
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	if v9 == int32(119) {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 16075351, 0, 1))))
		v19 = v13
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 6, 1))))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 5, 1))))
		v19 = v14 | v15<<(uint(int32(8))%32)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v21 == int32(0) {
		return int32(0)
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = l0 + int32(68)
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v30
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = v32
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4))) = v34 - v35
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		v39 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = int32(base.Ui32(v38)>>(uint(v39)%32)) + v39
		v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 1))))
		v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1, 1))))
		v46 = int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4))) = v44 | v45<<(uint(v46)%32)
		v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 1))))
		v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 3, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 44, 4))) = v50 | v51<<(uint(v46)%32)
		v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
		if v56 == int32(119) {
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 5, 1))))
			v60 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = v60
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v59
			v79 = v60
			v80 = v60
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = int32(0)
			v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 1))))
			v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 7, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = v67 | v68<<(uint(int32(8))%32)
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v79 = v8 + int32(10)
			v80 = v75 - int32(11)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4))) = v80
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4))) = v79
		v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(-1)
		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4)))
		v87 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v26, v86)
		mBase = m.M
		v90 = m.ExcPending
		if v90 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = v83
			return v87
		}
	}
}
func F_do_read_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	v4 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = v9
	goto L3
L2:
	;
	v12 = int32(8962560)
	goto L3
L3:
	;
	v13 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v14 == v13 {
		v44 = v13
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v12 + v44<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v44 + v49
	if l2 == int32(0) {
		v67 = v4
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v20 = v13
	v21 = v12
	goto L6
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v25 == int32(0) {
		v44 = v20
		goto L4
	} else {
		goto L8
	}
L7:
	;
	v44 = v38
	goto L4
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if int32(128) <= v25 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v33 = int32(64)
	goto L11
L10:
	;
	v33 = v25
	goto L11
L11:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v20)), 0, 1))) = uint8(v33)
	v38 = v20 + int32(1)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if base.Ui32(v38) < base.Ui32(v39) {
		v20 = v38
		v21 = v21 + int32(4)
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L7
L13:
	;
	return v67
L14:
	;
	if v44 == int32(0) {
		v67 = v4
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v61 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v49 + v61
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v65)
	v67 = v61
	goto L13
}
func F_do_rotate(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var __phi51 int32
	_ = __phi51
	var v52 int32
	_ = v52
	var __phi52 int32
	_ = __phi52
	var v54 int32
	_ = v54
	var __phi54 int32
	_ = __phi54
	var v56 int32
	_ = v56
	var __phi56 int32
	_ = __phi56
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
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
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	v9 = m.G0
	v11 = v9 - int32(560)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = l0 + int32(168)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 692, 4)))
	if v16 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v185 = int32(0)
	goto L3
L3:
	;
	m.G0 = v11 + int32(560)
	return v185
L4:
	;
	base.MemoryCopy(m, v11+int32(48), v15, v16)
	goto L6
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = v13
	if base.Ui32(v13) < base.Ui32(int32(100)) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v26 = int32(2)
	goto L9
L8:
	;
	v26 = int32(3)
	goto L9
L9:
	;
	if base.Ui32(v13) < base.Ui32(int32(10)) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v29 = int32(1)
	goto L12
L11:
	;
	v29 = v26
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v29
	v39 = F_snprintf(m, v11+int32(48)+v16, int32(512)-v16, int32(8428837), v11+int32(32))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	v45 = v43 - int32(1)
	if v45 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v176 = m.G1
	v177 = m.G1
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(368))), 0, 4)))
	goto L55
L16:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
	if v103 != 0 {
		goto L34
	} else {
		goto L35
	}
L17:
	;
	__phi51 = v15
	__phi52 = v43
	__phi54 = v45
	__phi56 = v11 + int32(48)
	v51 = __phi51
	v52 = __phi52
	v54 = __phi54
	v56 = __phi56
	goto L18
L18:
	;
	v58 = int32(0)
	if v52 == v58 {
		v69 = v58
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 692, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v69
	v79 = F_snprintf(m, v51+v70, int32(512)-v70, int32(8428837), v11+int32(16))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L13
	} else {
		goto L26
	}
L21:
	;
	if base.Ui32(v52) < base.Ui32(int32(10)) {
		v69 = int32(1)
		goto L20
	} else {
		goto L22
	}
L22:
	;
	if base.Ui32(v52) < base.Ui32(int32(100)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v68 = int32(2)
	goto L25
L24:
	;
	v68 = int32(3)
	goto L25
L25:
	;
	v69 = v68
	goto L20
L26:
	;
	v82 = F_access(m, v51, int32(0))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L13
	} else {
		goto L27
	}
L27:
	;
	if v82 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v87 = F_my_rename(m, v51, v56, int32(0))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L13
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	if v54 == int32(1) {
		goto L16
	} else {
		goto L33
	}
L31:
	;
	if v87 != 0 {
		v170 = v87
		goto L15
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	__phi51 = v56
	__phi52 = v94
	__phi54 = v54 - int32(1)
	__phi56 = v51
	v51 = __phi51
	v52 = __phi52
	v54 = __phi54
	v56 = __phi56
	goto L18
L34:
	;
	v106 = F_end_io_cache(m, l0+int32(8))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L13
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v108 = int32(0)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v111 = F_my_close(m, v109, v108)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L13
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	if v111 != 0 {
		v170 = v111
		goto L15
	} else {
		goto L39
	}
L39:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 692, 4)))
	v117 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+(v11+int32(48)))), 0, 1))) = uint8(v117)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	if v119 == v117 {
		v130 = v108
		goto L40
	} else {
		goto L41
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v130
	v138 = F_snprintf(m, v113+v15, int32(512)-v113, int32(8428837), v11)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L13
	} else {
		goto L46
	}
L41:
	;
	if base.Ui32(v119) < base.Ui32(int32(10)) {
		v130 = int32(1)
		goto L40
	} else {
		goto L42
	}
L42:
	;
	if base.Ui32(v119) < base.Ui32(int32(100)) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v129 = int32(2)
	goto L45
L44:
	;
	v129 = int32(3)
	goto L45
L45:
	;
	v130 = v129
	goto L40
L46:
	;
	v143 = F_my_rename(m, v11+int32(48), v15, int32(0))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L13
	} else {
		goto L47
	}
L47:
	;
	if v143 != 0 {
		v170 = v143
		goto L15
	} else {
		goto L48
	}
L48:
	;
	v149 = F_my_open(m, v11+int32(48), int32(268439553), int32(0))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L13
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v149
	v153 = int32(base.Ui32(v149) >> (uint(int32(31)) % 32))
	if v149 < int32(0) {
		v170 = v153
		goto L15
	} else {
		goto L50
	}
L50:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
	if v156 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v163 = F_init_io_cache_ext(m, l0+int32(8), v149, v156, int32(2), int64(0), int32(0), int32(20))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L13
	} else {
		goto L54
	}
L52:
	;
	v165 = v153
	goto L53
L53:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8))) = int64(0)
	v170 = v165
	goto L15
L54:
	;
	v165 = v163
	goto L53
L55:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v181
	v185 = v170
	goto L3
}
func F_do_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v74 int32
	_ = v74
	var v90 int32
	_ = v90
	var v103 int32
	_ = v103
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v147 int32
	_ = v147
	var v161 int32
	_ = v161
	var v175 int32
	_ = v175
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v206 int32
	_ = v206
	var v218 int32
	_ = v218
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v247 int32
	_ = v247
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v369 int32
	_ = v369
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v475 int32
	_ = v475
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v664 int32
	_ = v664
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v674 int32
	_ = v674
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v729 int32
	_ = v729
	var v744 int32
	_ = v744
	var v749 int32
	_ = v749
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	v4 = int32(0)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v4 < v21 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = int32(8)
	goto L3
L2:
	;
	v24 = v4
	goto L3
L3:
	;
	v27 = base.I32_div_s(v24+v21, int32(9))
	v29 = int32(0)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v29 < v30 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v33 = int32(8)
	goto L6
L5:
	;
	v33 = v29
	goto L6
L6:
	;
	v36 = base.I32_div_s(v33+v30, int32(9))
	v38 = int32(0)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v38 < v39 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v42 = int32(8)
	goto L9
L8:
	;
	v42 = v38
	goto L9
L9:
	;
	v43 = v42 + v39
	v45 = base.I32_div_s(v43, int32(9))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v51 = int32(0)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v51 < v52 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v55 = int32(8)
	goto L12
L11:
	;
	v55 = v51
	goto L12
L12:
	;
	v56 = v55 + v52
	v58 = base.I32_div_s(v56, int32(9))
	v61 = v49 + v58<<(uint(int32(2))%32)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v62 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if v56 < int32(9) {
		v103 = v49
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v124 = v49
	v127 = v58
	goto L15
L15:
	;
	v132 = v45<<(uint(int32(2))%32) + v48
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v133 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v124 = v103
	v127 = (v61 - v103) >> (uint(int32(2)) % 32)
	goto L15
L17:
	;
	v74 = v49 + int32(4)
	goto L18
L18:
	;
	if base.Ui32(v61) <= base.Ui32(v74) {
		v103 = v74
		goto L16
	} else {
		goto L20
	}
L19:
	;
	v103 = v74
	goto L16
L20:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v90 == int32(0) {
		v74 = v74 + int32(4)
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	if v43 < int32(9) {
		v175 = v48
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v191 = v45
	v196 = v48
	goto L24
L24:
	;
	if v127 < v191 {
		goto L34
	} else {
		goto L35
	}
L25:
	;
	v191 = (v132 - v175) >> (uint(int32(2)) % 32)
	v196 = v175
	goto L24
L26:
	;
	v147 = v48 + int32(4)
	goto L27
L27:
	;
	if base.Ui32(v132) <= base.Ui32(v147) {
		v175 = v147
		goto L25
	} else {
		goto L29
	}
L28:
	;
	v175 = v147
	goto L25
L29:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	if v161 == int32(0) {
		v147 = v147 + int32(4)
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	if l2 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L32:
	;
	v218 = v36<<(uint(int32(2))%32) - int32(4)
	goto L38
L33:
	;
	v369 = v36
	v378 = v206
	v379 = v27
	goto L31
L34:
	;
	v206 = int32(1)
	goto L33
L35:
	;
	goto L36
L36:
	;
	if v191 == v127 {
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v206 = v4
	goto L33
L38:
	;
	v229 = v61 + v218
	v230 = base.B2i32(base.Ui32(v229) < base.Ui32(v124))
	if v230 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v247 = v27<<(uint(int32(2))%32) - int32(4)
	goto L44
L40:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	if v235 == int32(0) {
		v218 = v218 - int32(4)
		goto L38
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	goto L42
L44:
	;
	v261 = v132 + v247
	v262 = base.B2i32(base.Ui32(v261) < base.Ui32(v196))
	if v262 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v271 = int32(2)
	v273 = int32(1)
	v274 = v247>>(uint(v271)%32) + v273
	v278 = v218>>(uint(v271)%32) + v273
	if base.Ui32(v229) < base.Ui32(v124) {
		goto L53
	} else {
		goto L54
	}
L46:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	if v267 == int32(0) {
		v247 = v247 - int32(4)
		goto L44
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	goto L45
L49:
	;
	goto L48
L50:
	;
	if v326 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L51:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v369 = v278
	v378 = base.B2i32(v346 < v345)
	v379 = v274
	goto L31
L52:
	;
	if v325 != 0 {
		goto L50
	} else {
		goto L62
	}
L53:
	;
	v312 = v196
	v313 = v124
	v325 = v230
	v326 = v262
	goto L52
L54:
	;
	goto L55
L55:
	;
	if base.Ui32(v261) < base.Ui32(v196) {
		v312 = v196
		v313 = v124
		v325 = v230
		v326 = v262
		goto L52
	} else {
		goto L56
	}
L56:
	;
	v284 = v196
	v285 = v124
	goto L57
L57:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	if v299 != v300 {
		v330 = v284
		v331 = v285
		goto L51
	} else {
		goto L59
	}
L58:
	;
	v312 = v303
	v313 = v306
	v325 = v307
	v326 = v304
	goto L52
L59:
	;
	v302 = int32(4)
	v303 = v284 + v302
	v304 = base.B2i32(base.Ui32(v261) < base.Ui32(v303))
	v306 = v285 + v302
	v307 = base.B2i32(base.Ui32(v229) < base.Ui32(v306))
	if base.Ui32(v229) < base.Ui32(v306) {
		v312 = v303
		v313 = v306
		v325 = v307
		v326 = v304
		goto L52
	} else {
		goto L60
	}
L60:
	;
	if base.Ui32(v303) <= base.Ui32(v261) {
		v284 = v303
		v285 = v306
		goto L57
	} else {
		goto L61
	}
L61:
	;
	goto L58
L62:
	;
	if v326 != 0 {
		v369 = v278
		v378 = v4
		v379 = v274
		goto L31
	} else {
		goto L63
	}
L63:
	;
	v330 = v312
	v331 = v313
	goto L51
L64:
	;
	v369 = v278
	v378 = int32(1)
	v379 = v274
	goto L31
L65:
	;
	goto L66
L66:
	;
	if l2 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	return int32(0)
L68:
	;
	goto L69
L69:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v356 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 4))) = v356
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v356)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
	return v356
L70:
	;
	if v378 == v382&int32(255) {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L72
L72:
	;
	if v27 < v36 {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	v390 = int32(1)
	goto L75
L74:
	;
	v390 = int32(-1)
	goto L75
L75:
	;
	return v390
L76:
	;
	v393 = v36
	goto L78
L77:
	;
	v393 = v27
	goto L78
L78:
	;
	if v378 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v401)
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v413 = base.B2i32(v404+v393 <= v411)
	if v404+v393 <= v411 {
		v419 = v404
		v420 = v393
		v421 = int32(0)
		goto L83
	} else {
		goto L84
	}
L80:
	;
	v400 = l0
	v401 = v382
	v402 = l1
	v403 = v379
	v404 = v127
	v405 = v124
	v406 = v369
	v407 = v196
	v408 = v191
	goto L79
L81:
	;
	goto L82
L82:
	;
	v400 = l1
	v401 = base.B2i32(v382&int32(255) == int32(0))
	v402 = l0
	v403 = v369
	v404 = v191
	v405 = v196
	v406 = v379
	v407 = v124
	v408 = v127
	goto L79
L83:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 4, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v419 * int32(9)
	if v422 < v423 {
		goto L88
	} else {
		goto L89
	}
L84:
	;
	if v411 < v404 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v419 = v411
	v420 = int32(0)
	v421 = int32(2)
	goto L83
L86:
	;
	goto L87
L87:
	;
	v419 = v404
	v420 = v411 - v404
	v421 = int32(1)
	goto L83
L88:
	;
	v428 = v423
	goto L90
L89:
	;
	v428 = v422
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v428
	v430 = int32(2)
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v434 = v419 << (uint(v430) % 32)
	if v413 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v439 = v420 * int32(9)
	if v439 < v428 {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	v449 = v403
	v450 = v406
	v451 = v408
	goto L93
L93:
	;
	v452 = v432 + v434 + v420<<(uint(v430)%32)
	v453 = v434 + v405
	v456 = v453 + v450<<(uint(int32(2))%32)
	if v449 < v450 {
		goto L107
	} else {
		goto L108
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v439
	goto L96
L95:
	;
	goto L96
L96:
	;
	if v408 < v419 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v443 = v408
	goto L99
L98:
	;
	v443 = v419
	goto L99
L99:
	;
	if v406 < v420 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v445 = v406
	goto L102
L101:
	;
	v445 = v420
	goto L102
L102:
	;
	if v403 < v420 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v447 = v403
	goto L105
L104:
	;
	v447 = v420
	goto L105
L105:
	;
	v449 = v447
	v450 = v445
	v451 = v443
	goto L93
L106:
	;
	if base.Ui32(v407) < base.Ui32(v566) {
		goto L128
	} else {
		goto L129
	}
L107:
	;
	v458 = int32(2)
	v459 = v449 << (uint(v458) % 32)
	if v420 <= v450 {
		v475 = v452
		goto L110
	} else {
		goto L111
	}
L108:
	;
	goto L109
L109:
	;
	v505 = int32(2)
	v507 = v407 + v451<<(uint(v505)%32)
	if v420 <= v449 {
		v522 = v452
		goto L116
	} else {
		goto L117
	}
L110:
	;
	v482 = v475
	v483 = v456
	goto L113
L111:
	;
	v465 = int32(2)
	v467 = v432 + (v419+v450)<<(uint(v465)%32)
	v470 = (v420 - v450) << (uint(v465) % 32)
	if v470 == int32(0) {
		v475 = v467
		goto L110
	} else {
		goto L112
	}
L112:
	;
	base.MemoryFill(m, v467, int32(0), v470)
	v475 = v467
	goto L110
L113:
	;
	v497 = int32(4)
	v498 = v482 - v497
	v500 = v483 - v497
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4))) = v501
	if base.Ui32(v453+v459) < base.Ui32(v500) {
		v482 = v498
		v483 = v500
		goto L113
	} else {
		goto L115
	}
L114:
	;
	v566 = v407 + v451<<(uint(v458)%32) + v459
	v567 = int32(0)
	v569 = v498
	v570 = v500
	goto L106
L115:
	;
	goto L114
L116:
	;
	v524 = v449<<(uint(v505)%32) + v507
	if v449 <= v450 {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	v512 = int32(2)
	v514 = v432 + (v449+v419)<<(uint(v512)%32)
	v517 = (v420 - v449) << (uint(v512) % 32)
	if v517 == int32(0) {
		v522 = v514
		goto L116
	} else {
		goto L118
	}
L118:
	;
	base.MemoryFill(m, v514, int32(0), v517)
	v522 = v514
	goto L116
L119:
	;
	v566 = v524
	v567 = int32(0)
	v569 = v522
	v570 = v456
	goto L106
L120:
	;
	goto L121
L121:
	;
	v531 = v524
	v532 = int32(0)
	v534 = v522
	goto L122
L122:
	;
	v549 = int32(4)
	v550 = v534 - v549
	v553 = v531 - v549
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 4)))
	v555 = v554 + v532
	v557 = int32(0)
	v558 = v557 - v555
	if v558 < v557 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v566 = v553
	v567 = v564
	v569 = v550
	v570 = v456
	goto L106
L124:
	;
	v561 = int32(1000000000) - v555
	goto L126
L125:
	;
	v561 = v558
	goto L126
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4))) = v561
	v564 = int32(base.Ui32(v558) >> (uint(int32(31)) % 32))
	if base.Ui32(v507+v450<<(uint(int32(2))%32)) < base.Ui32(v553) {
		v531 = v553
		v532 = v564
		v534 = v550
		goto L122
	} else {
		goto L127
	}
L127:
	;
	goto L123
L128:
	;
	v585 = v566
	v586 = v567
	v588 = v569
	v589 = v570
	goto L131
L129:
	;
	v623 = v567
	v625 = v569
	v626 = v570
	goto L130
L130:
	;
	if v623 == int32(0) {
		v685 = v625
		v686 = v626
		goto L137
	} else {
		goto L138
	}
L131:
	;
	v603 = int32(4)
	v604 = v588 - v603
	v606 = v589 - v603
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4)))
	v609 = v585 - v603
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 4)))
	v612 = v607 - (v610 + v586)
	if v612 < int32(0) {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	v623 = v620
	v625 = v604
	v626 = v606
	goto L130
L133:
	;
	v617 = v612 + int32(1000000000)
	goto L135
L134:
	;
	v617 = v612
	goto L135
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4))) = v617
	v620 = int32(base.Ui32(v612) >> (uint(int32(31)) % 32))
	if base.Ui32(v407) < base.Ui32(v609) {
		v585 = v609
		v586 = v620
		v588 = v604
		v589 = v606
		goto L131
	} else {
		goto L136
	}
L136:
	;
	goto L132
L137:
	;
	if base.Ui32(v405) < base.Ui32(v686) {
		goto L148
	} else {
		goto L149
	}
L138:
	;
	if base.Ui32(v626) <= base.Ui32(v405) {
		v685 = v625
		v686 = v626
		goto L137
	} else {
		goto L139
	}
L139:
	;
	v648 = v625
	v649 = v626 - int32(4)
	goto L140
L140:
	;
	v664 = v648 - int32(4)
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 0, 4)))
	if v667 <= int32(0) {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	v685 = v664
	v686 = v674 + int32(4)
	goto L137
L142:
	;
	goto L141
L143:
	;
	v670 = int32(999999999)
	goto L145
L144:
	;
	v670 = int32(-1)
	goto L145
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 4))) = v670 + v667
	v674 = v649 - int32(4)
	if int32(0) < v667 {
		goto L142
	} else {
		goto L146
	}
L146:
	;
	if base.Ui32(v405) < base.Ui32(v649) {
		v648 = v664
		v649 = v674
		goto L140
	} else {
		goto L147
	}
L147:
	;
	goto L142
L148:
	;
	v704 = v685
	v705 = v686
	goto L151
L149:
	;
	v729 = v685
	goto L150
L150:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v744) < base.Ui32(v729) {
		goto L154
	} else {
		goto L155
	}
L151:
	;
	v719 = int32(4)
	v720 = v704 - v719
	v722 = v705 - v719
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 0, 4))) = v723
	if base.Ui32(v405) < base.Ui32(v722) {
		v704 = v720
		v705 = v722
		goto L151
	} else {
		goto L153
	}
L152:
	;
	v729 = v720
	goto L150
L153:
	;
	goto L152
L154:
	;
	v749 = v729
	goto L157
L155:
	;
	goto L156
L156:
	;
	return v421
L157:
	;
	v765 = v749 - int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765)), 0, 4))) = int32(0)
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if base.Ui32(v768) < base.Ui32(v765) {
		v749 = v765
		goto L157
	} else {
		goto L159
	}
L158:
	;
	goto L156
L159:
	;
	goto L158
}
func F_dynstr_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 != 0 {
		F_my_free(m, v3)
		mBase = m.M
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
			return
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
		return
	}
}
