package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNK10Eq_creator6symbolEb(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	if l1 != 0 {
		v5 = int32(8800914)
	} else {
		v5 = int32(8802244)
	}
	return v5
}
func F__ZNK10Le_creator11create_swapEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102, v102__h uint64
	_, _ = v102, v102__h
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(440))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			v21 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = int32(2)
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v24
			v26 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v26)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l3
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16360184)
			v37 = v21 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v37
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v41 = v39 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v41)
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16361128)
			v51 = v43 | v44
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v51)
			v53 = int64(80)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 200, 8))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4))) = v21 + int32(210)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4))) = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = int32(18767492)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = v21 + int32(92)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v37
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 208, 2))) = uint16(v24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 300, 8))) = v53
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 309, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4))) = v21 + int32(310)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 4))) = v24
			v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			v87 = v85 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(int64(32))%64))) != 0 {
				v92 = int32(-1)
			} else {
				v92 = base.I32_wrap_i64(v87)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v92
			v94 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 308, 1))) = uint8(v94)
			v96 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 4))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 296, 4))) = v94
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 412, 2))) = uint16(v94)
			v102, v102__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v21, int32(396), v102, v102__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 416, 4))) = v96
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 436, 2))) = uint16(v94)
			base.Simd_p_v128_store(m, v21, int32(420), v7, v7__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16230264)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16229352)
		} else {
		}
		return v11
	}
}
func F__ZNK10Ne_creator11create_swapEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int64
	_ = v53
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v102, v102__h uint64
	_, _ = v102, v102__h
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(440))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			v21 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = int32(2)
			v24 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = v24
			v26 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v26)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l3
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16360184)
			v37 = v21 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v37
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v41 = v39 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v41)
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16361128)
			v51 = v43 | v44
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v51)
			v53 = int64(80)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 200, 8))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4))) = v21 + int32(210)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4))) = v24
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 164, 1))) = uint8(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4))) = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 4))) = int32(18767492)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = v21 + int32(92)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v37
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 208, 2))) = uint16(v24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 300, 8))) = v53
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 309, 1))) = uint8(v24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 292, 4))) = v21 + int32(310)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 4))) = v24
			v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			v87 = v85 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(int64(32))%64))) != 0 {
				v92 = int32(-1)
			} else {
				v92 = base.I32_wrap_i64(v87)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v92
			v94 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 308, 1))) = uint8(v94)
			v96 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 392, 4))) = v96
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 296, 4))) = v94
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 412, 2))) = uint16(v94)
			v102, v102__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v21, int32(396), v102, v102__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 416, 4))) = v96
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 436, 2))) = uint16(v94)
			base.Simd_p_v128_store(m, v21, int32(420), v7, v7__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 128, 4))) = int32(16758596)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16757684)
		} else {
		}
		return v11
	}
}
func F__ZNK11ErrConvTime11lex_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 516, 4)))
	v5 = l1 + int32(4)
	v6 = int32(39)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 32, 4)))
	switch v8 + int32(2) {
	case 0, 1:
		v48 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))) = uint8(v48)
		v53 = int32(0)
	case 2:
		v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 2))))
		v13 = int32(45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 1))) = uint8(v13)
		v15 = int32(100)
		v16 = base.I32_div_u_s(v12, v15)
		v19 = int32(1)
		v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16&int32(255)<<(uint(v19)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 2))) = uint16(v21)
		v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v12-v16*v15)&int32(65535)<<(uint(v19)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2, 2))) = uint16(v30)
		v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 7, 1))) = uint8(v13)
		v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32<<(uint(v19)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5, 2))) = uint16(v37)
		v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 8, 1))))
		v40 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 10, 1))) = uint8(v40)
		v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39<<(uint(v19)%32))), 16017632, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 2))) = uint16(v44)
		v53 = int32(10)
	case 3:
		v11 = F_my_datetime_to_str(m, v3, v5, v6)
		mBase = m.M
		v53 = v11
	case 4:
		v47 = F_my_time_to_str(m, v3, v5, v6)
		mBase = m.M
		v53 = v47
	default:
		v53 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v5
	return
}
func F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v104 int32
	_ = v104
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v306 int32
	_ = v306
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v454 int32
	_ = v454
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v571 int32
	_ = v571
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v609 int32
	_ = v609
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v688 int32
	_ = v688
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v710, v710__h uint64
	_, _ = v710, v710__h
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v737 int32
	_ = v737
	var v747 int32
	_ = v747
	var v751 int32
	_ = v751
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v777 int32
	_ = v777
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v788 int32
	_ = v788
	var v798 int32
	_ = v798
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v883 int32
	_ = v883
	var v890 int32
	_ = v890
	var v897 int32
	_ = v897
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v917 int32
	_ = v917
	var v923 int32
	_ = v923
	var v940 int32
	_ = v940
	var v951 int32
	_ = v951
	var v962 int32
	_ = v962
	var v966 int32
	_ = v966
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v996 int32
	_ = v996
	var v1000 int32
	_ = v1000
	var v1005 int32
	_ = v1005
	var v1007 int32
	_ = v1007
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1026 int32
	_ = v1026
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1034 int32
	_ = v1034
	var v1038 int32
	_ = v1038
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1051 int32
	_ = v1051
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1073 int64
	_ = v1073
	var v1076 int64
	_ = v1076
	var v1082 int64
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1090 int32
	_ = v1090
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1102 int32
	_ = v1102
	var v1105 int32
	_ = v1105
	var v1116 int32
	_ = v1116
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1158 int64
	_ = v1158
	var v1166 int64
	_ = v1166
	var v1172 int64
	_ = v1172
	var v1185 int64
	_ = v1185
	var v1194 int64
	_ = v1194
	var v1206 int64
	_ = v1206
	var v1208 int32
	_ = v1208
	var v1241 int64
	_ = v1241
	var v1242 int32
	_ = v1242
	var v1248 int64
	_ = v1248
	var v1249 int64
	_ = v1249
	var v1252 int32
	_ = v1252
	var v1256 int32
	_ = v1256
	var v1264 int32
	_ = v1264
	var v1275 int32
	_ = v1275
	var v1278 int32
	_ = v1278
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1312 int32
	_ = v1312
	var v1318 int32
	_ = v1318
	var v1326 int32
	_ = v1326
	var v1336 int32
	_ = v1336
	v7 = int32(0)
	v26 = m.G0
	v28 = v26 - int32(96)
	m.G0 = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v32) <= base.Ui32(v30) {
		v1336 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v28 + int32(96)
	return v1336
L2:
	;
	if l4 == int32(0) {
		v1336 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v51 = v30
	v53 = v32
	v55 = v7
	v59 = v7
	goto L4
L4:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if v64 == int32(35) {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v1312 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4))) = v1312
	v1318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v55<<(uint(int32(4))%32)+v104)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v1318
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = v51
	F_my_error(m, int32(1343), v1312, v28+int32(16))
	mBase = m.M
	v1326 = m.ExcPending
	if v1326 != 0 {
		goto L23
	} else {
		goto L248
	}
L6:
	;
	goto L5
L7:
	;
	v1283 = int32(0)
	v1284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v1284) <= base.Ui32(v1264) {
		v1336 = v1283
		goto L1
	} else {
		goto L246
	}
L8:
	;
	v730 = int32(10)
	v731 = F___strchrnul(m, v214, v730)
	mBase = m.M
	v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 1))))
	if v733 == v730 {
		goto L138
	} else {
		goto L139
	}
L9:
	;
	v699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(20))), 0, 1))))
	if v699 == int32(10) {
		goto L133
	} else {
		goto L134
	}
L10:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(8))), 0, 4)))
	v369 = l1 + v368
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4))) = v369
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v375) <= base.Ui32(v214) {
		v609 = v214
		goto L84
	} else {
		goto L85
	}
L11:
	;
	v362 = F__Z24get_file_options_ulllistRPKcS0_S0_PhP11File_optionP11st_mem_root(m, v28+int32(92), v53, v51, l1, v119, l2)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L23
	} else {
		goto L78
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4))) = v358
	v1264 = v358
	v1275 = v55
	v1278 = v59
	goto L7
L13:
	;
	v67 = int32(10)
	v68 = F___strchrnul(m, v51, v67)
	mBase = m.M
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	if v70 == v67 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	goto L15
L15:
	;
	if base.Ui32(v55) < base.Ui32(l4) {
		goto L27
	} else {
		goto L28
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4))) = v74
	if v74 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	v74 = v68
	goto L19
L18:
	;
	v74 = int32(0)
	goto L19
L19:
	;
	goto L16
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v51
	F_my_error(m, int32(1342), int32(0), v28)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	v358 = v74 + int32(1)
	goto L12
L23:
	;
	return int32(0)
L24:
	;
	v1336 = int32(1)
	goto L1
L25:
	;
	v358 = v204 + int32(1)
	goto L12
L26:
	;
	v213 = int32(1)
	v214 = v124 + v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4))) = v214
	v217 = v59 + v213
	v220 = v55 + base.B2i32(v104 == int32(0))
	v222 = v119 + int32(12)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	switch v223 {
	case 0:
		goto L54
	case 1, 2:
		goto L8
	case 3:
		goto L9
	case 4:
		goto L10
	case 5:
		goto L11
	default:
		v1264 = v214
		v1275 = v220
		v1278 = v217
		goto L7
	}
L27:
	;
	v91 = l3 + v55<<(uint(int32(4))%32)
	v104 = int32(0)
	goto L30
L28:
	;
	goto L29
L29:
	;
	v189 = int32(1)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
	v194 = m.T0[v193].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l5, v28+int32(92), l1, l2, v53)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L23
	} else {
		goto L46
	}
L30:
	;
	v119 = v91 + v104
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(4))), 0, 4)))
	if base.Ui32(v53-v51) <= base.Ui32(v122) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L29
L32:
	;
	v161 = v104 + int32(16)
	if base.Ui32(v91+v161) < base.Ui32(l3+l4<<(uint(int32(4))%32)) {
		v104 = v161
		goto L30
	} else {
		goto L45
	}
L33:
	;
	v124 = v51 + v122
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	if v125 != int32(61) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v129 = int32(0)
	if v122 == v129 {
		v153 = v129
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if v153 == int32(0) {
		goto L26
	} else {
		goto L44
	}
L36:
	;
	goto L35
L37:
	;
	v134 = v128
	v135 = v51
	v136 = v122
	goto L38
L38:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	if v140 == v141 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v153 = v140 - v141
	goto L36
L40:
	;
	v143 = int32(1)
	v148 = v136 - v143
	if v148 != 0 {
		v134 = v134 + v143
		v135 = v135 + v143
		v136 = v148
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
	v153 = v129
	goto L36
L44:
	;
	goto L32
L45:
	;
	goto L31
L46:
	;
	if v194 != 0 {
		v1336 = v189
		goto L1
	} else {
		goto L47
	}
L47:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4)))
	v197 = int32(10)
	v198 = F___strchrnul(m, v196, v197)
	mBase = m.M
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
	if v200 == v197 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4))) = v204
	if v204 != 0 {
		goto L25
	} else {
		goto L52
	}
L49:
	;
	v204 = v198
	goto L51
L50:
	;
	v204 = int32(0)
	goto L51
L51:
	;
	goto L48
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v51
	F_my_error(m, int32(1344), int32(0), v28+int32(80))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L23
	} else {
		goto L53
	}
L53:
	;
	v1336 = v189
	goto L1
L54:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(8))), 0, 4)))
	v227 = int32(10)
	v228 = F___strchrnul(m, v214, v227)
	mBase = m.M
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	if v230 == v227 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v234 == int32(0) {
		goto L6
	} else {
		goto L59
	}
L56:
	;
	v234 = v228
	goto L58
L57:
	;
	v234 = int32(0)
	goto L58
L58:
	;
	goto L55
L59:
	;
	if base.Ui32(v53) <= base.Ui32(v234) {
		goto L6
	} else {
		goto L60
	}
L60:
	;
	v238 = l1 + v226
	v242 = F_alloc_root(m, l2, v234-v214+int32(1))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L23
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = v242
	if v242 == int32(0) {
		goto L6
	} else {
		goto L62
	}
L62:
	;
	if base.Ui32(v234) <= base.Ui32(v214) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v306 = v242
	v323 = v242
	goto L65
L64:
	;
	v254 = v214
	v256 = v242
	goto L66
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 4, 4))) = v306 - v323
	v326 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v326)
	v329 = v234 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4))) = v329
	v1264 = v329
	v1275 = v220
	v1278 = v217
	goto L7
L66:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
	if v273 != int32(92) {
		v289 = v254
		v290 = v273
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v306 = v293
	v323 = v297
	goto L65
L68:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))) = uint8(v290)
	v292 = int32(1)
	v293 = v256 + v292
	v295 = v289 + v292
	if base.Ui32(v295) < base.Ui32(v234) {
		v254 = v295
		v256 = v293
		goto L66
	} else {
		goto L77
	}
L69:
	;
	v277 = v254 + int32(1)
	if base.Ui32(v234) <= base.Ui32(v277) {
		goto L6
	} else {
		goto L70
	}
L70:
	;
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))))
	switch v279 - int32(39) {
	case 0:
		v289 = v277
		v290 = v279
		goto L68
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto L6
	case 9:
		goto L73
	default:
		goto L74
	}
L71:
	;
	if v279 != int32(92) {
		goto L6
	} else {
		goto L76
	}
L72:
	;
	v289 = v277
	v290 = int32(26)
	goto L68
L73:
	;
	v289 = v277
	v290 = int32(0)
	goto L68
L74:
	;
	switch v279 - int32(110) {
	case 0:
		goto L75
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L6
	case 12:
		goto L72
	default:
		goto L71
	}
L75:
	;
	v289 = v277
	v290 = int32(10)
	goto L68
L76:
	;
	v289 = v277
	v290 = v279
	goto L68
L77:
	;
	goto L67
L78:
	;
	if v362 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v1336 = int32(1)
	goto L1
L80:
	;
	goto L81
L81:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4)))
	v1264 = v365
	v1275 = v220
	v1278 = v217
	goto L7
L82:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v55<<(uint(int32(4))%32)+v104)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 4))) = v688
	F_my_error(m, int32(1343), int32(0), v28-int32(-64))
	mBase = m.M
	v696 = m.ExcPending
	if v696 != 0 {
		goto L23
	} else {
		goto L132
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4))) = int32(0)
	goto L82
L84:
	;
	v625 = int32(1)
	v627 = v609 + v625
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4))) = v627
	v629 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 1))))
	if v629 == int32(10) {
		v1264 = v627
		v1275 = v220
		v1278 = v217
		goto L7
	} else {
		goto L131
	}
L85:
	;
	goto L86
L86:
	;
	v402 = int32(1)
	v404 = F_alloc_root(m, l2, int32(8))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L23
	} else {
		goto L88
	}
L87:
	;
	v609 = v596
	goto L84
L88:
	;
	if v404 == int32(0) {
		v1336 = v402
		goto L1
	} else {
		goto L89
	}
L89:
	;
	goto L90
L90:
	;
	v409 = F_alloc_root(m, l2, int32(8))
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	if v409 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L92:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L23
	} else {
		goto L94
	}
L93:
	;
	goto L91
L94:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L95:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4))) = int32(0)
	v1336 = v402
	goto L1
L96:
	;
	goto L97
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 4, 4))) = v404
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 4))) = int32(18584248)
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4))) = v409
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4))) = v428
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 8, 4))) = v430 + int32(1)
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4)))
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 1))))
	if v435 != int32(39) {
		goto L83
	} else {
		goto L98
	}
L98:
	;
	v439 = v434 + int32(1)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v440) <= base.Ui32(v439) {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 4, 4))) = v563 - v566
	v584 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 1))) = uint8(v584)
	v586 = v571 + v434
	v588 = v586 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4))) = v588
	v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 1, 1))))
	if v590 != int32(32) {
		goto L126
	} else {
		goto L127
	}
L100:
	;
	if base.Ui32(v440) <= base.Ui32(v439) {
		goto L83
	} else {
		goto L123
	}
L101:
	;
	v442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))))
	if v442 == int32(39) {
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v446 = int32(0)
	v454 = v446
	v461 = v446
	v462 = int32(1)
	v471 = v442
	goto L103
L103:
	;
	v473 = int32(1)
	v477 = (v454 ^ v473) & base.B2i32(v471 == int32(92))
	v480 = v461 + base.B2i32(v477 == int32(0))
	v482 = v462 + v473
	v483 = v482 + v434
	if base.Ui32(v440) <= base.Ui32(v483) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	if base.Ui32(v440) <= base.Ui32(v483) {
		goto L83
	} else {
		goto L108
	}
L105:
	;
	goto L104
L106:
	;
	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 1))))
	if v477|base.B2i32(v485 != int32(39)) != 0 {
		v454 = v477
		v461 = v480
		v462 = v482
		v471 = v485
		goto L103
	} else {
		goto L107
	}
L107:
	;
	goto L105
L108:
	;
	v493 = F_alloc_root(m, l2, v480+int32(1))
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L23
	} else {
		goto L109
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4))) = v493
	if v493 == int32(0) {
		goto L83
	} else {
		goto L110
	}
L110:
	;
	v504 = v493
	v509 = v439
	goto L111
L111:
	;
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 1))))
	if v523 != int32(92) {
		v539 = v509
		v540 = v523
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
	v563 = v543
	v566 = v547
	v571 = v482
	goto L99
L113:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 1))) = uint8(v540)
	v542 = int32(1)
	v543 = v504 + v542
	v545 = v539 + v542
	if base.Ui32(v545) < base.Ui32(v483) {
		v504 = v543
		v509 = v545
		goto L111
	} else {
		goto L122
	}
L114:
	;
	v527 = v509 + int32(1)
	if base.Ui32(v483) <= base.Ui32(v527) {
		goto L83
	} else {
		goto L115
	}
L115:
	;
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 1))))
	switch v529 - int32(39) {
	case 0:
		v539 = v527
		v540 = v529
		goto L113
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto L83
	case 9:
		goto L117
	default:
		goto L118
	}
L116:
	;
	v539 = v527
	v540 = int32(26)
	goto L113
L117:
	;
	v539 = v527
	v540 = int32(0)
	goto L113
L118:
	;
	switch v529 - int32(110) {
	case 0:
		goto L119
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L83
	case 12:
		goto L116
	default:
		goto L120
	}
L119:
	;
	v539 = v527
	v540 = int32(10)
	goto L113
L120:
	;
	if v529 == int32(92) {
		v539 = v527
		v540 = v529
		goto L113
	} else {
		goto L121
	}
L121:
	;
	goto L83
L122:
	;
	goto L112
L123:
	;
	v550 = int32(1)
	v552 = F_alloc_root(m, l2, v550)
	mBase = m.M
	v553 = m.ExcPending
	if v553 != 0 {
		goto L23
	} else {
		goto L124
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4))) = v552
	if v552 == int32(0) {
		goto L83
	} else {
		goto L125
	}
L125:
	;
	v563 = v552
	v566 = v552
	v571 = v550
	goto L99
L126:
	;
	if v590 != int32(10) {
		goto L82
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v596 = v586 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4))) = v596
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v596) < base.Ui32(v598) {
		goto L86
	} else {
		goto L130
	}
L129:
	;
	v609 = v588
	goto L84
L130:
	;
	goto L87
L131:
	;
	v1336 = v625
	goto L1
L132:
	;
	v1336 = v402
	goto L1
L133:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(8))), 0, 4)))
	v705 = l1 + v704
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 4)))
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 15, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 15, 4))) = v707
	v709 = int32(0)
	base.Simd_p_fx0(m, v214, v706)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 4, 4))) = int32(19)
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 19, 1))) = uint8(v709)
	v719 = v124 + int32(21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4))) = v719
	v1264 = v719
	v1275 = v220
	v1278 = v217
	goto L7
L134:
	;
	goto L135
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 52, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 4))) = v128
	F_my_error(m, int32(1343), int32(0), v28+int32(48))
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		goto L23
	} else {
		goto L136
	}
L136:
	;
	v1336 = int32(1)
	goto L1
L137:
	;
	if v737 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	v737 = v731
	goto L140
L139:
	;
	v737 = int32(0)
	goto L140
L140:
	;
	goto L137
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4))) = v128
	F_my_error(m, int32(1343), int32(0), v28+int32(32))
	mBase = m.M
	v747 = m.ExcPending
	if v747 != 0 {
		goto L23
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	v751 = v28 + int32(88)
	v764 = m.G0
	v766 = v764 - int32(16)
	goto L149
L144:
	;
	v1336 = int32(1)
	goto L1
L145:
	;
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	if v1242 != int32(2) {
		v1249 = v1241
		goto L243
	} else {
		goto L244
	}
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208)), 0, 4))) = v214
	v1241 = int64(0)
	goto L145
L147:
	;
	if v788&int32(255) == int32(45) {
		goto L166
	} else {
		goto L167
	}
L148:
	;
	v857 = v766 + int32(12)
	v859 = v783 + int32(65535)
	goto L147
L149:
	;
	v770 = v766 + int32(12)
	v771 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	if v771 == int32(0) {
		v1208 = v770
		goto L146
	} else {
		goto L152
	}
L152:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v783 = v214
	v785 = v124 + int32(65536)
	v788 = v771
	goto L153
L153:
	;
	v798 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777+int32(1)+v788&int32(255))), 0, 1))))
	if v798&int32(8) == int32(0) {
		goto L148
	} else {
		goto L155
	}
L154:
	;
	v1208 = v770
	goto L146
L155:
	;
	v803 = int32(1)
	v806 = v783 + v803
	v807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 1))))
	if v807 != 0 {
		v783 = v806
		v785 = v785 + v803
		v788 = v807
		goto L153
	} else {
		goto L156
	}
L156:
	;
	goto L154
L164:
	;
	if v909&int32(255) == int32(48) {
		goto L179
	} else {
		goto L180
	}
L165:
	;
	v907 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 1))))
	v908 = v902
	v909 = v907
	v910 = v904
	v911 = v906
	v912 = v905
	goto L164
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 4))) = int32(-1)
	v883 = v783 + int32(1)
	if v883 == v859 {
		v1208 = v857
		goto L146
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 4))) = int32(0)
	v890 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 0, 1))))
	if v890 != int32(43) {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	v902 = v883
	v904 = int32(368547758)
	v905 = int32(8)
	v906 = int32(92233720)
	goto L165
L170:
	;
	v908 = v783
	v909 = v890
	v910 = int32(737095516)
	v911 = int32(184467440)
	v912 = int32(15)
	goto L164
L171:
	;
	goto L172
L172:
	;
	v897 = v783 + int32(1)
	if v897 == v859 {
		v1208 = v857
		goto L146
	} else {
		goto L173
	}
L173:
	;
	v902 = v897
	v904 = int32(737095516)
	v905 = int32(15)
	v906 = int32(184467440)
	goto L165
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 4))) = int32(34)
	if v788&int32(255) == int32(45) {
		goto L240
	} else {
		goto L241
	}
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4))) = v1092
	v1185 = base.I64_extend_i32_u(v1056)*int64(10) + base.I64_extend_i32_u(v1013)*int64(10000000000) + base.I64_extend_i32_u(v1085)&int64(255)
	if v788&int32(255) == int32(45) {
		goto L236
	} else {
		goto L237
	}
L176:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4))) = v1059
	v1166 = base.I64_extend_i32_u(v1056) + base.I64_extend_i32_u(v1013)*int64(1000000000)
	if v788&int32(255) == int32(45) {
		goto L233
	} else {
		goto L234
	}
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4))) = v1139
	if v788&int32(255) == int32(45) {
		goto L230
	} else {
		goto L231
	}
L178:
	;
	if base.Ui32(v859) < base.Ui32(v962) {
		goto L190
	} else {
		goto L191
	}
L179:
	;
	v917 = int32(0)
	if v908+int32(1) == v859 {
		v1138 = v917
		v1139 = v785
		goto L177
	} else {
		goto L182
	}
L180:
	;
	goto L181
L181:
	;
	v951 = v909 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v951&int32(255)) {
		v1208 = v857
		goto L146
	} else {
		goto L189
	}
L182:
	;
	v923 = v908 + int32(10)
	goto L183
L183:
	;
	v940 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923-int32(9))), 0, 1))))
	if v940 == int32(48) {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	v962 = v923
	v966 = v917
	v977 = v923 - int32(9)
	goto L178
L185:
	;
	if v923-int32(8) != v859 {
		v923 = v923 + int32(1)
		goto L183
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	goto L184
L188:
	;
	v1138 = v917
	v1139 = v785
	goto L177
L189:
	;
	v962 = v908 + int32(9)
	v966 = v951 & int32(255)
	v977 = v908 + int32(1)
	goto L178
L190:
	;
	v979 = v859
	goto L192
L191:
	;
	v979 = v962
	goto L192
L192:
	;
	if v977 != v979 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v985 = v966
	v986 = v977
	goto L196
L194:
	;
	v1013 = v966
	v1014 = v977
	goto L195
L195:
	;
	if v1014 == v859 {
		v1138 = v1013
		v1139 = v1014
		goto L177
	} else {
		goto L200
	}
L196:
	;
	v996 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 0, 1))))
	v1000 = (v996 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v1000) {
		v1138 = v985
		v1139 = v986
		goto L177
	} else {
		goto L198
	}
L197:
	;
	v1013 = v1005
	v1014 = v1007
	goto L195
L198:
	;
	v1005 = v985*int32(10) + v1000
	v1007 = v986 + int32(1)
	if v1007 != v979 {
		v985 = v1005
		v986 = v1007
		goto L196
	} else {
		goto L199
	}
L199:
	;
	goto L197
L200:
	;
	v1026 = v1014 + int32(9)
	if base.Ui32(v859) < base.Ui32(v1026) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v1028 = v859
	goto L203
L202:
	;
	v1028 = v1026
	goto L203
L203:
	;
	v1029 = int32(0)
	v1034 = v1029
	v1038 = v1029
	goto L206
L204:
	;
	v1083 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 1))))
	v1085 = v1083 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v1085&int32(255)) {
		goto L176
	} else {
		goto L215
	}
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4))) = v1064
	v1073 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v1064-v1014)<<(uint(int32(2))%32))), 8963936, 4))))
	v1076 = base.I64_extend_i32_u(v1066) + v1073*base.I64_extend_i32_u(v1013)
	if v788&int32(255) == int32(45) {
		goto L212
	} else {
		goto L213
	}
L206:
	;
	v1046 = v1034 + v1014
	v1047 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 0, 1))))
	v1051 = (v1047 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v1051) {
		v1064 = v1046
		v1066 = v1038
		goto L205
	} else {
		goto L208
	}
L207:
	;
	if v859 != v1028 {
		goto L204
	} else {
		goto L210
	}
L208:
	;
	v1056 = v1038*int32(10) + v1051
	v1058 = v1034 + int32(1)
	v1059 = v1014 + v1058
	if v1059 != v1028 {
		v1034 = v1058
		v1038 = v1056
		goto L206
	} else {
		goto L209
	}
L209:
	;
	goto L207
L210:
	;
	if v1058 == int32(9) {
		goto L176
	} else {
		goto L211
	}
L211:
	;
	v1064 = v1059
	v1066 = v1056
	goto L205
L212:
	;
	v1082 = int64(0) - v1076
	goto L214
L213:
	;
	v1082 = v1076
	goto L214
L214:
	;
	v1241 = v1082
	goto L145
L215:
	;
	v1090 = v1058 + v1014
	v1092 = v1090 + int32(1)
	if v1092 == v859 {
		goto L175
	} else {
		goto L216
	}
L216:
	;
	v1094 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092)), 0, 1))))
	v1096 = v1094 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v1096&int32(255)) {
		goto L175
	} else {
		goto L217
	}
L217:
	;
	v1102 = v1090 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4))) = v1102
	if v1102 != v859 {
		goto L219
	} else {
		goto L220
	}
L218:
	;
	v1116 = v1096 + v1085*int32(10)
	if v1013 != v911 {
		goto L225
	} else {
		goto L226
	}
L219:
	;
	v1105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 0, 1))))
	if base.Ui32((v1105-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L174
	} else {
		goto L222
	}
L220:
	;
	goto L221
L221:
	;
	if base.Ui32(v911) < base.Ui32(v1013) {
		goto L174
	} else {
		goto L224
	}
L222:
	;
	if base.Ui32(v1013) <= base.Ui32(v911) {
		goto L218
	} else {
		goto L223
	}
L223:
	;
	goto L174
L224:
	;
	goto L218
L225:
	;
	v1241 = base.I64_extend_i32_u(v1056)*int64(100) + base.I64_extend_i32_u(v1013)*int64(100000000000) + base.I64_extend_i32_u(v1116)&int64(255)
	goto L145
L226:
	;
	if base.Ui32(v910) < base.Ui32(v1056) {
		goto L174
	} else {
		goto L227
	}
L227:
	;
	if v1056 != v910 {
		goto L225
	} else {
		goto L228
	}
L228:
	;
	if base.Ui32(v912) < base.Ui32(v1116&int32(255)) {
		goto L174
	} else {
		goto L229
	}
L229:
	;
	goto L225
L230:
	;
	v1158 = base.I64_extend_i32_s(int32(0) - v1138)
	goto L232
L231:
	;
	v1158 = base.I64_extend_i32_u(v1138)
	goto L232
L232:
	;
	v1241 = v1158
	goto L145
L233:
	;
	v1172 = int64(0) - v1166
	goto L235
L234:
	;
	v1172 = v1166
	goto L235
L235:
	;
	v1241 = v1172
	goto L145
L236:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v1185) {
		goto L174
	} else {
		goto L239
	}
L237:
	;
	v1194 = v1185
	goto L238
L238:
	;
	v1241 = v1194
	goto L145
L239:
	;
	v1194 = int64(0) - v1185
	goto L238
L240:
	;
	v1206 = int64(-9223372036854775807 - 1)
	goto L242
L241:
	;
	v1206 = int64(-1)
	goto L242
L242:
	;
	v1241 = v1206
	goto L145
L243:
	;
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(8))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v1252)), 0, 8))) = v1249
	v1256 = v737 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4))) = v1256
	v1264 = v1256
	v1275 = v220
	v1278 = v217
	goto L7
L244:
	;
	if base.Ui64(int64(2)) < base.Ui64(v1241) {
		v1249 = v1241
		goto L243
	} else {
		goto L245
	}
L245:
	;
	v1248 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1241))), 16762904, 1))))
	v1249 = v1248
	goto L243
L246:
	;
	if base.Ui32(v1278) < base.Ui32(l4) {
		v51 = v1264
		v53 = v1284
		v55 = v1275
		v59 = v1278
		goto L4
	} else {
		goto L247
	}
L247:
	;
	v1336 = v1283
	goto L1
L248:
	;
	v1336 = int32(1)
	goto L1
}
func F__ZNK11Lex_trim_st26make_item_func_trim_oracleEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int64
	_ = v149
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170, v170__h uint64
	_, _ = v170, v170__h
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v206 int64
	_ = v206
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v226, v226__h uint64
	_, _ = v226, v226__h
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int64
	_ = v260
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v280, v280__h uint64
	_, _ = v280, v280__h
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v314 int64
	_ = v314
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v334, v334__h uint64
	_, _ = v334, v334__h
	var v348 int32
	_ = v348
	v3 = int32(0)
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v9 != 0 {
		switch v8 {
		case 0:
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v72 = F_alloc_root(m, v70, int32(176))
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v79 = m.ExcPending
				if v79 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v72 == int32(0) {
					v348 = v3
					return v348
				} else {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v84 = F__ZN4ItemC2EP3THD(m, v72, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 96, 4))) = int32(2)
					v87 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 80, 4))) = v87
					v89 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 112, 1))) = uint8(v89)
					v91 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 104, 8))) = v91
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 92, 4))) = v83
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 88, 4))) = v82
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 120, 8))) = v91
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(16360184)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 84, 4))) = v84 + int32(88)
					v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 68, 2))))
					v104 = v102 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 68, 2))) = uint16(v104)
					v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 70, 2))))
					v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 70, 2))))
					v108 = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 128, 4))) = v108
					v110 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 2))) = uint16(v110)
					v112, v112__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v84, int32(132), v112, v112__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 148, 2))) = uint16(v87)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 152, 4))) = v108
					base.Simd_p_v128_store(m, v84, int32(156), v6, v6__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 172, 2))) = uint16(v87)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = int32(16345468)
					v125 = v106 | v107
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 70, 2))) = uint16(v125)
					return v84
				}
			}
		case 1:
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v130 = F_alloc_root(m, v128, int32(176))
			mBase = m.M
			v131 = m.ExcPending
			if v131 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v137 = m.ExcPending
				if v137 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v130 == int32(0) {
					v348 = v3
					return v348
				} else {
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v142 = F__ZN4ItemC2EP3THD(m, v130, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 96, 4))) = int32(2)
					v145 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 80, 4))) = v145
					v147 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 112, 1))) = uint8(v147)
					v149 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 104, 8))) = v149
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 92, 4))) = v141
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 88, 4))) = v140
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 120, 8))) = v149
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = int32(16360184)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 84, 4))) = v142 + int32(88)
					v160 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 68, 2))))
					v162 = v160 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 68, 2))) = uint16(v162)
					v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 70, 2))))
					v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 70, 2))))
					v166 = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 128, 4))) = v166
					v168 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 2))) = uint16(v168)
					v170, v170__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v142, int32(132), v170, v170__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 148, 2))) = uint16(v145)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 152, 4))) = v166
					base.Simd_p_v128_store(m, v142, int32(156), v6, v6__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 172, 2))) = uint16(v145)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = int32(16349224)
					v183 = v164 | v165
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 70, 2))) = uint16(v183)
					return v142
				}
			}
		case 2:
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v12 = F_alloc_root(m, v10, int32(176))
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v12 == int32(0) {
					v348 = v3
					return v348
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v26 = F__ZN4ItemC2EP3THD(m, v12, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4))) = int32(2)
					v29 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 80, 4))) = v29
					v31 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 1))) = uint8(v31)
					v33 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 104, 8))) = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4))) = v25
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4))) = v24
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 120, 8))) = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16360184)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4))) = v26 + int32(88)
					v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 2))))
					v46 = v44 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 2))) = uint16(v46)
					v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 70, 2))))
					v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 70, 2))))
					v50 = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 4))) = v50
					v52 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 2))) = uint16(v52)
					v54, v54__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v26, int32(132), v54, v54__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 148, 2))) = uint16(v29)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 152, 4))) = v50
					base.Simd_p_v128_store(m, v26, int32(156), v6, v6__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 172, 2))) = uint16(v29)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16817416)
					v67 = v48 | v49
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 70, 2))) = uint16(v67)
					return v26
				}
			}
		default:
			v348 = v3
			return v348
		}
	} else {
		switch v8 {
		case 0:
			v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v242 = F_alloc_root(m, v240, int32(176))
			mBase = m.M
			v243 = m.ExcPending
			if v243 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v249 = m.ExcPending
				if v249 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v242 == int32(0) {
					v348 = v3
					return v348
				} else {
					v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v253 = F__ZN4ItemC2EP3THD(m, v242, l1)
					mBase = m.M
					v254 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 96, 4))) = v254
					v256 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 80, 4))) = v256
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 112, 1))) = uint8(v254)
					v260 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 104, 8))) = v260
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 88, 4))) = v252
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 120, 8))) = v260
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4))) = int32(16360184)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 84, 4))) = v253 + int32(88)
					v270 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 68, 2))))
					v272 = v270 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 68, 2))) = uint16(v272)
					v274 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 70, 2))))
					v275 = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 128, 4))) = v275
					v277 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 8, 2))) = uint16(v277)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 70, 2))) = uint16(v274)
					v280, v280__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v253, int32(132), v280, v280__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 148, 2))) = uint16(v256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 152, 4))) = v275
					base.Simd_p_v128_store(m, v253, int32(156), v6, v6__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 172, 2))) = uint16(v256)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4))) = int32(16345468)
					return v253
				}
			}
		case 1:
			v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v296 = F_alloc_root(m, v294, int32(176))
			mBase = m.M
			v297 = m.ExcPending
			if v297 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v303 = m.ExcPending
				if v303 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v296 == int32(0) {
					v348 = v3
				} else {
					v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v307 = F__ZN4ItemC2EP3THD(m, v296, l1)
					mBase = m.M
					v308 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 96, 4))) = v308
					v310 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 80, 4))) = v310
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 112, 1))) = uint8(v308)
					v314 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 104, 8))) = v314
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 88, 4))) = v306
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 120, 8))) = v314
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = int32(16360184)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 84, 4))) = v307 + int32(88)
					v324 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 68, 2))))
					v326 = v324 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 68, 2))) = uint16(v326)
					v328 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 70, 2))))
					v329 = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 128, 4))) = v329
					v331 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 8, 2))) = uint16(v331)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 70, 2))) = uint16(v328)
					v334, v334__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v307, int32(132), v334, v334__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 148, 2))) = uint16(v310)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 152, 4))) = v329
					base.Simd_p_v128_store(m, v307, int32(156), v6, v6__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 172, 2))) = uint16(v310)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = int32(16349224)
					v348 = v307
				}
				return v348
			}
		case 2:
			v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v188 = F_alloc_root(m, v186, int32(176))
			mBase = m.M
			v189 = m.ExcPending
			if v189 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v195 = m.ExcPending
				if v195 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v188 == int32(0) {
					v348 = v3
					return v348
				} else {
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v199 = F__ZN4ItemC2EP3THD(m, v188, l1)
					mBase = m.M
					v200 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 96, 4))) = v200
					v202 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 80, 4))) = v202
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 112, 1))) = uint8(v200)
					v206 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 104, 8))) = v206
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 88, 4))) = v198
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 120, 8))) = v206
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))) = int32(16360184)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 84, 4))) = v199 + int32(88)
					v216 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 68, 2))))
					v218 = v216 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 68, 2))) = uint16(v218)
					v220 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 70, 2))))
					v221 = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 128, 4))) = v221
					v223 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 2))) = uint16(v223)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 70, 2))) = uint16(v220)
					v226, v226__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v199, int32(132), v226, v226__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 148, 2))) = uint16(v202)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 152, 4))) = v221
					base.Simd_p_v128_store(m, v199, int32(156), v6, v6__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 172, 2))) = uint16(v202)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))) = int32(16817416)
					return v199
				}
			}
		default:
			v348 = v3
			return v348
		}
	}
}
func F__ZNK11Sys_var_bit17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v10 int64
	_ = v10
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v6+int32(1800))), 0, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 1))) = uint8(base.B2i32(v4 == base.B2i32(v5&v10 == int64(0))))
	return l1 + int32(10536)
}
func F__ZNK11Sys_var_set16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int64
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(27400680))), 0, 8)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v10 = F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m, l1, int32(0), v8, v9)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F__ZNK11Sys_var_set17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v5+int32(1800))), 0, 8)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v11 = F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m, l1, int32(0), v9, v10)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		return v11
	}
}
func F__ZNK11Table_ident9append_toEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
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
	var v30 int32
	_ = v30
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v11 != 0 {
		v12 = int32(1)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v14 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v13, v11)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v14 != 0 {
				v30 = v12
				m.G0 = v9 + int32(16)
				return v30
			} else {
				v18 = int32(46)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v18)
				v23 = F__ZN6String6appendEPKcm(m, l2, v9+int32(15), int32(1))
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					if v23 != 0 {
						v30 = v12
						m.G0 = v9 + int32(16)
						return v30
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v28 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v26, v27)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							v30 = v28
							m.G0 = v9 + int32(16)
							return v30
						}
					}
				}
			}
		}
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v28 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, v26, v27)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v30 = v28
			m.G0 = v9 + int32(16)
			return v30
		}
	}
}
func F__ZNK12ReadViewBase15changes_visibleEy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int64
	_ = v43
	var v48 int32
	_ = v48
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(v7) <= base.Ui64(l1) {
		return int32(0)
	} else {
		v11 = int32(1)
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
		if base.Ui64(l1) < base.Ui64(v12) {
			v48 = v11
			return v48
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if v14 == v15 {
				v48 = v11
				return v48
			} else {
				v20 = (v15 - v14) >> (uint(int32(3)) % 32)
				v22 = v14
				for {
					v27 = int32(base.Ui32(v20) >> (uint(int32(1)) % 32))
					v30 = v22 + v27<<(uint(int32(3))%32)
					v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
					v34 = base.B2i32(base.Ui64(v33) < base.Ui64(l1))
					if base.Ui64(v33) < base.Ui64(l1) {
						v35 = v30 + int32(8)
					} else {
						v35 = v22
					}
					if base.Ui64(v33) < base.Ui64(l1) {
						v39 = v20 + (v27 ^ int32(-1))
					} else {
						v39 = v27
					}
					if v39 != 0 {
						v20 = v39
						v22 = v35
						continue
					} else {
						break
					}
					break
				}
				if v35 == v15 {
					return int32(1)
				} else {
					v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
					v48 = base.B2i32(base.Ui64(l1) < base.Ui64(v43))
					return v48
				}
			}
		}
	}
}
func F__ZNK12Sys_var_enum16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(27400680))), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v8<<(uint(int32(2))%32))), 0, 4)))
	return v12
}
func F__ZNK13Binary_string6strstrERKS_j(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v79 int32
	_ = v79
	v10 = int32(-1)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(v11) < base.Ui32(v12+l2) {
		v79 = v10
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v79
L2:
	;
	if v12 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return l2
L4:
	;
	goto L5
L5:
	;
	v20 = v11 - v12 + int32(1)
	if l2 == v20 {
		v79 = v10
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = v22 + v20
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v27 = l2 + v22
	goto L7
L7:
	;
	v37 = v27 + int32(1)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if v26 != v38 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v79 = v37 + (v22 ^ int32(-1))
	goto L1
L9:
	;
	if v37 == v23 {
		v79 = v10
		goto L1
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if v12 == int32(1) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v27 = v37
	goto L7
L13:
	;
	goto L8
L14:
	;
	v46 = int32(1)
	goto L15
L15:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v46)), 0, 1))))
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v46)), 0, 1))))
	if v54 == v56 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v37 != v23 {
		v27 = v37
		goto L7
	} else {
		goto L21
	}
L17:
	;
	v59 = v46 + int32(1)
	if v59 != v12 {
		v46 = v59
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	goto L16
L20:
	;
	goto L13
L21:
	;
	v79 = v10
	goto L1
}
func F__ZNK13select_result19check_simple_selectEv(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	v3 = int32(0)
	F_my_error(m, int32(1322), v3, v3)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return int32(1)
	}
}
func F__ZNK13sp_instr_stmt14get_expr_queryEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v3
	return
}
func F__ZNK14ErrConvDecimal11lex_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v347 int32
	_ = v347
	var v357 int32
	_ = v357
	var v367 int32
	_ = v367
	var v376 int32
	_ = v376
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v528 int32
	_ = v528
	v5 = m.G0
	v6 = int32(16)
	v7 = v5 - v6
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 516, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(512)
	v13 = l1 + int32(4)
	v15 = v7 + int32(12)
	v18 = int32(32)
	v27 = m.G0
	v29 = v27 - v6
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	v35 = base.I32_rem_s(v31-int32(1), int32(9))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v6)), 0, 4)))
	if v31 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v13
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v528
	m.G0 = v7 + int32(16)
	return
L2:
	;
	v161 = v150 & int32(65535)
	if int32(0)-v161 == v30 {
		goto L27
	} else {
		goto L28
	}
L3:
	;
	v150 = int32(0)
	v155 = v38
	goto L2
L4:
	;
	goto L5
L5:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v42 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v101 = base.I32_rem_u_s((v88-int32(1))&int32(65535), int32(9))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101<<(uint(int32(2))%32))), 16035024, 4)))
	if v92 < v104 {
		goto L21
	} else {
		goto L22
	}
L7:
	;
	v88 = v31
	v90 = v38
	v92 = v42
	goto L6
L8:
	;
	goto L9
L9:
	;
	v44 = v38 + int32(4)
	v47 = v31 + (v35 ^ int32(-1))
	v49 = v47 & int32(65535)
	if v49 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v150 = int32(0)
	v155 = v44
	goto L2
L11:
	;
	goto L12
L12:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if v53 != 0 {
		v88 = v47
		v90 = v44
		v92 = v53
		goto L6
	} else {
		goto L13
	}
L13:
	;
	v63 = v49
	v67 = v38 + int32(8)
	goto L15
L14:
	;
	v88 = v71
	v90 = v76 - int32(4)
	v92 = v74
	goto L6
L15:
	;
	v71 = v63 - int32(9)
	v73 = v71 & int32(65535)
	if v73 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v150 = int32(0)
	v155 = v67
	goto L2
L17:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v76 = v67 + int32(4)
	if v74 == int32(0) {
		v63 = v73
		v67 = v76
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	goto L16
L20:
	;
	goto L14
L21:
	;
	v112 = v88
	v113 = v101
	goto L24
L22:
	;
	v136 = v88
	goto L23
L23:
	;
	v150 = v136
	v155 = v90
	goto L2
L24:
	;
	v120 = int32(1)
	v121 = v112 - v120
	v123 = v113 - v120
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
	if v92 < v128 {
		v112 = v121
		v113 = v123
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v136 = v121
	goto L23
L26:
	;
	goto L25
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4))) = int32(0)
	v169 = int32(1)
	v170 = v29 + int32(12)
	goto L29
L28:
	;
	v169 = v161
	v170 = v155
	goto L29
L29:
	;
	v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))))
	goto L31
L31:
	;
	goto L32
L32:
	;
	if base.Ui32(v169) <= base.Ui32(int32(1)) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v177 = int32(1)
	goto L35
L34:
	;
	v177 = v169
	goto L35
L35:
	;
	goto L37
L37:
	;
	goto L38
L38:
	;
	v183 = v172 + (v177 + (base.B2i32(v30 != int32(0)) + v30))
	goto L41
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v226
	v234 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v226)), 0, 1))) = uint8(v234)
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))))
	if v236 != 0 {
		goto L67
	} else {
		goto L68
	}
L41:
	;
	goto L42
L42:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v194 = v192 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v194
	if v183 < v192 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v225 = v30
	v226 = v183
	v228 = v169
	v229 = v30
	goto L39
L53:
	;
	goto L54
L54:
	;
	v197 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 1))))
	v198 = int32(0)
	v199 = v183 - v194
	v204 = v199 - base.B2i32(v30 != v198)&base.B2i32(v30 < v199)
	v205 = v30 - v204
	v206 = base.B2i32(v30 < v204)
	if v30 < v204 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v207 = v198
	goto L57
L56:
	;
	v207 = v205
	goto L57
L57:
	;
	v209 = int32(0)
	if v30 < v204 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v214 = v205
	goto L60
L59:
	;
	v214 = v209
	goto L60
L60:
	;
	goto L61
L61:
	;
	goto L63
L63:
	;
	goto L64
L64:
	;
	goto L66
L66:
	;
	v225 = v207
	v226 = v197 + (v207 + v177 + base.B2i32(v207 != v209))
	v228 = v214 + v169
	v229 = v207
	goto L39
L67:
	;
	v237 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v237)
	v241 = l1 + int32(5)
	goto L69
L68:
	;
	v241 = v13
	goto L69
L69:
	;
	if v229 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v397 = v177 - v228 - base.B2i32(v228 == int32(0))
	if v397 != 0 {
		goto L95
	} else {
		goto L96
	}
L71:
	;
	v244 = v241 + v177
	v245 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))) = uint8(v245)
	v248 = v244 + int32(1)
	if int32(0) < v229 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v252 = int32(0)
	if v252 < v228 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v367 = v248
	goto L74
L74:
	;
	if v225 == v229 {
		goto L70
	} else {
		goto L93
	}
L75:
	;
	v255 = int32(8)
	goto L77
L76:
	;
	v255 = v252
	goto L77
L77:
	;
	v258 = base.I32_div_s(v255+v228, int32(9))
	v264 = v170 + v258<<(uint(int32(2))%32)
	v265 = v229
	v268 = v248
	goto L78
L78:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	v277 = int32(9)
	if base.Ui32(v277) <= base.Ui32(v265) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v367 = v347
	goto L74
L80:
	;
	v280 = v277
	goto L82
L81:
	;
	v280 = v265
	goto L82
L82:
	;
	if v280&int32(1) != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v284 = base.I32_div_s(v276, int32(100000000))
	v286 = v284 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v286)
	v288 = int32(1)
	v298 = v268 + v288
	v299 = (v284*int32(-100000000) + v276) * int32(10)
	v300 = v280 - v288
	goto L85
L84:
	;
	v298 = v268
	v299 = v276
	v300 = v280
	goto L85
L85:
	;
	if v265 != int32(1) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v309 = v298
	v310 = v299
	v313 = v300
	goto L89
L87:
	;
	v347 = v298
	goto L88
L88:
	;
	v357 = int32(9)
	if v357 < v265 {
		v264 = v264 + int32(4)
		v265 = v265 - v357
		v268 = v347
		goto L78
	} else {
		goto L92
	}
L89:
	;
	v318 = base.I32_div_s(v310, int32(100000000))
	v319 = int32(48)
	v320 = v318 + v319
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))) = uint8(v320)
	v326 = v318*int32(-100000000) + v310
	v328 = base.I32_div_s(v326, int32(10000000))
	v330 = v328 + v319
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+int32(1))), 0, 1))) = uint8(v330)
	v337 = int32(2)
	v338 = v309 + v337
	v340 = v313 - v337
	if v340 != 0 {
		v309 = v338
		v310 = v328*int32(-1000000000) + v326*int32(100)
		v313 = v340
		goto L89
	} else {
		goto L91
	}
L90:
	;
	v347 = v338
	goto L88
L91:
	;
	goto L90
L92:
	;
	goto L79
L93:
	;
	v376 = v225 - v229
	if v376 == int32(0) {
		goto L70
	} else {
		goto L94
	}
L94:
	;
	base.MemoryFill(m, v367, v18, v376)
	goto L70
L95:
	;
	if v397 != 0 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	v400 = v241
	goto L97
L97:
	;
	if v228 != 0 {
		goto L102
	} else {
		goto L103
	}
L98:
	;
	base.MemoryFill(m, v241, v18, v397)
	goto L100
L99:
	;
	goto L100
L100:
	;
	v400 = v241 + v397
	goto L97
L101:
	;
	goto L1
L102:
	;
	if v228 <= int32(0) {
		goto L101
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v511 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 1))) = uint8(v511)
	goto L101
L105:
	;
	v407 = base.I32_div_u_s(v228+int32(8), int32(9))
	v411 = v400 + v228
	v413 = v170 + v407<<(uint(int32(2))%32)
	v419 = v228
	goto L106
L106:
	;
	v426 = v413 - int32(4)
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	v428 = int32(9)
	if base.Ui32(v428) <= base.Ui32(v419) {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	goto L101
L108:
	;
	if v419 != int32(1) {
		goto L115
	} else {
		goto L116
	}
L109:
	;
	v431 = v428
	goto L111
L110:
	;
	v431 = v419
	goto L111
L111:
	;
	if v431&int32(1) == int32(0) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v448 = v411
	v449 = v427
	v450 = v431
	goto L108
L113:
	;
	goto L114
L114:
	;
	v436 = int32(1)
	v437 = v411 - v436
	v439 = base.I32_div_s(v427, int32(10))
	v444 = v439*int32(246) + v427 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 1))) = uint8(v444)
	v448 = v437
	v449 = v439
	v450 = v431 - v436
	goto L108
L115:
	;
	v461 = v449
	v462 = v448 - int32(2)
	v465 = v450
	goto L118
L116:
	;
	v493 = v448
	goto L117
L117:
	;
	v507 = int32(9)
	if v507 < v419 {
		v411 = v493
		v413 = v426
		v419 = v419 - v507
		goto L106
	} else {
		goto L121
	}
L118:
	;
	v470 = base.I32_div_s(v461, int32(10))
	v472 = base.I32_div_s(v461, int32(100))
	v473 = int32(246)
	v476 = int32(48)
	v477 = v470 + v472*v473 + v476
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 1))) = uint8(v477)
	v485 = v470*v473 + v461 + v476
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462+int32(1))), 0, 1))) = uint8(v485)
	v487 = int32(2)
	v488 = v462 - v487
	v490 = v465 - v487
	if v490 != 0 {
		v461 = v472
		v462 = v488
		v465 = v490
		goto L118
	} else {
		goto L120
	}
L119:
	;
	v493 = v488 + int32(2)
	goto L117
L120:
	;
	goto L119
L121:
	;
	goto L107
}
func F__ZNK14Sys_var_mybool17default_value_ptrEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 1))) = uint8(v3)
	return l1 + int32(10536)
}
func F__ZNK14Sys_var_plugin17default_value_ptrEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v11 == v3 {
		v42 = v3
		m.G0 = v8 + int32(16)
		return v42
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v11
		v15 = F_strlen(m, v11)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v15
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		if v17 == int32(1) {
			v23 = F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb(m, l1, v8+int32(8), int32(0))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v31 = v23
				v32 = F__Z11plugin_lockP3THDP13st_plugin_int(m, l1, v31)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					if v32 == int32(0) {
						v42 = v3
						m.G0 = v8 + int32(16)
						return v42
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
						v39 = F_strmake_root(m, v36, v37, v38)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							v42 = v39
							m.G0 = v8 + int32(16)
							return v42
						}
					}
				}
			}
		} else {
			v29 = F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m, l1, v8+int32(8), v17)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				v31 = v29
				v32 = F__Z11plugin_lockP3THDP13st_plugin_int(m, l1, v31)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					if v32 == int32(0) {
						v42 = v3
						m.G0 = v8 + int32(16)
						return v42
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
						v39 = F_strmake_root(m, v36, v37, v38)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							v42 = v39
							m.G0 = v8 + int32(16)
							return v42
						}
					}
				}
			}
		}
	}
}
func F__ZNK14Sys_var_struct17default_value_ptrEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	if v4 == int32(0) {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v9)), 0, 4)))
		return v11
	}
}
func F__ZNK14sp_instr_cpush10is_invalidEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 1))))
	return v2
}
func F__ZNK15SORT_FIELD_ATTR16pack_sort_stringEPhPK13Binary_stringPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = v11 + v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v13) < base.Ui32(v12) {
		v15 = m.G1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16536, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16536, 8))) = v19 + int64(1)
		v23 = v13 - v11
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v26 = v23
		v27 = v23 + v24
	} else {
		v26 = v10
		v27 = v12
	}
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	switch v28 - int32(1) {
	case 0:
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v27)
	case 1:
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v27)
	case 2:
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v27)
		v35 = int32(base.Ui32(v27) >> (uint(int32(16)) % 32))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v35)
	case 3:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v27
	default:
	}
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v39 = l1 + v38
	if v26 != 0 {
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		base.MemoryCopy(m, v39, v40, v26)
	} else {
	}
	v42 = v26 + v39
	if l3 != int32(18519724) {
		v132 = v42
	} else {
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		switch v45 {
		case 0:
			v132 = v42
		case 1:
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v10)
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v132 = v42 + v130
		case 2:
			v47 = int32(8)
			v53 = v10<<(uint(v47)%32) | int32(base.Ui32(v10&int32(65280))>>(uint(v47)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v53)
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v132 = v42 + v130
		case 3:
			v56 = int32(base.Ui32(v10) >> (uint(int32(16)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v56)
			v58 = int32(8)
			v64 = v10<<(uint(v58)%32) | int32(base.Ui32(v10&int32(65280))>>(uint(v58)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 2))) = uint16(v64)
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v132 = v42 + v130
		case 4:
			v71 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(base.Ui32((v10^base.I32_rotr(v10, int32(16)))&int32(-16711936))>>(uint(v71)%32)) ^ base.I32_rotr(v10, v71)
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v132 = v42 + v130
		case 5:
			v77 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v77)
			v84 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 4))) = int32(base.Ui32((v10^base.I32_rotr(v10, int32(16)))&int32(-16711936))>>(uint(v84)%32)) ^ base.I32_rotr(v10, v84)
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v132 = v42 + v130
		case 6:
			v90 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v90)
			v97 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 4))) = int32(base.Ui32((v10^base.I32_rotr(v10, int32(16)))&int32(-16711936))>>(uint(v97)%32)) ^ base.I32_rotr(v10, v97)
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v132 = v42 + v130
		case 7:
			v103 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))) = uint8(v103)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v103)
			v112 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 3, 4))) = int32(base.Ui32((v10^base.I32_rotr(v10, int32(16)))&int32(-16711936))>>(uint(v112)%32)) ^ base.I32_rotr(v10, v112)
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v132 = v42 + v130
		case 8:
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 7, 1))) = uint8(v10)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(0)
			v122 = int32(base.Ui32(v10) >> (uint(int32(8)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 6, 1))) = uint8(v122)
			v125 = int32(base.Ui32(v10) >> (uint(int32(16)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 5, 1))) = uint8(v125)
			v128 = int32(base.Ui32(v10) >> (uint(int32(24)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 1))) = uint8(v128)
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v132 = v42 + v130
		default:
			v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v132 = v42 + v130
		}
	}
	return v132 - l1
}
func F__ZNK15Sys_var_flagset16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int64
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(27400680))), 0, 8)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v9 = F__Z17flagset_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m, l1, v7, v8)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F__ZNK15Sys_var_integerIiLm3EL20enum_mysql_show_type10EE17default_value_ptrEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10536, 4))) = uint32(v3)
	return l1 + int32(10536)
}
func F__ZNK17Frame_range_n_top29is_outside_computation_boundsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 117, 1))))
	return v2
}
func F__ZNK18Select_materialize19view_structure_onlyEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 68, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZNK18cmp_item_timestamp7compareEPK8cmp_item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v75 int64
	_ = v75
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	v4 = int32(12)
	v5 = l0 + v4
	v7 = l1 + v4
	v8 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v18 == v19 {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v23 = F_memcmp(m, v21, v22, v18)
		mBase = m.M
		v95 = v23
	} else {
		if v18 != 0 {
			v24 = int32(1)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v27 = v18 - int32(5)
			if base.Ui32(v27) < base.Ui32(int32(3)) {
				v35 = v27<<(uint(v24)%32) + int32(2)
			} else {
				v35 = int32(0)
			}
			F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m, v16, v25, v35)
			mBase = m.M
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
			if v38 == int32(0) {
				if v37 != 0 {
					v95 = v24
				} else {
					v87 = v8
					v95 = int32(0) - v87
				}
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
				v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
				v51 = v41
				v52 = v38
				v53 = v42
				v54 = base.B2i32(v37 == int32(0))
				v55 = int32(1)
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
				v58 = v52 - int32(5)
				if base.Ui32(v58) < base.Ui32(int32(3)) {
					v66 = v58<<(uint(v55)%32) + int32(2)
				} else {
					v66 = int32(0)
				}
				F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m, v16, v56, v66)
				mBase = m.M
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				if v54 == int32(0) {
					if v68 == int32(0) {
						v95 = v55
					} else {
						v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
						if v53 < v75 {
							v95 = int32(-1)
						} else {
							if v75 < v53 {
								v95 = v55
							} else {
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
								if base.Ui32(v51) < base.Ui32(v80) {
									v95 = int32(-1)
								} else {
									v95 = base.B2i32(base.Ui32(v80) < base.Ui32(v51))
								}
							}
						}
					}
				} else {
					v87 = base.B2i32(v68 != int32(0))
					v95 = int32(0) - v87
				}
			}
		} else {
			if v19 == int32(0) {
				v87 = v8
				v95 = int32(0) - v87
			} else {
				v51 = v8
				v52 = v19
				v53 = int64(0)
				v54 = int32(1)
				v55 = int32(1)
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
				v58 = v52 - int32(5)
				if base.Ui32(v58) < base.Ui32(int32(3)) {
					v66 = v58<<(uint(v55)%32) + int32(2)
				} else {
					v66 = int32(0)
				}
				F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m, v16, v56, v66)
				mBase = m.M
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
				if v54 == int32(0) {
					if v68 == int32(0) {
						v95 = v55
					} else {
						v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
						if v53 < v75 {
							v95 = int32(-1)
						} else {
							if v75 < v53 {
								v95 = v55
							} else {
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
								if base.Ui32(v51) < base.Ui32(v80) {
									v95 = int32(-1)
								} else {
									v95 = base.B2i32(base.Ui32(v80) < base.Ui32(v51))
								}
							}
						}
					}
				} else {
					v87 = base.B2i32(v68 != int32(0))
					v95 = int32(0) - v87
				}
			}
		}
	}
	m.G0 = v16 + int32(16)
	return v95
}
func F__ZNK19Lex_exact_collation41raise_if_conflicts_with_context_collationERK21Lex_context_collationb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v72 int32
	_ = v72
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	v7 = m.G0
	v9 = v7 - int32(336)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v11 == int32(18966860) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 1))))
		if v16&int32(32) != 0 {
			v195 = int32(0)
			m.G0 = v9 + int32(336)
			return v195
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
			if l2 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = int32(8728343)
				v24 = int32(8926057)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v24
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v24
				F_my_error(m, int32(1302), int32(0), v9+int32(16))
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v195 = int32(1)
					m.G0 = v9 + int32(336)
					return v195
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v19
				v39 = int32(8926057)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(8728343)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v39
				F_my_error(m, int32(1302), int32(0), v9)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					v195 = int32(1)
					m.G0 = v9 + int32(336)
					return v195
				}
			}
		}
	} else {
		if v11 == int32(18966748) {
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 1))))
			if v54&int32(16) != 0 {
				v195 = int32(0)
				m.G0 = v9 + int32(336)
				return v195
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 24, 4)))
				if l2 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4))) = int32(8718244)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = int32(8951523)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = v57
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4))) = int32(8926057)
					F_my_error(m, int32(1302), int32(0), v9+int32(48))
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						return int32(0)
					} else {
						v195 = int32(1)
						m.G0 = v9 + int32(336)
						return v195
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v57
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(8926057)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = int32(8718244)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(8951523)
					F_my_error(m, int32(1302), int32(0), v9+int32(32))
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						return int32(0)
					} else {
						v195 = int32(1)
						m.G0 = v9 + int32(336)
						return v195
					}
				}
			}
		} else {
			v89 = v9 + int32(120)
			v90 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v90)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 140, 4))) = int32(663)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 136, 4))) = int32(664)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 132, 4))) = int32(665)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 128, 4))) = int32(666)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 148, 4))) = int32(667)
			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519680, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 144, 4))) = v103
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 108, 4)))
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 56, 4)))
			m.T0[v111].(func(*base.Module, int32, int32, int32))(m, v9+int32(112), v108, int32(1))
			mBase = m.M
			v113 = m.ExcPending
			if v113 != 0 {
				return int32(0)
			} else {
				v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 16, 4)))
				v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 4))) = v115
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = v114
				v124 = F_my_snprintf(m, v9+int32(272), int32(64), int32(8505723), v9+int32(96))
				mBase = m.M
				v125 = m.ExcPending
				if v125 != 0 {
					return int32(0)
				} else {
					v126 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 1))) = uint8(v126)
					v133 = F_my_collation_get_by_name(m, v9+int32(120), v9+int32(272), v126)
					mBase = m.M
					v134 = m.ExcPending
					if v134 != 0 {
						return int32(0)
					} else {
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v133 == v135 {
							v195 = base.B2i32(v135 != v133)
							m.G0 = v9 + int32(336)
							return v195
						} else {
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 24, 4)))
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v138 == int32(18966860) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 276, 4))) = int32(7)
								v143 = int32(8728343)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v143
								v161 = v143
								if l2 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = v161
									v165 = int32(8926057)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v165
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v137
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v165
									F_my_error(m, int32(1302), int32(0), v9+int32(80))
									mBase = m.M
									v175 = m.ExcPending
									if v175 != 0 {
										return int32(0)
									} else {
										v195 = base.B2i32(v135 != v133)
										m.G0 = v9 + int32(336)
										return v195
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = v137
									v177 = int32(8926057)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v177
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v161
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4))) = v177
									F_my_error(m, int32(1302), int32(0), v9-int32(-64))
									mBase = m.M
									v187 = m.ExcPending
									if v187 != 0 {
										return int32(0)
									} else {
										v195 = base.B2i32(v135 != v133)
										m.G0 = v9 + int32(336)
										return v195
									}
								}
							} else {
								if v138 == int32(18966748) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 276, 4))) = int32(6)
									v150 = int32(8718244)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4))) = v150
									v161 = v150
									if l2 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = v161
										v165 = int32(8926057)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v165
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v137
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v165
										F_my_error(m, int32(1302), int32(0), v9+int32(80))
										mBase = m.M
										v175 = m.ExcPending
										if v175 != 0 {
											return int32(0)
										} else {
											v195 = base.B2i32(v135 != v133)
											m.G0 = v9 + int32(336)
											return v195
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = v137
										v177 = int32(8926057)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v177
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v161
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4))) = v177
										F_my_error(m, int32(1302), int32(0), v9-int32(-64))
										mBase = m.M
										v187 = m.ExcPending
										if v187 != 0 {
											return int32(0)
										} else {
											v195 = base.B2i32(v135 != v133)
											m.G0 = v9 + int32(336)
											return v195
										}
									}
								} else {
									v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 108, 4)))
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 56, 4)))
									m.T0[v157].(func(*base.Module, int32, int32, int32))(m, v9+int32(272), v138, int32(1))
									mBase = m.M
									v159 = m.ExcPending
									if v159 != 0 {
										return int32(0)
									} else {
										v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 272, 4)))
										v161 = v160
										if l2 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = v161
											v165 = int32(8926057)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v165
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v137
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v165
											F_my_error(m, int32(1302), int32(0), v9+int32(80))
											mBase = m.M
											v175 = m.ExcPending
											if v175 != 0 {
												return int32(0)
											} else {
												v195 = base.B2i32(v135 != v133)
												m.G0 = v9 + int32(336)
												return v195
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = v137
											v177 = int32(8926057)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = v177
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = v161
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4))) = v177
											F_my_error(m, int32(1302), int32(0), v9-int32(-64))
											mBase = m.M
											v187 = m.ExcPending
											if v187 != 0 {
												return int32(0)
											} else {
												v195 = base.B2i32(v135 != v133)
												m.G0 = v9 + int32(336)
												return v195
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
func F__ZNK19TRP_INDEX_INTERSECT16trace_basic_infoEP5PARAMP18Json_writer_object(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = F__ZN11Json_writer10add_memberEPKc(m, v14, int32(8631775))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10300, 4)))
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	return
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v18, int32(8455627))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	goto L3
L7:
	;
	v51 = v11 + int32(4)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v55 = v52
	goto L16
L8:
	;
	v33 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16762568)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v37
	if v37 == v33 {
		v49 = v33
		goto L7
	} else {
		goto L13
	}
L9:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4)))
	if v23 == int32(0) {
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v26 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))) = uint8(v26)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(16762568)
	v49 = v26
	goto L7
L12:
	;
	goto L11
L13:
	;
	v44 = F__ZN11Json_writer10add_memberEPKc(m, v37, int32(8609132))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L14
	}
L14:
	;
	F__ZN11Json_writer11start_arrayEv(m, v37)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v49 = v37
	goto L7
L16:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v61 == v55 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	m.G0 = v11 + int32(32)
	return
L18:
	;
	goto L17
L19:
	;
	if v49 == int32(0) {
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L28
L22:
	;
	goto L23
L23:
	;
	F__ZN11Json_writer9end_arrayEv(m, v49)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L4
	} else {
		goto L27
	}
L26:
	;
	goto L18
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10300, 4)))
	if v73 != 0 {
		goto L33
	} else {
		goto L34
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16257352)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v119 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L30:
	;
	v108 = int32(m.ExcTag)
	v109 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v114 = F__ZN17Json_writer_arrayD2Ev(m, v11+int32(16))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L4
	} else {
		goto L44
	}
L31:
	;
	goto L39
L32:
	;
	v83 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))) = uint8(v83)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16257352)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v87
	if v87 == v83 {
		goto L31
	} else {
		goto L37
	}
L33:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4)))
	if v74 == int32(0) {
		goto L32
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 1))) = uint8(v77)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(16257352)
	goto L31
L36:
	;
	goto L35
L37:
	;
	F__ZN11Json_writer12start_objectEv(m, v87)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L30
	} else {
		goto L38
	}
L38:
	;
	goto L31
L39:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 12, 4)))
	m.T0[v97].(func(*base.Module, int32, int32, int32))(m, v95, l1, v11)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L29
L41:
	;
	v100 = int32(m.ExcTag)
	v101 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v104 = F__ZN18Json_writer_objectD2Ev(m, v11)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L30
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	{
		m.ExcTag = uint32(v100)
		m.ExcVals[0] = uint64(v101)
		m.ExcPending = 1
	}
	goto L30
L44:
	;
	{
		m.ExcTag = uint32(v108)
		m.ExcVals[0] = uint64(v109)
		m.ExcPending = 1
	}
	goto L4
L45:
	;
	v55 = v55 + int32(4)
	goto L16
L46:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 1))))
	if v122&int32(1) != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	goto L48
L48:
	;
	F__ZN11Json_writer10end_objectEv(m, v119)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L45
L50:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L4
	} else {
		goto L52
	}
L51:
	;
	goto L49
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZNK19Table_map_log_event8is_validEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1136, 4)))
	return base.B2i32(v2 != int32(0))
}
func F__ZNK20Write_rows_log_event21get_general_type_codeEv(m *base.Module, l0 int32) int32 {
	return int32(30)
}
func F__ZNK22sp_instr_set_case_expr14get_expr_queryEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v3
	return
}
func F__ZNK23Frame_positional_cursor15get_curr_rownumEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 32, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int64)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int64(0)
	} else {
		return v5
	}
}
func F__ZNK25Sp_rcontext_handler_local15get_name_prefixEv(m *base.Module, l0 int32) int32 {
	return int32(16784352)
}
func F__ZNK26Timestamp_or_zero_datetime7to_TIMEEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v5 == int32(1) {
		v9, v9__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l2, int32(16), v9, v9__h)
		base.Simd_p_v128_store(m, l2, int32(0), v9, v9__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(1)
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v20 = F__ZN3THD17timestamp_to_TIMEEP13st_mysql_timelm11date_mode_t(m, l1, l2, v18, v19, l3)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			return v20
		}
	}
}
func F__ZNK27Default_object_creation_ctx17create_backup_ctxEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	v4 = F__Znwm(m, int32(12))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(16841940)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v10
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2500, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = v12
		return v4
	}
}
func F__ZNK27sp_instr_cursor_copy_struct10is_invalidEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))))
	return (v2 ^ int32(-1)) & int32(1)
}
func F__ZNK29Func_handler_str_to_date_date8get_dateEP3THDP17Item_handled_funcP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 880, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, l1, l3, l4, int32(0))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F__ZNK30Frame_range_current_row_bottom15get_curr_rownumEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v2 != 0 {
		v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
		return v3
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v9 = base.I32_div_u_s(v5-v6, v8)
		return base.I64_extend_i32_u(v9)
	}
}
func F__ZNK30Item_func_json_object_to_array12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(256))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16258368)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16277044)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16360184)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16729352)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v73
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 2))) = uint16(v36)
			v79 = int32(152)
			base.MemoryCopy(m, v9+v79, l0+v79, int32(104))
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v85
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK32Item_nodeset_func_elementbyindex12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v99 int64
	_ = v99
	var v101 int32
	_ = v101
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(792))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16258368)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16277044)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16360184)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16706664)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v67
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 2))) = uint16(v36)
			v77 = int32(146)
			v81 = int32(192)
			base.MemoryCopy(m, v9+v77, l0+v77, v81)
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 340, 4))) = v83
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 344, 4))) = v85
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 352, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 348, 4))) = v87
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 356, 2))) = uint16(v36)
			v93 = int32(358)
			base.MemoryCopy(m, v9+v93, l0+v93, v81)
			v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 568, 8))) = v99
			v101 = int32(552)
			base.Simd_p_fx303(m, l0, v9)
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 576, 4))) = v105
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 580, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 580, 4))) = v107
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 588, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 584, 4))) = v109
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 592, 2))) = uint16(v36)
			v115 = int32(594)
			base.MemoryCopy(m, v9+v115, l0+v115, v81)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16700844)
			v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v123
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK32Item_nodeset_to_const_comparator12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(352))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16258368)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16277044)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16360184)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = int32(16711248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16710348)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 136, 4))) = v71
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 4))) = v73
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 144, 4))) = v75
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 2))) = uint16(v36)
			v81 = int32(154)
			base.MemoryCopy(m, v9+v81, l0+v81, int32(192))
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v87
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK39Func_handler_date_add_interval_datetime18fix_length_and_decEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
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
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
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
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int64
	_ = v101
	var v105 int64
	_ = v105
	var v107 int64
	_ = v107
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 284, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, v9)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4)))
			v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v9)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 260, 4)))
				v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, v22, v13, v9)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v35 = v26
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
					if v38 == int32(8) {
						if base.Ui32(int32(7)) <= base.Ui32(v35) {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v67 = m.G1
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
							v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								if v73 != 0 {
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
									v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 260, 4)))
										v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											return int32(0)
										} else {
											v92 = v81
											v94 = v92 & int32(65535)
											if base.Ui32(int32(6)) <= base.Ui32(v94) {
												v97 = int32(6)
											} else {
												v97 = v94
											}
											if v94 != 0 {
												v101 = int64(20)
											} else {
												v101 = int64(19)
											}
											v105 = base.I64_extend_i32_u(v97)
											v107 = v101
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
											return int32(0)
										}
									}
								} else {
									v83 = int32(6)
									v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
									if base.Ui32(v83) <= base.Ui32(v84) {
										v87 = v83
									} else {
										v87 = v84
									}
									v92 = v87
									v94 = v92 & int32(65535)
									if base.Ui32(int32(6)) <= base.Ui32(v94) {
										v97 = int32(6)
									} else {
										v97 = v94
									}
									if v94 != 0 {
										v101 = int64(20)
									} else {
										v101 = int64(19)
									}
									v105 = base.I64_extend_i32_u(v97)
									v107 = v101
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
									return int32(0)
								}
							}
						} else {
							v105 = int64(6)
							v107 = int64(20)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
							return int32(0)
						}
					} else {
						if v38&int32(-4) == int32(16) {
							if base.Ui32(int32(7)) <= base.Ui32(v35) {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
								v67 = m.G1
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
								v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									if v73 != 0 {
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
										v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											return int32(0)
										} else {
											v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 260, 4)))
											v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
											mBase = m.M
											v82 = m.ExcPending
											if v82 != 0 {
												return int32(0)
											} else {
												v92 = v81
												v94 = v92 & int32(65535)
												if base.Ui32(int32(6)) <= base.Ui32(v94) {
													v97 = int32(6)
												} else {
													v97 = v94
												}
												if v94 != 0 {
													v101 = int64(20)
												} else {
													v101 = int64(19)
												}
												v105 = base.I64_extend_i32_u(v97)
												v107 = v101
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
												return int32(0)
											}
										}
									} else {
										v83 = int32(6)
										v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
										if base.Ui32(v83) <= base.Ui32(v84) {
											v87 = v83
										} else {
											v87 = v84
										}
										v92 = v87
										v94 = v92 & int32(65535)
										if base.Ui32(int32(6)) <= base.Ui32(v94) {
											v97 = int32(6)
										} else {
											v97 = v94
										}
										if v94 != 0 {
											v101 = int64(20)
										} else {
											v101 = int64(19)
										}
										v105 = base.I64_extend_i32_u(v97)
										v107 = v101
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
										return int32(0)
									}
								}
							} else {
								v105 = int64(6)
								v107 = int64(20)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
								return int32(0)
							}
						} else {
							if v38 == int32(7) {
								v47 = int32(6)
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
								v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 2))))
								if base.Ui32(v47) <= base.Ui32(v49) {
									v52 = v47
								} else {
									v52 = v49
								}
								if base.Ui32(v52) < base.Ui32(v35) {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
									v67 = m.G1
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
									v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return int32(0)
									} else {
										if v73 != 0 {
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
											v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
											mBase = m.M
											v78 = m.ExcPending
											if v78 != 0 {
												return int32(0)
											} else {
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 260, 4)))
												v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
												mBase = m.M
												v82 = m.ExcPending
												if v82 != 0 {
													return int32(0)
												} else {
													v92 = v81
													v94 = v92 & int32(65535)
													if base.Ui32(int32(6)) <= base.Ui32(v94) {
														v97 = int32(6)
													} else {
														v97 = v94
													}
													if v94 != 0 {
														v101 = int64(20)
													} else {
														v101 = int64(19)
													}
													v105 = base.I64_extend_i32_u(v97)
													v107 = v101
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
													return int32(0)
												}
											}
										} else {
											v83 = int32(6)
											v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
											if base.Ui32(v83) <= base.Ui32(v84) {
												v87 = v83
											} else {
												v87 = v84
											}
											v92 = v87
											v94 = v92 & int32(65535)
											if base.Ui32(int32(6)) <= base.Ui32(v94) {
												v97 = int32(6)
											} else {
												v97 = v94
											}
											if v94 != 0 {
												v101 = int64(20)
											} else {
												v101 = int64(19)
											}
											v105 = base.I64_extend_i32_u(v97)
											v107 = v101
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
											return int32(0)
										}
									}
								} else {
									v54 = int32(6)
									v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 2))))
									if base.Ui32(v54) <= base.Ui32(v55) {
										v58 = v54
									} else {
										v58 = v55
									}
									v92 = v58
									v94 = v92 & int32(65535)
									if base.Ui32(int32(6)) <= base.Ui32(v94) {
										v97 = int32(6)
									} else {
										v97 = v94
									}
									if v94 != 0 {
										v101 = int64(20)
									} else {
										v101 = int64(19)
									}
									v105 = base.I64_extend_i32_u(v97)
									v107 = v101
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
									return int32(0)
								}
							} else {
								if v35 != 0 {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
									v67 = m.G1
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
									v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return int32(0)
									} else {
										if v73 != 0 {
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
											v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
											mBase = m.M
											v78 = m.ExcPending
											if v78 != 0 {
												return int32(0)
											} else {
												v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 260, 4)))
												v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
												mBase = m.M
												v82 = m.ExcPending
												if v82 != 0 {
													return int32(0)
												} else {
													v92 = v81
													v94 = v92 & int32(65535)
													if base.Ui32(int32(6)) <= base.Ui32(v94) {
														v97 = int32(6)
													} else {
														v97 = v94
													}
													if v94 != 0 {
														v101 = int64(20)
													} else {
														v101 = int64(19)
													}
													v105 = base.I64_extend_i32_u(v97)
													v107 = v101
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
													return int32(0)
												}
											}
										} else {
											v83 = int32(6)
											v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
											if base.Ui32(v83) <= base.Ui32(v84) {
												v87 = v83
											} else {
												v87 = v84
											}
											v92 = v87
											v94 = v92 & int32(65535)
											if base.Ui32(int32(6)) <= base.Ui32(v94) {
												v97 = int32(6)
											} else {
												v97 = v94
											}
											if v94 != 0 {
												v101 = int64(20)
											} else {
												v101 = int64(19)
											}
											v105 = base.I64_extend_i32_u(v97)
											v107 = v101
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
											return int32(0)
										}
									}
								} else {
									v105 = int64(0)
									v107 = int64(19)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
									return int32(0)
								}
							}
						}
					}
				}
			}
		} else {
			v28 = int32(6)
			v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 2))))
			if base.Ui32(v28) <= base.Ui32(v29) {
				v32 = v28
			} else {
				v32 = v29
			}
			v35 = v32
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
			if v38 == int32(8) {
				if base.Ui32(int32(7)) <= base.Ui32(v35) {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					v67 = m.G1
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
					v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return int32(0)
					} else {
						if v73 != 0 {
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
							v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
							mBase = m.M
							v78 = m.ExcPending
							if v78 != 0 {
								return int32(0)
							} else {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 260, 4)))
								v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									return int32(0)
								} else {
									v92 = v81
									v94 = v92 & int32(65535)
									if base.Ui32(int32(6)) <= base.Ui32(v94) {
										v97 = int32(6)
									} else {
										v97 = v94
									}
									if v94 != 0 {
										v101 = int64(20)
									} else {
										v101 = int64(19)
									}
									v105 = base.I64_extend_i32_u(v97)
									v107 = v101
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
									return int32(0)
								}
							}
						} else {
							v83 = int32(6)
							v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
							if base.Ui32(v83) <= base.Ui32(v84) {
								v87 = v83
							} else {
								v87 = v84
							}
							v92 = v87
							v94 = v92 & int32(65535)
							if base.Ui32(int32(6)) <= base.Ui32(v94) {
								v97 = int32(6)
							} else {
								v97 = v94
							}
							if v94 != 0 {
								v101 = int64(20)
							} else {
								v101 = int64(19)
							}
							v105 = base.I64_extend_i32_u(v97)
							v107 = v101
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
							return int32(0)
						}
					}
				} else {
					v105 = int64(6)
					v107 = int64(20)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
					return int32(0)
				}
			} else {
				if v38&int32(-4) == int32(16) {
					if base.Ui32(int32(7)) <= base.Ui32(v35) {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v67 = m.G1
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
						v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							if v73 != 0 {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
								v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 260, 4)))
									v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										return int32(0)
									} else {
										v92 = v81
										v94 = v92 & int32(65535)
										if base.Ui32(int32(6)) <= base.Ui32(v94) {
											v97 = int32(6)
										} else {
											v97 = v94
										}
										if v94 != 0 {
											v101 = int64(20)
										} else {
											v101 = int64(19)
										}
										v105 = base.I64_extend_i32_u(v97)
										v107 = v101
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
										return int32(0)
									}
								}
							} else {
								v83 = int32(6)
								v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
								if base.Ui32(v83) <= base.Ui32(v84) {
									v87 = v83
								} else {
									v87 = v84
								}
								v92 = v87
								v94 = v92 & int32(65535)
								if base.Ui32(int32(6)) <= base.Ui32(v94) {
									v97 = int32(6)
								} else {
									v97 = v94
								}
								if v94 != 0 {
									v101 = int64(20)
								} else {
									v101 = int64(19)
								}
								v105 = base.I64_extend_i32_u(v97)
								v107 = v101
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
								return int32(0)
							}
						}
					} else {
						v105 = int64(6)
						v107 = int64(20)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
						return int32(0)
					}
				} else {
					if v38 == int32(7) {
						v47 = int32(6)
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
						v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 2))))
						if base.Ui32(v47) <= base.Ui32(v49) {
							v52 = v47
						} else {
							v52 = v49
						}
						if base.Ui32(v52) < base.Ui32(v35) {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v67 = m.G1
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
							v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								if v73 != 0 {
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
									v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 260, 4)))
										v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											return int32(0)
										} else {
											v92 = v81
											v94 = v92 & int32(65535)
											if base.Ui32(int32(6)) <= base.Ui32(v94) {
												v97 = int32(6)
											} else {
												v97 = v94
											}
											if v94 != 0 {
												v101 = int64(20)
											} else {
												v101 = int64(19)
											}
											v105 = base.I64_extend_i32_u(v97)
											v107 = v101
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
											return int32(0)
										}
									}
								} else {
									v83 = int32(6)
									v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
									if base.Ui32(v83) <= base.Ui32(v84) {
										v87 = v83
									} else {
										v87 = v84
									}
									v92 = v87
									v94 = v92 & int32(65535)
									if base.Ui32(int32(6)) <= base.Ui32(v94) {
										v97 = int32(6)
									} else {
										v97 = v94
									}
									if v94 != 0 {
										v101 = int64(20)
									} else {
										v101 = int64(19)
									}
									v105 = base.I64_extend_i32_u(v97)
									v107 = v101
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
									return int32(0)
								}
							}
						} else {
							v54 = int32(6)
							v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 2))))
							if base.Ui32(v54) <= base.Ui32(v55) {
								v58 = v54
							} else {
								v58 = v55
							}
							v92 = v58
							v94 = v92 & int32(65535)
							if base.Ui32(int32(6)) <= base.Ui32(v94) {
								v97 = int32(6)
							} else {
								v97 = v94
							}
							if v94 != 0 {
								v101 = int64(20)
							} else {
								v101 = int64(19)
							}
							v105 = base.I64_extend_i32_u(v97)
							v107 = v101
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
							return int32(0)
						}
					} else {
						if v35 != 0 {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v67 = m.G1
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(372))), 0, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 284, 4)))
							v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v66)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								if v73 != 0 {
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 92, 4)))
									v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v66)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 260, 4)))
										v81 = m.T0[v80].(func(*base.Module, int32, int32, int32) int32)(m, v77, v70, v66)
										mBase = m.M
										v82 = m.ExcPending
										if v82 != 0 {
											return int32(0)
										} else {
											v92 = v81
											v94 = v92 & int32(65535)
											if base.Ui32(int32(6)) <= base.Ui32(v94) {
												v97 = int32(6)
											} else {
												v97 = v94
											}
											if v94 != 0 {
												v101 = int64(20)
											} else {
												v101 = int64(19)
											}
											v105 = base.I64_extend_i32_u(v97)
											v107 = v101
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
											return int32(0)
										}
									}
								} else {
									v83 = int32(6)
									v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 2))))
									if base.Ui32(v83) <= base.Ui32(v84) {
										v87 = v83
									} else {
										v87 = v84
									}
									v92 = v87
									v94 = v92 & int32(65535)
									if base.Ui32(int32(6)) <= base.Ui32(v94) {
										v97 = int32(6)
									} else {
										v97 = v94
									}
									if v94 != 0 {
										v101 = int64(20)
									} else {
										v101 = int64(19)
									}
									v105 = base.I64_extend_i32_u(v97)
									v107 = v101
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
									return int32(0)
								}
							}
						} else {
							v105 = int64(0)
							v107 = int64(19)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(18519836)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v105 + v107 | v105<<(uint(int64(32))%64)
							return int32(0)
						}
					}
				}
			}
		}
	}
}
func F__ZNK3LEX14get_sp_packageEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	if v2 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v2)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v9
		}
	}
}
func F__ZNK3THD14convert_stringEP19st_mysql_lex_stringPK15charset_info_stPKcmS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	v11 = m.G0
	v13 = v11 - int32(544)
	m.G0 = v13
	v15 = int32(1)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
	v18 = v17 * l4
	v21 = F_alloc_root(m, v16, v18+v15)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v21
		if v21 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
			v72 = v15
			m.G0 = v13 + int32(544)
			return v72
		} else {
			v32 = F_my_convert(m, v21, v18, l2, l3, l4, l5, v13+int32(540))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v32
				v35 = int32(0)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36)), 0, 1))) = uint8(v35)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 540, 4)))
				if v40 == v35 {
					v72 = v35
					m.G0 = v13 + int32(544)
					return v72
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4058, 1))))
					if v44&int32(4) == int32(0) {
						v72 = v35
						m.G0 = v13 + int32(544)
						return v72
					} else {
						v50 = v13 + int32(16)
						v52 = int32(512)
						base.MemoryFill(m, v50, int32(0), v52)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 536, 4))) = l5
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 532, 4))) = l4
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 528, 4))) = l3
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(16058220)
						v60 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v50, v52, l3, l4, l5)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							return int32(0)
						} else {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v62
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v50
							F_my_error(m, int32(1918), int32(0), v13)
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								return int32(0)
							} else {
								v72 = int32(1)
								m.G0 = v13 + int32(544)
								return v72
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK3THD21binlog_get_cache_mngrEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v3<<(uint(int32(5))%32))), 7552, 4)))
	return v7
}
func F__ZNK3fmt3v1212format_facetINSt3__26localeEE6do_putENS0_14basic_appenderIcEENS0_9loc_valueERKNS0_12format_specsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int64
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int64
	_ = v86
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int64
	_ = v110
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int64
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int64
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int64
	_ = v174
	var v176 int64
	_ = v176
	var v178 int32
	_ = v178
	var v180 int64
	_ = v180
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int64
	_ = v194
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v226 int64
	_ = v226
	var v231 int32
	_ = v231
	var v232 int64
	_ = v232
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v250 int64
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v268 int64
	_ = v268
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v285 int64
	_ = v285
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v302 int64
	_ = v302
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v319 int64
	_ = v319
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int64
	_ = v345
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int64
	_ = v361
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int64
	_ = v372
	var v374 int64
	_ = v374
	var v376 int32
	_ = v376
	var v378 int64
	_ = v378
	var v382 int32
	_ = v382
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int64
	_ = v392
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v424 int64
	_ = v424
	var v429 int32
	_ = v429
	var v430 int64
	_ = v430
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v448 int64
	_ = v448
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v466 int64
	_ = v466
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v483 int64
	_ = v483
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v500 int64
	_ = v500
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v517 int64
	_ = v517
	var v523 int64
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v540 int64
	_ = v540
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v550 int64
	_ = v550
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int64
	_ = v566
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v577 int64
	_ = v577
	var v579 int64
	_ = v579
	var v581 int32
	_ = v581
	var v583 int64
	_ = v583
	var v587 int32
	_ = v587
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int64
	_ = v596
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v628 int64
	_ = v628
	var v633 int32
	_ = v633
	var v634 int64
	_ = v634
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v645 int32
	_ = v645
	var v649 int32
	_ = v649
	var v652 int64
	_ = v652
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v663 int32
	_ = v663
	var v667 int32
	_ = v667
	var v670 int64
	_ = v670
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v680 int32
	_ = v680
	var v684 int32
	_ = v684
	var v687 int64
	_ = v687
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v697 int32
	_ = v697
	var v701 int32
	_ = v701
	var v704 int64
	_ = v704
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v714 int32
	_ = v714
	var v718 int32
	_ = v718
	var v721 int64
	_ = v721
	var v727 int64
	_ = v727
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v747 int64
	_ = v747
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v763 int64
	_ = v763
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v774 int64
	_ = v774
	var v776 int64
	_ = v776
	var v778 int32
	_ = v778
	var v780 int64
	_ = v780
	var v784 int32
	_ = v784
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int64
	_ = v793
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v818 int32
	_ = v818
	var v822 int32
	_ = v822
	var v825 int64
	_ = v825
	var v830 int32
	_ = v830
	var v831 int64
	_ = v831
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v842 int32
	_ = v842
	var v846 int32
	_ = v846
	var v849 int64
	_ = v849
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v860 int32
	_ = v860
	var v864 int32
	_ = v864
	var v867 int64
	_ = v867
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v877 int32
	_ = v877
	var v881 int32
	_ = v881
	var v884 int64
	_ = v884
	var v886 int32
	_ = v886
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v894 int32
	_ = v894
	var v898 int32
	_ = v898
	var v901 int64
	_ = v901
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v911 int32
	_ = v911
	var v915 int32
	_ = v915
	var v918 int64
	_ = v918
	var v924 int64
	_ = v924
	var v925 int64
	_ = v925
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v930 int32
	_ = v930
	var v933 int64
	_ = v933
	var v942 int32
	_ = v942
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v949 int64
	_ = v949
	var v950 int64
	_ = v950
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v959 int64
	_ = v959
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v966 int32
	_ = v966
	var v968 int32
	_ = v968
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v975 int64
	_ = v975
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v982 int32
	_ = v982
	var v984 int32
	_ = v984
	var v986 int64
	_ = v986
	var v988 int64
	_ = v988
	var v990 int32
	_ = v990
	var v992 int64
	_ = v992
	var v996 int32
	_ = v996
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int64
	_ = v1005
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1030 int32
	_ = v1030
	var v1034 int32
	_ = v1034
	var v1037 int64
	_ = v1037
	var v1042 int32
	_ = v1042
	var v1043 int64
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1054 int32
	_ = v1054
	var v1058 int32
	_ = v1058
	var v1061 int64
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1076 int32
	_ = v1076
	var v1079 int64
	_ = v1079
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1085 int32
	_ = v1085
	var v1089 int32
	_ = v1089
	var v1093 int32
	_ = v1093
	var v1096 int64
	_ = v1096
	var v1098 int32
	_ = v1098
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1106 int32
	_ = v1106
	var v1110 int32
	_ = v1110
	var v1113 int64
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1123 int32
	_ = v1123
	var v1127 int32
	_ = v1127
	var v1130 int64
	_ = v1130
	var v1136 int64
	_ = v1136
	var v1137 int64
	_ = v1137
	var v1138 int32
	_ = v1138
	var v1140 int32
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1157 int64
	_ = v1157
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1164 int32
	_ = v1164
	var v1166 int32
	_ = v1166
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1173 int64
	_ = v1173
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1184 int64
	_ = v1184
	var v1186 int64
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1190 int64
	_ = v1190
	var v1194 int32
	_ = v1194
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1203 int64
	_ = v1203
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1214 int32
	_ = v1214
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1220 int32
	_ = v1220
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1228 int32
	_ = v1228
	var v1232 int32
	_ = v1232
	var v1235 int64
	_ = v1235
	var v1240 int32
	_ = v1240
	var v1241 int64
	_ = v1241
	var v1244 int32
	_ = v1244
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1252 int32
	_ = v1252
	var v1256 int32
	_ = v1256
	var v1259 int64
	_ = v1259
	var v1262 int32
	_ = v1262
	var v1265 int32
	_ = v1265
	var v1266 int32
	_ = v1266
	var v1270 int32
	_ = v1270
	var v1274 int32
	_ = v1274
	var v1277 int64
	_ = v1277
	var v1279 int32
	_ = v1279
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1287 int32
	_ = v1287
	var v1291 int32
	_ = v1291
	var v1294 int64
	_ = v1294
	var v1296 int32
	_ = v1296
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1304 int32
	_ = v1304
	var v1308 int32
	_ = v1308
	var v1311 int64
	_ = v1311
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1321 int32
	_ = v1321
	var v1325 int32
	_ = v1325
	var v1328 int64
	_ = v1328
	var v1335 int32
	_ = v1335
	var v1353 int32
	_ = v1353
	var v1364 int32
	_ = v1364
	var v1365 int64
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1378 int32
	_ = v1378
	var v1382 int32
	_ = v1382
	var v1385 int64
	_ = v1385
	var v1387 int32
	_ = v1387
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1395 int32
	_ = v1395
	var v1399 int32
	_ = v1399
	var v1402 int64
	_ = v1402
	var v1404 int32
	_ = v1404
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1412 int32
	_ = v1412
	var v1416 int32
	_ = v1416
	var v1419 int64
	_ = v1419
	var v1422 int32
	_ = v1422
	var v1425 int32
	_ = v1425
	var v1426 int32
	_ = v1426
	var v1430 int32
	_ = v1430
	var v1434 int32
	_ = v1434
	var v1437 int64
	_ = v1437
	var v1439 int32
	_ = v1439
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1447 int32
	_ = v1447
	var v1451 int32
	_ = v1451
	var v1454 int64
	_ = v1454
	var v1456 int32
	_ = v1456
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1464 int32
	_ = v1464
	var v1468 int32
	_ = v1468
	var v1471 int64
	_ = v1471
	v12 = m.G0
	v14 = v12 - int32(48)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = l1
	v19 = v14 + int32(12)
	v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
	if int32(0) <= v20 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v37 = v14 + int32(24)
	goto L8
L2:
	;
	v24 = l0 + int32(8)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v25
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8))) = v27
	goto L1
L3:
	;
	goto L4
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v19, v29, v30)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	goto L1
L7:
	;
	goto L37
L8:
	;
	v38 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 31, 1))))
	if int32(0) <= v38 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L7
L10:
	;
	v91 = int32(m.ExcTag)
	v92 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v95 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 23, 1))))
	if v95 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L11:
	;
	v53 = v14 + int32(36)
	v54 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	if int32(0) <= v54 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v42 = l0 + int32(20)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))) = v43
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8))) = v45
	goto L11
L13:
	;
	goto L14
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v37, v47, v48)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L11
L16:
	;
	v58 = l0 + int32(32)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4))) = v59
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8))) = v61
	goto L7
L17:
	;
	goto L18
L18:
	;
	goto L19
L19:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v53, v63, v64)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L9
L21:
	;
	v67 = int32(m.ExcTag)
	v68 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 35, 1))))
	if v71 < int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	if v75 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	goto L25
L25:
	;
	{
		m.ExcTag = uint32(v67)
		m.ExcVals[0] = uint64(v68)
		m.ExcPending = 1
	}
	goto L10
L26:
	;
	goto L25
L27:
	;
	F_dlfree(m, v75)
	mBase = m.M
	goto L26
L28:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v79 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v83 = F_malloc_usable_size(m, v75)
	mBase = m.M
	v86 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v83))
	goto L27
L30:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v99 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	goto L32
L32:
	;
	{
		m.ExcTag = uint32(v91)
		m.ExcVals[0] = uint64(v92)
		m.ExcPending = 1
	}
	goto L5
L33:
	;
	goto L32
L34:
	;
	F_dlfree(m, v99)
	mBase = m.M
	goto L33
L35:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v103 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v107 = F_malloc_usable_size(m, v99)
	mBase = m.M
	v110 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v107))
	goto L34
L37:
	;
	v115 = v14 + int32(4)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	switch v117 - int32(1) {
	case 0:
		goto L47
	case 1:
		goto L46
	case 2:
		goto L45
	case 3:
		goto L44
	case 4:
		goto L43
	case 5:
		goto L42
	default:
		v1335 = int32(0)
		goto L41
	}
L38:
	;
	v1422 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 47, 1))))
	if v1422 < int32(0) {
		goto L477
	} else {
		goto L478
	}
L39:
	;
	v1364 = int32(m.ExcTag)
	v1365 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v1369 = v14 + int32(4)
	v1370 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 43, 1))))
	if v1370 < int32(0) {
		goto L456
	} else {
		goto L457
	}
L40:
	;
	goto L38
L41:
	;
	v1353 = v1335
	goto L40
L42:
	;
	v1136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v1137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	v1138 = m.G0
	v1140 = v1138 + int32(-64)
	m.G0 = v1140
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 0, 4)))
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1144)>>(uint(int32(8))%32))&int32(12))), 16610832, 4)))
	v1150 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 31, 1))))
	if int32(0) <= v1150 {
		goto L391
	} else {
		goto L392
	}
L43:
	;
	v924 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v925 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	v926 = m.G0
	v928 = v926 + int32(-64)
	m.G0 = v928
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	if v925 < int64(0) {
		goto L321
	} else {
		goto L322
	}
L44:
	;
	v727 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v728 = m.G0
	v730 = v728 + int32(-64)
	m.G0 = v730
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733)), 0, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v734)>>(uint(int32(8))%32))&int32(12))), 16610832, 4)))
	v740 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 31, 1))))
	if int32(0) <= v740 {
		goto L255
	} else {
		goto L256
	}
L45:
	;
	v523 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v524 = m.G0
	v526 = v524 + int32(-64)
	m.G0 = v526
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	if v523 < int64(0) {
		goto L185
	} else {
		goto L186
	}
L46:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v326 = m.G0
	v328 = v326 + int32(-64)
	m.G0 = v328
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v332)>>(uint(int32(8))%32))&int32(12))), 16610832, 4)))
	v338 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 31, 1))))
	if int32(0) <= v338 {
		goto L119
	} else {
		goto L120
	}
L47:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v121 = m.G0
	v123 = v121 + int32(-64)
	m.G0 = v123
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	if v120 < int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 31, 1))))
	if int32(0) <= v140 {
		goto L53
	} else {
		goto L54
	}
L49:
	;
	v137 = int32(0) - v120
	v138 = int32(16777261)
	goto L48
L50:
	;
	goto L51
L51:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v131)>>(uint(int32(8))%32))&int32(12))), 16610832, 4)))
	v137 = v120
	v138 = v136
	goto L48
L52:
	;
	goto L57
L53:
	;
	v144 = v14 + int32(24)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 32, 4))) = v145
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 24, 8))) = v147
	goto L52
L54:
	;
	goto L55
L55:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 20, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v121+int32(-40), v151, v152)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L39
	} else {
		goto L56
	}
L56:
	;
	goto L52
L57:
	;
	v156 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 19, 1))))
	if int32(0) <= v156 {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	v253 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 63, 1))))
	if v253 < int32(0) {
		goto L90
	} else {
		goto L91
	}
L59:
	;
	v231 = int32(m.ExcTag)
	v232 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v123
	v235 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 35, 1))))
	if v235 < int32(0) {
		goto L83
	} else {
		goto L84
	}
L60:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 48, 4))) = v172
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 40, 8))) = v174
	v176 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 24, 8))) = v176
	v178 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 32, 4))) = v178
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 8))) = v176
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 52, 8))) = v180
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16, 4))) = v178
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 60, 4))) = v184
	goto L65
L61:
	;
	v160 = v14 + int32(12)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16, 4))) = v161
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 8))) = v163
	goto L60
L62:
	;
	goto L63
L63:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v121+int32(-56), v167, v168)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L59
	} else {
		goto L64
	}
L64:
	;
	goto L60
L65:
	;
	F__ZN3fmt3v126detail9write_intINS0_14basic_appenderIcEEycEET_S5_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EE(m, v139, base.I64_extend_i32_u(v137), v138, v125, v121+int32(-24))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	goto L58
L67:
	;
	v193 = int32(m.ExcTag)
	v194 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v123
	v198 = v121 + int32(-24)
	v199 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 23, 1))))
	if v199 < int32(0) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L66
L69:
	;
	v211 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 19, 1))))
	if v211 < int32(0) {
		goto L76
	} else {
		goto L77
	}
L70:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 20, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 12, 4)))
	F___wrap_free(m, v203)
	mBase = m.M
	goto L72
L71:
	;
	goto L72
L72:
	;
	v205 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 11, 1))))
	if v205 < int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 4)))
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	F___wrap_free(m, v209)
	mBase = m.M
	goto L75
L74:
	;
	goto L75
L75:
	;
	goto L69
L76:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 4)))
	if v215 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	goto L78
L78:
	;
	{
		m.ExcTag = uint32(v193)
		m.ExcVals[0] = uint64(v194)
		m.ExcPending = 1
	}
	goto L59
L79:
	;
	goto L78
L80:
	;
	F_dlfree(m, v215)
	mBase = m.M
	goto L79
L81:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v219 == int32(0) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v223 = F_malloc_usable_size(m, v215)
	mBase = m.M
	v226 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v223))
	goto L80
L83:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 32, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 24, 4)))
	if v239 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	goto L85
L85:
	;
	{
		m.ExcTag = uint32(v231)
		m.ExcVals[0] = uint64(v232)
		m.ExcPending = 1
	}
	goto L39
L86:
	;
	goto L85
L87:
	;
	F_dlfree(m, v239)
	mBase = m.M
	goto L86
L88:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v243 == int32(0) {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v247 = F_malloc_usable_size(m, v239)
	mBase = m.M
	v250 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v247))
	goto L87
L90:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 60, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 52, 4)))
	if v257 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L91:
	;
	goto L92
L92:
	;
	v270 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 51, 1))))
	if v270 < int32(0) {
		goto L97
	} else {
		goto L98
	}
L93:
	;
	goto L92
L94:
	;
	F_dlfree(m, v257)
	mBase = m.M
	goto L93
L95:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v261 == int32(0) {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v265 = F_malloc_usable_size(m, v257)
	mBase = m.M
	v268 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v265))
	goto L94
L97:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 48, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 40, 4)))
	if v274 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	goto L99
L99:
	;
	v287 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 19, 1))))
	if v287 < int32(0) {
		goto L104
	} else {
		goto L105
	}
L100:
	;
	goto L99
L101:
	;
	F_dlfree(m, v274)
	mBase = m.M
	goto L100
L102:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v278 == int32(0) {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v282 = F_malloc_usable_size(m, v274)
	mBase = m.M
	v285 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v282))
	goto L101
L104:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 4)))
	if v291 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L105:
	;
	goto L106
L106:
	;
	v304 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 35, 1))))
	if v304 < int32(0) {
		goto L111
	} else {
		goto L112
	}
L107:
	;
	goto L106
L108:
	;
	F_dlfree(m, v291)
	mBase = m.M
	goto L107
L109:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v295 == int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v299 = F_malloc_usable_size(m, v291)
	mBase = m.M
	v302 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v299))
	goto L108
L111:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 32, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 24, 4)))
	if v308 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	goto L113
L113:
	;
	m.G0 = v123 - int32(-64)
	v1353 = int32(1)
	goto L40
L114:
	;
	goto L113
L115:
	;
	F_dlfree(m, v308)
	mBase = m.M
	goto L114
L116:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v312 == int32(0) {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v316 = F_malloc_usable_size(m, v308)
	mBase = m.M
	v319 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v316))
	goto L115
L118:
	;
	goto L123
L119:
	;
	v342 = v14 + int32(24)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 32, 4))) = v343
	v345 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 24, 8))) = v345
	goto L118
L120:
	;
	goto L121
L121:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 20, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v326+int32(-40), v349, v350)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L39
	} else {
		goto L122
	}
L122:
	;
	goto L118
L123:
	;
	v354 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 19, 1))))
	if int32(0) <= v354 {
		goto L127
	} else {
		goto L128
	}
L124:
	;
	v451 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 63, 1))))
	if v451 < int32(0) {
		goto L156
	} else {
		goto L157
	}
L125:
	;
	v429 = int32(m.ExcTag)
	v430 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v328
	v433 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 35, 1))))
	if v433 < int32(0) {
		goto L149
	} else {
		goto L150
	}
L126:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 48, 4))) = v370
	v372 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 40, 8))) = v372
	v374 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 24, 8))) = v374
	v376 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 32, 4))) = v376
	v378 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 8, 8))) = v374
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 52, 8))) = v378
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 16, 4))) = v376
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 60, 4))) = v382
	goto L131
L127:
	;
	v358 = v14 + int32(12)
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 16, 4))) = v359
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 8, 8))) = v361
	goto L126
L128:
	;
	goto L129
L129:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v326+int32(-56), v365, v366)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L125
	} else {
		goto L130
	}
L130:
	;
	goto L126
L131:
	;
	F__ZN3fmt3v126detail9write_intINS0_14basic_appenderIcEEycEET_S5_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EE(m, v330, base.I64_extend_i32_u(v325), v337, v331, v326+int32(-24))
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	goto L124
L133:
	;
	v391 = int32(m.ExcTag)
	v392 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v328
	v396 = v326 + int32(-24)
	v397 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 23, 1))))
	if v397 < int32(0) {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	goto L132
L135:
	;
	v409 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 19, 1))))
	if v409 < int32(0) {
		goto L142
	} else {
		goto L143
	}
L136:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 20, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 12, 4)))
	F___wrap_free(m, v401)
	mBase = m.M
	goto L138
L137:
	;
	goto L138
L138:
	;
	v403 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 11, 1))))
	if v403 < int32(0) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 8, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	F___wrap_free(m, v407)
	mBase = m.M
	goto L141
L140:
	;
	goto L141
L141:
	;
	goto L135
L142:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 16, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 8, 4)))
	if v413 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L143:
	;
	goto L144
L144:
	;
	{
		m.ExcTag = uint32(v391)
		m.ExcVals[0] = uint64(v392)
		m.ExcPending = 1
	}
	goto L125
L145:
	;
	goto L144
L146:
	;
	F_dlfree(m, v413)
	mBase = m.M
	goto L145
L147:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v417 == int32(0) {
		goto L146
	} else {
		goto L148
	}
L148:
	;
	v421 = F_malloc_usable_size(m, v413)
	mBase = m.M
	v424 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v421))
	goto L146
L149:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 32, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 24, 4)))
	if v437 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L150:
	;
	goto L151
L151:
	;
	{
		m.ExcTag = uint32(v429)
		m.ExcVals[0] = uint64(v430)
		m.ExcPending = 1
	}
	goto L39
L152:
	;
	goto L151
L153:
	;
	F_dlfree(m, v437)
	mBase = m.M
	goto L152
L154:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v441 == int32(0) {
		goto L153
	} else {
		goto L155
	}
L155:
	;
	v445 = F_malloc_usable_size(m, v437)
	mBase = m.M
	v448 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v445))
	goto L153
L156:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 60, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 52, 4)))
	if v455 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L157:
	;
	goto L158
L158:
	;
	v468 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 51, 1))))
	if v468 < int32(0) {
		goto L163
	} else {
		goto L164
	}
L159:
	;
	goto L158
L160:
	;
	F_dlfree(m, v455)
	mBase = m.M
	goto L159
L161:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v459 == int32(0) {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v463 = F_malloc_usable_size(m, v455)
	mBase = m.M
	v466 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v463))
	goto L160
L163:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 48, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 40, 4)))
	if v472 == int32(0) {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	goto L165
L165:
	;
	v485 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 19, 1))))
	if v485 < int32(0) {
		goto L170
	} else {
		goto L171
	}
L166:
	;
	goto L165
L167:
	;
	F_dlfree(m, v472)
	mBase = m.M
	goto L166
L168:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v476 == int32(0) {
		goto L167
	} else {
		goto L169
	}
L169:
	;
	v480 = F_malloc_usable_size(m, v472)
	mBase = m.M
	v483 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v480))
	goto L167
L170:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 16, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 8, 4)))
	if v489 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L171:
	;
	goto L172
L172:
	;
	v502 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 35, 1))))
	if v502 < int32(0) {
		goto L177
	} else {
		goto L178
	}
L173:
	;
	goto L172
L174:
	;
	F_dlfree(m, v489)
	mBase = m.M
	goto L173
L175:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v493 == int32(0) {
		goto L174
	} else {
		goto L176
	}
L176:
	;
	v497 = F_malloc_usable_size(m, v489)
	mBase = m.M
	v500 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v497))
	goto L174
L177:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 32, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 24, 4)))
	if v506 == int32(0) {
		goto L181
	} else {
		goto L182
	}
L178:
	;
	goto L179
L179:
	;
	m.G0 = v328 - int32(-64)
	v1353 = int32(1)
	goto L40
L180:
	;
	goto L179
L181:
	;
	F_dlfree(m, v506)
	mBase = m.M
	goto L180
L182:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v510 == int32(0) {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v514 = F_malloc_usable_size(m, v506)
	mBase = m.M
	v517 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v514))
	goto L181
L184:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v543 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 31, 1))))
	if int32(0) <= v543 {
		goto L189
	} else {
		goto L190
	}
L185:
	;
	v540 = int64(0) - v523
	v541 = int32(16777261)
	goto L184
L186:
	;
	goto L187
L187:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4)))
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v534)>>(uint(int32(8))%32))&int32(12))), 16610832, 4)))
	v540 = v523
	v541 = v539
	goto L184
L188:
	;
	goto L193
L189:
	;
	v547 = v14 + int32(24)
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 32, 4))) = v548
	v550 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 24, 8))) = v550
	goto L188
L190:
	;
	goto L191
L191:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 20, 4)))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v524+int32(-40), v554, v555)
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L39
	} else {
		goto L192
	}
L192:
	;
	goto L188
L193:
	;
	v559 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 19, 1))))
	if int32(0) <= v559 {
		goto L197
	} else {
		goto L198
	}
L194:
	;
	v655 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 63, 1))))
	if v655 < int32(0) {
		goto L226
	} else {
		goto L227
	}
L195:
	;
	v633 = int32(m.ExcTag)
	v634 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v526
	v637 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 35, 1))))
	if v637 < int32(0) {
		goto L219
	} else {
		goto L220
	}
L196:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 48, 4))) = v575
	v577 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 40, 8))) = v577
	v579 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 24, 8))) = v579
	v581 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 32, 4))) = v581
	v583 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 8, 8))) = v579
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 52, 8))) = v583
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 16, 4))) = v581
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 60, 4))) = v587
	goto L201
L197:
	;
	v563 = v14 + int32(12)
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 16, 4))) = v564
	v566 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 8, 8))) = v566
	goto L196
L198:
	;
	goto L199
L199:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v524+int32(-56), v570, v571)
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L195
	} else {
		goto L200
	}
L200:
	;
	goto L196
L201:
	;
	F__ZN3fmt3v126detail9write_intINS0_14basic_appenderIcEEycEET_S5_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EE(m, v542, v540, v541, v528, v524+int32(-24))
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	goto L194
L203:
	;
	v595 = int32(m.ExcTag)
	v596 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v526
	v600 = v524 + int32(-24)
	v601 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 23, 1))))
	if v601 < int32(0) {
		goto L206
	} else {
		goto L207
	}
L204:
	;
	goto L202
L205:
	;
	v613 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 19, 1))))
	if v613 < int32(0) {
		goto L212
	} else {
		goto L213
	}
L206:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 20, 4)))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 12, 4)))
	F___wrap_free(m, v605)
	mBase = m.M
	goto L208
L207:
	;
	goto L208
L208:
	;
	v607 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 11, 1))))
	if v607 < int32(0) {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 8, 4)))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 0, 4)))
	F___wrap_free(m, v611)
	mBase = m.M
	goto L211
L210:
	;
	goto L211
L211:
	;
	goto L205
L212:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 16, 4)))
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 8, 4)))
	if v617 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L213:
	;
	goto L214
L214:
	;
	{
		m.ExcTag = uint32(v595)
		m.ExcVals[0] = uint64(v596)
		m.ExcPending = 1
	}
	goto L195
L215:
	;
	goto L214
L216:
	;
	F_dlfree(m, v617)
	mBase = m.M
	goto L215
L217:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v621 == int32(0) {
		goto L216
	} else {
		goto L218
	}
L218:
	;
	v625 = F_malloc_usable_size(m, v617)
	mBase = m.M
	v628 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v625))
	goto L216
L219:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 32, 4)))
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 24, 4)))
	if v641 == int32(0) {
		goto L223
	} else {
		goto L224
	}
L220:
	;
	goto L221
L221:
	;
	{
		m.ExcTag = uint32(v633)
		m.ExcVals[0] = uint64(v634)
		m.ExcPending = 1
	}
	goto L39
L222:
	;
	goto L221
L223:
	;
	F_dlfree(m, v641)
	mBase = m.M
	goto L222
L224:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v645 == int32(0) {
		goto L223
	} else {
		goto L225
	}
L225:
	;
	v649 = F_malloc_usable_size(m, v641)
	mBase = m.M
	v652 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v649))
	goto L223
L226:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 60, 4)))
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 52, 4)))
	if v659 == int32(0) {
		goto L230
	} else {
		goto L231
	}
L227:
	;
	goto L228
L228:
	;
	v672 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 51, 1))))
	if v672 < int32(0) {
		goto L233
	} else {
		goto L234
	}
L229:
	;
	goto L228
L230:
	;
	F_dlfree(m, v659)
	mBase = m.M
	goto L229
L231:
	;
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v663 == int32(0) {
		goto L230
	} else {
		goto L232
	}
L232:
	;
	v667 = F_malloc_usable_size(m, v659)
	mBase = m.M
	v670 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v667))
	goto L230
L233:
	;
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 48, 4)))
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 40, 4)))
	if v676 == int32(0) {
		goto L237
	} else {
		goto L238
	}
L234:
	;
	goto L235
L235:
	;
	v689 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 19, 1))))
	if v689 < int32(0) {
		goto L240
	} else {
		goto L241
	}
L236:
	;
	goto L235
L237:
	;
	F_dlfree(m, v676)
	mBase = m.M
	goto L236
L238:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v680 == int32(0) {
		goto L237
	} else {
		goto L239
	}
L239:
	;
	v684 = F_malloc_usable_size(m, v676)
	mBase = m.M
	v687 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v684))
	goto L237
L240:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 16, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 8, 4)))
	if v693 == int32(0) {
		goto L244
	} else {
		goto L245
	}
L241:
	;
	goto L242
L242:
	;
	v706 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 35, 1))))
	if v706 < int32(0) {
		goto L247
	} else {
		goto L248
	}
L243:
	;
	goto L242
L244:
	;
	F_dlfree(m, v693)
	mBase = m.M
	goto L243
L245:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v697 == int32(0) {
		goto L244
	} else {
		goto L246
	}
L246:
	;
	v701 = F_malloc_usable_size(m, v693)
	mBase = m.M
	v704 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v701))
	goto L244
L247:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 32, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 24, 4)))
	if v710 == int32(0) {
		goto L251
	} else {
		goto L252
	}
L248:
	;
	goto L249
L249:
	;
	m.G0 = v526 - int32(-64)
	v1353 = int32(1)
	goto L40
L250:
	;
	goto L249
L251:
	;
	F_dlfree(m, v710)
	mBase = m.M
	goto L250
L252:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v714 == int32(0) {
		goto L251
	} else {
		goto L253
	}
L253:
	;
	v718 = F_malloc_usable_size(m, v710)
	mBase = m.M
	v721 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v718))
	goto L251
L254:
	;
	goto L259
L255:
	;
	v744 = v14 + int32(24)
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 32, 4))) = v745
	v747 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 24, 8))) = v747
	goto L254
L256:
	;
	goto L257
L257:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 20, 4)))
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v728+int32(-40), v751, v752)
	mBase = m.M
	v754 = m.ExcPending
	if v754 != 0 {
		goto L39
	} else {
		goto L258
	}
L258:
	;
	goto L254
L259:
	;
	v756 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 19, 1))))
	if int32(0) <= v756 {
		goto L263
	} else {
		goto L264
	}
L260:
	;
	v852 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 63, 1))))
	if v852 < int32(0) {
		goto L292
	} else {
		goto L293
	}
L261:
	;
	v830 = int32(m.ExcTag)
	v831 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v730
	v834 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 35, 1))))
	if v834 < int32(0) {
		goto L285
	} else {
		goto L286
	}
L262:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 48, 4))) = v772
	v774 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 40, 8))) = v774
	v776 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 24, 8))) = v776
	v778 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 32, 4))) = v778
	v780 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 8, 8))) = v776
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 52, 8))) = v780
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 16, 4))) = v778
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 60, 4))) = v784
	goto L267
L263:
	;
	v760 = v14 + int32(12)
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 16, 4))) = v761
	v763 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 8, 8))) = v763
	goto L262
L264:
	;
	goto L265
L265:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v728+int32(-56), v767, v768)
	mBase = m.M
	v770 = m.ExcPending
	if v770 != 0 {
		goto L261
	} else {
		goto L266
	}
L266:
	;
	goto L262
L267:
	;
	F__ZN3fmt3v126detail9write_intINS0_14basic_appenderIcEEycEET_S5_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EE(m, v732, v727, v739, v733, v728+int32(-24))
	mBase = m.M
	v791 = m.ExcPending
	if v791 != 0 {
		goto L269
	} else {
		goto L270
	}
L268:
	;
	goto L260
L269:
	;
	v792 = int32(m.ExcTag)
	v793 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v730
	v797 = v728 + int32(-24)
	v798 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 23, 1))))
	if v798 < int32(0) {
		goto L272
	} else {
		goto L273
	}
L270:
	;
	goto L268
L271:
	;
	v810 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 19, 1))))
	if v810 < int32(0) {
		goto L278
	} else {
		goto L279
	}
L272:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 20, 4)))
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 12, 4)))
	F___wrap_free(m, v802)
	mBase = m.M
	goto L274
L273:
	;
	goto L274
L274:
	;
	v804 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 11, 1))))
	if v804 < int32(0) {
		goto L275
	} else {
		goto L276
	}
L275:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 8, 4)))
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 0, 4)))
	F___wrap_free(m, v808)
	mBase = m.M
	goto L277
L276:
	;
	goto L277
L277:
	;
	goto L271
L278:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 16, 4)))
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 8, 4)))
	if v814 == int32(0) {
		goto L282
	} else {
		goto L283
	}
L279:
	;
	goto L280
L280:
	;
	{
		m.ExcTag = uint32(v792)
		m.ExcVals[0] = uint64(v793)
		m.ExcPending = 1
	}
	goto L261
L281:
	;
	goto L280
L282:
	;
	F_dlfree(m, v814)
	mBase = m.M
	goto L281
L283:
	;
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v818 == int32(0) {
		goto L282
	} else {
		goto L284
	}
L284:
	;
	v822 = F_malloc_usable_size(m, v814)
	mBase = m.M
	v825 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v822))
	goto L282
L285:
	;
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 32, 4)))
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 24, 4)))
	if v838 == int32(0) {
		goto L289
	} else {
		goto L290
	}
L286:
	;
	goto L287
L287:
	;
	{
		m.ExcTag = uint32(v830)
		m.ExcVals[0] = uint64(v831)
		m.ExcPending = 1
	}
	goto L39
L288:
	;
	goto L287
L289:
	;
	F_dlfree(m, v838)
	mBase = m.M
	goto L288
L290:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v842 == int32(0) {
		goto L289
	} else {
		goto L291
	}
L291:
	;
	v846 = F_malloc_usable_size(m, v838)
	mBase = m.M
	v849 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v846))
	goto L289
L292:
	;
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 60, 4)))
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 52, 4)))
	if v856 == int32(0) {
		goto L296
	} else {
		goto L297
	}
L293:
	;
	goto L294
L294:
	;
	v869 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 51, 1))))
	if v869 < int32(0) {
		goto L299
	} else {
		goto L300
	}
L295:
	;
	goto L294
L296:
	;
	F_dlfree(m, v856)
	mBase = m.M
	goto L295
L297:
	;
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v860 == int32(0) {
		goto L296
	} else {
		goto L298
	}
L298:
	;
	v864 = F_malloc_usable_size(m, v856)
	mBase = m.M
	v867 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v864))
	goto L296
L299:
	;
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 48, 4)))
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 40, 4)))
	if v873 == int32(0) {
		goto L303
	} else {
		goto L304
	}
L300:
	;
	goto L301
L301:
	;
	v886 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 19, 1))))
	if v886 < int32(0) {
		goto L306
	} else {
		goto L307
	}
L302:
	;
	goto L301
L303:
	;
	F_dlfree(m, v873)
	mBase = m.M
	goto L302
L304:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v877 == int32(0) {
		goto L303
	} else {
		goto L305
	}
L305:
	;
	v881 = F_malloc_usable_size(m, v873)
	mBase = m.M
	v884 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v881))
	goto L303
L306:
	;
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 16, 4)))
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 8, 4)))
	if v890 == int32(0) {
		goto L310
	} else {
		goto L311
	}
L307:
	;
	goto L308
L308:
	;
	v903 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 35, 1))))
	if v903 < int32(0) {
		goto L313
	} else {
		goto L314
	}
L309:
	;
	goto L308
L310:
	;
	F_dlfree(m, v890)
	mBase = m.M
	goto L309
L311:
	;
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v894 == int32(0) {
		goto L310
	} else {
		goto L312
	}
L312:
	;
	v898 = F_malloc_usable_size(m, v890)
	mBase = m.M
	v901 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v898))
	goto L310
L313:
	;
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 32, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 24, 4)))
	if v907 == int32(0) {
		goto L317
	} else {
		goto L318
	}
L314:
	;
	goto L315
L315:
	;
	m.G0 = v730 - int32(-64)
	v1353 = int32(1)
	goto L40
L316:
	;
	goto L315
L317:
	;
	F_dlfree(m, v907)
	mBase = m.M
	goto L316
L318:
	;
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v911 == int32(0) {
		goto L317
	} else {
		goto L319
	}
L319:
	;
	v915 = F_malloc_usable_size(m, v907)
	mBase = m.M
	v918 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v915))
	goto L317
L320:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v952 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 31, 1))))
	if int32(0) <= v952 {
		goto L325
	} else {
		goto L326
	}
L321:
	;
	v933 = int64(0)
	v948 = int32(16777261)
	v949 = v933 - (v925 + base.I64_extend_i32_u(base.B2i32(v924 != v933)))
	v950 = v933 - v924
	goto L320
L322:
	;
	goto L323
L323:
	;
	v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v930)), 0, 4)))
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v942)>>(uint(int32(8))%32))&int32(12))), 16610832, 4)))
	v948 = v947
	v949 = v925
	v950 = v924
	goto L320
L324:
	;
	goto L329
L325:
	;
	v956 = v14 + int32(24)
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 32, 4))) = v957
	v959 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 24, 8))) = v959
	goto L324
L326:
	;
	goto L327
L327:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 20, 4)))
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v926+int32(-40), v963, v964)
	mBase = m.M
	v966 = m.ExcPending
	if v966 != 0 {
		goto L39
	} else {
		goto L328
	}
L328:
	;
	goto L324
L329:
	;
	v968 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 19, 1))))
	if int32(0) <= v968 {
		goto L333
	} else {
		goto L334
	}
L330:
	;
	v1064 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 63, 1))))
	if v1064 < int32(0) {
		goto L362
	} else {
		goto L363
	}
L331:
	;
	v1042 = int32(m.ExcTag)
	v1043 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v928
	v1046 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 35, 1))))
	if v1046 < int32(0) {
		goto L355
	} else {
		goto L356
	}
L332:
	;
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 48, 4))) = v984
	v986 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 40, 8))) = v986
	v988 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 24, 8))) = v988
	v990 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 32, 4))) = v990
	v992 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 8, 8))) = v988
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 52, 8))) = v992
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 16, 4))) = v990
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 60, 4))) = v996
	goto L337
L333:
	;
	v972 = v14 + int32(12)
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 16, 4))) = v973
	v975 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 8, 8))) = v975
	goto L332
L334:
	;
	goto L335
L335:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v926+int32(-56), v979, v980)
	mBase = m.M
	v982 = m.ExcPending
	if v982 != 0 {
		goto L331
	} else {
		goto L336
	}
L336:
	;
	goto L332
L337:
	;
	F__ZN3fmt3v126detail9write_intINS0_14basic_appenderIcEEocEET_S5_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EE(m, v951, v950, v949, v948, v930, v926+int32(-24))
	mBase = m.M
	v1003 = m.ExcPending
	if v1003 != 0 {
		goto L339
	} else {
		goto L340
	}
L338:
	;
	goto L330
L339:
	;
	v1004 = int32(m.ExcTag)
	v1005 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v928
	v1009 = v926 + int32(-24)
	v1010 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 23, 1))))
	if v1010 < int32(0) {
		goto L342
	} else {
		goto L343
	}
L340:
	;
	goto L338
L341:
	;
	v1022 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 19, 1))))
	if v1022 < int32(0) {
		goto L348
	} else {
		goto L349
	}
L342:
	;
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 20, 4)))
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 12, 4)))
	F___wrap_free(m, v1014)
	mBase = m.M
	goto L344
L343:
	;
	goto L344
L344:
	;
	v1016 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 11, 1))))
	if v1016 < int32(0) {
		goto L345
	} else {
		goto L346
	}
L345:
	;
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 8, 4)))
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 0, 4)))
	F___wrap_free(m, v1020)
	mBase = m.M
	goto L347
L346:
	;
	goto L347
L347:
	;
	goto L341
L348:
	;
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 16, 4)))
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 8, 4)))
	if v1026 == int32(0) {
		goto L352
	} else {
		goto L353
	}
L349:
	;
	goto L350
L350:
	;
	{
		m.ExcTag = uint32(v1004)
		m.ExcVals[0] = uint64(v1005)
		m.ExcPending = 1
	}
	goto L331
L351:
	;
	goto L350
L352:
	;
	F_dlfree(m, v1026)
	mBase = m.M
	goto L351
L353:
	;
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1030 == int32(0) {
		goto L352
	} else {
		goto L354
	}
L354:
	;
	v1034 = F_malloc_usable_size(m, v1026)
	mBase = m.M
	v1037 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1034))
	goto L352
L355:
	;
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 32, 4)))
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 24, 4)))
	if v1050 == int32(0) {
		goto L359
	} else {
		goto L360
	}
L356:
	;
	goto L357
L357:
	;
	{
		m.ExcTag = uint32(v1042)
		m.ExcVals[0] = uint64(v1043)
		m.ExcPending = 1
	}
	goto L39
L358:
	;
	goto L357
L359:
	;
	F_dlfree(m, v1050)
	mBase = m.M
	goto L358
L360:
	;
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1054 == int32(0) {
		goto L359
	} else {
		goto L361
	}
L361:
	;
	v1058 = F_malloc_usable_size(m, v1050)
	mBase = m.M
	v1061 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1058))
	goto L359
L362:
	;
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 60, 4)))
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 52, 4)))
	if v1068 == int32(0) {
		goto L366
	} else {
		goto L367
	}
L363:
	;
	goto L364
L364:
	;
	v1081 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 51, 1))))
	if v1081 < int32(0) {
		goto L369
	} else {
		goto L370
	}
L365:
	;
	goto L364
L366:
	;
	F_dlfree(m, v1068)
	mBase = m.M
	goto L365
L367:
	;
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1072 == int32(0) {
		goto L366
	} else {
		goto L368
	}
L368:
	;
	v1076 = F_malloc_usable_size(m, v1068)
	mBase = m.M
	v1079 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1076))
	goto L366
L369:
	;
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 48, 4)))
	v1085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 40, 4)))
	if v1085 == int32(0) {
		goto L373
	} else {
		goto L374
	}
L370:
	;
	goto L371
L371:
	;
	v1098 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 19, 1))))
	if v1098 < int32(0) {
		goto L376
	} else {
		goto L377
	}
L372:
	;
	goto L371
L373:
	;
	F_dlfree(m, v1085)
	mBase = m.M
	goto L372
L374:
	;
	v1089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1089 == int32(0) {
		goto L373
	} else {
		goto L375
	}
L375:
	;
	v1093 = F_malloc_usable_size(m, v1085)
	mBase = m.M
	v1096 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1093))
	goto L373
L376:
	;
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 16, 4)))
	v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 8, 4)))
	if v1102 == int32(0) {
		goto L380
	} else {
		goto L381
	}
L377:
	;
	goto L378
L378:
	;
	v1115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 35, 1))))
	if v1115 < int32(0) {
		goto L383
	} else {
		goto L384
	}
L379:
	;
	goto L378
L380:
	;
	F_dlfree(m, v1102)
	mBase = m.M
	goto L379
L381:
	;
	v1106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1106 == int32(0) {
		goto L380
	} else {
		goto L382
	}
L382:
	;
	v1110 = F_malloc_usable_size(m, v1102)
	mBase = m.M
	v1113 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1110))
	goto L380
L383:
	;
	v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 32, 4)))
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 24, 4)))
	if v1119 == int32(0) {
		goto L387
	} else {
		goto L388
	}
L384:
	;
	goto L385
L385:
	;
	m.G0 = v928 - int32(-64)
	v1353 = int32(1)
	goto L40
L386:
	;
	goto L385
L387:
	;
	F_dlfree(m, v1119)
	mBase = m.M
	goto L386
L388:
	;
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1123 == int32(0) {
		goto L387
	} else {
		goto L389
	}
L389:
	;
	v1127 = F_malloc_usable_size(m, v1119)
	mBase = m.M
	v1130 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1127))
	goto L387
L390:
	;
	goto L395
L391:
	;
	v1154 = v14 + int32(24)
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 32, 4))) = v1155
	v1157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 24, 8))) = v1157
	goto L390
L392:
	;
	goto L393
L393:
	;
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 20, 4)))
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v1138+int32(-40), v1161, v1162)
	mBase = m.M
	v1164 = m.ExcPending
	if v1164 != 0 {
		goto L39
	} else {
		goto L394
	}
L394:
	;
	goto L390
L395:
	;
	v1166 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 19, 1))))
	if int32(0) <= v1166 {
		goto L399
	} else {
		goto L400
	}
L396:
	;
	v1262 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 63, 1))))
	if v1262 < int32(0) {
		goto L428
	} else {
		goto L429
	}
L397:
	;
	v1240 = int32(m.ExcTag)
	v1241 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1140
	v1244 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 35, 1))))
	if v1244 < int32(0) {
		goto L421
	} else {
		goto L422
	}
L398:
	;
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 48, 4))) = v1182
	v1184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 40, 8))) = v1184
	v1186 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 24, 8))) = v1186
	v1188 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 32, 4))) = v1188
	v1190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 8, 8))) = v1186
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 52, 8))) = v1190
	v1194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 16, 4))) = v1188
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 60, 4))) = v1194
	goto L403
L399:
	;
	v1170 = v14 + int32(12)
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 16, 4))) = v1171
	v1173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 8, 8))) = v1173
	goto L398
L400:
	;
	goto L401
L401:
	;
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4)))
	v1178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m, v1138+int32(-56), v1177, v1178)
	mBase = m.M
	v1180 = m.ExcPending
	if v1180 != 0 {
		goto L397
	} else {
		goto L402
	}
L402:
	;
	goto L398
L403:
	;
	F__ZN3fmt3v126detail9write_intINS0_14basic_appenderIcEEocEET_S5_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EE(m, v1142, v1136, v1137, v1149, v1143, v1138+int32(-24))
	mBase = m.M
	v1201 = m.ExcPending
	if v1201 != 0 {
		goto L405
	} else {
		goto L406
	}
L404:
	;
	goto L396
L405:
	;
	v1202 = int32(m.ExcTag)
	v1203 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1140
	v1207 = v1138 + int32(-24)
	v1208 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 23, 1))))
	if v1208 < int32(0) {
		goto L408
	} else {
		goto L409
	}
L406:
	;
	goto L404
L407:
	;
	v1220 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 19, 1))))
	if v1220 < int32(0) {
		goto L414
	} else {
		goto L415
	}
L408:
	;
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 20, 4)))
	v1212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 12, 4)))
	F___wrap_free(m, v1212)
	mBase = m.M
	goto L410
L409:
	;
	goto L410
L410:
	;
	v1214 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 11, 1))))
	if v1214 < int32(0) {
		goto L411
	} else {
		goto L412
	}
L411:
	;
	v1217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 8, 4)))
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 0, 4)))
	F___wrap_free(m, v1218)
	mBase = m.M
	goto L413
L412:
	;
	goto L413
L413:
	;
	goto L407
L414:
	;
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 16, 4)))
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 8, 4)))
	if v1224 == int32(0) {
		goto L418
	} else {
		goto L419
	}
L415:
	;
	goto L416
L416:
	;
	{
		m.ExcTag = uint32(v1202)
		m.ExcVals[0] = uint64(v1203)
		m.ExcPending = 1
	}
	goto L397
L417:
	;
	goto L416
L418:
	;
	F_dlfree(m, v1224)
	mBase = m.M
	goto L417
L419:
	;
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1228 == int32(0) {
		goto L418
	} else {
		goto L420
	}
L420:
	;
	v1232 = F_malloc_usable_size(m, v1224)
	mBase = m.M
	v1235 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1232))
	goto L418
L421:
	;
	v1247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 32, 4)))
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 24, 4)))
	if v1248 == int32(0) {
		goto L425
	} else {
		goto L426
	}
L422:
	;
	goto L423
L423:
	;
	{
		m.ExcTag = uint32(v1240)
		m.ExcVals[0] = uint64(v1241)
		m.ExcPending = 1
	}
	goto L39
L424:
	;
	goto L423
L425:
	;
	F_dlfree(m, v1248)
	mBase = m.M
	goto L424
L426:
	;
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1252 == int32(0) {
		goto L425
	} else {
		goto L427
	}
L427:
	;
	v1256 = F_malloc_usable_size(m, v1248)
	mBase = m.M
	v1259 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1256))
	goto L425
L428:
	;
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 60, 4)))
	v1266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 52, 4)))
	if v1266 == int32(0) {
		goto L432
	} else {
		goto L433
	}
L429:
	;
	goto L430
L430:
	;
	v1279 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 51, 1))))
	if v1279 < int32(0) {
		goto L435
	} else {
		goto L436
	}
L431:
	;
	goto L430
L432:
	;
	F_dlfree(m, v1266)
	mBase = m.M
	goto L431
L433:
	;
	v1270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1270 == int32(0) {
		goto L432
	} else {
		goto L434
	}
L434:
	;
	v1274 = F_malloc_usable_size(m, v1266)
	mBase = m.M
	v1277 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1274))
	goto L432
L435:
	;
	v1282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 48, 4)))
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 40, 4)))
	if v1283 == int32(0) {
		goto L439
	} else {
		goto L440
	}
L436:
	;
	goto L437
L437:
	;
	v1296 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 19, 1))))
	if v1296 < int32(0) {
		goto L442
	} else {
		goto L443
	}
L438:
	;
	goto L437
L439:
	;
	F_dlfree(m, v1283)
	mBase = m.M
	goto L438
L440:
	;
	v1287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1287 == int32(0) {
		goto L439
	} else {
		goto L441
	}
L441:
	;
	v1291 = F_malloc_usable_size(m, v1283)
	mBase = m.M
	v1294 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1291))
	goto L439
L442:
	;
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 16, 4)))
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 8, 4)))
	if v1300 == int32(0) {
		goto L446
	} else {
		goto L447
	}
L443:
	;
	goto L444
L444:
	;
	v1313 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 35, 1))))
	if v1313 < int32(0) {
		goto L449
	} else {
		goto L450
	}
L445:
	;
	goto L444
L446:
	;
	F_dlfree(m, v1300)
	mBase = m.M
	goto L445
L447:
	;
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1304 == int32(0) {
		goto L446
	} else {
		goto L448
	}
L448:
	;
	v1308 = F_malloc_usable_size(m, v1300)
	mBase = m.M
	v1311 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1308))
	goto L446
L449:
	;
	v1316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 32, 4)))
	v1317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 24, 4)))
	if v1317 == int32(0) {
		goto L453
	} else {
		goto L454
	}
L450:
	;
	goto L451
L451:
	;
	m.G0 = v1140 - int32(-64)
	v1335 = int32(1)
	goto L41
L452:
	;
	goto L451
L453:
	;
	F_dlfree(m, v1317)
	mBase = m.M
	goto L452
L454:
	;
	v1321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1321 == int32(0) {
		goto L453
	} else {
		goto L455
	}
L455:
	;
	v1325 = F_malloc_usable_size(m, v1317)
	mBase = m.M
	v1328 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1325))
	goto L453
L456:
	;
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 40, 4)))
	v1374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 32, 4)))
	if v1374 == int32(0) {
		goto L460
	} else {
		goto L461
	}
L457:
	;
	goto L458
L458:
	;
	v1387 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 31, 1))))
	if v1387 < int32(0) {
		goto L463
	} else {
		goto L464
	}
L459:
	;
	goto L458
L460:
	;
	F_dlfree(m, v1374)
	mBase = m.M
	goto L459
L461:
	;
	v1378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1378 == int32(0) {
		goto L460
	} else {
		goto L462
	}
L462:
	;
	v1382 = F_malloc_usable_size(m, v1374)
	mBase = m.M
	v1385 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1382))
	goto L460
L463:
	;
	v1390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 28, 4)))
	v1391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 20, 4)))
	if v1391 == int32(0) {
		goto L467
	} else {
		goto L468
	}
L464:
	;
	goto L465
L465:
	;
	v1404 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 19, 1))))
	if v1404 < int32(0) {
		goto L470
	} else {
		goto L471
	}
L466:
	;
	goto L465
L467:
	;
	F_dlfree(m, v1391)
	mBase = m.M
	goto L466
L468:
	;
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1395 == int32(0) {
		goto L467
	} else {
		goto L469
	}
L469:
	;
	v1399 = F_malloc_usable_size(m, v1391)
	mBase = m.M
	v1402 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1399))
	goto L467
L470:
	;
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 16, 4)))
	v1408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 8, 4)))
	if v1408 == int32(0) {
		goto L474
	} else {
		goto L475
	}
L471:
	;
	goto L472
L472:
	;
	{
		m.ExcTag = uint32(v1364)
		m.ExcVals[0] = uint64(v1365)
		m.ExcPending = 1
	}
	goto L5
L473:
	;
	goto L472
L474:
	;
	F_dlfree(m, v1408)
	mBase = m.M
	goto L473
L475:
	;
	v1412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1412 == int32(0) {
		goto L474
	} else {
		goto L476
	}
L476:
	;
	v1416 = F_malloc_usable_size(m, v1408)
	mBase = m.M
	v1419 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1416))
	goto L474
L477:
	;
	v1425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
	v1426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	if v1426 == int32(0) {
		goto L481
	} else {
		goto L482
	}
L478:
	;
	goto L479
L479:
	;
	v1439 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 35, 1))))
	if v1439 < int32(0) {
		goto L484
	} else {
		goto L485
	}
L480:
	;
	goto L479
L481:
	;
	F_dlfree(m, v1426)
	mBase = m.M
	goto L480
L482:
	;
	v1430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1430 == int32(0) {
		goto L481
	} else {
		goto L483
	}
L483:
	;
	v1434 = F_malloc_usable_size(m, v1426)
	mBase = m.M
	v1437 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1434))
	goto L481
L484:
	;
	v1442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v1443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	if v1443 == int32(0) {
		goto L488
	} else {
		goto L489
	}
L485:
	;
	goto L486
L486:
	;
	v1456 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 23, 1))))
	if v1456 < int32(0) {
		goto L491
	} else {
		goto L492
	}
L487:
	;
	goto L486
L488:
	;
	F_dlfree(m, v1443)
	mBase = m.M
	goto L487
L489:
	;
	v1447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1447 == int32(0) {
		goto L488
	} else {
		goto L490
	}
L490:
	;
	v1451 = F_malloc_usable_size(m, v1443)
	mBase = m.M
	v1454 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1451))
	goto L488
L491:
	;
	v1459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v1460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v1460 == int32(0) {
		goto L495
	} else {
		goto L496
	}
L492:
	;
	goto L493
L493:
	;
	m.G0 = v14 + int32(48)
	return v1353
L494:
	;
	goto L493
L495:
	;
	F_dlfree(m, v1460)
	mBase = m.M
	goto L494
L496:
	;
	v1464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1464 == int32(0) {
		goto L495
	} else {
		goto L497
	}
L497:
	;
	v1468 = F_malloc_usable_size(m, v1460)
	mBase = m.M
	v1471 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1468))
	goto L495
}
func F__ZNK41Func_handler_shift_right_int_to_ulonglong16to_longlong_nullEP17Item_handled_func(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int64
	_ = v24
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int64)(m, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 74, 1))))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int64)(m, v14)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
			if v12|v19 != 0 {
				v31 = int64(0)
				v32 = int32(1)
			} else {
				v24 = int64(0)
				if v17&int64(4294967232) == v24 {
					v29 = int64(base.Ui64(v10) >> (uint(v17) % 64))
				} else {
					v29 = v24
				}
				v31 = v29
				v32 = int32(0)
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v32)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v31
			return
		}
	}
}
func F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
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
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(192)
	m.G0 = v13
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v15 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(192)
	return v247
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	switch v19 {
	case 0:
		v247 = v18
		goto L1
	case 1:
		goto L8
	case 2, 3:
		goto L7
	case 4:
		goto L6
	default:
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	switch v92 {
	case 0:
		goto L32
	case 1:
		goto L31
	case 2, 3:
		goto L30
	case 4:
		goto L29
	default:
		v247 = v5
		goto L1
	}
L5:
	;
	v247 = int32(0)
	goto L1
L6:
	;
	v75 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 1))) = uint8(v75)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4))) = v18
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 188, 4))) = v78
	v84 = F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m, v13+int32(112), l1, l2, v13+int32(188))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L23
	} else {
		goto L24
	}
L7:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v247 = v74
	goto L1
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	if int32(0) < v21 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v69 | int32(16)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v247 = v73
	goto L1
L10:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v28 = v21 - int32(1)
	v31 = int32(0)
	goto L13
L11:
	;
	goto L12
L12:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v65 | int32(16)
	v247 = v20
	goto L1
L13:
	;
	v40 = int32(base.Ui32(v28+v31) >> (uint(int32(1)) % 32))
	v43 = l2 + v40<<(uint(int32(3))%32)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	if v45 == v24 {
		goto L9
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	v49 = base.B2i32(base.Ui32(v45) < base.Ui32(v24))
	if base.Ui32(v45) < base.Ui32(v24) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v50 = v40 + int32(1)
	goto L18
L17:
	;
	v50 = v31
	goto L18
L18:
	;
	if base.Ui32(v45) < base.Ui32(v24) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v53 = v28
	goto L21
L20:
	;
	v53 = v40 - int32(1)
	goto L21
L21:
	;
	if v50 <= v53 {
		v28 = v53
		v31 = v50
		goto L13
	} else {
		goto L22
	}
L22:
	;
	goto L14
L23:
	;
	return int32(0)
L24:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4)))
	if v84 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v90 = int32(0)
	goto L27
L26:
	;
	v90 = v89
	goto L27
L27:
	;
	v247 = v90
	goto L1
L28:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+int32(16))), 0, 4)))
	if v230 == v227 {
		v247 = v153
		goto L1
	} else {
		goto L56
	}
L29:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v212 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 1))) = uint8(v212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4))) = v211
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 188, 4))) = v215
	v221 = F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m, v13+int32(112), l1, l2, v13+int32(188))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L23
	} else {
		goto L52
	}
L30:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v92 != int32(3) {
		goto L42
	} else {
		goto L43
	}
L31:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v103 = int32(16)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v103)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v103)), 0, 4)))
	if v105 == v109 {
		v247 = v106
		goto L1
	} else {
		goto L35
	}
L32:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 1))))
	if v94&int32(32) != 0 {
		v247 = v93
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 4)))
	v100 = F_get_charset_by_csname(m, v97, int32(32), int32(16))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L23
	} else {
		goto L34
	}
L34:
	;
	v247 = v100
	goto L1
L35:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = int32(8728343)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v105
	v121 = F_my_snprintf(m, v13+int32(112), int32(64), int32(8873063), v13+int32(32))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L23
	} else {
		goto L36
	}
L36:
	;
	if v111 != int32(2) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v109
	v126 = int32(8925366)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v13 + int32(112)
	v133 = int32(0)
	F_my_error(m, int32(1302), v133, v13+int32(16))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L23
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v140 = int32(8925366)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v13 + int32(112)
	v148 = int32(0)
	F_my_error(m, int32(1302), v148, v13)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L23
	} else {
		goto L41
	}
L40:
	;
	v247 = v133
	goto L1
L41:
	;
	v247 = v148
	goto L1
L42:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(16))), 0, 4)))
	v227 = v159
	goto L28
L43:
	;
	goto L44
L44:
	;
	v160 = int32(16)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v160)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v160)), 0, 4)))
	if v162 == v165 {
		v227 = v162
		goto L28
	} else {
		goto L45
	}
L45:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = int32(8728343)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 4))) = v162
	v177 = F_my_snprintf(m, v13+int32(112), int32(64), int32(8873063), v13+int32(96))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L23
	} else {
		goto L46
	}
L46:
	;
	if v167 != int32(2) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4))) = v165
	v182 = int32(8925366)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 80, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 84, 4))) = v13 + int32(112)
	v189 = int32(0)
	F_my_error(m, int32(1302), v189, v13+int32(80))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L23
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v196 = int32(8925366)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4))) = v196
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = v196
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4))) = v13 + int32(112)
	v204 = int32(0)
	F_my_error(m, int32(1302), v204, v13-int32(-64))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L23
	} else {
		goto L51
	}
L50:
	;
	v247 = v189
	goto L1
L51:
	;
	v247 = v204
	goto L1
L52:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4)))
	if v221 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v225 = int32(0)
	goto L55
L54:
	;
	v225 = v224
	goto L55
L55:
	;
	v247 = v225
	goto L1
L56:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v232
	v235 = int32(0)
	F_my_error(m, int32(1253), v235, v13+int32(48))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L23
	} else {
		goto L57
	}
L57:
	;
	v247 = v235
	goto L1
}
func F__ZNK4Item17full_name_cstringEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if v3 != 0 {
		v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v4
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(3)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8800218)
		return
	}
}
func F__ZNK4Item26check_type_can_return_textERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 216, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 == int32(0) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v22
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v21
				F_my_error(m, int32(4079), int32(0), v7)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					m.G0 = v7 + int32(16)
					return v17 ^ int32(1)
				}
			} else {
				m.G0 = v7 + int32(16)
				return v17 ^ int32(1)
			}
		}
	}
}
func F__ZNK4Item9real_typeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 112, 4)))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZNK5Field12sql_rpl_typeEP6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 320, 4)))
	m.T0[v4].(func(*base.Module, int32, int32))(m, l0, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		return
	}
}
func F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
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
	var v49 int32
	_ = v49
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int64
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	v11 = m.G0
	v13 = v11 - int32(576)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v15 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
		v21 = v16
	} else {
		v17 = m.G1
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(372))), 0, 4)))
		v21 = v20
	}
	v22 = int32(1)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 10460, 1))))
	if v23 != v22 {
		v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v107 != 0 {
			v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 32, 4)))
			v113 = v108
		} else {
			v109 = m.G1
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(372))), 0, 4)))
			v113 = v112
		}
		v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 10364, 4)))
		if v114 < int32(2) {
			m.G0 = v13 + int32(576)
			return
		} else {
			v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 10072, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 10072, 8))) = v117 + int64(1)
			v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 2516, 4)))
			v122 = int32(1000)
			v125 = base.I32_div_u_s(l1-v122, v122)
			v126 = int32(2)
			v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v125<<(uint(v126)%32))), 0, 4)))
			v131 = base.I32_rem_u_s(l1, v122)
			v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v131<<(uint(v126)%32))), 0, 4)))
			v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16248, 4)))
			v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 688, 4)))
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v139
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v136
			F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v113, int32(1), l1, v135, v13+int32(48))
			mBase = m.M
			v146 = m.ExcPending
			if v146 != 0 {
				return
			} else {
				m.G0 = v13 + int32(576)
				return
			}
		}
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 9936, 4)))
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 1))))
		if v27 == int32(1) {
			v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1882, 1))))
			v35 = int32(base.Ui32(v30&int32(64)) >> (uint(int32(6)) % 32))
		} else {
			v35 = v22
		}
		if v35 == int32(0) {
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v107 != 0 {
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 32, 4)))
				v113 = v108
			} else {
				v109 = m.G1
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(372))), 0, 4)))
				v113 = v112
			}
			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 10364, 4)))
			if v114 < int32(2) {
				m.G0 = v13 + int32(576)
				return
			} else {
				v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 10072, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 10072, 8))) = v117 + int64(1)
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 2516, 4)))
				v122 = int32(1000)
				v125 = base.I32_div_u_s(l1-v122, v122)
				v126 = int32(2)
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v125<<(uint(v126)%32))), 0, 4)))
				v131 = base.I32_rem_u_s(l1, v122)
				v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+v131<<(uint(v126)%32))), 0, 4)))
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16248, 4)))
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 688, 4)))
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 64, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v139
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v136
				F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v113, int32(1), l1, v135, v13+int32(48))
				mBase = m.M
				v146 = m.ExcPending
				if v146 != 0 {
					return
				} else {
					m.G0 = v13 + int32(576)
					return
				}
			}
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
			m.T0[v41].(func(*base.Module, int32, int32))(m, v13-int32(-64), l2)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				if v45 != 0 {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 352, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 344, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 40, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2516, 4)))
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1464, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16248, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 688, 4)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 64, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(32))), 0, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(36))), 0, 4))) = v58
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v44
					if v49 != 0 {
						v68 = v49
					} else {
						v68 = int32(8951523)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v68
					if v48 != 0 {
						v71 = v48
					} else {
						v71 = int32(8951523)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v71
					v79 = m.T0[v52].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v13-int32(-64), int32(512), v55, v13+int32(16))
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						return
					} else {
						F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v21, int32(1), int32(1292), v13-int32(-64))
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							return
						} else {
							m.G0 = v13 + int32(576)
							return
						}
					}
				} else {
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519940, 0, 4)))
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 40, 4)))
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2516, 4)))
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1168, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v44
					v99 = m.T0[v89].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v13-int32(-64), int32(512), v92, v13)
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
						return
					} else {
						F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v21, int32(1), int32(1292), v13-int32(-64))
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return
						} else {
							m.G0 = v13 + int32(576)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZNK5Field24can_optimize_keypart_refEPK14Item_bool_funcPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 92, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v12 == int32(5))
		}
	}
}
func F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int64
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = int32(1)
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v17<<(uint(int32(2))%32))), 64, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
	if v22 != v16 {
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 556, 4)))
		v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, l5, base.B2i32(base.Ui32(l4) < base.Ui32(int32(2))))
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			return int32(0)
		} else {
			if v41 == int32(0) {
				v91 = int32(0)
				m.G0 = v14 + int32(16)
				return v91
			} else {
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
				if v46 != int32(1) {
					v91 = v41
					m.G0 = v14 + int32(16)
					return v91
				} else {
					v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
					if v49 == int64(0) {
						v91 = v41
						m.G0 = v14 + int32(16)
						return v91
					} else {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 872, 4)))
						v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, l3)
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							return int32(0)
						} else {
							if int32(63) <= v55 {
								v59 = int32(63)
							} else {
								v59 = v55
							}
							if int64(base.Ui64(v49)>>(uint(base.I64_extend_i32_u(v59))%64))&int64(1) == int64(0) {
								v91 = v41
								m.G0 = v14 + int32(16)
								return v91
							} else {
								v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if base.Ui32(int32(5)) < base.Ui32(l4) {
									v76 = int32(8800889)
									v77 = int32(3)
								} else {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4<<(uint(int32(2))%32))), 16762748, 4)))
									v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16762772, 1))))
									v76 = v74
									v77 = v75
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v77
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v76
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 888, 4)))
								v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, l3)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility(m, l0, v67, v21, v66, v14+int32(8), v84, l5, v41)
									mBase = m.M
									v87 = m.ExcPending
									if v87 != 0 {
										return int32(0)
									} else {
										v91 = v41
										m.G0 = v14 + int32(16)
										return v91
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 368, 4)))
		v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, l0, v21, v25)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			if base.Ui32(l4) < base.Ui32(int32(2)) {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 556, 4)))
				v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, l5, base.B2i32(base.Ui32(l4) < base.Ui32(int32(2))))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					if v41 == int32(0) {
						v91 = int32(0)
						m.G0 = v14 + int32(16)
						return v91
					} else {
						v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
						if v46 != int32(1) {
							v91 = v41
							m.G0 = v14 + int32(16)
							return v91
						} else {
							v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
							if v49 == int64(0) {
								v91 = v41
								m.G0 = v14 + int32(16)
								return v91
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 872, 4)))
								v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, l3)
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									return int32(0)
								} else {
									if int32(63) <= v55 {
										v59 = int32(63)
									} else {
										v59 = v55
									}
									if int64(base.Ui64(v49)>>(uint(base.I64_extend_i32_u(v59))%64))&int64(1) == int64(0) {
										v91 = v41
										m.G0 = v14 + int32(16)
										return v91
									} else {
										v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if base.Ui32(int32(5)) < base.Ui32(l4) {
											v76 = int32(8800889)
											v77 = int32(3)
										} else {
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4<<(uint(int32(2))%32))), 16762748, 4)))
											v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16762772, 1))))
											v76 = v74
											v77 = v75
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v77
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v76
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 888, 4)))
										v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, l3)
										mBase = m.M
										v85 = m.ExcPending
										if v85 != 0 {
											return int32(0)
										} else {
											F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility(m, l0, v67, v21, v66, v14+int32(8), v84, l5, v41)
											mBase = m.M
											v87 = m.ExcPending
											if v87 != 0 {
												return int32(0)
											} else {
												v91 = v41
												m.G0 = v14 + int32(16)
												return v91
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				if v28 == int32(0) {
					v91 = v16
					m.G0 = v14 + int32(16)
					return v91
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 556, 4)))
					v41 = m.T0[v40].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, l5, base.B2i32(base.Ui32(l4) < base.Ui32(int32(2))))
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						if v41 == int32(0) {
							v91 = int32(0)
							m.G0 = v14 + int32(16)
							return v91
						} else {
							v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 1))))
							if v46 != int32(1) {
								v91 = v41
								m.G0 = v14 + int32(16)
								return v91
							} else {
								v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
								if v49 == int64(0) {
									v91 = v41
									m.G0 = v14 + int32(16)
									return v91
								} else {
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 872, 4)))
									v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, l3)
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return int32(0)
									} else {
										if int32(63) <= v55 {
											v59 = int32(63)
										} else {
											v59 = v55
										}
										if int64(base.Ui64(v49)>>(uint(base.I64_extend_i32_u(v59))%64))&int64(1) == int64(0) {
											v91 = v41
											m.G0 = v14 + int32(16)
											return v91
										} else {
											v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if base.Ui32(int32(5)) < base.Ui32(l4) {
												v76 = int32(8800889)
												v77 = int32(3)
											} else {
												v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4<<(uint(int32(2))%32))), 16762748, 4)))
												v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16762772, 1))))
												v76 = v74
												v77 = v75
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v77
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v76
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 888, 4)))
											v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, l3)
											mBase = m.M
											v85 = m.ExcPending
											if v85 != 0 {
												return int32(0)
											} else {
												F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility(m, l0, v67, v21, v66, v14+int32(8), v84, l5, v41)
												mBase = m.M
												v87 = m.ExcPending
												if v87 != 0 {
													return int32(0)
												} else {
													v91 = v41
													m.G0 = v14 + int32(16)
													return v91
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
func F__ZNK5Field4packEPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 152, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			base.MemoryCopy(m, l1, l2, v6)
		} else {
		}
		return v6 + l1
	}
}
func F__ZNK5Field7key_cmpEPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 268, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, l0, v4, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZNK5TABLE38check_assignability_all_visible_fieldsER4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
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
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v4 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 588, 4)))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = l1
	v13 = v8
	v14 = v4
	v15 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v14)), 0, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 89, 1))))
	if v20 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 264, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, v24, v19, l2)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v34 = v11
	v35 = v13
	goto L8
L8:
	;
	v39 = v15 + int32(1)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 588, 4)))
	if base.Ui32(v39) < base.Ui32(v40) {
		v11 = v34
		v13 = v35
		v14 = v14 + int32(4)
		v15 = v39
		goto L4
	} else {
		goto L14
	}
L9:
	;
	return int32(0)
L10:
	;
	if v27 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(1)
L12:
	;
	goto L13
L13:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v34 = v23
	v35 = v33
	goto L8
L14:
	;
	goto L5
}
func F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v43 int64
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v59 int32
	_ = v59
	var v72 int64
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v94 int64
	_ = v94
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106, v106__h uint64
	_, _ = v106, v106__h
	var v109 int32
	_ = v109
	var v111 float64
	_ = v111
	var v112 float64
	_ = v112
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(80)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v15 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v13 + int32(80)
	return
L2:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if v79 != int32(46) {
		goto L24
	} else {
		goto L25
	}
L3:
	;
	v19 = v15 + v16
	goto L5
L4:
	;
	v19 = v5
	goto L5
L5:
	;
	if base.Ui32(v15) < base.Ui32(v19) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v26 = v5
	goto L9
L7:
	;
	goto L8
L8:
	;
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v72
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = v72
	F__ZNK6Parser7Integer13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, l0, l1, v13+int32(16), l3)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L17
	} else {
		goto L21
	}
L9:
	;
	v31 = v26 + v15
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if v32 == int32(46) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	if v26 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v59 = v26 + int32(1)
	if v15+v59 != v19 {
		v26 = v59
		goto L9
	} else {
		goto L20
	}
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 8))) = int64(0)
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 1))) = uint8(v39)
	goto L2
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = v15
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v43
	F__ZNK6Parser7Integer13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v13+int32(56), l1, v13+int32(8), l3)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return
L18:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 1))))
	if v51 != int32(1) {
		goto L2
	} else {
		goto L19
	}
L19:
	;
	base.Simd_p_fx818(m, v13, l0)
	goto L1
L20:
	;
	goto L10
L21:
	;
	goto L1
L22:
	;
	v109 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v109)
	v111 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 8)))
	v112 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_add(v111, v112)
	goto L1
L23:
	;
	base.Simd_p_fx819(m, v13, l0)
	goto L1
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 8))) = int64(0)
	v84 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 1))) = uint8(v84)
	goto L23
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 4))) = v31 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 4))) = v15 ^ int32(-1) + v19 - v26
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v94
	F__ZNK6Parser13Fraction_body13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m, v13+int32(32), l1+int32(36), v13, l3)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L17
	} else {
		goto L27
	}
L27:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 1))))
	if v102 != int32(1) {
		goto L22
	} else {
		goto L28
	}
L28:
	;
	goto L23
}
func F__ZNK6Schema21make_item_func_substrEP3THDRK21Lex_substring_spec_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int64
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v125, v125__h uint64
	_, _ = v125, v125__h
	var v128 int32
	_ = v128
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v10 != 0 {
		v12 = F_alloc_root(m, v9, int32(152))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v12 == int32(0) {
				return int32(0)
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v70 = F__ZN4ItemC2EP3THD(m, v12, l1)
				mBase = m.M
				v71 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 96, 4))) = v71
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 80, 4))) = v71
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(16277044)
				v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 68, 2))))
				v79 = v77 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 68, 2))) = uint16(v79)
				v82 = F_thd_alloc(m, l1, int32(12))
				mBase = m.M
				v83 = m.ExcPending
				if v83 != 0 {
					v84 = int32(m.ExcTag)
					v85 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v88 = F__ZN16Item_basic_valueD2Ev(m, v70)
					mBase = m.M
					v89 = m.ExcPending
					if v89 != 0 {
					} else {
						{
							m.ExcTag = uint32(v84)
							m.ExcVals[0] = uint64(v85)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4))) = v82
					if v82 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 96, 4))) = int32(3)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v69
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4))) = v68
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 84, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4))) = v67
					} else {
					}
					v99 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 112, 1))) = uint8(v99)
					v101 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 104, 8))) = v101
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 120, 8))) = v101
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(16360184)
					v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 70, 2))))
					v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
					v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 70, 2))))
					v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 70, 2))))
					v113 = v107 | (v108 | (v109 | v110))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 70, 2))) = uint16(v113)
					v117 = v70
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4))) = int32(18519724)
					v123 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 2))) = uint16(v123)
					v125, v125__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v117, int32(132), v125, v125__h)
					v128 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 148, 2))) = uint16(v128)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = int32(16549748)
					return v117
				}
			}
		}
	} else {
		v23 = F_alloc_root(m, v9, int32(152))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v23 == int32(0) {
				return int32(0)
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v37 = F__ZN4ItemC2EP3THD(m, v23, l1)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4))) = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4))) = int32(0)
				v42 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 1))) = uint8(v42)
				v44 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 104, 8))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 92, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 88, 4))) = v35
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 120, 8))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(16360184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 84, 4))) = v37 + int32(88)
				v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 2))))
				v57 = v55 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 2))) = uint16(v57)
				v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 70, 2))))
				v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 70, 2))))
				v61 = v59 | v60
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 70, 2))) = uint16(v61)
				v117 = v37
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 128, 4))) = int32(18519724)
				v123 = int32(39)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 2))) = uint16(v123)
				v125, v125__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v117, int32(132), v125, v125__h)
				v128 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 148, 2))) = uint16(v128)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = int32(16549748)
				return v117
			}
		}
	}
}
func F__ZNK7handler17compare_key_partsERK5FieldRK17Column_definitionRK16st_key_part_infoS8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 484, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 != 0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
			if v15 != v16 {
				v18 = int32(3)
			} else {
				v18 = int32(0)
			}
			v19 = v18
		} else {
			v19 = int32(3)
		}
		return v19
	}
}
func F__ZNK7sp_head33check_standalone_routine_end_nameEPK7sp_name(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v30 int64
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int64
	_ = v46
	var v48 int64
	_ = v48
	var v51 int64
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int64
	_ = v72
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(1120)
	m.G0 = v10
	if l1 == v3 {
		v127 = v3
		m.G0 = v10 + int32(1120)
		return v127
	} else {
		v15 = l0 + int32(20)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v18 != 0 {
			v19 = v16
		} else {
			v19 = int32(0)
		}
		if v19 == int32(0) {
			if v18 == v16 {
				v44 = int32(0)
				v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
				v48 = int64(32)
				v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
				v60 = m.T0[v59].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v46), base.I32_wrap_i64(int64(base.Ui64(v46)>>(uint(v48)%64))), base.I32_wrap_i64(v51), base.I32_wrap_i64(int64(base.Ui64(v51)>>(uint(v48)%64))), v44)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					return int32(0)
				} else {
					if v60 == int32(0) {
						v127 = v44
						m.G0 = v10 + int32(1120)
						return v127
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 600, 4))) = int32(16435020)
						v68 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 604, 1))) = uint8(v68)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1116, 4))) = l1
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						if v71 != 0 {
							v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = v73
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = int32(46)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v71
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 8))) = base.I64_rotl(v72, int64(32))
							v82 = v10 + int32(604)
							v87 = F_my_snprintf(m, v82, int32(512), int32(8505050), v10+int32(48))
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								return int32(0)
							} else {
								v90 = v82
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 596, 4))) = v15
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(16435020)
								v95 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 1))) = uint8(v95)
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								if v97 != 0 {
									v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v99
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(46)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v97
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = base.I64_rotl(v98, int64(32))
									v108 = v10 + int32(84)
									v113 = F_my_snprintf(m, v108, int32(512), int32(8505050), v10+int32(16))
									mBase = m.M
									v114 = m.ExcPending
									if v114 != 0 {
										return int32(0)
									} else {
										v116 = v108
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
										F_my_error(m, int32(4083), int32(0), v10)
										mBase = m.M
										v123 = m.ExcPending
										if v123 != 0 {
											return int32(0)
										} else {
											v127 = int32(1)
											m.G0 = v10 + int32(1120)
											return v127
										}
									}
								} else {
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									v116 = v115
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
									F_my_error(m, int32(4083), int32(0), v10)
									mBase = m.M
									v123 = m.ExcPending
									if v123 != 0 {
										return int32(0)
									} else {
										v127 = int32(1)
										m.G0 = v10 + int32(1120)
										return v127
									}
								}
							}
						} else {
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v90 = v89
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 596, 4))) = v15
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(16435020)
							v95 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 1))) = uint8(v95)
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							if v97 != 0 {
								v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v99
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(46)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v97
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = base.I64_rotl(v98, int64(32))
								v108 = v10 + int32(84)
								v113 = F_my_snprintf(m, v108, int32(512), int32(8505050), v10+int32(16))
								mBase = m.M
								v114 = m.ExcPending
								if v114 != 0 {
									return int32(0)
								} else {
									v116 = v108
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
									F_my_error(m, int32(4083), int32(0), v10)
									mBase = m.M
									v123 = m.ExcPending
									if v123 != 0 {
										return int32(0)
									} else {
										v127 = int32(1)
										m.G0 = v10 + int32(1120)
										return v127
									}
								}
							} else {
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								v116 = v115
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
								F_my_error(m, int32(4083), int32(0), v10)
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
									return int32(0)
								} else {
									v127 = int32(1)
									m.G0 = v10 + int32(1120)
									return v127
								}
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 600, 4))) = int32(16435020)
				v68 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 604, 1))) = uint8(v68)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1116, 4))) = l1
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				if v71 != 0 {
					v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = v73
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = int32(46)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v71
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 8))) = base.I64_rotl(v72, int64(32))
					v82 = v10 + int32(604)
					v87 = F_my_snprintf(m, v82, int32(512), int32(8505050), v10+int32(48))
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						return int32(0)
					} else {
						v90 = v82
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 596, 4))) = v15
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(16435020)
						v95 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 1))) = uint8(v95)
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						if v97 != 0 {
							v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v99
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(46)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v97
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = base.I64_rotl(v98, int64(32))
							v108 = v10 + int32(84)
							v113 = F_my_snprintf(m, v108, int32(512), int32(8505050), v10+int32(16))
							mBase = m.M
							v114 = m.ExcPending
							if v114 != 0 {
								return int32(0)
							} else {
								v116 = v108
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
								F_my_error(m, int32(4083), int32(0), v10)
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
									return int32(0)
								} else {
									v127 = int32(1)
									m.G0 = v10 + int32(1120)
									return v127
								}
							}
						} else {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							v116 = v115
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
							F_my_error(m, int32(4083), int32(0), v10)
							mBase = m.M
							v123 = m.ExcPending
							if v123 != 0 {
								return int32(0)
							} else {
								v127 = int32(1)
								m.G0 = v10 + int32(1120)
								return v127
							}
						}
					}
				} else {
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v90 = v89
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 596, 4))) = v15
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(16435020)
					v95 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 1))) = uint8(v95)
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					if v97 != 0 {
						v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
						v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v99
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(46)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v97
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = base.I64_rotl(v98, int64(32))
						v108 = v10 + int32(84)
						v113 = F_my_snprintf(m, v108, int32(512), int32(8505050), v10+int32(16))
						mBase = m.M
						v114 = m.ExcPending
						if v114 != 0 {
							return int32(0)
						} else {
							v116 = v108
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
							F_my_error(m, int32(4083), int32(0), v10)
							mBase = m.M
							v123 = m.ExcPending
							if v123 != 0 {
								return int32(0)
							} else {
								v127 = int32(1)
								m.G0 = v10 + int32(1120)
								return v127
							}
						}
					} else {
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
						v116 = v115
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
						F_my_error(m, int32(4083), int32(0), v10)
						mBase = m.M
						v123 = m.ExcPending
						if v123 != 0 {
							return int32(0)
						} else {
							v127 = int32(1)
							m.G0 = v10 + int32(1120)
							return v127
						}
					}
				}
			}
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			v27 = int64(32)
			v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 108, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
			v38 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v24, base.I32_wrap_i64(v25), base.I32_wrap_i64(int64(base.Ui64(v25)>>(uint(v27)%64))), base.I32_wrap_i64(v30), base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(v27)%64))), int32(0))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				if v38 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 600, 4))) = int32(16435020)
					v68 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 604, 1))) = uint8(v68)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1116, 4))) = l1
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					if v71 != 0 {
						v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = v73
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = int32(46)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v71
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 8))) = base.I64_rotl(v72, int64(32))
						v82 = v10 + int32(604)
						v87 = F_my_snprintf(m, v82, int32(512), int32(8505050), v10+int32(48))
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int32(0)
						} else {
							v90 = v82
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 596, 4))) = v15
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(16435020)
							v95 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 1))) = uint8(v95)
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							if v97 != 0 {
								v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v99
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(46)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v97
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = base.I64_rotl(v98, int64(32))
								v108 = v10 + int32(84)
								v113 = F_my_snprintf(m, v108, int32(512), int32(8505050), v10+int32(16))
								mBase = m.M
								v114 = m.ExcPending
								if v114 != 0 {
									return int32(0)
								} else {
									v116 = v108
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
									F_my_error(m, int32(4083), int32(0), v10)
									mBase = m.M
									v123 = m.ExcPending
									if v123 != 0 {
										return int32(0)
									} else {
										v127 = int32(1)
										m.G0 = v10 + int32(1120)
										return v127
									}
								}
							} else {
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
								v116 = v115
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
								F_my_error(m, int32(4083), int32(0), v10)
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
									return int32(0)
								} else {
									v127 = int32(1)
									m.G0 = v10 + int32(1120)
									return v127
								}
							}
						}
					} else {
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v90 = v89
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 596, 4))) = v15
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(16435020)
						v95 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 1))) = uint8(v95)
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						if v97 != 0 {
							v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v99
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(46)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v97
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = base.I64_rotl(v98, int64(32))
							v108 = v10 + int32(84)
							v113 = F_my_snprintf(m, v108, int32(512), int32(8505050), v10+int32(16))
							mBase = m.M
							v114 = m.ExcPending
							if v114 != 0 {
								return int32(0)
							} else {
								v116 = v108
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
								F_my_error(m, int32(4083), int32(0), v10)
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
									return int32(0)
								} else {
									v127 = int32(1)
									m.G0 = v10 + int32(1120)
									return v127
								}
							}
						} else {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
							v116 = v115
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
							F_my_error(m, int32(4083), int32(0), v10)
							mBase = m.M
							v123 = m.ExcPending
							if v123 != 0 {
								return int32(0)
							} else {
								v127 = int32(1)
								m.G0 = v10 + int32(1120)
								return v127
							}
						}
					}
				} else {
					v44 = int32(0)
					v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					v48 = int64(32)
					v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
					v60 = m.T0[v59].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v46), base.I32_wrap_i64(int64(base.Ui64(v46)>>(uint(v48)%64))), base.I32_wrap_i64(v51), base.I32_wrap_i64(int64(base.Ui64(v51)>>(uint(v48)%64))), v44)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						if v60 == int32(0) {
							v127 = v44
							m.G0 = v10 + int32(1120)
							return v127
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 600, 4))) = int32(16435020)
							v68 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 604, 1))) = uint8(v68)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1116, 4))) = l1
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							if v71 != 0 {
								v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = v73
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = int32(46)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v71
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 8))) = base.I64_rotl(v72, int64(32))
								v82 = v10 + int32(604)
								v87 = F_my_snprintf(m, v82, int32(512), int32(8505050), v10+int32(48))
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									v90 = v82
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 596, 4))) = v15
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(16435020)
									v95 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 1))) = uint8(v95)
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									if v97 != 0 {
										v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v99
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(46)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v97
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = base.I64_rotl(v98, int64(32))
										v108 = v10 + int32(84)
										v113 = F_my_snprintf(m, v108, int32(512), int32(8505050), v10+int32(16))
										mBase = m.M
										v114 = m.ExcPending
										if v114 != 0 {
											return int32(0)
										} else {
											v116 = v108
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
											F_my_error(m, int32(4083), int32(0), v10)
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												return int32(0)
											} else {
												v127 = int32(1)
												m.G0 = v10 + int32(1120)
												return v127
											}
										}
									} else {
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
										v116 = v115
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
										F_my_error(m, int32(4083), int32(0), v10)
										mBase = m.M
										v123 = m.ExcPending
										if v123 != 0 {
											return int32(0)
										} else {
											v127 = int32(1)
											m.G0 = v10 + int32(1120)
											return v127
										}
									}
								}
							} else {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v90 = v89
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 596, 4))) = v15
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(16435020)
								v95 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 1))) = uint8(v95)
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								if v97 != 0 {
									v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
									v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v99
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(46)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v97
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = base.I64_rotl(v98, int64(32))
									v108 = v10 + int32(84)
									v113 = F_my_snprintf(m, v108, int32(512), int32(8505050), v10+int32(16))
									mBase = m.M
									v114 = m.ExcPending
									if v114 != 0 {
										return int32(0)
									} else {
										v116 = v108
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
										F_my_error(m, int32(4083), int32(0), v10)
										mBase = m.M
										v123 = m.ExcPending
										if v123 != 0 {
											return int32(0)
										} else {
											v127 = int32(1)
											m.G0 = v10 + int32(1120)
											return v127
										}
									}
								} else {
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									v116 = v115
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v116
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v90
									F_my_error(m, int32(4083), int32(0), v10)
									mBase = m.M
									v123 = m.ExcPending
									if v123 != 0 {
										return int32(0)
									} else {
										v127 = int32(1)
										m.G0 = v10 + int32(1120)
										return v127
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
func F__ZNK7sys_var16global_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	return v4 + int32(27400680)
}
func F__ZNK7sys_var17default_value_ptrEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	return l0 + int32(56)
}
func F__ZNK7sys_var17session_value_ptrEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	return l1 + v4 + int32(1800)
}
func F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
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
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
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
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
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
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v164 int64
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v14 = v10
	goto L2
L1:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 17029044, 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v63 = l1 + int32(4)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v57 != 0 {
		goto L16
	} else {
		goto L17
	}
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4)))
	if base.Ui32(l4) < base.Ui32(v19) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v57 = int32(0)
	goto L1
L4:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	if v50 != 0 {
		v14 = v50
		goto L2
	} else {
		goto L14
	}
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
	if v21 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v21<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
	if base.Ui32(v31) < base.Ui32(l4) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v35 = v21
	v36 = v24
	goto L8
L8:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	if l4 != v39 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v57 = v38
	goto L1
L10:
	;
	v44 = v35 - int32(1)
	if v44 != 0 {
		v35 = v44
		v36 = v36 + int32(4)
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	goto L4
L14:
	;
	goto L3
L15:
	;
	return
L16:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v69 = v65 + int32(9)
	goto L18
L17:
	;
	v69 = int32(0)
	goto L18
L18:
	;
	v74 = v64 + (v69 + (l5 + v61 + v60 + v59))
	v77 = F__ZN13Binary_string11realloc_rawEm(m, v63, v74+int32(4))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return
L20:
	;
	if v77 != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v83 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+(v74+int32(3)))), 0, 1))) = uint8(v83)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v89 = v86 + int32(1)
	if v89 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v100 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v98)), 0, 1))) = uint8(v100)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v102 + int32(1)
	if v57 == int32(0) {
		goto L15
	} else {
		goto L26
	}
L23:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	base.MemoryCopy(m, v90+v91, v85, v89)
	goto L25
L24:
	;
	goto L25
L25:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v94 + v86
	goto L22
L26:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v112 = v109 + int32(1)
	if v112 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 17029040, 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 17029044, 0, 4)))
	v126 = v123 + int32(1)
	if v126 != 0 {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	base.MemoryCopy(m, v113+v114, v108, v112)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v117 + v109
	goto L27
L31:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v137 = int32(91)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v135)), 0, 1))) = uint8(v137)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v140 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v139 + v140
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v147 = v144 + v140
	if v147 != 0 {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	base.MemoryCopy(m, v127+v128, v121, v126)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v131 + v123
	goto L31
L35:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v158 = int32(64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v156)), 0, 1))) = uint8(v158)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v160 + int32(1)
	v164 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	v168 = v166 + v167
	v170 = F_longlong10_to_str(m, v164, v168, int32(10))
	mBase = m.M
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v170 - v168 + v172
	goto L39
L36:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	base.MemoryCopy(m, v148+v149, v143, v147)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4))) = v152 + v144
	goto L35
L39:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v178 = int32(93)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v176)), 0, 1))) = uint8(v178)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v180 + int32(1)
	goto L15
}
func F__ZNK9btr_cur_t18search_info_updateEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v214 int32
	_ = v214
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int64
	_ = v264
	var v266 int64
	_ = v266
	var v267 int64
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v297 int32
	_ = v297
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int64
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v354 int64
	_ = v354
	var v356 int64
	_ = v356
	var v359 int64
	_ = v359
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int64
	_ = v422
	var v424 int64
	_ = v424
	var v425 int64
	_ = v425
	var v432 int32
	_ = v432
	v19 = m.G0
	v21 = v19 - int32(512)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
	v29 = v24 - v26 - int32(99)
	if int32(1)<<(uint(v29)%32)&int32(139269) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v21 + int32(512)
	return
L2:
	;
	v37 = base.B2i32(base.Ui32(v29) <= base.Ui32(int32(17)))
	goto L4
L3:
	;
	v37 = int32(0)
	goto L4
L4:
	;
	if v37 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v39 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v25, int32(216), 4)))))
	v41 = base.AtomicLoad32_16u(m, v25, int32(212))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	v46 = int32(base.Ui32(v42)>>(uint(int32(10))%32)) & int32(1023)
	if v46 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4)))
	v52 = v49 & int32(1023)
	goto L8
L7:
	;
	v52 = v46
	goto L8
L8:
	;
	v54 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v23, int32(72), 4)))))
	v56 = base.AtomicLoad32_8u(m, v23, int32(69))
	if v56 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L9:
	;
	if v39 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L10:
	;
	base.AtomicStore32_16(m, v25, int32(212), v231)
	v243 = v230
	v246 = int32(0)
	goto L9
L11:
	;
	v226 = v41 + int32(1)
	if v226&int32(65535) != v226 {
		v243 = v169
		v246 = v178
		goto L9
	} else {
		goto L45
	}
L12:
	;
	if (base.B2i32(base.Ui32(v41) < base.Ui32(int32(base.Ui32(v201)>>(uint(int32(4))%32))))|v184)&int32(1) != 0 {
		goto L11
	} else {
		goto L44
	}
L13:
	;
	v214 = int32(0)
	base.AtomicStore32_8(m, v23, int32(70), v214)
	v230 = v205
	v231 = int32(1)
	goto L10
L14:
	;
	v178 = int32(0)
	v180 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v25, int32(208), 4)))))
	v184 = base.B2i32(v180 == v169) & base.B2i32(v39 != v178)
	base.AtomicStore32_8(m, v23, int32(70), v184)
	if base.Ui32(v170&int32(255)) < base.Ui32(int32(100)) {
		goto L11
	} else {
		goto L42
	}
L15:
	;
	if v41 == int32(0) {
		v205 = v158
		goto L13
	} else {
		goto L41
	}
L16:
	;
	v155 = v56 + int32(1)
	base.AtomicStore32_8(m, v23, int32(69), v155)
	v158 = v146
	v159 = v155
	goto L15
L17:
	;
	v59 = int32(-2147483647)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v23, int32(72), 4))), uint32(v59))
	v63 = int32(0)
	base.AtomicStore32_8(m, v23, int32(68), v63)
	v146 = v59
	goto L16
L18:
	;
	goto L19
L19:
	;
	v67 = v54 & int32(65535)
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 2))))
	if base.B2i32(base.Ui32(v52) <= base.Ui32(v67))&base.B2i32(base.Ui32(v52) <= base.Ui32(v69)) != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if base.Ui32(int32(99)) < base.Ui32(v56) {
		v158 = v54
		v159 = v56
		goto L15
	} else {
		goto L40
	}
L21:
	;
	v73 = base.B2i32(v54 < int32(0))
	v74 = int32(16)
	v80 = int32(base.Ui32(v54)>>(uint(v74)%32))&int32(32767) | v67<<(uint(v74)%32)
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 2))))
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 2))))
	v85 = v81 | v82<<(uint(v74)%32)
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 2))))
	v91 = v88 | v69<<(uint(v74)%32)
	if base.B2i32(v73 != base.B2i32(v80 <= v85))&(v73^base.B2i32(v91 < v80)) != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	if v91 != v85 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v130 = int32(0)
	base.AtomicStore32_8(m, v23, int32(68), v130)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v23, int32(72), 4))), uint32(v129))
	v135 = int32(1)
	base.AtomicStore32_8(m, v23, int32(69), v135)
	if v41 != 0 {
		v169 = v129
		v170 = v56
		goto L14
	} else {
		goto L39
	}
L24:
	;
	v129 = v81<<(uint(int32(16))%32) | v82 + int32(65536) | int32(-2147483648)
	goto L23
L25:
	;
	if v85 <= v91 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v112 = int32(0)
	base.AtomicStore32_8(m, v23, int32(68), v112)
	v115 = int32(-2147483647)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v23, int32(72), 4))), uint32(v115))
	base.AtomicStore32_8(m, v23, int32(69), v112)
	v205 = v115
	goto L13
L28:
	;
	if base.Ui32(v52) <= base.Ui32(v69) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(v52) <= base.Ui32(v82) {
		v129 = v52
		goto L23
	} else {
		goto L35
	}
L31:
	;
	v129 = v52 | int32(-2147483648)
	goto L23
L32:
	;
	goto L33
L33:
	;
	if base.Ui32(v69) <= base.Ui32(v82) {
		goto L24
	} else {
		goto L34
	}
L34:
	;
	v129 = v82 - int32(2147483647)
	goto L23
L35:
	;
	if base.Ui32(v69) < base.Ui32(v82) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v129 = v69 + int32(1)
	goto L23
L37:
	;
	goto L38
L38:
	;
	v129 = v88<<(uint(int32(16))%32) | v69 + int32(65536)
	goto L23
L39:
	;
	v205 = v129
	goto L13
L40:
	;
	v146 = v54
	goto L16
L41:
	;
	v169 = v158
	v170 = v159
	goto L14
L42:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
	v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+int32(54))), 0, 2))))
	v195 = int32(8)
	v201 = (v194<<(uint(v195)%32) | int32(base.Ui32(v194)>>(uint(v195)%32))) & int32(65535)
	if base.Ui32(int32(base.Ui32(v41)>>(uint(int32(1))%32))) <= base.Ui32(v201) {
		goto L12
	} else {
		goto L43
	}
L43:
	;
	v243 = v169
	v246 = v169
	goto L9
L44:
	;
	v243 = v169
	v246 = v169
	goto L9
L45:
	;
	v230 = v169
	v231 = v226
	goto L10
L46:
	;
	if v246 == int32(0) {
		goto L1
	} else {
		goto L112
	}
L47:
	;
	if v23 != v39 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj(m, v25, int32(0), v21)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v259 != int32(3) {
		goto L46
	} else {
		goto L53
	}
L51:
	;
	return
L52:
	;
	goto L46
L53:
	;
	v262 = m.G0
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 8)))
	v266 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18671496, 0, 4))))
	v267 = base.I64_rem_u_s(v264, v266)
	v270 = base.I32_wrap_i64(v267) << (uint(int32(7)) % 32)
	v272 = v270 + int32(18671552)
	v274 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v270, int32(18671632), 4)))))
	if v274 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	goto L63
L55:
	;
	goto L56
L56:
	;
	v276 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(0))
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v285 = base.AtomicRmwXchg32(m, v272, int32(80), v276)
	if v285 == int32(0) {
		goto L54
	} else {
		goto L61
	}
L58:
	;
	m.ExcPending = 0
	m.G0 = v262
	F__ZSt9terminatev(m)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L51
	} else {
		goto L60
	}
L59:
	;
	goto L57
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v285)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L51
	} else {
		goto L62
	}
L62:
	;
	goto L54
L63:
	;
	goto L69
L64:
	;
	if v311 != 0 {
		goto L73
	} else {
		goto L74
	}
L66:
	;
	goto L64
L67:
	;
	v311 = v309
	goto L66
L68:
	;
	v309 = int32(10)
	goto L67
L69:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	switch v297&int32(2147483647) - int32(2147483646) {
	case 0:
		v309 = int32(6)
		goto L67
	case 1:
		goto L68
	default:
		goto L71
	}
L70:
	;
	v311 = int32(0)
	goto L66
L71:
	;
	v305 = base.AtomicRmwCmpxchg32(m, v272, int32(0), v297, v297+int32(1))
	if v305 != v297 {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, v272)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L51
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v318 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v25, int32(216), 4)))))
	if v318 != 0 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	goto L75
L77:
	;
	goto L96
L78:
	;
	v320 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v25, int32(208), 4)))))
	if v320 != v243 {
		goto L77
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v365 = base.AtomicLoad32_8u(m, int32(18671488), int32(0))
	if v365 != 0 {
		goto L77
	} else {
		goto L94
	}
L81:
	;
	v323 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v263, int32(72), 4)))))
	if v323 != v243 {
		goto L77
	} else {
		goto L82
	}
L82:
	;
	v326 = v243 & int32(2147483647)
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 168, 4)))
	v329 = v327 - v328
	v330 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 42, 1))))
	if v330 < int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	F__ZN7btr_sea9partition6insertEjPKh(m, v272, v342, v327)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L51
	} else {
		goto L91
	}
L84:
	;
	switch v329 - int32(99) {
	case 0, 13:
		goto L77
	default:
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	switch v329 - int32(101) {
	case 0, 15:
		goto L77
	default:
		goto L89
	}
L87:
	;
	v335 = F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj(m, v327, v263, v326)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L51
	} else {
		goto L88
	}
L88:
	;
	v342 = v335
	goto L83
L89:
	;
	v339 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 8)))
	v340 = F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj(m, v327, v339, v326)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L51
	} else {
		goto L90
	}
L90:
	;
	v342 = v340
	goto L83
L91:
	;
	v346 = int32(0)
	v347 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v347&int32(64) == v346 {
		goto L77
	} else {
		goto L92
	}
L92:
	;
	v352 = int32(27564424)
	v354 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564424, 0, 8)))
	v356 = v354 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564424, 0, 8))) = v356
	v359 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564432, 0, 8)))
	if v354 < v359 {
		goto L77
	} else {
		goto L93
	}
L93:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27564432, 0, 8))) = v356
	goto L77
L94:
	;
	F__ZN7btr_sea9partition15rollback_insertEv(m, v272)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L51
	} else {
		goto L95
	}
L95:
	;
	goto L77
L96:
	;
	goto L100
L97:
	;
	goto L46
L99:
	;
	goto L97
L100:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	v385 = int32(1)
	v389 = v384 & int32(2147483647)
	if v389 != v385 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v396 != 0 {
		goto L109
	} else {
		goto L110
	}
L102:
	;
	v392 = v384 - v385
	goto L104
L103:
	;
	v392 = int32(0)
	goto L104
L104:
	;
	if v389 != int32(2147483647) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v396 = v392
	goto L107
L106:
	;
	v396 = int32(0)
	goto L107
L107:
	;
	v398 = base.AtomicRmwCmpxchg32(m, v272, int32(0), v384, v396)
	if v398 != v384 {
		goto L100
	} else {
		goto L108
	}
L108:
	;
	goto L101
L109:
	;
	goto L99
L110:
	;
	v400 = int32(0)
	if base.B2i32(v383 == v400)&base.B2i32(v400 <= v384) != 0 {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	F___wasilibc_futex_wake_wasix(m, v272, v389)
	mBase = m.M
	goto L109
L112:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v422 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 8)))
	v424 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18671496, 0, 4))))
	v425 = base.I64_rem_u_s(v422, v424)
	F__ZL32btr_search_build_page_hash_indexP12dict_index_tP11buf_block_tRN7btr_sea9partitionEj(m, v420, v421, base.I32_wrap_i64(v425)<<(uint(int32(7))%32)+int32(18671552), v246)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L51
	} else {
		goto L113
	}
L113:
	;
	goto L1
}
func F__ZNK9in_string12type_handlerEv(m *base.Module, l0 int32) int32 {
	return int32(18767888)
}
