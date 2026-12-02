package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v94 int32
	_ = v94
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v14 = F__Z17TIME_to_timestampP3THDPK13st_mysql_timePj(m, l0, l1, v10+int32(28))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_extend_i32_s(v14)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
		v22 = base.B2i32(v20 == int32(1264))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 1))) = uint8(v22)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
		if v20 == int32(1264) {
			v27 = int32(1)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v28 != 0 {
				v140 = v27
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				if v29 != 0 {
					v140 = v27
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v30 != 0 {
						v140 = v27
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
						if v31 == int32(1) {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							if v34 != 0 {
								v140 = v27
							} else {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								if v35 != 0 {
									v140 = v27
								} else {
									v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
									if v36|v24 != 0 {
										v140 = v27
									} else {
										v38 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v38
										v140 = v38
									}
								}
							}
						} else {
							v38 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v38
							v140 = v38
						}
					}
				}
			}
			m.G0 = v10 + int32(32)
			return v140
		} else {
			if v20 != 0 {
				if v20 != int32(1299) {
					v140 = int32(1)
					m.G0 = v10 + int32(32)
					return v140
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = int32(0)
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l3)<<(uint(int32(3))%32))), 18548192, 4)))
					v52 = base.I32_rem_s(v24, v51)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v24 - v52
					v55 = int32(1)
					v60 = int32(base.Ui32(l3+v55)>>(uint(v55)%32)) + int32(4)
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					v62 = v60 + v61
					v65 = F__ZN13Binary_string11realloc_rawEm(m, l2, v62+int32(1))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						if v65 != 0 {
							v136 = int32(0)
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v70 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v62)), 0, 1))) = uint8(v70)
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v74) >> (uint(int32(24)) % 32)))
							__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(1), int32(base.Ui32(v74)>>(uint(int32(16))%32)))
							__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), int32(base.Ui32(v74)>>(uint(int32(8))%32)))
							__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), v74)
							base.Simd_p_v128_store32_lane(m, v72, v70, v70, __sv1, __sv1__h)
							if base.Ui32(int32(6)) < base.Ui32(l3) {
							} else {
								v94 = int32(1) << (uint(l3) % 32)
								if v94&int32(6) == int32(0) {
									if v94&int32(24) != 0 {
										v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
										v125 = base.I32_div_u_s(v123, int32(100))
										v126 = int32(8)
										v132 = v125<<(uint(v126)%32) | int32(base.Ui32(v125&int32(65280))>>(uint(v126)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 2))) = uint16(v132)
									} else {
										if int32(1)<<(uint(l3)%32)&int32(96) == int32(0) {
										} else {
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
											v109 = int32(base.Ui32(v107) >> (uint(int32(16)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 1))) = uint8(v109)
											v111 = int32(8)
											v117 = v107<<(uint(v111)%32) | int32(base.Ui32(v107&int32(65280))>>(uint(v111)%32))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 5, 2))) = uint16(v117)
										}
									}
								} else {
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									v121 = base.I32_div_u_s(v119, int32(10000))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 1))) = uint8(v121)
								}
							}
							v136 = v60
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v136
						v140 = v65
						m.G0 = v10 + int32(32)
						return v140
					}
				}
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l3)<<(uint(int32(3))%32))), 18548192, 4)))
				v52 = base.I32_rem_s(v24, v51)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v24 - v52
				v55 = int32(1)
				v60 = int32(base.Ui32(l3+v55)>>(uint(v55)%32)) + int32(4)
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v62 = v60 + v61
				v65 = F__ZN13Binary_string11realloc_rawEm(m, l2, v62+int32(1))
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					return int32(0)
				} else {
					if v65 != 0 {
						v136 = int32(0)
					} else {
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v70 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v62)), 0, 1))) = uint8(v70)
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
						__sv8, __sv8__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v74) >> (uint(int32(24)) % 32)))
						__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), int32(base.Ui32(v74)>>(uint(int32(16))%32)))
						__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), int32(base.Ui32(v74)>>(uint(int32(8))%32)))
						__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), v74)
						base.Simd_p_v128_store32_lane(m, v72, v70, v70, __sv5, __sv5__h)
						if base.Ui32(int32(6)) < base.Ui32(l3) {
						} else {
							v94 = int32(1) << (uint(l3) % 32)
							if v94&int32(6) == int32(0) {
								if v94&int32(24) != 0 {
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									v125 = base.I32_div_u_s(v123, int32(100))
									v126 = int32(8)
									v132 = v125<<(uint(v126)%32) | int32(base.Ui32(v125&int32(65280))>>(uint(v126)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 2))) = uint16(v132)
								} else {
									if int32(1)<<(uint(l3)%32)&int32(96) == int32(0) {
									} else {
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
										v109 = int32(base.Ui32(v107) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 1))) = uint8(v109)
										v111 = int32(8)
										v117 = v107<<(uint(v111)%32) | int32(base.Ui32(v107&int32(65280))>>(uint(v111)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 5, 2))) = uint16(v117)
									}
								}
							} else {
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								v121 = base.I32_div_u_s(v119, int32(10000))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 1))) = uint8(v121)
							}
						}
						v136 = v60
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v136
					v140 = v65
					m.G0 = v10 + int32(32)
					return v140
				}
			}
		}
	}
}
func F__ZNK29Type_handler_timestamp_common14make_in_vectorEP3THDPK12Item_func_inj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(56))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16256252)
			v22 = F_thd_calloc(m, l1, l3<<(uint(int32(7))%32))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = l3
				v26 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(3371)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(128)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v22
				v33 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 1))) = uint8(v33)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v26
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16213684)
				return v8
			}
		} else {
			return v8
		}
	}
}
