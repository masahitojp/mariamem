package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEjTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int64
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int64
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((base.I32_clz(l1|int32(1))^int32(31))<<(uint(int32(3))%32))), 16599024, 8)))
	v20 = base.I32_wrap_i64(int64(base.Ui64(v15+base.I64_extend_i32_u(l1)) >> (uint(int64(32)) % 64)))
	v21 = v7 + v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v22) < base.Ui32(v21) {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		m.T0[v24].(func(*base.Module, int32, int32))(m, l0, v21)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v28 = v27 + v20
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if base.Ui32(v29) < base.Ui32(v28) {
				v95 = F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, l1, v20)
				mBase = m.M
				v96 = m.ExcPending
				if v96 != 0 {
					return
				} else {
					return
				}
			} else {
				v31 = v28
				v32 = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v31
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v34 == int32(0) {
					v95 = F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, l1, v20)
					mBase = m.M
					v96 = m.ExcPending
					if v96 != 0 {
						return
					} else {
						return
					}
				} else {
					v37 = v34 + v32
					if base.Ui32(int32(100)) <= base.Ui32(l1) {
						v43 = l1
						v44 = v20
						for {
							v51 = base.I64_extend_i32_u(v43) * int64(5497558139)
							v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v51)>>(uint(int64(31))%64)))&int32(254))), 16599280, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+(v37-int32(2)))), 0, 2))) = uint16(v57)
							v60 = v44 - int32(2)
							if base.Ui32(int32(-939524097)) < base.Ui32(v43) {
								v68 = int32(33554432)
							} else {
								v68 = int32(0)
							}
							v69 = base.I32_wrap_i64(int64(base.Ui64(v51)>>(uint(int64(39))%64))) | v68
							if base.Ui32(int32(99)) < base.Ui32(v69) {
								v43 = v69
								v44 = v60
								continue
							} else {
								break
							}
							break
						}
						v73 = v69
						v74 = v60
					} else {
						v73 = l1
						v74 = v20
					}
					if base.Ui32(int32(10)) <= base.Ui32(v73) {
						v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73<<(uint(int32(1))%32))), 16599538, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v37-int32(2))), 0, 2))) = uint16(v85)
						return
					} else {
						v91 = v73 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v37-int32(1))), 0, 1))) = uint8(v91)
						return
					}
				}
			}
		}
	} else {
		v31 = v21
		v32 = v7
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v31
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v34 == int32(0) {
			v95 = F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m, l0, l1, v20)
			mBase = m.M
			v96 = m.ExcPending
			if v96 != 0 {
				return
			} else {
				return
			}
		} else {
			v37 = v34 + v32
			if base.Ui32(int32(100)) <= base.Ui32(l1) {
				v43 = l1
				v44 = v20
				for {
					v51 = base.I64_extend_i32_u(v43) * int64(5497558139)
					v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v51)>>(uint(int64(31))%64)))&int32(254))), 16599280, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+(v37-int32(2)))), 0, 2))) = uint16(v57)
					v60 = v44 - int32(2)
					if base.Ui32(int32(-939524097)) < base.Ui32(v43) {
						v68 = int32(33554432)
					} else {
						v68 = int32(0)
					}
					v69 = base.I32_wrap_i64(int64(base.Ui64(v51)>>(uint(int64(39))%64))) | v68
					if base.Ui32(int32(99)) < base.Ui32(v69) {
						v43 = v69
						v44 = v60
						continue
					} else {
						break
					}
					break
				}
				v73 = v69
				v74 = v60
			} else {
				v73 = l1
				v74 = v20
			}
			if base.Ui32(int32(10)) <= base.Ui32(v73) {
				v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73<<(uint(int32(1))%32))), 16599538, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v37-int32(2))), 0, 2))) = uint16(v85)
				return
			} else {
				v91 = v73 | int32(48)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v37-int32(1))), 0, 1))) = uint8(v91)
				return
			}
		}
	}
}
