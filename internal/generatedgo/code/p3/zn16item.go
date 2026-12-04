package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Item_func_as_wkb7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11, v11__h uint64
	_, _ = v11, v11__h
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = int32(18521900)
	v11, v11__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v7, int32(28), v11, v11__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 2))) = uint16(v3)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v17, v7+int32(24))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		v56 = int32(m.ExcTag)
		v57 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
		if v60 == int32(1) {
			v63 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v63)
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
			F_my_free(m, v65)
			mBase = m.M
			v67 = m.ExcPending
			if v67 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v56)
					m.ExcVals[0] = uint64(v57)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v56)
				m.ExcVals[0] = uint64(v57)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 74, 1))))
		if v26 == int32(0) {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
			v33 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v7+int32(12), v31, v32)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				v56 = int32(m.ExcTag)
				v57 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
				if v60 == int32(1) {
					v63 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v63)
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
					F_my_free(m, v65)
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v56)
							m.ExcVals[0] = uint64(v57)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v56)
						m.ExcVals[0] = uint64(v57)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v33 == int32(0)))
				if v33 != 0 {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
					v46 = int32(4)
					v52 = F__ZN13Binary_string4copyEPKcm(m, l1+v46, v42+v46, v43-v46)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						v56 = int32(m.ExcTag)
						v57 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
						if v60 == int32(1) {
							v63 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v63)
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
							F_my_free(m, v65)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v56)
									m.ExcVals[0] = uint64(v57)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v56)
								m.ExcVals[0] = uint64(v57)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v78 = l1
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
						if v80 == int32(1) {
							v83 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v83)
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
							F_my_free(m, v85)
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v93 = m.ExcPending
								if v93 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v7 + int32(48)
								return v78
							}
						} else {
							m.G0 = v7 + int32(48)
							return v78
						}
					}
				} else {
					v78 = int32(0)
					v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
					if v80 == int32(1) {
						v83 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v83)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
						F_my_free(m, v85)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v7 + int32(48)
							return v78
						}
					} else {
						m.G0 = v7 + int32(48)
						return v78
					}
				}
			}
		} else {
			v39 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v39)
			v78 = int32(0)
			v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
			if v80 == int32(1) {
				v83 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v83)
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
				F_my_free(m, v85)
				mBase = m.M
				v87 = m.ExcPending
				if v87 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v7 + int32(48)
					return v78
				}
			} else {
				m.G0 = v7 + int32(48)
				return v78
			}
		}
	}
}
func F__ZN16Item_func_buffer11Transporter10start_lineEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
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
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v3 == int32(1073741824) {
		v6 = int32(1)
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v9 = F__ZN14Gcalc_function17reserve_op_bufferEj(m, v7, v6)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 != 0 {
				v57 = v6
				return v57
			} else {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v17)), 0, 4))) = int32(134217728)
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v21 + int32(4)
				v25 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v25)
				return int32(0)
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = int32(0)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v34 = F__ZN14Gcalc_function17reserve_op_bufferEj(m, v32, int32(2))
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			if v34 != 0 {
				v57 = int32(1)
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v37
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v42)), 0, 4))) = v39 + int32(0)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 4))) = v46 + int32(4)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(1)
				v52 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v52
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
				v57 = v52
			}
			return v57
		}
	}
}
func F__ZN16Item_func_buffer11Transporter13complete_polyEv(m *base.Module, l0 int32) int32 {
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
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
	v11 = v10 + v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v12 + v9
	return int32(0)
}
func F__ZN16Item_func_buffer11Transporter13complete_ringEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	v4 = F__ZN16Item_func_buffer11Transporter8completeEv(m, l0)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			v14 = int32(1)
		} else {
			F__ZN23Gcalc_shape_transporter12int_completeEv(m, l0)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(2)
			v14 = int32(0)
		}
		return v14
	}
}
func F__ZN16Item_func_bufferD0Ev(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = F__ZN16Item_func_bufferD2Ev(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F__ZN16Item_func_decode16crypto_transformEP6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 float64
	_ = v36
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
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v8 != 0 {
		v10 = l0 + int32(136)
		v15 = v7
		v16 = v8
		for {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
			v28 = base.I32_rem_u_s(v22+v23*int32(3), v27)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v28
			v33 = base.I32_rem_u_s(v28+v22+int32(33), v27)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v33
			v36 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 560, 4)))
			v42 = v38 ^ base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v28), v36), float64(255)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 560, 4))) = v42
			v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(184)+(v42^v44))), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v47)
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 560, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 560, 4))) = v47 ^ v49
			v52 = int32(1)
			v55 = v16 - v52
			if v55 != 0 {
				v15 = v15 + v52
				v16 = v55
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	return
}
func F__ZN16Item_func_encode4seedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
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
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v117, v117__h uint64
	_, _ = v117, v117__h
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v126, v126__h uint64
	_, _ = v126, v126__h
	var v129, v129__h uint64
	_, _ = v129, v129__h
	var v132, v132__h uint64
	_, _ = v132, v132__h
	var v135, v135__h uint64
	_, _ = v135, v135__h
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v150, v150__h uint64
	_, _ = v150, v150__h
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v156, v156__h uint64
	_, _ = v156, v156__h
	var v159, v159__h uint64
	_, _ = v159, v159__h
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v192 float64
	_ = v192
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v253 int64
	_ = v253
	var v256, v256__h uint64
	_, _ = v256, v256__h
	var v259 int32
	_ = v259
	var v260 int64
	_ = v260
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	v2 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(112)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = int64(343597383760)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 2))) = uint16(v2)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v13 + int32(32)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 148, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32, int32) int32)(m, v28, v13)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		v259 = int32(m.ExcTag)
		v260 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v13
		v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))))
		if v263 == int32(1) {
			v266 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))) = uint8(v266)
			v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
			F_my_free(m, v268)
			mBase = m.M
			v270 = m.ExcPending
			if v270 != 0 {
				m.ExcPending = 0
				m.G0 = v13
				F__ZSt9terminatev(m)
				mBase = m.M
				v278 = m.ExcPending
				if v278 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v259)
					m.ExcVals[0] = uint64(v260)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v259)
				m.ExcVals[0] = uint64(v260)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v31 == int32(0) {
		} else {
			v36 = v13 + int32(24)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
			if v38 == int32(0) {
				v86 = int32(305419889)
				v95 = int32(1345345333)
			} else {
				v50 = v37
				v51 = int32(1345345333)
				v52 = int32(305419889)
				v54 = int32(7)
				for {
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
					if v57 == int32(9) {
						v75 = v51
						v76 = v52
						v77 = v54
					} else {
						if v57 == int32(32) {
							v75 = v51
							v76 = v52
							v77 = v54
						} else {
							v66 = int32(8)
							v69 = (v51&int32(63)+v54)*v57 + v51<<(uint(v66)%32) ^ v51
							v75 = v69
							v76 = v69 ^ v52<<(uint(v66)%32) + v52
							v77 = v57 + v54
						}
					}
					v79 = v50 + int32(1)
					if base.Ui32(v79) < base.Ui32(v38+v37) {
						v50 = v79
						v51 = v75
						v52 = v76
						v54 = v77
						continue
					} else {
						break
					}
					break
				}
				v81 = int32(2147483647)
				v86 = v76 & v81
				v95 = v75 & v81
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v86
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v95
			v99 = l0 + int32(136)
			v101 = v13 + int32(24)
			v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
			v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 8))) = int64(4742290407612743680)
			v106 = int32(1073741823)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4))) = v106
			v109 = base.I32_rem_u_s(v103, v106)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v109
			v112 = base.I32_rem_u_s(v102, v106)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v112
			v114, v114__h = 0xf7f6f5f4f3f2f1f0, 0xfffefdfcfbfaf9f8
			base.Simd_p_v128_store(m, v99, int32(288), v114, v114__h)
			v117, v117__h = 0xe7e6e5e4e3e2e1e0, 0xefeeedecebeae9e8
			base.Simd_p_v128_store(m, v99, int32(272), v117, v117__h)
			v120, v120__h = 0xd7d6d5d4d3d2d1d0, 0xdfdedddcdbdad9d8
			base.Simd_p_v128_store(m, v99, int32(256), v120, v120__h)
			v123, v123__h = 0xc7c6c5c4c3c2c1c0, 0xcfcecdcccbcac9c8
			base.Simd_p_v128_store(m, v99, int32(240), v123, v123__h)
			v126, v126__h = 0xb7b6b5b4b3b2b1b0, 0xbfbebdbcbbbab9b8
			base.Simd_p_v128_store(m, v99, int32(224), v126, v126__h)
			v129, v129__h = 0xa7a6a5a4a3a2a1a0, 0xafaeadacabaaa9a8
			base.Simd_p_v128_store(m, v99, int32(208), v129, v129__h)
			v132, v132__h = 0x9796959493929190, 0x9f9e9d9c9b9a9998
			base.Simd_p_v128_store(m, v99, int32(192), v132, v132__h)
			v135, v135__h = 0x8786858483828180, 0x8f8e8d8c8b8a8988
			base.Simd_p_v128_store(m, v99, int32(176), v135, v135__h)
			v138, v138__h = 0x7776757473727170, 0x7f7e7d7c7b7a7978
			base.Simd_p_v128_store(m, v99, int32(160), v138, v138__h)
			v141, v141__h = 0x6766656463626160, 0x6f6e6d6c6b6a6968
			base.Simd_p_v128_store(m, v99, int32(144), v141, v141__h)
			v144, v144__h = 0x5756555453525150, 0x5f5e5d5c5b5a5958
			base.Simd_p_v128_store(m, v99, int32(128), v144, v144__h)
			v147, v147__h = 0x4746454443424140, 0x4f4e4d4c4b4a4948
			base.Simd_p_v128_store(m, v99, int32(112), v147, v147__h)
			v150, v150__h = 0x3736353433323130, 0x3f3e3d3c3b3a3938
			base.Simd_p_v128_store(m, v99, int32(96), v150, v150__h)
			v153, v153__h = 0x2726252423222120, 0x2f2e2d2c2b2a2928
			base.Simd_p_v128_store(m, v99, int32(80), v153, v153__h)
			v156, v156__h = 0x1716151413121110, 0x1f1e1d1c1b1a1918
			base.Simd_p_v128_store(m, v99, int32(64), v156, v156__h)
			v159, v159__h = 0x706050403020100, 0xf0e0d0c0b0a0908
			v160 = int32(48)
			base.Simd_p_v128_store(m, v99, v160, v159, v159__h)
			v166 = v160
			for {
				v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
				v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
				v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
				v184 = base.I32_rem_u_s(v178+v179*int32(3), v183)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4))) = v184
				v189 = base.I32_rem_u_s(v184+v178+int32(33), v183)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4))) = v189
				v192 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 8)))
				v197 = l0 + int32(184) + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(v184), v192), float64(255)))
				v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
				v199 = v99 + v166
				v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))) = uint8(v200)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v198)
				v204 = v166 + int32(1)
				if v204 != int32(304) {
					v166 = v204
					continue
				} else {
					break
				}
				break
			}
			v208 = l0 + int32(440)
			v211 = int32(0)
			for {
				v220 = v99 + v211
				v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(48))), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v223)), 0, 1))) = uint8(v211)
				v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(49))), 0, 1))))
				v231 = v211 + int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v228)), 0, 1))) = uint8(v231)
				v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(50))), 0, 1))))
				v238 = v211 + int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v235)), 0, 1))) = uint8(v238)
				v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(51))), 0, 1))))
				v245 = v211 + int32(3)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v242)), 0, 1))) = uint8(v245)
				v248 = v211 + int32(4)
				if v248 != int32(256) {
					v211 = v248
					continue
				} else {
					break
				}
				break
			}
			v251 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 560, 4))) = v251
			v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 40, 8))) = v253
			base.Simd_p_fx555(m, v99)
		}
		v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))))
		if v290 == int32(1) {
			v293 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 1))) = uint8(v293)
			v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
			F_my_free(m, v295)
			mBase = m.M
			v297 = m.ExcPending
			if v297 != 0 {
				m.ExcPending = 0
				m.G0 = v13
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
				m.G0 = v13 + int32(112)
				return base.B2i32(v31 == int32(0))
			}
		} else {
			m.G0 = v13 + int32(112)
			return base.B2i32(v31 == int32(0))
		}
	}
}
func F__ZN16Item_func_locate5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = F__ZN6String6appendEPKcm(m, l1, int32(8897421), int32(7))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 296, 4)))
		m.T0[v17].(func(*base.Module, int32, int32, int32))(m, v15, l1, l2)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			v20 = int32(44)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 13, 1))) = uint8(v20)
			v25 = F__ZN6String6appendEPKcm(m, l1, v8+int32(13), int32(1))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 296, 4)))
				m.T0[v30].(func(*base.Module, int32, int32, int32))(m, v28, l1, l2)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
					if v33 == int32(3) {
						v36 = int32(44)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 14, 1))) = uint8(v36)
						v41 = F__ZN6String6appendEPKcm(m, l1, v8+int32(14), int32(1))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 296, 4)))
							m.T0[v46].(func(*base.Module, int32, int32, int32))(m, v44, l1, l2)
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return
							} else {
								v50 = int32(41)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v50)
								v55 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									return
								} else {
									m.G0 = v8 + int32(16)
									return
								}
							}
						}
					} else {
						v50 = int32(41)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v50)
						v55 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							return
						} else {
							m.G0 = v8 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN16Item_func_nullif6int_opEv(m *base.Module, l0 int32) int64 {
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 876, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int64(0)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			v15 = int32(1)
			v19 = l0 + v14>>(uint(v15)%32) + int32(144)
			if v14&v15 != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v13)), 0, 4)))
				v25 = v24
			} else {
				v25 = v13
			}
			v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v19)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int64(0)
			} else {
				if v26 == int32(0) {
					v30 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
					return int64(0)
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 132, 4)))
					v38 = m.T0[v37].(func(*base.Module, int32) int64)(m, v35)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int64(0)
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 74, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v42)
						return v38
					}
				}
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
		v15 = int32(1)
		v19 = l0 + v14>>(uint(v15)%32) + int32(144)
		if v14&v15 != 0 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v13)), 0, 4)))
			v25 = v24
		} else {
			v25 = v13
		}
		v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v19)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int64(0)
		} else {
			if v26 == int32(0) {
				v30 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
				return int64(0)
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 132, 4)))
				v38 = m.T0[v37].(func(*base.Module, int32) int64)(m, v35)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int64(0)
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 74, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v42)
					return v38
				}
			}
		}
	}
}
func F__ZN16Item_func_nullif9native_opEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	if v7 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 876, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, v7)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			v16 = int32(1)
			v20 = l0 + v15>>(uint(v16)%32) + int32(144)
			if v15&v16 != 0 {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v14)), 0, 4)))
				v26 = v25
			} else {
				v26 = v14
			}
			v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v20)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				if v27 == int32(0) {
					v31 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v31)
					return v31
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 92, 4)))
					v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 592, 4)))
						v43 = m.T0[v42].(func(*base.Module, int32, int32, int32, int32) int32)(m, v39, l1, v36, l2)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return int32(0)
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v43)
							return v43
						}
					}
				}
			}
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
		v16 = int32(1)
		v20 = l0 + v15>>(uint(v16)%32) + int32(144)
		if v15&v16 != 0 {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v14)), 0, 4)))
			v26 = v25
		} else {
			v26 = v14
		}
		v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v20)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v27 == int32(0) {
				v31 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v31)
				return v31
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 92, 4)))
				v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 592, 4)))
					v43 = m.T0[v42].(func(*base.Module, int32, int32, int32, int32) int32)(m, v39, l1, v36, l2)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v43)
						return v43
					}
				}
			}
		}
	}
}
func F__ZN16Item_func_repeatD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16576060)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN16Item_func_strcmp18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 860, 4)))
	m.T0[v17].(func(*base.Module, int32, int32))(m, v11+int32(8), l0)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = int32(1)
		v26 = l0 + int32(176)
		v32 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v26, v11+int32(8), v13, int32(2), int32(23), v22)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			if v32 != 0 {
				v52 = v22
				m.G0 = v11 + int32(16)
				return v52
			} else {
				v39 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v26, v11+int32(8), v13, int32(2), int32(1), int32(0))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					if v39 != 0 {
						v52 = v22
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 88, 4)))
						if v43 < int32(0) {
							v48 = int32(-1)
						} else {
							v48 = v43 << (uint(int32(1)) % 32)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v48
						v52 = int32(0)
					}
					m.G0 = v11 + int32(16)
					return v52
				}
			}
		}
	}
}
func F__ZN16Item_func_substr18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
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
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v16
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 860, 4)))
	m.T0[v21].(func(*base.Module, int32, int32))(m, v12+int32(8), l0)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		v26 = int32(1)
		v28 = l0 + int32(4)
		v30 = l0 + int32(12)
		v36 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v30, v12+int32(8), v14, v26, int32(11), v26)
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			if v36 != 0 {
				v123 = v26
				m.G0 = v12 + int32(16)
				return v123
			} else {
				v40 = int32(1)
				v43 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v30, v12+int32(8), v14, v40, v40, int32(0))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					if v43 != 0 {
						v123 = v26
						m.G0 = v12 + int32(16)
						return v123
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 284, 4)))
						v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v46)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							if v49 != 0 {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 884, 4)))
								v53 = m.T0[v52].(func(*base.Module, int32) int64)(m, l0)
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return int32(0)
								} else {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
									v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 74, 1))))
									if v58 != 0 {
										v76 = int32(0)
									} else {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
										v60 = base.I32_wrap_i64(v53)
										if v60 < int32(0) {
											v63 = int32(0)
											v64 = v63 - v60
											if base.Ui32(v64) <= base.Ui32(v59) {
												v67 = v64
											} else {
												v67 = v63
											}
											v76 = v67
										} else {
											v70 = v59 - v60 + int32(1)
											if base.Ui32(v70) <= base.Ui32(v59) {
												v73 = v70
											} else {
												v73 = int32(0)
											}
											v76 = v73
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v76
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
									if v81 != int32(3) {
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
										v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v115 * v117
										v123 = int32(0)
										m.G0 = v12 + int32(16)
										return v123
									} else {
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
										v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 284, 4)))
										v88 = m.T0[v87].(func(*base.Module, int32) int32)(m, v85)
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											return int32(0)
										} else {
											if v88 == int32(0) {
												v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
												v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v115 * v117
												v123 = int32(0)
												m.G0 = v12 + int32(16)
												return v123
											} else {
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
												v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
												v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
												v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 132, 4)))
												v96 = m.T0[v95].(func(*base.Module, int32) int64)(m, v93)
												mBase = m.M
												v97 = m.ExcPending
												if v97 != 0 {
													return int32(0)
												} else {
													v98 = int32(0)
													v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
													v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 74, 1))))
													if v101 != 0 {
														v110 = v98
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v110
													} else {
														if v96 <= int64(0) {
															v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 10, 1))))
															if v104 != 0 {
																v107 = base.I32_wrap_i64(v96)
																v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
																if base.Ui32(v108) <= base.Ui32(v107) {
																} else {
																	v110 = v107
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v110
																}
															} else {
																v110 = v98
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v110
															}
														} else {
															if base.Ui64(int64(4294967294)) < base.Ui64(v96) {
															} else {
																v107 = base.I32_wrap_i64(v96)
																v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
																if base.Ui32(v108) <= base.Ui32(v107) {
																} else {
																	v110 = v107
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v110
																}
															}
														}
													}
													v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
													v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
													v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v115 * v117
													v123 = int32(0)
													m.G0 = v12 + int32(16)
													return v123
												}
											}
										}
									}
								}
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
								if v81 != int32(3) {
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v115 * v117
									v123 = int32(0)
									m.G0 = v12 + int32(16)
									return v123
								} else {
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 284, 4)))
									v88 = m.T0[v87].(func(*base.Module, int32) int32)(m, v85)
									mBase = m.M
									v89 = m.ExcPending
									if v89 != 0 {
										return int32(0)
									} else {
										if v88 == int32(0) {
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v115 * v117
											v123 = int32(0)
											m.G0 = v12 + int32(16)
											return v123
										} else {
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
											v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 132, 4)))
											v96 = m.T0[v95].(func(*base.Module, int32) int64)(m, v93)
											mBase = m.M
											v97 = m.ExcPending
											if v97 != 0 {
												return int32(0)
											} else {
												v98 = int32(0)
												v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 8, 4)))
												v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 74, 1))))
												if v101 != 0 {
													v110 = v98
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v110
												} else {
													if v96 <= int64(0) {
														v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 10, 1))))
														if v104 != 0 {
															v107 = base.I32_wrap_i64(v96)
															v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
															if base.Ui32(v108) <= base.Ui32(v107) {
															} else {
																v110 = v107
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v110
															}
														} else {
															v110 = v98
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v110
														}
													} else {
														if base.Ui64(int64(4294967294)) < base.Ui64(v96) {
														} else {
															v107 = base.I32_wrap_i64(v96)
															v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
															if base.Ui32(v108) <= base.Ui32(v107) {
															} else {
																v110 = v107
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v110
															}
														}
													}
												}
												v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
												v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
												v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v115 * v117
												v123 = int32(0)
												m.G0 = v12 + int32(16)
												return v123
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
func F__ZN16Item_func_tochar7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v498 int32
	_ = v498
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v515 int32
	_ = v515
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v591 int32
	_ = v591
	var v598 int32
	_ = v598
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v615 int32
	_ = v615
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v646 int32
	_ = v646
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v656 int32
	_ = v656
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v691 int32
	_ = v691
	var v698 int32
	_ = v698
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v715 int32
	_ = v715
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v820 int32
	_ = v820
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v865 int32
	_ = v865
	var v872 int32
	_ = v872
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v889 int32
	_ = v889
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v909 int32
	_ = v909
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v926 int32
	_ = v926
	var v931 int32
	_ = v931
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v946 int32
	_ = v946
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v955 int32
	_ = v955
	var v959 int32
	_ = v959
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v979 int32
	_ = v979
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v998 int32
	_ = v998
	var v1003 int32
	_ = v1003
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1027 int32
	_ = v1027
	var v1031 int32
	_ = v1031
	var v1037 int32
	_ = v1037
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1047 int32
	_ = v1047
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1068 int32
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1096 int32
	_ = v1096
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1106 int32
	_ = v1106
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1122 int32
	_ = v1122
	var v1125 int32
	_ = v1125
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1134 int32
	_ = v1134
	var v1136 int32
	_ = v1136
	var v1141 int32
	_ = v1141
	var v1148 int32
	_ = v1148
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1165 int32
	_ = v1165
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1190 int32
	_ = v1190
	var v1191 int32
	_ = v1191
	var v1196 int32
	_ = v1196
	var v1200 int32
	_ = v1200
	var v1202 int32
	_ = v1202
	var v1206 int32
	_ = v1206
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1222 int32
	_ = v1222
	var v1225 int32
	_ = v1225
	var v1230 int32
	_ = v1230
	var v1231 int32
	_ = v1231
	var v1234 int32
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1241 int32
	_ = v1241
	var v1248 int32
	_ = v1248
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1259 int32
	_ = v1259
	var v1265 int32
	_ = v1265
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1280 int32
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1296 int32
	_ = v1296
	var v1300 int32
	_ = v1300
	var v1302 int32
	_ = v1302
	var v1306 int32
	_ = v1306
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1322 int32
	_ = v1322
	var v1325 int32
	_ = v1325
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1341 int32
	_ = v1341
	var v1348 int32
	_ = v1348
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1365 int32
	_ = v1365
	var v1372 int32
	_ = v1372
	var v1373 int32
	_ = v1373
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1396 int32
	_ = v1396
	var v1400 int32
	_ = v1400
	var v1402 int32
	_ = v1402
	var v1406 int32
	_ = v1406
	var v1412 int32
	_ = v1412
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1416 int32
	_ = v1416
	var v1417 int32
	_ = v1417
	var v1422 int32
	_ = v1422
	var v1425 int32
	_ = v1425
	var v1430 int32
	_ = v1430
	var v1431 int32
	_ = v1431
	var v1434 int32
	_ = v1434
	var v1436 int32
	_ = v1436
	var v1441 int32
	_ = v1441
	var v1448 int32
	_ = v1448
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1457 int32
	_ = v1457
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1465 int32
	_ = v1465
	var v1472 int32
	_ = v1472
	var v1473 int32
	_ = v1473
	var v1480 int32
	_ = v1480
	var v1481 int32
	_ = v1481
	var v1486 int32
	_ = v1486
	var v1487 int32
	_ = v1487
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1495 int64
	_ = v1495
	var v1496 int32
	_ = v1496
	var v1500 int32
	_ = v1500
	var v1504 int64
	_ = v1504
	var v1505 int64
	_ = v1505
	var v1506 int32
	_ = v1506
	var v1510 int32
	_ = v1510
	var v1511 int32
	_ = v1511
	var v1515 int32
	_ = v1515
	var v1517 int32
	_ = v1517
	var v1521 int32
	_ = v1521
	var v1523 int32
	_ = v1523
	var v1527 int32
	_ = v1527
	var v1533 int32
	_ = v1533
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1543 int32
	_ = v1543
	var v1546 int32
	_ = v1546
	var v1551 int32
	_ = v1551
	var v1552 int32
	_ = v1552
	var v1555 int32
	_ = v1555
	var v1557 int32
	_ = v1557
	var v1562 int32
	_ = v1562
	var v1569 int32
	_ = v1569
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1578 int32
	_ = v1578
	var v1579 int32
	_ = v1579
	var v1580 int32
	_ = v1580
	var v1586 int32
	_ = v1586
	var v1591 int32
	_ = v1591
	var v1592 int32
	_ = v1592
	var v1599 int32
	_ = v1599
	var v1600 int32
	_ = v1600
	var v1604 int32
	_ = v1604
	var v1606 int32
	_ = v1606
	var v1610 int32
	_ = v1610
	var v1611 int32
	_ = v1611
	var v1612 int32
	_ = v1612
	var v1619 int32
	_ = v1619
	var v1624 int32
	_ = v1624
	var v1634 int32
	_ = v1634
	var v1636 int32
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1639 int32
	_ = v1639
	var v1642 int32
	_ = v1642
	var v1643 int32
	_ = v1643
	var v1648 int32
	_ = v1648
	var v1652 int32
	_ = v1652
	var v1653 int32
	_ = v1653
	var v1671 int32
	_ = v1671
	var v1682 int32
	_ = v1682
	var v1685 int32
	_ = v1685
	var v1686 int32
	_ = v1686
	var v1691 int32
	_ = v1691
	var v1695 int32
	_ = v1695
	var v1697 int32
	_ = v1697
	var v1698 int32
	_ = v1698
	var v1699 int32
	_ = v1699
	var v1703 int32
	_ = v1703
	var v1704 int32
	_ = v1704
	var v1709 int32
	_ = v1709
	var v1713 int32
	_ = v1713
	var v1715 int32
	_ = v1715
	var v1719 int32
	_ = v1719
	var v1725 int32
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1727 int32
	_ = v1727
	var v1729 int32
	_ = v1729
	var v1730 int32
	_ = v1730
	var v1735 int32
	_ = v1735
	var v1738 int32
	_ = v1738
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1747 int32
	_ = v1747
	var v1749 int32
	_ = v1749
	var v1754 int32
	_ = v1754
	var v1761 int32
	_ = v1761
	var v1767 int32
	_ = v1767
	var v1768 int32
	_ = v1768
	var v1770 int32
	_ = v1770
	var v1771 int32
	_ = v1771
	var v1772 int32
	_ = v1772
	var v1778 int32
	_ = v1778
	var v1785 int32
	_ = v1785
	var v1786 int32
	_ = v1786
	var v1793 int32
	_ = v1793
	var v1794 int32
	_ = v1794
	var v1800 int32
	_ = v1800
	var v1807 int32
	_ = v1807
	var v1808 int32
	_ = v1808
	var v1809 int32
	_ = v1809
	var v1810 int32
	_ = v1810
	var v1811 int32
	_ = v1811
	var v1812 int32
	_ = v1812
	var v1814 int32
	_ = v1814
	var v1815 int32
	_ = v1815
	var v1823 int32
	_ = v1823
	var v1830 int32
	_ = v1830
	var v1833 int32
	_ = v1833
	var v1847 int32
	_ = v1847
	var v1848 int32
	_ = v1848
	var v1850 int32
	_ = v1850
	var v1856 int32
	_ = v1856
	var v1859 int32
	_ = v1859
	var v1860 int32
	_ = v1860
	var v1861 int32
	_ = v1861
	var v1862 int32
	_ = v1862
	var v1870 int32
	_ = v1870
	var v1871 int32
	_ = v1871
	var v1876 int32
	_ = v1876
	var v1877 int32
	_ = v1877
	var v1880 int32
	_ = v1880
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1895 int32
	_ = v1895
	var v1907 int32
	_ = v1907
	var v1908 int32
	_ = v1908
	var v1909 int32
	_ = v1909
	var v1910 int32
	_ = v1910
	var v1912 int32
	_ = v1912
	var v1916 int32
	_ = v1916
	var v1917 int32
	_ = v1917
	var v1921 int64
	_ = v1921
	var v1923 int32
	_ = v1923
	var v1928 int64
	_ = v1928
	var v1929 int64
	_ = v1929
	var v1930 int32
	_ = v1930
	var v1934 int32
	_ = v1934
	var v1935 int32
	_ = v1935
	var v1939 int32
	_ = v1939
	var v1941 int32
	_ = v1941
	var v1945 int32
	_ = v1945
	var v1947 int32
	_ = v1947
	var v1951 int32
	_ = v1951
	var v1957 int32
	_ = v1957
	var v1958 int32
	_ = v1958
	var v1959 int32
	_ = v1959
	var v1961 int32
	_ = v1961
	var v1962 int32
	_ = v1962
	var v1967 int32
	_ = v1967
	var v1970 int32
	_ = v1970
	var v1975 int32
	_ = v1975
	var v1976 int32
	_ = v1976
	var v1979 int32
	_ = v1979
	var v1981 int32
	_ = v1981
	var v1986 int32
	_ = v1986
	var v1993 int32
	_ = v1993
	var v1999 int32
	_ = v1999
	var v2000 int32
	_ = v2000
	var v2002 int32
	_ = v2002
	var v2003 int32
	_ = v2003
	var v2004 int32
	_ = v2004
	var v2010 int32
	_ = v2010
	var v2015 int32
	_ = v2015
	var v2016 int32
	_ = v2016
	var v2023 int32
	_ = v2023
	var v2024 int32
	_ = v2024
	var v2035 int32
	_ = v2035
	var v2036 int32
	_ = v2036
	var v2038 int32
	_ = v2038
	var v2042 int32
	_ = v2042
	var v2046 int32
	_ = v2046
	var v2071 int32
	_ = v2071
	var v2077 int32
	_ = v2077
	var v2089 int32
	_ = v2089
	var v2090 int32
	_ = v2090
	var v2091 int32
	_ = v2091
	var v2093 int32
	_ = v2093
	var v2094 int32
	_ = v2094
	var v2098 int32
	_ = v2098
	var v2102 int32
	_ = v2102
	var v2105 int32
	_ = v2105
	var v2109 int32
	_ = v2109
	var v2110 int32
	_ = v2110
	var v2111 int32
	_ = v2111
	var v2112 int32
	_ = v2112
	var v2114 int32
	_ = v2114
	var v2116 int32
	_ = v2116
	var v2117 int32
	_ = v2117
	var v2120 int32
	_ = v2120
	var v2121 int32
	_ = v2121
	var v2123 int32
	_ = v2123
	var v2124 int32
	_ = v2124
	var v2130 int32
	_ = v2130
	var v2146 int32
	_ = v2146
	var v2147 int64
	_ = v2147
	var v2150 int32
	_ = v2150
	var v2153 int32
	_ = v2153
	var v2155 int32
	_ = v2155
	var v2157 int32
	_ = v2157
	var v2165 int32
	_ = v2165
	var v2167 int32
	_ = v2167
	var v2185 int32
	_ = v2185
	var v2203 int32
	_ = v2203
	var v2204 int32
	_ = v2204
	var v2207 int32
	_ = v2207
	var v2209 int32
	_ = v2209
	var v2211 int32
	_ = v2211
	var v2217 int32
	_ = v2217
	v16 = m.G0
	v18 = v16 - int32(144)
	m.G0 = v18
	v20 = m.G1
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v24 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4))) = v18 + int32(70)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 8))) = int64(274877906944)
	goto L4
L2:
	;
	v2204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 1))))
	if v2204 == int32(1) {
		goto L552
	} else {
		goto L553
	}
L3:
	;
	v2185 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v2185)
	v2203 = int32(0)
	goto L2
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v35 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v2167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	if v2167 != 0 {
		goto L3
	} else {
		goto L551
	}
L6:
	;
	v2146 = int32(m.ExcTag)
	v2147 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v2150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 1))))
	if v2150 == int32(1) {
		goto L542
	} else {
		goto L543
	}
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1884, 1))))
	if v46&int32(4) != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v2077 = v35
	goto L9
L9:
	;
	v2089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2516, 4)))
	v2090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2089)), 8, 4)))
	v2091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2090)), 188, 4)))
	v2093 = l0 + int32(140)
	v2094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2093)), 0, 4)))
	if v2094 == int32(0) {
		goto L527
	} else {
		goto L528
	}
L10:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 332, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32) int32)(m, v41, v23, v18+int32(12), v49)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L6
	} else {
		goto L14
	}
L11:
	;
	v49 = int32(64)
	goto L13
L12:
	;
	v49 = int32(32)
	goto L13
L13:
	;
	goto L10
L14:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v52)
	if v52 != 0 {
		v2203 = int32(0)
		goto L2
	} else {
		goto L15
	}
L15:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 1))))
	if v56 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v2071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v2071 == int32(0) {
		goto L3
	} else {
		goto L525
	}
L17:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 4, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 148, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, v18+int32(48))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L6
	} else {
		goto L20
	}
L18:
	;
	v89 = v38
	goto L19
L19:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v90 != 0 {
		goto L25
	} else {
		goto L26
	}
L20:
	;
	if v65 == int32(0) {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
	if v69 == int32(0) {
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v74 = int32(136)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v82 = F__ZL19parse_format_stringPK6StringPtPjPK9MY_LOCALEbPS_P16PARSE_TYPE_FLAGS(m, v65, l0+int32(162), v18+v74, v76, int32(0), l0+v74, v18+int32(8))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L6
	} else {
		goto L23
	}
L23:
	;
	if v82 != 0 {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 88, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 4)))
	v89 = v85 * v86
	goto L19
L25:
	;
	v93 = base.B2i32(base.Ui32(v89) <= base.Ui32(v90))
	goto L27
L26:
	;
	v93 = int32(0)
	goto L27
L27:
	;
	if v93 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v98 = F__ZN13Binary_string10real_allocEm(m, l1+int32(4), v89)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L6
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v100
	v102 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 1))) = uint8(v102)
	v105 = v18 + int32(136)
	v109 = v18 + int32(12)
	v110 = m.G0
	v112 = v110 - int32(32)
	m.G0 = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 12, 4))) = v102
	v119 = l1 + int32(4)
	v123 = l0 + int32(162)
	v134 = int32(0)
	goto L33
L31:
	;
	if v98 != 0 {
		goto L16
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v139 = v123
	v143 = int32(0)
	goto L36
L34:
	;
	m.G0 = v112 + int32(32)
	if v2046 == int32(0) {
		v2203 = l1
		goto L2
	} else {
		goto L524
	}
L35:
	;
	goto L34
L36:
	;
	v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))))
	if v151 != int32(34) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	switch v151 - int32(57345) {
	case 0, 4:
		goto L68
	case 1, 5:
		goto L67
	case 2, 33:
		goto L70
	case 3, 34:
		goto L69
	default:
		goto L48
	case 9:
		goto L57
	case 10:
		goto L59
	case 11:
		goto L50
	case 14:
		goto L58
	case 17:
		goto L52
	case 18:
		goto L51
	case 20, 21:
		goto L56
	case 22:
		goto L55
	case 23, 24, 25, 26, 27:
		goto L49
	case 29:
		goto L54
	case 30:
		goto L62
	case 31:
		goto L61
	case 32:
		goto L60
	case 36, 49:
		goto L65
	case 37, 51, 54:
		goto L63
	case 38:
		goto L53
	case 48:
		goto L66
	case 50:
		goto L64
	}
L38:
	;
	if v143&int32(1) != 0 {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	if v151 != 0 {
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v139 = v139 + int32(2)
	v143 = v143 ^ int32(1)
	goto L36
L42:
	;
	v2046 = int32(0)
	goto L35
L43:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 17, 1))) = uint8(v151)
	v162 = int32(1)
	v166 = F__ZN6String6appendEPKcm(m, l1, v112+int32(17), v162)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L6
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	goto L37
L46:
	;
	v139 = v139 + int32(2)
	v143 = v162
	goto L36
L47:
	;
	v123 = v2038 + int32(2)
	v134 = v2042
	goto L33
L48:
	;
	if base.Ui32(int32(127)) < base.Ui32(v151) {
		goto L520
	} else {
		goto L521
	}
L49:
	;
	if v134 != 0 {
		goto L463
	} else {
		goto L464
	}
L50:
	;
	v1610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v1611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	v1612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4)))
	if v1610|v1611 == int32(0) {
		goto L424
	} else {
		goto L425
	}
L51:
	;
	v1604 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	v1606 = v1604 ^ int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v1606)
	v123 = v139 + int32(2)
	goto L33
L52:
	;
	v1486 = v139 + int32(2)
	v1487 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1486)), 0, 2))))
	v1493 = base.B2i32(base.Ui32((v1487-int32(49))&int32(65535)) < base.Ui32(int32(6)))
	if base.Ui32((v1487-int32(49))&int32(65535)) < base.Ui32(int32(6)) {
		goto L393
	} else {
		goto L394
	}
L53:
	;
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 20, 4)))
	v1386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v1386 == int32(1) {
		goto L369
	} else {
		goto L370
	}
L54:
	;
	v1285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 4)))
	v1286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v1286 == int32(1) {
		goto L345
	} else {
		goto L346
	}
L55:
	;
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v1186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v1186 == int32(1) {
		goto L321
	} else {
		goto L322
	}
L56:
	;
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v1079 = base.I32_rem_u_s(v1077, int32(24))
	v1083 = base.I32_rem_u_s(v1079+int32(11), int32(12))
	v1084 = int32(1)
	v1085 = v1083 + v1084
	v1086 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v1086 == v1084 {
		goto L297
	} else {
		goto L298
	}
L57:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4)))
	if v979 == int32(0) {
		goto L271
	} else {
		goto L272
	}
L58:
	;
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4)))
	if v909 == int32(0) {
		goto L257
	} else {
		goto L258
	}
L59:
	;
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4)))
	v810 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v810 == int32(1) {
		goto L233
	} else {
		goto L234
	}
L60:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	if v759 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L61:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	if v735 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L62:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v636 == int32(1) {
		goto L187
	} else {
		goto L188
	}
L63:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v536 == int32(1) {
		goto L163
	} else {
		goto L164
	}
L64:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v435 = base.I32_rem_u_s(v433, int32(1000))
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v436 == int32(1) {
		goto L139
	} else {
		goto L140
	}
L65:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v333 = base.I32_rem_u_s(v331, int32(100))
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v334 == int32(1) {
		goto L115
	} else {
		goto L116
	}
L66:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v230 = base.I32_rem_u_s(v228, int32(10))
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v231 == int32(1) {
		goto L91
	} else {
		goto L92
	}
L67:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	if v215 != 0 {
		goto L86
	} else {
		goto L87
	}
L68:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	if v202 != 0 {
		goto L81
	} else {
		goto L82
	}
L69:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	if base.Ui32(int32(12)) <= base.Ui32(v187) {
		goto L76
	} else {
		goto L77
	}
L70:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	if base.Ui32(int32(12)) <= base.Ui32(v172) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v177 = F__ZN6String6appendEPKcm(m, l1, int32(8757763), int32(2))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L6
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v183 = F__ZN6String6appendEPKcm(m, l1, int32(8758343), int32(2))
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L6
	} else {
		goto L75
	}
L74:
	;
	v123 = v139 + int32(2)
	goto L33
L75:
	;
	v123 = v139 + int32(2)
	goto L33
L76:
	;
	v192 = F__ZN6String6appendEPKcm(m, l1, int32(8858866), int32(4))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L6
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v198 = F__ZN6String6appendEPKcm(m, l1, int32(8858871), int32(4))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L6
	} else {
		goto L80
	}
L79:
	;
	v123 = v139 + int32(2)
	goto L33
L80:
	;
	v123 = v139 + int32(2)
	goto L33
L81:
	;
	v205 = F__ZN6String6appendEPKcm(m, l1, int32(8795271), int32(2))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L6
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v211 = F__ZN6String6appendEPKcm(m, l1, int32(8796628), int32(2))
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L6
	} else {
		goto L85
	}
L84:
	;
	v123 = v139 + int32(2)
	goto L33
L85:
	;
	v123 = v139 + int32(2)
	goto L33
L86:
	;
	v218 = F__ZN6String6appendEPKcm(m, l1, int32(8860216), int32(4))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L6
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v224 = F__ZN6String6appendEPKcm(m, l1, int32(8860357), int32(4))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L6
	} else {
		goto L90
	}
L89:
	;
	v123 = v139 + int32(2)
	goto L33
L90:
	;
	v123 = v139 + int32(2)
	goto L33
L91:
	;
	v235 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend_i32_u(v230))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L6
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v241 = v112 + int32(17)
	v245 = m.G0
	v247 = v245 - int32(80)
	if v230&int32(10) < int32(0) {
		goto L97
	} else {
		goto L98
	}
L94:
	;
	if v235 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L95
	}
L95:
	;
	v2046 = int32(1)
	goto L35
L96:
	;
	v309 = v112 + int32(17)
	v310 = v303 - v309
	if v303 != v309 {
		goto L109
	} else {
		goto L110
	}
L97:
	;
	v251 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))) = uint8(v251)
	v257 = int32(0) - v230
	v258 = v112 + int32(18)
	goto L99
L98:
	;
	v257 = v230
	v258 = v241
	goto L99
L99:
	;
	v259 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 64, 1))) = uint8(v259)
	v261 = int32(10)
	v262 = base.I32_div_u_s(v257, v261)
	v267 = v262*int32(246) + v257 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 63, 1))) = uint8(v267)
	v270 = v247 + int32(63)
	if base.Ui32(v261) <= base.Ui32(v257) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v275 = v262
	v276 = v270
	goto L103
L101:
	;
	v293 = v270
	goto L102
L102:
	;
	v299 = v258 - int32(1)
	v300 = v293
	goto L106
L103:
	;
	v279 = v276 - int32(1)
	v281 = base.I32_div_u_s(v275, int32(10))
	v286 = v281*int32(246) + v275 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 1))) = uint8(v286)
	if base.Ui32(int32(9)) < base.Ui32(v275) {
		v275 = v281
		v276 = v279
		goto L103
	} else {
		goto L105
	}
L104:
	;
	v293 = v279
	goto L102
L105:
	;
	goto L104
L106:
	;
	v302 = int32(1)
	v303 = v299 + v302
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))) = uint8(v304)
	if v304 != 0 {
		v299 = v303
		v300 = v300 + v302
		goto L106
	} else {
		goto L108
	}
L107:
	;
	goto L96
L108:
	;
	goto L107
L109:
	;
	v326 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+int32(17), v310, int32(18522012))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L6
	} else {
		goto L113
	}
L110:
	;
	v318 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16689043), v310^int32(1), int32(18522012))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L6
	} else {
		goto L111
	}
L111:
	;
	if v318 == int32(0) {
		goto L109
	} else {
		goto L112
	}
L112:
	;
	v2046 = int32(1)
	goto L35
L113:
	;
	if v326 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L114
	}
L114:
	;
	v2046 = int32(1)
	goto L35
L115:
	;
	v338 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend_i32_u(v333))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L6
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v344 = v112 + int32(17)
	v348 = m.G0
	v350 = v348 - int32(80)
	if v333&int32(10) < int32(0) {
		goto L122
	} else {
		goto L123
	}
L118:
	;
	if v338 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L119
	}
L119:
	;
	v2046 = int32(1)
	goto L35
L120:
	;
	v428 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+int32(17), v413, int32(18522012))
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L6
	} else {
		goto L137
	}
L121:
	;
	v413 = v406 - (v112 + int32(17))
	if base.Ui32(int32(1)) < base.Ui32(v413) {
		goto L120
	} else {
		goto L134
	}
L122:
	;
	v354 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))) = uint8(v354)
	v360 = int32(0) - v333
	v361 = v112 + int32(18)
	goto L124
L123:
	;
	v360 = v333
	v361 = v344
	goto L124
L124:
	;
	v362 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 64, 1))) = uint8(v362)
	v364 = int32(10)
	v365 = base.I32_div_u_s(v360, v364)
	v370 = v365*int32(246) + v360 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 63, 1))) = uint8(v370)
	v373 = v350 + int32(63)
	if base.Ui32(v364) <= base.Ui32(v360) {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v378 = v365
	v379 = v373
	goto L128
L126:
	;
	v396 = v373
	goto L127
L127:
	;
	v402 = v361 - int32(1)
	v403 = v396
	goto L131
L128:
	;
	v382 = v379 - int32(1)
	v384 = base.I32_div_u_s(v378, int32(10))
	v389 = v384*int32(246) + v378 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 1))) = uint8(v389)
	if base.Ui32(int32(9)) < base.Ui32(v378) {
		v378 = v384
		v379 = v382
		goto L128
	} else {
		goto L130
	}
L129:
	;
	v396 = v382
	goto L127
L130:
	;
	goto L129
L131:
	;
	v405 = int32(1)
	v406 = v402 + v405
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 0, 1))) = uint8(v407)
	if v407 != 0 {
		v402 = v406
		v403 = v403 + v405
		goto L131
	} else {
		goto L133
	}
L132:
	;
	goto L121
L133:
	;
	goto L132
L134:
	;
	v420 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16689043), int32(2)-v413, int32(18522012))
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L6
	} else {
		goto L135
	}
L135:
	;
	if v420 == int32(0) {
		goto L120
	} else {
		goto L136
	}
L136:
	;
	v2046 = int32(1)
	goto L35
L137:
	;
	if v428 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L138
	}
L138:
	;
	v2046 = int32(1)
	goto L35
L139:
	;
	v440 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend_i32_u(v435))
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L6
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	v446 = v112 + int32(17)
	v450 = m.G0
	v452 = v450 - int32(80)
	if v435&int32(10) < int32(0) {
		goto L146
	} else {
		goto L147
	}
L142:
	;
	if v440 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L143
	}
L143:
	;
	v2046 = int32(1)
	goto L35
L144:
	;
	v530 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+int32(17), v515, int32(18522012))
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L6
	} else {
		goto L161
	}
L145:
	;
	v515 = v508 - (v112 + int32(17))
	if base.Ui32(int32(2)) < base.Ui32(v515) {
		goto L144
	} else {
		goto L158
	}
L146:
	;
	v456 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 1))) = uint8(v456)
	v462 = int32(0) - v435
	v463 = v112 + int32(18)
	goto L148
L147:
	;
	v462 = v435
	v463 = v446
	goto L148
L148:
	;
	v464 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 64, 1))) = uint8(v464)
	v466 = int32(10)
	v467 = base.I32_div_u_s(v462, v466)
	v472 = v467*int32(246) + v462 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 63, 1))) = uint8(v472)
	v475 = v452 + int32(63)
	if base.Ui32(v466) <= base.Ui32(v462) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v480 = v467
	v481 = v475
	goto L152
L150:
	;
	v498 = v475
	goto L151
L151:
	;
	v504 = v463 - int32(1)
	v505 = v498
	goto L155
L152:
	;
	v484 = v481 - int32(1)
	v486 = base.I32_div_u_s(v480, int32(10))
	v491 = v486*int32(246) + v480 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 1))) = uint8(v491)
	if base.Ui32(int32(9)) < base.Ui32(v480) {
		v480 = v486
		v481 = v484
		goto L152
	} else {
		goto L154
	}
L153:
	;
	v498 = v484
	goto L151
L154:
	;
	goto L153
L155:
	;
	v507 = int32(1)
	v508 = v504 + v507
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 1))) = uint8(v509)
	if v509 != 0 {
		v504 = v508
		v505 = v505 + v507
		goto L155
	} else {
		goto L157
	}
L156:
	;
	goto L145
L157:
	;
	goto L156
L158:
	;
	v522 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16689043), v515^int32(3), int32(18522012))
	mBase = m.M
	v523 = m.ExcPending
	if v523 != 0 {
		goto L6
	} else {
		goto L159
	}
L159:
	;
	if v522 == int32(0) {
		goto L144
	} else {
		goto L160
	}
L160:
	;
	v2046 = int32(1)
	goto L35
L161:
	;
	if v530 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L162
	}
L162:
	;
	v2046 = int32(1)
	goto L35
L163:
	;
	v540 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend_i32_s(v535))
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		goto L6
	} else {
		goto L166
	}
L164:
	;
	goto L165
L165:
	;
	v546 = v112 + int32(17)
	v550 = m.G0
	v552 = v550 - int32(80)
	if v535&int32(10) < int32(0) {
		goto L170
	} else {
		goto L171
	}
L166:
	;
	if v540 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L167
	}
L167:
	;
	v2046 = int32(1)
	goto L35
L168:
	;
	v630 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+int32(17), v615, int32(18522012))
	mBase = m.M
	v631 = m.ExcPending
	if v631 != 0 {
		goto L6
	} else {
		goto L185
	}
L169:
	;
	v615 = v608 - (v112 + int32(17))
	if base.Ui32(int32(3)) < base.Ui32(v615) {
		goto L168
	} else {
		goto L182
	}
L170:
	;
	v556 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 1))) = uint8(v556)
	v562 = int32(0) - v535
	v563 = v112 + int32(18)
	goto L172
L171:
	;
	v562 = v535
	v563 = v546
	goto L172
L172:
	;
	v564 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 64, 1))) = uint8(v564)
	v566 = int32(10)
	v567 = base.I32_div_u_s(v562, v566)
	v572 = v567*int32(246) + v562 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 63, 1))) = uint8(v572)
	v575 = v552 + int32(63)
	if base.Ui32(v566) <= base.Ui32(v562) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v580 = v567
	v581 = v575
	goto L176
L174:
	;
	v598 = v575
	goto L175
L175:
	;
	v604 = v563 - int32(1)
	v605 = v598
	goto L179
L176:
	;
	v584 = v581 - int32(1)
	v586 = base.I32_div_u_s(v580, int32(10))
	v591 = v586*int32(246) + v580 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 0, 1))) = uint8(v591)
	if base.Ui32(int32(9)) < base.Ui32(v580) {
		v580 = v586
		v581 = v584
		goto L176
	} else {
		goto L178
	}
L177:
	;
	v598 = v584
	goto L175
L178:
	;
	goto L177
L179:
	;
	v607 = int32(1)
	v608 = v604 + v607
	v609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 1))) = uint8(v609)
	if v609 != 0 {
		v604 = v608
		v605 = v605 + v607
		goto L179
	} else {
		goto L181
	}
L180:
	;
	goto L169
L181:
	;
	goto L180
L182:
	;
	v622 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16689043), int32(4)-v615, int32(18522012))
	mBase = m.M
	v623 = m.ExcPending
	if v623 != 0 {
		goto L6
	} else {
		goto L183
	}
L183:
	;
	if v622 == int32(0) {
		goto L168
	} else {
		goto L184
	}
L184:
	;
	v2046 = int32(1)
	goto L35
L185:
	;
	if v630 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L186
	}
L186:
	;
	v2046 = int32(1)
	goto L35
L187:
	;
	v640 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend_i32_s(v635))
	mBase = m.M
	v641 = m.ExcPending
	if v641 != 0 {
		goto L6
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	v646 = v112 + int32(17)
	v650 = m.G0
	v652 = v650 - int32(80)
	if v635&int32(10) < int32(0) {
		goto L194
	} else {
		goto L195
	}
L190:
	;
	if v640 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L191
	}
L191:
	;
	v2046 = int32(1)
	goto L35
L192:
	;
	v730 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+int32(17), v715, int32(18522012))
	mBase = m.M
	v731 = m.ExcPending
	if v731 != 0 {
		goto L6
	} else {
		goto L209
	}
L193:
	;
	v715 = v708 - (v112 + int32(17))
	if base.Ui32(int32(1)) < base.Ui32(v715) {
		goto L192
	} else {
		goto L206
	}
L194:
	;
	v656 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 1))) = uint8(v656)
	v662 = int32(0) - v635
	v663 = v112 + int32(18)
	goto L196
L195:
	;
	v662 = v635
	v663 = v646
	goto L196
L196:
	;
	v664 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 64, 1))) = uint8(v664)
	v666 = int32(10)
	v667 = base.I32_div_u_s(v662, v666)
	v672 = v667*int32(246) + v662 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 63, 1))) = uint8(v672)
	v675 = v652 + int32(63)
	if base.Ui32(v666) <= base.Ui32(v662) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v680 = v667
	v681 = v675
	goto L200
L198:
	;
	v698 = v675
	goto L199
L199:
	;
	v704 = v663 - int32(1)
	v705 = v698
	goto L203
L200:
	;
	v684 = v681 - int32(1)
	v686 = base.I32_div_u_s(v680, int32(10))
	v691 = v686*int32(246) + v680 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 0, 1))) = uint8(v691)
	if base.Ui32(int32(9)) < base.Ui32(v680) {
		v680 = v686
		v681 = v684
		goto L200
	} else {
		goto L202
	}
L201:
	;
	v698 = v684
	goto L199
L202:
	;
	goto L201
L203:
	;
	v707 = int32(1)
	v708 = v704 + v707
	v709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 1))) = uint8(v709)
	if v709 != 0 {
		v704 = v708
		v705 = v705 + v707
		goto L203
	} else {
		goto L205
	}
L204:
	;
	goto L193
L205:
	;
	goto L204
L206:
	;
	v722 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16689043), int32(2)-v715, int32(18522012))
	mBase = m.M
	v723 = m.ExcPending
	if v723 != 0 {
		goto L6
	} else {
		goto L207
	}
L207:
	;
	if v722 == int32(0) {
		goto L192
	} else {
		goto L208
	}
L208:
	;
	v2046 = int32(1)
	goto L35
L209:
	;
	if v730 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L210
	}
L210:
	;
	v2046 = int32(1)
	goto L35
L211:
	;
	v740 = F__ZN6String6appendEPKcm(m, l1, int32(8822674), int32(2))
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L6
	} else {
		goto L214
	}
L212:
	;
	goto L213
L213:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 8, 4)))
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745+v735<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v752 = F_strlen(m, v751)
	mBase = m.M
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v755 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v751, v752, v754)
	mBase = m.M
	v756 = m.ExcPending
	if v756 != 0 {
		goto L6
	} else {
		goto L215
	}
L214:
	;
	v123 = v139 + int32(2)
	goto L33
L215:
	;
	v123 = v139 + int32(2)
	goto L33
L216:
	;
	v764 = F__ZN6String6appendEPKcm(m, l1, int32(8822674), int32(2))
	mBase = m.M
	v765 = m.ExcPending
	if v765 != 0 {
		goto L6
	} else {
		goto L219
	}
L217:
	;
	goto L218
L218:
	;
	v769 = v759 - int32(1)
	if base.Ui32(int32(11)) < base.Ui32(v769) {
		goto L221
	} else {
		goto L222
	}
L219:
	;
	v123 = v139 + int32(2)
	goto L33
L220:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 40, 4)))
	v789 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v785, v786, int32(18485088))
	mBase = m.M
	v790 = m.ExcPending
	if v790 != 0 {
		goto L6
	} else {
		goto L227
	}
L221:
	;
	v785 = int32(8913743)
	v786 = int32(2)
	goto L220
L222:
	;
	goto L223
L223:
	;
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 8, 4)))
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775+v769<<(uint(int32(2))%32))), 0, 4)))
	if v779 == int32(0) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v782 = int32(0)
	v785 = v782
	v786 = v782
	goto L220
L225:
	;
	goto L226
L226:
	;
	v784 = F_strlen(m, v779)
	mBase = m.M
	v785 = v779
	v786 = v784
	goto L220
L227:
	;
	v791 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v791 != 0 {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L228
	}
L228:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 4, 4)))
	v797 = m.T0[v796].(func(*base.Module, int32, int32, int32) int32)(m, int32(18485088), v785, v785+v786)
	mBase = m.M
	v798 = m.ExcPending
	if v798 != 0 {
		goto L6
	} else {
		goto L229
	}
L229:
	;
	if base.Ui32(v787) <= base.Ui32(v797) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L230
	}
L230:
	;
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v804 = F__ZN13Binary_string4fillEmc(m, v119, v800+(v787-v797), int32(32))
	mBase = m.M
	v805 = m.ExcPending
	if v805 != 0 {
		goto L6
	} else {
		goto L231
	}
L231:
	;
	if v804 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L232
	}
L232:
	;
	v2046 = int32(1)
	goto L35
L233:
	;
	v814 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend_i32_s(v809))
	mBase = m.M
	v815 = m.ExcPending
	if v815 != 0 {
		goto L6
	} else {
		goto L236
	}
L234:
	;
	goto L235
L235:
	;
	v820 = v112 + int32(17)
	v824 = m.G0
	v826 = v824 - int32(80)
	if v809&int32(10) < int32(0) {
		goto L240
	} else {
		goto L241
	}
L236:
	;
	if v814 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L237
	}
L237:
	;
	v2046 = int32(1)
	goto L35
L238:
	;
	v904 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+int32(17), v889, int32(18522012))
	mBase = m.M
	v905 = m.ExcPending
	if v905 != 0 {
		goto L6
	} else {
		goto L255
	}
L239:
	;
	v889 = v882 - (v112 + int32(17))
	if base.Ui32(int32(1)) < base.Ui32(v889) {
		goto L238
	} else {
		goto L252
	}
L240:
	;
	v830 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 0, 1))) = uint8(v830)
	v836 = int32(0) - v809
	v837 = v112 + int32(18)
	goto L242
L241:
	;
	v836 = v809
	v837 = v820
	goto L242
L242:
	;
	v838 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 64, 1))) = uint8(v838)
	v840 = int32(10)
	v841 = base.I32_div_u_s(v836, v840)
	v846 = v841*int32(246) + v836 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 63, 1))) = uint8(v846)
	v849 = v826 + int32(63)
	if base.Ui32(v840) <= base.Ui32(v836) {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	v854 = v841
	v855 = v849
	goto L246
L244:
	;
	v872 = v849
	goto L245
L245:
	;
	v878 = v837 - int32(1)
	v879 = v872
	goto L249
L246:
	;
	v858 = v855 - int32(1)
	v860 = base.I32_div_u_s(v854, int32(10))
	v865 = v860*int32(246) + v854 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 0, 1))) = uint8(v865)
	if base.Ui32(int32(9)) < base.Ui32(v854) {
		v854 = v860
		v855 = v858
		goto L246
	} else {
		goto L248
	}
L247:
	;
	v872 = v858
	goto L245
L248:
	;
	goto L247
L249:
	;
	v881 = int32(1)
	v882 = v878 + v881
	v883 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v879)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882)), 0, 1))) = uint8(v883)
	if v883 != 0 {
		v878 = v882
		v879 = v879 + v881
		goto L249
	} else {
		goto L251
	}
L250:
	;
	goto L239
L251:
	;
	goto L250
L252:
	;
	v896 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16689043), int32(2)-v889, int32(18522012))
	mBase = m.M
	v897 = m.ExcPending
	if v897 != 0 {
		goto L6
	} else {
		goto L253
	}
L253:
	;
	if v896 == int32(0) {
		goto L238
	} else {
		goto L254
	}
L254:
	;
	v2046 = int32(1)
	goto L35
L255:
	;
	if v904 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L256
	}
L256:
	;
	v2046 = int32(1)
	goto L35
L257:
	;
	v914 = F__ZN6String6appendEPKcm(m, l1, int32(8822674), int32(2))
	mBase = m.M
	v915 = m.ExcPending
	if v915 != 0 {
		goto L6
	} else {
		goto L260
	}
L258:
	;
	goto L259
L259:
	;
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	if v918|v919 == int32(0) {
		goto L262
	} else {
		goto L263
	}
L260:
	;
	v123 = v139 + int32(2)
	goto L33
L261:
	;
	v965 = base.I32_rem_s(v959+int32(5), int32(7))
	goto L269
L262:
	;
	v959 = int32(0)
	goto L261
L263:
	;
	goto L264
L264:
	;
	v926 = int32(31)
	v931 = v918*int32(365) + v919*v926 + v909 - v926
	if base.Ui32(v919) <= base.Ui32(int32(2)) {
		goto L266
	} else {
		goto L267
	}
L265:
	;
	v946 = base.I32_div_s(v943, int32(4))
	v949 = base.I32_div_s(v943, int32(100))
	v950 = int32(3)
	v955 = base.I32_div_s(v949*v950+v950, int32(-4))
	v959 = v946 + v944 + v955
	goto L261
L266:
	;
	v943 = v918 - int32(1)
	v944 = v931
	goto L265
L267:
	;
	goto L268
L268:
	;
	v941 = base.I32_div_s(v919<<(uint(int32(2))%32)+int32(23), int32(-10))
	v943 = v918
	v944 = v931 + v941
	goto L265
L269:
	;
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 36, 4)))
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 8, 4)))
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967+v965<<(uint(int32(2))%32))), 0, 4)))
	v972 = F_strlen(m, v971)
	mBase = m.M
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v975 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v971, v972, v974)
	mBase = m.M
	v976 = m.ExcPending
	if v976 != 0 {
		goto L6
	} else {
		goto L270
	}
L270:
	;
	v123 = v139 + int32(2)
	goto L33
L271:
	;
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v986 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(8822674), int32(2), v985)
	mBase = m.M
	v987 = m.ExcPending
	if v987 != 0 {
		goto L6
	} else {
		goto L274
	}
L272:
	;
	goto L273
L273:
	;
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	if v990|v991 == int32(0) {
		goto L277
	} else {
		goto L278
	}
L274:
	;
	v123 = v139 + int32(2)
	goto L33
L275:
	;
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 44, 4)))
	v1057 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v1053, v1054, int32(18485088))
	mBase = m.M
	v1058 = m.ExcPending
	if v1058 != 0 {
		goto L6
	} else {
		goto L291
	}
L276:
	;
	v1037 = base.I32_rem_s(v1031+int32(5), int32(7))
	goto L284
L277:
	;
	v1031 = int32(0)
	goto L276
L278:
	;
	goto L279
L279:
	;
	v998 = int32(31)
	v1003 = v990*int32(365) + v991*v998 + v979 - v998
	if base.Ui32(v991) <= base.Ui32(int32(2)) {
		goto L281
	} else {
		goto L282
	}
L280:
	;
	v1018 = base.I32_div_s(v1015, int32(4))
	v1021 = base.I32_div_s(v1015, int32(100))
	v1022 = int32(3)
	v1027 = base.I32_div_s(v1021*v1022+v1022, int32(-4))
	v1031 = v1018 + v1016 + v1027
	goto L276
L281:
	;
	v1015 = v990 - int32(1)
	v1016 = v1003
	goto L280
L282:
	;
	goto L283
L283:
	;
	v1013 = base.I32_div_s(v991<<(uint(int32(2))%32)+int32(23), int32(-10))
	v1015 = v990
	v1016 = v1003 + v1013
	goto L280
L284:
	;
	if base.Ui32(int32(6)) < base.Ui32(v1037) {
		goto L285
	} else {
		goto L286
	}
L285:
	;
	v1053 = int32(8913743)
	v1054 = int32(2)
	goto L275
L286:
	;
	goto L287
L287:
	;
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4)))
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 8, 4)))
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043+v1037<<(uint(int32(2))%32))), 0, 4)))
	if v1047 == int32(0) {
		goto L288
	} else {
		goto L289
	}
L288:
	;
	v1050 = int32(0)
	v1053 = v1050
	v1054 = v1050
	goto L275
L289:
	;
	goto L290
L290:
	;
	v1052 = F_strlen(m, v1047)
	mBase = m.M
	v1053 = v1047
	v1054 = v1052
	goto L275
L291:
	;
	v1059 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v1059 != 0 {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L292
	}
L292:
	;
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
	v1064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 4, 4)))
	v1065 = m.T0[v1064].(func(*base.Module, int32, int32, int32) int32)(m, int32(18485088), v1053, v1053+v1054)
	mBase = m.M
	v1066 = m.ExcPending
	if v1066 != 0 {
		goto L6
	} else {
		goto L293
	}
L293:
	;
	if base.Ui32(v1055) <= base.Ui32(v1065) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L294
	}
L294:
	;
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1072 = F__ZN13Binary_string4fillEmc(m, v119, v1068+(v1055-v1065), int32(32))
	mBase = m.M
	v1073 = m.ExcPending
	if v1073 != 0 {
		goto L6
	} else {
		goto L295
	}
L295:
	;
	if v1072 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L296
	}
L296:
	;
	v2046 = int32(1)
	goto L35
L297:
	;
	v1090 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend_i32_u(v1085))
	mBase = m.M
	v1091 = m.ExcPending
	if v1091 != 0 {
		goto L6
	} else {
		goto L300
	}
L298:
	;
	goto L299
L299:
	;
	v1096 = v112 + int32(17)
	v1100 = m.G0
	v1102 = v1100 - int32(80)
	if v1085&int32(10) < int32(0) {
		goto L304
	} else {
		goto L305
	}
L300:
	;
	if v1090 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L301
	}
L301:
	;
	v2046 = int32(1)
	goto L35
L302:
	;
	v1180 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+int32(17), v1165, int32(18522012))
	mBase = m.M
	v1181 = m.ExcPending
	if v1181 != 0 {
		goto L6
	} else {
		goto L319
	}
L303:
	;
	v1165 = v1158 - (v112 + int32(17))
	if base.Ui32(int32(1)) < base.Ui32(v1165) {
		goto L302
	} else {
		goto L316
	}
L304:
	;
	v1106 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1096)), 0, 1))) = uint8(v1106)
	v1112 = int32(0) - v1085
	v1113 = v112 + int32(18)
	goto L306
L305:
	;
	v1112 = v1085
	v1113 = v1096
	goto L306
L306:
	;
	v1114 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 64, 1))) = uint8(v1114)
	v1116 = int32(10)
	v1117 = base.I32_div_u_s(v1112, v1116)
	v1122 = v1117*int32(246) + v1112 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 63, 1))) = uint8(v1122)
	v1125 = v1102 + int32(63)
	if base.Ui32(v1116) <= base.Ui32(v1112) {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	v1130 = v1117
	v1131 = v1125
	goto L310
L308:
	;
	v1148 = v1125
	goto L309
L309:
	;
	v1154 = v1113 - int32(1)
	v1155 = v1148
	goto L313
L310:
	;
	v1134 = v1131 - int32(1)
	v1136 = base.I32_div_u_s(v1130, int32(10))
	v1141 = v1136*int32(246) + v1130 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 0, 1))) = uint8(v1141)
	if base.Ui32(int32(9)) < base.Ui32(v1130) {
		v1130 = v1136
		v1131 = v1134
		goto L310
	} else {
		goto L312
	}
L311:
	;
	v1148 = v1134
	goto L309
L312:
	;
	goto L311
L313:
	;
	v1157 = int32(1)
	v1158 = v1154 + v1157
	v1159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1158)), 0, 1))) = uint8(v1159)
	if v1159 != 0 {
		v1154 = v1158
		v1155 = v1155 + v1157
		goto L313
	} else {
		goto L315
	}
L314:
	;
	goto L303
L315:
	;
	goto L314
L316:
	;
	v1172 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16689043), int32(2)-v1165, int32(18522012))
	mBase = m.M
	v1173 = m.ExcPending
	if v1173 != 0 {
		goto L6
	} else {
		goto L317
	}
L317:
	;
	if v1172 == int32(0) {
		goto L302
	} else {
		goto L318
	}
L318:
	;
	v2046 = int32(1)
	goto L35
L319:
	;
	if v1180 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L320
	}
L320:
	;
	v2046 = int32(1)
	goto L35
L321:
	;
	v1190 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend_i32_s(v1185))
	mBase = m.M
	v1191 = m.ExcPending
	if v1191 != 0 {
		goto L6
	} else {
		goto L324
	}
L322:
	;
	goto L323
L323:
	;
	v1196 = v112 + int32(17)
	v1200 = m.G0
	v1202 = v1200 - int32(80)
	if v1185&int32(10) < int32(0) {
		goto L328
	} else {
		goto L329
	}
L324:
	;
	if v1190 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L325
	}
L325:
	;
	v2046 = int32(1)
	goto L35
L326:
	;
	v1280 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+int32(17), v1265, int32(18522012))
	mBase = m.M
	v1281 = m.ExcPending
	if v1281 != 0 {
		goto L6
	} else {
		goto L343
	}
L327:
	;
	v1265 = v1258 - (v112 + int32(17))
	if base.Ui32(int32(1)) < base.Ui32(v1265) {
		goto L326
	} else {
		goto L340
	}
L328:
	;
	v1206 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 0, 1))) = uint8(v1206)
	v1212 = int32(0) - v1185
	v1213 = v112 + int32(18)
	goto L330
L329:
	;
	v1212 = v1185
	v1213 = v1196
	goto L330
L330:
	;
	v1214 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 64, 1))) = uint8(v1214)
	v1216 = int32(10)
	v1217 = base.I32_div_u_s(v1212, v1216)
	v1222 = v1217*int32(246) + v1212 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 63, 1))) = uint8(v1222)
	v1225 = v1202 + int32(63)
	if base.Ui32(v1216) <= base.Ui32(v1212) {
		goto L331
	} else {
		goto L332
	}
L331:
	;
	v1230 = v1217
	v1231 = v1225
	goto L334
L332:
	;
	v1248 = v1225
	goto L333
L333:
	;
	v1254 = v1213 - int32(1)
	v1255 = v1248
	goto L337
L334:
	;
	v1234 = v1231 - int32(1)
	v1236 = base.I32_div_u_s(v1230, int32(10))
	v1241 = v1236*int32(246) + v1230 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1234)), 0, 1))) = uint8(v1241)
	if base.Ui32(int32(9)) < base.Ui32(v1230) {
		v1230 = v1236
		v1231 = v1234
		goto L334
	} else {
		goto L336
	}
L335:
	;
	v1248 = v1234
	goto L333
L336:
	;
	goto L335
L337:
	;
	v1257 = int32(1)
	v1258 = v1254 + v1257
	v1259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 0, 1))) = uint8(v1259)
	if v1259 != 0 {
		v1254 = v1258
		v1255 = v1255 + v1257
		goto L337
	} else {
		goto L339
	}
L338:
	;
	goto L327
L339:
	;
	goto L338
L340:
	;
	v1272 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16689043), int32(2)-v1265, int32(18522012))
	mBase = m.M
	v1273 = m.ExcPending
	if v1273 != 0 {
		goto L6
	} else {
		goto L341
	}
L341:
	;
	if v1272 == int32(0) {
		goto L326
	} else {
		goto L342
	}
L342:
	;
	v2046 = int32(1)
	goto L35
L343:
	;
	if v1280 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L344
	}
L344:
	;
	v2046 = int32(1)
	goto L35
L345:
	;
	v1290 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend_i32_s(v1285))
	mBase = m.M
	v1291 = m.ExcPending
	if v1291 != 0 {
		goto L6
	} else {
		goto L348
	}
L346:
	;
	goto L347
L347:
	;
	v1296 = v112 + int32(17)
	v1300 = m.G0
	v1302 = v1300 - int32(80)
	if v1285&int32(10) < int32(0) {
		goto L352
	} else {
		goto L353
	}
L348:
	;
	if v1290 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L349
	}
L349:
	;
	v2046 = int32(1)
	goto L35
L350:
	;
	v1380 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+int32(17), v1365, int32(18522012))
	mBase = m.M
	v1381 = m.ExcPending
	if v1381 != 0 {
		goto L6
	} else {
		goto L367
	}
L351:
	;
	v1365 = v1358 - (v112 + int32(17))
	if base.Ui32(int32(1)) < base.Ui32(v1365) {
		goto L350
	} else {
		goto L364
	}
L352:
	;
	v1306 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1296)), 0, 1))) = uint8(v1306)
	v1312 = int32(0) - v1285
	v1313 = v112 + int32(18)
	goto L354
L353:
	;
	v1312 = v1285
	v1313 = v1296
	goto L354
L354:
	;
	v1314 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302)), 64, 1))) = uint8(v1314)
	v1316 = int32(10)
	v1317 = base.I32_div_u_s(v1312, v1316)
	v1322 = v1317*int32(246) + v1312 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302)), 63, 1))) = uint8(v1322)
	v1325 = v1302 + int32(63)
	if base.Ui32(v1316) <= base.Ui32(v1312) {
		goto L355
	} else {
		goto L356
	}
L355:
	;
	v1330 = v1317
	v1331 = v1325
	goto L358
L356:
	;
	v1348 = v1325
	goto L357
L357:
	;
	v1354 = v1313 - int32(1)
	v1355 = v1348
	goto L361
L358:
	;
	v1334 = v1331 - int32(1)
	v1336 = base.I32_div_u_s(v1330, int32(10))
	v1341 = v1336*int32(246) + v1330 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1334)), 0, 1))) = uint8(v1341)
	if base.Ui32(int32(9)) < base.Ui32(v1330) {
		v1330 = v1336
		v1331 = v1334
		goto L358
	} else {
		goto L360
	}
L359:
	;
	v1348 = v1334
	goto L357
L360:
	;
	goto L359
L361:
	;
	v1357 = int32(1)
	v1358 = v1354 + v1357
	v1359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 0, 1))) = uint8(v1359)
	if v1359 != 0 {
		v1354 = v1358
		v1355 = v1355 + v1357
		goto L361
	} else {
		goto L363
	}
L362:
	;
	goto L351
L363:
	;
	goto L362
L364:
	;
	v1372 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16689043), int32(2)-v1365, int32(18522012))
	mBase = m.M
	v1373 = m.ExcPending
	if v1373 != 0 {
		goto L6
	} else {
		goto L365
	}
L365:
	;
	if v1372 == int32(0) {
		goto L350
	} else {
		goto L366
	}
L366:
	;
	v2046 = int32(1)
	goto L35
L367:
	;
	if v1380 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L368
	}
L368:
	;
	v2046 = int32(1)
	goto L35
L369:
	;
	v1390 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend_i32_s(v1385))
	mBase = m.M
	v1391 = m.ExcPending
	if v1391 != 0 {
		goto L6
	} else {
		goto L372
	}
L370:
	;
	goto L371
L371:
	;
	v1396 = v112 + int32(17)
	v1400 = m.G0
	v1402 = v1400 - int32(80)
	if v1385&int32(10) < int32(0) {
		goto L376
	} else {
		goto L377
	}
L372:
	;
	if v1390 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L373
	}
L373:
	;
	v2046 = int32(1)
	goto L35
L374:
	;
	v1480 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+int32(17), v1465, int32(18522012))
	mBase = m.M
	v1481 = m.ExcPending
	if v1481 != 0 {
		goto L6
	} else {
		goto L391
	}
L375:
	;
	v1465 = v1458 - (v112 + int32(17))
	if base.Ui32(int32(1)) < base.Ui32(v1465) {
		goto L374
	} else {
		goto L388
	}
L376:
	;
	v1406 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 0, 1))) = uint8(v1406)
	v1412 = int32(0) - v1385
	v1413 = v112 + int32(18)
	goto L378
L377:
	;
	v1412 = v1385
	v1413 = v1396
	goto L378
L378:
	;
	v1414 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1402)), 64, 1))) = uint8(v1414)
	v1416 = int32(10)
	v1417 = base.I32_div_u_s(v1412, v1416)
	v1422 = v1417*int32(246) + v1412 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1402)), 63, 1))) = uint8(v1422)
	v1425 = v1402 + int32(63)
	if base.Ui32(v1416) <= base.Ui32(v1412) {
		goto L379
	} else {
		goto L380
	}
L379:
	;
	v1430 = v1417
	v1431 = v1425
	goto L382
L380:
	;
	v1448 = v1425
	goto L381
L381:
	;
	v1454 = v1413 - int32(1)
	v1455 = v1448
	goto L385
L382:
	;
	v1434 = v1431 - int32(1)
	v1436 = base.I32_div_u_s(v1430, int32(10))
	v1441 = v1436*int32(246) + v1430 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 1))) = uint8(v1441)
	if base.Ui32(int32(9)) < base.Ui32(v1430) {
		v1430 = v1436
		v1431 = v1434
		goto L382
	} else {
		goto L384
	}
L383:
	;
	v1448 = v1434
	goto L381
L384:
	;
	goto L383
L385:
	;
	v1457 = int32(1)
	v1458 = v1454 + v1457
	v1459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1455)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1458)), 0, 1))) = uint8(v1459)
	if v1459 != 0 {
		v1454 = v1458
		v1455 = v1455 + v1457
		goto L385
	} else {
		goto L387
	}
L386:
	;
	goto L375
L387:
	;
	goto L386
L388:
	;
	v1472 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16689043), int32(2)-v1465, int32(18522012))
	mBase = m.M
	v1473 = m.ExcPending
	if v1473 != 0 {
		goto L6
	} else {
		goto L389
	}
L389:
	;
	if v1472 == int32(0) {
		goto L374
	} else {
		goto L390
	}
L390:
	;
	v2046 = int32(1)
	goto L35
L391:
	;
	if v1480 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L392
	}
L392:
	;
	v2046 = int32(1)
	goto L35
L393:
	;
	v1494 = v1486
	goto L395
L394:
	;
	v1494 = v139
	goto L395
L395:
	;
	v1495 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 24, 4))))
	v1496 = int32(6)
	if base.Ui32((v1487-int32(49))&int32(65535)) < base.Ui32(int32(6)) {
		goto L396
	} else {
		goto L397
	}
L396:
	;
	v1500 = v1487 - int32(48)
	goto L398
L397:
	;
	v1500 = v1496
	goto L398
L398:
	;
	v1504 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v1496-v1500)<<(uint(int32(3))%32))), 18550368, 8)))
	v1505 = base.I64_div_u_s(v1495, v1504)
	v1506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v1506 == int32(1) {
		goto L399
	} else {
		goto L400
	}
L399:
	;
	v1510 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend32_s(v1505))
	mBase = m.M
	v1511 = m.ExcPending
	if v1511 != 0 {
		goto L6
	} else {
		goto L402
	}
L400:
	;
	goto L401
L401:
	;
	v1515 = base.I32_wrap_i64(v1505)
	v1517 = v112 + int32(17)
	v1521 = m.G0
	v1523 = v1521 - int32(80)
	if v1515&int32(10) < int32(0) {
		goto L406
	} else {
		goto L407
	}
L402:
	;
	if v1510 == int32(0) {
		v2038 = v1494
		v2042 = v134
		goto L47
	} else {
		goto L403
	}
L403:
	;
	v2046 = int32(1)
	goto L35
L404:
	;
	v1599 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+int32(17), v1586, int32(18522012))
	mBase = m.M
	v1600 = m.ExcPending
	if v1600 != 0 {
		goto L6
	} else {
		goto L421
	}
L405:
	;
	v1586 = v1579 - (v112 + int32(17))
	if base.Ui32(v1500) <= base.Ui32(v1586) {
		goto L404
	} else {
		goto L418
	}
L406:
	;
	v1527 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 0, 1))) = uint8(v1527)
	v1533 = int32(0) - v1515
	v1534 = v112 + int32(18)
	goto L408
L407:
	;
	v1533 = v1515
	v1534 = v1517
	goto L408
L408:
	;
	v1535 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 64, 1))) = uint8(v1535)
	v1537 = int32(10)
	v1538 = base.I32_div_u_s(v1533, v1537)
	v1543 = v1538*int32(246) + v1533 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 63, 1))) = uint8(v1543)
	v1546 = v1523 + int32(63)
	if base.Ui32(v1537) <= base.Ui32(v1533) {
		goto L409
	} else {
		goto L410
	}
L409:
	;
	v1551 = v1538
	v1552 = v1546
	goto L412
L410:
	;
	v1569 = v1546
	goto L411
L411:
	;
	v1575 = v1534 - int32(1)
	v1576 = v1569
	goto L415
L412:
	;
	v1555 = v1552 - int32(1)
	v1557 = base.I32_div_u_s(v1551, int32(10))
	v1562 = v1557*int32(246) + v1551 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1555)), 0, 1))) = uint8(v1562)
	if base.Ui32(int32(9)) < base.Ui32(v1551) {
		v1551 = v1557
		v1552 = v1555
		goto L412
	} else {
		goto L414
	}
L413:
	;
	v1569 = v1555
	goto L411
L414:
	;
	goto L413
L415:
	;
	v1578 = int32(1)
	v1579 = v1575 + v1578
	v1580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1576)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1579)), 0, 1))) = uint8(v1580)
	if v1580 != 0 {
		v1575 = v1579
		v1576 = v1576 + v1578
		goto L415
	} else {
		goto L417
	}
L416:
	;
	goto L405
L417:
	;
	goto L416
L418:
	;
	v1591 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16689043), v1500-v1586, int32(18522012))
	mBase = m.M
	v1592 = m.ExcPending
	if v1592 != 0 {
		goto L6
	} else {
		goto L419
	}
L419:
	;
	if v1591 == int32(0) {
		goto L404
	} else {
		goto L420
	}
L420:
	;
	v2046 = int32(1)
	goto L35
L421:
	;
	if v1599 == int32(0) {
		v2038 = v1494
		v2042 = v134
		goto L47
	} else {
		goto L422
	}
L422:
	;
	v2046 = int32(1)
	goto L35
L423:
	;
	v1653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	if v1653|int32(1) == int32(0) {
		goto L432
	} else {
		goto L433
	}
L424:
	;
	v1652 = int32(0)
	goto L423
L425:
	;
	goto L426
L426:
	;
	v1619 = int32(31)
	v1624 = v1610*int32(365) + v1611*v1619 + v1612 - v1619
	if base.Ui32(v1611) <= base.Ui32(int32(2)) {
		goto L428
	} else {
		goto L429
	}
L427:
	;
	v1639 = base.I32_div_s(v1636, int32(4))
	v1642 = base.I32_div_s(v1636, int32(100))
	v1643 = int32(3)
	v1648 = base.I32_div_s(v1642*v1643+v1643, int32(-4))
	v1652 = v1639 + v1637 + v1648
	goto L423
L428:
	;
	v1636 = v1610 - int32(1)
	v1637 = v1624
	goto L427
L429:
	;
	goto L430
L430:
	;
	v1634 = base.I32_div_s(v1611<<(uint(int32(2))%32)+int32(23), int32(-10))
	v1636 = v1610
	v1637 = v1624 + v1634
	goto L427
L431:
	;
	v1697 = int32(1)
	v1698 = v1652 - v1695 + v1697
	v1699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v1699 == v1697 {
		goto L439
	} else {
		goto L440
	}
L432:
	;
	v1695 = int32(0)
	goto L431
L433:
	;
	goto L434
L434:
	;
	goto L436
L435:
	;
	v1682 = base.I32_div_s(v1671, int32(4))
	v1685 = base.I32_div_s(v1671, int32(100))
	v1686 = int32(3)
	v1691 = base.I32_div_s(v1685*v1686+v1686, int32(-4))
	v1695 = v1682 + (v1653*int32(365) + int32(32) - int32(31)) + v1691
	goto L431
L436:
	;
	v1671 = v1653 - int32(1)
	goto L435
L439:
	;
	v1703 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend_i32_s(v1698))
	mBase = m.M
	v1704 = m.ExcPending
	if v1704 != 0 {
		goto L6
	} else {
		goto L442
	}
L440:
	;
	goto L441
L441:
	;
	v1709 = v112 + int32(17)
	v1713 = m.G0
	v1715 = v1713 - int32(80)
	if v1698&int32(10) < int32(0) {
		goto L446
	} else {
		goto L447
	}
L442:
	;
	if v1703 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L443
	}
L443:
	;
	v2046 = int32(1)
	goto L35
L444:
	;
	v1793 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+int32(17), v1778, int32(18522012))
	mBase = m.M
	v1794 = m.ExcPending
	if v1794 != 0 {
		goto L6
	} else {
		goto L461
	}
L445:
	;
	v1778 = v1771 - (v112 + int32(17))
	if base.Ui32(int32(2)) < base.Ui32(v1778) {
		goto L444
	} else {
		goto L458
	}
L446:
	;
	v1719 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1709)), 0, 1))) = uint8(v1719)
	v1725 = int32(0) - v1698
	v1726 = v112 + int32(18)
	goto L448
L447:
	;
	v1725 = v1698
	v1726 = v1709
	goto L448
L448:
	;
	v1727 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1715)), 64, 1))) = uint8(v1727)
	v1729 = int32(10)
	v1730 = base.I32_div_u_s(v1725, v1729)
	v1735 = v1730*int32(246) + v1725 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1715)), 63, 1))) = uint8(v1735)
	v1738 = v1715 + int32(63)
	if base.Ui32(v1729) <= base.Ui32(v1725) {
		goto L449
	} else {
		goto L450
	}
L449:
	;
	v1743 = v1730
	v1744 = v1738
	goto L452
L450:
	;
	v1761 = v1738
	goto L451
L451:
	;
	v1767 = v1726 - int32(1)
	v1768 = v1761
	goto L455
L452:
	;
	v1747 = v1744 - int32(1)
	v1749 = base.I32_div_u_s(v1743, int32(10))
	v1754 = v1749*int32(246) + v1743 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1747)), 0, 1))) = uint8(v1754)
	if base.Ui32(int32(9)) < base.Ui32(v1743) {
		v1743 = v1749
		v1744 = v1747
		goto L452
	} else {
		goto L454
	}
L453:
	;
	v1761 = v1747
	goto L451
L454:
	;
	goto L453
L455:
	;
	v1770 = int32(1)
	v1771 = v1767 + v1770
	v1772 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1768)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1771)), 0, 1))) = uint8(v1772)
	if v1772 != 0 {
		v1767 = v1771
		v1768 = v1768 + v1770
		goto L455
	} else {
		goto L457
	}
L456:
	;
	goto L445
L457:
	;
	goto L456
L458:
	;
	v1785 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16689043), v1778^int32(3), int32(18522012))
	mBase = m.M
	v1786 = m.ExcPending
	if v1786 != 0 {
		goto L6
	} else {
		goto L459
	}
L459:
	;
	if v1785 == int32(0) {
		goto L444
	} else {
		goto L460
	}
L460:
	;
	v2046 = int32(1)
	goto L35
L461:
	;
	if v1793 == int32(0) {
		v2038 = v139
		v2042 = v134
		goto L47
	} else {
		goto L462
	}
L462:
	;
	v2046 = int32(1)
	goto L35
L463:
	;
	v1909 = v134
	v1910 = v151
	goto L465
L464:
	;
	v1800 = v112 + int32(12)
	v1807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v1808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	v1809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4)))
	v1810 = F_calc_daynr(m, v1807, v1808, v1809)
	mBase = m.M
	v1811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v1812 = int32(1)
	v1814 = F_calc_daynr(m, v1811, v1812, v1812)
	mBase = m.M
	v1815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800)), 0, 4))) = v1815
	v1823 = base.I32_rem_s(v1814-v1812+int32(6), int32(7))
	v1830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	if v1830 != v1812 {
		v1859 = v1812
		v1860 = v1823
		v1861 = v1814
		goto L468
	} else {
		goto L469
	}
L465:
	;
	v1912 = v1910 & int32(65535)
	if v1912 == int32(57368) {
		goto L491
	} else {
		goto L492
	}
L466:
	;
	v1908 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))))
	v1909 = v1907
	v1910 = v1908
	goto L465
L467:
	;
	v1907 = v1895 + int32(1)
	goto L466
L468:
	;
	v1862 = v1860 - v1861
	goto L479
L469:
	;
	v1833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4)))
	if base.Ui32(int32(7)-v1823) < base.Ui32(v1833) {
		v1859 = v1812
		v1860 = v1823
		v1861 = v1814
		goto L468
	} else {
		goto L470
	}
L470:
	;
	goto L472
L472:
	;
	goto L473
L473:
	;
	v1847 = int32(1)
	v1848 = v1815 - v1847
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800)), 0, 4))) = v1848
	v1850 = F_calc_days_in_year(m, v1848)
	mBase = m.M
	v1856 = base.I32_rem_u_s(v1823-v1850+int32(371), int32(7))
	v1859 = v1847
	v1860 = v1856
	v1861 = v1814 - v1850
	goto L468
L479:
	;
	goto L480
L480:
	;
	if base.Ui32(v1860) < base.Ui32(int32(4)) {
		goto L481
	} else {
		goto L482
	}
L481:
	;
	v1870 = v1862
	goto L483
L482:
	;
	v1870 = v1862 - int32(7)
	goto L483
L483:
	;
	v1871 = v1870 + v1810
	if v1859 == int32(0) {
		goto L484
	} else {
		goto L485
	}
L484:
	;
	v1895 = base.I32_div_u_s(v1871, int32(7))
	goto L467
L485:
	;
	if base.Ui32(v1871) < base.Ui32(int32(364)) {
		goto L484
	} else {
		goto L486
	}
L486:
	;
	v1876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800)), 0, 4)))
	v1877 = F_calc_days_in_year(m, v1876)
	mBase = m.M
	v1880 = base.I32_rem_u_s(v1877+v1860, int32(7))
	goto L488
L488:
	;
	goto L489
L489:
	;
	if base.B2i32(base.Ui32(v1880) < base.Ui32(int32(4))) != int32(1) {
		goto L484
	} else {
		goto L490
	}
L490:
	;
	v1888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800)), 0, 4)))
	v1889 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800)), 0, 4))) = v1888 + v1889
	v1907 = v1889
	goto L466
L491:
	;
	v1916 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend_i32_u(v1909))
	mBase = m.M
	v1917 = m.ExcPending
	if v1917 != 0 {
		goto L6
	} else {
		goto L494
	}
L492:
	;
	goto L493
L493:
	;
	v1921 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 12, 4))))
	v1923 = v1912 - int32(57368)
	v1928 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1923<<(uint(int32(3))%32)+int32(18550368))), 0, 8)))
	v1929 = base.I64_rem_u_s(v1921, v1928)
	v1930 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	if v1930 == int32(1) {
		goto L496
	} else {
		goto L497
	}
L494:
	;
	if v1916 == int32(0) {
		v2038 = v139
		v2042 = v1909
		goto L47
	} else {
		goto L495
	}
L495:
	;
	v2046 = int32(1)
	goto L35
L496:
	;
	v1934 = F__ZN13Binary_string15append_longlongEx(m, v119, base.I64_extend32_s(v1929))
	mBase = m.M
	v1935 = m.ExcPending
	if v1935 != 0 {
		goto L6
	} else {
		goto L499
	}
L497:
	;
	goto L498
L498:
	;
	v1939 = base.I32_wrap_i64(v1929)
	v1941 = v112 + int32(17)
	v1945 = m.G0
	v1947 = v1945 - int32(80)
	if v1939&int32(10) < int32(0) {
		goto L503
	} else {
		goto L504
	}
L499:
	;
	if v1934 == int32(0) {
		v2038 = v139
		v2042 = v1909
		goto L47
	} else {
		goto L500
	}
L500:
	;
	v2046 = int32(1)
	goto L35
L501:
	;
	v2023 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, v112+int32(17), v2010, int32(18522012))
	mBase = m.M
	v2024 = m.ExcPending
	if v2024 != 0 {
		goto L6
	} else {
		goto L518
	}
L502:
	;
	v2010 = v2003 - (v112 + int32(17))
	if base.Ui32(v1923) <= base.Ui32(v2010) {
		goto L501
	} else {
		goto L515
	}
L503:
	;
	v1951 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1941)), 0, 1))) = uint8(v1951)
	v1957 = int32(0) - v1939
	v1958 = v112 + int32(18)
	goto L505
L504:
	;
	v1957 = v1939
	v1958 = v1941
	goto L505
L505:
	;
	v1959 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1947)), 64, 1))) = uint8(v1959)
	v1961 = int32(10)
	v1962 = base.I32_div_u_s(v1957, v1961)
	v1967 = v1962*int32(246) + v1957 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1947)), 63, 1))) = uint8(v1967)
	v1970 = v1947 + int32(63)
	if base.Ui32(v1961) <= base.Ui32(v1957) {
		goto L506
	} else {
		goto L507
	}
L506:
	;
	v1975 = v1962
	v1976 = v1970
	goto L509
L507:
	;
	v1993 = v1970
	goto L508
L508:
	;
	v1999 = v1958 - int32(1)
	v2000 = v1993
	goto L512
L509:
	;
	v1979 = v1976 - int32(1)
	v1981 = base.I32_div_u_s(v1975, int32(10))
	v1986 = v1981*int32(246) + v1975 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1979)), 0, 1))) = uint8(v1986)
	if base.Ui32(int32(9)) < base.Ui32(v1975) {
		v1975 = v1981
		v1976 = v1979
		goto L509
	} else {
		goto L511
	}
L510:
	;
	v1993 = v1979
	goto L508
L511:
	;
	goto L510
L512:
	;
	v2002 = int32(1)
	v2003 = v1999 + v2002
	v2004 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2000)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2003)), 0, 1))) = uint8(v2004)
	if v2004 != 0 {
		v1999 = v2003
		v2000 = v2000 + v2002
		goto L512
	} else {
		goto L514
	}
L513:
	;
	goto L502
L514:
	;
	goto L513
L515:
	;
	v2015 = F__ZN6String6appendEPKcmPK15charset_info_st(m, l1, int32(16689043), v1923-v2010, int32(18522012))
	mBase = m.M
	v2016 = m.ExcPending
	if v2016 != 0 {
		goto L6
	} else {
		goto L516
	}
L516:
	;
	if v2015 == int32(0) {
		goto L501
	} else {
		goto L517
	}
L517:
	;
	v2046 = int32(1)
	goto L35
L518:
	;
	if v2023 == int32(0) {
		v2038 = v139
		v2042 = v1909
		goto L47
	} else {
		goto L519
	}
L519:
	;
	v2046 = int32(1)
	goto L35
L520:
	;
	v2046 = int32(1)
	goto L35
L521:
	;
	goto L522
L522:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 17, 1))) = uint8(v151)
	v2035 = F__ZN6String6appendEPKcm(m, l1, v112+int32(17), int32(1))
	mBase = m.M
	v2036 = m.ExcPending
	if v2036 != 0 {
		goto L6
	} else {
		goto L523
	}
L523:
	;
	v2038 = v139
	v2042 = v134
	goto L47
L524:
	;
	goto L16
L525:
	;
	v2077 = v2071
	goto L9
L526:
	;
	v2120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v2121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2120)), 860, 4)))
	m.T0[v2121].(func(*base.Module, int32, int32))(m, v18+int32(136), l0)
	mBase = m.M
	v2123 = m.ExcPending
	if v2123 != 0 {
		goto L6
	} else {
		goto L540
	}
L527:
	;
	v2117 = int32(8953159)
	goto L526
L528:
	;
	goto L529
L529:
	;
	v2098 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
	if v2098 == int32(0) {
		goto L530
	} else {
		goto L531
	}
L530:
	;
	v2102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2094+v2077)), 0, 1))))
	if v2102 == int32(0) {
		v2117 = v2094
		goto L526
	} else {
		goto L533
	}
L531:
	;
	goto L532
L532:
	;
	v2105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if base.Ui32(v2105) <= base.Ui32(v2077) {
		goto L535
	} else {
		goto L536
	}
L533:
	;
	goto L532
L534:
	;
	v2116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2093)), 0, 4)))
	v2117 = v2116
	goto L526
L535:
	;
	v2109 = F__ZN13Binary_string11realloc_rawEm(m, v2093, v2077+int32(1))
	mBase = m.M
	v2110 = m.ExcPending
	if v2110 != 0 {
		goto L6
	} else {
		goto L538
	}
L536:
	;
	v2112 = v2094
	goto L537
L537:
	;
	v2114 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2112+v2077)), 0, 1))) = uint8(v2114)
	goto L534
L538:
	;
	if v2109 != 0 {
		goto L534
	} else {
		goto L539
	}
L539:
	;
	v2111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2093)), 0, 4)))
	v2112 = v2111
	goto L537
L540:
	;
	v2124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v2124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v2117
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v23, int32(1), int32(3047), v2091, v18)
	mBase = m.M
	v2130 = m.ExcPending
	if v2130 != 0 {
		goto L6
	} else {
		goto L541
	}
L541:
	;
	goto L5
L542:
	;
	v2153 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 1))) = uint8(v2153)
	goto L545
L543:
	;
	goto L544
L544:
	;
	{
		m.ExcTag = uint32(v2146)
		m.ExcVals[0] = uint64(v2147)
		m.ExcPending = 1
	}
	goto L549
L545:
	;
	v2155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4)))
	F_my_free(m, v2155)
	mBase = m.M
	v2157 = m.ExcPending
	if v2157 != 0 {
		goto L547
	} else {
		goto L548
	}
L546:
	;
	goto L544
L547:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v2165 = m.ExcPending
	if v2165 != 0 {
		goto L549
	} else {
		goto L550
	}
L548:
	;
	goto L546
L549:
	;
	return int32(0)
L550:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L551:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = int32(0)
	goto L3
L552:
	;
	v2207 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 1))) = uint8(v2207)
	goto L555
L553:
	;
	goto L554
L554:
	;
	m.G0 = v18 + int32(144)
	return v2203
L555:
	;
	v2209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4)))
	F_my_free(m, v2209)
	mBase = m.M
	v2211 = m.ExcPending
	if v2211 != 0 {
		goto L557
	} else {
		goto L558
	}
L556:
	;
	goto L554
L557:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v2217 = m.ExcPending
	if v2217 != 0 {
		goto L549
	} else {
		goto L559
	}
L558:
	;
	goto L556
L559:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN16Item_func_trt_idC2EP3THDP4ItemN8TR_table10field_id_tEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v39 int64
	_ = v39
	var v50 int64
	_ = v50
	var v55 int32
	_ = v55
	v4 = l3
	v5 = int64(0)
	v6 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v7 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v7
	v9 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 80, 4))) = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 1))) = uint8(v7)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 8))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 120, 8))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 84, 4))) = v6 + int32(88)
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))))
	v25 = v23 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 68, 2))) = uint16(v25)
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16363304)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 70, 2))) = uint16(v27)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 132, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 128, 4))) = v9
	v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(17027096)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 74, 1))) = uint8(v7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 10, 1))) = uint8(v7)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 2))) = uint16(v9)
	v50 = v39 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v50)>>(uint(int64(32))%64))) != 0 {
		v55 = int32(-1)
	} else {
		v55 = base.I32_wrap_i64(v50)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v55
	return v6
}
func F__ZN16Item_hybrid_func26type_extra_attributes_addrEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(132)
}
func F__ZN16Item_method_funcI14Item_long_funcE30get_rewritable_query_parameterEv(m *base.Module, l0 int32) int32 {
	return l0 + int32(128)
}
func F__ZN16Item_method_funcI14Item_long_funcE5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v11 = F__ZN6String6appendEPKcm(m, l1, v9, v10)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		if v11 != 0 {
			m.G0 = v7 + int32(16)
			return
		} else {
			v13 = int32(64)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 1))) = uint8(v13)
			v18 = F__ZN6String6appendEPKcm(m, l1, v7+int32(14), int32(1))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				if v18 != 0 {
					m.G0 = v7 + int32(16)
					return
				} else {
					v22 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))))
					v23 = F__ZN13Binary_string16append_ulonglongEy(m, l1+int32(4), v22)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return
					} else {
						v25 = int32(46)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v25)
						v30 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return
						} else {
							if v30 != 0 {
								m.G0 = v7 + int32(16)
								return
							} else {
								F__ZN9Item_func5printEP6String15enum_query_type(m, l0, l1, l2)
								mBase = m.M
								v33 = m.ExcPending
								if v33 != 0 {
									return
								} else {
									m.G0 = v7 + int32(16)
									return
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN16Item_method_funcI17Item_handled_funcE5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v11 = F__ZN6String6appendEPKcm(m, l1, v9, v10)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		if v11 != 0 {
			m.G0 = v7 + int32(16)
			return
		} else {
			v13 = int32(64)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 14, 1))) = uint8(v13)
			v18 = F__ZN6String6appendEPKcm(m, l1, v7+int32(14), int32(1))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				if v18 != 0 {
					m.G0 = v7 + int32(16)
					return
				} else {
					v22 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))))
					v23 = F__ZN13Binary_string16append_ulonglongEy(m, l1+int32(4), v22)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return
					} else {
						v25 = int32(46)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v25)
						v30 = F__ZN6String6appendEPKcm(m, l1, v7+int32(15), int32(1))
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return
						} else {
							if v30 != 0 {
								m.G0 = v7 + int32(16)
								return
							} else {
								F__ZN9Item_func5printEP6String15enum_query_type(m, l0, l1, l2)
								mBase = m.M
								v33 = m.ExcPending
								if v33 != 0 {
									return
								} else {
									m.G0 = v7 + int32(16)
									return
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN16Item_sp_variable7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	var v23 int32
	_ = v23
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
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 672, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32, int32) int32)(m, v8, l1)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v16)
			if v14 == int32(0) {
				return int32(0)
			} else {
				v23 = l0 + int32(28)
				if v23 != v14 {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
					v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v28 == int32(1) {
						v31 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v31)
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v33)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v26
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v27
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v25
							return v23
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v26
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v27
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v25
						return v23
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(0)
					return v23
				}
			}
		}
	}
}
func F__ZN16Item_sp_variable8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 672, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 332, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32, int32, int32, int32) int32)(m, v8, l1, l2, l3)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v16)
			return v14
		}
	}
}
func F__ZN16Item_sp_variable8val_realEv(m *base.Module, l0 int32) float64 {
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
	var v12 float64
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 672, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return float64(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 128, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) float64)(m, v6)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return float64(0)
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v14)
			return v12
		}
	}
}
func F__ZN16Item_sum_min_max12setup_hybridEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v97 int64
	_ = v97
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 508, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32, int32, int32) int32)(m, v12, l1, l2)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v16
			if v16 == int32(0) {
				return
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 860, 4)))
				v23 = m.T0[v22].(func(*base.Module, int32, int32, int32) int32)(m, v16, l1, l2)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return
				} else {
					v26 = l0 + int32(184)
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 868, 4)))
					m.T0[v29].(func(*base.Module, int32, int32))(m, v27, l3)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 284, 4)))
						v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, l2)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return
						} else {
							if v34 == int32(0) {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 96, 8))) = int64(-9223372036854775807 - 1)
							} else {
							}
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 92, 4)))
							v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, l2)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return
							} else {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 508, 4)))
								v47 = m.T0[v46].(func(*base.Module, int32, int32, int32) int32)(m, v43, l1, l2)
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v47
									if v47 == int32(0) {
										return
									} else {
										v53 = l0 + int32(188)
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 860, 4)))
										v56 = m.T0[v55].(func(*base.Module, int32, int32, int32) int32)(m, v47, l1, l2)
										mBase = m.M
										v57 = m.ExcPending
										if v57 != 0 {
											return
										} else {
											v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 284, 4)))
											v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, l2)
											mBase = m.M
											v61 = m.ExcPending
											if v61 != 0 {
												return
											} else {
												if v60 == int32(0) {
													v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 96, 8))) = int64(-9223372036854775807 - 1)
												} else {
												}
												v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
												v69 = F_alloc_root(m, v67, int32(304))
												mBase = m.M
												v70 = m.ExcPending
												if v70 != 0 {
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v76 = m.ExcPending
													if v76 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v69 == int32(0) {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = int32(0)
														return
													} else {
														v81 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 68, 4))) = v81
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 48, 8))) = int64(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 32, 4))) = v81
														v87 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 1))) = uint8(v87)
														v89 = int32(18521900)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4))) = v89
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4))) = int32(18769668)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 72, 2))) = uint16(v81)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 168, 4))) = v81
														v97 = int64(343597383680)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 8))) = v97
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 172, 2))) = uint16(v81)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 256, 4))) = v89
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 160, 8))) = v97
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 276, 2))) = uint16(v81)
														v107, v107__h = 0x0, 0x0
														base.Simd_p_v128_store(m, v69, int32(260), v107, v107__h)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 280, 4))) = v89
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 56, 4))) = v69 + int32(74)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 156, 4))) = v69 + int32(174)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 300, 2))) = uint16(v81)
														base.Simd_p_v128_store(m, v69, int32(284), v8, v8__h)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v69
														v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 92, 4)))
														v125 = m.T0[v124].(func(*base.Module, int32) int32)(m, l2)
														mBase = m.M
														v126 = m.ExcPending
														if v126 != 0 {
															return
														} else {
															v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
															v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 116, 4)))
															v129 = m.T0[v128].(func(*base.Module, int32) int32)(m, v125)
															mBase = m.M
															v130 = m.ExcPending
															if v130 != 0 {
																return
															} else {
																v131 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 28, 1))) = uint8(v131)
																v133 = F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_(m, v69, l1, l0, v129, v53, v26)
																mBase = m.M
																v134 = m.ExcPending
																if v134 != 0 {
																	return
																} else {
																	return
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
			}
		}
	}
}
func F__ZN16Item_window_func10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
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
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v76 int64
	_ = v76
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v121 int32
	_ = v121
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
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2320, 4)))
	if v16 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return v241
L2:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v30 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v23 = int32(0)
	F_my_error(m, int32(4015), v23, v23)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 568, 4)))
	switch v19 - int32(2) {
	case 0, 4:
		goto L2
	default:
		goto L3
	}
L5:
	;
	return int32(0)
L6:
	;
	v241 = int32(1)
	goto L1
L7:
	;
	v32 = m.G0
	v34 = v32 - int32(32)
	m.G0 = v34
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v37 != 0 {
		v121 = int32(0)
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 28, 4)))
	if v136 != 0 {
		goto L31
	} else {
		goto L32
	}
L10:
	;
	m.G0 = v34 + int32(32)
	if v121 != 0 {
		v241 = int32(1)
		goto L1
	} else {
		goto L28
	}
L11:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2320, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4))) = v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 684, 4)))
	if v41 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v46 = v43
	goto L14
L13:
	;
	v46 = v34 + int32(20)
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4))) = v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 680, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4))) = v48
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	if v50 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v57 = v50
	v58 = v48
	goto L18
L16:
	;
	goto L17
L17:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v104
	F_my_error(m, int32(4009), int32(0), v34)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L5
	} else {
		goto L27
	}
L18:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
	m.T0[v64].(func(*base.Module, int32, int32))(m, v34+int32(8), v57)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L5
	} else {
		goto L20
	}
L19:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v93 != 0 {
		v121 = int32(0)
		goto L10
	} else {
		goto L26
	}
L20:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	if v67 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	if v91 != 0 {
		v57 = v91
		v58 = v90
		goto L18
	} else {
		goto L25
	}
L22:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 8)))
	v73 = int64(32)
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v71), base.I32_wrap_i64(int64(base.Ui64(v71)>>(uint(v73)%64))), base.I32_wrap_i64(v76), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(v73)%64))), int32(0))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L5
	} else {
		goto L23
	}
L23:
	;
	if v85 != 0 {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = v57
	v121 = int32(0)
	goto L10
L25:
	;
	goto L19
L26:
	;
	goto L17
L27:
	;
	v121 = int32(1)
	goto L10
L28:
	;
	goto L9
L29:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 860, 4)))
	m.T0[v226].(func(*base.Module, int32, int32))(m, v13+int32(24), v224)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L5
	} else {
		goto L46
	}
L30:
	;
	v182 = int32(1)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 122, 1))) = uint8(v182)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 44, 4)))
	v191 = m.T0[v190].(func(*base.Module, int32, int32, int32) int32)(m, v188, l1, l2)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L5
	} else {
		goto L42
	}
L31:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 868, 4)))
	v141 = m.T0[v140].(func(*base.Module, int32) int32)(m, v138)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L5
	} else {
		goto L34
	}
L32:
	;
	v153 = v135
	goto L33
L33:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 20, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	if v155 != 0 {
		goto L30
	} else {
		goto L37
	}
L34:
	;
	if base.Ui32(v141-int32(13)) < base.Ui32(int32(6)) {
		goto L29
	} else {
		goto L35
	}
L35:
	;
	if base.Ui32(v141-int32(24)) < base.Ui32(int32(2)) {
		goto L29
	} else {
		goto L36
	}
L36:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v153 = v151
	goto L33
L37:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 868, 4)))
	v160 = m.T0[v159].(func(*base.Module, int32) int32)(m, v157)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L5
	} else {
		goto L38
	}
L38:
	;
	if (v160-int32(14))&int32(-12) != 0 {
		goto L30
	} else {
		goto L39
	}
L39:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 860, 4)))
	m.T0[v171].(func(*base.Module, int32, int32))(m, v13+int32(24), v169)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L5
	} else {
		goto L40
	}
L40:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v174
	F_my_error(m, int32(4018), int32(0), v13)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L5
	} else {
		goto L41
	}
L41:
	;
	v241 = int32(1)
	goto L1
L42:
	;
	if v191 != 0 {
		v241 = v182
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v193 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v193)
	v195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
	v197 = v195 & int32(65527)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v197)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 864, 4)))
	v201 = m.T0[v200].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L5
	} else {
		goto L44
	}
L44:
	;
	if v201 != 0 {
		v241 = v182
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v205
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 68, 2))))
	v209 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 2))) = uint16(v209)
	v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v218 = v208&v209 | v213&int32(65530) | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v218)
	v241 = int32(0)
	goto L1
L46:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v229
	F_my_error(m, int32(4017), int32(0), v13+int32(16))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L5
	} else {
		goto L47
	}
L47:
	;
	v241 = int32(1)
	goto L1
}
func F__ZN16Item_window_func11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))))
	if v6 == int32(1) {
		v9 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v9)
		return int32(0)
	} else {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 125, 1))))
		if v13 == int32(1) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
			if v17 != 0 {
				v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 102, 1))))
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
				v23 = v18 & v19
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 506, 1))))
				v23 = v22
			}
			v24 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v23 != v24))
			if v23 != 0 {
				v45 = v24
				return v45
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 4)))
				v30 = m.T0[v29].(func(*base.Module, int32, int32) int32)(m, v16, l1)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					return v30
				}
			}
		} else {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 168, 4)))
			v39 = m.T0[v38].(func(*base.Module, int32, int32) int32)(m, v36, l1)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v43)
				v45 = v39
				return v45
			}
		}
	}
}
