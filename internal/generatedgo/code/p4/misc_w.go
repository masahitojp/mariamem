package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___wasilibc_futex_wake_wasix(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v3 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))) = uint8(v3)
	if l1 != int32(2147483647) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v6 + int32(16)
	return
L2:
	;
	v18 = l1
	goto L7
L3:
	;
	if l1 <= int32(0) {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v16 = m.Wasix_32v1.Futex_wake_all(m, l0, v6+int32(15))
	mBase = m.M
	goto L1
L6:
	;
	goto L2
L7:
	;
	v22 = m.Wasix_32v1.Futex_wake(m, l0, v6+int32(15))
	mBase = m.M
	if v22&int32(65535) == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L1
L9:
	;
	v28 = v18 - int32(1)
	if v28 != 0 {
		v18 = v28
		goto L7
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
	goto L11
}
func F___wasilibc_nocwd_fstatat(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v54 int64
	_ = v54
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v58 int64
	_ = v58
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v64 int64
	_ = v64
	var v68 int64
	_ = v68
	var v72 int64
	_ = v72
	var v76 int64
	_ = v76
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	v17 = int32(-1)
	v22 = F___wasi_path_filestat_get(m, l0, (l3^v17)&int32(1), l1, v15)
	mBase = m.M
	if v22 != 0 {
		v23 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v22
		v106 = v17
	} else {
		v25 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8))) = v25
		v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v27
		v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8))) = v29
		v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v31
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 8))) = v25
		v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 8))) = v35
		v37 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4))) = v37
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4))) = v37
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(32))), 0, 8))) = v25
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(40))), 0, 8))) = v25
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2-int32(-64))), 0, 8))) = v25
		v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 8)))
		v55 = int64(1000000000)
		v56 = base.I64_div_u_s(v54, v55)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 8))) = v56
		v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 8)))
		v60 = base.I64_div_u_s(v58, v55)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 8))) = v60
		v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 8)))
		v64 = base.I64_div_u_s(v62, v55)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 8))) = v64
		v68 = v62 - v64*v55
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4))) = uint32(v68)
		v72 = v58 - v60*v55
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4))) = uint32(v72)
		v76 = v54 - v56*v55
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4))) = uint32(v76)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(140))), 0, 4))) = v37
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(132))), 0, 8))) = v25
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(124))), 0, 8))) = v25
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 8))) = v25
		v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 1))))
		v96 = (v92 - int32(1)) & int32(255)
		if base.Ui32(int32(8)) < base.Ui32(v96) {
			v106 = v37
		} else {
			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96<<(uint(int32(2))%32))), 8952720, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(24))), 0, 4))) = v103
			v106 = v37
		}
	}
	m.G0 = v15 - int32(-64)
	return v106
}
func F___wasilibc_nocwd_openat_nomode(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v40 int64
	_ = v40
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int64
	_ = v59
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v21 = int32(base.Ui32(l2&int32(503316480)-int32(33554432)) >> (uint(int32(25)) % 32))
	if base.Ui32(v21) <= base.Ui32(int32(9)) {
		v25 = int32(1) << (uint(v21) % 32)
		if v25&int32(642) != 0 {
			if l2&int32(67108864) != 0 {
				v40 = int64(-4194626)
			} else {
				v40 = int64(-4211012)
			}
			if l2&int32(268435456) != 0 {
				v45 = v40 | int64(4194625)
			} else {
				v45 = v40
			}
			v47 = v45
			v50 = F___wasi_fd_fdstat_get(m, l0, v14+int32(8))
			mBase = m.M
			if v50 != 0 {
				v51 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v50
				v81 = int32(-1)
			} else {
				v54 = int32(-1)
				v57 = int32(4095)
				v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8)))
				v73 = F_strlen(m, l1)
				mBase = m.M
				v74 = m.Wasix_32v1.Path_open2(m, l0, int32(base.Ui32(l2^v54)>>(uint(int32(24))%32))&int32(1), l1, v73, int32(base.Ui32(l2)>>(uint(int32(12))%32))&v57, v47&v59, v59, l2&v57, int32(base.Ui32(l2)>>(uint(int32(30))%32)), v14+int32(4))
				mBase = m.M
				v76 = v74 & int32(65535)
				if v76 != 0 {
					v77 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v76
					v81 = v54
				} else {
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
					v81 = v79
				}
			}
		} else {
			if v25&int32(9) != 0 {
				v47 = int64(-4211012)
				v50 = F___wasi_fd_fdstat_get(m, l0, v14+int32(8))
				mBase = m.M
				if v50 != 0 {
					v51 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v50
					v81 = int32(-1)
				} else {
					v54 = int32(-1)
					v57 = int32(4095)
					v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8)))
					v73 = F_strlen(m, l1)
					mBase = m.M
					v74 = m.Wasix_32v1.Path_open2(m, l0, int32(base.Ui32(l2^v54)>>(uint(int32(24))%32))&int32(1), l1, v73, int32(base.Ui32(l2)>>(uint(int32(12))%32))&v57, v47&v59, v59, l2&v57, int32(base.Ui32(l2)>>(uint(int32(30))%32)), v14+int32(4))
					mBase = m.M
					v76 = v74 & int32(65535)
					if v76 != 0 {
						v77 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v76
						v81 = v54
					} else {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
						v81 = v79
					}
				}
			} else {
				v32 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(28)
				v81 = int32(-1)
			}
		}
	} else {
		v32 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = int32(28)
		v81 = int32(-1)
	}
	m.G0 = v14 + int32(32)
	return v81
}
func F_week_num(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	v5 = int32(53)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v10 = int32(7)
	v11 = base.I32_rem_u_s(v7+int32(6), v10)
	v16 = base.I32_div_u_s(v6-v11+v10, v10)
	v17 = v7 - v6
	v21 = base.I32_rem_u_s(v17+int32(369), v10)
	v24 = v16 + base.B2i32(base.Ui32(v21) < base.Ui32(int32(3)))
	if v24 != v5 {
		if v24 != 0 {
			v80 = v24
			return v80
		} else {
			v27 = int32(52)
			v31 = base.I32_rem_u_s(v17+int32(6), int32(7))
			switch v31 - int32(4) {
			case 0:
				return int32(53)
			case 1:
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v36 = base.I32_rem_s(v34, int32(400))
				if v36&int32(3) != int32(1) {
					v80 = v27
					return v80
				} else {
					v44 = (v36 + int32(1899)) & int32(65535)
					v46 = base.I32_rem_u_s(v44, int32(400))
					v48 = base.I32_rem_u_s(v44, int32(100))
					if v48 != 0 {
						return int32(53)
					} else {
						if v46 != 0 {
							v80 = v27
							return v80
						} else {
							return int32(53)
						}
					}
				}
			default:
				v80 = v27
				return v80
			}
		}
	} else {
		v56 = base.I32_rem_u_s(v17+int32(371), int32(7))
		switch v56 - int32(3) {
		case 0:
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if int32(2147481747) < v59 {
				v64 = v59 - int32(2000)
			} else {
				v64 = v59
			}
			if v64&int32(3) != 0 {
				v80 = int32(1)
			} else {
				v68 = v64 + int32(1900)
				v70 = base.I32_rem_s(v68, int32(400))
				v72 = base.I32_rem_s(v68, int32(100))
				if v72 != 0 {
					v80 = v5
				} else {
					if v70 == int32(0) {
						v80 = v5
					} else {
						v80 = int32(1)
					}
				}
			}
		case 1:
			v80 = v5
		default:
			v80 = int32(1)
		}
		return v80
	}
}
func F_wolfTLS_server_method_ex(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	v8 = F_wolfSSL_Malloc(m, int32(4))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 != 0 {
			v12 = int32(1027)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 2))) = uint16(v12)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 2))) = uint16(v12)
			v18 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v18)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(12))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v20)
			v22 = int32(256)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 2))) = uint16(v22)
		} else {
		}
		m.G0 = v5 + int32(16)
		return v8
	}
}
func F_wqueue_link_into_queue(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v4 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4))) = l1 + int32(84)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
		return
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 84, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4))) = v13
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 84, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 4))) = l1 + int32(84)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 84, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))) = v19
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 84, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
		return
	}
}
func F_write_rest_of_head(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v44 int32
	_ = v44
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int64
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v133 int64
	_ = v133
	var v136 int64
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	var v157 int64
	_ = v157
	var v171 int32
	_ = v171
	var v182 int32
	_ = v182
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int64
	_ = v230
	var v233 int64
	_ = v233
	var v236 int64
	_ = v236
	var v244 int32
	_ = v244
	var v247 int64
	_ = v247
	var v261 int32
	_ = v261
	var v276 int32
	_ = v276
	var v284 int64
	_ = v284
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v314 int64
	_ = v314
	var v316 int32
	_ = v316
	var v321 int64
	_ = v321
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v355 int64
	_ = v355
	var v358 int64
	_ = v358
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v421 int32
	_ = v421
	var v422 int64
	_ = v422
	var v423 int32
	_ = v423
	var v424 int64
	_ = v424
	var v430 int64
	_ = v430
	var v432 int64
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v448 int32
	_ = v448
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	if l1 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1464, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2128, 4)))
	v18 = v14 - v15 - int32(12)
	v19 = base.I32_div_u_s(l2, v18)
	v21 = l2 - v19*v18
	v26 = base.B2i32(base.Ui32(int32(base.Ui32(v14*int32(3))>>(uint(int32(2))%32))) <= base.Ui32(v21))
	if base.Ui32(int32(base.Ui32(v14*int32(3))>>(uint(int32(2))%32))) <= base.Ui32(v21) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v448 = l2
	goto L3
L3:
	;
	if v448 != 0 {
		goto L89
	} else {
		goto L90
	}
L4:
	;
	v27 = int32(0)
	goto L6
L5:
	;
	v27 = v21
	goto L6
L6:
	;
	v28 = v26 + v19
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
	v31 = v29 + int32(24)
	v33 = v13 + int32(1824)
	goto L8
L7:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
	v442 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 68, 1))) = uint8(v442)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 56, 4))) = v442
	v448 = v27
	goto L3
L8:
	;
	v44 = int32(0)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 28, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
	v64 = base.I32_rem_u_s(v62, int32(6))
	v65 = v62 - v64
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 208, 4)))
	if base.Ui32(v66) <= base.Ui32(v65) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	return int32(1)
L10:
	;
	if v421 != 0 {
		goto L7
	} else {
		goto L80
	}
L11:
	;
	v421 = int32(0)
	goto L10
L12:
	;
	goto L13
L13:
	;
	v69 = v66 + v60
	v70 = v61 + v60
	goto L14
L14:
	;
	goto L16
L16:
	;
	goto L17
L17:
	;
	goto L19
L19:
	;
	v84 = v65 + v60
	v86 = v44
	v88 = int32(-1)
	v90 = v44
	v95 = v28
	v97 = int64(0)
	goto L20
L20:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(4))), 0, 2))))
	if v98|v101 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	if v303 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L22:
	;
	v316 = v298 + int32(6)
	if base.Ui32(v316) < base.Ui32(v69) {
		v84 = v316
		v86 = v303
		v88 = v305
		v90 = v307
		v95 = v312
		v97 = v314
		goto L20
	} else {
		goto L55
	}
L23:
	;
	v298 = v84
	v303 = v86
	v305 = v88
	v307 = v90
	v312 = v95
	v314 = v97
	goto L22
L24:
	;
	goto L25
L25:
	;
	v108 = int32(0)
	goto L28
L26:
	;
	v225 = int32(0)
	if v84 == v60 {
		goto L41
	} else {
		goto L42
	}
L27:
	;
	v201 = base.I32_div_u_s(v69-v84, int32(6))
	v203 = v201 << (uint(int32(4)) % 32)
	if base.Ui32(v203) < base.Ui32(v88) {
		v208 = v69
		v210 = v203
		goto L26
	} else {
		goto L39
	}
L28:
	;
	v124 = v108 + v84
	v126 = v124 + int32(6)
	if base.Ui32(v70) <= base.Ui32(v126) {
		goto L27
	} else {
		goto L30
	}
L29:
	;
	v139 = v129 + v84
	v141 = base.I32_div_u_s(v129, int32(6))
	v143 = v141 << (uint(int32(4)) % 32)
	if base.Ui32(v88) <= base.Ui32(v143) {
		v298 = v139
		v303 = v86
		v305 = v88
		v307 = v90
		v312 = v95
		v314 = v97
		goto L22
	} else {
		goto L32
	}
L30:
	;
	v129 = v108 + int32(6)
	v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))))
	v133 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(10))), 0, 2))))
	v136 = v130 | v133<<(uint(int64(32))%64)
	if v136 == int64(0) {
		v108 = v129
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	v145 = int32(0)
	if v130&int64(7) == int64(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v154 = v145
	v157 = v136
	goto L36
L34:
	;
	v182 = v145
	goto L35
L35:
	;
	v208 = v139
	v210 = v182 + v143
	goto L26
L36:
	;
	v171 = v154 + int32(1)
	if v157&int64(56) == int64(0) {
		v154 = v171
		v157 = int64(base.Ui64(v157) >> (uint(int64(3)) % 64))
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v182 = v171
	goto L35
L38:
	;
	goto L37
L39:
	;
	v298 = v69
	v303 = v86
	v305 = v88
	v307 = v90
	v312 = v95
	v314 = v97
	goto L22
L40:
	;
	if base.Ui32(v276) < base.Ui32(v95) {
		v298 = v208
		v303 = v86
		v305 = v88
		v307 = v90
		v312 = v95
		v314 = v97
		goto L22
	} else {
		goto L50
	}
L41:
	;
	v276 = v210
	v284 = int64(0)
	v285 = v60
	v289 = v225
	goto L40
L42:
	;
	goto L43
L43:
	;
	v229 = v84 - int32(6)
	v230 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4))))
	v233 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84-int32(2))), 0, 2))))
	v236 = v230 | v233<<(uint(int64(32))%64)
	if base.Ui64(int64(8191)) < base.Ui64(v233) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v276 = v210
	v284 = v236
	v285 = v84
	v289 = v225
	goto L40
L45:
	;
	goto L46
L46:
	;
	v244 = int32(0)
	v247 = v236
	goto L47
L47:
	;
	v261 = v244 - int32(1)
	if v247&int64(30786325577728) == int64(0) {
		v244 = v261
		v247 = v247 << (uint(int64(3)) % 64)
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v276 = v210 - v261
	v284 = v236
	v285 = v229
	v289 = v261 + int32(16)
	goto L40
L49:
	;
	goto L48
L50:
	;
	if base.Ui32(v88) < base.Ui32(v276) {
		v298 = v208
		v303 = v86
		v305 = v88
		v307 = v90
		v312 = v95
		v314 = v97
		goto L22
	} else {
		goto L51
	}
L51:
	;
	if base.Ui32(v276) < base.Ui32(v28) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v294 = v276
	goto L54
L53:
	;
	v294 = v28
	goto L54
L54:
	;
	v298 = v208
	v303 = v285
	v305 = v276
	v307 = v289
	v312 = v294
	v314 = v284
	goto L22
L55:
	;
	goto L21
L56:
	;
	v421 = int32(0)
	goto L10
L57:
	;
	goto L58
L58:
	;
	v321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 8))) = int64(0)
	if base.Ui32(v305) < base.Ui32(v28) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v325 = v305
	goto L61
L60:
	;
	v325 = v28
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4))) = v325
	v327 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 20, 2))) = uint16(v327)
	v330 = int32(3)
	v333 = base.I32_div_u_s((v303-v60)<<(uint(v330)%32), v330)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8))) = v321 + base.I64_extend_i32_u(v333+v307) + int64(1)
	if v307 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v398 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 1))) = uint8(v398)
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	v421 = v400
	goto L10
L63:
	;
	v342 = int32(16) - v307
	if base.Ui32(v325) < base.Ui32(v342) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v368 = v325
	v370 = v303
	goto L65
L65:
	;
	v371 = int32(3)
	v372 = v368 * v371
	v374 = int32(base.Ui32(v372) >> (uint(v371) % 32))
	if v374 != 0 {
		goto L73
	} else {
		goto L74
	}
L66:
	;
	v344 = v325
	goto L68
L67:
	;
	v344 = v342
	goto L68
L68:
	;
	v345 = int32(3)
	v355 = (int64(-1)<<(uint(base.I64_extend_i32_u(v344*v345))%64)^int64(-1))<<(uint(base.I64_extend_i32_u(v307*v345))%64) | v314
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4))) = uint32(v355)
	v358 = int64(base.Ui64(v355) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 2))) = uint16(v358)
	if base.Ui32(v325) <= base.Ui32(v342) {
		goto L62
	} else {
		goto L69
	}
L69:
	;
	v361 = v325 - v342
	if base.Ui32(v361) <= base.Ui32(v325) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v364 = v361
	goto L72
L71:
	;
	v364 = int32(0)
	goto L72
L72:
	;
	v368 = v364
	v370 = v303 + int32(6)
	goto L65
L73:
	;
	base.MemoryFill(m, v370, int32(255), v374)
	goto L75
L74:
	;
	goto L75
L75:
	;
	v377 = v374 + v370
	v379 = v372 & int32(7)
	if v379 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))))
	v381 = int32(-1)
	v385 = v380 | (v381<<(uint(v379)%32) ^ v381)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 1))) = uint8(v385)
	v389 = v377 + int32(1)
	goto L78
L77:
	;
	v389 = v377
	goto L78
L78:
	;
	if base.Ui32(v389) <= base.Ui32(v70) {
		goto L62
	} else {
		goto L79
	}
L79:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 28, 4))) = v389 - v391
	goto L62
L80:
	;
	v422 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1832, 8)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v424 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 208, 8)))
	if v424 == int64(-1) {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v433 = F__ma_change_bitmap_page(m, l0, v33, v432)
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L85
	} else {
		goto L86
	}
L82:
	;
	v430 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2048, 4))))
	v432 = v422 + v430
	goto L81
L83:
	;
	if v424 == v422 {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 208, 8))) = int64(-1)
	v432 = v424
	goto L81
L85:
	;
	return int32(0)
L86:
	;
	if v433 == int32(0) {
		goto L8
	} else {
		goto L87
	}
L87:
	;
	goto L9
L88:
	;
	return int32(0)
L89:
	;
	v456 = F_find_tail(m, l0, v448, int32(3))
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L85
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
	v463 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 92, 1))) = uint8(v463)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 80, 4))) = v463
	goto L88
L92:
	;
	if v456 == int32(0) {
		goto L88
	} else {
		goto L93
	}
L93:
	;
	return int32(1)
}
func F_wt_resource_destroy(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v118 int32
	_ = v118
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16001360, 0, 4)))
	v4 = l0 + v3
	v6 = v4 + int32(24)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if v9 == int32(0) {
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		if v12 == int32(0) {
		} else {
			v16 = v4 + int32(36)
			for {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v24 = base.AtomicRmwCmpxchg32(m, v16, int32(0), v20, v20|int32(-2147483648))
				if v20 != v24 {
					continue
				} else {
					break
				}
				break
			}
			v27 = v4 + int32(32)
			for {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v35 = base.AtomicRmwCmpxchg32(m, v27, int32(0), v31, v31+int32(1))
				if v31 != v35 {
					continue
				} else {
					break
				}
				break
			}
			v37 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v27, v37)
			mBase = m.M
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
			if v39&v37 == int32(0) {
			} else {
				v45 = v39
				for {
					F___wait(m, v16, int32(0), v45)
					mBase = m.M
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
					if v49&int32(2147483647) != 0 {
						v45 = v49
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(72))), 0, 4)))
	v65 = v4 + int32(100)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v68 == int32(0) {
	} else {
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
		if v71 == int32(0) {
		} else {
			v75 = v4 + int32(112)
			for {
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
				v83 = base.AtomicRmwCmpxchg32(m, v75, int32(0), v79, v79|int32(-2147483648))
				if v79 != v83 {
					continue
				} else {
					break
				}
				break
			}
			v86 = v4 + int32(108)
			for {
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
				v94 = base.AtomicRmwCmpxchg32(m, v86, int32(0), v90, v90+int32(1))
				if v90 != v94 {
					continue
				} else {
					break
				}
				break
			}
			v96 = int32(2147483647)
			F___wasilibc_futex_wake_wasix(m, v86, v96)
			mBase = m.M
			v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
			if v98&v96 == int32(0) {
			} else {
				v104 = v98
				for {
					F___wait(m, v75, int32(0), v104)
					mBase = m.M
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					if v108&int32(2147483647) != 0 {
						v104 = v108
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	F_delete_dynamic(m, v4+int32(152))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		return
	} else {
		return
	}
}
