package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL14check_not_nullP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v4 == int32(0) {
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 348, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v4)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return v11
		}
	}
}
func F__ZL14discover_tableP10handlertonP3THDP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int64
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 356, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(-48))), 0, 4))) = v7 + int32(-40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(-44))), 0, 4))) = v7 + int32(-12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v7 + int32(-24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v7 + int32(-4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v7 + int32(-32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v7 + int32(-8)
	v44 = F_sscanf(m, v12, int32(8570516), v9)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		return int32(0)
	} else {
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
		if v48 == int32(0) {
			v76 = int32(155)
			m.G0 = v9 - int32(-64)
			return v76
		} else {
			v51 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 1))))
			if base.Ui32(int32(9)) < base.Ui32(v51-int32(48)) {
				v76 = int32(155)
				m.G0 = v9 - int32(-64)
				return v76
			} else {
				v57 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v48)), 0, 1))))
				if base.Ui32(v57-int32(48)) < base.Ui32(int32(10)) {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
					if v63 == v11 {
						v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8)))
						if v69 == int64(0) {
							v76 = int32(140)
							m.G0 = v9 - int32(-64)
							return v76
						} else {
							v74 = F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm(m, l2, l1, int32(8864493), int32(50))
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return int32(0)
							} else {
								v76 = v74
								m.G0 = v9 - int32(-64)
								return v76
							}
						}
					} else {
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 4)))
						if v65 == v11 {
							v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8)))
							if v69 == int64(0) {
								v76 = int32(140)
								m.G0 = v9 - int32(-64)
								return v76
							} else {
								v74 = F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm(m, l2, l1, int32(8864493), int32(50))
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									v76 = v74
									m.G0 = v9 - int32(-64)
									return v76
								}
							}
						} else {
							v76 = int32(155)
							m.G0 = v9 - int32(-64)
							return v76
						}
					}
				} else {
					v76 = int32(155)
					m.G0 = v9 - int32(-64)
					return v76
				}
			}
		}
	}
}
func F__ZL14init_crypt_keyP12crypt_info_tb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	v7 = m.G0
	v9 = v7 - int32(208)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(32)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749908, 0, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32, int32, int32) int32)(m, int32(1), v14, v9+int32(160), v9+int32(156))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = v21
		v27 = l0 + int32(4)
		if v21 != 0 {
			v29 = v9 + int32(12)
			base.MemoryFill(m, v29, int32(0), int32(140))
			v35 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v29)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 204, 4))) = int32(8919555)
				v41 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v35, v9+int32(204))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					v62 = int32(m.ExcTag)
					v63 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZN2ib5errorD2Ev(m, v35)
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
					} else {
						{
							m.ExcTag = uint32(v62)
							m.ExcVals[0] = uint64(v63)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v43 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v41, v27)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						v62 = int32(m.ExcTag)
						v63 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZN2ib5errorD2Ev(m, v35)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
						} else {
							{
								m.ExcTag = uint32(v62)
								m.ExcVals[0] = uint64(v63)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 204, 4))) = int32(8896003)
						v49 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v43, v9+int32(204))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							v62 = int32(m.ExcTag)
							v63 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZN2ib5errorD2Ev(m, v35)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
							} else {
								{
									m.ExcTag = uint32(v62)
									m.ExcVals[0] = uint64(v63)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v53 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v49, v9+int32(152))
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								v62 = int32(m.ExcTag)
								v63 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZN2ib5errorD2Ev(m, v35)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
								} else {
									{
										m.ExcTag = uint32(v62)
										m.ExcVals[0] = uint64(v63)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 204, 4))) = int32(8851594)
								v59 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v53, v9+int32(204))
								mBase = m.M
								v60 = m.ExcPending
								if v60 != 0 {
									v62 = int32(m.ExcTag)
									v63 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F__ZN2ib5errorD2Ev(m, v35)
									mBase = m.M
									v67 = m.ExcPending
									if v67 != 0 {
									} else {
										{
											m.ExcTag = uint32(v62)
											m.ExcVals[0] = uint64(v63)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									F__ZN2ib5errorD2Ev(m, v35)
									mBase = m.M
									v150 = m.ExcPending
									if v150 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(-1)
										v154 = int32(0)
										m.G0 = v9 + int32(208)
										return v154
									}
								}
							}
						}
					}
				}
			}
		} else {
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4)))
			if l1 == int32(0) {
				v84 = v69
			} else {
				if base.Ui32(int32(31)) < base.Ui32(v69) {
					v84 = v69
				} else {
					v74 = int32(32)
					v76 = v74 - v69
					if v76 != 0 {
						base.MemoryFill(m, v9+int32(160)+v69, int32(0), v76)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 4))) = int32(32)
					v84 = v74
				}
			}
			v86 = int32(0)
			v99 = F_my_aes_crypt(m, v86, int32(3), l0+int32(8), int32(16), l0+int32(24), v9+int32(152), v9+int32(160), v84, v86, v86)
			mBase = m.M
			v100 = m.ExcPending
			if v100 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v99
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4)))
				v107 = base.B2i32(v99 == int32(0)) & base.B2i32(v104 == int32(16))
				if v107 != 0 {
					v154 = v107
					m.G0 = v9 + int32(208)
					return v154
				} else {
					v109 = v9 + int32(12)
					base.MemoryFill(m, v109, int32(0), int32(140))
					v115 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v109)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 204, 4))) = int32(8926548)
						v121 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v115, v9+int32(204))
						mBase = m.M
						v122 = m.ExcPending
						if v122 != 0 {
							v138 = int32(m.ExcTag)
							v139 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZN2ib5errorD2Ev(m, v115)
							mBase = m.M
							v143 = m.ExcPending
							if v143 != 0 {
							} else {
								{
									m.ExcTag = uint32(v138)
									m.ExcVals[0] = uint64(v139)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v125 = F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m, v121, v9+int32(8))
							mBase = m.M
							v126 = m.ExcPending
							if v126 != 0 {
								v138 = int32(m.ExcTag)
								v139 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZN2ib5errorD2Ev(m, v115)
								mBase = m.M
								v143 = m.ExcPending
								if v143 != 0 {
								} else {
									{
										m.ExcTag = uint32(v138)
										m.ExcVals[0] = uint64(v139)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 204, 4))) = int32(8926591)
								v131 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v125, v9+int32(204))
								mBase = m.M
								v132 = m.ExcPending
								if v132 != 0 {
									v138 = int32(m.ExcTag)
									v139 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F__ZN2ib5errorD2Ev(m, v115)
									mBase = m.M
									v143 = m.ExcPending
									if v143 != 0 {
									} else {
										{
											m.ExcTag = uint32(v138)
											m.ExcVals[0] = uint64(v139)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v135 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v131, v9+int32(152))
									mBase = m.M
									v136 = m.ExcPending
									if v136 != 0 {
										v138 = int32(m.ExcTag)
										v139 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										F__ZN2ib5errorD2Ev(m, v115)
										mBase = m.M
										v143 = m.ExcPending
										if v143 != 0 {
										} else {
											{
												m.ExcTag = uint32(v138)
												m.ExcVals[0] = uint64(v139)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										F__ZN2ib5errorD2Ev(m, v115)
										mBase = m.M
										v146 = m.ExcPending
										if v146 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(-1)
											v154 = v107
											m.G0 = v9 + int32(208)
											return v154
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
func F__ZL14tina_init_funcPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v23 int64
	_ = v23
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748224, 0, 4))) = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	v14 = v12 + int32(16)
	v15 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v15
	v18 = v12 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v15
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748200, 0, 8))) = v23
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748208, 0, 8))) = v27
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748216, 0, 8))) = v31
	v36 = int32(0)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v47 = F_my_hash_init2(m, v36, int32(27748228), v36, v40, int32(32), v36, v36, int32(12920), v36, v36)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(12921)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(17)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(18760848)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(388)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(18760608)
		return int32(0)
	}
}
func F__ZL14unclear_tablesP4JOINPy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int64
	_ = v42
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v7 != 0 {
		v10 = v7
		v11 = int64(0)
		v12 = int32(0)
		for {
			if base.I32_wrap_i64(int64(base.Ui64(l1)>>(uint(v11)%64))&int64(1)) != 0 {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v12)), 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 576, 4)))
				if v22 == int32(0) {
				} else {
					if v22 == int32(0) {
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 188, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4)))
						base.MemoryCopy(m, v27, v28, v22)
					}
				}
				v30 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 506, 1))) = uint8(v30)
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 472, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 472, 4))) = v32 & int32(-33)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				v37 = v36
			} else {
				v37 = v10
			}
			v42 = v11 + int64(1)
			if base.Ui64(v42) < base.Ui64(base.I64_extend_i32_u(v37)) {
				v10 = v37
				v11 = v42
				v12 = v12 + int32(4)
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
