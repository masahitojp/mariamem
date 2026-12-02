package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK28Type_handler_blob_compressed16show_binlog_typeERK11Conv_sourceRK5FieldP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	switch v5 - int32(1) {
	case 0:
		F__ZN6String9set_asciiEPKcm(m, l3, int32(8678721), int32(19))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			return
		}
	case 1:
		F__ZN6String9set_asciiEPKcm(m, l3, int32(8678767), int32(15))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			return
		}
	case 2:
		F__ZN6String9set_asciiEPKcm(m, l3, int32(8678741), int32(21))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			return
		}
	default:
		F__ZN6String9set_asciiEPKcm(m, l3, int32(8678763), int32(19))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZNK28Type_handler_temporal_result12is_supertypeERK19Type_std_attributesRK21Type_extra_attributesPK12Type_handlerS2_S5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 2))))
	return base.B2i32(l0 == l3) & base.B2i32(base.Ui32(v9) <= base.Ui32(v8))
}
func F__ZNK28Type_handler_temporal_result18make_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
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
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v77 int64
	_ = v77
	var v85 int64
	_ = v85
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int64
	_ = v97
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v124 int32
	_ = v124
	var v136 int32
	_ = v136
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v13 = base.AtomicLoad32_8u(m, int32(27458052), int32(0))
	if v13&int32(1) != 0 {
		v27 = m.G1
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(372))), 0, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458048, 0, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 344, 4)))
		v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v30, v9+int32(12), v34)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return
		} else {
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
			if v37 != 0 {
				if v39&int32(1) != 0 {
					v42 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v42)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
				} else {
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
					v47 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v47
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 4))) = v47
					v54 = (v46 ^ int32(-1)) << (uint(int32(7)) % 32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v54)
				}
			} else {
				v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
				v58 = v9 + int32(12)
				v61 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 24, 4))))
				v62 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 20, 4))))
				v63 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4))))
				v64 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4))))
				v65 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4))))
				v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4))))
				v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))))
				v77 = int64(60)
				v85 = v61 + (v62+(v63+(v64+(v65+(v66+v67*int64(13))<<(uint(int64(5))%64))*int64(24))*v77)*v77)*int64(1000000)
				v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 1))))
				if v87 != 0 {
					v88 = int64(0) - v85
				} else {
					v88 = v85
				}
				if v39&int32(1) != 0 {
					v91 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v91)
					v95 = l1 + v91
				} else {
					v95 = l1
				}
				v97 = int64(base.Ui64(v88) >> (uint(int64(16)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 5, 1))) = uint8(v97)
				v106 = base.I32_wrap_i64(int64(base.Ui64(v88)>>(uint(int64(56))%64))) ^ (v56^int32(-1))<<(uint(int32(7))%32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v106)
				v108 = base.I32_wrap_i64(v88)
				v109 = int32(8)
				v115 = v108<<(uint(v109)%32) | int32(base.Ui32(v108&int32(65280))>>(uint(v109)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 6, 2))) = uint16(v115)
				v124 = int32(1)
				v136 = int32(0)
				__sv4, __sv4__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v88) >> (uint(int64(48)) % 64))))
				__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, v124, base.I32_wrap_i64(int64(base.Ui64(v88)>>(uint(int64(40))%64))))
				__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v88)>>(uint(int64(32))%64))))
				__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), int32(base.Ui32(v108)>>(uint(int32(24))%32)))
				base.Simd_p_v128_store32_lane(m, v95, v124, v136, __sv1, __sv1__h)
			}
			m.G0 = v9 + int32(48)
			return
		}
	} else {
		v17 = F___cxa_guard_acquire(m, int32(27458052))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			if v17 == int32(0) {
				v27 = m.G1
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(372))), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458048, 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 344, 4)))
				v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v30, v9+int32(12), v34)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return
				} else {
					v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
					if v37 != 0 {
						if v39&int32(1) != 0 {
							v42 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v42)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
						} else {
							v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
							v47 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v47
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 4))) = v47
							v54 = (v46 ^ int32(-1)) << (uint(int32(7)) % 32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v54)
						}
					} else {
						v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
						v58 = v9 + int32(12)
						v61 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 24, 4))))
						v62 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 20, 4))))
						v63 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4))))
						v64 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4))))
						v65 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4))))
						v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4))))
						v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))))
						v77 = int64(60)
						v85 = v61 + (v62+(v63+(v64+(v65+(v66+v67*int64(13))<<(uint(int64(5))%64))*int64(24))*v77)*v77)*int64(1000000)
						v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 1))))
						if v87 != 0 {
							v88 = int64(0) - v85
						} else {
							v88 = v85
						}
						if v39&int32(1) != 0 {
							v91 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v91)
							v95 = l1 + v91
						} else {
							v95 = l1
						}
						v97 = int64(base.Ui64(v88) >> (uint(int64(16)) % 64))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 5, 1))) = uint8(v97)
						v106 = base.I32_wrap_i64(int64(base.Ui64(v88)>>(uint(int64(56))%64))) ^ (v56^int32(-1))<<(uint(int32(7))%32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v106)
						v108 = base.I32_wrap_i64(v88)
						v109 = int32(8)
						v115 = v108<<(uint(v109)%32) | int32(base.Ui32(v108&int32(65280))>>(uint(v109)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 6, 2))) = uint16(v115)
						v124 = int32(1)
						v136 = int32(0)
						__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v88) >> (uint(int64(48)) % 64))))
						__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v124, base.I32_wrap_i64(int64(base.Ui64(v88)>>(uint(int64(40))%64))))
						__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v88)>>(uint(int64(32))%64))))
						__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v108)>>(uint(int32(24))%32)))
						base.Simd_p_v128_store32_lane(m, v95, v124, v136, __sv5, __sv5__h)
					}
					m.G0 = v9 + int32(48)
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458048, 0, 4))) = int32(33554432)
				F___cxa_guard_release(m, int32(27458052))
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					v27 = m.G1
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(372))), 0, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458048, 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 344, 4)))
					v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v30, v9+int32(12), v34)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return
					} else {
						v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
						if v37 != 0 {
							if v39&int32(1) != 0 {
								v42 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))) = uint8(v42)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
							} else {
								v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
								v47 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v47
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 4))) = v47
								v54 = (v46 ^ int32(-1)) << (uint(int32(7)) % 32)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v54)
							}
						} else {
							v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
							v58 = v9 + int32(12)
							v61 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 24, 4))))
							v62 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 20, 4))))
							v63 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4))))
							v64 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4))))
							v65 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4))))
							v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4))))
							v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))))
							v77 = int64(60)
							v85 = v61 + (v62+(v63+(v64+(v65+(v66+v67*int64(13))<<(uint(int64(5))%64))*int64(24))*v77)*v77)*int64(1000000)
							v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 28, 1))))
							if v87 != 0 {
								v88 = int64(0) - v85
							} else {
								v88 = v85
							}
							if v39&int32(1) != 0 {
								v91 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v91)
								v95 = l1 + v91
							} else {
								v95 = l1
							}
							v97 = int64(base.Ui64(v88) >> (uint(int64(16)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 5, 1))) = uint8(v97)
							v106 = base.I32_wrap_i64(int64(base.Ui64(v88)>>(uint(int64(56))%64))) ^ (v56^int32(-1))<<(uint(int32(7))%32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v106)
							v108 = base.I32_wrap_i64(v88)
							v109 = int32(8)
							v115 = v108<<(uint(v109)%32) | int32(base.Ui32(v108&int32(65280))>>(uint(v109)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 6, 2))) = uint16(v115)
							v124 = int32(1)
							v136 = int32(0)
							__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v88) >> (uint(int64(48)) % 64))))
							__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, v124, base.I32_wrap_i64(int64(base.Ui64(v88)>>(uint(int64(40))%64))))
							__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v88)>>(uint(int64(32))%64))))
							__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v108)>>(uint(int32(24))%32)))
							base.Simd_p_v128_store32_lane(m, v95, v124, v136, __sv9, __sv9__h)
						}
						m.G0 = v9 + int32(48)
						return
					}
				}
			}
		}
	}
}
func F__ZNK28Type_handler_temporal_result25make_packed_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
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
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v79 int64
	_ = v79
	var v87 int64
	_ = v87
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int64
	_ = v99
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v14 = base.AtomicLoad32_8u(m, int32(27458060), int32(0))
	if v14&int32(1) != 0 {
		v30 = m.G1
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(372))), 0, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458056, 0, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 344, 4)))
		v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v33, v10+int32(12), v37)
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return int32(0)
		} else {
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
			if v40 != 0 {
				if v42&int32(1) != 0 {
					v45 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v45)
					v147 = v45
				} else {
					v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
					v49 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 4))) = v49
					v56 = (v48 ^ int32(-1)) << (uint(int32(7)) % 32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v56)
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
					v147 = v143
				}
			} else {
				v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
				v60 = v10 + int32(12)
				v63 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4))))
				v64 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4))))
				v65 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))))
				v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))))
				v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))))
				v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))))
				v69 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))))
				v79 = int64(60)
				v87 = v63 + (v64+(v65+(v66+(v67+(v68+v69*int64(13))<<(uint(int64(5))%64))*int64(24))*v79)*v79)*int64(1000000)
				v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 28, 1))))
				if v89 != 0 {
					v90 = int64(0) - v87
				} else {
					v90 = v87
				}
				if v42&int32(1) != 0 {
					v93 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v93)
					v97 = l1 + v93
				} else {
					v97 = l1
				}
				v99 = int64(base.Ui64(v90) >> (uint(int64(16)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 5, 1))) = uint8(v99)
				v108 = base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(int64(56))%64))) ^ (v58^int32(-1))<<(uint(int32(7))%32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))) = uint8(v108)
				v110 = base.I32_wrap_i64(v90)
				v111 = int32(8)
				v117 = v110<<(uint(v111)%32) | int32(base.Ui32(v110&int32(65280))>>(uint(v111)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 6, 2))) = uint16(v117)
				v126 = int32(1)
				v138 = int32(0)
				__sv4, __sv4__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v90) >> (uint(int64(48)) % 64))))
				__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, v126, base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(int64(40))%64))))
				__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(int64(32))%64))))
				__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(3), int32(base.Ui32(v110)>>(uint(int32(24))%32)))
				base.Simd_p_v128_store32_lane(m, v97, v126, v138, __sv1, __sv1__h)
				v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
				v147 = v143
			}
			m.G0 = v10 + int32(48)
			return v147
		}
	} else {
		v18 = F___cxa_guard_acquire(m, int32(27458060))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v18 == int32(0) {
				v30 = m.G1
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(372))), 0, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458056, 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 344, 4)))
				v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v33, v10+int32(12), v37)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
					if v40 != 0 {
						if v42&int32(1) != 0 {
							v45 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v45)
							v147 = v45
						} else {
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
							v49 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v49
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 4))) = v49
							v56 = (v48 ^ int32(-1)) << (uint(int32(7)) % 32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v56)
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
							v147 = v143
						}
					} else {
						v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
						v60 = v10 + int32(12)
						v63 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4))))
						v64 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4))))
						v65 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))))
						v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))))
						v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))))
						v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))))
						v69 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))))
						v79 = int64(60)
						v87 = v63 + (v64+(v65+(v66+(v67+(v68+v69*int64(13))<<(uint(int64(5))%64))*int64(24))*v79)*v79)*int64(1000000)
						v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 28, 1))))
						if v89 != 0 {
							v90 = int64(0) - v87
						} else {
							v90 = v87
						}
						if v42&int32(1) != 0 {
							v93 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v93)
							v97 = l1 + v93
						} else {
							v97 = l1
						}
						v99 = int64(base.Ui64(v90) >> (uint(int64(16)) % 64))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 5, 1))) = uint8(v99)
						v108 = base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(int64(56))%64))) ^ (v58^int32(-1))<<(uint(int32(7))%32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))) = uint8(v108)
						v110 = base.I32_wrap_i64(v90)
						v111 = int32(8)
						v117 = v110<<(uint(v111)%32) | int32(base.Ui32(v110&int32(65280))>>(uint(v111)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 6, 2))) = uint16(v117)
						v126 = int32(1)
						v138 = int32(0)
						__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v90) >> (uint(int64(48)) % 64))))
						__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v126, base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(int64(40))%64))))
						__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(int64(32))%64))))
						__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), int32(base.Ui32(v110)>>(uint(int32(24))%32)))
						base.Simd_p_v128_store32_lane(m, v97, v126, v138, __sv5, __sv5__h)
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
						v147 = v143
					}
					m.G0 = v10 + int32(48)
					return v147
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458056, 0, 4))) = int32(33554432)
				F___cxa_guard_release(m, int32(27458060))
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					v30 = m.G1
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(372))), 0, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27458056, 0, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 344, 4)))
					v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v33, v10+int32(12), v37)
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
						if v40 != 0 {
							if v42&int32(1) != 0 {
								v45 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v45)
								v147 = v45
							} else {
								v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
								v49 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v49
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 4))) = v49
								v56 = (v48 ^ int32(-1)) << (uint(int32(7)) % 32)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v56)
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
								v147 = v143
							}
						} else {
							v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))))
							v60 = v10 + int32(12)
							v63 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4))))
							v64 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4))))
							v65 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 4))))
							v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))))
							v67 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4))))
							v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))))
							v69 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))))
							v79 = int64(60)
							v87 = v63 + (v64+(v65+(v66+(v67+(v68+v69*int64(13))<<(uint(int64(5))%64))*int64(24))*v79)*v79)*int64(1000000)
							v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 28, 1))))
							if v89 != 0 {
								v90 = int64(0) - v87
							} else {
								v90 = v87
							}
							if v42&int32(1) != 0 {
								v93 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v93)
								v97 = l1 + v93
							} else {
								v97 = l1
							}
							v99 = int64(base.Ui64(v90) >> (uint(int64(16)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 5, 1))) = uint8(v99)
							v108 = base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(int64(56))%64))) ^ (v58^int32(-1))<<(uint(int32(7))%32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))) = uint8(v108)
							v110 = base.I32_wrap_i64(v90)
							v111 = int32(8)
							v117 = v110<<(uint(v111)%32) | int32(base.Ui32(v110&int32(65280))>>(uint(v111)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 6, 2))) = uint16(v117)
							v126 = int32(1)
							v138 = int32(0)
							__sv12, __sv12__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v90) >> (uint(int64(48)) % 64))))
							__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, v126, base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(int64(40))%64))))
							__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(int64(32))%64))))
							__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(3), int32(base.Ui32(v110)>>(uint(int32(24))%32)))
							base.Simd_p_v128_store32_lane(m, v97, v126, v138, __sv9, __sv9__h)
							v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
							v147 = v143
						}
						m.G0 = v10 + int32(48)
						return v147
					}
				}
			}
		}
	}
}
func F__ZNK28Type_handler_temporal_result35Item_func_hybrid_field_type_val_intEP27Item_func_hybrid_field_type(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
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
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v70 int64
	_ = v70
	var v72 int64
	_ = v72
	var v73 int64
	_ = v73
	v4 = m.G0
	v6 = v4 - int32(48)
	m.G0 = v6
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 896, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v11, v6+int32(12), int32(0))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int64(0)
	} else {
		if v17 == int32(0) {
			v24 = v6 + int32(12)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
			switch v26 {
			case 0:
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v72 = base.I64_extend_i32_u(v50 + (v51*int32(100) + v54*int32(10000)))
			case 1:
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
				v29 = int32(100)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
				v32 = int32(10000)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v72 = base.I64_extend_i32_u(v27+(v28*v29+v31*v32)) + base.I64_extend_i32_u(v37+(v38*v29+v41*v32))*int64(1000000)
			case 2:
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
				v70 = base.I64_extend_i32_u(v60 + (v61*int32(100) + v64*int32(10000)))
				v72 = v70
			default:
				v70 = int64(0)
				v72 = v70
			}
			v73 = v72
		} else {
			v73 = int64(0)
		}
		m.G0 = v6 + int32(48)
		return v73
	}
}
func F__ZNK28Type_handler_temporal_result35Item_func_hybrid_field_type_val_strEP27Item_func_hybrid_field_typeP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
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
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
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
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 896, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v14, v9+int32(12), int32(0))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		if v20 != 0 {
			v90 = v4
			m.G0 = v9 + int32(48)
			return v90
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
			if base.Ui32(int32(30)) <= base.Ui32(v24) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v27)
				v37 = v9 + int32(12)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 4)))
				switch v41 + int32(2) {
				case 0, 1:
					v81 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v81)
					v86 = int32(0)
				case 2:
					v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))))
					v46 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v46)
					v48 = int32(100)
					v49 = base.I32_div_u_s(v45, v48)
					v52 = int32(1)
					v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49&int32(255)<<(uint(v52)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v54)
					v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v45-v49*v48)&int32(65535)<<(uint(v52)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 2))) = uint16(v63)
					v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 7, 1))) = uint8(v46)
					v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65<<(uint(v52)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 5, 2))) = uint16(v70)
					v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 1))))
					v73 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 10, 1))) = uint8(v73)
					v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72<<(uint(v52)%32))), 16017632, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 2))) = uint16(v77)
					v86 = int32(10)
				case 3:
					v44 = F_my_datetime_to_str(m, v37, v38, v39)
					mBase = m.M
					v86 = v44
				case 4:
					v80 = F_my_time_to_str(m, v37, v38, v39)
					mBase = m.M
					v86 = v80
				default:
					v86 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v86
				v90 = l2
				m.G0 = v9 + int32(48)
				return v90
			} else {
				v32 = F__ZN13Binary_string10real_allocEm(m, l2+int32(4), int32(30))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v32)
					if v32 != 0 {
						v90 = v4
					} else {
						v37 = v9 + int32(12)
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 4)))
						switch v41 + int32(2) {
						case 0, 1:
							v81 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v81)
							v86 = int32(0)
						case 2:
							v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))))
							v46 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 1))) = uint8(v46)
							v48 = int32(100)
							v49 = base.I32_div_u_s(v45, v48)
							v52 = int32(1)
							v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49&int32(255)<<(uint(v52)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v54)
							v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v45-v49*v48)&int32(65535)<<(uint(v52)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 2))) = uint16(v63)
							v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 7, 1))) = uint8(v46)
							v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65<<(uint(v52)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 5, 2))) = uint16(v70)
							v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 1))))
							v73 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 10, 1))) = uint8(v73)
							v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72<<(uint(v52)%32))), 16017632, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 2))) = uint16(v77)
							v86 = int32(10)
						case 3:
							v44 = F_my_datetime_to_str(m, v37, v38, v39)
							mBase = m.M
							v86 = v44
						case 4:
							v80 = F_my_time_to_str(m, v37, v38, v39)
							mBase = m.M
							v86 = v80
						default:
							v86 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18519724)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v86
						v90 = l2
					}
					m.G0 = v9 + int32(48)
					return v90
				}
			}
		}
	}
}
func F__ZNK28Type_handler_temporal_result36Item_func_hybrid_field_type_get_dateEP3THDP27Item_func_hybrid_field_typePN8Temporal4WarnEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12, v12__h uint64
	_, _ = v12, v12__h
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 896, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l1, l4, l5)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		if v9 != 0 {
			v12, v12__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l4, int32(16), v12, v12__h)
			base.Simd_p_v128_store(m, l4, int32(0), v12, v12__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = int32(-2)
		} else {
		}
		return
	}
}
