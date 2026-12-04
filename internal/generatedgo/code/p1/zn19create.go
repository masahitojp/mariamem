package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN19Create_func_ceiling12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(144))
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
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			v19 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v19)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v37 = v35 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v37)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v39)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(128))), 0, 4))) = int32(18769848)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(18522012)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16391464)
		} else {
		}
		return v8
	}
}
func F__ZN19Create_func_quarter12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v48 int64
	_ = v48
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(128))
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
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			v19 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v19)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v37 = v35 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v37)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(18522012)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16363304)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v39)
			v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16646688)
			v53 = v48 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(int64(32))%64))) != 0 {
				v58 = int32(-1)
			} else {
				v58 = base.I32_wrap_i64(v53)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v58
		} else {
		}
		return v8
	}
}
func F__ZN19Create_func_reverse12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46, v46__h uint64
	_, _ = v46, v46__h
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(152))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN4ItemC2EP3THD(m, v7, l1)
			mBase = m.M
			v18 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = v18
			v20 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = v20
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 1))) = uint8(v18)
			v24 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4))) = v17 + int32(88)
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))))
			v36 = v34 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))) = uint16(v36)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v39 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 2))) = uint16(v39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 2))) = uint16(v38)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16542672)
			v46, v46__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v17, int32(132), v46, v46__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 2))) = uint16(v20)
		} else {
		}
		return v7
	}
}
func F__ZN19Create_func_soundex12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46, v46__h uint64
	_, _ = v46, v46__h
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(152))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN4ItemC2EP3THD(m, v7, l1)
			mBase = m.M
			v18 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = v18
			v20 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = v20
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 1))) = uint8(v18)
			v24 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4))) = v17 + int32(88)
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))))
			v36 = v34 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))) = uint16(v36)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v39 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 2))) = uint16(v39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 2))) = uint16(v38)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16570520)
			v46, v46__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v17, int32(132), v46, v46__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 2))) = uint16(v20)
		} else {
		}
		return v7
	}
}
func F__ZN19Create_func_subtime12create_2_argEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(136))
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
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = int32(0)
			v23 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v23)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v38 = v36 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v38)
			v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 8))) = int64(-4294967296)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16677428)
			v46 = v41 | v40
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v46)
		} else {
		}
		return v8
	}
}
func F__ZN19create_table_info_t24create_table_update_dictEP12dict_table_tP5trx_tRK14HA_CREATE_INFORK5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v238 int64
	_ = v238
	var v241 int64
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v332 int32
	_ = v332
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v451 int32
	_ = v451
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v472 int64
	_ = v472
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v495 int32
	_ = v495
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	v5 = int32(0)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	if v18 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v42 = int32(0)
	v44 = int32(12288)
	if base.B2i32(v39&int32(16384) == v42)&base.B2i32(v39&v44 != v44) == v42 {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v21 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v37
	goto L1
L5:
	;
	v24 = v23
	goto L8
L6:
	;
	goto L7
L7:
	;
	v37 = int32(0)
	goto L4
L8:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 37, 1))))
	if v26&int32(16) != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 60, 4)))
	if v31 != 0 {
		v24 = v31
		goto L8
	} else {
		goto L13
	}
L11:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v30 = F_strcmp(m, v29, int32(8721105))
	mBase = m.M
	if v30 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v37 = v24
	goto L4
L13:
	;
	goto L9
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v69
	if v39&int32(65536) == int32(0) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v51 = int32(21)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4))), uint32(v51))
	v69 = int32(1)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 164, 4)))
	v65 = int32(base.Ui32(v55)>>(uint(int32(11))%32))&int32(6) | v60<<(uint(int32(3))%32)&int32(24)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4))), uint32(v65))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 120, 4)))
	v69 = v68
	goto L14
L18:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 132, 4)))
	if v83 != 0 {
		goto L24
	} else {
		goto L25
	}
L19:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
	v77 = F__Z26innobase_fts_load_stopwordP12dict_table_tP5trx_tP3THD(m, l0, int32(0), v76)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	return
L21:
	;
	if v77 == int32(0) {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	F__Z22fts_optimize_add_tableP12dict_table_t(m, l0)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L18
L24:
	;
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 8)))
	goto L27
L25:
	;
	goto L26
L26:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	F__Z32innobase_parse_hint_from_commentP3THDP12dict_table_tPK11TABLE_SHARE(m, v515, l0, v516)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L20
	} else {
		goto L140
	}
L27:
	;
	v86 = l0 + int32(256)
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	if v93&int32(15) == int32(0) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v238 = int64(1)
	if base.Ui64(v84) <= base.Ui64(v238) {
		goto L77
	} else {
		goto L78
	}
L30:
	;
	goto L28
L31:
	;
	v99 = int32(10)
	v101 = base.AtomicRmwCmpxchg32(m, v86, int32(4), int32(0), v99)
	v234 = v101 & v99
	goto L30
L32:
	;
	goto L33
L33:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4)))
	v107 = v105 & int32(1073741823)
	v108 = m.G1
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(4))), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 20, 4)))
	if v107 != v112 {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	v234 = v227
	goto L30
L35:
	;
	v227 = v221
	goto L34
L36:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4))) = v197
	v200 = v111 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4))) = v200
	v203 = l0 + int32(272)
	if v197 != v200 {
		goto L73
	} else {
		goto L74
	}
L37:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
	if v184 == int32(0) {
		v194 = v181
		goto L36
	} else {
		goto L69
	}
L38:
	;
	v137 = int32(56)
	if v107 == int32(1073741822) {
		v221 = v137
		goto L35
	} else {
		goto L45
	}
L39:
	;
	if v104&int32(8) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	if v104&int32(3) != int32(1) {
		goto L38
	} else {
		goto L43
	}
L41:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
	if int32(0) <= v118 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4))) = int32(0)
	v181 = v105 & int32(1073741824)
	goto L37
L43:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v130) {
		v221 = int32(6)
		goto L35
	} else {
		goto L44
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4))) = v130 + int32(1)
	v227 = int32(0)
	goto L34
L45:
	;
	if v107 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v104&int32(128) != 0 {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	if v105 == int32(0) {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v227 = int32(10)
	goto L34
L50:
	;
	if v104&int32(4) != 0 {
		goto L46
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 76, 4)))
	if v149 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	v162 = v112
	goto L54
L54:
	;
	v167 = base.AtomicRmwCmpxchg32(m, v86, int32(4), v105, v162|v105&int32(1073741824))
	if v105 != v167 {
		goto L61
	} else {
		goto L62
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 76, 4))) = int32(-12)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 80, 4))) = l0 + int32(272)
	if v154 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v160 = v112 | int32(-2147483648)
	goto L60
L59:
	;
	v160 = v112
	goto L60
L60:
	;
	v162 = v160
	goto L54
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 80, 4))) = int32(0)
	v171 = int32(12)
	if v104&v171 == v171 {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	if v104&int32(8) == int32(0) {
		v194 = v105
		goto L36
	} else {
		goto L68
	}
L64:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 4)))
	if v175 != 0 {
		v221 = v137
		goto L35
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v227 = int32(10)
	goto L34
L67:
	;
	goto L66
L68:
	;
	v181 = v105
	goto L37
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 80, 4))) = int32(0)
	if v104&int32(4) != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v193 = int32(56)
	goto L72
L71:
	;
	v193 = int32(10)
	goto L72
L72:
	;
	v227 = v193
	goto L34
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197-int32(4))), 0, 4))) = v203
	goto L75
L74:
	;
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 72, 4))) = v203
	v209 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 80, 4))) = v209
	if v194 == v209 {
		v221 = v209
		goto L35
	} else {
		goto L76
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4))) = int32(0)
	v221 = int32(62)
	goto L35
L77:
	;
	v241 = v238
	goto L79
L78:
	;
	v241 = v84
	goto L79
L79:
	;
	if v234 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v86)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L20
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8))) = v241
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
	if v245&int32(64) != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L82
L84:
	;
	goto L137
L85:
	;
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 100, 2))))
	if v248 == int32(0) {
		v332 = v5
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	goto L106
L87:
	;
	v251 = int32(1)
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 116, 4)))
	if v248 != v251 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v262 = v253
	v265 = v5
	v267 = v5
	goto L91
L89:
	;
	v306 = v5
	v308 = v5
	goto L90
L90:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+v308<<(uint(int32(2))%32))), 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 124, 4)))
	if v321 != 0 {
		goto L101
	} else {
		goto L102
	}
L91:
	;
	v276 = int32(1)
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 124, 4)))
	if v279 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	if v248&int32(1) == int32(0) {
		v332 = v295
		goto L86
	} else {
		goto L100
	}
L93:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 4)))
	v283 = base.B2i32(v280 == int32(1))
	goto L95
L94:
	;
	v283 = v276
	goto L95
L95:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(4))), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 124, 4)))
	if v288 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 4, 4)))
	v292 = base.B2i32(v289 == int32(1))
	goto L98
L97:
	;
	v292 = v276
	goto L98
L98:
	;
	v295 = v292 + (v283 + v265)
	v297 = v267 + int32(2)
	if v248&int32(65534) != v297 {
		v262 = v262 + int32(8)
		v265 = v295
		v267 = v297
		goto L91
	} else {
		goto L99
	}
L99:
	;
	goto L92
L100:
	;
	v306 = v295
	v308 = v297
	goto L90
L101:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
	v325 = base.B2i32(v322 == int32(1))
	goto L103
L102:
	;
	v325 = v251
	goto L103
L103:
	;
	v332 = v325 + v306
	goto L86
L104:
	;
	v466 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))))
	v469 = (v461+int32(1))&int32(1023) | v466&int32(64512)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v469)
	v472 = v241 - int64(1)
	if v472 == int64(0) {
		goto L84
	} else {
		goto L135
	}
L106:
	;
	goto L107
L107:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 16, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 52, 4)))
	v356 = v353 + v332*int32(20)
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 24, 1))))
	if v357&int32(64) != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v461 = v451
	goto L104
L109:
	;
	v360 = int32(-1)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 28, 4)))
	v365 = int32(base.Ui32(v361)>>(uint(int32(20))%32)) & int32(1023)
	if v365 == int32(0) {
		v451 = v360
		goto L108
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v390 = int32(-1)
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349+int32(32))), 0, 4)))
	v395 = v393 & int32(1023)
	if v395 == int32(0) {
		v451 = v390
		goto L108
	} else {
		goto L119
	}
L112:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 40, 4)))
	v370 = v368
	v371 = int32(0)
	goto L113
L113:
	;
	v380 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370+int32(8))), 0, 2))))
	if v380&int32(4095) != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	v451 = v360
	goto L108
L115:
	;
	v388 = v371 + int32(1)
	if v365 != v388 {
		v370 = v370 + int32(12)
		v371 = v388
		goto L113
	} else {
		goto L118
	}
L116:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4)))
	if v383 != v356 {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v461 = v371
	goto L104
L118:
	;
	goto L114
L119:
	;
	goto L121
L121:
	;
	goto L122
L122:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 40, 4)))
	v425 = v423
	v426 = int32(0)
	goto L129
L129:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4)))
	if v356 != v433 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v451 = v390
	goto L108
L131:
	;
	v443 = v426 + int32(1)
	if v395 != v443 {
		v425 = v425 + int32(12)
		v426 = v443
		goto L129
	} else {
		goto L134
	}
L132:
	;
	v437 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425+int32(8))), 0, 2))))
	if v437&int32(4095) != 0 {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v461 = v426
	goto L104
L134:
	;
	goto L130
L135:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	F__Z17btr_write_autoincP5trx_tP12dict_index_tyb(m, l1, v475, v472, int32(0))
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L20
	} else {
		goto L136
	}
L136:
	;
	goto L84
L137:
	;
	v495 = F___pthread_mutex_unlock(m, v86)
	mBase = m.M
	goto L138
L138:
	;
	goto L26
L140:
	;
	return
}
func F__ZN19create_table_info_t26create_options_are_invalidEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	v2 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(80)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 144, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 108, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755804, 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18755812, 0, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, v18, v20)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(80)
	return v226
L2:
	;
	return int32(0)
L3:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v27 == int32(0) {
		v226 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if v16 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v101 = v15 + int32(1)
	if base.Ui32(int32(7)) < base.Ui32(v101) {
		v166 = v97
		goto L29
	} else {
		goto L30
	}
L6:
	;
	v97 = v2
	goto L5
L7:
	;
	goto L8
L8:
	;
	if v14&int32(1) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 108, 4)))
	if base.I32_popcnt(v47) != int32(1) {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746728, 0, 1))))
	if v37 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v41 = int32(0)
	F_my_error(m, int32(4047), v41, v41)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L2
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	v226 = int32(8770958)
	goto L1
L15:
	;
	v97 = int32(8770958)
	goto L5
L16:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = v47
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v85, int32(1), int32(1478), int32(8716650), v11-int32(-64))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L2
	} else {
		goto L28
	}
L17:
	;
	if v47&int32(31) == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v55 = int32(16)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v61 = int32(1) << (uint(v58-int32(10)) % 32)
	if base.Ui32(v55) <= base.Ui32(v61) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v64 = v55
	goto L21
L20:
	;
	v64 = v61
	goto L21
L21:
	;
	if base.Ui32(v64) < base.Ui32(v47) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = v47
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v66, int32(1), int32(1478), int32(8830633), v11+int32(48))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L2
	} else {
		goto L25
	}
L23:
	;
	v77 = v2
	goto L24
L24:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
	if v78 != 0 {
		v97 = v77
		goto L5
	} else {
		goto L26
	}
L25:
	;
	v77 = int32(8770958)
	goto L24
L26:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v79, int32(1), int32(1478), int32(8850231))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L2
	} else {
		goto L27
	}
L27:
	;
	goto L15
L28:
	;
	goto L15
L29:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 60, 4)))
	if v168 == int32(0) {
		v204 = v166
		goto L48
	} else {
		goto L49
	}
L30:
	;
	if int32(1)<<(uint(v101)%32)&int32(104) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v159, int32(1), int32(1478), int32(8839608))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L2
	} else {
		goto L47
	}
L32:
	;
	if int32(1)<<(uint(v101)%32)&int32(133) != 0 {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	if v16 == int32(0) {
		v166 = v97
		goto L29
	} else {
		goto L45
	}
L35:
	;
	if v101 != int32(4) {
		v166 = v97
		goto L29
	} else {
		goto L36
	}
L36:
	;
	if v14&int32(1) == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
	if v130 != 0 {
		v166 = v97
		goto L29
	} else {
		goto L43
	}
L38:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746728, 0, 1))))
	if v121 == int32(0) {
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v125 = int32(0)
	F_my_error(m, int32(4047), v125, v125)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L2
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	v226 = int32(8730822)
	goto L1
L43:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(8791289)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v131, int32(1), int32(1478), int32(8850122), v11+int32(16))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L2
	} else {
		goto L44
	}
L44:
	;
	v166 = int32(8730822)
	goto L29
L45:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15<<(uint(int32(2))%32)+int32(16882008))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v149
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v144, int32(1), int32(1478), int32(8859608), v11+int32(32))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L2
	} else {
		goto L46
	}
L46:
	;
	v166 = int32(8770958)
	goto L29
L47:
	;
	v166 = int32(8776087)
	goto L29
L48:
	;
	v208 = int32(0)
	if base.B2i32(v15 == int32(3))|base.B2i32(v16 != v208) == v208 {
		v226 = v204
		goto L1
	} else {
		goto L66
	}
L49:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	if v171 == int32(0) {
		v204 = v166
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18919068, 0, 1))))
	if v175 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
	if v183 != 0 {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 170, 1))))
	if v176 != 0 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8717948)
	F_my_error(m, int32(1618), int32(2048), v11)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L2
	} else {
		goto L54
	}
L54:
	;
	v204 = v166
	goto L48
L55:
	;
	v191 = v167
	goto L57
L56:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v184, int32(1), int32(1478), int32(8850176))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L2
	} else {
		goto L58
	}
L57:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 128, 4)))
	if v192&int32(1) != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v191 = v190
	goto L57
L59:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v195, int32(1), int32(1478), int32(8836092))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L2
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	if v183 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v204 = int32(8717948)
	goto L48
L63:
	;
	v203 = v166
	goto L65
L64:
	;
	v203 = int32(8717948)
	goto L65
L65:
	;
	v204 = v203
	goto L48
L66:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.Ui32(v214) < base.Ui32(int32(16385)) {
		v226 = v204
		goto L1
	} else {
		goto L67
	}
L67:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v217, int32(1), int32(1478), int32(8844466))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L2
	} else {
		goto L68
	}
L68:
	;
	if v16 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v225 = int32(8770958)
	goto L71
L70:
	;
	v225 = int32(8776087)
	goto L71
L71:
	;
	v226 = v225
	goto L1
}
