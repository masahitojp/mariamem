package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN26Item_field_packable_scalar7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 880, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v9 = F__ZN10Item_field7val_strEP6String(m, l0, l1)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			return v9
		}
	}
}
func F__ZN26Item_func_format_pico_time13val_str_asciiEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 float64
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 float64
	_ = v27
	var v29 float64
	_ = v29
	var v32 float64
	_ = v32
	var v36 float64
	_ = v36
	var v40 float64
	_ = v40
	var v44 float64
	_ = v44
	var v48 float64
	_ = v48
	var v52 float64
	_ = v52
	var v58 float64
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 float64
	_ = v62
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) float64)(m, v13)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v22)
		v24 = int32(0)
		if v22 == v24 {
			v27 = float64(8.64e+16)
			v29 = base.F64_abs(v16)
			if base.F64_ge(v29, v27) != 0 {
				v58 = v27
				v59 = int32(8698128)
				v61 = l0 + int32(152)
				v62 = base.F64_div(v16, v58)
				if base.F64_ge(base.F64_abs(v62), float64(100000)) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v59
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v62
					v72 = F_snprintf(m, v61, int32(12), int32(8511671), v10+int32(32))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v96 = v72
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
						v100 = l0 + int32(164)
						m.G0 = v10 + int32(48)
						return v100
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v59
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v62
					v80 = F_my_snprintf(m, v61, int32(12), int32(8510287), v10+int32(16))
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						return int32(0)
					} else {
						v96 = v80
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
						v100 = l0 + int32(164)
						m.G0 = v10 + int32(48)
						return v100
					}
				}
			} else {
				v32 = float64(3.6e+15)
				if base.F64_ge(v29, v32) != 0 {
					v58 = v32
					v59 = int32(8595275)
					v61 = l0 + int32(152)
					v62 = base.F64_div(v16, v58)
					if base.F64_ge(base.F64_abs(v62), float64(100000)) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v59
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v62
						v72 = F_snprintf(m, v61, int32(12), int32(8511671), v10+int32(32))
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return int32(0)
						} else {
							v96 = v72
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
							v100 = l0 + int32(164)
							m.G0 = v10 + int32(48)
							return v100
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v59
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v62
						v80 = F_my_snprintf(m, v61, int32(12), int32(8510287), v10+int32(16))
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return int32(0)
						} else {
							v96 = v80
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
							v100 = l0 + int32(164)
							m.G0 = v10 + int32(48)
							return v100
						}
					}
				} else {
					v36 = float64(6e+13)
					if base.F64_ge(v29, v36) != 0 {
						v58 = v36
						v59 = int32(8563217)
						v61 = l0 + int32(152)
						v62 = base.F64_div(v16, v58)
						if base.F64_ge(base.F64_abs(v62), float64(100000)) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v59
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v62
							v72 = F_snprintf(m, v61, int32(12), int32(8511671), v10+int32(32))
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								v96 = v72
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
								v100 = l0 + int32(164)
								m.G0 = v10 + int32(48)
								return v100
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v59
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v62
							v80 = F_my_snprintf(m, v61, int32(12), int32(8510287), v10+int32(16))
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								return int32(0)
							} else {
								v96 = v80
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
								v100 = l0 + int32(164)
								m.G0 = v10 + int32(48)
								return v100
							}
						}
					} else {
						v40 = float64(1e+12)
						if base.F64_ge(v29, v40) != 0 {
							v58 = v40
							v59 = int32(8519085)
							v61 = l0 + int32(152)
							v62 = base.F64_div(v16, v58)
							if base.F64_ge(base.F64_abs(v62), float64(100000)) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v59
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v62
								v72 = F_snprintf(m, v61, int32(12), int32(8511671), v10+int32(32))
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return int32(0)
								} else {
									v96 = v72
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
									v100 = l0 + int32(164)
									m.G0 = v10 + int32(48)
									return v100
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v59
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v62
								v80 = F_my_snprintf(m, v61, int32(12), int32(8510287), v10+int32(16))
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									v96 = v80
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
									v100 = l0 + int32(164)
									m.G0 = v10 + int32(48)
									return v100
								}
							}
						} else {
							v44 = float64(1e+09)
							if base.F64_ge(v29, v44) != 0 {
								v58 = v44
								v59 = int32(8478266)
								v61 = l0 + int32(152)
								v62 = base.F64_div(v16, v58)
								if base.F64_ge(base.F64_abs(v62), float64(100000)) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v59
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v62
									v72 = F_snprintf(m, v61, int32(12), int32(8511671), v10+int32(32))
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										v96 = v72
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
										v100 = l0 + int32(164)
										m.G0 = v10 + int32(48)
										return v100
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v59
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v62
									v80 = F_my_snprintf(m, v61, int32(12), int32(8510287), v10+int32(16))
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										return int32(0)
									} else {
										v96 = v80
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
										v100 = l0 + int32(164)
										m.G0 = v10 + int32(48)
										return v100
									}
								}
							} else {
								v48 = float64(1e+06)
								if base.F64_ge(v29, v48) != 0 {
									v58 = v48
									v59 = int32(8460229)
									v61 = l0 + int32(152)
									v62 = base.F64_div(v16, v58)
									if base.F64_ge(base.F64_abs(v62), float64(100000)) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v59
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v62
										v72 = F_snprintf(m, v61, int32(12), int32(8511671), v10+int32(32))
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return int32(0)
										} else {
											v96 = v72
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
											v100 = l0 + int32(164)
											m.G0 = v10 + int32(48)
											return v100
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v59
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v62
										v80 = F_my_snprintf(m, v61, int32(12), int32(8510287), v10+int32(16))
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											return int32(0)
										} else {
											v96 = v80
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
											v100 = l0 + int32(164)
											m.G0 = v10 + int32(48)
											return v100
										}
									}
								} else {
									v52 = float64(1000)
									if base.F64_ge(v29, v52) == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(8469299)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = base.I32_trunc_sat_f64_s(v16)
										v90 = F_my_snprintf(m, l0+int32(152), int32(12), int32(8511952), v10)
										mBase = m.M
										v91 = m.ExcPending
										if v91 != 0 {
											return int32(0)
										} else {
											v96 = v90
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
											v100 = l0 + int32(164)
											m.G0 = v10 + int32(48)
											return v100
										}
									} else {
										v58 = v52
										v59 = int32(8477799)
										v61 = l0 + int32(152)
										v62 = base.F64_div(v16, v58)
										if base.F64_ge(base.F64_abs(v62), float64(100000)) != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v59
											*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8))) = v62
											v72 = F_snprintf(m, v61, int32(12), int32(8511671), v10+int32(32))
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
												return int32(0)
											} else {
												v96 = v72
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
												v100 = l0 + int32(164)
												m.G0 = v10 + int32(48)
												return v100
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v59
											*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v62
											v80 = F_my_snprintf(m, v61, int32(12), int32(8510287), v10+int32(16))
											mBase = m.M
											v81 = m.ExcPending
											if v81 != 0 {
												return int32(0)
											} else {
												v96 = v80
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v96
												v100 = l0 + int32(164)
												m.G0 = v10 + int32(48)
												return v100
											}
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v100 = v24
			m.G0 = v10 + int32(48)
			return v100
		}
	}
}
func F__ZN26Item_user_var_as_out_param19load_data_set_valueEP3THDPKcjPK15Load_data_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v10 = F__Z11update_hashP14user_var_entrybPvmPK12Type_handlerPK15charset_info_st(m, v6, int32(0), l2, l3, int32(18770124), v9)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
