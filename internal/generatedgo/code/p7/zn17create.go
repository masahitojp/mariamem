package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Create_func_crc3213create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int64
	_ = v73
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v108 int64
	_ = v108
	var v115 int64
	_ = v115
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v145 int64
	_ = v145
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v169, v169__h uint64
	_, _ = v169, v169__h
	var v177 int64
	_ = v177
	var v184 int64
	_ = v184
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l3 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if base.Ui32(int32(-3)) < base.Ui32(v13-int32(3)) {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v28 == int32(18586424) {
				v123 = int32(0)
				v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v127 = F_alloc_root(m, v125, int32(160))
				mBase = m.M
				v128 = m.ExcPending
				if v128 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v134 = m.ExcPending
					if v134 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v127 == int32(0) {
						v194 = int32(0)
					} else {
						v138 = F__ZN4ItemC2EP3THD(m, v127, l1)
						mBase = m.M
						v139 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 96, 4))) = v139
						v141 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 80, 4))) = v141
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 112, 1))) = uint8(v139)
						v145 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 104, 8))) = v145
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 88, 4))) = v123
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 120, 8))) = v145
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(16362360)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 84, 4))) = v138 + int32(88)
						v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 68, 2))))
						v157 = v155 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 68, 2))) = uint16(v157)
						v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 70, 2))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4))) = int32(18522012)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(16363304)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 70, 2))) = uint16(v159)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 128, 4))) = int32(18521900)
						v169, v169__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v138, int32(132), v169, v169__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 148, 2))) = uint16(v141)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 152, 4))) = int32(5257)
						v177 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(16589992)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 10, 1))) = uint8(v139)
						v184 = v177 * int64(21)
						if base.I32_wrap_i64(int64(base.Ui64(v184)>>(uint(int64(32))%64))) != 0 {
							v189 = int32(-1)
						} else {
							v189 = base.I32_wrap_i64(v184)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4))) = v189
						v194 = v138
					}
					m.G0 = v11 + int32(16)
					return v194
				}
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v34 = v13 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v32
				if v34 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
					v123 = v40
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v127 = F_alloc_root(m, v125, int32(160))
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v134 = m.ExcPending
						if v134 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v127 == int32(0) {
							v194 = int32(0)
						} else {
							v138 = F__ZN4ItemC2EP3THD(m, v127, l1)
							mBase = m.M
							v139 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 96, 4))) = v139
							v141 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 80, 4))) = v141
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 112, 1))) = uint8(v139)
							v145 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 104, 8))) = v145
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 88, 4))) = v123
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 120, 8))) = v145
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(16362360)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 84, 4))) = v138 + int32(88)
							v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 68, 2))))
							v157 = v155 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 68, 2))) = uint16(v157)
							v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 70, 2))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 8))) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4))) = int32(18522012)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(16363304)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 70, 2))) = uint16(v159)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 128, 4))) = int32(18521900)
							v169, v169__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v138, int32(132), v169, v169__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 148, 2))) = uint16(v141)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 152, 4))) = int32(5257)
							v177 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(16589992)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 10, 1))) = uint8(v139)
							v184 = v177 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v184)>>(uint(int64(32))%64))) != 0 {
								v189 = int32(-1)
							} else {
								v189 = base.I32_wrap_i64(v184)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4))) = v189
							v194 = v138
						}
						m.G0 = v11 + int32(16)
						return v194
					}
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
					if v32 == int32(18586424) {
						v123 = v41
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v127 = F_alloc_root(m, v125, int32(160))
						mBase = m.M
						v128 = m.ExcPending
						if v128 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v134 = m.ExcPending
							if v134 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v127 == int32(0) {
								v194 = int32(0)
							} else {
								v138 = F__ZN4ItemC2EP3THD(m, v127, l1)
								mBase = m.M
								v139 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 96, 4))) = v139
								v141 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 80, 4))) = v141
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 112, 1))) = uint8(v139)
								v145 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 104, 8))) = v145
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 88, 4))) = v123
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 120, 8))) = v145
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(16362360)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 84, 4))) = v138 + int32(88)
								v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 68, 2))))
								v157 = v155 & int32(65531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 68, 2))) = uint16(v157)
								v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 70, 2))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4))) = int32(18522012)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(16363304)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 70, 2))) = uint16(v159)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 128, 4))) = int32(18521900)
								v169, v169__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v138, int32(132), v169, v169__h)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 148, 2))) = uint16(v141)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 152, 4))) = int32(5257)
								v177 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(16589992)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 10, 1))) = uint8(v139)
								v184 = v177 * int64(21)
								if base.I32_wrap_i64(int64(base.Ui64(v184)>>(uint(int64(32))%64))) != 0 {
									v189 = int32(-1)
								} else {
									v189 = base.I32_wrap_i64(v184)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4))) = v189
								v194 = v138
							}
							m.G0 = v11 + int32(16)
							return v194
						}
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v13 - int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v44
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
						if v50 == int32(0) {
							v123 = v41
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v127 = F_alloc_root(m, v125, int32(160))
							mBase = m.M
							v128 = m.ExcPending
							if v128 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v134 = m.ExcPending
								if v134 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v127 == int32(0) {
									v194 = int32(0)
								} else {
									v138 = F__ZN4ItemC2EP3THD(m, v127, l1)
									mBase = m.M
									v139 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 96, 4))) = v139
									v141 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 80, 4))) = v141
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 112, 1))) = uint8(v139)
									v145 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 104, 8))) = v145
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 88, 4))) = v123
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 120, 8))) = v145
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(16362360)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 84, 4))) = v138 + int32(88)
									v155 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 68, 2))))
									v157 = v155 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 68, 2))) = uint16(v157)
									v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4))) = int32(18522012)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(16363304)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 70, 2))) = uint16(v159)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 128, 4))) = int32(18521900)
									v169, v169__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v138, int32(132), v169, v169__h)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 148, 2))) = uint16(v141)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 152, 4))) = int32(5257)
									v177 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4))) = int32(16589992)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 10, 1))) = uint8(v139)
									v184 = v177 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v184)>>(uint(int64(32))%64))) != 0 {
										v189 = int32(-1)
									} else {
										v189 = base.I32_wrap_i64(v184)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4))) = v189
									v194 = v138
								}
								m.G0 = v11 + int32(16)
								return v194
							}
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v55 = F_alloc_root(m, v53, int32(160))
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								m.ExcPending = 0
								m.G0 = v11
								F__ZSt9terminatev(m)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v55 == int32(0) {
									v194 = int32(0)
								} else {
									v66 = F__ZN4ItemC2EP3THD(m, v55, l1)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 96, 4))) = int32(2)
									v69 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 4))) = v69
									v71 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 112, 1))) = uint8(v71)
									v73 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 104, 8))) = v73
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 92, 4))) = v50
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 88, 4))) = v41
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 120, 8))) = v73
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = int32(16362360)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 84, 4))) = v66 + int32(88)
									v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 68, 2))))
									v86 = v84 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 68, 2))) = uint16(v86)
									v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 70, 2))))
									v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = int32(18522012)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = int32(16363304)
									v96 = v88 | v89
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 70, 2))) = uint16(v96)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 128, 4))) = int32(18521900)
									v100, v100__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v66, int32(132), v100, v100__h)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 148, 2))) = uint16(v69)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 152, 4))) = int32(5257)
									v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = int32(16589992)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 10, 1))) = uint8(v71)
									v115 = v108 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v115)>>(uint(int64(32))%64))) != 0 {
										v120 = int32(-1)
									} else {
										v120 = base.I32_wrap_i64(v115)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4))) = v120
									v194 = v66
								}
								m.G0 = v11 + int32(16)
								return v194
							}
						}
					}
				}
			}
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v19
			v21 = int32(0)
			F_my_error(m, int32(1582), v21, v11)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v194 = v21
				m.G0 = v11 + int32(16)
				return v194
			}
		}
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v19
		v21 = int32(0)
		F_my_error(m, int32(1582), v21, v11)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v194 = v21
			m.G0 = v11 + int32(16)
			return v194
		}
	}
}
func F__ZN17Create_func_round13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v88 int64
	_ = v88
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v162 int64
	_ = v162
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	if l3 == int32(0) {
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v40
		v42 = int32(0)
		F_my_error(m, int32(1582), v42, v9)
		mBase = m.M
		v46 = m.ExcPending
		if v46 != 0 {
			return int32(0)
		} else {
			v200 = v42
			m.G0 = v9 + int32(16)
			return v200
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		switch v13 - int32(1) {
		case 0:
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v16 == int32(18586424) {
				v27 = int32(0)
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v20
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
				v27 = v25
			}
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v30 = F_alloc_root(m, v28, int32(96))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v30 != 0 {
					v124 = F__ZN4ItemC2EP3THD(m, v30, l1)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 12, 4))) = int32(18522012)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 88, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 80, 4))) = int32(16267728)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = int32(16266852)
					v135 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 56, 4))) = v135
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 52, 4))) = int32(8826259)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v135
				} else {
				}
				v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				v144 = F_alloc_root(m, v142, int32(144))
				mBase = m.M
				v145 = m.ExcPending
				if v145 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v151 = m.ExcPending
					if v151 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v144 == int32(0) {
						v200 = int32(0)
					} else {
						v155 = F__ZN4ItemC2EP3THD(m, v144, l1)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 96, 4))) = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 80, 4))) = int32(0)
						v160 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 112, 1))) = uint8(v160)
						v162 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 104, 8))) = v162
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 92, 4))) = v30
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 88, 4))) = v27
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 120, 8))) = v162
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(16362360)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 84, 4))) = v155 + int32(88)
						v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 68, 2))))
						v175 = v173 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 68, 2))) = uint16(v175)
						v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 70, 2))))
						v178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 70, 2))))
						v179 = v177 | v178
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 70, 2))) = uint16(v179)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(128))), 0, 4))) = int32(18769848)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 8))) = int64(957777707015)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 12, 4))) = int32(18522012)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 132, 8))) = int64(0)
						v194 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 140, 1))) = uint8(v194)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = int32(16393376)
						v200 = v155
					}
					m.G0 = v9 + int32(16)
					return v200
				}
			}
		case 1:
			v47 = int32(0)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			if v48 == int32(18586424) {
				v65 = v47
				v67 = int32(0)
			} else {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v52
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
				if v52 == int32(18586424) {
					v65 = v47
					v67 = v56
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v59
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
					v65 = v64
					v67 = v56
				}
			}
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v70 = F_alloc_root(m, v68, int32(144))
			mBase = m.M
			v71 = m.ExcPending
			if v71 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v77 = m.ExcPending
				if v77 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v70 == int32(0) {
					v200 = int32(0)
				} else {
					v81 = F__ZN4ItemC2EP3THD(m, v70, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 96, 4))) = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 80, 4))) = int32(0)
					v86 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 112, 1))) = uint8(v86)
					v88 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 104, 8))) = v88
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 92, 4))) = v65
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 88, 4))) = v67
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 120, 8))) = v88
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(16362360)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 84, 4))) = v81 + int32(88)
					v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 2))))
					v101 = v99 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 68, 2))) = uint16(v101)
					v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 70, 2))))
					v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
					v105 = v103 | v104
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 70, 2))) = uint16(v105)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(128))), 0, 4))) = int32(18769848)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4))) = int32(18522012)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 132, 8))) = int64(0)
					v120 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 140, 1))) = uint8(v120)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = int32(16393376)
					v200 = v81
				}
				m.G0 = v9 + int32(16)
				return v200
			}
		default:
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v40
			v42 = int32(0)
			F_my_error(m, int32(1582), v42, v9)
			mBase = m.M
			v46 = m.ExcPending
			if v46 != 0 {
				return int32(0)
			} else {
				v200 = v42
				m.G0 = v9 + int32(16)
				return v200
			}
		}
	}
}
func F__ZN17Create_func_rtrim12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(1)
	v15 = F__ZNK11Lex_trim_st23make_item_func_trim_stdEP3THD(m, v6+int32(4), l1)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		m.G0 = v6 + int32(16)
		return v15
	}
}
func F__ZN17Create_func_sleep12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int64
	_ = v97
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v120 int64
	_ = v120
	var v125 int64
	_ = v125
	var v130 int32
	_ = v130
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 108, 4))) = v11 | int32(64)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4))) = v16 & int32(-2049)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2320, 4)))
	if v20 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
	if v73 != 0 {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v23 == int32(0) {
		v53 = v20
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 1))))
	v63 = v61 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 40, 1))) = uint8(v63)
	goto L1
L4:
	;
	v27 = v15 + int32(120)
	if v23 == v27 {
		v53 = v20
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v29 = v20
	v32 = v23
	goto L6
L6:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 1))))
	v38 = int32(4)
	v39 = v37 | v38
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 1))) = uint8(v39)
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 1))))
	v43 = v41 | v38
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 1))) = uint8(v43)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	goto L8
L7:
	;
	v53 = v46
	goto L3
L8:
	;
	if v46 == int32(0) {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
	if v49 == int32(0) {
		v53 = v46
		goto L3
	} else {
		goto L10
	}
L10:
	;
	if v49 != v27 {
		v29 = v46
		v32 = v49
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 1))))
	v76 = v74 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 1))) = uint8(v76)
	goto L14
L13:
	;
	goto L14
L14:
	;
	goto L15
L15:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v80 = F_alloc_root(m, v78, int32(128))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v80 != 0 {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	return int32(0)
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L21:
	;
	v90 = F__ZN4ItemC2EP3THD(m, v80, l1)
	mBase = m.M
	v91 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 112, 1))) = uint8(v91)
	v97 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 104, 8))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 120, 8))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 84, 4))) = v90 + int32(88)
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 68, 2))))
	v109 = v107 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 68, 2))) = uint16(v109)
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(16363304)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 70, 2))) = uint16(v111)
	v120 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(16411908)
	v125 = v120 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	return v80
L24:
	;
	v130 = int32(-1)
	goto L26
L25:
	;
	v130 = base.I32_wrap_i64(v125)
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4))) = v130
	goto L23
}
