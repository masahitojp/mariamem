package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZZN18Rows_event_factory3getI20Write_rows_log_eventEES_vENUlP3THDP5TABLEybE_8__invokeES3_S5_yb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	v7 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470960, 0, 4)))
	v12 = F_my_malloc(m, int32(200), int32(24))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		v20 = int32(0)
		v21 = int32(m.ExcTag)
		v22 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		F_my_free(m, v20)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			{
				m.ExcTag = uint32(v21)
				m.ExcVals[0] = uint64(v22)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
		v16 = F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type(m, v12, l0, l1, l2, v14, l3, int32(23))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			v20 = v12
			v21 = int32(m.ExcTag)
			v22 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			F_my_free(m, v20)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v21)
					m.ExcVals[0] = uint64(v22)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16752536)
			return v16
		}
	}
}
func F__ZZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsEENKUlS4_E_clES4_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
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
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v13 = v11 + int32(1)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v14) < base.Ui32(v13) {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		m.T0[v16].(func(*base.Module, int32, int32))(m, l1, v13)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v24 = v21
			v25 = v21 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v25
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v29 = int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v24)), 0, 1))) = uint8(v29)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v33 = v31 + int32(1)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if base.Ui32(v34) < base.Ui32(v33) {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				m.T0[v36].(func(*base.Module, int32, int32))(m, l1, v33)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v42 = v39
					v43 = v39 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v43
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v47 = int32(120)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v42)), 0, 1))) = uint8(v47)
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v52 = v50 + v51
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if base.Ui32(v53) < base.Ui32(v52) {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						m.T0[v55].(func(*base.Module, int32, int32))(m, l1, v52)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return int32(0)
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v59 = v58 + v51
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							if base.Ui32(v60) < base.Ui32(v59) {
								v88 = v51 + v9
								v91 = v88 - int32(1)
								v93 = v49
								for {
									v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15))), 8609820, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v99)
									v104 = int32(base.Ui32(v93) >> (uint(int32(4)) % 32))
									if v104 != 0 {
										v91 = v91 - int32(1)
										v93 = v104
										continue
									} else {
										break
									}
									break
								}
								v105 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v9, v88, l1)
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									v108 = v105
									m.G0 = v9 + int32(32)
									return v108
								}
							} else {
								v62 = v59
								v63 = v58
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v62
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v65 == int32(0) {
									v88 = v51 + v9
									v91 = v88 - int32(1)
									v93 = v49
									for {
										v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15))), 8609820, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v99)
										v104 = int32(base.Ui32(v93) >> (uint(int32(4)) % 32))
										if v104 != 0 {
											v91 = v91 - int32(1)
											v93 = v104
											continue
										} else {
											break
										}
										break
									}
									v105 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v9, v88, l1)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										v108 = v105
										m.G0 = v9 + int32(32)
										return v108
									}
								} else {
									v72 = v51 + v63 + v65 - int32(1)
									v74 = v49
									for {
										v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74&int32(15))), 8609820, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
										v85 = int32(base.Ui32(v74) >> (uint(int32(4)) % 32))
										if v85 != 0 {
											v72 = v72 - int32(1)
											v74 = v85
											continue
										} else {
											break
										}
										break
									}
									v108 = l1
									m.G0 = v9 + int32(32)
									return v108
								}
							}
						}
					} else {
						v62 = v52
						v63 = v50
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v62
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v65 == int32(0) {
							v88 = v51 + v9
							v91 = v88 - int32(1)
							v93 = v49
							for {
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15))), 8609820, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v99)
								v104 = int32(base.Ui32(v93) >> (uint(int32(4)) % 32))
								if v104 != 0 {
									v91 = v91 - int32(1)
									v93 = v104
									continue
								} else {
									break
								}
								break
							}
							v105 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v9, v88, l1)
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return int32(0)
							} else {
								v108 = v105
								m.G0 = v9 + int32(32)
								return v108
							}
						} else {
							v72 = v51 + v63 + v65 - int32(1)
							v74 = v49
							for {
								v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74&int32(15))), 8609820, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
								v85 = int32(base.Ui32(v74) >> (uint(int32(4)) % 32))
								if v85 != 0 {
									v72 = v72 - int32(1)
									v74 = v85
									continue
								} else {
									break
								}
								break
							}
							v108 = l1
							m.G0 = v9 + int32(32)
							return v108
						}
					}
				}
			} else {
				v42 = v31
				v43 = v33
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v43
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v47 = int32(120)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v42)), 0, 1))) = uint8(v47)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v52 = v50 + v51
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if base.Ui32(v53) < base.Ui32(v52) {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					m.T0[v55].(func(*base.Module, int32, int32))(m, l1, v52)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v59 = v58 + v51
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if base.Ui32(v60) < base.Ui32(v59) {
							v88 = v51 + v9
							v91 = v88 - int32(1)
							v93 = v49
							for {
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15))), 8609820, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v99)
								v104 = int32(base.Ui32(v93) >> (uint(int32(4)) % 32))
								if v104 != 0 {
									v91 = v91 - int32(1)
									v93 = v104
									continue
								} else {
									break
								}
								break
							}
							v105 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v9, v88, l1)
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return int32(0)
							} else {
								v108 = v105
								m.G0 = v9 + int32(32)
								return v108
							}
						} else {
							v62 = v59
							v63 = v58
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v62
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v65 == int32(0) {
								v88 = v51 + v9
								v91 = v88 - int32(1)
								v93 = v49
								for {
									v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15))), 8609820, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v99)
									v104 = int32(base.Ui32(v93) >> (uint(int32(4)) % 32))
									if v104 != 0 {
										v91 = v91 - int32(1)
										v93 = v104
										continue
									} else {
										break
									}
									break
								}
								v105 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v9, v88, l1)
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									v108 = v105
									m.G0 = v9 + int32(32)
									return v108
								}
							} else {
								v72 = v51 + v63 + v65 - int32(1)
								v74 = v49
								for {
									v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74&int32(15))), 8609820, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
									v85 = int32(base.Ui32(v74) >> (uint(int32(4)) % 32))
									if v85 != 0 {
										v72 = v72 - int32(1)
										v74 = v85
										continue
									} else {
										break
									}
									break
								}
								v108 = l1
								m.G0 = v9 + int32(32)
								return v108
							}
						}
					}
				} else {
					v62 = v52
					v63 = v50
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v62
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v65 == int32(0) {
						v88 = v51 + v9
						v91 = v88 - int32(1)
						v93 = v49
						for {
							v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15))), 8609820, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v99)
							v104 = int32(base.Ui32(v93) >> (uint(int32(4)) % 32))
							if v104 != 0 {
								v91 = v91 - int32(1)
								v93 = v104
								continue
							} else {
								break
							}
							break
						}
						v105 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v9, v88, l1)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							v108 = v105
							m.G0 = v9 + int32(32)
							return v108
						}
					} else {
						v72 = v51 + v63 + v65 - int32(1)
						v74 = v49
						for {
							v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74&int32(15))), 8609820, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
							v85 = int32(base.Ui32(v74) >> (uint(int32(4)) % 32))
							if v85 != 0 {
								v72 = v72 - int32(1)
								v74 = v85
								continue
							} else {
								break
							}
							break
						}
						v108 = l1
						m.G0 = v9 + int32(32)
						return v108
					}
				}
			}
		}
	} else {
		v24 = v11
		v25 = v13
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v25
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v29 = int32(48)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v24)), 0, 1))) = uint8(v29)
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v33 = v31 + int32(1)
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if base.Ui32(v34) < base.Ui32(v33) {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			m.T0[v36].(func(*base.Module, int32, int32))(m, l1, v33)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v42 = v39
				v43 = v39 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v43
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v47 = int32(120)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v42)), 0, 1))) = uint8(v47)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v52 = v50 + v51
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if base.Ui32(v53) < base.Ui32(v52) {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					m.T0[v55].(func(*base.Module, int32, int32))(m, l1, v52)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v59 = v58 + v51
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if base.Ui32(v60) < base.Ui32(v59) {
							v88 = v51 + v9
							v91 = v88 - int32(1)
							v93 = v49
							for {
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15))), 8609820, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v99)
								v104 = int32(base.Ui32(v93) >> (uint(int32(4)) % 32))
								if v104 != 0 {
									v91 = v91 - int32(1)
									v93 = v104
									continue
								} else {
									break
								}
								break
							}
							v105 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v9, v88, l1)
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return int32(0)
							} else {
								v108 = v105
								m.G0 = v9 + int32(32)
								return v108
							}
						} else {
							v62 = v59
							v63 = v58
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v62
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v65 == int32(0) {
								v88 = v51 + v9
								v91 = v88 - int32(1)
								v93 = v49
								for {
									v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15))), 8609820, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v99)
									v104 = int32(base.Ui32(v93) >> (uint(int32(4)) % 32))
									if v104 != 0 {
										v91 = v91 - int32(1)
										v93 = v104
										continue
									} else {
										break
									}
									break
								}
								v105 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v9, v88, l1)
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									v108 = v105
									m.G0 = v9 + int32(32)
									return v108
								}
							} else {
								v72 = v51 + v63 + v65 - int32(1)
								v74 = v49
								for {
									v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74&int32(15))), 8609820, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
									v85 = int32(base.Ui32(v74) >> (uint(int32(4)) % 32))
									if v85 != 0 {
										v72 = v72 - int32(1)
										v74 = v85
										continue
									} else {
										break
									}
									break
								}
								v108 = l1
								m.G0 = v9 + int32(32)
								return v108
							}
						}
					}
				} else {
					v62 = v52
					v63 = v50
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v62
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v65 == int32(0) {
						v88 = v51 + v9
						v91 = v88 - int32(1)
						v93 = v49
						for {
							v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15))), 8609820, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v99)
							v104 = int32(base.Ui32(v93) >> (uint(int32(4)) % 32))
							if v104 != 0 {
								v91 = v91 - int32(1)
								v93 = v104
								continue
							} else {
								break
							}
							break
						}
						v105 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v9, v88, l1)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							v108 = v105
							m.G0 = v9 + int32(32)
							return v108
						}
					} else {
						v72 = v51 + v63 + v65 - int32(1)
						v74 = v49
						for {
							v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74&int32(15))), 8609820, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
							v85 = int32(base.Ui32(v74) >> (uint(int32(4)) % 32))
							if v85 != 0 {
								v72 = v72 - int32(1)
								v74 = v85
								continue
							} else {
								break
							}
							break
						}
						v108 = l1
						m.G0 = v9 + int32(32)
						return v108
					}
				}
			}
		} else {
			v42 = v31
			v43 = v33
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v43
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v47 = int32(120)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v42)), 0, 1))) = uint8(v47)
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v52 = v50 + v51
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if base.Ui32(v53) < base.Ui32(v52) {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
				m.T0[v55].(func(*base.Module, int32, int32))(m, l1, v52)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return int32(0)
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v59 = v58 + v51
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if base.Ui32(v60) < base.Ui32(v59) {
						v88 = v51 + v9
						v91 = v88 - int32(1)
						v93 = v49
						for {
							v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15))), 8609820, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v99)
							v104 = int32(base.Ui32(v93) >> (uint(int32(4)) % 32))
							if v104 != 0 {
								v91 = v91 - int32(1)
								v93 = v104
								continue
							} else {
								break
							}
							break
						}
						v105 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v9, v88, l1)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							v108 = v105
							m.G0 = v9 + int32(32)
							return v108
						}
					} else {
						v62 = v59
						v63 = v58
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v62
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						if v65 == int32(0) {
							v88 = v51 + v9
							v91 = v88 - int32(1)
							v93 = v49
							for {
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15))), 8609820, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v99)
								v104 = int32(base.Ui32(v93) >> (uint(int32(4)) % 32))
								if v104 != 0 {
									v91 = v91 - int32(1)
									v93 = v104
									continue
								} else {
									break
								}
								break
							}
							v105 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v9, v88, l1)
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return int32(0)
							} else {
								v108 = v105
								m.G0 = v9 + int32(32)
								return v108
							}
						} else {
							v72 = v51 + v63 + v65 - int32(1)
							v74 = v49
							for {
								v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74&int32(15))), 8609820, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
								v85 = int32(base.Ui32(v74) >> (uint(int32(4)) % 32))
								if v85 != 0 {
									v72 = v72 - int32(1)
									v74 = v85
									continue
								} else {
									break
								}
								break
							}
							v108 = l1
							m.G0 = v9 + int32(32)
							return v108
						}
					}
				}
			} else {
				v62 = v52
				v63 = v50
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v62
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if v65 == int32(0) {
					v88 = v51 + v9
					v91 = v88 - int32(1)
					v93 = v49
					for {
						v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15))), 8609820, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v99)
						v104 = int32(base.Ui32(v93) >> (uint(int32(4)) % 32))
						if v104 != 0 {
							v91 = v91 - int32(1)
							v93 = v104
							continue
						} else {
							break
						}
						break
					}
					v105 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v9, v88, l1)
					mBase = m.M
					v106 = m.ExcPending
					if v106 != 0 {
						return int32(0)
					} else {
						v108 = v105
						m.G0 = v9 + int32(32)
						return v108
					}
				} else {
					v72 = v51 + v63 + v65 - int32(1)
					v74 = v49
					for {
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74&int32(15))), 8609820, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
						v85 = int32(base.Ui32(v74) >> (uint(int32(4)) % 32))
						if v85 != 0 {
							v72 = v72 - int32(1)
							v74 = v85
							continue
						} else {
							break
						}
						break
					}
					v108 = l1
					m.G0 = v9 + int32(32)
					return v108
				}
			}
		}
	}
}
func F__ZZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEEENKUlvE_clEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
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
	var v21 int32
	_ = v21
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v144 int64
	_ = v144
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int64
	_ = v192
	var v196 int32
	_ = v196
	var v206 int32
	_ = v206
	var v207 int64
	_ = v207
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = F_my_thread_init(m)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if v14 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v21 = v13 + int32(48)
	goto L6
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8449692)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v281 = F_fprintf(m, v279, int32(8933561), v11)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L1
	} else {
		goto L68
	}
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = int64(0)
	v32 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))) = uint8(v32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v21
	goto L10
L7:
	;
	v238 = int32(0)
	v240 = m.G1
	v242 = v240 + int32(368)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = v238
	if v243 == v238 {
		goto L62
	} else {
		goto L63
	}
L8:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	if v224 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L9:
	;
	F__ZNSt3__25mutex6unlockEv(m, v172)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L1
	} else {
		goto L54
	}
L10:
	;
	F__ZNSt3__25mutex4lockEv(m, v21)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v206 = int32(m.ExcTag)
	v207 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v11+int32(24))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L1
	} else {
		goto L53
	}
L13:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 534, 1))))
	if v37 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 1))))
	if v162 == int32(1) {
		goto L41
	} else {
		goto L42
	}
L15:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 508, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 520, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(base.Ui32(v76)>>(uint(int32(7))%32))&int32(33554428))), 0, 4)))
	v87 = v82 + v76&int32(511)<<(uint(int32(3))%32)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	if v89 != 0 {
		goto L25
	} else {
		goto L26
	}
L16:
	;
	goto L19
L17:
	;
	goto L18
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 524, 4)))
	if v64 != 0 {
		goto L15
	} else {
		goto L24
	}
L19:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 524, 4)))
	if v48 != 0 {
		goto L15
	} else {
		goto L21
	}
L20:
	;
	goto L18
L21:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, v13+int32(168), v11+int32(16))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L12
	} else {
		goto L22
	}
L22:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 534, 1))))
	if v53 != int32(1) {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	goto L20
L24:
	;
	v155 = int32(2)
	v157 = int32(0)
	goto L14
L25:
	;
	v92 = base.AtomicRmwAdd32(m, v89, int32(4), int32(1))
	goto L27
L26:
	;
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v88
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 508, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 520, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+int32(base.Ui32(v96)>>(uint(int32(7))%32))&int32(33554428))), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v96&int32(511)<<(uint(int32(3))%32))), 4, 4)))
	if v108 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 524, 4)))
	v121 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 524, 4))) = v120 - v121
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 520, 4)))
	v127 = v125 + v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 520, 4))) = v127
	v129 = int32(0)
	if base.Ui32(v127) < base.Ui32(int32(1024)) {
		v155 = v129
		v157 = v121
		goto L14
	} else {
		goto L36
	}
L29:
	;
	v113 = base.AtomicRmwAdd32(m, v108, int32(4), int32(-1))
	if v113 != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	goto L31
L31:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4)))
	m.T0[v115].(func(*base.Module, int32))(m, v108)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v108)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L12
	} else {
		goto L35
	}
L33:
	;
	goto L12
L34:
	;
	goto L32
L35:
	;
	goto L28
L36:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 508, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	if v133 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 508, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 508, 4))) = v146 + int32(4)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 520, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 520, 4))) = v150 - int32(512)
	v155 = v129
	v157 = v121
	goto L14
L38:
	;
	F_dlfree(m, v133)
	mBase = m.M
	goto L37
L39:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v137 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v141 = F_malloc_usable_size(m, v133)
	mBase = m.M
	v144 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v141))
	goto L38
L41:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v165)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L12
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	if v157 == int32(0) {
		v220 = v155
		goto L8
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	v172 = v170 + int32(40)
	F__ZNSt3__25mutex4lockEv(m, v172)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L12
	} else {
		goto L46
	}
L46:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 228, 4)))
	if v175 == int32(0) {
		goto L9
	} else {
		goto L47
	}
L47:
	;
	goto L48
L48:
	;
	v179 = v175 + int32(5244)
	v180 = F___pthread_mutex_lock(m, v179)
	mBase = m.M
	v182 = v175 + int32(5216)
	v183 = F___pthread_mutex_lock(m, v182)
	mBase = m.M
	v185 = int32(0)
	F__ZN3THD14awake_no_mutexE12killed_stateiPKc(m, v175, int32(12), v185, v185)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L11
L50:
	;
	v191 = int32(m.ExcTag)
	v192 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	F__ZNSt3__25mutex6unlockEv(m, v172)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L12
	} else {
		goto L52
	}
L51:
	;
	v189 = F___pthread_mutex_unlock(m, v182)
	mBase = m.M
	v190 = F___pthread_mutex_unlock(m, v179)
	mBase = m.M
	goto L49
L52:
	;
	{
		m.ExcTag = uint32(v191)
		m.ExcVals[0] = uint64(v192)
		m.ExcPending = 1
	}
	goto L12
L53:
	;
	{
		m.ExcTag = uint32(v206)
		m.ExcVals[0] = uint64(v207)
		m.ExcPending = 1
	}
	goto L1
L54:
	;
	v220 = int32(0)
	goto L8
L55:
	;
	if v220 == int32(0) {
		goto L6
	} else {
		goto L60
	}
L56:
	;
	v229 = base.AtomicRmwAdd32(m, v224, int32(4), int32(-1))
	if v229 != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 8, 4)))
	m.T0[v231].(func(*base.Module, int32))(m, v224)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L1
	} else {
		goto L58
	}
L58:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v224)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L1
	} else {
		goto L59
	}
L59:
	;
	goto L55
L60:
	;
	goto L7
L61:
	;
	m.G0 = v11 + int32(32)
	return
L62:
	;
	goto L61
L63:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 144, 1))))
	if v248 == int32(0) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v253 = F_pthread_mutex_destroy(m, v243+int32(56))
	mBase = m.M
	v256 = F_pthread_cond_destroy(m, v243+int32(4))
	mBase = m.M
	v258 = F___pthread_mutex_lock(m, int32(18966624))
	mBase = m.M
	v259 = int32(18966424)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4)))
	v263 = v261 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4))) = v263
	if v263 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v268 = F_pthread_cond_signal(m, int32(18966680))
	mBase = m.M
	goto L67
L66:
	;
	goto L67
L67:
	;
	v270 = F___pthread_mutex_unlock(m, int32(18966624))
	mBase = m.M
	F___wrap_free(m, v243)
	mBase = m.M
	goto L62
L68:
	;
	F_exit(m, int32(2))
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L1
	} else {
		goto L69
	}
L69:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
