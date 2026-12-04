package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__29__num_getIcE17__stage2_int_prepERNS_8ios_baseERc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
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
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = F__ZNSt3__26localeC1ERKS0_(m, v8, l1+int32(28))
	mBase = m.M
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(27464768)
	v18 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464768), int32(0), 4)))))
	if v18 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v8 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v8 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464768), v8+int32(8), int32(6967))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			v61 = int32(m.ExcTag)
			v62 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v65 = F__ZNSt3__26localeD1Ev(m, v8)
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
			} else {
				{
					m.ExcTag = uint32(v61)
					m.ExcVals[0] = uint64(v62)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464772, 0, 4)))
			v36 = v34 - int32(1)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
			if base.Ui32(v36) < base.Ui32((v37-v38)>>(uint(int32(2))%32)) {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v36<<(uint(int32(2))%32))), 0, 4)))
				if v46 != 0 {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
					v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v46)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						v61 = int32(m.ExcTag)
						v62 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v65 = F__ZNSt3__26localeD1Ev(m, v8)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
						} else {
							{
								m.ExcTag = uint32(v61)
								m.ExcVals[0] = uint64(v62)
								m.ExcPending = 1
							}
						}
						return
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v52)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4)))
						m.T0[v56].(func(*base.Module, int32, int32))(m, l0, v46)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							v61 = int32(m.ExcTag)
							v62 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v65 = F__ZNSt3__26localeD1Ev(m, v8)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
							} else {
								{
									m.ExcTag = uint32(v61)
									m.ExcVals[0] = uint64(v62)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v68 = F__ZNSt3__26localeD1Ev(m, v8)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return
							} else {
								m.G0 = v8 + int32(16)
								return
							}
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						v61 = int32(m.ExcTag)
						v62 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v65 = F__ZNSt3__26localeD1Ev(m, v8)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
						} else {
							{
								m.ExcTag = uint32(v61)
								m.ExcVals[0] = uint64(v62)
								m.ExcPending = 1
							}
						}
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v65 = F__ZNSt3__26localeD1Ev(m, v8)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
					} else {
						{
							m.ExcTag = uint32(v61)
							m.ExcVals[0] = uint64(v62)
							m.ExcPending = 1
						}
					}
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464772, 0, 4)))
		v36 = v34 - int32(1)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
		if base.Ui32(v36) < base.Ui32((v37-v38)>>(uint(int32(2))%32)) {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v36<<(uint(int32(2))%32))), 0, 4)))
			if v46 != 0 {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
				v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v46)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v65 = F__ZNSt3__26localeD1Ev(m, v8)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
					} else {
						{
							m.ExcTag = uint32(v61)
							m.ExcVals[0] = uint64(v62)
							m.ExcPending = 1
						}
					}
					return
				} else {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v52)
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4)))
					m.T0[v56].(func(*base.Module, int32, int32))(m, l0, v46)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						v61 = int32(m.ExcTag)
						v62 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v65 = F__ZNSt3__26localeD1Ev(m, v8)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
						} else {
							{
								m.ExcTag = uint32(v61)
								m.ExcVals[0] = uint64(v62)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v68 = F__ZNSt3__26localeD1Ev(m, v8)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return
						} else {
							m.G0 = v8 + int32(16)
							return
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v65 = F__ZNSt3__26localeD1Ev(m, v8)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
					} else {
						{
							m.ExcTag = uint32(v61)
							m.ExcVals[0] = uint64(v62)
							m.ExcPending = 1
						}
					}
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v65 = F__ZNSt3__26localeD1Ev(m, v8)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
				} else {
					{
						m.ExcTag = uint32(v61)
						m.ExcVals[0] = uint64(v62)
						m.ExcPending = 1
					}
				}
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNSt3__29__num_getIwE19__stage2_float_prepERNS_8ios_baseEPwRwS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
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
	var v63 int32
	_ = v63
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = F__ZNSt3__26localeC1ERKS0_(m, v10, l1+int32(28))
	mBase = m.M
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(27464704)
	v20 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27464704), int32(0), 4)))))
	if v20 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v10 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464704), v10+int32(8), int32(6967))
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			v111 = int32(m.ExcTag)
			v112 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v115 = F__ZNSt3__26localeD1Ev(m, v10)
			mBase = m.M
			v116 = m.ExcPending
			if v116 != 0 {
			} else {
				{
					m.ExcTag = uint32(v111)
					m.ExcVals[0] = uint64(v112)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464708, 0, 4)))
			v38 = v36 - int32(1)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
			if base.Ui32(v38) < base.Ui32((v39-v40)>>(uint(int32(2))%32)) {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v38<<(uint(int32(2))%32))), 0, 4)))
				if v48 != 0 {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 48, 4)))
					v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32) int32)(m, v48, int32(16501840), int32(16501868), l2)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						v111 = int32(m.ExcTag)
						v112 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v115 = F__ZNSt3__26localeD1Ev(m, v10)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
						} else {
							{
								m.ExcTag = uint32(v111)
								m.ExcVals[0] = uint64(v112)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
						v59 = int32(27464776)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v59
						v63 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v59, int32(0), 4)))))
						if v63 != int32(-1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(4)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v10 + int32(12)
							F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464776), v10+int32(8), int32(6967))
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								v111 = int32(m.ExcTag)
								v112 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v115 = F__ZNSt3__26localeD1Ev(m, v10)
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
								} else {
									{
										m.ExcTag = uint32(v111)
										m.ExcVals[0] = uint64(v112)
										m.ExcPending = 1
									}
								}
								return
							} else {
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464780, 0, 4)))
								v81 = v79 - int32(1)
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
								if base.Ui32(v81) < base.Ui32((v82-v83)>>(uint(int32(2))%32)) {
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v81<<(uint(int32(2))%32))), 0, 4)))
									if v91 != 0 {
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
										v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
										v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v91)
										mBase = m.M
										v98 = m.ExcPending
										if v98 != 0 {
											v111 = int32(m.ExcTag)
											v112 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v115 = F__ZNSt3__26localeD1Ev(m, v10)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
											} else {
												{
													m.ExcTag = uint32(v111)
													m.ExcVals[0] = uint64(v112)
													m.ExcPending = 1
												}
											}
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v97
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
											v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v91)
											mBase = m.M
											v103 = m.ExcPending
											if v103 != 0 {
												v111 = int32(m.ExcTag)
												v112 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v115 = F__ZNSt3__26localeD1Ev(m, v10)
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
												} else {
													{
														m.ExcTag = uint32(v111)
														m.ExcVals[0] = uint64(v112)
														m.ExcPending = 1
													}
												}
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v102
												v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
												m.T0[v106].(func(*base.Module, int32, int32))(m, l0, v91)
												mBase = m.M
												v108 = m.ExcPending
												if v108 != 0 {
													v111 = int32(m.ExcTag)
													v112 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v115 = F__ZNSt3__26localeD1Ev(m, v10)
													mBase = m.M
													v116 = m.ExcPending
													if v116 != 0 {
													} else {
														{
															m.ExcTag = uint32(v111)
															m.ExcVals[0] = uint64(v112)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v118 = F__ZNSt3__26localeD1Ev(m, v10)
													mBase = m.M
													v119 = m.ExcPending
													if v119 != 0 {
														return
													} else {
														m.G0 = v10 + int32(16)
														return
													}
												}
											}
										}
									} else {
										F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
										mBase = m.M
										v94 = m.ExcPending
										if v94 != 0 {
											v111 = int32(m.ExcTag)
											v112 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v115 = F__ZNSt3__26localeD1Ev(m, v10)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
											} else {
												{
													m.ExcTag = uint32(v111)
													m.ExcVals[0] = uint64(v112)
													m.ExcPending = 1
												}
											}
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										v111 = int32(m.ExcTag)
										v112 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__26localeD1Ev(m, v10)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v111)
												m.ExcVals[0] = uint64(v112)
												m.ExcPending = 1
											}
										}
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							}
						} else {
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464780, 0, 4)))
							v81 = v79 - int32(1)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
							if base.Ui32(v81) < base.Ui32((v82-v83)>>(uint(int32(2))%32)) {
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v81<<(uint(int32(2))%32))), 0, 4)))
								if v91 != 0 {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
									v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v91)
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										v111 = int32(m.ExcTag)
										v112 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__26localeD1Ev(m, v10)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v111)
												m.ExcVals[0] = uint64(v112)
												m.ExcPending = 1
											}
										}
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v97
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
										v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v91)
										mBase = m.M
										v103 = m.ExcPending
										if v103 != 0 {
											v111 = int32(m.ExcTag)
											v112 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v115 = F__ZNSt3__26localeD1Ev(m, v10)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
											} else {
												{
													m.ExcTag = uint32(v111)
													m.ExcVals[0] = uint64(v112)
													m.ExcPending = 1
												}
											}
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v102
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
											m.T0[v106].(func(*base.Module, int32, int32))(m, l0, v91)
											mBase = m.M
											v108 = m.ExcPending
											if v108 != 0 {
												v111 = int32(m.ExcTag)
												v112 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v115 = F__ZNSt3__26localeD1Ev(m, v10)
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
												} else {
													{
														m.ExcTag = uint32(v111)
														m.ExcVals[0] = uint64(v112)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v118 = F__ZNSt3__26localeD1Ev(m, v10)
												mBase = m.M
												v119 = m.ExcPending
												if v119 != 0 {
													return
												} else {
													m.G0 = v10 + int32(16)
													return
												}
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										v111 = int32(m.ExcTag)
										v112 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__26localeD1Ev(m, v10)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v111)
												m.ExcVals[0] = uint64(v112)
												m.ExcPending = 1
											}
										}
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							} else {
								F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									v111 = int32(m.ExcTag)
									v112 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__26localeD1Ev(m, v10)
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v111)
											m.ExcVals[0] = uint64(v112)
											m.ExcPending = 1
										}
									}
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						}
					}
				} else {
					F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						v111 = int32(m.ExcTag)
						v112 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v115 = F__ZNSt3__26localeD1Ev(m, v10)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
						} else {
							{
								m.ExcTag = uint32(v111)
								m.ExcVals[0] = uint64(v112)
								m.ExcPending = 1
							}
						}
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					v111 = int32(m.ExcTag)
					v112 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v115 = F__ZNSt3__26localeD1Ev(m, v10)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
					} else {
						{
							m.ExcTag = uint32(v111)
							m.ExcVals[0] = uint64(v112)
							m.ExcPending = 1
						}
					}
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464708, 0, 4)))
		v38 = v36 - int32(1)
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
		if base.Ui32(v38) < base.Ui32((v39-v40)>>(uint(int32(2))%32)) {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v38<<(uint(int32(2))%32))), 0, 4)))
			if v48 != 0 {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 48, 4)))
				v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32) int32)(m, v48, int32(16501840), int32(16501868), l2)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					v111 = int32(m.ExcTag)
					v112 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v115 = F__ZNSt3__26localeD1Ev(m, v10)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
					} else {
						{
							m.ExcTag = uint32(v111)
							m.ExcVals[0] = uint64(v112)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					v59 = int32(27464776)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v59
					v63 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v59, int32(0), 4)))))
					if v63 != int32(-1) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v10 + int32(4)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v10 + int32(12)
						F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, int32(27464776), v10+int32(8), int32(6967))
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							v111 = int32(m.ExcTag)
							v112 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v115 = F__ZNSt3__26localeD1Ev(m, v10)
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
							} else {
								{
									m.ExcTag = uint32(v111)
									m.ExcVals[0] = uint64(v112)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464780, 0, 4)))
							v81 = v79 - int32(1)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
							if base.Ui32(v81) < base.Ui32((v82-v83)>>(uint(int32(2))%32)) {
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v81<<(uint(int32(2))%32))), 0, 4)))
								if v91 != 0 {
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
									v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v91)
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										v111 = int32(m.ExcTag)
										v112 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__26localeD1Ev(m, v10)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v111)
												m.ExcVals[0] = uint64(v112)
												m.ExcPending = 1
											}
										}
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v97
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
										v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v91)
										mBase = m.M
										v103 = m.ExcPending
										if v103 != 0 {
											v111 = int32(m.ExcTag)
											v112 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v115 = F__ZNSt3__26localeD1Ev(m, v10)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
											} else {
												{
													m.ExcTag = uint32(v111)
													m.ExcVals[0] = uint64(v112)
													m.ExcPending = 1
												}
											}
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v102
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
											m.T0[v106].(func(*base.Module, int32, int32))(m, l0, v91)
											mBase = m.M
											v108 = m.ExcPending
											if v108 != 0 {
												v111 = int32(m.ExcTag)
												v112 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v115 = F__ZNSt3__26localeD1Ev(m, v10)
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
												} else {
													{
														m.ExcTag = uint32(v111)
														m.ExcVals[0] = uint64(v112)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v118 = F__ZNSt3__26localeD1Ev(m, v10)
												mBase = m.M
												v119 = m.ExcPending
												if v119 != 0 {
													return
												} else {
													m.G0 = v10 + int32(16)
													return
												}
											}
										}
									}
								} else {
									F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										v111 = int32(m.ExcTag)
										v112 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__26localeD1Ev(m, v10)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v111)
												m.ExcVals[0] = uint64(v112)
												m.ExcPending = 1
											}
										}
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							} else {
								F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									v111 = int32(m.ExcTag)
									v112 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__26localeD1Ev(m, v10)
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v111)
											m.ExcVals[0] = uint64(v112)
											m.ExcPending = 1
										}
									}
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						}
					} else {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464780, 0, 4)))
						v81 = v79 - int32(1)
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
						if base.Ui32(v81) < base.Ui32((v82-v83)>>(uint(int32(2))%32)) {
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v81<<(uint(int32(2))%32))), 0, 4)))
							if v91 != 0 {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 12, 4)))
								v97 = m.T0[v96].(func(*base.Module, int32) int32)(m, v91)
								mBase = m.M
								v98 = m.ExcPending
								if v98 != 0 {
									v111 = int32(m.ExcTag)
									v112 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__26localeD1Ev(m, v10)
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v111)
											m.ExcVals[0] = uint64(v112)
											m.ExcPending = 1
										}
									}
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v97
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
									v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, v91)
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										v111 = int32(m.ExcTag)
										v112 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__26localeD1Ev(m, v10)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v111)
												m.ExcVals[0] = uint64(v112)
												m.ExcPending = 1
											}
										}
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v102
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 4)))
										m.T0[v106].(func(*base.Module, int32, int32))(m, l0, v91)
										mBase = m.M
										v108 = m.ExcPending
										if v108 != 0 {
											v111 = int32(m.ExcTag)
											v112 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v115 = F__ZNSt3__26localeD1Ev(m, v10)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
											} else {
												{
													m.ExcTag = uint32(v111)
													m.ExcVals[0] = uint64(v112)
													m.ExcPending = 1
												}
											}
											return
										} else {
											v118 = F__ZNSt3__26localeD1Ev(m, v10)
											mBase = m.M
											v119 = m.ExcPending
											if v119 != 0 {
												return
											} else {
												m.G0 = v10 + int32(16)
												return
											}
										}
									}
								}
							} else {
								F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									v111 = int32(m.ExcTag)
									v112 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__26localeD1Ev(m, v10)
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v111)
											m.ExcVals[0] = uint64(v112)
											m.ExcPending = 1
										}
									}
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						} else {
							F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								v111 = int32(m.ExcTag)
								v112 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v115 = F__ZNSt3__26localeD1Ev(m, v10)
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
								} else {
									{
										m.ExcTag = uint32(v111)
										m.ExcVals[0] = uint64(v112)
										m.ExcPending = 1
									}
								}
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			} else {
				F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					v111 = int32(m.ExcTag)
					v112 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v115 = F__ZNSt3__26localeD1Ev(m, v10)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
					} else {
						{
							m.ExcTag = uint32(v111)
							m.ExcVals[0] = uint64(v112)
							m.ExcPending = 1
						}
					}
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		} else {
			F__ZNSt3__216__throw_bad_castB8ne200100Ev(m)
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				v111 = int32(m.ExcTag)
				v112 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v115 = F__ZNSt3__26localeD1Ev(m, v10)
				mBase = m.M
				v116 = m.ExcPending
				if v116 != 0 {
				} else {
					{
						m.ExcTag = uint32(v111)
						m.ExcVals[0] = uint64(v112)
						m.ExcPending = 1
					}
				}
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
