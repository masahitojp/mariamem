package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Field_datetime14store_time_decEPK13st_mysql_timej(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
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
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	v8 = m.G0
	v10 = v8 - int32(560)
	m.G0 = v10
	base.MemoryFill(m, v10+int32(40), int32(0), int32(512))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 552, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(16060500)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v20 != 0 {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4)))
		v26 = v21
	} else {
		v22 = m.G1
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(372))), 0, 4)))
		v26 = v25
	}
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1880, 4)))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1884, 1))))
	if v32&int32(4) != 0 {
		v35 = int32(64)
	} else {
		v35 = int32(32)
	}
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 304, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		return int32(0)
	} else {
		v44 = v27&int32(58720256) | v35
		v47 = F__ZN8DatetimeC2EP3THDPiPK13st_mysql_time16date_conv_mode_t(m, v10, v26, v10+int32(556), l1, v44&int32(58720281))
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			return int32(0)
		} else {
			switch int32(base.Ui32(v44)>>(uint(int32(5))%32))&int32(3) - int32(1) {
			case 0:
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
				if v67 != int32(1) {
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v38)<<(uint(int32(3))%32))), 18550368, 4)))
					v76 = base.I32_rem_s(v70, v75)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v70 - v76
				}
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 556, 4)))
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
				if v89 != int32(1) {
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 192, 4)))
					v93 = m.T0[v92].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v94 = m.ExcPending
					if v94 != 0 {
						return int32(0)
					} else {
						v98 = v88 & int32(8)
						if v98 != 0 {
							v99 = int32(1264)
						} else {
							v99 = int32(1265)
						}
						F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, v99, v10+int32(36), int32(8634795))
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return int32(0)
						} else {
							if v98 != 0 {
								v107 = int32(2)
							} else {
								v107 = int32(1)
							}
							v117 = v107
							m.G0 = v10 + int32(560)
							return v117
						}
					}
				} else {
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 584, 4)))
					m.T0[v108].(func(*base.Module, int32, int32))(m, l0, v47)
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						return int32(0)
					} else {
						v114 = F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m, l0, v88, v10+int32(36), int32(8634795))
						mBase = m.M
						v115 = m.ExcPending
						if v115 != 0 {
							return int32(0)
						} else {
							v117 = v114
							m.G0 = v10 + int32(560)
							return v117
						}
					}
				}
			case 1:
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
				if v79 != int32(1) {
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 556, 4)))
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
					if v89 != int32(1) {
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 192, 4)))
						v93 = m.T0[v92].(func(*base.Module, int32) int32)(m, l0)
						mBase = m.M
						v94 = m.ExcPending
						if v94 != 0 {
							return int32(0)
						} else {
							v98 = v88 & int32(8)
							if v98 != 0 {
								v99 = int32(1264)
							} else {
								v99 = int32(1265)
							}
							F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, v99, v10+int32(36), int32(8634795))
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								return int32(0)
							} else {
								if v98 != 0 {
									v107 = int32(2)
								} else {
									v107 = int32(1)
								}
								v117 = v107
								m.G0 = v10 + int32(560)
								return v117
							}
						}
					} else {
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 584, 4)))
						m.T0[v108].(func(*base.Module, int32, int32))(m, l0, v47)
						mBase = m.M
						v110 = m.ExcPending
						if v110 != 0 {
							return int32(0)
						} else {
							v114 = F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m, l0, v88, v10+int32(36), int32(8634795))
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
								return int32(0)
							} else {
								v117 = v114
								m.G0 = v10 + int32(560)
								return v117
							}
						}
					}
				} else {
					F__ZN8Datetime19round_or_invalidateEP3THDjPi(m, v47, v26, v38, v10+int32(556))
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						return int32(0)
					} else {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 556, 4)))
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
						if v89 != int32(1) {
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 192, 4)))
							v93 = m.T0[v92].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return int32(0)
							} else {
								v98 = v88 & int32(8)
								if v98 != 0 {
									v99 = int32(1264)
								} else {
									v99 = int32(1265)
								}
								F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, v99, v10+int32(36), int32(8634795))
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									if v98 != 0 {
										v107 = int32(2)
									} else {
										v107 = int32(1)
									}
									v117 = v107
									m.G0 = v10 + int32(560)
									return v117
								}
							}
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 584, 4)))
							m.T0[v108].(func(*base.Module, int32, int32))(m, l0, v47)
							mBase = m.M
							v110 = m.ExcPending
							if v110 != 0 {
								return int32(0)
							} else {
								v114 = F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m, l0, v88, v10+int32(36), int32(8634795))
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
									return int32(0)
								} else {
									v117 = v114
									m.G0 = v10 + int32(560)
									return v117
								}
							}
						}
					}
				}
			case 2:
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 556, 4)))
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
				if v89 != int32(1) {
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 192, 4)))
					v93 = m.T0[v92].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v94 = m.ExcPending
					if v94 != 0 {
						return int32(0)
					} else {
						v98 = v88 & int32(8)
						if v98 != 0 {
							v99 = int32(1264)
						} else {
							v99 = int32(1265)
						}
						F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, v99, v10+int32(36), int32(8634795))
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return int32(0)
						} else {
							if v98 != 0 {
								v107 = int32(2)
							} else {
								v107 = int32(1)
							}
							v117 = v107
							m.G0 = v10 + int32(560)
							return v117
						}
					}
				} else {
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 584, 4)))
					m.T0[v108].(func(*base.Module, int32, int32))(m, l0, v47)
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						return int32(0)
					} else {
						v114 = F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m, l0, v88, v10+int32(36), int32(8634795))
						mBase = m.M
						v115 = m.ExcPending
						if v115 != 0 {
							return int32(0)
						} else {
							v117 = v114
							m.G0 = v10 + int32(560)
							return v117
						}
					}
				}
			default:
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
				if v55 != int32(1) {
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v38)<<(uint(int32(3))%32))), 18550368, 4)))
					v64 = base.I32_rem_s(v58, v63)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 24, 4))) = v58 - v64
				}
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 556, 4)))
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 32, 4)))
				if v89 != int32(1) {
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 192, 4)))
					v93 = m.T0[v92].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v94 = m.ExcPending
					if v94 != 0 {
						return int32(0)
					} else {
						v98 = v88 & int32(8)
						if v98 != 0 {
							v99 = int32(1264)
						} else {
							v99 = int32(1265)
						}
						F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m, l0, v99, v10+int32(36), int32(8634795))
						mBase = m.M
						v104 = m.ExcPending
						if v104 != 0 {
							return int32(0)
						} else {
							if v98 != 0 {
								v107 = int32(2)
							} else {
								v107 = int32(1)
							}
							v117 = v107
							m.G0 = v10 + int32(560)
							return v117
						}
					}
				} else {
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 584, 4)))
					m.T0[v108].(func(*base.Module, int32, int32))(m, l0, v47)
					mBase = m.M
					v110 = m.ExcPending
					if v110 != 0 {
						return int32(0)
					} else {
						v114 = F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m, l0, v88, v10+int32(36), int32(8634795))
						mBase = m.M
						v115 = m.ExcPending
						if v115 != 0 {
							return int32(0)
						} else {
							v117 = v114
							m.G0 = v10 + int32(560)
							return v117
						}
					}
				}
			}
		}
	}
}
func F__ZN14Field_temporal11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20, v20__h uint64
	_, _ = v20, v20__h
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	v4, v4__h = 0x0, 0x0
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 428, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32, int32) int32)(m, l0, v7+int32(8), int32(0))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = int32(0)
			v20, v20__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(24), v20, v20__h)
			base.Simd_p_v128_store(m, v7, int32(8), v4, v4__h)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 236, 4)))
			v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 64, 4)))
				v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v27)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v31
					v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 1))))
					v39 = v7 + int32(8)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4)))
					switch v41 {
					case 0:
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
						v87 = base.I64_extend_i32_u(v65 + (v66*int32(100) + v69*int32(10000)))
					case 1:
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
						v44 = int32(100)
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
						v47 = int32(10000)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
						v87 = base.I64_extend_i32_u(v42+(v43*v44+v46*v47)) + base.I64_extend_i32_u(v52+(v53*v44+v56*v47))*int64(1000000)
					case 2:
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
						v85 = base.I64_extend_i32_u(v75 + (v76*int32(100) + v79*int32(10000)))
						v87 = v85
					default:
						v85 = int64(0)
						v87 = v85
					}
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
					v94 = F_longlong2decimal(m, v87, l1)
					mBase = m.M
					if v88 != 0 {
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v100 = base.I32_div_s(v96-int32(1), int32(9))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v100<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v88 * int32(1000)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
					} else {
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v35 != int32(0)))
					m.G0 = v7 + int32(48)
					return l1
				}
			}
		} else {
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 1))))
			v39 = v7 + int32(8)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4)))
			switch v41 {
			case 0:
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
				v87 = base.I64_extend_i32_u(v65 + (v66*int32(100) + v69*int32(10000)))
			case 1:
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
				v44 = int32(100)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
				v47 = int32(10000)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
				v87 = base.I64_extend_i32_u(v42+(v43*v44+v46*v47)) + base.I64_extend_i32_u(v52+(v53*v44+v56*v47))*int64(1000000)
			case 2:
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
				v85 = base.I64_extend_i32_u(v75 + (v76*int32(100) + v79*int32(10000)))
				v87 = v85
			default:
				v85 = int64(0)
				v87 = v85
			}
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
			v94 = F_longlong2decimal(m, v87, l1)
			mBase = m.M
			if v88 != 0 {
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v100 = base.I32_div_s(v96-int32(1), int32(9))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v100<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v88 * int32(1000)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(6)
			} else {
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v35 != int32(0)))
			m.G0 = v7 + int32(48)
			return l1
		}
	}
}
func F__ZN14field_longlong3addEv(m *base.Module, l0 int32) {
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
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v62 int64
	_ = v62
	var v67 int32
	_ = v67
	var v73 int64
	_ = v73
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 float64
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int64
	_ = v184
	var v194 float64
	_ = v194
	var v198 float64
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 int64
	_ = v207
	var v208 int64
	_ = v208
	var v211 int64
	_ = v211
	v8 = m.G0
	v10 = v8 - int32(784)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int64)(m, v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v15
		v19 = v10 + int32(16)
		v25 = m.G0
		v27 = v25 - int32(80)
		if int64(0) <= v15 {
			if v15 != int64(0) {
				v44 = v15
				v45 = v19
				v46 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 1))) = uint8(v46)
				v49 = v27 - int32(-64)
				if base.Ui64(int64(2147483648)) <= base.Ui64(v44) {
					v52 = v44
					v55 = v49
					for {
						v60 = v55 - int32(1)
						v62 = base.I64_div_u_s(v52, int64(10))
						v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v52+v62*int64(4294967286)))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v67)
						if base.Ui64(int64(21474836479)) < base.Ui64(v52) {
							v52 = v62
							v55 = v60
							continue
						} else {
							break
						}
						break
					}
					if base.Ui64(v52) < base.Ui64(int64(10)) {
						v104 = v60
					} else {
						v73 = v62
						v76 = v60
						v83 = base.I32_wrap_i64(v73)
						v84 = v76
						for {
							v89 = v84 - int32(1)
							v91 = base.I32_div_u_s(v83, int32(10))
							v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v91*int32(246)+v83)&int32(255))), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v97)
							if base.Ui32(int32(9)) < base.Ui32(v83) {
								v83 = v91
								v84 = v89
								continue
							} else {
								break
							}
							break
						}
						v104 = v89
					}
				} else {
					v73 = v44
					v76 = v49
					v83 = base.I32_wrap_i64(v73)
					v84 = v76
					for {
						v89 = v84 - int32(1)
						v91 = base.I32_div_u_s(v83, int32(10))
						v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v91*int32(246)+v83)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v97)
						if base.Ui32(int32(9)) < base.Ui32(v83) {
							v83 = v91
							v84 = v89
							continue
						} else {
							break
						}
						break
					}
					v104 = v89
				}
				v112 = v45 - int32(1)
				v113 = v104
				for {
					v117 = int32(1)
					v118 = v112 + v117
					v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v119)
					if v119 != 0 {
						v112 = v118
						v113 = v113 + v117
						continue
					} else {
						break
					}
					break
				}
				v125 = v118
			} else {
				v40 = int32(48)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 2))) = uint16(v40)
				v125 = v10 + int32(17)
			}
		} else {
			v32 = int32(45)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v32)
			v44 = int64(0) - v15
			v45 = v10 + int32(17)
			v46 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 1))) = uint8(v46)
			v49 = v27 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v44) {
				v52 = v44
				v55 = v49
				for {
					v60 = v55 - int32(1)
					v62 = base.I64_div_u_s(v52, int64(10))
					v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v52+v62*int64(4294967286)))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v67)
					if base.Ui64(int64(21474836479)) < base.Ui64(v52) {
						v52 = v62
						v55 = v60
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v52) < base.Ui64(int64(10)) {
					v104 = v60
				} else {
					v73 = v62
					v76 = v60
					v83 = base.I32_wrap_i64(v73)
					v84 = v76
					for {
						v89 = v84 - int32(1)
						v91 = base.I32_div_u_s(v83, int32(10))
						v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v91*int32(246)+v83)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v97)
						if base.Ui32(int32(9)) < base.Ui32(v83) {
							v83 = v91
							v84 = v89
							continue
						} else {
							break
						}
						break
					}
					v104 = v89
				}
			} else {
				v73 = v44
				v76 = v49
				v83 = base.I32_wrap_i64(v73)
				v84 = v76
				for {
					v89 = v84 - int32(1)
					v91 = base.I32_div_u_s(v83, int32(10))
					v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v91*int32(246)+v83)&int32(255))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v97)
					if base.Ui32(int32(9)) < base.Ui32(v83) {
						v83 = v91
						v84 = v89
						continue
					} else {
						break
					}
					break
				}
				v104 = v89
			}
			v112 = v45 - int32(1)
			v113 = v104
			for {
				v117 = int32(1)
				v118 = v112 + v117
				v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v119)
				if v119 != 0 {
					v112 = v118
					v113 = v113 + v117
					continue
				} else {
					break
				}
				break
			}
			v125 = v118
		}
		v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
		v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 74, 1))))
		if v131 == int32(1) {
			v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v134 + int32(1)
			m.G0 = v10 + int32(784)
			return
		} else {
			if v15 == int64(0) {
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v140 + int32(1)
			} else {
			}
			v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			if v144 == int32(0) {
				v175 = base.F64_convert_i64_s(v15)
				v178 = v125 - (v10 + int32(16))
				v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
				if v179 == int32(0) {
					v182 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v182)
					v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v184
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v175
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v184
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_mul(v175, v175)
				} else {
					if v15 == int64(0) {
					} else {
						v194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = base.F64_add(v194, v175)
						v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_add(base.F64_mul(v175, v175), v198)
						v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						if base.Ui32(v178) < base.Ui32(v201) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
						} else {
						}
						v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						if base.Ui32(v204) < base.Ui32(v178) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
						} else {
						}
						v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
						v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
						if v207 < v208 {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v207
						} else {
						}
						v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
						if v207 <= v211 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v207
						}
					}
				}
				m.G0 = v10 + int32(784)
				return
			} else {
				v148 = l0 + int32(36)
				v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
				v153 = F_tree_insert(m, v148, v10+int32(8), int32(0), v152)
				mBase = m.M
				v154 = m.ExcPending
				if v154 != 0 {
					return
				} else {
					if v153 != 0 {
						v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4)))
						if v155&int32(2147483647) != int32(1) {
							v175 = base.F64_convert_i64_s(v15)
							v178 = v125 - (v10 + int32(16))
							v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
							if v179 == int32(0) {
								v182 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v182)
								v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v184
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v175
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v184
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_mul(v175, v175)
							} else {
								if v15 == int64(0) {
								} else {
									v194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = base.F64_add(v194, v175)
									v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_add(base.F64_mul(v175, v175), v198)
									v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if base.Ui32(v178) < base.Ui32(v201) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
									} else {
									}
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									if base.Ui32(v204) < base.Ui32(v178) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
									} else {
									}
									v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
									v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
									if v207 < v208 {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v207
									} else {
									}
									v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
									if v207 <= v211 {
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v207
									}
								}
							}
							m.G0 = v10 + int32(784)
							return
						} else {
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v160 + int32(1)
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 108, 4)))
							if base.Ui32(v160) < base.Ui32(v165) {
								v175 = base.F64_convert_i64_s(v15)
								v178 = v125 - (v10 + int32(16))
								v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
								if v179 == int32(0) {
									v182 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v182)
									v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v184
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v175
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v184
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_mul(v175, v175)
								} else {
									if v15 == int64(0) {
									} else {
										v194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = base.F64_add(v194, v175)
										v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_add(base.F64_mul(v175, v175), v198)
										v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										if base.Ui32(v178) < base.Ui32(v201) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
										} else {
										}
										v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										if base.Ui32(v204) < base.Ui32(v178) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
										} else {
										}
										v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
										v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
										if v207 < v208 {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v207
										} else {
										}
										v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
										if v207 <= v211 {
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v207
										}
									}
								}
								m.G0 = v10 + int32(784)
								return
							} else {
								v168 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v168
								v171 = F_delete_tree(m, v148, v168)
								mBase = m.M
								v172 = m.ExcPending
								if v172 != 0 {
									return
								} else {
									v175 = base.F64_convert_i64_s(v15)
									v178 = v125 - (v10 + int32(16))
									v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
									if v179 == int32(0) {
										v182 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v182)
										v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v184
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v175
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v184
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
										*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_mul(v175, v175)
									} else {
										if v15 == int64(0) {
										} else {
											v194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
											*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = base.F64_add(v194, v175)
											v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
											*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_add(base.F64_mul(v175, v175), v198)
											v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											if base.Ui32(v178) < base.Ui32(v201) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
											} else {
											}
											v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											if base.Ui32(v204) < base.Ui32(v178) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
											} else {
											}
											v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
											v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
											if v207 < v208 {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v207
											} else {
											}
											v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
											if v207 <= v211 {
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v207
											}
										}
									}
									m.G0 = v10 + int32(784)
									return
								}
							}
						}
					} else {
						v168 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v168
						v171 = F_delete_tree(m, v148, v168)
						mBase = m.M
						v172 = m.ExcPending
						if v172 != 0 {
							return
						} else {
							v175 = base.F64_convert_i64_s(v15)
							v178 = v125 - (v10 + int32(16))
							v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
							if v179 == int32(0) {
								v182 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v182)
								v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v184
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v175
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v184
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_mul(v175, v175)
							} else {
								if v15 == int64(0) {
								} else {
									v194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = base.F64_add(v194, v175)
									v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8))) = base.F64_add(base.F64_mul(v175, v175), v198)
									v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if base.Ui32(v178) < base.Ui32(v201) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v178
									} else {
									}
									v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									if base.Ui32(v204) < base.Ui32(v178) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v178
									} else {
									}
									v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
									v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
									if v207 < v208 {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v207
									} else {
									}
									v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8)))
									if v207 <= v211 {
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v207
									}
								}
							}
							m.G0 = v10 + int32(784)
							return
						}
					}
				}
			}
		}
	}
}
