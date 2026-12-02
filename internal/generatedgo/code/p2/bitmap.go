package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_bitmap_copy(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v107 int64
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v128 int64
	_ = v128
	var v129 int64
	_ = v129
	var v130 int64
	_ = v130
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v138 int64
	_ = v138
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v17 = int32(63)
	v19 = int32(6)
	v20 = int32(base.Ui32(v16+v17) >> (uint(v19) % 32))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v25 = int32(base.Ui32(v21+v17) >> (uint(v19) % 32))
	v27 = v25 - int32(1)
	if base.Ui32(v20) < base.Ui32(v27) {
		v29 = v20
	} else {
		v29 = v27
	}
	if v29 == int32(0) {
		v116 = v14
		v119 = v15
	} else {
		v36 = v14 + v29<<(uint(int32(3))%32)
		v38 = v14 + int32(8)
		if base.Ui32(v38) < base.Ui32(v36) {
			v40 = v36
		} else {
			v40 = v38
		}
		v41 = v14 ^ int32(-1) + v40
		if base.Ui32(v41) < base.Ui32(int32(40)) {
			v83 = v14
			v86 = v15
			v96 = v83
			v99 = v86
			for {
				v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8))) = v107
				v109 = int32(8)
				v110 = v99 + v109
				v112 = v96 + v109
				if base.Ui32(v112) < base.Ui32(v36) {
					v96 = v112
					v99 = v110
					continue
				} else {
					break
				}
				break
			}
			v116 = v112
			v119 = v110
		} else {
			if base.Ui32(int32(-16)) < base.Ui32(v15-v14) {
				v83 = v14
				v86 = v15
				v96 = v83
				v99 = v86
				for {
					v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8))) = v107
					v109 = int32(8)
					v110 = v99 + v109
					v112 = v96 + v109
					if base.Ui32(v112) < base.Ui32(v36) {
						v96 = v112
						v99 = v110
						continue
					} else {
						break
					}
					break
				}
				v116 = v112
				v119 = v110
			} else {
				v47 = int32(3)
				v50 = int32(base.Ui32(v41)>>(uint(v47)%32)) + int32(1)
				v52 = v50 & int32(1073741822)
				v54 = v52 << (uint(v47) % 32)
				v55 = v15 + v54
				v56 = v54 + v14
				v60 = v14
				v61 = v15
				v66 = v52
				for {
					v70 = int32(0)
					base.Simd_p_fx0(m, v61, v60)
					v74 = int32(16)
					v79 = v66 - int32(2)
					if v79 != 0 {
						v60 = v60 + v74
						v61 = v61 + v74
						v66 = v79
						continue
					} else {
						break
					}
					break
				}
				if v52 == v50 {
					v116 = v56
					v119 = v55
				} else {
					v83 = v56
					v86 = v55
					v96 = v83
					v99 = v86
					for {
						v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 8))) = v107
						v109 = int32(8)
						v110 = v99 + v109
						v112 = v96 + v109
						if base.Ui32(v112) < base.Ui32(v36) {
							v96 = v112
							v99 = v110
							continue
						} else {
							break
						}
						break
					}
					v116 = v112
					v119 = v110
				}
			}
		}
	}
	if base.Ui32(v25) <= base.Ui32(v20) {
		v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
		v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 8)))
		v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 8))) = v128&(v129^v130) ^ v129
	} else {
	}
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8)))
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8))) = v137 & (v138 ^ int64(-1))
	return
}
func F_bitmap_union(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v79, v79__h uint64
	_, _ = v79, v79__h
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v130 int64
	_ = v130
	var v131 int64
	_ = v131
	var v134 int32
	_ = v134
	var v137 int64
	_ = v137
	var v142 int64
	_ = v142
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v14 = int32(63)
	v16 = int32(6)
	v17 = int32(base.Ui32(v13+v14) >> (uint(v16) % 32))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v22 = int32(base.Ui32(v18+v14) >> (uint(v16) % 32))
	if base.Ui32(v17) < base.Ui32(v22) {
		v24 = v17
	} else {
		v24 = v22
	}
	if base.Ui32(v24) < base.Ui32(int32(2)) {
		v120 = v12
		v121 = v11
	} else {
		v28 = v11 ^ int32(-1)
		v31 = v11 + v24<<(uint(int32(3))%32)
		v32 = int32(8)
		v33 = v31 - v32
		v35 = v11 + v32
		if base.Ui32(v35) < base.Ui32(v33) {
			v37 = v33
		} else {
			v37 = v35
		}
		v38 = v28 + v37
		if base.Ui32(v38) < base.Ui32(int32(152)) {
			v91 = v12
			v92 = v11
			v101 = v91
			v102 = v92
			for {
				v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
				v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8))) = v111 | v112
				v115 = int32(8)
				v116 = v101 + v115
				v118 = v102 + v115
				if base.Ui32(v118) < base.Ui32(v33) {
					v101 = v116
					v102 = v118
					continue
				} else {
					break
				}
				break
			}
			v120 = v116
			v121 = v118
		} else {
			v42 = v31 - int32(8)
			if base.Ui32(v35) < base.Ui32(v42) {
				v44 = v42
			} else {
				v44 = v35
			}
			v49 = (v44+v28)&int32(-8) + int32(8)
			if base.B2i32(base.Ui32(v11) < base.Ui32(v12+v49))&base.B2i32(base.Ui32(v12) < base.Ui32(v49+v11)) != 0 {
				v91 = v12
				v92 = v11
				v101 = v91
				v102 = v92
				for {
					v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
					v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8))) = v111 | v112
					v115 = int32(8)
					v116 = v101 + v115
					v118 = v102 + v115
					if base.Ui32(v118) < base.Ui32(v33) {
						v101 = v116
						v102 = v118
						continue
					} else {
						break
					}
					break
				}
				v120 = v116
				v121 = v118
			} else {
				v55 = int32(3)
				v58 = int32(base.Ui32(v38)>>(uint(v55)%32)) + int32(1)
				v60 = v58 & int32(1073741822)
				v62 = v60 << (uint(v55) % 32)
				v63 = v12 + v62
				v64 = v62 + v11
				v67 = v11
				v68 = v12
				v69 = v60
				for {
					v75 = int32(0)
					base.Simd_p_fx108(m, v67, v68)
					v82 = int32(16)
					v87 = v69 - int32(2)
					if v87 != 0 {
						v67 = v67 + v82
						v68 = v68 + v82
						v69 = v87
						continue
					} else {
						break
					}
					break
				}
				if v60 == v58 {
					v120 = v63
					v121 = v64
				} else {
					v91 = v63
					v92 = v64
					v101 = v91
					v102 = v92
					for {
						v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
						v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8))) = v111 | v112
						v115 = int32(8)
						v116 = v101 + v115
						v118 = v102 + v115
						if base.Ui32(v118) < base.Ui32(v33) {
							v101 = v116
							v102 = v118
							continue
						} else {
							break
						}
						break
					}
					v120 = v116
					v121 = v118
				}
			}
		}
	}
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 8)))
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8)))
	if base.Ui32(v13) < base.Ui32(v18) {
		v134 = v13
	} else {
		v134 = v18
	}
	v137 = int64(-1)
	if v134&int32(63) != 0 {
		v142 = int64(-1)<<(uint(base.I64_extend_i32_u(v134))%64) ^ v137
	} else {
		v142 = v137
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 8))) = v130 | v131&v142
	return
}
