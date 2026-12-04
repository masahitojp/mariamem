package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21Field_blob_compressed14make_new_fieldEP11st_mem_rootP5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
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
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v91 int64
	_ = v91
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v110 int32
	_ = v110
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	v5, v5__h = 0x0, 0x0
	v12 = m.G0
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 552, 4)))
	if v14 != int32(3) {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 332, 4)))
		v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			v36 = F_memdup_root(m, l1, l0, v34)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				if v36 == int32(0) {
					return int32(0)
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 484, 4)))
					v44 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 116, 4))) = v44
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = l2
					v47, v47__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v36, int32(48), v47, v47__h)
					base.Simd_p_v128_store(m, v36, int32(72), v5, v5__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 1))) = uint8(v44)
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 4)))
					if v43 != 0 {
						v57 = int32(2544)
					} else {
						v57 = int32(2545)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 4))) = v54 & v57
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 196, 4)))
					m.T0[v61].(func(*base.Module, int32))(m, v36)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						v64 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 89, 1))) = uint8(v64)
						return v36
					}
				}
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 348, 4)))
		if v17 != 0 {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 332, 4)))
			v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v36 = F_memdup_root(m, l1, l0, v34)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					if v36 == int32(0) {
						return int32(0)
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 484, 4)))
						v44 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 116, 4))) = v44
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = l2
						v47, v47__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v36, int32(48), v47, v47__h)
						base.Simd_p_v128_store(m, v36, int32(72), v5, v5__h)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 1))) = uint8(v44)
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 4)))
						if v43 != 0 {
							v57 = int32(2544)
						} else {
							v57 = int32(2545)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 4))) = v54 & v57
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 196, 4)))
						m.T0[v61].(func(*base.Module, int32))(m, v36)
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							return int32(0)
						} else {
							v64 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 89, 1))) = uint8(v64)
							return v36
						}
					}
				}
			}
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 356, 4)))
			if v18 == int32(0) {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 332, 4)))
				v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v36 = F_memdup_root(m, l1, l0, v34)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						if v36 == int32(0) {
							return int32(0)
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 484, 4)))
							v44 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 116, 4))) = v44
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = l2
							v47, v47__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v36, int32(48), v47, v47__h)
							base.Simd_p_v128_store(m, v36, int32(72), v5, v5__h)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 88, 1))) = uint8(v44)
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 4)))
							if v43 != 0 {
								v57 = int32(2544)
							} else {
								v57 = int32(2545)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 4))) = v54 & v57
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 196, 4)))
							m.T0[v61].(func(*base.Module, int32))(m, v36)
							mBase = m.M
							v63 = m.ExcPending
							if v63 != 0 {
								return int32(0)
							} else {
								v64 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 89, 1))) = uint8(v64)
								return v36
							}
						}
					}
				}
			} else {
				v22 = F_alloc_root(m, l1, int32(200))
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					m.ExcPending = 0
					m.G0 = v12
					F__ZSt9terminatev(m)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v22 == int32(0) {
						return int32(0)
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
						v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
						v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 13, 1))))
						if v79&int32(16) != 0 {
							v82 = int32(223)
						} else {
							v82 = int32(255)
						}
						v83 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v83
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v75
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v74
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16040584)
						v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 8))) = v91
						v93, v93__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v22, int32(40), v93, v93__h)
						base.Simd_p_v128_store(m, v22, int32(56), v5, v5__h)
						base.Simd_p_v128_store(m, v22, int32(72), v5, v5__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 2))) = uint16(v83)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 103, 1))) = uint8(v83)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 102, 1))) = uint8(v73)
						base.Simd_p_v128_store(m, v22, int32(116), v5, v5__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4))) = v83
						v110 = base.B2i32(v75 == v83)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4))) = v110
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 4))) = v83
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 104, 8))) = int64(4607182418800017408)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 100, 2))) = uint16(v83)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4))) = v83
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4))) = int32(8953159)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16041176)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 136, 4))) = v76
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 140, 4))) = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 144, 4))) = v82
						v129 = int32(4)
						if base.Ui32(v129) <= base.Ui32(v72) {
							v132 = v129
						} else {
							v132 = v72
						}
						v133 = int32(3)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 92, 4))) = base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v132<<(uint(v133)%32)))%64)) ^ int32(-1)
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 4)))
						v142 = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 152, 4))) = v142
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 148, 4))) = v72
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(16041772)
						base.Simd_p_v128_store(m, v22, int32(156), v5, v5__h)
						v149 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 172, 2))) = uint16(v149)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 176, 4))) = v142
						base.Simd_p_v128_store(m, v22, int32(180), v5, v5__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 196, 2))) = uint16(v149)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4))) = v141<<(uint(v133)%32)&int32(128) | v110 | int32(16)
						v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 608, 4)))
						v166 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 608, 4))) = v165 + v166
						v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = l2 + int32(168)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v169
						v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 92, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 92, 4))) = v175 - v166
						return v22
					}
				}
			}
		}
	}
}
func F__ZN21Field_blob_compressed7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v9)), 0, 4)))
	switch v9 - int32(1) {
	case 0:
		v14 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
		v25 = v14
	case 1:
		v15 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
		v25 = v15
	case 2:
		v16 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
		v19 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(2))), 0, 1))))
		v25 = v16 | v19<<(uint(int64(16))%64)
	case 3:
		v23 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))))
		v25 = v23
	default:
		v25 = int64(0)
	case 7:
		v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8)))
		v25 = v24
	}
	v27 = F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj(m, l0, l1, l2, v11, base.I32_wrap_i64(v25))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		return v27
	}
}
func F__ZN21Field_blob_compressed8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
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
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 float64
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v117 float64
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	v9 = m.G0
	v11 = v9 - int32(80)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
		v19 = v14
	} else {
		v15 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
		v19 = v18
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = int32(18521900)
	v22, v22__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v11, int32(56), v22, v22__h)
	v25 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 2))) = uint16(v25)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v28)), 0, 4)))
	switch v28 - int32(1) {
	case 0:
		v33 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
		v44 = v33
	case 1:
		v34 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
		v44 = v34
	case 2:
		v35 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
		v38 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(2))), 0, 1))))
		v44 = v35 | v38<<(uint(int64(16))%64)
	case 3:
		v42 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))))
		v44 = v42
	default:
		v44 = int64(0)
	case 7:
		v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8)))
		v44 = v43
	}
	v46 = v11 + int32(52)
	v50 = F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj(m, l0, v46, v46, v30, base.I32_wrap_i64(v44))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		v96 = int32(m.ExcTag)
		v97 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v11
		v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
		if v100 == int32(1) {
			v103 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))) = uint8(v103)
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
			F_my_free(m, v105)
			mBase = m.M
			v107 = m.ExcPending
			if v107 != 0 {
				m.ExcPending = 0
				m.G0 = v11
				F__ZSt9terminatev(m)
				mBase = m.M
				v115 = m.ExcPending
				if v115 != 0 {
					return float64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v96)
					m.ExcVals[0] = uint64(v97)
					m.ExcPending = 1
				}
				return float64(0)
			}
		} else {
			{
				m.ExcTag = uint32(v96)
				m.ExcVals[0] = uint64(v97)
				m.ExcPending = 1
			}
			return float64(0)
		}
	} else {
		v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10447, 1))))
		v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
		v57 = v11 + int32(16)
		v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 104, 4)))
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 72, 4)))
		v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v53, v54, v55, v57, v57|int32(4))
		mBase = m.M
		v65 = m.ExcPending
		if v65 != 0 {
			v96 = int32(m.ExcTag)
			v97 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v11
			v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
			if v100 == int32(1) {
				v103 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))) = uint8(v103)
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
				F_my_free(m, v105)
				mBase = m.M
				v107 = m.ExcPending
				if v107 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v115 = m.ExcPending
					if v115 != 0 {
						return float64(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v96)
						m.ExcVals[0] = uint64(v97)
						m.ExcPending = 1
					}
					return float64(0)
				}
			} else {
				{
					m.ExcTag = uint32(v96)
					m.ExcVals[0] = uint64(v97)
					m.ExcPending = 1
				}
				return float64(0)
			}
		} else {
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8))) = v64
			v67 = int32(8780385)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
			v74 = base.B2i32(v54 == v69) | base.B2i32(v71 != int32(0))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v74)
			v81 = (v52 ^ int32(1)) & int32(255) * int32(257)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 78, 2))) = uint16(v81)
			v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 78, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v83)
			F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m, v11+int32(16), v19, v11+int32(14), v67, v53, v54, v55)
			mBase = m.M
			v91 = m.ExcPending
			if v91 != 0 {
				v96 = int32(m.ExcTag)
				v97 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
				if v100 == int32(1) {
					v103 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))) = uint8(v103)
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
					F_my_free(m, v105)
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v115 = m.ExcPending
						if v115 != 0 {
							return float64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v96)
							m.ExcVals[0] = uint64(v97)
							m.ExcPending = 1
						}
						return float64(0)
					}
				} else {
					{
						m.ExcTag = uint32(v96)
						m.ExcVals[0] = uint64(v97)
						m.ExcPending = 1
					}
					return float64(0)
				}
			} else {
				v117 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 8)))
				v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))))
				if v118 == int32(1) {
					v121 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 1))) = uint8(v121)
					v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
					F_my_free(m, v123)
					mBase = m.M
					v125 = m.ExcPending
					if v125 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v131 = m.ExcPending
						if v131 != 0 {
							return float64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v11 + int32(80)
						return v117
					}
				} else {
					m.G0 = v11 + int32(80)
					return v117
				}
			}
		}
	}
}
func F__ZN21Field_timestamp_hires10val_nativeEP6Native(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v32 int64
	_ = v32
	var v36 int64
	_ = v36
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v45 int64
	_ = v45
	var v49 int64
	_ = v49
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v67 int64
	_ = v67
	var v77 int64
	_ = v77
	var v88 int64
	_ = v88
	var v100 int64
	_ = v100
	var v109 int64
	_ = v109
	var v117 int64
	_ = v117
	var v123 int64
	_ = v123
	var v129 int64
	_ = v129
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v141 int64
	_ = v141
	var v143 int64
	_ = v143
	var v165 int64
	_ = v165
	var v171 int64
	_ = v171
	var v172 int64
	_ = v172
	var v182 int64
	_ = v182
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v16 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	v17 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2, 1))))
	v18 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))))
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19<<(uint(int32(2))%32))), 18770192, 4)))
	switch v22 - int32(1) {
	case 0:
		v25 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))))
		v165 = v25
	case 1:
		v26 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5, 1))))
		v27 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))))
		v165 = v26 | v27<<(uint(int64(8))%64)
	case 2:
		v31 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
		v32 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5, 1))))
		v36 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))))
		v165 = v31 | v32<<(uint(int64(8))%64) | v36<<(uint(int64(16))%64)
	case 3:
		v40 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 7, 1))))
		v41 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
		v45 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5, 1))))
		v49 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))))
		v165 = v40 | v41<<(uint(int64(8))%64) | v45<<(uint(int64(16))%64) | v49<<(uint(int64(24))%64)
	case 4:
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(5))), 0, 4)))
		v61 = int32(8)
		v165 = base.I64_extend_i32_u(int32(base.Ui32((v55^base.I32_rotr(v55, int32(16)))&int32(-16711936))>>(uint(v61)%32)) ^ base.I32_rotr(v55, v61))
	case 5:
		v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))))
		v77 = int64(8)
		v88 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 2))))
		v165 = v67<<(uint(int64(40))%64)&int64(280375465082880) | v67<<(uint(int64(24))%64)&int64(1095216660480) | (v67<<(uint(v77)%64)&int64(4278190080) | int64(base.Ui64(v67)>>(uint(v77)%64))&int64(16711680) | (v88<<(uint(v77)%64)&int64(65280) | int64(base.Ui64(v88<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	case 6:
		v100 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))))
		v109 = int64(16)
		v117 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 2))))
		v123 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10, 1))))
		v165 = v100<<(uint(int64(48))%64)&int64(71776119061217280) | (v100<<(uint(int64(32))%64)&int64(280375465082880) | v100<<(uint(v109)%64)&int64(1095216660480)) | (v100&int64(4278190080) | v117<<(uint(v109)%64)&int64(16711680) | (v123 | v117&int64(65280)))
	case 7:
		v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 8)))
		v130 = int64(56)
		v132 = int64(65280)
		v134 = int64(40)
		v137 = int64(16711680)
		v139 = int64(24)
		v141 = int64(4278190080)
		v143 = int64(8)
		v165 = v129<<(uint(v130)%64) | v129&v132<<(uint(v134)%64) | (v129&v137<<(uint(v139)%64) | v129&v141<<(uint(v143)%64)) | (int64(base.Ui64(v129)>>(uint(v143)%64))&v141 | int64(base.Ui64(v129)>>(uint(v139)%64))&v137 | (int64(base.Ui64(v129)>>(uint(v134)%64))&v132 | int64(base.Ui64(v129)>>(uint(v130)%64))))
	default:
		v165 = int64(0)
	}
	v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v19)<<(uint(int32(3))%32))), 18550368, 8)))
	v172 = v171 * v165
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = uint32(v172)
	v182 = v17<<(uint(int64(8))%64) | v18 | v16<<(uint(int64(16))%64) | v15<<(uint(int64(24))%64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v182
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))) = uint8(base.B2i32(v182 == int64(0)))
	v189 = F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej(m, v12+int32(8), l1, v19)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		return int32(0)
	} else {
		m.G0 = v12 + int32(32)
		return v189
	}
}
