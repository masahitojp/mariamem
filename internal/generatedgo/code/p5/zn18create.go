package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18Create_func_buffer12create_2_argEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v111 int32
	_ = v111
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v10 = F_alloc_root(m, v8, int32(416))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 != 0 {
			v21 = F__ZN4ItemC2EP3THD(m, v10, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 4))) = int32(0)
			v26 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v26)
			v28 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 120, 8))) = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 84, 4))) = v21 + int32(88)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))))
			v41 = v39 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 2))) = uint16(v41)
			v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			v45 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 2))) = uint16(v45)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(16459560)
			v49 = v44 | v43
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 70, 2))) = uint16(v49)
			v52 = v21 + int32(128)
			v53 = int32(64)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(8192)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4))) = v21 + int32(140)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v53
			v67 = base.I32_div_u_s(int32(8184), v53)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4))) = v67
			v69 = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 4))) = v69
			v71 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 176, 4))) = v71
			v73, v73__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v21, int32(188), v73, v73__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 204, 2))) = uint16(v71)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 208, 4))) = v69
			base.Simd_p_v128_store(m, v21, int32(212), v73, v73__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 228, 2))) = uint16(v71)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 248, 4))) = v69
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 244, 4))) = v71
			base.Simd_p_v128_store(m, v21, int32(252), v73, v73__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 2))) = uint16(v71)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 272, 8))) = int64(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 280, 1))) = uint8(v71)
			base.Simd_p_v128_store(m, v21, int32(284), v73, v73__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 172, 4))) = v21 + int32(168)
			v111 = F__ZN14Gcalc_dyn_listC2Emm(m, v21+int32(344), int32(36))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 68, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 52, 4))) = v111 + int32(56)
		} else {
		}
		return v10
	}
}
func F__ZN18Create_func_crc32c13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 152, 4))) = int32(5258)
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
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 152, 4))) = int32(5258)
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
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 152, 4))) = int32(5258)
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
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 152, 4))) = int32(5258)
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
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 152, 4))) = int32(5258)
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
func F__ZN18Create_func_isnull12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v50 int64
	_ = v50
	var v55 int64
	_ = v55
	var v60 int32
	_ = v60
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4))) = int32(16247740)
			v50 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16246840)
			v55 = v50 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v55)>>(uint(int64(32))%64))) != 0 {
				v60 = int32(-1)
			} else {
				v60 = base.I32_wrap_i64(v55)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v60
		} else {
		}
		return v8
	}
}
func F__ZN18Create_func_pointn12create_2_argEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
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
			v42 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 2))) = uint16(v42)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4))) = int32(32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16452732)
			v48 = v41 | v40
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v48)
		} else {
		}
		return v8
	}
}
