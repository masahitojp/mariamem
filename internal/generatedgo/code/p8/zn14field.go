package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Field_longlong5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v5 float64
	_ = v5
	var v6 int32
	_ = v6
	var v17 int64
	_ = v17
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	v5 = base.F64_nearest(l1)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
	if v6 == int32(1) {
		if base.F64_lt(v5, float64(0)) != 0 {
			v29 = int64(0)
			F__ZNK5Field11set_warningEji(m, l0, int32(1264))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v36 = v29
				v37 = int32(1)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = v36
				return v37
			}
		} else {
			if base.F64_ge(v5, float64(1.8446744073709552e+19)) != 0 {
				v29 = int64(-1)
				F__ZNK5Field11set_warningEji(m, l0, int32(1264))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v36 = v29
					v37 = int32(1)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = v36
					return v37
				}
			} else {
				v28 = base.I64_trunc_sat_f64_u(v5)
				v36 = v28
				v37 = int32(0)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = v36
				return v37
			}
		}
	} else {
		if base.F64_le(v5, float64(-9.223372036854776e+18)) != 0 {
			v17 = int64(-9223372036854775807 - 1)
			if base.F64_lt(v5, float64(-9.223372036854776e+18)) != 0 {
				v29 = v17
				F__ZNK5Field11set_warningEji(m, l0, int32(1264))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v36 = v29
					v37 = int32(1)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = v36
					return v37
				}
			} else {
				v28 = v17
				v36 = v28
				v37 = int32(0)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = v36
				return v37
			}
		} else {
			if base.F64_ge(v5, float64(9.223372036854776e+18)) == int32(0) {
				v28 = base.I64_trunc_sat_f64_s(v5)
				v36 = v28
				v37 = int32(0)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = v36
				return v37
			} else {
				v25 = int64(9223372036854775807)
				if base.F64_gt(v5, float64(9.223372036854776e+18)) != 0 {
					v29 = v25
					F__ZNK5Field11set_warningEji(m, l0, int32(1264))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						v36 = v29
						v37 = int32(1)
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = v36
						return v37
					}
				} else {
					v28 = v25
					v36 = v28
					v37 = int32(0)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = v36
					return v37
				}
			}
		}
	}
}
func F__ZN14field_longlong12collect_enumEv(m *base.Module, l0 int32) int32 {
	return int32(11278)
}
func F__ZN14field_longlong12get_opt_typeEP6Stringy(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v14 int64
	_ = v14
	var v19 int64
	_ = v19
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v30 int64
	_ = v30
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v41 int64
	_ = v41
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	var v52 int64
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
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
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	v7 = m.G0
	v9 = v7 - int32(784)
	m.G0 = v9
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
	if int64(-128) <= v11 {
		v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
		if int64(0) <= v11 {
			v19 = int64(255)
		} else {
			v19 = int64(127)
		}
		if v19 < v14 {
			v25 = v14
			if int64(0) <= v11 {
				v30 = int64(65535)
			} else {
				v30 = int64(32767)
			}
			if v30 < v25 {
				v36 = v25
				if int64(0) <= v11 {
					v41 = int64(16777215)
				} else {
					v41 = int64(8388607)
				}
				if v41 < v36 {
					v47 = v36
					if int64(0) <= v11 {
						v52 = int64(4294967295)
					} else {
						v52 = int64(2147483647)
					}
					if base.Ui64(v52) < base.Ui64(v47) {
						v58 = int32(8883133)
					} else {
						v58 = int32(8883136)
					}
				} else {
					v58 = int32(8883106)
				}
			} else {
				v58 = int32(8883120)
			}
		} else {
			v58 = int32(8883094)
		}
	} else {
		if base.Ui64(v11) < base.Ui64(int64(-32768)) {
			if base.Ui64(v11) < base.Ui64(int64(-8388608)) {
				if base.Ui64(v11) < base.Ui64(int64(-2147483648)) {
					v58 = int32(8883133)
				} else {
					v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
					v47 = v46
					if int64(0) <= v11 {
						v52 = int64(4294967295)
					} else {
						v52 = int64(2147483647)
					}
					if base.Ui64(v52) < base.Ui64(v47) {
						v58 = int32(8883133)
					} else {
						v58 = int32(8883136)
					}
				}
			} else {
				v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
				v36 = v35
				if int64(0) <= v11 {
					v41 = int64(16777215)
				} else {
					v41 = int64(8388607)
				}
				if v41 < v36 {
					v47 = v36
					if int64(0) <= v11 {
						v52 = int64(4294967295)
					} else {
						v52 = int64(2147483647)
					}
					if base.Ui64(v52) < base.Ui64(v47) {
						v58 = int32(8883133)
					} else {
						v58 = int32(8883136)
					}
				} else {
					v58 = int32(8883106)
				}
			}
		} else {
			v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
			v25 = v24
			if int64(0) <= v11 {
				v30 = int64(65535)
			} else {
				v30 = int64(32767)
			}
			if v30 < v25 {
				v36 = v25
				if int64(0) <= v11 {
					v41 = int64(16777215)
				} else {
					v41 = int64(8388607)
				}
				if v41 < v36 {
					v47 = v36
					if int64(0) <= v11 {
						v52 = int64(4294967295)
					} else {
						v52 = int64(2147483647)
					}
					if base.Ui64(v52) < base.Ui64(v47) {
						v58 = int32(8883133)
					} else {
						v58 = int32(8883136)
					}
				} else {
					v58 = int32(8883106)
				}
			} else {
				v58 = int32(8883120)
			}
		}
	}
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v59
	v64 = F_snprintf(m, v9+int32(16), int32(766), v58, v9)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		return
	} else {
		v67 = v9 + int32(16)
		v70 = F_strlen(m, v67)
		mBase = m.M
		v71 = F__ZN6String6appendEPKcm(m, l1, v67, v70)
		mBase = m.M
		v72 = m.ExcPending
		if v72 != 0 {
			return
		} else {
			v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
			if int64(0) <= v73 {
				v78 = F__ZN6String6appendEPKcm(m, l1, int32(8793391), int32(9))
				mBase = m.M
				v79 = m.ExcPending
				if v79 != 0 {
					return
				} else {
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 112, 4)))
					v83 = m.T0[v82].(func(*base.Module, int32) int32)(m, v80)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return
					} else {
						if v83 != 0 {
							m.G0 = v9 + int32(784)
							return
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							if v85 == int32(1) {
								m.G0 = v9 + int32(784)
								return
							} else {
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 152, 4)))
								v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 138, 1))))
								if v90 != int32(1) {
									m.G0 = v9 + int32(784)
									return
								} else {
									v95 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return
									} else {
										m.G0 = v9 + int32(784)
										return
									}
								}
							}
						}
					}
				}
			} else {
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 112, 4)))
				v83 = m.T0[v82].(func(*base.Module, int32) int32)(m, v80)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					return
				} else {
					if v83 != 0 {
						m.G0 = v9 + int32(784)
						return
					} else {
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						if v85 == int32(1) {
							m.G0 = v9 + int32(784)
							return
						} else {
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 152, 4)))
							v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 138, 1))))
							if v90 != int32(1) {
								m.G0 = v9 + int32(784)
								return
							} else {
								v95 = F__ZN6String6appendEPKcm(m, l1, int32(8761288), int32(9))
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return
								} else {
									m.G0 = v9 + int32(784)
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
