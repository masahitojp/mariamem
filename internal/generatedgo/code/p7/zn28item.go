package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"math"
	"unsafe"
)

func F__ZN28Item_bool_func_args_geometryD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = int32(16485216)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16484316)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
	if v8 == int32(1) {
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))) = uint8(v11)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		F_my_free(m, v13)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v26 == int32(1) {
				v29 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v29)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v31)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v26 == int32(1) {
			v29 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v29)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v31)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN28Item_func_assoc_array_delete8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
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
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(112)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10476, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, v10, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v20<<(uint(int32(2))%32))), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 712, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v24)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 152, 4)))
			if v29 != 0 {
				v33 = F___dynamic_cast(m, v29, int32(16042980), int32(16889856), int32(0))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					v35 = v33
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
					switch v36 {
					case 0:
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 616, 4)))
						v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v35)
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							return int32(0)
						} else {
							v98 = v81
							m.G0 = v8 + int32(112)
							return v98
						}
					case 1:
						v37 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v37
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(18521900)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 2))) = uint16(v37)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(343597383680)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v8 + int32(30)
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 148, 4)))
						v54 = m.T0[v53].(func(*base.Module, int32, int32) int32)(m, v49, v8+int32(8))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							v60 = int32(m.ExcTag)
							v61 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
							if v64 == int32(1) {
								v67 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v67)
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F_my_free(m, v69)
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v60)
										m.ExcVals[0] = uint64(v61)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v60)
									m.ExcVals[0] = uint64(v61)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 620, 4)))
							v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, v35, v54)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								v60 = int32(m.ExcTag)
								v61 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
								if v64 == int32(1) {
									v67 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v67)
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F_my_free(m, v69)
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v77 = m.ExcPending
										if v77 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v60)
											m.ExcVals[0] = uint64(v61)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v60)
										m.ExcVals[0] = uint64(v61)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
								if v83 != int32(1) {
									v98 = v58
									m.G0 = v8 + int32(112)
									return v98
								} else {
									v86 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v86)
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F_my_free(m, v88)
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v98 = v58
										m.G0 = v8 + int32(112)
										return v98
									}
								}
							}
						}
					default:
						v98 = v2
						m.G0 = v8 + int32(112)
						return v98
					}
				}
			} else {
				v35 = v2
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
				switch v36 {
				case 0:
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 616, 4)))
					v81 = m.T0[v80].(func(*base.Module, int32) int32)(m, v35)
					mBase = m.M
					v82 = m.ExcPending
					if v82 != 0 {
						return int32(0)
					} else {
						v98 = v81
						m.G0 = v8 + int32(112)
						return v98
					}
				case 1:
					v37 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v37
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = int32(18521900)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 2))) = uint16(v37)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(343597383680)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v8 + int32(30)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 148, 4)))
					v54 = m.T0[v53].(func(*base.Module, int32, int32) int32)(m, v49, v8+int32(8))
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						v60 = int32(m.ExcTag)
						v61 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
						if v64 == int32(1) {
							v67 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v67)
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							F_my_free(m, v69)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v60)
									m.ExcVals[0] = uint64(v61)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 620, 4)))
						v58 = m.T0[v57].(func(*base.Module, int32, int32) int32)(m, v35, v54)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							v60 = int32(m.ExcTag)
							v61 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
							if v64 == int32(1) {
								v67 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v67)
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F_my_free(m, v69)
								mBase = m.M
								v71 = m.ExcPending
								if v71 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v77 = m.ExcPending
									if v77 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v60)
										m.ExcVals[0] = uint64(v61)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v60)
									m.ExcVals[0] = uint64(v61)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))))
							if v83 != int32(1) {
								v98 = v58
								m.G0 = v8 + int32(112)
								return v98
							} else {
								v86 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 1))) = uint8(v86)
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F_my_free(m, v88)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v98 = v58
									m.G0 = v8 + int32(112)
									return v98
								}
							}
						}
					}
				default:
					v98 = v2
					m.G0 = v8 + int32(112)
					return v98
				}
			}
		}
	}
}
func F__ZN28Item_func_latlongfromgeohash14decode_geohashEP6StringPdS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 float64
	_ = v4
	var v8 int64
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 float64
	_ = v29
	var v30 float64
	_ = v30
	var v31 float64
	_ = v31
	var v32 float64
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 float64
	_ = v53
	var v57 float64
	_ = v57
	var v60 float64
	_ = v60
	var v61 float64
	_ = v61
	var v62 float64
	_ = v62
	var v63 float64
	_ = v63
	var v65 int32
	_ = v65
	var v69 float64
	_ = v69
	var v73 float64
	_ = v73
	var v76 float64
	_ = v76
	var v77 float64
	_ = v77
	var v78 float64
	_ = v78
	var v79 float64
	_ = v79
	var v81 int32
	_ = v81
	var v83 float64
	_ = v83
	var v87 float64
	_ = v87
	var v90 float64
	_ = v90
	var v91 float64
	_ = v91
	var v92 float64
	_ = v92
	var v93 float64
	_ = v93
	var v95 int32
	_ = v95
	var v99 float64
	_ = v99
	var v103 float64
	_ = v103
	var v106 float64
	_ = v106
	var v107 float64
	_ = v107
	var v108 float64
	_ = v108
	var v109 float64
	_ = v109
	var v111 int32
	_ = v111
	var v113 float64
	_ = v113
	var v117 float64
	_ = v117
	var v120 float64
	_ = v120
	var v121 float64
	_ = v121
	var v122 float64
	_ = v122
	var v123 float64
	_ = v123
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v137 float64
	_ = v137
	var v138 float64
	_ = v138
	var v139 float64
	_ = v139
	var v140 float64
	_ = v140
	var v150 float64
	_ = v150
	var v158 int32
	_ = v158
	var v165 int64
	_ = v165
	var v168 float64
	_ = v168
	var v175 int64
	_ = v175
	var v177 float64
	_ = v177
	var v191 int64
	_ = v191
	var v200 float64
	_ = v200
	var v209 int64
	_ = v209
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v226 int64
	_ = v226
	var v228 int64
	_ = v228
	var v234 float64
	_ = v234
	var v237 float64
	_ = v237
	var v238 float64
	_ = v238
	var v248 float64
	_ = v248
	var v256 float64
	_ = v256
	var v259 float64
	_ = v259
	var v262 float64
	_ = v262
	var v264 float64
	_ = v264
	var v266 float64
	_ = v266
	var v270 int32
	_ = v270
	var v281 float64
	_ = v281
	var v282 float64
	_ = v282
	var v301 float64
	_ = v301
	var v303 float64
	_ = v303
	var v306 int64
	_ = v306
	var v312 int32
	_ = v312
	var v315 float64
	_ = v315
	var v319 int64
	_ = v319
	var v329 int64
	_ = v329
	var v331 float64
	_ = v331
	var v345 int64
	_ = v345
	var v354 float64
	_ = v354
	var v363 int64
	_ = v363
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v380 int64
	_ = v380
	var v382 int64
	_ = v382
	var v388 float64
	_ = v388
	var v391 float64
	_ = v391
	var v392 float64
	_ = v392
	var v402 float64
	_ = v402
	var v410 float64
	_ = v410
	var v413 float64
	_ = v413
	var v416 float64
	_ = v416
	var v418 float64
	_ = v418
	var v420 float64
	_ = v420
	var v424 int32
	_ = v424
	var v435 float64
	_ = v435
	var v436 float64
	_ = v436
	var v455 float64
	_ = v455
	var v472 int32
	_ = v472
	v4 = float64(0)
	v8 = int64(0)
	v9 = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v17 == v9 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v472
L2:
	;
	v150 = base.F64_add(v137, v137)
	if base.F64_ne(v150, float64(0)) != 0 {
		goto L63
	} else {
		goto L64
	}
L3:
	;
	v137 = float64(90)
	v138 = v4
	v139 = float64(180)
	v140 = v4
	goto L2
L4:
	;
	goto L5
L5:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v25 = int32(1)
	v29 = float64(90)
	v30 = v4
	v31 = float64(180)
	v32 = v4
	v37 = v22
	v38 = v9
	v39 = v17
	goto L6
L6:
	;
	v42 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v42 < int32(0) {
		v472 = v25
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v137 = v120
	v138 = v121
	v139 = v122
	v140 = v123
	goto L2
L8:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16438576, 1))))
	if v45 == int32(255) {
		v472 = v25
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v49 = v45 & int32(16)
	v51 = v38 & int32(1)
	if v51 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v65 = v45 & int32(8)
	if v51 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L11:
	;
	v53 = base.F64_mul(v29, float64(0.5))
	if v49 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v57 = base.F64_mul(v31, float64(0.5))
	if v49 != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v60 = v53
	v61 = base.F64_add(v53, v30)
	v62 = v31
	v63 = v32
	goto L10
L15:
	;
	goto L16
L16:
	;
	v60 = v53
	v61 = base.F64_sub(v30, v53)
	v62 = v31
	v63 = v32
	goto L10
L17:
	;
	v60 = v29
	v61 = v30
	v62 = v57
	v63 = base.F64_add(v57, v32)
	goto L10
L18:
	;
	goto L19
L19:
	;
	v60 = v29
	v61 = v30
	v62 = v57
	v63 = base.F64_sub(v32, v57)
	goto L10
L20:
	;
	v81 = v45 & int32(4)
	if v51 != 0 {
		goto L31
	} else {
		goto L32
	}
L21:
	;
	v69 = base.F64_mul(v60, float64(0.5))
	if v65 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	v73 = base.F64_mul(v62, float64(0.5))
	if v65 != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v76 = v69
	v77 = base.F64_add(v69, v61)
	v78 = v62
	v79 = v63
	goto L20
L25:
	;
	goto L26
L26:
	;
	v76 = v69
	v77 = base.F64_sub(v61, v69)
	v78 = v62
	v79 = v63
	goto L20
L27:
	;
	v76 = v60
	v77 = v61
	v78 = v73
	v79 = base.F64_add(v73, v63)
	goto L20
L28:
	;
	goto L29
L29:
	;
	v76 = v60
	v77 = v61
	v78 = v73
	v79 = base.F64_sub(v63, v73)
	goto L20
L30:
	;
	v95 = v45 & int32(2)
	if v51 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L31:
	;
	v83 = base.F64_mul(v76, float64(0.5))
	if v81 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v87 = base.F64_mul(v78, float64(0.5))
	if v81 != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v90 = v83
	v91 = base.F64_add(v83, v77)
	v92 = v78
	v93 = v79
	goto L30
L35:
	;
	goto L36
L36:
	;
	v90 = v83
	v91 = base.F64_sub(v77, v83)
	v92 = v78
	v93 = v79
	goto L30
L37:
	;
	v90 = v76
	v91 = v77
	v92 = v87
	v93 = base.F64_add(v87, v79)
	goto L30
L38:
	;
	goto L39
L39:
	;
	v90 = v76
	v91 = v77
	v92 = v87
	v93 = base.F64_sub(v79, v87)
	goto L30
L40:
	;
	v111 = v45 & int32(1)
	if v51 != 0 {
		goto L51
	} else {
		goto L52
	}
L41:
	;
	v99 = base.F64_mul(v90, float64(0.5))
	if v95 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	v103 = base.F64_mul(v92, float64(0.5))
	if v95 != 0 {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v106 = v99
	v107 = base.F64_add(v99, v91)
	v108 = v92
	v109 = v93
	goto L40
L45:
	;
	goto L46
L46:
	;
	v106 = v99
	v107 = base.F64_sub(v91, v99)
	v108 = v92
	v109 = v93
	goto L40
L47:
	;
	v106 = v90
	v107 = v91
	v108 = v103
	v109 = base.F64_add(v103, v93)
	goto L40
L48:
	;
	goto L49
L49:
	;
	v106 = v90
	v107 = v91
	v108 = v103
	v109 = base.F64_sub(v93, v103)
	goto L40
L50:
	;
	if base.F64_le(v120, float64(0)) != 0 {
		v137 = v120
		v138 = v121
		v139 = v122
		v140 = v123
		goto L2
	} else {
		goto L60
	}
L51:
	;
	v113 = base.F64_mul(v106, float64(0.5))
	if v111 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	v117 = base.F64_mul(v108, float64(0.5))
	if v111 != 0 {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v120 = v113
	v121 = base.F64_add(v113, v107)
	v122 = v108
	v123 = v109
	goto L50
L55:
	;
	goto L56
L56:
	;
	v120 = v113
	v121 = base.F64_sub(v107, v113)
	v122 = v108
	v123 = v109
	goto L50
L57:
	;
	v120 = v106
	v121 = v107
	v122 = v117
	v123 = base.F64_add(v117, v109)
	goto L50
L58:
	;
	goto L59
L59:
	;
	v120 = v106
	v121 = v107
	v122 = v117
	v123 = base.F64_sub(v109, v117)
	goto L50
L60:
	;
	if base.F64_le(v122, float64(0)) != 0 {
		v137 = v120
		v138 = v121
		v139 = v122
		v140 = v123
		goto L2
	} else {
		goto L61
	}
L61:
	;
	v128 = int32(1)
	v133 = v39 - v128
	if v133 != 0 {
		v29 = v120
		v30 = v121
		v31 = v122
		v32 = v123
		v37 = v37 + v128
		v38 = v38 + int32(5)
		v39 = v133
		goto L6
	} else {
		goto L62
	}
L62:
	;
	goto L7
L63:
	;
	if base.F64_le(v150, float64(0.1)) == int32(0) {
		v191 = v8
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v301 = v138
	goto L65
L65:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v301
	v303 = base.F64_add(v139, v139)
	if base.F64_ne(v303, float64(0)) != 0 {
		goto L102
	} else {
		goto L103
	}
L66:
	;
	v200 = base.F64_add(v138, v137)
	v209 = v191
	goto L72
L67:
	;
	v158 = int32(0)
	v165 = v8
	v168 = v150
	goto L68
L68:
	;
	v175 = v165 + int64(1)
	v177 = base.F64_mul(v168, float64(10))
	if base.F64_gt(v177, float64(0.1)) != 0 {
		v191 = v175
		goto L66
	} else {
		goto L70
	}
L69:
	;
	v191 = v175
	goto L66
L70:
	;
	if base.Ui32(v158) < base.Ui32(int32(15)) {
		v158 = v158 + int32(1)
		v165 = v175
		v168 = v177
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v221 = m.G0
	v223 = v221 - int32(32)
	m.G0 = v223
	v226 = v209 >> (uint(int64(63)) % 64)
	v228 = v209 ^ v226 - v226
	if base.Ui64(v228) <= base.Ui64(int64(308)) {
		goto L78
	} else {
		goto L79
	}
L73:
	;
	if base.F64_gt(v266, v200) != 0 {
		goto L96
	} else {
		goto L97
	}
L74:
	;
	goto L73
L75:
	;
	v209 = v209 + int64(1)
	goto L72
L76:
	;
	v270 = base.F64_gt(base.F64_sub(v138, v137), v266)
	if v270 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L77:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 16, 8))) = base.F64_div(v138, v238)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 8))) = base.F64_mul(v138, v238)
	if int64(0) <= v209 {
		goto L84
	} else {
		goto L85
	}
L78:
	;
	v234 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v228)<<(uint(int32(3))%32))), 16007296, 8)))
	v238 = v234
	goto L77
L79:
	;
	goto L80
L80:
	;
	v237 = F_pow(m, float64(10), base.F64_convert_i64_u(v228))
	mBase = m.M
	v238 = v237
	goto L77
L81:
	;
	m.G0 = v223 + int32(32)
	goto L76
L82:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 24, 8))) = v262
	v264 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 24, 8)))
	v266 = v264
	goto L81
L83:
	;
	v259 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 8)))
	v262 = base.F64_div(base.F64_nearest(v259), v238)
	goto L82
L84:
	;
	if base.F64_eq(base.F64_abs(v238), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		v266 = v138
		goto L81
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	if base.F64_eq(base.F64_abs(v238), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		v266 = float64(0)
		goto L81
	} else {
		goto L89
	}
L87:
	;
	v248 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 8)))
	if base.F64_eq(base.F64_abs(v248), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		v262 = v138
		goto L82
	} else {
		goto L88
	}
L88:
	;
	goto L83
L89:
	;
	v256 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 16, 8)))
	v262 = base.F64_mul(v238, base.F64_nearest(v256))
	goto L82
L90:
	;
	if base.Ui64(int64(14)) < base.Ui64(v209) {
		goto L74
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	if base.Ui64(int64(14)) < base.Ui64(v209) {
		goto L74
	} else {
		goto L95
	}
L93:
	;
	if base.F64_gt(v266, v200) != 0 {
		goto L75
	} else {
		goto L94
	}
L94:
	;
	goto L74
L95:
	;
	goto L75
L96:
	;
	v281 = v138
	goto L98
L97:
	;
	v281 = v266
	goto L98
L98:
	;
	if v270 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v282 = v138
	goto L101
L100:
	;
	v282 = v281
	goto L101
L101:
	;
	v301 = base.F64_add(v282, float64(0))
	goto L65
L102:
	;
	v306 = int64(0)
	if base.F64_le(v303, float64(0.1)) == int32(0) {
		v345 = v306
		goto L105
	} else {
		goto L106
	}
L103:
	;
	v455 = v140
	goto L104
L104:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v455
	v472 = int32(0)
	goto L1
L105:
	;
	v354 = base.F64_add(v140, v139)
	v363 = v345
	goto L111
L106:
	;
	v312 = int32(0)
	v315 = v303
	v319 = v306
	goto L107
L107:
	;
	v329 = v319 + int64(1)
	v331 = base.F64_mul(v315, float64(10))
	if base.F64_gt(v331, float64(0.1)) != 0 {
		v345 = v329
		goto L105
	} else {
		goto L109
	}
L108:
	;
	v345 = v329
	goto L105
L109:
	;
	if base.Ui32(v312) < base.Ui32(int32(15)) {
		v312 = v312 + int32(1)
		v315 = v331
		v319 = v329
		goto L107
	} else {
		goto L110
	}
L110:
	;
	goto L108
L111:
	;
	v375 = m.G0
	v377 = v375 - int32(32)
	m.G0 = v377
	v380 = v363 >> (uint(int64(63)) % 64)
	v382 = v363 ^ v380 - v380
	if base.Ui64(v382) <= base.Ui64(int64(308)) {
		goto L117
	} else {
		goto L118
	}
L112:
	;
	if base.F64_gt(v420, v354) != 0 {
		goto L135
	} else {
		goto L136
	}
L113:
	;
	goto L112
L114:
	;
	v363 = v363 + int64(1)
	goto L111
L115:
	;
	v424 = base.F64_gt(base.F64_sub(v140, v139), v420)
	if v424 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L116:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 16, 8))) = base.F64_div(v140, v392)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 8, 8))) = base.F64_mul(v140, v392)
	if int64(0) <= v363 {
		goto L123
	} else {
		goto L124
	}
L117:
	;
	v388 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v382)<<(uint(int32(3))%32))), 16007296, 8)))
	v392 = v388
	goto L116
L118:
	;
	goto L119
L119:
	;
	v391 = F_pow(m, float64(10), base.F64_convert_i64_u(v382))
	mBase = m.M
	v392 = v391
	goto L116
L120:
	;
	m.G0 = v377 + int32(32)
	goto L115
L121:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 24, 8))) = v416
	v418 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 24, 8)))
	v420 = v418
	goto L120
L122:
	;
	v413 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 8, 8)))
	v416 = base.F64_div(base.F64_nearest(v413), v392)
	goto L121
L123:
	;
	if base.F64_eq(base.F64_abs(v392), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		v420 = v140
		goto L120
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	if base.F64_eq(base.F64_abs(v392), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		v420 = float64(0)
		goto L120
	} else {
		goto L128
	}
L126:
	;
	v402 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 8, 8)))
	if base.F64_eq(base.F64_abs(v402), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		v416 = v140
		goto L121
	} else {
		goto L127
	}
L127:
	;
	goto L122
L128:
	;
	v410 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 16, 8)))
	v416 = base.F64_mul(v392, base.F64_nearest(v410))
	goto L121
L129:
	;
	if base.Ui64(int64(14)) < base.Ui64(v363) {
		goto L113
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	if base.Ui64(int64(14)) < base.Ui64(v363) {
		goto L113
	} else {
		goto L134
	}
L132:
	;
	if base.F64_gt(v420, v354) != 0 {
		goto L114
	} else {
		goto L133
	}
L133:
	;
	goto L113
L134:
	;
	goto L114
L135:
	;
	v435 = v140
	goto L137
L136:
	;
	v435 = v420
	goto L137
L137:
	;
	if v424 != 0 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v436 = v140
	goto L140
L139:
	;
	v436 = v435
	goto L140
L140:
	;
	v455 = base.F64_add(v436, float64(0))
	goto L104
}
