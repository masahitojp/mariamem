package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Item_cache_bool7val_intEv(m *base.Module, l0 int32) int64 {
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
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v2 != 0 {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v11 != 0 {
			return int64(0)
		} else {
			v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
			return base.I64_extend_i32_u(base.B2i32(v14 != int64(0)))
		}
	} else {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 876, 4)))
		v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return int64(0)
		} else {
			if v5 != 0 {
				v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v11 != 0 {
					return int64(0)
				} else {
					v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
					return base.I64_extend_i32_u(base.B2i32(v14 != int64(0)))
				}
			} else {
				return int64(0)
			}
		}
	}
}
func F__ZN15Item_cache_date8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v3 float64
	_ = v3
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v39 int32
	_ = v39
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v63 float64
	_ = v63
	v3 = float64(0)
	v5 = m.G0
	v7 = v5 - int32(80)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v9 != 0 {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v16 != 0 {
			v63 = v3
			m.G0 = v7 + int32(80)
			return v63
		} else {
			v19 = m.G1
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461164, 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1880, 4)))
			F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(44), v22, l0, v24|v25&int32(58720256))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return float64(0)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
				if v31 == int32(1) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4))) = int32(0)
					v36, v36__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v7, int32(56), v36, v36__h)
				} else {
				}
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v39
				v42, v42__h, v46, v46__h = base.Simd_p_fx120(m, v7)
				if v39 != 0 {
					v63 = v3
				} else {
					v50 = v7 + int32(8)
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
					v63 = base.F64_convert_i64_s(base.I64_extend_i32_u(v51 + (v52*int32(100) + v55*int32(10000))))
				}
				m.G0 = v7 + int32(80)
				return v63
			}
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 876, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return float64(0)
		} else {
			if v12 != 0 {
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v16 != 0 {
					v63 = v3
					m.G0 = v7 + int32(80)
					return v63
				} else {
					v19 = m.G1
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27461164, 0, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1880, 4)))
					F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, v7+int32(44), v22, l0, v24|v25&int32(58720256))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return float64(0)
					} else {
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
						if v31 == int32(1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4))) = int32(0)
							v36, v36__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v7, int32(56), v36, v36__h)
						} else {
						}
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 76, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v39
						v42, v42__h, v46, v46__h = base.Simd_p_fx120(m, v7)
						if v39 != 0 {
							v63 = v3
						} else {
							v50 = v7 + int32(8)
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
							v63 = base.F64_convert_i64_s(base.I64_extend_i32_u(v51 + (v52*int32(100) + v55*int32(10000))))
						}
						m.G0 = v7 + int32(80)
						return v63
					}
				}
			} else {
				v63 = v3
				m.G0 = v7 + int32(80)
				return v63
			}
		}
	}
}
func F__ZN15Item_cache_real11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 float64
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v3 != 0 {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v12 != 0 {
			return int32(0)
		} else {
			v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
			v16 = F_double2decimal(m, v15, l1)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v16&int32(30) != 0 {
					v22 = F__Z25decimal_operation_resultsiPKcS0_(m, v16, int32(8953159), int32(8763149))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						if v16&int32(2) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
							v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
							v30 = int32(65)
							v31 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v31)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v30
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v46 = int32(9)
							v47 = base.I32_div_u_s(v30, v46)
							v50 = v30 - v47*v46
							if v50&int32(65535) != 0 {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v57 - int32(1)
								v63 = v41 + int32(4)
							} else {
								v63 = v41
							}
							v69 = v47 - int32(1)
							if base.Ui32(v69) < base.Ui32(int32(3)) {
								v98 = v63
								v102 = v47
								v106 = v98
								v110 = v102
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(999999999)
									v119 = v110 - int32(1)
									if v119&int32(65535) != 0 {
										v106 = v106 + int32(4)
										v110 = v119
										continue
									} else {
										break
									}
									break
								}
							} else {
								v75 = v69&int32(65535) + int32(1)
								v77 = v75 & int32(131068)
								v85 = v63
								v87 = v77
								for {
									v90, v90__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v85, int32(0), v90, v90__h)
									v96 = v87 - int32(4)
									if v96 != 0 {
										v85 = v85 + int32(16)
										v87 = v96
										continue
									} else {
										break
									}
									break
								}
								if v77 == v75 {
								} else {
									v98 = v63 + v77<<(uint(int32(2))%32)
									v102 = v47 - v77
									v106 = v98
									v110 = v102
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(999999999)
										v119 = v110 - int32(1)
										if v119&int32(65535) != 0 {
											v106 = v106 + int32(4)
											v110 = v119
											continue
										} else {
											break
										}
										break
									}
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v31
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v29 != int32(0)))
						} else {
						}
						return l1
					}
				} else {
					if v16&int32(2) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
						v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
						v30 = int32(65)
						v31 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v31)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v30
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v46 = int32(9)
						v47 = base.I32_div_u_s(v30, v46)
						v50 = v30 - v47*v46
						if v50&int32(65535) != 0 {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v57 - int32(1)
							v63 = v41 + int32(4)
						} else {
							v63 = v41
						}
						v69 = v47 - int32(1)
						if base.Ui32(v69) < base.Ui32(int32(3)) {
							v98 = v63
							v102 = v47
							v106 = v98
							v110 = v102
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(999999999)
								v119 = v110 - int32(1)
								if v119&int32(65535) != 0 {
									v106 = v106 + int32(4)
									v110 = v119
									continue
								} else {
									break
								}
								break
							}
						} else {
							v75 = v69&int32(65535) + int32(1)
							v77 = v75 & int32(131068)
							v85 = v63
							v87 = v77
							for {
								v90, v90__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
								base.Simd_p_v128_store(m, v85, int32(0), v90, v90__h)
								v96 = v87 - int32(4)
								if v96 != 0 {
									v85 = v85 + int32(16)
									v87 = v96
									continue
								} else {
									break
								}
								break
							}
							if v77 == v75 {
							} else {
								v98 = v63 + v77<<(uint(int32(2))%32)
								v102 = v47 - v77
								v106 = v98
								v110 = v102
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(999999999)
									v119 = v110 - int32(1)
									if v119&int32(65535) != 0 {
										v106 = v106 + int32(4)
										v110 = v119
										continue
									} else {
										break
									}
									break
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v31
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v29 != int32(0)))
					} else {
					}
					return l1
				}
			}
		}
	} else {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 876, 4)))
		v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			if v6 != 0 {
				v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v12 != 0 {
					return int32(0)
				} else {
					v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
					v16 = F_double2decimal(m, v15, l1)
					mBase = m.M
					v17 = m.ExcPending
					if v17 != 0 {
						return int32(0)
					} else {
						if v16&int32(30) != 0 {
							v22 = F__Z25decimal_operation_resultsiPKcS0_(m, v16, int32(8953159), int32(8763149))
							mBase = m.M
							v23 = m.ExcPending
							if v23 != 0 {
								return int32(0)
							} else {
								if v16&int32(2) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
									v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
									v30 = int32(65)
									v31 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v31)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v30
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									v46 = int32(9)
									v47 = base.I32_div_u_s(v30, v46)
									v50 = v30 - v47*v46
									if v50&int32(65535) != 0 {
										v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v57 - int32(1)
										v63 = v41 + int32(4)
									} else {
										v63 = v41
									}
									v69 = v47 - int32(1)
									if base.Ui32(v69) < base.Ui32(int32(3)) {
										v98 = v63
										v102 = v47
										v106 = v98
										v110 = v102
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(999999999)
											v119 = v110 - int32(1)
											if v119&int32(65535) != 0 {
												v106 = v106 + int32(4)
												v110 = v119
												continue
											} else {
												break
											}
											break
										}
									} else {
										v75 = v69&int32(65535) + int32(1)
										v77 = v75 & int32(131068)
										v85 = v63
										v87 = v77
										for {
											v90, v90__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
											base.Simd_p_v128_store(m, v85, int32(0), v90, v90__h)
											v96 = v87 - int32(4)
											if v96 != 0 {
												v85 = v85 + int32(16)
												v87 = v96
												continue
											} else {
												break
											}
											break
										}
										if v77 == v75 {
										} else {
											v98 = v63 + v77<<(uint(int32(2))%32)
											v102 = v47 - v77
											v106 = v98
											v110 = v102
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(999999999)
												v119 = v110 - int32(1)
												if v119&int32(65535) != 0 {
													v106 = v106 + int32(4)
													v110 = v119
													continue
												} else {
													break
												}
												break
											}
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v31
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v29 != int32(0)))
								} else {
								}
								return l1
							}
						} else {
							if v16&int32(2) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
								v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
								v30 = int32(65)
								v31 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v31)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v30
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v46 = int32(9)
								v47 = base.I32_div_u_s(v30, v46)
								v50 = v30 - v47*v46
								if v50&int32(65535) != 0 {
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v57 - int32(1)
									v63 = v41 + int32(4)
								} else {
									v63 = v41
								}
								v69 = v47 - int32(1)
								if base.Ui32(v69) < base.Ui32(int32(3)) {
									v98 = v63
									v102 = v47
									v106 = v98
									v110 = v102
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(999999999)
										v119 = v110 - int32(1)
										if v119&int32(65535) != 0 {
											v106 = v106 + int32(4)
											v110 = v119
											continue
										} else {
											break
										}
										break
									}
								} else {
									v75 = v69&int32(65535) + int32(1)
									v77 = v75 & int32(131068)
									v85 = v63
									v87 = v77
									for {
										v90, v90__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v85, int32(0), v90, v90__h)
										v96 = v87 - int32(4)
										if v96 != 0 {
											v85 = v85 + int32(16)
											v87 = v96
											continue
										} else {
											break
										}
										break
									}
									if v77 == v75 {
									} else {
										v98 = v63 + v77<<(uint(int32(2))%32)
										v102 = v47 - v77
										v106 = v98
										v110 = v102
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(999999999)
											v119 = v110 - int32(1)
											if v119&int32(65535) != 0 {
												v106 = v106 + int32(4)
												v110 = v119
												continue
											} else {
												break
											}
											break
										}
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v31
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v29 != int32(0)))
							} else {
							}
							return l1
						}
					}
				}
			} else {
				return int32(0)
			}
		}
	}
}
func F__ZN15Item_cache_real7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 float64
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 float64
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v8 != 0 {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v17 != 0 {
			v54 = int64(0)
		} else {
			v18 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
			v20 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v20)
			v22 = base.F64_nearest(v18)
			if v19 != 0 {
				if base.F64_lt(v22, float64(0)) != 0 {
					v25 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v25)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(0)
				} else {
					if base.F64_ge(v22, float64(1.8446744073709552e+19)) != 0 {
						v31 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v31)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(-1)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = base.I64_trunc_sat_f64_u(v22)
					}
				}
			} else {
				if base.F64_le(v22, float64(-9.223372036854776e+18)) != 0 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(-9223372036854775807 - 1)
					v42 = base.F64_lt(v22, float64(-9.223372036854776e+18))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v42)
				} else {
					if base.F64_ge(v22, float64(9.223372036854776e+18)) != 0 {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(9223372036854775807)
						v49 = base.F64_gt(v22, float64(9.223372036854776e+18))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v49)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = base.I64_trunc_sat_f64_s(v22)
					}
				}
			}
			v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
			v54 = v53
		}
		m.G0 = v6 + int32(16)
		return v54
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 876, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int64(0)
		} else {
			if v11 != 0 {
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v17 != 0 {
					v54 = int64(0)
				} else {
					v18 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
					v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
					v20 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v20)
					v22 = base.F64_nearest(v18)
					if v19 != 0 {
						if base.F64_lt(v22, float64(0)) != 0 {
							v25 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v25)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(0)
						} else {
							if base.F64_ge(v22, float64(1.8446744073709552e+19)) != 0 {
								v31 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v31)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(-1)
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = base.I64_trunc_sat_f64_u(v22)
							}
						}
					} else {
						if base.F64_le(v22, float64(-9.223372036854776e+18)) != 0 {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(-9223372036854775807 - 1)
							v42 = base.F64_lt(v22, float64(-9.223372036854776e+18))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v42)
						} else {
							if base.F64_ge(v22, float64(9.223372036854776e+18)) != 0 {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = int64(9223372036854775807)
								v49 = base.F64_gt(v22, float64(9.223372036854776e+18))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))) = uint8(v49)
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = base.I64_trunc_sat_f64_s(v22)
							}
						}
					}
					v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
					v54 = v53
				}
			} else {
				v54 = int64(0)
			}
			m.G0 = v6 + int32(16)
			return v54
		}
	}
}
func F__ZN15Item_cache_real8val_realEv(m *base.Module, l0 int32) float64 {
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
	var v11 int32
	_ = v11
	var v14 float64
	_ = v14
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v2 != 0 {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
		if v11 != 0 {
			return float64(0)
		} else {
			v14 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
			return v14
		}
	} else {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 876, 4)))
		v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return float64(0)
		} else {
			if v5 != 0 {
				v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
				if v11 != 0 {
					return float64(0)
				} else {
					v14 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
					return v14
				}
			} else {
				return float64(0)
			}
		}
	}
}
func F__ZN15Item_cache_year8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v6 = F__ZNK12Type_handler23Item_get_date_with_warnEP3THDP4ItemP13st_mysql_time11date_mode_t(m, int32(18769896), l1, l0, l2, l3)
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN15Item_direct_ref15val_time_packedEP3THD(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 340, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32) int64)(m, v6, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int64(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v15)
		return v9
	}
}
func F__ZN15Item_func_ascii18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(3)
	return int32(0)
}
func F__ZN15Item_func_equal8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v5 = int32(1)
	v9 = l0 + v4>>(uint(v5)%32) + int32(136)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v4&v5 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v10)), 0, 4)))
		v16 = v15
	} else {
		v16 = v10
	}
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v9)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		return base.B2i32(v17 != int32(0))
	}
}
func F__ZN15Item_func_lcase18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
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
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int64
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
	var v88 int64
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 860, 4)))
	m.T0[v19].(func(*base.Module, int32, int32))(m, v13+int32(8), l0)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = int32(1)
		v28 = l0 + int32(12)
		v34 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v28, v13+int32(8), v15, v24, int32(11), v24)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			if v34 != 0 {
				v101 = v24
				m.G0 = v13 + int32(16)
				return v101
			} else {
				v38 = int32(1)
				v41 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v28, v13+int32(8), v15, v38, v38, int32(0))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					if v41 != 0 {
						v101 = v24
						m.G0 = v13 + int32(16)
						return v101
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 104, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 112, 4)))
						v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v43)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v46
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							if v50&int32(6) == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v50 | int32(6)
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 68, 4)))
								if v58 != 0 {
									v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 1))))
									if v59 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v50 | int32(38)
									} else {
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 44, 4)))
										if v60 != 0 {
											v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 73, 1))))
											if v61 != int32(105) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v50 | int32(38)
											} else {
												v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 48, 4)))
												if v64 == int32(0) {
												} else {
													v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 105, 1))))
													if v67 == int32(73) {
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v50 | int32(38)
													}
												}
											}
										} else {
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 48, 4)))
											if v64 == int32(0) {
											} else {
												v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 105, 1))))
												if v67 == int32(73) {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v50 | int32(38)
												}
											}
										}
									}
								} else {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 44, 4)))
									if v60 != 0 {
										v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 73, 1))))
										if v61 != int32(105) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v50 | int32(38)
										} else {
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 48, 4)))
											if v64 == int32(0) {
											} else {
												v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 105, 1))))
												if v67 == int32(73) {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v50 | int32(38)
												}
											}
										}
									} else {
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 48, 4)))
										if v64 == int32(0) {
										} else {
											v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 105, 1))))
											if v67 == int32(73) {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v50 | int32(38)
											}
										}
									}
								}
							}
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 36, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v76
							v78 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 88, 4))))
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 88, 4)))
							v84 = base.I32_div_u_s(v81, v83)
							v88 = v78 * (base.I64_extend_i32_u(v84) * base.I64_extend_i32_u(v46))
							if base.Ui64(int64(16777216)) <= base.Ui64(v88) {
								v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
								v93 = v91 | int32(1)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v93)
								v97 = int32(16777216)
							} else {
								v97 = base.I32_wrap_i64(v88)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4))) = v97
							v101 = int32(0)
							m.G0 = v13 + int32(16)
							return v101
						}
					}
				}
			}
		}
	}
}
func F__ZN15Item_func_match8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 float64
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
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
	var v27 float32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 float32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 float32
	_ = v64
	var v65 int32
	_ = v65
	var v69 float64
	_ = v69
	v4 = float64(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v5 == int32(0) {
		return float64(-1)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		if v10 == int32(-1) {
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))))
			if v19 == int32(1) {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 400, 4)))
				if v24 != 0 {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
					v27 = m.T0[v26].(func(*base.Module, int32) float32)(m, v5)
					mBase = m.M
					return base.F64_promote_f32(v27)
				} else {
					v30 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))) = uint8(v30)
					if v10 == int32(-1) {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 148, 4)))
						v39 = m.T0[v38].(func(*base.Module, int32, int32) int32)(m, v34, l0+int32(168))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return float64(0)
						} else {
							v44 = base.B2i32(v39 == int32(0))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v44)
							if v39 == int32(0) {
								v69 = v4
								return v69
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
								if v48 == int32(0) {
									v69 = v4
									return v69
								} else {
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
									v55 = m.T0[v54].(func(*base.Module, int32, int32, int32) float32)(m, v51, v52, v48)
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return float64(0)
									} else {
										return base.F64_promote_f32(v55)
									}
								}
							}
						}
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 36, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
						v64 = m.T0[v63].(func(*base.Module, int32, int32, int32) float32)(m, v5, v60, int32(0))
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return float64(0)
						} else {
							v69 = base.F64_promote_f32(v64)
							return v69
						}
					}
				}
			} else {
				if v10 == int32(-1) {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 148, 4)))
					v39 = m.T0[v38].(func(*base.Module, int32, int32) int32)(m, v34, l0+int32(168))
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return float64(0)
					} else {
						v44 = base.B2i32(v39 == int32(0))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v44)
						if v39 == int32(0) {
							v69 = v4
							return v69
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
							if v48 == int32(0) {
								v69 = v4
								return v69
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
								v55 = m.T0[v54].(func(*base.Module, int32, int32, int32) float32)(m, v51, v52, v48)
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									return float64(0)
								} else {
									return base.F64_promote_f32(v55)
								}
							}
						}
					}
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 36, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
					v64 = m.T0[v63].(func(*base.Module, int32, int32, int32) float32)(m, v5, v60, int32(0))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return float64(0)
					} else {
						v69 = base.F64_promote_f32(v64)
						return v69
					}
				}
			}
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 506, 1))))
			if v14 == int32(0) {
				v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))))
				if v19 == int32(1) {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 400, 4)))
					if v24 != 0 {
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
						v27 = m.T0[v26].(func(*base.Module, int32) float32)(m, v5)
						mBase = m.M
						return base.F64_promote_f32(v27)
					} else {
						v30 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))) = uint8(v30)
						if v10 == int32(-1) {
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 148, 4)))
							v39 = m.T0[v38].(func(*base.Module, int32, int32) int32)(m, v34, l0+int32(168))
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return float64(0)
							} else {
								v44 = base.B2i32(v39 == int32(0))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v44)
								if v39 == int32(0) {
									v69 = v4
									return v69
								} else {
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
									if v48 == int32(0) {
										v69 = v4
										return v69
									} else {
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
										v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
										v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
										v55 = m.T0[v54].(func(*base.Module, int32, int32, int32) float32)(m, v51, v52, v48)
										mBase = m.M
										v56 = m.ExcPending
										if v56 != 0 {
											return float64(0)
										} else {
											return base.F64_promote_f32(v55)
										}
									}
								}
							}
						} else {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 36, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
							v64 = m.T0[v63].(func(*base.Module, int32, int32, int32) float32)(m, v5, v60, int32(0))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return float64(0)
							} else {
								v69 = base.F64_promote_f32(v64)
								return v69
							}
						}
					}
				} else {
					if v10 == int32(-1) {
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 148, 4)))
						v39 = m.T0[v38].(func(*base.Module, int32, int32) int32)(m, v34, l0+int32(168))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return float64(0)
						} else {
							v44 = base.B2i32(v39 == int32(0))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v44)
							if v39 == int32(0) {
								v69 = v4
								return v69
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
								if v48 == int32(0) {
									v69 = v4
									return v69
								} else {
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
									v55 = m.T0[v54].(func(*base.Module, int32, int32, int32) float32)(m, v51, v52, v48)
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return float64(0)
									} else {
										return base.F64_promote_f32(v55)
									}
								}
							}
						}
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 36, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
						v64 = m.T0[v63].(func(*base.Module, int32, int32, int32) float32)(m, v5, v60, int32(0))
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return float64(0)
						} else {
							v69 = base.F64_promote_f32(v64)
							return v69
						}
					}
				}
			} else {
				return float64(0)
			}
		}
	}
}
func F__ZN15Item_func_matchD0Ev(m *base.Module, l0 int32) {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16421324)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))))
			if v20 == int32(1) {
				v23 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))) = uint8(v23)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
				F_my_free(m, v25)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v36 == int32(1) {
						v39 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v39)
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v41)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					} else {
						return
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v36 == int32(1) {
					v39 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v39)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v41)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					return
				}
			}
		}
	} else {
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))))
		if v20 == int32(1) {
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))) = uint8(v23)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
			F_my_free(m, v25)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v36 == int32(1) {
					v39 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v39)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v41)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					return
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v36 == int32(1) {
				v39 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v39)
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v41)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	}
}
func F__ZN15Item_func_minus7real_opEv(m *base.Module, l0 int32) float64 {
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
	var v10 float64
	_ = v10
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
	var v18 float64
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 float64
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 float64
	_ = v43
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) float64)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return float64(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
		v18 = m.T0[v17].(func(*base.Module, int32) float64)(m, v15)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return float64(0)
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 74, 1))))
			if v22 == int32(0) {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 74, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v26)
				if v26 != 0 {
					v43 = float64(0)
					return v43
				} else {
					v28 = base.F64_sub(v10, v18)
					if base.Ui64(base.I64_reinterpret_f64(v28)<<(uint(int64(1))%64)) < base.Ui64(int64(-9007199254740992)) {
						v43 = v28
						return v43
					} else {
						F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8780385))
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return float64(0)
						} else {
							v43 = float64(0)
							return v43
						}
					}
				}
			} else {
				v37 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v37)
				v43 = float64(0)
				return v43
			}
		}
	}
}
func F__ZN15Item_func_quote18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v26 int64
	_ = v26
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v9
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 8))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v9 | int32(16)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v11))), 88, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v23 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))))
	v26 = base.I64_extend_i32_u(v18<<(uint(int32(1))%32)) + v23<<(uint(int64(1))%64)
	v29 = base.I64_extend_i32_u(v18 << (uint(int32(2)) % 32))
	if base.Ui64(v29) < base.Ui64(v26) {
		v31 = v26
	} else {
		v31 = v29
	}
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 68, 2))))
	if v32&int32(1) != 0 {
		v35 = v31
	} else {
		v35 = v26
	}
	if base.Ui64(int64(16777216)) <= base.Ui64(v35) {
		v38 = int64(16777216)
	} else {
		v38 = v35
	}
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = uint32(v38)
	return int32(0)
}
func F__ZN15Item_func_quote7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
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
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v89 int32
	_ = v89
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v92, v92__h uint64
	_, _ = v92, v92__h
	var v93 int32
	_ = v93
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104, v104__h uint64
	_, _ = v104, v104__h
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v119, v119__h uint64
	_, _ = v119, v119__h
	var v147, v147__h uint64
	_, _ = v147, v147__h
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154, v154__h uint64
	_, _ = v154, v154__h
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v447 int32
	_ = v447
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v22 = m.G1
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2136, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 148, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32, int32) int32)(m, v28, l0+int32(128))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v531)
	m.G0 = v20 + int32(16)
	return v530
L3:
	;
	v503 = m.G1
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503+int32(372))), 0, 4)))
	goto L84
L4:
	;
	v530 = int32(0)
	v531 = int32(1)
	goto L2
L5:
	;
	v530 = l1
	v531 = int32(0)
	goto L2
L6:
	;
	return int32(0)
L7:
	;
	if v33 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v39
	v41 = int32(4)
	v45 = F__ZN13Binary_string4copyEPKcm(m, l1+v41, int32(8761110), v41)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 88, 4)))
	if v49 == int32(1) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L5
L12:
	;
	v249 = l1 + int32(4)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v250 != 0 {
		goto L36
	} else {
		goto L37
	}
L13:
	;
	if v47 == int32(0) {
		v212 = int32(2)
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v228 = (v47 + v49) << (uint(int32(1)) % 32)
	if base.Ui32(v228) < base.Ui32(v26) {
		goto L33
	} else {
		goto L34
	}
L16:
	;
	if base.Ui32(v212) <= base.Ui32(v26) {
		v235 = v212
		goto L12
	} else {
		goto L32
	}
L17:
	;
	v56 = v47 + int32(2)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v58 = v57 + v47
	v60 = v57 + int32(1)
	if base.Ui32(v60) < base.Ui32(v58) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v180 = v163
	v182 = v165
	goto L29
L19:
	;
	v62 = v58
	goto L21
L20:
	;
	v62 = v60
	goto L21
L21:
	;
	v63 = v62 - v57
	if base.Ui32(v63) < base.Ui32(int32(4)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v163 = v57
	v165 = v56
	goto L18
L23:
	;
	goto L24
L24:
	;
	v70 = v63 & int32(-4)
	v76 = v70
	v77 = v57
	v87, v87__h = base.Simd_p_i32x4_replace_lane(0x0, 0x0, int32(0), v56)
	goto L25
L25:
	;
	v89 = int32(0)
	v93 = int32(3)
	v92, v92__h, v94, v94__h = base.Simd_p_fx556(m, v77)
	v97 = int32(2)
	v99 = int32(1)
	v103 = int32(16525968)
	v104, v104__h = base.Simd_p_v128_load8_splat(m, base.Simd_p_i32x4_extract_lane(v94, v94__h, v89), v103)
	v107, v107__h = base.Simd_p_v128_load8_lane(m, base.Simd_p_i32x4_extract_lane(v94, v94__h, v99), v103, v99, v104, v104__h)
	v110, v110__h = base.Simd_p_v128_load8_lane(m, base.Simd_p_i32x4_extract_lane(v94, v94__h, v97), v103, v97, v107, v107__h)
	v113, v113__h = base.Simd_p_v128_load8_lane(m, base.Simd_p_i32x4_extract_lane(v94, v94__h, v93), v103, v93, v110, v110__h)
	v115, v115__h = base.Simd_p_fx184(m, v113, v113__h)
	v119, v119__h = base.Simd_p_v128_and(v92, v92__h, 0x700000007, 0x700000007)
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v115, v115__h, v89)) >> (uint(base.Simd_p_i32x4_extract_lane(v119, v119__h, v89)) % 32)))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v99, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v115, v115__h, v99))>>(uint(base.Simd_p_i32x4_extract_lane(v119, v119__h, v99))%32)))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v97, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v115, v115__h, v97))>>(uint(base.Simd_p_i32x4_extract_lane(v119, v119__h, v97))%32)))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v93, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v115, v115__h, v93))>>(uint(base.Simd_p_i32x4_extract_lane(v119, v119__h, v93))%32)))
	v147, v147__h = base.Simd_p_fx557(m, __sv1, __sv1__h, 0x100000001, 0x100000001, v87, v87__h)
	v148 = int32(4)
	v151 = v76 - v148
	if v151 != 0 {
		v76 = v151
		v77 = v77 + v148
		v87, v87__h = v147, v147__h
		goto L25
	} else {
		goto L27
	}
L26:
	;
	v154, v154__h = base.Simd_p_fx104(m, v147, v147__h, v115, v115__h)
	__sv5, __sv5__h = base.Simd_p_fx97(m, v154, v154__h)
	v159 = base.Simd_p_i32x4_extract_lane(__sv5, __sv5__h, int32(0))
	if v63 == v70 {
		v212 = v159
		goto L16
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	v163 = v57 + v70
	v165 = v159
	goto L18
L29:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v195)>>(uint(int32(3))%32)))), 16525968, 1))))
	v202 = int32(1)
	v204 = int32(base.Ui32(v198)>>(uint(v195&int32(7))%32))&v202 + v182
	v206 = v180 + v202
	if base.Ui32(v206) < base.Ui32(v58) {
		v180 = v206
		v182 = v204
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v212 = v204
	goto L16
L31:
	;
	goto L30
L32:
	;
	goto L3
L33:
	;
	v230 = v228
	goto L35
L34:
	;
	v230 = v26
	goto L35
L35:
	;
	v235 = v230
	goto L12
L36:
	;
	v253 = base.B2i32(base.Ui32(v235) <= base.Ui32(v250))
	goto L38
L37:
	;
	v253 = int32(0)
	goto L38
L38:
	;
	if v253 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v256 = F__ZN13Binary_string10real_allocEm(m, v249, v235)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L6
	} else {
		goto L42
	}
L40:
	;
	v260 = v48
	v261 = v49
	goto L41
L41:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v263 = v262 + v235
	if base.Ui32(int32(2)) <= base.Ui32(v261) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	if v256 != 0 {
		goto L4
	} else {
		goto L43
	}
L43:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 88, 4)))
	v260 = v258
	v261 = v259
	goto L41
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v433
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v447
	goto L5
L45:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 104, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 24, 4)))
	v269 = m.T0[v268].(func(*base.Module, int32, int32, int32, int32) int32)(m, v260, int32(39), v262, v263)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L6
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v361 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263-int32(1))), 0, 1))) = uint8(v361)
	v364 = v263 - int32(2)
	if v47 != 0 {
		goto L71
	} else {
		goto L72
	}
L48:
	;
	if v269 <= int32(0) {
		goto L3
	} else {
		goto L49
	}
L49:
	;
	v273 = v262 + v269
	if v47 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v275 = v274 + v47
	v278 = v273
	v280 = v274
	goto L53
L51:
	;
	v334 = v273
	goto L52
L52:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 104, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 24, 4)))
	v352 = m.T0[v351].(func(*base.Module, int32, int32, int32, int32) int32)(m, v260, int32(39), v334, v263)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L6
	} else {
		goto L69
	}
L53:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 104, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 20, 4)))
	v297 = m.T0[v296].(func(*base.Module, int32, int32, int32, int32) int32)(m, v260, v20+int32(8), v280, v275)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L6
	} else {
		goto L55
	}
L54:
	;
	v334 = v329
	goto L52
L55:
	;
	if v297 <= int32(0) {
		goto L4
	} else {
		goto L56
	}
L56:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	switch v301 - int32(26) {
	case 0:
		goto L60
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		v321 = v278
		v322 = v301
		goto L57
	case 13:
		goto L58
	default:
		goto L61
	}
L57:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 104, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 24, 4)))
	v325 = m.T0[v324].(func(*base.Module, int32, int32, int32, int32) int32)(m, v260, v322, v321, v263)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L6
	} else {
		goto L66
	}
L58:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 104, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 24, 4)))
	v315 = m.T0[v314].(func(*base.Module, int32, int32, int32, int32) int32)(m, v260, int32(92), v278, v263)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L6
	} else {
		goto L64
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v310
	goto L58
L60:
	;
	v310 = int32(90)
	goto L59
L61:
	;
	if v301 == int32(0) {
		v310 = int32(48)
		goto L59
	} else {
		goto L62
	}
L62:
	;
	if v301 == int32(92) {
		goto L58
	} else {
		goto L63
	}
L63:
	;
	v321 = v278
	v322 = v301
	goto L57
L64:
	;
	if v315 <= int32(0) {
		goto L3
	} else {
		goto L65
	}
L65:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v321 = v278 + v315
	v322 = v320
	goto L57
L66:
	;
	if v325 <= int32(0) {
		goto L3
	} else {
		goto L67
	}
L67:
	;
	v329 = v321 + v325
	v330 = v280 + v297
	if base.Ui32(v330) < base.Ui32(v275) {
		v278 = v329
		v280 = v330
		goto L53
	} else {
		goto L68
	}
L68:
	;
	goto L54
L69:
	;
	if v352 <= int32(0) {
		goto L3
	} else {
		goto L70
	}
L70:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v433 = v334 + v352 - v357
	goto L44
L71:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	v370 = v364
	v371 = v47
	goto L74
L72:
	;
	v412 = v364
	goto L73
L73:
	;
	v427 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))) = uint8(v427)
	v433 = v235
	goto L44
L74:
	;
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371+(v365-int32(1)))), 0, 1))))
	switch v386 - int32(26) {
	case 0:
		goto L79
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto L77
	case 13:
		goto L78
	default:
		goto L80
	}
L75:
	;
	v412 = v407
	goto L73
L76:
	;
	v406 = int32(1)
	v407 = v405 - v406
	v409 = v371 - v406
	if v409 != 0 {
		v370 = v407
		v371 = v409
		goto L74
	} else {
		goto L83
	}
L77:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 1))) = uint8(v386)
	v405 = v370
	goto L76
L78:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 1))) = uint8(v386)
	v401 = v370 - int32(1)
	v402 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))) = uint8(v402)
	v405 = v401
	goto L76
L79:
	;
	v396 = v370 - int32(1)
	v397 = int32(23132)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 2))) = uint16(v397)
	v405 = v396
	goto L76
L80:
	;
	if v386 == int32(92) {
		goto L78
	} else {
		goto L81
	}
L81:
	;
	if v386 != 0 {
		goto L77
	} else {
		goto L82
	}
L82:
	;
	v392 = v370 - int32(1)
	v393 = int32(12380)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 2))) = uint16(v393)
	v405 = v392
	goto L76
L83:
	;
	goto L75
L84:
	;
	v507 = m.G1
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507+int32(372))), 0, 4)))
	goto L85
L85:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 2516, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 1204, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 860, 4)))
	m.T0[v517].(func(*base.Module, int32, int32))(m, v20+int32(8), l0)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L6
	} else {
		goto L86
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v26
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v521
	v523 = int32(1)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v506, v523, int32(1301), v513, v20)
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L6
	} else {
		goto L87
	}
L87:
	;
	v530 = int32(0)
	v531 = v523
	goto L2
}
func F__ZN15Item_func_space18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	v3 = int64(0)
	v5 = m.G1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(372))), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2500, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707014)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 284, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16777216)
			v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v64 = v62 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v64)
			return int32(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 800, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v14)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				if v25 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16777216)
					v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
					v64 = v62 | int32(1)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v64)
					return int32(0)
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4)))
					v31 = m.T0[v30].(func(*base.Module, int32) int64)(m, v28)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 74, 1))))
						if v33 != 0 {
							v43 = v3
						} else {
							if v31 < int64(0) {
								v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 10, 1))))
								if v36 != int32(1) {
									v43 = v3
								} else {
									v39 = int64(2147483647)
									if base.Ui64(v39) <= base.Ui64(v31) {
										v42 = v39
									} else {
										v42 = v31
									}
									v43 = v42
								}
							} else {
								v39 = int64(2147483647)
								if base.Ui64(v39) <= base.Ui64(v31) {
									v42 = v39
								} else {
									v42 = v31
								}
								v43 = v42
							}
						}
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 88, 4))))
						v46 = v43 * v45
						if base.Ui64(int64(16777216)) <= base.Ui64(v46) {
							v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
							v51 = v49 | int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v51)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16777216)
							return int32(0)
						} else {
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = uint32(v46)
							return int32(0)
						}
					}
				}
			}
		}
	}
}
func F__ZN15Item_func_trunc8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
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
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v251 int32
	_ = v251
	var v258, v258__h uint64
	_, _ = v258, v258__h
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	v15 = m.G0
	v17 = v15 - int32(544)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m, l2, l1, v20, int32(25165856))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	if v26 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	m.G0 = v17 + int32(544)
	return v281
L4:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v39 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(1)
	v31 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v31)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v33 = int32(1)
	v35 = base.B2i32(v26 != v33)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v35)
	if v26 != v33 {
		v281 = v33
		goto L3
	} else {
		goto L8
	}
L8:
	;
	goto L4
L9:
	;
	v275 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v275)
	v281 = v275
	goto L3
L10:
	;
	v42, v42__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v17, int32(12), v42, v42__h)
	v45 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 2))) = uint16(v45)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = int32(18521900)
	goto L16
L11:
	;
	v242 = v39
	goto L12
L12:
	;
	v251 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v251)
	switch v242 {
	case 0, 1:
		goto L9
	case 2:
		goto L69
	case 3:
		goto L68
	case 4:
		goto L67
	default:
		v281 = v251
		goto L3
	}
L13:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 1))))
	if v221 == int32(1) {
		goto L58
	} else {
		goto L59
	}
L14:
	;
	v211 = v161
	v220 = int32(0)
	goto L13
L15:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(16637168))), 8, 4)))
	v211 = v203
	v220 = int32(1)
	goto L13
L16:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 160, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32) int32)(m, v50, v17+int32(8))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L18
	} else {
		goto L20
	}
L18:
	;
	v182 = int32(m.ExcTag)
	v183 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 1))))
	if v186 == int32(1) {
		goto L50
	} else {
		goto L51
	}
L19:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522116, 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 40, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(8795549)
	v159 = m.T0[v148].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v17+int32(32), int32(512), v151, v17)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L18
	} else {
		goto L48
	}
L20:
	;
	if v55 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v135 = int32(8801318)
	goto L19
L22:
	;
	goto L23
L23:
	;
	v61 = v55 + int32(4)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	v69 = int32(13)
	v71 = int32(0)
	goto L24
L24:
	;
	v83 = int32(base.Ui32(v69+v71) >> (uint(int32(1)) % 32))
	v85 = v83 * int32(12)
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16637168, 8)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522120, 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	v95 = m.T0[v94].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v63, v62, base.I32_wrap_i64(v86), base.I32_wrap_i64(int64(base.Ui64(v86)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v108 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L26:
	;
	if v95 == int32(0) {
		goto L15
	} else {
		goto L27
	}
L27:
	;
	v102 = base.B2i32(int32(0) < v95)
	if int32(0) < v95 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v103 = v83 + int32(1)
	goto L30
L29:
	;
	v103 = v71
	goto L30
L30:
	;
	if int32(0) < v95 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v106 = v69
	goto L33
L32:
	;
	v106 = v83 - int32(1)
	goto L33
L33:
	;
	if v103 <= v106 {
		v69 = v106
		v71 = v103
		goto L24
	} else {
		goto L34
	}
L34:
	;
	goto L25
L35:
	;
	v135 = int32(8953159)
	goto L19
L36:
	;
	goto L37
L37:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 1))))
	if v113 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+v112)), 0, 1))))
	if v117 == int32(0) {
		v135 = v108
		goto L19
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4)))
	if base.Ui32(v120) <= base.Ui32(v112) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L40
L42:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v135 = v131
	goto L19
L43:
	;
	v124 = F__ZN13Binary_string11realloc_rawEm(m, v61, v112+int32(1))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L18
	} else {
		goto L46
	}
L44:
	;
	v127 = v108
	goto L45
L45:
	;
	v129 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v112)), 0, 1))) = uint8(v129)
	goto L42
L46:
	;
	if v124 != 0 {
		goto L42
	} else {
		goto L47
	}
L47:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v127 = v126
	goto L45
L48:
	;
	v161 = int32(1)
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, v161, int32(1292), v17+int32(32))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L18
	} else {
		goto L49
	}
L49:
	;
	goto L14
L50:
	;
	v189 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 1))) = uint8(v189)
	goto L53
L51:
	;
	goto L52
L52:
	;
	{
		m.ExcTag = uint32(v182)
		m.ExcVals[0] = uint64(v183)
		m.ExcPending = 1
	}
	goto L1
L53:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	F_my_free(m, v191)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L1
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	v224 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 1))) = uint8(v224)
	goto L61
L59:
	;
	goto L60
L60:
	;
	if v220 == int32(0) {
		goto L9
	} else {
		goto L66
	}
L61:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	F_my_free(m, v226)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L60
L63:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L1
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	v242 = v211
	goto L12
L67:
	;
	v258, v258__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l2, int32(12), v258, v258__h)
	v281 = v251
	goto L3
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(1)
	goto L67
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(1)
	goto L68
}
func F__ZN15Item_func_truth5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 292, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v5, l1, l2, v8)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			v14 = F__ZN6String6appendEPKcm(m, l1, int32(8919023), int32(4))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 133, 1))))
				if v16 == int32(0) {
					v21 = F__ZN6String6appendEPKcm(m, l1, int32(8917997), int32(4))
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return
					} else {
						v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))))
						if v23 == int32(1) {
							v28 = F__ZN6String6appendEPKcm(m, l1, int32(8616459), int32(4))
							mBase = m.M
							v29 = m.ExcPending
							if v29 != 0 {
								return
							} else {
								return
							}
						} else {
							v32 = F__ZN6String6appendEPKcm(m, l1, int32(8625645), int32(5))
							mBase = m.M
							v33 = m.ExcPending
							if v33 != 0 {
								return
							} else {
								return
							}
						}
					}
				} else {
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))))
					if v23 == int32(1) {
						v28 = F__ZN6String6appendEPKcm(m, l1, int32(8616459), int32(4))
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return
						} else {
							return
						}
					} else {
						v32 = F__ZN6String6appendEPKcm(m, l1, int32(8625645), int32(5))
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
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
func F__ZN15Item_hex_hybrid7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	var v22 int64
	_ = v22
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v31 int64
	_ = v31
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
	var v43 int64
	_ = v43
	var v46 int64
	_ = v46
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v55 int64
	_ = v55
	var v60 int64
	_ = v60
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v4 == int32(0) {
		return int64(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v11 = int32(8)
		if base.Ui32(v11) <= base.Ui32(v4) {
			v14 = v11
		} else {
			v14 = v4
		}
		v15 = v9 + v4 - v14
		v16 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
		if v4 == int32(1) {
			v60 = v16
		} else {
			v19 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
			v22 = v19 | v16<<(uint(int64(8))%64)
			if v4 == int32(2) {
				v60 = v22
			} else {
				v25 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 1))))
				v28 = v25 | v22<<(uint(int64(8))%64)
				if v4 == int32(3) {
					v60 = v28
				} else {
					v31 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 3, 1))))
					v34 = v31 | v28<<(uint(int64(8))%64)
					if v4 == int32(4) {
						v60 = v34
					} else {
						v37 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))))
						v40 = v37 | v34<<(uint(int64(8))%64)
						if v4 == int32(5) {
							v60 = v40
						} else {
							v43 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 5, 1))))
							v46 = v43 | v40<<(uint(int64(8))%64)
							if v4 == int32(6) {
								v60 = v46
							} else {
								v49 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 6, 1))))
								v52 = v49 | v46<<(uint(int64(8))%64)
								if v4 == int32(7) {
									v60 = v52
								} else {
									v55 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 7, 1))))
									v60 = v55 | v52<<(uint(int64(8))%64)
								}
							}
						}
					}
				}
			}
		}
		return v60
	}
}
func F__ZN15Item_name_const4sendEP8ProtocolP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32) int32)(m, v4, l1, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN15Item_name_const8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 332, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32, int32) int32)(m, v6, l1, l2, l3)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v14)
		return v9
	}
}
