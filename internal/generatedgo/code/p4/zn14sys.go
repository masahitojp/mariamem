package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Sys_var_plugin13global_updateEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(27402856))), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v8 != v9 {
		if v9 != 0 {
			v15 = F__Z11plugin_lockP3THDP13st_plugin_int(m, int32(0), v9)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				v19 = v15
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(27402856))), 0, 4))) = v19
				F__Z13plugin_unlockP3THDP13st_plugin_int(m, int32(0), v8)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			}
		} else {
			v19 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(27402856))), 0, 4))) = v19
			F__Z13plugin_unlockP3THDP13st_plugin_int(m, int32(0), v8)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		}
	} else {
		return int32(0)
	}
}
func F__ZN14Sys_var_plugin8do_checkEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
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
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(656)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 552, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 568, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 560, 8))) = int64(343597383760)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 2))) = uint16(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4))) = v9 + int32(576)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 148, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32) int32)(m, v23, v9+int32(552))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		v80 = int32(m.ExcTag)
		v81 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
		if v84 == int32(1) {
			v87 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v87)
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
			F_my_free(m, v89)
			mBase = m.M
			v91 = m.ExcPending
			if v91 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v99 = m.ExcPending
				if v99 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v80)
					m.ExcVals[0] = uint64(v81)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v80)
				m.ExcVals[0] = uint64(v81)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v28 == int32(0) {
			v32 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v32
			v104 = v32
			v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
			if v108 == int32(1) {
				v111 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v111)
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
				F_my_free(m, v113)
				mBase = m.M
				v115 = m.ExcPending
				if v115 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v121 = m.ExcPending
					if v121 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v9 + int32(656)
					return v104
				}
			} else {
				m.G0 = v9 + int32(656)
				return v104
			}
		} else {
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 544, 8))) = v35
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			if v37 == int32(1) {
				v43 = F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb(m, l1, v9+int32(544), int32(0))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					v80 = int32(m.ExcTag)
					v81 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
					if v84 == int32(1) {
						v87 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v87)
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
						F_my_free(m, v89)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v99 = m.ExcPending
							if v99 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v80)
								m.ExcVals[0] = uint64(v81)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v80)
							m.ExcVals[0] = uint64(v81)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v49 = v43
					if v49 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v49
						v104 = int32(0)
						v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
						if v108 == int32(1) {
							v111 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v111)
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
							F_my_free(m, v113)
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v9 + int32(656)
								return v104
							}
						} else {
							m.G0 = v9 + int32(656)
							return v104
						}
					} else {
						v50 = int32(1)
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
						if v51 != v50 {
							v104 = v50
							v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
							if v108 == int32(1) {
								v111 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v111)
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
								F_my_free(m, v113)
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(656)
									return v104
								}
							} else {
								m.G0 = v9 + int32(656)
								return v104
							}
						} else {
							v55 = v9 + int32(20)
							v57 = int32(512)
							base.MemoryFill(m, v55, int32(0), v57)
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 532, 4))) = v59
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(16060348)
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 536, 4))) = v63
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 540, 4))) = v65
							v68 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v55, v57, v59, v63, v65)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								v80 = int32(m.ExcTag)
								v81 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
								if v84 == int32(1) {
									v87 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v87)
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
									F_my_free(m, v89)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v99 = m.ExcPending
										if v99 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v80)
											m.ExcVals[0] = uint64(v81)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v80)
										m.ExcVals[0] = uint64(v81)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v55
								F_my_error(m, int32(1286), int32(0), v9)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									v80 = int32(m.ExcTag)
									v81 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
									if v84 == int32(1) {
										v87 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v87)
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
										F_my_free(m, v89)
										mBase = m.M
										v91 = m.ExcPending
										if v91 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v99 = m.ExcPending
											if v99 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v80)
												m.ExcVals[0] = uint64(v81)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v80)
											m.ExcVals[0] = uint64(v81)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v104 = v50
									v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
									if v108 == int32(1) {
										v111 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v111)
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
										F_my_free(m, v113)
										mBase = m.M
										v115 = m.ExcPending
										if v115 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v121 = m.ExcPending
											if v121 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v9 + int32(656)
											return v104
										}
									} else {
										m.G0 = v9 + int32(656)
										return v104
									}
								}
							}
						}
					}
				}
			} else {
				v47 = F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m, l1, v9+int32(544), v37)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					v80 = int32(m.ExcTag)
					v81 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
					if v84 == int32(1) {
						v87 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v87)
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
						F_my_free(m, v89)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v99 = m.ExcPending
							if v99 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v80)
								m.ExcVals[0] = uint64(v81)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v80)
							m.ExcVals[0] = uint64(v81)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v49 = v47
					if v49 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v49
						v104 = int32(0)
						v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
						if v108 == int32(1) {
							v111 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v111)
							v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
							F_my_free(m, v113)
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v9 + int32(656)
								return v104
							}
						} else {
							m.G0 = v9 + int32(656)
							return v104
						}
					} else {
						v50 = int32(1)
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
						if v51 != v50 {
							v104 = v50
							v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
							if v108 == int32(1) {
								v111 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v111)
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
								F_my_free(m, v113)
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(656)
									return v104
								}
							} else {
								m.G0 = v9 + int32(656)
								return v104
							}
						} else {
							v55 = v9 + int32(20)
							v57 = int32(512)
							base.MemoryFill(m, v55, int32(0), v57)
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 532, 4))) = v59
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(16060348)
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 536, 4))) = v63
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 540, 4))) = v65
							v68 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v55, v57, v59, v63, v65)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								v80 = int32(m.ExcTag)
								v81 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
								if v84 == int32(1) {
									v87 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v87)
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
									F_my_free(m, v89)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v99 = m.ExcPending
										if v99 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v80)
											m.ExcVals[0] = uint64(v81)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v80)
										m.ExcVals[0] = uint64(v81)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v55
								F_my_error(m, int32(1286), int32(0), v9)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									v80 = int32(m.ExcTag)
									v81 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
									if v84 == int32(1) {
										v87 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v87)
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
										F_my_free(m, v89)
										mBase = m.M
										v91 = m.ExcPending
										if v91 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v99 = m.ExcPending
											if v99 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v80)
												m.ExcVals[0] = uint64(v81)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v80)
											m.ExcVals[0] = uint64(v81)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v104 = v50
									v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))))
									if v108 == int32(1) {
										v111 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 572, 1))) = uint8(v111)
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 4)))
										F_my_free(m, v113)
										mBase = m.M
										v115 = m.ExcPending
										if v115 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v121 = m.ExcPending
											if v121 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v9 + int32(656)
											return v104
										}
									} else {
										m.G0 = v9 + int32(656)
										return v104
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
