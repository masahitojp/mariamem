package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___cxx_global_array_dtor_7(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	F__ZN5tpool10task_groupD2Ev(m, int32(27569984))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e15_4(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v2 = int32(27618792)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618796, 0, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v2, v5)
		mBase = m.M
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
		F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v2, v7)
		mBase = m.M
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 72, 4)))
		F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v4+int32(68), v11)
		mBase = m.M
		v13 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 35, 1))))
		if v13 < int32(0) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 24, 4)))
			F___wrap_free(m, v17)
			mBase = m.M
		} else {
		}
		F___wrap_free(m, v4)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e21(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v2 = int32(27618832)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618836, 0, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v2, v5)
		mBase = m.M
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
		F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v2, v7)
		mBase = m.M
		F___wrap_free(m, v4)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e31_1(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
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
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	v3 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460140, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v6 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460128, 0, 4)))
		m.T0[v6].(func(*base.Module, int32))(m, v8)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460124, 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
			if v13 != 0 {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460112, 0, 4)))
				m.T0[v13].(func(*base.Module, int32))(m, v15)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460108, 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
					if v20 != 0 {
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460096, 0, 4)))
						m.T0[v20].(func(*base.Module, int32))(m, v22)
						mBase = m.M
						v24 = m.ExcPending
						if v24 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460092, 0, 4)))
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
							if v27 != 0 {
								v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460080, 0, 4)))
								m.T0[v27].(func(*base.Module, int32))(m, v29)
								mBase = m.M
								v31 = m.ExcPending
								if v31 != 0 {
									m.ExcPending = 0
									m.G0 = v3
									F__ZSt9terminatev(m)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
									v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
									if v34 == int32(0) {
										return
									} else {
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
										m.T0[v34].(func(*base.Module, int32))(m, v38)
										mBase = m.M
										v40 = m.ExcPending
										if v40 != 0 {
											m.ExcPending = 0
											m.G0 = v3
											F__ZSt9terminatev(m)
											mBase = m.M
											v47 = m.ExcPending
											if v47 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											return
										}
									}
								}
							} else {
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
								if v34 == int32(0) {
									return
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
									m.T0[v34].(func(*base.Module, int32))(m, v38)
									mBase = m.M
									v40 = m.ExcPending
									if v40 != 0 {
										m.ExcPending = 0
										m.G0 = v3
										F__ZSt9terminatev(m)
										mBase = m.M
										v47 = m.ExcPending
										if v47 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										return
									}
								}
							}
						}
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460092, 0, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
						if v27 != 0 {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460080, 0, 4)))
							m.T0[v27].(func(*base.Module, int32))(m, v29)
							mBase = m.M
							v31 = m.ExcPending
							if v31 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
								if v34 == int32(0) {
									return
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
									m.T0[v34].(func(*base.Module, int32))(m, v38)
									mBase = m.M
									v40 = m.ExcPending
									if v40 != 0 {
										m.ExcPending = 0
										m.G0 = v3
										F__ZSt9terminatev(m)
										mBase = m.M
										v47 = m.ExcPending
										if v47 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										return
									}
								}
							}
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
							if v34 == int32(0) {
								return
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
								m.T0[v34].(func(*base.Module, int32))(m, v38)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									m.ExcPending = 0
									m.G0 = v3
									F__ZSt9terminatev(m)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return
								}
							}
						}
					}
				}
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460108, 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
				if v20 != 0 {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460096, 0, 4)))
					m.T0[v20].(func(*base.Module, int32))(m, v22)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460092, 0, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
						if v27 != 0 {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460080, 0, 4)))
							m.T0[v27].(func(*base.Module, int32))(m, v29)
							mBase = m.M
							v31 = m.ExcPending
							if v31 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
								if v34 == int32(0) {
									return
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
									m.T0[v34].(func(*base.Module, int32))(m, v38)
									mBase = m.M
									v40 = m.ExcPending
									if v40 != 0 {
										m.ExcPending = 0
										m.G0 = v3
										F__ZSt9terminatev(m)
										mBase = m.M
										v47 = m.ExcPending
										if v47 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										return
									}
								}
							}
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
							if v34 == int32(0) {
								return
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
								m.T0[v34].(func(*base.Module, int32))(m, v38)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									m.ExcPending = 0
									m.G0 = v3
									F__ZSt9terminatev(m)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return
								}
							}
						}
					}
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460092, 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
					if v27 != 0 {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460080, 0, 4)))
						m.T0[v27].(func(*base.Module, int32))(m, v29)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
							if v34 == int32(0) {
								return
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
								m.T0[v34].(func(*base.Module, int32))(m, v38)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									m.ExcPending = 0
									m.G0 = v3
									F__ZSt9terminatev(m)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return
								}
							}
						}
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
						if v34 == int32(0) {
							return
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
							m.T0[v34].(func(*base.Module, int32))(m, v38)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return
							}
						}
					}
				}
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460124, 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
		if v13 != 0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460112, 0, 4)))
			m.T0[v13].(func(*base.Module, int32))(m, v15)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460108, 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
				if v20 != 0 {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460096, 0, 4)))
					m.T0[v20].(func(*base.Module, int32))(m, v22)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460092, 0, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
						if v27 != 0 {
							v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460080, 0, 4)))
							m.T0[v27].(func(*base.Module, int32))(m, v29)
							mBase = m.M
							v31 = m.ExcPending
							if v31 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
								if v34 == int32(0) {
									return
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
									m.T0[v34].(func(*base.Module, int32))(m, v38)
									mBase = m.M
									v40 = m.ExcPending
									if v40 != 0 {
										m.ExcPending = 0
										m.G0 = v3
										F__ZSt9terminatev(m)
										mBase = m.M
										v47 = m.ExcPending
										if v47 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										return
									}
								}
							}
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
							if v34 == int32(0) {
								return
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
								m.T0[v34].(func(*base.Module, int32))(m, v38)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									m.ExcPending = 0
									m.G0 = v3
									F__ZSt9terminatev(m)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return
								}
							}
						}
					}
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460092, 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
					if v27 != 0 {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460080, 0, 4)))
						m.T0[v27].(func(*base.Module, int32))(m, v29)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
							if v34 == int32(0) {
								return
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
								m.T0[v34].(func(*base.Module, int32))(m, v38)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									m.ExcPending = 0
									m.G0 = v3
									F__ZSt9terminatev(m)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return
								}
							}
						}
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
						if v34 == int32(0) {
							return
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
							m.T0[v34].(func(*base.Module, int32))(m, v38)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return
							}
						}
					}
				}
			}
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460108, 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
			if v20 != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460096, 0, 4)))
				m.T0[v20].(func(*base.Module, int32))(m, v22)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460092, 0, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
					if v27 != 0 {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460080, 0, 4)))
						m.T0[v27].(func(*base.Module, int32))(m, v29)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
							if v34 == int32(0) {
								return
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
								m.T0[v34].(func(*base.Module, int32))(m, v38)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									m.ExcPending = 0
									m.G0 = v3
									F__ZSt9terminatev(m)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return
								}
							}
						}
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
						if v34 == int32(0) {
							return
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
							m.T0[v34].(func(*base.Module, int32))(m, v38)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return
							}
						}
					}
				}
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460092, 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
				if v27 != 0 {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460080, 0, 4)))
					m.T0[v27].(func(*base.Module, int32))(m, v29)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
						if v34 == int32(0) {
							return
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
							m.T0[v34].(func(*base.Module, int32))(m, v38)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return
							}
						}
					}
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460076, 0, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
					if v34 == int32(0) {
						return
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27460064, 0, 4)))
						m.T0[v34].(func(*base.Module, int32))(m, v38)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					}
				}
			}
		}
	}
}
func F___cxx_global_array_dtor_x2e32_2(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	v3 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, 18556463, 0, 1))))
	if v3 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18556460, 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18556452, 0, 4)))
		if v9 == int32(0) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v13 == int32(0) {
			} else {
				v17 = F_malloc_usable_size(m, v9)
				mBase = m.M
				v20 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v17))
			}
		}
		F_dlfree(m, v9)
		mBase = m.M
	} else {
	}
	return
}
func F___cxx_global_array_dtor_x2e38_2(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	F__ZN5tpool10task_groupD2Ev(m, int32(27745168))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e78(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	v2 = m.G0
	F__ZN8Sql_path4freeEv(m, int32(27404688))
	v5 = m.ExcPending
	if v5 != 0 {
		m.ExcPending = 0
		m.G0 = v2
		F__ZSt9terminatev(m)
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e88(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27473616, 0, 1))))
	if v3 == int32(1) {
		v6 = m.G0
		v8 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27473616, 0, 1))) = uint8(v8)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473600, 0, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v6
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
			return
		}
	} else {
		return
	}
}
