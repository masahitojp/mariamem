package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509_ATTRIBUTE_get0_type(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v3 = int32(0)
	if l0 == v3 {
		v7 = v3
	} else {
		if l1 != 0 {
			v7 = v3
		} else {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v7 = v6
		}
	}
	return v7
}
func F_wolfSSL_X509_CRL_get_signature_nid(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	v2 = int32(0)
	if l0 == v2 {
		v85 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v85
L2:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v5 == int32(0) {
		v85 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 272, 4)))
	if v8 <= int32(1296794134) {
		goto L17
	} else {
		goto L18
	}
L4:
	;
	v51 = int32(0)
	goto L30
L5:
	;
	return int32(912)
L6:
	;
	return int32(796)
L7:
	;
	return int32(795)
L8:
	;
	return int32(793)
L9:
	;
	return int32(416)
L10:
	;
	return int32(670)
L11:
	;
	return int32(669)
L12:
	;
	return int32(668)
L13:
	;
	return int32(671)
L14:
	;
	return int32(65)
L15:
	;
	return int32(99)
L16:
	;
	goto L4
L17:
	;
	if v8 == int32(826901015) {
		goto L9
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	switch v8 - int32(2025223200) {
	case 0:
		v85 = int32(9)
		goto L1
	case 1, 2, 3, 4, 5, 10, 11, 13:
		goto L16
	case 6:
		goto L15
	case 7:
		goto L14
	case 8:
		goto L5
	case 9:
		goto L12
	case 12:
		goto L13
	case 14:
		goto L11
	case 15:
		goto L10
	default:
		goto L23
	}
L20:
	;
	if v8 == int32(1246462487) {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	if v8 != int32(1280016919) {
		goto L16
	} else {
		goto L22
	}
L22:
	;
	return int32(794)
L23:
	;
	if v8 == int32(1296794135) {
		goto L7
	} else {
		goto L24
	}
L24:
	;
	if v8 == int32(1330348567) {
		goto L8
	} else {
		goto L25
	}
L25:
	;
	goto L16
L26:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v85 = v83
	goto L1
L27:
	;
	v82 = v51 + int32(18529412)
	goto L26
L28:
	;
	v82 = v51 + int32(18529432)
	goto L26
L29:
	;
	v82 = v51 + int32(18529452)
	goto L26
L30:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(18529396))), 0, 4)))
	if v8 != v54 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v82 = v51 + int32(18529392)
	goto L26
L32:
	;
	if v51 == int32(2160) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	goto L31
L35:
	;
	return int32(-1)
L36:
	;
	goto L37
L37:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(18529416))), 0, 4)))
	if v62 == v8 {
		goto L27
	} else {
		goto L38
	}
L38:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(18529436))), 0, 4)))
	if v66 == v8 {
		goto L28
	} else {
		goto L39
	}
L39:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(18529456))), 0, 4)))
	if v70 == v8 {
		goto L29
	} else {
		goto L40
	}
L40:
	;
	v51 = v51 + int32(80)
	goto L30
}
func F_wolfSSL_X509_CRL_set_signature_nid(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	v4 = int32(-173)
	if l0 == int32(0) {
		v43 = v4
	} else {
		if l1 <= int32(0) {
			v43 = v4
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v9 == int32(0) {
				v43 = v4
			} else {
				v12 = int32(-1)
				if l1 <= int32(415) {
					if l1 == int32(9) {
						v39 = int32(2025223200)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v39
						v43 = int32(1)
					} else {
						if l1 == int32(65) {
							v39 = int32(2025223207)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v39
							v43 = int32(1)
						} else {
							if l1 != int32(99) {
								v43 = v12
							} else {
								v39 = int32(2025223206)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v39
								v43 = int32(1)
							}
						}
					}
				} else {
					switch l1 - int32(668) {
					case 0:
						v39 = int32(2025223209)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v39
						v43 = int32(1)
					case 1:
						v39 = int32(2025223214)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v39
						v43 = int32(1)
					case 2:
						v39 = int32(2025223215)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v39
						v43 = int32(1)
					case 3:
						v39 = int32(2025223212)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v39
						v43 = int32(1)
					default:
						switch l1 - int32(793) {
						case 0:
							v39 = int32(1330348567)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v39
							v43 = int32(1)
						case 1:
							v39 = int32(1280016919)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v39
							v43 = int32(1)
						case 2:
							v39 = int32(1296794135)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v39
							v43 = int32(1)
						case 3:
							v39 = int32(1246462487)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v39
							v43 = int32(1)
						default:
							if l1 != int32(416) {
								v43 = v12
							} else {
								v39 = int32(826901015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v39
								v43 = int32(1)
							}
						}
					}
				}
			}
		}
	}
	return v43
}
func F_wolfSSL_X509_LOOKUP_file(m *base.Module) int32 {
	return int32(18998016)
}
func F_wolfSSL_X509_NAME_ENTRY_create_by_txt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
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
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	if l1 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	if l0 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = v13
	goto L6
L5:
	;
	v15 = int32(0)
	goto L6
L6:
	;
	v17 = F_strlen(m, l1)
	mBase = m.M
	v18 = int32(-2180)
	goto L8
L7:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(18531572))), 0, 4)))
	if v15 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(18531584))), 0, 4)))
	v29 = F_strlen(m, v28)
	mBase = m.M
	if v29 == v17 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	if v17 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	goto L12
L12:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(18531588))), 0, 4)))
	v85 = F_strlen(m, v84)
	mBase = m.M
	if v85 == v17 {
		goto L29
	} else {
		goto L30
	}
L13:
	;
	if v79 == int32(0) {
		goto L7
	} else {
		goto L28
	}
L14:
	;
	v79 = int32(0)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if v36 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	v79 = v70 - v72
	goto L13
L18:
	;
	v68 = l1
	v70 = int32(0)
	goto L17
L19:
	;
	goto L20
L20:
	;
	v40 = int32(1)
	v44 = v28 + v40
	v45 = l1
	v46 = v17 - v40
	v47 = v36
	goto L22
L21:
	;
	v68 = v64
	v70 = v66
	goto L17
L22:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	if v47 != v49 {
		v64 = v45
		v66 = v47
		goto L21
	} else {
		goto L24
	}
L23:
	;
	v64 = v58
	v66 = int32(0)
	goto L21
L24:
	;
	if v49 == int32(0) {
		v64 = v45
		v66 = v47
		goto L21
	} else {
		goto L25
	}
L25:
	;
	if v46 == int32(0) {
		v64 = v45
		v66 = v47
		goto L21
	} else {
		goto L26
	}
L26:
	;
	v55 = int32(1)
	v58 = v45 + v55
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	if v59 != 0 {
		v44 = v44 + v55
		v45 = v58
		v46 = v46 - v55
		v47 = v59
		goto L22
	} else {
		goto L27
	}
L27:
	;
	goto L23
L28:
	;
	goto L12
L29:
	;
	if v17 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L31
L31:
	;
	v139 = v18 + int32(20)
	if v139 != 0 {
		v18 = v139
		goto L8
	} else {
		goto L48
	}
L32:
	;
	if v135 == int32(0) {
		goto L7
	} else {
		goto L47
	}
L33:
	;
	v135 = int32(0)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	if v92 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	v135 = v126 - v128
	goto L32
L37:
	;
	v124 = l1
	v126 = int32(0)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v96 = int32(1)
	v100 = v84 + v96
	v101 = l1
	v102 = v17 - v96
	v103 = v92
	goto L41
L40:
	;
	v124 = v120
	v126 = v122
	goto L36
L41:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	if v103 != v105 {
		v120 = v101
		v122 = v103
		goto L40
	} else {
		goto L43
	}
L42:
	;
	v120 = v114
	v122 = int32(0)
	goto L40
L43:
	;
	if v105 == int32(0) {
		v120 = v101
		v122 = v103
		goto L40
	} else {
		goto L44
	}
L44:
	;
	if v102 == int32(0) {
		v120 = v101
		v122 = v103
		goto L40
	} else {
		goto L45
	}
L45:
	;
	v111 = int32(1)
	v114 = v101 + v111
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v115 != 0 {
		v100 = v100 + v111
		v101 = v114
		v102 = v102 - v111
		v103 = v115
		goto L41
	} else {
		goto L46
	}
L46:
	;
	goto L42
L47:
	;
	goto L31
L48:
	;
	goto L9
L49:
	;
	v149 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	v162 = v15
	goto L51
L51:
	;
	F_wolfssl_x509_name_entry_set(m, v162, v145, l2, l3, l4)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L52
	} else {
		goto L57
	}
L52:
	;
	return int32(0)
L53:
	;
	if v149 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	return int32(0)
L55:
	;
	goto L56
L56:
	;
	v157 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 16, 4))) = v157
	v159, v159__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v149, v157, v159, v159__h)
	v162 = v149
	goto L51
L57:
	;
	return v162
}
func F_wolfSSL_X509_NAME_get_index_by_NID(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-173)
L2:
	;
	goto L3
L3:
	;
	v11 = int32(-1)
	if int32(14) < l2 {
		v44 = v11
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return v44
L5:
	;
	v16 = l2 | l2>>(uint(int32(31))%32)
	v18 = v16 + int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	if v19 <= v18 {
		v44 = v11
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v26 = v16*int32(20) + l0 + int32(624)
	v28 = v18
	goto L7
L7:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if l1 != v32 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v44 = v28
	goto L4
L9:
	;
	if int32(14) < v28 {
		v44 = v11
		goto L4
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L8
L12:
	;
	v39 = v28 + int32(1)
	if v39 < v19 {
		v26 = v26 + int32(20)
		v28 = v39
		goto L7
	} else {
		goto L13
	}
L13:
	;
	v44 = v11
	goto L4
}
func F_wolfSSL_X509_NAME_hash(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = F_X509NameHash(m, l0)
	v5 = m.ExcPending
	if v5 != 0 {
		return int32(0)
	} else {
		return v2
	}
}
func F_wolfSSL_X509_STORE_CTX_new_ex(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	v3, v3__h = 0x0, 0x0
	v6 = F_wolfSSL_Malloc(m, int32(80))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v6 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	base.MemoryFill(m, v6, int32(0), int32(80))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 60, 4))) = l0
	v15 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	return int32(0)
L6:
	;
	if v15 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 4))) = int32(0)
	F_wolfSSL_Free(m, v6)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v25 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 8))) = v25
	v27, v27__h = 0x0, 0x0
	v28 = int32(0)
	base.Simd_p_v128_store(m, v15, v28, v27, v27__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 72, 4))) = v28
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 4))) = v15
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	if v35 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	return int32(0)
L11:
	;
	v36 = v35
	goto L14
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = int32(0)
	base.Simd_p_v128_store(m, v6, int32(32), v3, v3__h)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	if v53 != 0 {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
	F_wolfSSL_Free(m, v36)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L1
	} else {
		goto L16
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(0)
	goto L13
L16:
	;
	if v40 != 0 {
		v36 = v40
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	return v6
L19:
	;
	goto L20
L20:
	;
	v56 = F_wolfSSL_Malloc(m, int32(336))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4))) = v56
	if v56 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	base.MemoryFill(m, v56, int32(0), int32(336))
	return v6
L23:
	;
	goto L24
L24:
	;
	F_wolfSSL_X509_STORE_CTX_free(m, v6)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L1
	} else {
		goto L25
	}
L25:
	;
	goto L5
}
func F_wolfSSL_X509_VERIFY_PARAM_clear_flags(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v7 & (l1 ^ int32(-1))
		return int32(1)
	}
}
func F_wolfSSL_X509_VERIFY_PARAM_set1(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	if l0 == int32(0) {
		return int32(0)
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v8 | int32(1)
		if l0 == int32(0) {
		} else {
			if l1 == int32(0) {
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v24 = v22 | v23
				if v24&int32(8) != 0 {
				} else {
					if v24&int32(16) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
					} else {
					}
					v31 = int32(2)
					v32 = v24 & v31
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if v34&v31 != 0 {
						v37 = v32
					} else {
						v37 = int32(1)
					}
					if v37 != 0 {
						v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v34 & int32(-3)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v38
						if v32 != 0 {
							v55 = int32(0)
							v57 = l1 + int32(24)
							v58 = F_strlen(m, v57)
							mBase = m.M
							if v58 == v55 {
								v90 = v55
							} else {
								v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v57-int32(1))), 0, 1))))
								if v64 != 0 {
									v65 = int32(255)
									if base.Ui32(v65) <= base.Ui32(v58) {
										v68 = v65
									} else {
										v68 = v58
									}
									v78 = v68
									v80 = l0 + int32(24)
									if v78 != 0 {
										base.MemoryCopy(m, v80, v57, v78)
									} else {
									}
									v83 = int32(256) - v78
									if v83 == int32(0) {
										v90 = v78
									} else {
										base.MemoryFill(m, v80+v78, int32(0), v83)
										v90 = v78
									}
								} else {
									v69 = int32(255)
									v71 = v58 - int32(1)
									if base.Ui32(v69) <= base.Ui32(v71) {
										v74 = v69
									} else {
										v74 = v71
									}
									if v71 == int32(0) {
										v90 = v74
									} else {
										v78 = v74
										v80 = l0 + int32(24)
										if v78 != 0 {
											base.MemoryCopy(m, v80, v57, v78)
										} else {
										}
										v83 = int32(256) - v78
										if v83 == int32(0) {
											v90 = v78
										} else {
											base.MemoryFill(m, v80+v78, int32(0), v83)
											v90 = v78
										}
									}
								}
							}
							v93 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v90)), 24, 1))) = uint8(v93)
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v95
							if v32 != 0 {
								v115 = int32(284)
								v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
								mBase = m.M
								v121 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
							} else {
								v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
								if v101 == int32(0) {
								} else {
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))))
									if v104 == int32(0) {
										v115 = int32(284)
										v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
										mBase = m.M
										v121 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
									} else {
										if v24&int32(1) == int32(0) {
										} else {
											v115 = int32(284)
											v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
											mBase = m.M
											v121 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
										}
									}
								}
							}
						} else {
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
							if v44 == int32(0) {
								v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
								if v101 == int32(0) {
								} else {
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))))
									if v104 == int32(0) {
										v115 = int32(284)
										v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
										mBase = m.M
										v121 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
									} else {
										if v24&int32(1) == int32(0) {
										} else {
											v115 = int32(284)
											v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
											mBase = m.M
											v121 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
										}
									}
								}
							} else {
								v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
								if v47 == int32(0) {
									v55 = int32(0)
									v57 = l1 + int32(24)
									v58 = F_strlen(m, v57)
									mBase = m.M
									if v58 == v55 {
										v90 = v55
									} else {
										v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v57-int32(1))), 0, 1))))
										if v64 != 0 {
											v65 = int32(255)
											if base.Ui32(v65) <= base.Ui32(v58) {
												v68 = v65
											} else {
												v68 = v58
											}
											v78 = v68
											v80 = l0 + int32(24)
											if v78 != 0 {
												base.MemoryCopy(m, v80, v57, v78)
											} else {
											}
											v83 = int32(256) - v78
											if v83 == int32(0) {
												v90 = v78
											} else {
												base.MemoryFill(m, v80+v78, int32(0), v83)
												v90 = v78
											}
										} else {
											v69 = int32(255)
											v71 = v58 - int32(1)
											if base.Ui32(v69) <= base.Ui32(v71) {
												v74 = v69
											} else {
												v74 = v71
											}
											if v71 == int32(0) {
												v90 = v74
											} else {
												v78 = v74
												v80 = l0 + int32(24)
												if v78 != 0 {
													base.MemoryCopy(m, v80, v57, v78)
												} else {
												}
												v83 = int32(256) - v78
												if v83 == int32(0) {
													v90 = v78
												} else {
													base.MemoryFill(m, v80+v78, int32(0), v83)
													v90 = v78
												}
											}
										}
									}
									v93 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v90)), 24, 1))) = uint8(v93)
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v95
									if v32 != 0 {
										v115 = int32(284)
										v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
										mBase = m.M
										v121 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
									} else {
										v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
										if v101 == int32(0) {
										} else {
											v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))))
											if v104 == int32(0) {
												v115 = int32(284)
												v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
												mBase = m.M
												v121 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
											} else {
												if v24&int32(1) == int32(0) {
												} else {
													v115 = int32(284)
													v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
													mBase = m.M
													v121 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
												}
											}
										}
									}
								} else {
									if v24&int32(1) == int32(0) {
										v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
										if v101 == int32(0) {
										} else {
											v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))))
											if v104 == int32(0) {
												v115 = int32(284)
												v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
												mBase = m.M
												v121 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
											} else {
												if v24&int32(1) == int32(0) {
												} else {
													v115 = int32(284)
													v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
													mBase = m.M
													v121 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
												}
											}
										}
									} else {
										v55 = int32(0)
										v57 = l1 + int32(24)
										v58 = F_strlen(m, v57)
										mBase = m.M
										if v58 == v55 {
											v90 = v55
										} else {
											v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v57-int32(1))), 0, 1))))
											if v64 != 0 {
												v65 = int32(255)
												if base.Ui32(v65) <= base.Ui32(v58) {
													v68 = v65
												} else {
													v68 = v58
												}
												v78 = v68
												v80 = l0 + int32(24)
												if v78 != 0 {
													base.MemoryCopy(m, v80, v57, v78)
												} else {
												}
												v83 = int32(256) - v78
												if v83 == int32(0) {
													v90 = v78
												} else {
													base.MemoryFill(m, v80+v78, int32(0), v83)
													v90 = v78
												}
											} else {
												v69 = int32(255)
												v71 = v58 - int32(1)
												if base.Ui32(v69) <= base.Ui32(v71) {
													v74 = v69
												} else {
													v74 = v71
												}
												if v71 == int32(0) {
													v90 = v74
												} else {
													v78 = v74
													v80 = l0 + int32(24)
													if v78 != 0 {
														base.MemoryCopy(m, v80, v57, v78)
													} else {
													}
													v83 = int32(256) - v78
													if v83 == int32(0) {
														v90 = v78
													} else {
														base.MemoryFill(m, v80+v78, int32(0), v83)
														v90 = v78
													}
												}
											}
										}
										v93 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v90)), 24, 1))) = uint8(v93)
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v95
										if v32 != 0 {
											v115 = int32(284)
											v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
											mBase = m.M
											v121 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
										} else {
											v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
											if v101 == int32(0) {
											} else {
												v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))))
												if v104 == int32(0) {
													v115 = int32(284)
													v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
													mBase = m.M
													v121 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
												} else {
													if v24&int32(1) == int32(0) {
													} else {
														v115 = int32(284)
														v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
														mBase = m.M
														v121 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
													}
												}
											}
										}
									}
								}
							}
						}
					} else {
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
						if v44 == int32(0) {
							v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
							if v101 == int32(0) {
							} else {
								v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))))
								if v104 == int32(0) {
									v115 = int32(284)
									v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
									mBase = m.M
									v121 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
								} else {
									if v24&int32(1) == int32(0) {
									} else {
										v115 = int32(284)
										v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
										mBase = m.M
										v121 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
									}
								}
							}
						} else {
							v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
							if v47 == int32(0) {
								v55 = int32(0)
								v57 = l1 + int32(24)
								v58 = F_strlen(m, v57)
								mBase = m.M
								if v58 == v55 {
									v90 = v55
								} else {
									v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v57-int32(1))), 0, 1))))
									if v64 != 0 {
										v65 = int32(255)
										if base.Ui32(v65) <= base.Ui32(v58) {
											v68 = v65
										} else {
											v68 = v58
										}
										v78 = v68
										v80 = l0 + int32(24)
										if v78 != 0 {
											base.MemoryCopy(m, v80, v57, v78)
										} else {
										}
										v83 = int32(256) - v78
										if v83 == int32(0) {
											v90 = v78
										} else {
											base.MemoryFill(m, v80+v78, int32(0), v83)
											v90 = v78
										}
									} else {
										v69 = int32(255)
										v71 = v58 - int32(1)
										if base.Ui32(v69) <= base.Ui32(v71) {
											v74 = v69
										} else {
											v74 = v71
										}
										if v71 == int32(0) {
											v90 = v74
										} else {
											v78 = v74
											v80 = l0 + int32(24)
											if v78 != 0 {
												base.MemoryCopy(m, v80, v57, v78)
											} else {
											}
											v83 = int32(256) - v78
											if v83 == int32(0) {
												v90 = v78
											} else {
												base.MemoryFill(m, v80+v78, int32(0), v83)
												v90 = v78
											}
										}
									}
								}
								v93 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v90)), 24, 1))) = uint8(v93)
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v95
								if v32 != 0 {
									v115 = int32(284)
									v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
									mBase = m.M
									v121 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
								} else {
									v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
									if v101 == int32(0) {
									} else {
										v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))))
										if v104 == int32(0) {
											v115 = int32(284)
											v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
											mBase = m.M
											v121 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
										} else {
											if v24&int32(1) == int32(0) {
											} else {
												v115 = int32(284)
												v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
												mBase = m.M
												v121 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
											}
										}
									}
								}
							} else {
								if v24&int32(1) == int32(0) {
									v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
									if v101 == int32(0) {
									} else {
										v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))))
										if v104 == int32(0) {
											v115 = int32(284)
											v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
											mBase = m.M
											v121 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
										} else {
											if v24&int32(1) == int32(0) {
											} else {
												v115 = int32(284)
												v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
												mBase = m.M
												v121 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
											}
										}
									}
								} else {
									v55 = int32(0)
									v57 = l1 + int32(24)
									v58 = F_strlen(m, v57)
									mBase = m.M
									if v58 == v55 {
										v90 = v55
									} else {
										v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v57-int32(1))), 0, 1))))
										if v64 != 0 {
											v65 = int32(255)
											if base.Ui32(v65) <= base.Ui32(v58) {
												v68 = v65
											} else {
												v68 = v58
											}
											v78 = v68
											v80 = l0 + int32(24)
											if v78 != 0 {
												base.MemoryCopy(m, v80, v57, v78)
											} else {
											}
											v83 = int32(256) - v78
											if v83 == int32(0) {
												v90 = v78
											} else {
												base.MemoryFill(m, v80+v78, int32(0), v83)
												v90 = v78
											}
										} else {
											v69 = int32(255)
											v71 = v58 - int32(1)
											if base.Ui32(v69) <= base.Ui32(v71) {
												v74 = v69
											} else {
												v74 = v71
											}
											if v71 == int32(0) {
												v90 = v74
											} else {
												v78 = v74
												v80 = l0 + int32(24)
												if v78 != 0 {
													base.MemoryCopy(m, v80, v57, v78)
												} else {
												}
												v83 = int32(256) - v78
												if v83 == int32(0) {
													v90 = v78
												} else {
													base.MemoryFill(m, v80+v78, int32(0), v83)
													v90 = v78
												}
											}
										}
									}
									v93 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v90)), 24, 1))) = uint8(v93)
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v95
									if v32 != 0 {
										v115 = int32(284)
										v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
										mBase = m.M
										v121 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
									} else {
										v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 284, 1))))
										if v101 == int32(0) {
										} else {
											v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))))
											if v104 == int32(0) {
												v115 = int32(284)
												v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
												mBase = m.M
												v121 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
											} else {
												if v24&int32(1) == int32(0) {
												} else {
													v115 = int32(284)
													v120 = F_wc_strlcpy(m, l0+v115, l1+v115, int32(46))
													mBase = m.M
													v121 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v121)
												}
											}
										}
									}
								}
							}
						}
					}
					if v24&int32(4) == int32(0) {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v135 = v131
					} else {
						v132 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v132
						v135 = v132
					}
					v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v135 | v136
				}
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v8
		return int32(1)
	}
}
func F_wolfSSL_X509_check_email(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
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
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	v5 = int32(0)
	if l0 == v5 {
		v287 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v287
L2:
	;
	if l1 == int32(0) {
		v287 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2648, 4)))
	if v13 == int32(48) {
		v91 = l0 + int32(2640)
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	if v92 == int32(0) {
		v287 = v5
		goto L1
	} else {
		goto L21
	}
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2668, 4)))
	if v18 == int32(48) {
		v91 = l0 + int32(2660)
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2688, 4)))
	if v23 == int32(48) {
		v91 = l0 + int32(2680)
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2708, 4)))
	if v28 == int32(48) {
		v91 = l0 + int32(2700)
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2728, 4)))
	if v33 == int32(48) {
		v91 = l0 + int32(2720)
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2748, 4)))
	if v38 == int32(48) {
		v91 = l0 + int32(2740)
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2768, 4)))
	if v43 == int32(48) {
		v91 = l0 + int32(2760)
		goto L4
	} else {
		goto L11
	}
L11:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2788, 4)))
	if v48 == int32(48) {
		v91 = l0 + int32(2780)
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 4)))
	if v53 == int32(48) {
		v91 = l0 + int32(2800)
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2828, 4)))
	if v58 == int32(48) {
		v91 = l0 + int32(2820)
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2848, 4)))
	if v63 == int32(48) {
		v91 = l0 + int32(2840)
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2868, 4)))
	if v68 == int32(48) {
		v91 = l0 + int32(2860)
		goto L4
	} else {
		goto L16
	}
L16:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2888, 4)))
	if v73 == int32(48) {
		v91 = l0 + int32(2880)
		goto L4
	} else {
		goto L17
	}
L17:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2908, 4)))
	if v78 == int32(48) {
		v91 = l0 + int32(2900)
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2928, 4)))
	if v83 == int32(48) {
		v91 = l0 + int32(2920)
		goto L4
	} else {
		goto L19
	}
L19:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2948, 4)))
	if v86 != int32(48) {
		v287 = v5
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v91 = l0 + int32(2940)
	goto L4
L21:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 76, 4)))
	if v95 == int32(0) {
		v287 = v5
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 64, 4)))
	if v98 < int32(0) {
		v287 = v5
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v102 = v98 + int32(1)
	v103 = F_wolfSSL_Malloc(m, v102)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	return int32(0)
L25:
	;
	if v103 == int32(0) {
		v287 = v5
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v110 = l0 + int32(2044)
	v111 = int32(48)
	v114 = m.G0
	v116 = v114 - int32(16)
	v117 = int32(-1)
	if v110 == int32(0) {
		v221 = v117
		goto L29
	} else {
		goto L30
	}
L27:
	;
	F_wolfSSL_Free(m, v103)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L24
	} else {
		goto L81
	}
L28:
	;
	if v225 < int32(0) {
		v282 = v5
		goto L27
	} else {
		goto L61
	}
L29:
	;
	v225 = v221
	goto L28
L30:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 604, 4)))
	if v111 == v122 {
		v184 = l0 + int32(2640)
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 4, 4)))
	if v185 == int32(0) {
		v221 = v117
		goto L29
	} else {
		goto L48
	}
L32:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 624, 4)))
	if v111 == v126 {
		v184 = l0 + int32(2660)
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 644, 4)))
	if v111 == v130 {
		v184 = l0 + int32(2680)
		goto L31
	} else {
		goto L34
	}
L34:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 664, 4)))
	if v111 == v134 {
		v184 = l0 + int32(2700)
		goto L31
	} else {
		goto L35
	}
L35:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 684, 4)))
	if v111 == v138 {
		v184 = l0 + int32(2720)
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 704, 4)))
	if v111 == v142 {
		v184 = l0 + int32(2740)
		goto L31
	} else {
		goto L37
	}
L37:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 724, 4)))
	if v111 == v146 {
		v184 = l0 + int32(2760)
		goto L31
	} else {
		goto L38
	}
L38:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 744, 4)))
	if v111 == v150 {
		v184 = l0 + int32(2780)
		goto L31
	} else {
		goto L39
	}
L39:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 764, 4)))
	if v111 == v154 {
		v184 = l0 + int32(2800)
		goto L31
	} else {
		goto L40
	}
L40:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 784, 4)))
	if v111 == v158 {
		v184 = l0 + int32(2820)
		goto L31
	} else {
		goto L41
	}
L41:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 804, 4)))
	if v111 == v162 {
		v184 = l0 + int32(2840)
		goto L31
	} else {
		goto L42
	}
L42:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 824, 4)))
	if v111 == v166 {
		v184 = l0 + int32(2860)
		goto L31
	} else {
		goto L43
	}
L43:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 844, 4)))
	if v111 == v170 {
		v184 = l0 + int32(2880)
		goto L31
	} else {
		goto L44
	}
L44:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 864, 4)))
	if v111 == v174 {
		v184 = l0 + int32(2900)
		goto L31
	} else {
		goto L45
	}
L45:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 884, 4)))
	if v111 == v178 {
		v184 = l0 + int32(2920)
		goto L31
	} else {
		goto L46
	}
L46:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 904, 4)))
	if v180 != v111 {
		v221 = v117
		goto L29
	} else {
		goto L47
	}
L47:
	;
	v184 = l0 + int32(2940)
	goto L31
L48:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 76, 4)))
	if v188 == int32(0) {
		v221 = v117
		goto L29
	} else {
		goto L49
	}
L49:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 64, 4)))
	if v103 == int32(0) {
		v221 = v191
		goto L29
	} else {
		goto L50
	}
L50:
	;
	if v102 <= int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v225 = int32(0)
	goto L28
L52:
	;
	goto L53
L53:
	;
	v200 = v191 + int32(1)
	if base.Ui32(v102) <= base.Ui32(v200) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v202 = int32(-1)
	goto L56
L55:
	;
	v202 = int32(0)
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 4))) = v202
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 4)))
	v210 = v204&v102 | v200&(v206^int32(-1))
	v212 = v210 - int32(1)
	if v210 <= int32(0) {
		v221 = v212
		goto L29
	} else {
		goto L57
	}
L57:
	;
	if v212 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	base.MemoryCopy(m, v103, v188, v212)
	goto L60
L59:
	;
	goto L60
L60:
	;
	v217 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v212)), 0, 1))) = uint8(v217)
	v221 = v212
	goto L29
L61:
	;
	if l2 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v229 = l2
	goto L64
L63:
	;
	v228 = F_strlen(m, l1)
	mBase = m.M
	v229 = v228
	goto L64
L64:
	;
	if v229 != v225 {
		v282 = v5
		goto L27
	} else {
		goto L65
	}
L65:
	;
	if v225 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v282 = base.B2i32(v279 == int32(0))
	goto L27
L67:
	;
	v279 = int32(0)
	goto L66
L68:
	;
	goto L69
L69:
	;
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v236 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
	v279 = v270 - v272
	goto L66
L71:
	;
	v268 = v103
	v270 = int32(0)
	goto L70
L72:
	;
	goto L73
L73:
	;
	v240 = int32(1)
	v244 = l1 + v240
	v245 = v103
	v246 = v225 - v240
	v247 = v236
	goto L75
L74:
	;
	v268 = v264
	v270 = v266
	goto L70
L75:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
	if v247 != v249 {
		v264 = v245
		v266 = v247
		goto L74
	} else {
		goto L77
	}
L76:
	;
	v264 = v258
	v266 = int32(0)
	goto L74
L77:
	;
	if v249 == int32(0) {
		v264 = v245
		v266 = v247
		goto L74
	} else {
		goto L78
	}
L78:
	;
	if v246 == int32(0) {
		v264 = v245
		v266 = v247
		goto L74
	} else {
		goto L79
	}
L79:
	;
	v255 = int32(1)
	v258 = v245 + v255
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))))
	if v259 != 0 {
		v244 = v244 + v255
		v245 = v258
		v246 = v246 - v255
		v247 = v259
		goto L75
	} else {
		goto L80
	}
L80:
	;
	goto L76
L81:
	;
	v287 = v282
	goto L1
}
func F_wolfSSL_X509_check_host(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v23 int32
	_ = v23
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(1424)
	m.G0 = v10
	if l0 == v6 {
		v150 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v10 + int32(1424)
	return v150
L2:
	;
	if l1 == int32(0) {
		v150 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l3&int32(14) != 0 {
		v150 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v21 = int32(0)
	v22, v22__h = 0x0, 0x0
	if v10 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v57 = int32(0)
	v61 = F_ParseCertRelative(m, v10, v57, v57, v57, v57)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v23 = int32(0)
	base.MemoryFill(m, v10, v23, int32(1420))
	v26, v26__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v10, int32(1272), v26, v26__h)
	v29 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1148, 1))) = uint8(v29)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1136, 1))) = uint8(v29)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1124, 1))) = uint8(v29)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1112, 1))) = uint8(v29)
	v37 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1100, 1))) = uint8(v37)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1088, 1))) = uint8(v29)
	v41 = int32(127)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1006, 2))) = uint16(v41)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 856, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 852, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 844, 4))) = v19
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 116, 1))) = uint8(v29)
	base.Simd_p_v128_store(m, v10, int32(1256), v22, v22__h)
	base.Simd_p_v128_store(m, v10, int32(1288), v22, v22__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1304, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1252, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1276, 4))) = int32(-2)
	goto L8
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	F_FreeDecodedCert(m, v10)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L10
	} else {
		goto L37
	}
L10:
	;
	return int32(0)
L11:
	;
	if v61 != 0 {
		v141 = v6
		goto L9
	} else {
		goto L12
	}
L12:
	;
	if l2 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v88) {
		goto L24
	} else {
		goto L25
	}
L14:
	;
	v65 = int32(1)
	if l2 == v65 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v85 = F_strlen(m, l1)
	mBase = m.M
	v88 = v85
	goto L13
L17:
	;
	v70 = v65
	goto L19
L18:
	;
	v70 = l2 - v65
	goto L19
L19:
	;
	v71 = l1
	v77 = v70
	goto L20
L20:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	if v78 == int32(0) {
		v141 = v6
		goto L9
	} else {
		goto L22
	}
L21:
	;
	v88 = l2
	goto L13
L22:
	;
	v81 = int32(1)
	v84 = v77 - v81
	if v84 != 0 {
		v71 = v71 + v81
		v77 = v84
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v88-int32(1))), 0, 1))))
	v102 = v88 - base.B2i32(v98 == int32(0))
	goto L26
L25:
	;
	v102 = v88
	goto L26
L26:
	;
	v103 = int32(0)
	v105 = m.G0
	v107 = v105 - int32(16)
	m.G0 = v107
	if v10 == v103 {
		v130 = int32(-173)
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v141 = base.B2i32(v130 == int32(0))
	goto L9
L28:
	;
	m.G0 = v107 + int32(16)
	goto L27
L29:
	;
	v114 = F_CheckForAltNames(m, v10, l1, v102, v107+int32(12), l3, v103)
	mBase = m.M
	if v114 != int32(1) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v119 = int32(-322)
	goto L32
L31:
	;
	v119 = int32(0)
	goto L32
L32:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
	if v120 != int32(1) {
		v130 = v119
		goto L28
	} else {
		goto L33
	}
L33:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 108, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 4)))
	v127 = F_MatchDomainName(m, v125, v126, l1, v102, l3)
	mBase = m.M
	if v127 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v128 = int32(0)
	goto L36
L35:
	;
	v128 = int32(-322)
	goto L36
L36:
	;
	v130 = v128
	goto L28
L37:
	;
	v150 = v141
	goto L1
}
func F_wolfSSL_X509_get_der(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v3 = int32(0)
	if l0 == v3 {
		v16 = v3
	} else {
		if l1 == int32(0) {
			v16 = v3
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if v9 == int32(0) {
				v16 = v3
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v12
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
				v16 = v15
			}
		}
	}
	return v16
}
func F_wolfSSL_X509_get_isCA(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 161, 1))))
		return v6 & int32(1)
	}
}
func F_wolfSSL_X509_get_key_usage(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 1))))
		if v6&int32(16) == int32(0) {
			return int32(-1)
		} else {
			v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 2))))
			return v13
		}
	}
}
func F_wolfSSL_X509_get_pubkey(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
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
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	if l0 == v2 {
		v216 = v2
		m.G0 = v8 + int32(16)
		return v216
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
		v14 = F_wolfSSL_Malloc(m, int32(92))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v14 == int32(0) {
				v216 = v2
				m.G0 = v8 + int32(16)
				return v216
			} else {
				base.MemoryFill(m, v14+int32(8), int32(0), int32(84))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = int32(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v12
				v31 = F_wc_InitRng_ex(m, v14+int32(36), v12, int32(-2))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					if v31 != 0 {
						F_wolfSSL_Free(m, v14)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return int32(0)
						} else {
							v216 = v2
							m.G0 = v8 + int32(16)
							return v216
						}
					} else {
						v35 = int32(16)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+v35)), 0, 4))) = int32(1)
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(0)
						if v39 == int32(826901010) {
							v47 = int32(17)
						} else {
							v47 = int32(18)
						}
						if v39 == int32(2025223203) {
							v50 = v35
						} else {
							v50 = v47
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v50
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
						v53 = F_wolfSSL_Malloc(m, v52)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v53
							if v53 == int32(0) {
								F_wolfSSL_EVP_PKEY_free(m, v14)
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									return int32(0)
								} else {
									v216 = v2
									m.G0 = v8 + int32(16)
									return v216
								}
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								if v60 != 0 {
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
									base.MemoryCopy(m, v53, v61, v60)
								} else {
								}
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v63
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4))) = v65
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
								if v67 == int32(16) {
									v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 90, 1))))
									v72 = v70 | int32(8)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 90, 1))) = uint8(v72)
									v74 = int32(0)
									v77 = F_wolfSSL_RSA_new_ex(m, v74, int32(-2))
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v77
										if v77 == int32(0) {
											F_wolfSSL_EVP_PKEY_free(m, v14)
											mBase = m.M
											v83 = m.ExcPending
											if v83 != 0 {
												return int32(0)
											} else {
												v216 = v74
												m.G0 = v8 + int32(16)
												return v216
											}
										} else {
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
											v87 = F_wolfSSL_RSA_LoadDer_ex(m, v77, v84, v85, int32(2))
											mBase = m.M
											v88 = m.ExcPending
											if v88 != 0 {
												return int32(0)
											} else {
												if v87 != int32(1) {
													F_wolfSSL_EVP_PKEY_free(m, v14)
													mBase = m.M
													v206 = m.ExcPending
													if v206 != 0 {
														return int32(0)
													} else {
														v216 = int32(0)
														m.G0 = v8 + int32(16)
														return v216
													}
												} else {
													v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
													v94 = v91
													if v94 != int32(18) {
														v216 = v14
														m.G0 = v8 + int32(16)
														return v216
													} else {
														v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 90, 1))))
														v99 = v97 | int32(2)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 90, 1))) = uint8(v99)
														v101 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v101
														v105 = F_wolfSSL_EC_KEY_new_ex(m, v101, int32(-2))
														mBase = m.M
														v106 = m.ExcPending
														if v106 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v105
															if v105 == int32(0) {
																F_wolfSSL_EVP_PKEY_free(m, v14)
																mBase = m.M
																v206 = m.ExcPending
																if v206 != 0 {
																	return int32(0)
																} else {
																	v216 = int32(0)
																	m.G0 = v8 + int32(16)
																	return v216
																}
															} else {
																v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
																if v110 == int32(0) {
																	F_wolfSSL_EVP_PKEY_free(m, v14)
																	mBase = m.M
																	v206 = m.ExcPending
																	if v206 != 0 {
																		return int32(0)
																	} else {
																		v216 = int32(0)
																		m.G0 = v8 + int32(16)
																		return v216
																	}
																} else {
																	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
																	v115 = v8 + int32(12)
																	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
																	v119 = m.G0
																	v121 = v119 - int32(240)
																	m.G0 = v121
																	v123 = int32(-173)
																	if v113 == int32(0) {
																		v192 = v123
																	} else {
																		if v115 == int32(0) {
																			v192 = v123
																		} else {
																			if v110 == int32(0) {
																				v192 = v123
																			} else {
																				if v116 == int32(0) {
																					v192 = v123
																				} else {
																					v132 = int32(0)
																					base.MemoryFill(m, v121, v132, int32(168))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 100, 4))) = int32(3)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 68, 4))) = int32(7)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 64, 4))) = int32(15940126)
																					v141 = int32(6)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 80, 1))) = uint8(v141)
																					v146 = F_GetASN_Items(m, int32(15942208), v121, v141, int32(1), v113, v115, v116)
																					mBase = m.M
																					if v146 == v132 {
																						v167 = v121 + int32(140)
																						v168 = v121 + int32(84)
																						v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 25, 1))))
																						if v169 == int32(0) {
																							v192 = int32(-140)
																						} else {
																							v173 = int32(-144)
																							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 20, 4)))
																							v175 = int32(0)
																							v178 = F_wc_ecc_get_oid(m, v174, v175, v121+int32(236))
																							mBase = m.M
																							if v178 < v175 {
																								v192 = v173
																							} else {
																								v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 236, 4)))
																								if v181 == int32(0) {
																									v192 = v173
																								} else {
																									v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4)))
																									v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 12, 4)))
																									v188 = F_wc_ecc_import_x963_ex(m, v186, v187, v110, v178)
																									mBase = m.M
																									if v188 != 0 {
																										v189 = int32(-171)
																									} else {
																										v189 = int32(0)
																									}
																									v192 = v189
																								}
																							}
																						}
																					} else {
																						base.MemoryFill(m, v121, int32(0), int32(224))
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 128, 4))) = int32(3)
																						v161 = F_GetASN_Items(m, int32(15942176), v121, int32(8), int32(1), v113, v115, v116)
																						mBase = m.M
																						if v161 != 0 {
																							v192 = int32(-140)
																						} else {
																							v167 = v121 + int32(196)
																							v168 = v121 + int32(112)
																							v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 25, 1))))
																							if v169 == int32(0) {
																								v192 = int32(-140)
																							} else {
																								v173 = int32(-144)
																								v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 20, 4)))
																								v175 = int32(0)
																								v178 = F_wc_ecc_get_oid(m, v174, v175, v121+int32(236))
																								mBase = m.M
																								if v178 < v175 {
																									v192 = v173
																								} else {
																									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 236, 4)))
																									if v181 == int32(0) {
																										v192 = v173
																									} else {
																										v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4)))
																										v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 12, 4)))
																										v188 = F_wc_ecc_import_x963_ex(m, v186, v187, v110, v178)
																										mBase = m.M
																										if v188 != 0 {
																											v189 = int32(-171)
																										} else {
																											v189 = int32(0)
																										}
																										v192 = v189
																									}
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																	m.G0 = v121 + int32(240)
																	if v192 < int32(0) {
																		F_wolfSSL_EVP_PKEY_free(m, v14)
																		mBase = m.M
																		v206 = m.ExcPending
																		if v206 != 0 {
																			return int32(0)
																		} else {
																			v216 = int32(0)
																			m.G0 = v8 + int32(16)
																			return v216
																		}
																	} else {
																		v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																		v199 = F_SetECKeyExternal(m, v198)
																		mBase = m.M
																		v200 = m.ExcPending
																		if v200 != 0 {
																			return int32(0)
																		} else {
																			if v199 == int32(1) {
																				v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																				v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 24, 1))))
																				v211 = v209 | int32(1)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 24, 1))) = uint8(v211)
																				v216 = v14
																				m.G0 = v8 + int32(16)
																				return v216
																			} else {
																				F_wolfSSL_EVP_PKEY_free(m, v14)
																				mBase = m.M
																				v206 = m.ExcPending
																				if v206 != 0 {
																					return int32(0)
																				} else {
																					v216 = int32(0)
																					m.G0 = v8 + int32(16)
																					return v216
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
									v94 = v67
									if v94 != int32(18) {
										v216 = v14
										m.G0 = v8 + int32(16)
										return v216
									} else {
										v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 90, 1))))
										v99 = v97 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 90, 1))) = uint8(v99)
										v101 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v101
										v105 = F_wolfSSL_EC_KEY_new_ex(m, v101, int32(-2))
										mBase = m.M
										v106 = m.ExcPending
										if v106 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v105
											if v105 == int32(0) {
												F_wolfSSL_EVP_PKEY_free(m, v14)
												mBase = m.M
												v206 = m.ExcPending
												if v206 != 0 {
													return int32(0)
												} else {
													v216 = int32(0)
													m.G0 = v8 + int32(16)
													return v216
												}
											} else {
												v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
												if v110 == int32(0) {
													F_wolfSSL_EVP_PKEY_free(m, v14)
													mBase = m.M
													v206 = m.ExcPending
													if v206 != 0 {
														return int32(0)
													} else {
														v216 = int32(0)
														m.G0 = v8 + int32(16)
														return v216
													}
												} else {
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
													v115 = v8 + int32(12)
													v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
													v119 = m.G0
													v121 = v119 - int32(240)
													m.G0 = v121
													v123 = int32(-173)
													if v113 == int32(0) {
														v192 = v123
													} else {
														if v115 == int32(0) {
															v192 = v123
														} else {
															if v110 == int32(0) {
																v192 = v123
															} else {
																if v116 == int32(0) {
																	v192 = v123
																} else {
																	v132 = int32(0)
																	base.MemoryFill(m, v121, v132, int32(168))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 100, 4))) = int32(3)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 68, 4))) = int32(7)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 64, 4))) = int32(15940126)
																	v141 = int32(6)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 80, 1))) = uint8(v141)
																	v146 = F_GetASN_Items(m, int32(15942208), v121, v141, int32(1), v113, v115, v116)
																	mBase = m.M
																	if v146 == v132 {
																		v167 = v121 + int32(140)
																		v168 = v121 + int32(84)
																		v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 25, 1))))
																		if v169 == int32(0) {
																			v192 = int32(-140)
																		} else {
																			v173 = int32(-144)
																			v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 20, 4)))
																			v175 = int32(0)
																			v178 = F_wc_ecc_get_oid(m, v174, v175, v121+int32(236))
																			mBase = m.M
																			if v178 < v175 {
																				v192 = v173
																			} else {
																				v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 236, 4)))
																				if v181 == int32(0) {
																					v192 = v173
																				} else {
																					v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4)))
																					v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 12, 4)))
																					v188 = F_wc_ecc_import_x963_ex(m, v186, v187, v110, v178)
																					mBase = m.M
																					if v188 != 0 {
																						v189 = int32(-171)
																					} else {
																						v189 = int32(0)
																					}
																					v192 = v189
																				}
																			}
																		}
																	} else {
																		base.MemoryFill(m, v121, int32(0), int32(224))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 128, 4))) = int32(3)
																		v161 = F_GetASN_Items(m, int32(15942176), v121, int32(8), int32(1), v113, v115, v116)
																		mBase = m.M
																		if v161 != 0 {
																			v192 = int32(-140)
																		} else {
																			v167 = v121 + int32(196)
																			v168 = v121 + int32(112)
																			v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 25, 1))))
																			if v169 == int32(0) {
																				v192 = int32(-140)
																			} else {
																				v173 = int32(-144)
																				v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 20, 4)))
																				v175 = int32(0)
																				v178 = F_wc_ecc_get_oid(m, v174, v175, v121+int32(236))
																				mBase = m.M
																				if v178 < v175 {
																					v192 = v173
																				} else {
																					v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 236, 4)))
																					if v181 == int32(0) {
																						v192 = v173
																					} else {
																						v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4)))
																						v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 12, 4)))
																						v188 = F_wc_ecc_import_x963_ex(m, v186, v187, v110, v178)
																						mBase = m.M
																						if v188 != 0 {
																							v189 = int32(-171)
																						} else {
																							v189 = int32(0)
																						}
																						v192 = v189
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													}
													m.G0 = v121 + int32(240)
													if v192 < int32(0) {
														F_wolfSSL_EVP_PKEY_free(m, v14)
														mBase = m.M
														v206 = m.ExcPending
														if v206 != 0 {
															return int32(0)
														} else {
															v216 = int32(0)
															m.G0 = v8 + int32(16)
															return v216
														}
													} else {
														v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
														v199 = F_SetECKeyExternal(m, v198)
														mBase = m.M
														v200 = m.ExcPending
														if v200 != 0 {
															return int32(0)
														} else {
															if v199 == int32(1) {
																v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
																v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 24, 1))))
																v211 = v209 | int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 24, 1))) = uint8(v211)
																v216 = v14
																m.G0 = v8 + int32(16)
																return v216
															} else {
																F_wolfSSL_EVP_PKEY_free(m, v14)
																mBase = m.M
																v206 = m.ExcPending
																if v206 != 0 {
																	return int32(0)
																} else {
																	v216 = int32(0)
																	m.G0 = v8 + int32(16)
																	return v216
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
func F_wolfSSL_X509_get_subjectKeyID(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v4 = int32(0)
	if l0 == v4 {
		return int32(0)
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 353, 1))))
		if v11&int32(128) != 0 {
			if l2 != 0 {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v15 = v14
			} else {
				v15 = v4
			}
			v16 = m.G0
			v18 = v16 - int32(16)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
			if base.Ui32(v21) <= base.Ui32(v15) {
				v23 = int32(-1)
			} else {
				v23 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v23
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
			v33 = v32
			v34 = v21&v25 | v15&(v27^int32(-1))
		} else {
			v33 = v4
			v34 = v4
		}
		if l1 == int32(0) {
			return v33
		} else {
			if l2 == int32(0) {
				return v33
			} else {
				if v33 == int32(0) {
					return v33
				} else {
					if v34 <= int32(0) {
						return v33
					} else {
						if v34 != 0 {
							base.MemoryCopy(m, l1, v33, v34)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v34
						return l1
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_get_tbs(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v3
	if l0 == v3 {
		v422 = v3
	} else {
		if l1 == int32(0) {
			v422 = v3
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
			if v17 == int32(0) {
				v422 = v3
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				if v20 == int32(0) {
					v422 = v3
				} else {
					v24 = v9 + int32(8)
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
					v28 = int32(0)
					v37 = int32(-140)
					if v20 == v28 {
						v215 = v37
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
						v42 = v40 + int32(1)
						if base.Ui32(v27) < base.Ui32(v42) {
							v215 = v37
						} else {
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v40)), 0, 1))))
							if v45 != int32(48) {
								v215 = v37
							} else {
								v49 = v40 + int32(2)
								if base.Ui32(v27) < base.Ui32(v49) {
									v215 = v37
								} else {
									v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v42)), 0, 1))))
									v53 = base.I32_extend8_s(v52)
									if int32(0) <= v53 {
										v191 = v52
										v193 = v49
										if base.Ui32(v27) < base.Ui32(v191+v193) {
											v215 = v37
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v191
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v193
											v215 = v191
										}
									} else {
										v57 = v52 & int32(127)
										if v53 != int32(-128) {
											if v57 == int32(1) {
												v76 = v40 + int32(3)
												if base.Ui32(v27) < base.Ui32(v76) {
													v215 = v37
												} else {
													v78 = int32(128)
													v79 = v76
													v80 = int32(3)
													v81 = v52 & v80
													if base.Ui32(v80) <= base.Ui32(v57-int32(1)) {
														v88 = v52 & int32(124)
														v91 = v40 + v88 + int32(2)
														v96 = v88
														for {
															v106 = v96 - int32(4)
															if v106 != 0 {
																v96 = v106
																continue
															} else {
																break
															}
															break
														}
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v91-int32(4))), 0, 4)))
														v116 = int32(8)
														v120 = int32(base.Ui32((v110^base.I32_rotr(v110, int32(16)))&int32(-16711936))>>(uint(v116)%32)) ^ base.I32_rotr(v110, v116)
														if v81 == int32(0) {
															v162 = v120
														} else {
															v127 = v120
															v129 = v91
															v137 = v20 + v129
															v141 = v127
															v147 = v81
															for {
																v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
																v153 = v150 | v141<<(uint(int32(8))%32)
																v154 = int32(1)
																v157 = v147 - v154
																if v157 != 0 {
																	v137 = v137 + v154
																	v141 = v153
																	v147 = v157
																	continue
																} else {
																	break
																}
																break
															}
															v162 = v153
														}
													} else {
														v127 = int32(0)
														v129 = v49
														v137 = v20 + v129
														v141 = v127
														v147 = v81
														for {
															v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
															v153 = v150 | v141<<(uint(int32(8))%32)
															v154 = int32(1)
															v157 = v147 - v154
															if v157 != 0 {
																v137 = v137 + v154
																v141 = v153
																v147 = v157
																continue
															} else {
																break
															}
															break
														}
														v162 = v153
													}
													v175 = v162
													v177 = v79
													v180 = v78
													if v175 < int32(0) {
														v215 = v37
													} else {
														if base.Ui32(v175) < base.Ui32(v180) {
															v215 = v37
														} else {
															v191 = v175
															v193 = v177
															if base.Ui32(v27) < base.Ui32(v191+v193) {
																v215 = v37
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v191
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v193
																v215 = v191
															}
														}
													}
												}
											} else {
												if base.Ui32(int32(4)) < base.Ui32(v57) {
													v215 = v37
												} else {
													v70 = int32(1) << (uint(v57<<(uint(int32(3))%32)-int32(8)) % 32)
													v71 = v49 + v57
													if base.Ui32(v27) < base.Ui32(v71) {
														v215 = v37
													} else {
														if v57 != 0 {
															v78 = v70
															v79 = v71
															v80 = int32(3)
															v81 = v52 & v80
															if base.Ui32(v80) <= base.Ui32(v57-int32(1)) {
																v88 = v52 & int32(124)
																v91 = v40 + v88 + int32(2)
																v96 = v88
																for {
																	v106 = v96 - int32(4)
																	if v106 != 0 {
																		v96 = v106
																		continue
																	} else {
																		break
																	}
																	break
																}
																v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v91-int32(4))), 0, 4)))
																v116 = int32(8)
																v120 = int32(base.Ui32((v110^base.I32_rotr(v110, int32(16)))&int32(-16711936))>>(uint(v116)%32)) ^ base.I32_rotr(v110, v116)
																if v81 == int32(0) {
																	v162 = v120
																} else {
																	v127 = v120
																	v129 = v91
																	v137 = v20 + v129
																	v141 = v127
																	v147 = v81
																	for {
																		v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
																		v153 = v150 | v141<<(uint(int32(8))%32)
																		v154 = int32(1)
																		v157 = v147 - v154
																		if v157 != 0 {
																			v137 = v137 + v154
																			v141 = v153
																			v147 = v157
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v162 = v153
																}
															} else {
																v127 = int32(0)
																v129 = v49
																v137 = v20 + v129
																v141 = v127
																v147 = v81
																for {
																	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
																	v153 = v150 | v141<<(uint(int32(8))%32)
																	v154 = int32(1)
																	v157 = v147 - v154
																	if v157 != 0 {
																		v137 = v137 + v154
																		v141 = v153
																		v147 = v157
																		continue
																	} else {
																		break
																	}
																	break
																}
																v162 = v153
															}
															v175 = v162
															v177 = v79
															v180 = v78
														} else {
															v175 = int32(0)
															v177 = v49
															v180 = v70
														}
														if v175 < int32(0) {
															v215 = v37
														} else {
															if base.Ui32(v175) < base.Ui32(v180) {
																v215 = v37
															} else {
																v191 = v175
																v193 = v177
																if base.Ui32(v27) < base.Ui32(v191+v193) {
																	v215 = v37
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v191
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v193
																	v215 = v191
																}
															}
														}
													}
												}
											}
										} else {
											v70 = v28
											v71 = v49 + v57
											if base.Ui32(v27) < base.Ui32(v71) {
												v215 = v37
											} else {
												if v57 != 0 {
													v78 = v70
													v79 = v71
													v80 = int32(3)
													v81 = v52 & v80
													if base.Ui32(v80) <= base.Ui32(v57-int32(1)) {
														v88 = v52 & int32(124)
														v91 = v40 + v88 + int32(2)
														v96 = v88
														for {
															v106 = v96 - int32(4)
															if v106 != 0 {
																v96 = v106
																continue
															} else {
																break
															}
															break
														}
														v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v91-int32(4))), 0, 4)))
														v116 = int32(8)
														v120 = int32(base.Ui32((v110^base.I32_rotr(v110, int32(16)))&int32(-16711936))>>(uint(v116)%32)) ^ base.I32_rotr(v110, v116)
														if v81 == int32(0) {
															v162 = v120
														} else {
															v127 = v120
															v129 = v91
															v137 = v20 + v129
															v141 = v127
															v147 = v81
															for {
																v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
																v153 = v150 | v141<<(uint(int32(8))%32)
																v154 = int32(1)
																v157 = v147 - v154
																if v157 != 0 {
																	v137 = v137 + v154
																	v141 = v153
																	v147 = v157
																	continue
																} else {
																	break
																}
																break
															}
															v162 = v153
														}
													} else {
														v127 = int32(0)
														v129 = v49
														v137 = v20 + v129
														v141 = v127
														v147 = v81
														for {
															v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
															v153 = v150 | v141<<(uint(int32(8))%32)
															v154 = int32(1)
															v157 = v147 - v154
															if v157 != 0 {
																v137 = v137 + v154
																v141 = v153
																v147 = v157
																continue
															} else {
																break
															}
															break
														}
														v162 = v153
													}
													v175 = v162
													v177 = v79
													v180 = v78
												} else {
													v175 = int32(0)
													v177 = v49
													v180 = v70
												}
												if v175 < int32(0) {
													v215 = v37
												} else {
													if base.Ui32(v175) < base.Ui32(v180) {
														v215 = v37
													} else {
														v191 = v175
														v193 = v177
														if base.Ui32(v27) < base.Ui32(v191+v193) {
															v215 = v37
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v191
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v193
															v215 = v191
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
					if v215 < int32(0) {
						v422 = v3
					} else {
						v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
						v221 = v9 + int32(8)
						v224 = int32(0)
						v233 = int32(-140)
						if v20 == v224 {
							v411 = v233
						} else {
							v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
							v238 = v236 + int32(1)
							if base.Ui32(v27) < base.Ui32(v238) {
								v411 = v233
							} else {
								v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v236)), 0, 1))))
								if v241 != int32(48) {
									v411 = v233
								} else {
									v245 = v236 + int32(2)
									if base.Ui32(v27) < base.Ui32(v245) {
										v411 = v233
									} else {
										v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v238)), 0, 1))))
										v249 = base.I32_extend8_s(v248)
										if int32(0) <= v249 {
											v387 = v248
											v389 = v245
											if base.Ui32(v27) < base.Ui32(v387+v389) {
												v411 = v233
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v387
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v389
												v411 = v387
											}
										} else {
											v253 = v248 & int32(127)
											if v249 != int32(-128) {
												if v253 == int32(1) {
													v272 = v236 + int32(3)
													if base.Ui32(v27) < base.Ui32(v272) {
														v411 = v233
													} else {
														v274 = int32(128)
														v275 = v272
														v276 = int32(3)
														v277 = v248 & v276
														if base.Ui32(v276) <= base.Ui32(v253-int32(1)) {
															v284 = v248 & int32(124)
															v287 = v236 + v284 + int32(2)
															v292 = v284
															for {
																v302 = v292 - int32(4)
																if v302 != 0 {
																	v292 = v302
																	continue
																} else {
																	break
																}
																break
															}
															v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v287-int32(4))), 0, 4)))
															v312 = int32(8)
															v316 = int32(base.Ui32((v306^base.I32_rotr(v306, int32(16)))&int32(-16711936))>>(uint(v312)%32)) ^ base.I32_rotr(v306, v312)
															if v277 == int32(0) {
																v358 = v316
															} else {
																v323 = v316
																v325 = v287
																v333 = v20 + v325
																v337 = v323
																v343 = v277
																for {
																	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
																	v349 = v346 | v337<<(uint(int32(8))%32)
																	v350 = int32(1)
																	v353 = v343 - v350
																	if v353 != 0 {
																		v333 = v333 + v350
																		v337 = v349
																		v343 = v353
																		continue
																	} else {
																		break
																	}
																	break
																}
																v358 = v349
															}
														} else {
															v323 = int32(0)
															v325 = v245
															v333 = v20 + v325
															v337 = v323
															v343 = v277
															for {
																v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
																v349 = v346 | v337<<(uint(int32(8))%32)
																v350 = int32(1)
																v353 = v343 - v350
																if v353 != 0 {
																	v333 = v333 + v350
																	v337 = v349
																	v343 = v353
																	continue
																} else {
																	break
																}
																break
															}
															v358 = v349
														}
														v371 = v358
														v373 = v275
														v376 = v274
														if v371 < int32(0) {
															v411 = v233
														} else {
															if base.Ui32(v371) < base.Ui32(v376) {
																v411 = v233
															} else {
																v387 = v371
																v389 = v373
																if base.Ui32(v27) < base.Ui32(v387+v389) {
																	v411 = v233
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v387
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v389
																	v411 = v387
																}
															}
														}
													}
												} else {
													if base.Ui32(int32(4)) < base.Ui32(v253) {
														v411 = v233
													} else {
														v266 = int32(1) << (uint(v253<<(uint(int32(3))%32)-int32(8)) % 32)
														v267 = v245 + v253
														if base.Ui32(v27) < base.Ui32(v267) {
															v411 = v233
														} else {
															if v253 != 0 {
																v274 = v266
																v275 = v267
																v276 = int32(3)
																v277 = v248 & v276
																if base.Ui32(v276) <= base.Ui32(v253-int32(1)) {
																	v284 = v248 & int32(124)
																	v287 = v236 + v284 + int32(2)
																	v292 = v284
																	for {
																		v302 = v292 - int32(4)
																		if v302 != 0 {
																			v292 = v302
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v287-int32(4))), 0, 4)))
																	v312 = int32(8)
																	v316 = int32(base.Ui32((v306^base.I32_rotr(v306, int32(16)))&int32(-16711936))>>(uint(v312)%32)) ^ base.I32_rotr(v306, v312)
																	if v277 == int32(0) {
																		v358 = v316
																	} else {
																		v323 = v316
																		v325 = v287
																		v333 = v20 + v325
																		v337 = v323
																		v343 = v277
																		for {
																			v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
																			v349 = v346 | v337<<(uint(int32(8))%32)
																			v350 = int32(1)
																			v353 = v343 - v350
																			if v353 != 0 {
																				v333 = v333 + v350
																				v337 = v349
																				v343 = v353
																				continue
																			} else {
																				break
																			}
																			break
																		}
																		v358 = v349
																	}
																} else {
																	v323 = int32(0)
																	v325 = v245
																	v333 = v20 + v325
																	v337 = v323
																	v343 = v277
																	for {
																		v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
																		v349 = v346 | v337<<(uint(int32(8))%32)
																		v350 = int32(1)
																		v353 = v343 - v350
																		if v353 != 0 {
																			v333 = v333 + v350
																			v337 = v349
																			v343 = v353
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	v358 = v349
																}
																v371 = v358
																v373 = v275
																v376 = v274
															} else {
																v371 = int32(0)
																v373 = v245
																v376 = v266
															}
															if v371 < int32(0) {
																v411 = v233
															} else {
																if base.Ui32(v371) < base.Ui32(v376) {
																	v411 = v233
																} else {
																	v387 = v371
																	v389 = v373
																	if base.Ui32(v27) < base.Ui32(v387+v389) {
																		v411 = v233
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v387
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v389
																		v411 = v387
																	}
																}
															}
														}
													}
												}
											} else {
												v266 = v224
												v267 = v245 + v253
												if base.Ui32(v27) < base.Ui32(v267) {
													v411 = v233
												} else {
													if v253 != 0 {
														v274 = v266
														v275 = v267
														v276 = int32(3)
														v277 = v248 & v276
														if base.Ui32(v276) <= base.Ui32(v253-int32(1)) {
															v284 = v248 & int32(124)
															v287 = v236 + v284 + int32(2)
															v292 = v284
															for {
																v302 = v292 - int32(4)
																if v302 != 0 {
																	v292 = v302
																	continue
																} else {
																	break
																}
																break
															}
															v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v287-int32(4))), 0, 4)))
															v312 = int32(8)
															v316 = int32(base.Ui32((v306^base.I32_rotr(v306, int32(16)))&int32(-16711936))>>(uint(v312)%32)) ^ base.I32_rotr(v306, v312)
															if v277 == int32(0) {
																v358 = v316
															} else {
																v323 = v316
																v325 = v287
																v333 = v20 + v325
																v337 = v323
																v343 = v277
																for {
																	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
																	v349 = v346 | v337<<(uint(int32(8))%32)
																	v350 = int32(1)
																	v353 = v343 - v350
																	if v353 != 0 {
																		v333 = v333 + v350
																		v337 = v349
																		v343 = v353
																		continue
																	} else {
																		break
																	}
																	break
																}
																v358 = v349
															}
														} else {
															v323 = int32(0)
															v325 = v245
															v333 = v20 + v325
															v337 = v323
															v343 = v277
															for {
																v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 1))))
																v349 = v346 | v337<<(uint(int32(8))%32)
																v350 = int32(1)
																v353 = v343 - v350
																if v353 != 0 {
																	v333 = v333 + v350
																	v337 = v349
																	v343 = v353
																	continue
																} else {
																	break
																}
																break
															}
															v358 = v349
														}
														v371 = v358
														v373 = v275
														v376 = v274
													} else {
														v371 = int32(0)
														v373 = v245
														v376 = v266
													}
													if v371 < int32(0) {
														v411 = v233
													} else {
														if base.Ui32(v371) < base.Ui32(v376) {
															v411 = v233
														} else {
															v387 = v371
															v389 = v373
															if base.Ui32(v27) < base.Ui32(v387+v389) {
																v411 = v233
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(12))), 0, 4))) = v387
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v389
																v411 = v387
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
						if v411 < int32(0) {
							v422 = v3
						} else {
							v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
							v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v415 + (v416 - v219)
							v422 = v20 + v219
						}
					}
				}
			}
		}
	}
	m.G0 = v9 + int32(16)
	return v422
}
func F_wolfSSL_X509_load_cert_crl_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	v4 = int32(0)
	if l0 == v4 {
		v37 = v4
		return v37
	} else {
		if l1 == int32(0) {
			v37 = v4
			return v37
		} else {
			if l2 == int32(1) {
				v37 = v4
				return v37
			} else {
				v11 = F_wolfSSL_X509_load_certificate_file(m, l1, l2)
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					if v11 == int32(0) {
						v37 = v4
						return v37
					} else {
						v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v18 = F_wolfSSL_X509_STORE_add_cert(m, v17, v11)
						mBase = m.M
						v19 = m.ExcPending
						if v19 != 0 {
							return int32(0)
						} else {
							v21 = base.B2i32(v18 == int32(1))
							v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 160, 1))))
							if v22 == int32(0) {
								v37 = v21
								return v37
							} else {
								v27 = int32(1)
								v29 = base.AtomicRmwSub32(m, v11+int32(164), int32(0), v27)
								if v29 != v27 {
									v37 = v21
									return v37
								} else {
									F_FreeX509(m, v11)
									mBase = m.M
									v33 = m.ExcPending
									if v33 != 0 {
										return int32(0)
									} else {
										F_wolfSSL_Free(m, v11)
										mBase = m.M
										v35 = m.ExcPending
										if v35 != 0 {
											return int32(0)
										} else {
											v37 = v21
											return v37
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
func F_wolfSSL_X509_set_issuer_name(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	v3 = int32(0)
	if l0 == v3 {
		v41 = v3
		return v41
	} else {
		if l1 == int32(0) {
			v41 = v3
			return v41
		} else {
			v9 = l0 + int32(752)
			F_FreeX509Name(m, v9)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
				if v9 != 0 {
					v18 = int32(0)
					base.MemoryFill(m, l0+int32(760), v18, int32(1280))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1288, 4))) = v15
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l0 + int32(764)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v18
				} else {
				}
				v27 = F_wolfSSL_X509_NAME_copy(m, l1, v9)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					if v27 != int32(1) {
						F_FreeX509Name(m, v9)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							return int32(0)
						}
					} else {
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 355, 1))))
						v37 = v35 | int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 355, 1))) = uint8(v37)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1668, 4))) = l0
						v41 = int32(1)
						return v41
					}
				}
			}
		}
	}
}
func F_wolfSSL_X509_set_notAfter(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v24 int32
	_ = v24
	v3 = int32(0)
	if l0 == v3 {
		v24 = v3
	} else {
		if l1 == int32(0) {
			v24 = v3
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			if base.Ui32(int32(30)) < base.Ui32(v8) {
				v24 = v3
			} else {
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v11
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v13
				base.Simd_p_fx872(m, l1, l0)
				v24 = int32(1)
			}
		}
	}
	return v24
}
func F_wolfSSL_X509_set_serialNumber(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	v3 = int32(0)
	if l0 == v3 {
		v37 = v3
	} else {
		if l1 == int32(0) {
			v37 = v3
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
			if base.Ui32(v10-int32(32)) < base.Ui32(int32(-29)) {
				v37 = v3
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
				if v16 != int32(2) {
					v37 = v3
				} else {
					v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
					if v10-int32(2) != v21 {
						v37 = v3
					} else {
						v24 = l0 + int32(356)
						if v21 != 0 {
							base.MemoryCopy(m, v24, v15+int32(2), v21)
						} else {
						}
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
						v30 = v28 - int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v30
						v33 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v24)), 0, 1))) = uint8(v33)
						v37 = int32(1)
					}
				}
			}
		}
	}
	return v37
}
func F_wolfSSL_X509_signature_print(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v205 int32
	_ = v205
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v366 int32
	_ = v366
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v4
	if l0 == v4 {
		v366 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(48)
	return v366
L2:
	;
	if l1 == int32(0) {
		v366 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v18 == int32(0) {
		v366 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v21 != int32(6) {
		v366 = v4
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v24 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v24
	v27 = v9 + int32(40)
	v29 = v9 + int32(44)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	v31 = int32(0)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v31
	v42 = int32(-132)
	v44 = v39 + v24
	if base.Ui32(v30) < base.Ui32(v44) {
		v205 = v42
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v223 < int32(0) {
		v366 = v4
		goto L1
	} else {
		goto L43
	}
L7:
	;
	v223 = v205
	goto L6
L8:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v39)), 0, 1))))
	v48 = base.I32_extend8_s(v47)
	if int32(0) <= v48 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if base.Ui32(v30) < base.Ui32(v183+v186) {
		v205 = int32(-132)
		goto L7
	} else {
		goto L39
	}
L10:
	;
	v183 = v47
	v186 = v44
	goto L9
L11:
	;
	goto L12
L12:
	;
	v52 = v47 & int32(127)
	if v48 != int32(-128) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v175 = int32(-140)
	if v167 < int32(0) {
		v205 = v175
		goto L7
	} else {
		goto L37
	}
L14:
	;
	v76 = int32(3)
	v77 = v47 & v76
	if base.Ui32(v76) <= base.Ui32(v52-int32(1)) {
		goto L27
	} else {
		goto L28
	}
L15:
	;
	v72 = v39 + int32(2)
	if base.Ui32(v30) < base.Ui32(v72) {
		v205 = v42
		goto L7
	} else {
		goto L25
	}
L16:
	;
	if v52 == int32(1) {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	v66 = v31
	goto L18
L18:
	;
	v67 = v44 + v52
	if base.Ui32(v30) < base.Ui32(v67) {
		v205 = v42
		goto L7
	} else {
		goto L23
	}
L19:
	;
	if base.Ui32(int32(4)) < base.Ui32(v52) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v223 = int32(-140)
	goto L6
L21:
	;
	goto L22
L22:
	;
	v66 = int32(1) << (uint(v52<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L18
L23:
	;
	if v52 != 0 {
		v74 = v66
		v75 = v67
		goto L14
	} else {
		goto L24
	}
L24:
	;
	v167 = int32(0)
	v170 = v44
	v173 = v66
	goto L13
L25:
	;
	v74 = int32(128)
	v75 = v72
	goto L14
L26:
	;
	v167 = v155
	v170 = v75
	v173 = v74
	goto L13
L27:
	;
	v84 = v47 & int32(124)
	v87 = v39 + v84 + int32(1)
	v92 = v84
	goto L30
L28:
	;
	v122 = int32(0)
	v125 = v44
	goto L29
L29:
	;
	v135 = v122
	v136 = v18 + v125
	v137 = v77
	goto L34
L30:
	;
	v101 = v92 - int32(4)
	if v101 != 0 {
		v92 = v101
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v87-int32(4))), 0, 4)))
	v111 = int32(8)
	v115 = int32(base.Ui32((v105^base.I32_rotr(v105, int32(16)))&int32(-16711936))>>(uint(v111)%32)) ^ base.I32_rotr(v105, v111)
	if v77 == int32(0) {
		v155 = v115
		goto L26
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	v122 = v115
	v125 = v87
	goto L29
L34:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	v146 = v143 | v135<<(uint(int32(8))%32)
	v147 = int32(1)
	v150 = v137 - v147
	if v150 != 0 {
		v135 = v146
		v136 = v136 + v147
		v137 = v150
		goto L34
	} else {
		goto L36
	}
L35:
	;
	v155 = v146
	goto L26
L36:
	;
	goto L35
L37:
	;
	if base.Ui32(v167) < base.Ui32(v173) {
		v205 = v175
		goto L7
	} else {
		goto L38
	}
L38:
	;
	v183 = v167
	v186 = v170
	goto L9
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v186
	if v183 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v223 = int32(0)
	goto L6
L41:
	;
	goto L42
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v183
	v205 = v183
	goto L7
L43:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v226 < int32(0) {
		v366 = v4
		goto L1
	} else {
		goto L44
	}
L44:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v229 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v247 = int32(0)
	if v246 <= v247 {
		v366 = v247
		goto L1
	} else {
		goto L52
	}
L46:
	;
	v243 = F_wolfSSL_BIO_write(m, l0, int32(8808720), int32(28))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L49
	} else {
		goto L51
	}
L47:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 268, 4)))
	if v232 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v236 = m.T0[v232].(func(*base.Module, int32, int32) int32)(m, l0, int32(8808720))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	return int32(0)
L50:
	;
	v246 = v236
	goto L45
L51:
	;
	v246 = v243
	goto L45
L52:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v250 <= int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v357 = F_wolfSSL_BIO_puts(m, l0, int32(8953108))
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L49
	} else {
		goto L79
	}
L54:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 4, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+v255)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v257
	v267 = F_snprintf(m, v9+int32(36), int32(4), int32(8721666), v9+int32(16))
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L49
	} else {
		goto L55
	}
L55:
	;
	if int32(3) < v267 {
		v366 = v247
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v271 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v292 <= int32(0) {
		v366 = v247
		goto L1
	} else {
		goto L64
	}
L58:
	;
	v284 = F_strlen(m, v9+int32(36))
	mBase = m.M
	if v284 <= int32(0) {
		v366 = v247
		goto L1
	} else {
		goto L62
	}
L59:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 268, 4)))
	if v274 == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v279 = m.T0[v274].(func(*base.Module, int32, int32) int32)(m, l0, v9+int32(36))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L49
	} else {
		goto L61
	}
L61:
	;
	v292 = v279
	goto L57
L62:
	;
	v289 = F_wolfSSL_BIO_write(m, l0, v9+int32(36), v284)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L49
	} else {
		goto L63
	}
L63:
	;
	v292 = v289
	goto L57
L64:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v295 < int32(2) {
		goto L53
	} else {
		goto L65
	}
L65:
	;
	v302 = int32(1)
	goto L66
L66:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 4, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v307+v302)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(58)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v310
	v318 = F_snprintf(m, v9+int32(36), int32(4), int32(8721666), v9)
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L49
	} else {
		goto L68
	}
L67:
	;
	goto L53
L68:
	;
	if int32(3) < v318 {
		v366 = v247
		goto L1
	} else {
		goto L69
	}
L69:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v322 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	if v343 <= int32(0) {
		v366 = v247
		goto L1
	} else {
		goto L77
	}
L71:
	;
	v335 = F_strlen(m, v9+int32(36))
	mBase = m.M
	if v335 <= int32(0) {
		v366 = v247
		goto L1
	} else {
		goto L75
	}
L72:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 268, 4)))
	if v325 == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v330 = m.T0[v325].(func(*base.Module, int32, int32) int32)(m, l0, v9+int32(36))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L49
	} else {
		goto L74
	}
L74:
	;
	v343 = v330
	goto L70
L75:
	;
	v340 = F_wolfSSL_BIO_write(m, l0, v9+int32(36), v335)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L49
	} else {
		goto L76
	}
L76:
	;
	v343 = v340
	goto L70
L77:
	;
	v347 = v302 + int32(1)
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v347 < v348 {
		v302 = v347
		goto L66
	} else {
		goto L78
	}
L78:
	;
	goto L67
L79:
	;
	v366 = base.B2i32(int32(0) < v357)
	goto L1
}
