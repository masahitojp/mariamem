package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19Create_func_degrees12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 1))) = uint8(v18)
			v24 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4))) = v17 + int32(88)
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))))
			v36 = v34 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))) = uint16(v36)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = int32(18519836)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 2))) = uint16(v38)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 144, 8))) = v24
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 136, 8))) = int64(4633260481411531256)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16393992)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4))) = int32(7)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = int32(8497995)
		} else {
		}
		return v7
	}
}
func F__ZN19Create_func_isempty12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v21 int32
	_ = v21
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v57 int64
	_ = v57
	var v62 int64
	_ = v62
	var v67 int32
	_ = v67
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(160))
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
			v21 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v21
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v19)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v37 = v35 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v37)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16361128)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v39)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4))) = int32(18519724)
			v49, v49__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v18, int32(136), v49, v49__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 152, 2))) = uint16(v21)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4))) = int32(16459208)
			v57 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16458308)
			v62 = v57 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v62)>>(uint(int64(32))%64))) != 0 {
				v67 = int32(-1)
			} else {
				v67 = base.I32_wrap_i64(v62)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v67
		} else {
		}
		return v8
	}
}
func F__ZN19Create_func_sformat13create_nativeEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106, v106__h uint64
	_, _ = v106, v106__h
	var v107 int32
	_ = v107
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v185, v185__h uint64
	_, _ = v185, v185__h
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v215 int32
	_ = v215
	var v216 int64
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l3 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if int32(0) < v14 {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v28 = F_alloc_root(m, v26, int32(136))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v12
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v28 == int32(0) {
					v225 = int32(0)
					m.G0 = v12 + int32(16)
					return v225
				} else {
					v39 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, v28, l1, l3)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(16550676)
						v43 = int32(39)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 2))) = uint16(v43)
						v45 = m.G0
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 96, 4)))
						v51 = base.I64_extend_i32_u(v48) * int64(24)
						v52 = base.I32_wrap_i64(v51)
						if base.I32_wrap_i64(int64(base.Ui64(v51)>>(uint(int64(32))%64))) != 0 {
							v58 = int32(-1)
						} else {
							v58 = v52 | int32(4)
						}
						v59 = F_alloc_root(m, v46, v58)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							m.ExcPending = 0
							m.G0 = v45
							F__ZSt9terminatev(m)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								v215 = int32(m.ExcTag)
								v216 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								v219 = F__ZN16Item_basic_valueD2Ev(m, v39)
								mBase = m.M
								v220 = m.ExcPending
								if v220 != 0 {
								} else {
									{
										m.ExcTag = uint32(v215)
										m.ExcVals[0] = uint64(v216)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v59 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 128, 4))) = int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v48
								v72 = int32(4)
								if v48 == int32(0) {
								} else {
									v77 = int32(24)
									v78 = v52 - v77
									v80 = base.I32_div_u_s(v78, v77)
									v82 = v80 + int32(1)
									v84 = v82 & int32(3)
									if base.Ui32(int32(72)) <= base.Ui32(v78) {
										v92 = int32(0)
										v94 = v82 & int32(536870908)
										for {
											v99 = v92 + v59
											v100 = int32(4)
											v102 = int32(18519724)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v100)), 0, 4))) = v102
											v106, v106__h = 0x0, 0x0
											v107 = int32(0)
											base.Simd_p_v128_store(m, v99+int32(8), v107, v106, v106__h)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(24))), 0, 2))) = uint16(v107)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(28))), 0, 4))) = v102
											base.Simd_p_v128_store(m, v99+int32(32), v107, v106, v106__h)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(48))), 0, 2))) = uint16(v107)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(52))), 0, 4))) = v102
											base.Simd_p_v128_store(m, v99+int32(56), v107, v106, v106__h)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(72))), 0, 2))) = uint16(v107)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(76))), 0, 4))) = v102
											base.Simd_p_v128_store(m, v99+int32(80), v107, v106, v106__h)
											v148 = int32(96)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v148)), 0, 2))) = uint16(v107)
											v155 = v94 - v100
											if v155 != 0 {
												v92 = v92 + v148
												v94 = v155
												continue
											} else {
												break
											}
											break
										}
										if v84 == int32(0) {
										} else {
											v164 = v92 + int32(100)
											v173 = v164 + v59
											v174 = v84 * int32(24)
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = int32(18519724)
												v185, v185__h = 0x0, 0x0
												v186 = int32(0)
												base.Simd_p_v128_store(m, v173+int32(4), v186, v185, v185__h)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+int32(20))), 0, 2))) = uint16(v186)
												v192 = int32(24)
												v195 = v174 - v192
												if v195 != 0 {
													v173 = v173 + v192
													v174 = v195
													continue
												} else {
													break
												}
												break
											}
										}
									} else {
										v164 = v72
										v173 = v164 + v59
										v174 = v84 * int32(24)
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = int32(18519724)
											v185, v185__h = 0x0, 0x0
											v186 = int32(0)
											base.Simd_p_v128_store(m, v173+int32(4), v186, v185, v185__h)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+int32(20))), 0, 2))) = uint16(v186)
											v192 = int32(24)
											v195 = v174 - v192
											if v195 != 0 {
												v173 = v173 + v192
												v174 = v195
												continue
											} else {
												break
											}
											break
										}
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 128, 4))) = v59 + v72
							}
							v225 = v39
							m.G0 = v12 + int32(16)
							return v225
						}
					}
				}
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v17
			v19 = int32(0)
			F_my_error(m, int32(1582), v19, v12)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v225 = v19
				m.G0 = v12 + int32(16)
				return v225
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v17
		v19 = int32(0)
		F_my_error(m, int32(1582), v19, v12)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v225 = v19
			m.G0 = v12 + int32(16)
			return v225
		}
	}
}
