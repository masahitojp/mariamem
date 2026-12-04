package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZThn128_N20Item_xpath_cast_boolD1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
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
	var v47 int32
	_ = v47
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16705784)
	v9 = l0 - int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16704884)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	if v12 == int32(1) {
		v15 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v15)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		F_my_free(m, v17)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v31 = l0 - int32(80)
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
			if v32 == int32(1) {
				v35 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v35)
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(96))), 0, 4)))
				F_my_free(m, v39)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return v9
				}
			} else {
				return v9
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
		v31 = l0 - int32(80)
		v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
		if v32 == int32(1) {
			v35 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v35)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(96))), 0, 4)))
			F_my_free(m, v39)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return v9
			}
		} else {
			return v9
		}
	}
}
func F__ZThn128_N24Item_bool_rowready_func2D1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16225656)
	v9 = l0 - int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16224744)
	v14 = F__ZN14Arg_comparatorD2Ev(m, l0+int32(8))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
		v21 = l0 - int32(80)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v25)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(96))), 0, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v5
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
				return v9
			}
		} else {
			return v9
		}
	}
}
func F__ZThn128_N24Item_func_spatial_relateD1Ev(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN24Item_func_spatial_relateD2Ev(m, l0-int32(128))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZThn128_N25Item_func_spatial_mbr_relD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16455512)
	v8 = l0 - int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16454604)
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
	if v11 == int32(1) {
		v14 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v14)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		F_my_free(m, v16)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
			if v25 == int32(1) {
				v28 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v28)
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				F_my_free(m, v30)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16260496)
					v42 = l0 - int32(80)
					v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
					if v43 == int32(1) {
						v46 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v46)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(96))), 0, 4)))
						F_my_free(m, v50)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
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
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16260496)
				v42 = l0 - int32(80)
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
				if v43 == int32(1) {
					v46 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v46)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(96))), 0, 4)))
					F_my_free(m, v50)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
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
		v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
		if v25 == int32(1) {
			v28 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v28)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			F_my_free(m, v30)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16260496)
				v42 = l0 - int32(80)
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
				if v43 == int32(1) {
					v46 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v46)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(96))), 0, 4)))
					F_my_free(m, v50)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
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
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16260496)
			v42 = l0 - int32(80)
			v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
			if v43 == int32(1) {
				v46 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v46)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(96))), 0, 4)))
				F_my_free(m, v50)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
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
func F__ZThn128_N37Item_bool_func_args_geometry_geometryD1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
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
	var v47 int32
	_ = v47
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16484296)
	v9 = l0 - int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16483396)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	if v12 == int32(1) {
		v15 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v15)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		F_my_free(m, v17)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v31 = l0 - int32(80)
			v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
			if v32 == int32(1) {
				v35 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v35)
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(96))), 0, 4)))
				F_my_free(m, v39)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return v9
				}
			} else {
				return v9
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
		v31 = l0 - int32(80)
		v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
		if v32 == int32(1) {
			v35 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v35)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(96))), 0, 4)))
			F_my_free(m, v39)
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return v9
			}
		} else {
			return v9
		}
	}
}
