package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21Regexp_processor_pcre4execEPKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = F_pcre2_match_8(m, v5, l1, l2, l3, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 <= int32(-2) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
			F__ZNK21Regexp_processor_pcre14pcre_exec_warnEi(m, v7)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v7
				return int32(0)
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v6 - int32(-64)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v7
			return int32(0)
		}
	}
}
func F__ZN21Regexp_processor_pcre4initEPK15charset_info_sti(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	v10 = F__Z24default_regex_flags_pcreP3THD(m, v9)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v13 = int32(18519724)
		v16 = base.B2i32(l1 == v13)
		if l1 == v13 {
			v17 = v13
		} else {
			v17 = int32(18484480)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v17
		if l1 == v13 {
			v21 = int32(0)
		} else {
			v21 = int32(655360)
		}
		if v12&int32(1040) != 0 {
			v27 = int32(0)
		} else {
			v27 = int32(8)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v10 | v21 | v27
		if l1 == v13 {
			v37 = int32(0)
		} else {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(16))), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18484496, 0, 4)))
			v37 = base.B2i32(v33 != v35)
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v37)
		return
	}
}
func F__ZN21Regexp_processor_pcreD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	v3 = m.G0
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 1))))
	if v4 == int32(1) {
		v7 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 1))) = uint8(v7)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		F_my_free(m, v9)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
			if v18 == int32(1) {
				v21 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v21)
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
				F_my_free(m, v23)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
					if v32 == int32(1) {
						v35 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v35)
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						F_my_free(m, v37)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
							if v46 == int32(1) {
								v49 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v49)
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								F_my_free(m, v51)
								mBase = m.M
								v53 = m.ExcPending
								if v53 != 0 {
									m.ExcPending = 0
									m.G0 = v3
									F__ZSt9terminatev(m)
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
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
						v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
						if v46 == int32(1) {
							v49 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v49)
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							F_my_free(m, v51)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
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
				v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
				if v32 == int32(1) {
					v35 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v35)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
					F_my_free(m, v37)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
						if v46 == int32(1) {
							v49 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v49)
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							F_my_free(m, v51)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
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
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
					if v46 == int32(1) {
						v49 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v49)
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						F_my_free(m, v51)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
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
	} else {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
		if v18 == int32(1) {
			v21 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v21)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			F_my_free(m, v23)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
				if v32 == int32(1) {
					v35 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v35)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
					F_my_free(m, v37)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
						if v46 == int32(1) {
							v49 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v49)
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							F_my_free(m, v51)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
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
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
					if v46 == int32(1) {
						v49 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v49)
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						F_my_free(m, v51)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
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
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
			if v32 == int32(1) {
				v35 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v35)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
				F_my_free(m, v37)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
					if v46 == int32(1) {
						v49 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v49)
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						F_my_free(m, v51)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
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
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
				if v46 == int32(1) {
					v49 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v49)
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					F_my_free(m, v51)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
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
}
