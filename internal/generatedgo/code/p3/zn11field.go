package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Field_fixer11visit_fieldEP10Item_field(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	var v30 int64
	_ = v30
	v7 = int64(4611686018427387904)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 4)))
	if v10 == int32(0) {
		v26 = v7
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v15 = v13
		for {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 164, 4)))
			if v20 != 0 {
				v15 = v20
				continue
			} else {
				break
			}
			break
		}
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 4)))
		if v21 != v15 {
			v26 = v7
		} else {
			v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 440, 8)))
			v26 = v23
		}
	}
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v30 | v26
	return
}
func F__ZN11Field_timef10store_TIMEEPK13st_mysql_time(m *base.Module, l0 int32, l1 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v22 int64
	_ = v22
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v43 int64
	_ = v43
	var v46 int64
	_ = v46
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v58 int64
	_ = v58
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v76 int64
	_ = v76
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v121 int32
	_ = v121
	v5 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v22 = v5 + base.I64_extend_i32_s(v6|((v7+v8*int32(24))<<(uint(int32(12))%32)|v14<<(uint(int32(6))%32)))<<(uint(int64(24))%64)
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
	if v24 != 0 {
		v25 = int64(0) - v22
	} else {
		v25 = v22
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	if base.Ui32(v27) <= base.Ui32(int32(6)) {
		v32 = int32(1) << (uint(v27) % 32)
		if v32&int32(6) != 0 {
			v55 = int64(base.Ui64(v25) >> (uint(int64(32)) % 64))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v55)
			v58 = int64(base.Ui64(v25) >> (uint(int64(24)) % 64))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))) = uint8(v58)
			v61 = base.I64_rem_s(v25, int64(16777216))
			v64 = base.I32_div_s(base.I32_wrap_i64(v61), int32(10000))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 3, 1))) = uint8(v64)
			v70 = base.I32_wrap_i64(int64(base.Ui64(v25)>>(uint(int64(40))%64))) ^ int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v70)
		} else {
			if v32&int32(24) != 0 {
				v73 = int64(base.Ui64(v25) >> (uint(int64(32)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v73)
				v76 = int64(base.Ui64(v25) >> (uint(int64(24)) % 64))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))) = uint8(v76)
				v79 = base.I64_rem_s(v25, int64(16777216))
				v82 = base.I32_div_s(base.I32_wrap_i64(v79), int32(100))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))) = uint8(v82)
				v88 = base.I32_wrap_i64(int64(base.Ui64(v25)>>(uint(int64(40))%64))) ^ int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v88)
				v91 = int32(base.Ui32(v82) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 3, 1))) = uint8(v91)
			} else {
				if int32(1)<<(uint(v27)%32)&int32(96) != 0 {
					v93 = base.I32_wrap_i64(v25)
					v94 = int32(8)
					v100 = v93<<(uint(v94)%32) | int32(base.Ui32(v93&int32(65280))>>(uint(v94)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 2))) = uint16(v100)
					v121 = int32(0)
					__sv5, __sv5__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v25) >> (uint(int64(40)) % 64))))
					__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v25)>>(uint(int64(32))%64))))
					__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(2), int32(base.Ui32(v93)>>(uint(int32(24))%32)))
					__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(3), int32(base.Ui32(v93)>>(uint(int32(16))%32)))
					__sv1, __sv1__h = base.Simd_p_v128_xor(__sv2, __sv2__h, 0x80, 0x0)
					base.Simd_p_v128_store32_lane(m, v26, v121, v121, __sv1, __sv1__h)
				} else {
					v43 = int64(base.Ui64(v25) >> (uint(int64(32)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v43)
					v46 = int64(base.Ui64(v25) >> (uint(int64(24)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))) = uint8(v46)
					v52 = base.I32_wrap_i64(int64(base.Ui64(v25)>>(uint(int64(40))%64))) ^ int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v52)
				}
			}
		}
	} else {
		v43 = int64(base.Ui64(v25) >> (uint(int64(32)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))) = uint8(v43)
		v46 = int64(base.Ui64(v25) >> (uint(int64(24)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))) = uint8(v46)
		v52 = base.I32_wrap_i64(int64(base.Ui64(v25)>>(uint(int64(40))%64))) ^ int32(128)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v52)
	}
	return
}
