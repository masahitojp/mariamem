package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEEC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v30 int32
	_ = v30
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int64
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
	v14 = F__ZNSt3__26localeC2Ev(m, l0+int32(4))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v20 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 8))) = v20
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 8))) = v20
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v20
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v20
		v30 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v30
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v20
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16854028)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(60))), 0, 8))) = v20
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 8))) = v20
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(76))), 0, 8))) = v20
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(84))), 0, 8))) = v20
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 98, 1))) = uint8(v30)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 2))) = uint16(v30)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(32)
		v59 = v8 + int32(12)
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4))) = v60
		if v60 != int32(27462352) {
			v66 = base.AtomicRmwAdd32(m, v60, int32(4), int32(1))
		} else {
		}
		v68 = F__ZNKSt3__26locale9has_facetERNS0_2idE(m, v59, int32(27462544))
		mBase = m.M
		v69 = m.ExcPending
		if v69 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v75 = m.ExcPending
			if v75 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v76 = F__ZNSt3__26localeD1Ev(m, v59)
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				return int32(0)
			} else {
				if v68 != 0 {
					v79 = v8 + int32(8)
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v80
					if v80 != int32(27462352) {
						v86 = base.AtomicRmwAdd32(m, v80, int32(4), int32(1))
					} else {
					}
					v88 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v79, int32(27462544))
					mBase = m.M
					v89 = m.ExcPending
					if v89 != 0 {
						v90 = int32(m.ExcTag)
						v91 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v94 = F__ZNSt3__26localeD1Ev(m, v79)
						mBase = m.M
						v95 = m.ExcPending
						if v95 != 0 {
						} else {
							{
								m.ExcTag = uint32(v90)
								m.ExcVals[0] = uint64(v91)
								m.ExcPending = 1
							}
						}
						v116 = int32(m.ExcTag)
						v117 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
						v122 = F__ZNSt3__26localeD1Ev(m, v14)
						mBase = m.M
						v123 = m.ExcPending
						if v123 != 0 {
						} else {
							{
								m.ExcTag = uint32(v116)
								m.ExcVals[0] = uint64(v117)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v88
						v98 = F__ZNSt3__26localeD1Ev(m, v79)
						mBase = m.M
						v99 = m.ExcPending
						if v99 != 0 {
							v116 = int32(m.ExcTag)
							v117 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
							v122 = F__ZNSt3__26localeD1Ev(m, v14)
							mBase = m.M
							v123 = m.ExcPending
							if v123 != 0 {
							} else {
								{
									m.ExcTag = uint32(v116)
									m.ExcVals[0] = uint64(v117)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 28, 4)))
							v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, v100)
							mBase = m.M
							v104 = m.ExcPending
							if v104 != 0 {
								v116 = int32(m.ExcTag)
								v117 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
								v122 = F__ZNSt3__26localeD1Ev(m, v14)
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
								} else {
									{
										m.ExcTag = uint32(v116)
										m.ExcVals[0] = uint64(v117)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 98, 1))) = uint8(v103)
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4)))
								v112 = m.T0[v111].(func(*base.Module, int32, int32, int32) int32)(m, l0, int32(0), int32(4096))
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									v116 = int32(m.ExcTag)
									v117 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
									v122 = F__ZNSt3__26localeD1Ev(m, v14)
									mBase = m.M
									v123 = m.ExcPending
									if v123 != 0 {
									} else {
										{
											m.ExcTag = uint32(v116)
											m.ExcVals[0] = uint64(v117)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4)))
					v112 = m.T0[v111].(func(*base.Module, int32, int32, int32) int32)(m, l0, int32(0), int32(4096))
					mBase = m.M
					v113 = m.ExcPending
					if v113 != 0 {
						v116 = int32(m.ExcTag)
						v117 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
						v122 = F__ZNSt3__26localeD1Ev(m, v14)
						mBase = m.M
						v123 = m.ExcPending
						if v123 != 0 {
						} else {
							{
								m.ExcTag = uint32(v116)
								m.ExcVals[0] = uint64(v117)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						m.G0 = v8 + int32(16)
						return l0
					}
				}
			}
		}
	}
}
func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16854028)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v6 != 0 {
		v7 = m.G0
		v8 = F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE4syncEv(m, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			v21 = v6
			v22 = int32(m.ExcTag)
			v23 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			if v21 != 0 {
				v26 = F_fclose(m, v21)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return int32(0)
				} else {
					{
						m.ExcTag = uint32(v22)
						m.ExcVals[0] = uint64(v23)
						m.ExcPending = 1
					}
					v31 = int32(m.ExcTag)
					v32 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v31 == int32(1) {
						m.G0 = v7
						v38 = F___cxa_begin_catch(m, int32(v32))
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
								if v53 != int32(1) {
								} else {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									if v56 == int32(0) {
									} else {
										if v56 == int32(0) {
										} else {
											v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v62 == int32(0) {
											} else {
												v66 = F_malloc_usable_size(m, v56)
												mBase = m.M
												v69 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v66))
											}
										}
										F_dlfree(m, v56)
										mBase = m.M
									}
								}
								v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 97, 1))))
								if v72 != int32(1) {
								} else {
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
									if v75 == int32(0) {
									} else {
										if v75 == int32(0) {
										} else {
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v81 == int32(0) {
											} else {
												v85 = F_malloc_usable_size(m, v75)
												mBase = m.M
												v88 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v85))
											}
										}
										F_dlfree(m, v75)
										mBase = m.M
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
								v95 = F__ZNSt3__26localeD1Ev(m, l0+int32(4))
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			} else {
				{
					m.ExcTag = uint32(v22)
					m.ExcVals[0] = uint64(v23)
					m.ExcPending = 1
				}
				v31 = int32(m.ExcTag)
				v32 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v31 == int32(1) {
					m.G0 = v7
					v38 = F___cxa_begin_catch(m, int32(v32))
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						F___cxa_end_catch(m)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
							if v53 != int32(1) {
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								if v56 == int32(0) {
								} else {
									if v56 == int32(0) {
									} else {
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v62 == int32(0) {
										} else {
											v66 = F_malloc_usable_size(m, v56)
											mBase = m.M
											v69 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v66))
										}
									}
									F_dlfree(m, v56)
									mBase = m.M
								}
							}
							v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 97, 1))))
							if v72 != int32(1) {
							} else {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								if v75 == int32(0) {
								} else {
									if v75 == int32(0) {
									} else {
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v81 == int32(0) {
										} else {
											v85 = F_malloc_usable_size(m, v75)
											mBase = m.M
											v88 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v85))
										}
									}
									F_dlfree(m, v75)
									mBase = m.M
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
							v95 = F__ZNSt3__26localeD1Ev(m, l0+int32(4))
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								return int32(0)
							} else {
								return l0
							}
						}
					}
				} else {
					m.ExcPending = 1
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		} else {
			v10 = F_fclose(m, v6)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				v21 = v6
				v22 = int32(m.ExcTag)
				v23 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				if v21 != 0 {
					v26 = F_fclose(m, v21)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						{
							m.ExcTag = uint32(v22)
							m.ExcVals[0] = uint64(v23)
							m.ExcPending = 1
						}
						v31 = int32(m.ExcTag)
						v32 = int64(m.ExcVals[0])
						m.ExcPending = 0
						if v31 == int32(1) {
							m.G0 = v7
							v38 = F___cxa_begin_catch(m, int32(v32))
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v41 = m.ExcPending
								if v41 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v49 = m.ExcPending
									if v49 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
									if v53 != int32(1) {
									} else {
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										if v56 == int32(0) {
										} else {
											if v56 == int32(0) {
											} else {
												v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v62 == int32(0) {
												} else {
													v66 = F_malloc_usable_size(m, v56)
													mBase = m.M
													v69 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v66))
												}
											}
											F_dlfree(m, v56)
											mBase = m.M
										}
									}
									v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 97, 1))))
									if v72 != int32(1) {
									} else {
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
										if v75 == int32(0) {
										} else {
											if v75 == int32(0) {
											} else {
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v81 == int32(0) {
												} else {
													v85 = F_malloc_usable_size(m, v75)
													mBase = m.M
													v88 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v85))
												}
											}
											F_dlfree(m, v75)
											mBase = m.M
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
									v95 = F__ZNSt3__26localeD1Ev(m, l0+int32(4))
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return int32(0)
									} else {
										return l0
									}
								}
							}
						} else {
							m.ExcPending = 1
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				} else {
					{
						m.ExcTag = uint32(v22)
						m.ExcVals[0] = uint64(v23)
						m.ExcPending = 1
					}
					v31 = int32(m.ExcTag)
					v32 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v31 == int32(1) {
						m.G0 = v7
						v38 = F___cxa_begin_catch(m, int32(v32))
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
								if v53 != int32(1) {
								} else {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									if v56 == int32(0) {
									} else {
										if v56 == int32(0) {
										} else {
											v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v62 == int32(0) {
											} else {
												v66 = F_malloc_usable_size(m, v56)
												mBase = m.M
												v69 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v66))
											}
										}
										F_dlfree(m, v56)
										mBase = m.M
									}
								}
								v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 97, 1))))
								if v72 != int32(1) {
								} else {
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
									if v75 == int32(0) {
									} else {
										if v75 == int32(0) {
										} else {
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v81 == int32(0) {
											} else {
												v85 = F_malloc_usable_size(m, v75)
												mBase = m.M
												v88 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v85))
											}
										}
										F_dlfree(m, v75)
										mBase = m.M
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
								v95 = F__ZNSt3__26localeD1Ev(m, l0+int32(4))
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			} else {
				v12 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v12
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
				v19 = m.T0[v18].(func(*base.Module, int32, int32, int32) int32)(m, l0, v12, v12)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					v21 = v12
					v22 = int32(m.ExcTag)
					v23 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					if v21 != 0 {
						v26 = F_fclose(m, v21)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							{
								m.ExcTag = uint32(v22)
								m.ExcVals[0] = uint64(v23)
								m.ExcPending = 1
							}
							v31 = int32(m.ExcTag)
							v32 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v31 == int32(1) {
								m.G0 = v7
								v38 = F___cxa_begin_catch(m, int32(v32))
								mBase = m.M
								v39 = m.ExcPending
								if v39 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v49 = m.ExcPending
									if v49 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									F___cxa_end_catch(m)
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										m.ExcPending = 0
										m.G0 = v7
										F__ZSt9terminatev(m)
										mBase = m.M
										v49 = m.ExcPending
										if v49 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
										if v53 != int32(1) {
										} else {
											v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
											if v56 == int32(0) {
											} else {
												if v56 == int32(0) {
												} else {
													v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v62 == int32(0) {
													} else {
														v66 = F_malloc_usable_size(m, v56)
														mBase = m.M
														v69 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v66))
													}
												}
												F_dlfree(m, v56)
												mBase = m.M
											}
										}
										v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 97, 1))))
										if v72 != int32(1) {
										} else {
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
											if v75 == int32(0) {
											} else {
												if v75 == int32(0) {
												} else {
													v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v81 == int32(0) {
													} else {
														v85 = F_malloc_usable_size(m, v75)
														mBase = m.M
														v88 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v85))
													}
												}
												F_dlfree(m, v75)
												mBase = m.M
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
										v95 = F__ZNSt3__26localeD1Ev(m, l0+int32(4))
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return int32(0)
										} else {
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						}
					} else {
						{
							m.ExcTag = uint32(v22)
							m.ExcVals[0] = uint64(v23)
							m.ExcPending = 1
						}
						v31 = int32(m.ExcTag)
						v32 = int64(m.ExcVals[0])
						m.ExcPending = 0
						if v31 == int32(1) {
							m.G0 = v7
							v38 = F___cxa_begin_catch(m, int32(v32))
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v41 = m.ExcPending
								if v41 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v49 = m.ExcPending
									if v49 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
									if v53 != int32(1) {
									} else {
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										if v56 == int32(0) {
										} else {
											if v56 == int32(0) {
											} else {
												v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v62 == int32(0) {
												} else {
													v66 = F_malloc_usable_size(m, v56)
													mBase = m.M
													v69 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v66))
												}
											}
											F_dlfree(m, v56)
											mBase = m.M
										}
									}
									v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 97, 1))))
									if v72 != int32(1) {
									} else {
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
										if v75 == int32(0) {
										} else {
											if v75 == int32(0) {
											} else {
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v81 == int32(0) {
												} else {
													v85 = F_malloc_usable_size(m, v75)
													mBase = m.M
													v88 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v85))
												}
											}
											F_dlfree(m, v75)
											mBase = m.M
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
									v95 = F__ZNSt3__26localeD1Ev(m, l0+int32(4))
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return int32(0)
									} else {
										return l0
									}
								}
							}
						} else {
							m.ExcPending = 1
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				} else {
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
					if v53 != int32(1) {
					} else {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						if v56 == int32(0) {
						} else {
							if v56 == int32(0) {
							} else {
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v62 == int32(0) {
								} else {
									v66 = F_malloc_usable_size(m, v56)
									mBase = m.M
									v69 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v66))
								}
							}
							F_dlfree(m, v56)
							mBase = m.M
						}
					}
					v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 97, 1))))
					if v72 != int32(1) {
					} else {
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						if v75 == int32(0) {
						} else {
							if v75 == int32(0) {
							} else {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v81 == int32(0) {
								} else {
									v85 = F_malloc_usable_size(m, v75)
									mBase = m.M
									v88 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v85))
								}
							}
							F_dlfree(m, v75)
							mBase = m.M
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
					v95 = F__ZNSt3__26localeD1Ev(m, l0+int32(4))
					mBase = m.M
					v96 = m.ExcPending
					if v96 != 0 {
						return int32(0)
					} else {
						return l0
					}
				}
			}
		}
	} else {
		v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
		if v53 != int32(1) {
		} else {
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if v56 == int32(0) {
			} else {
				if v56 == int32(0) {
				} else {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v62 == int32(0) {
					} else {
						v66 = F_malloc_usable_size(m, v56)
						mBase = m.M
						v69 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v66))
					}
				}
				F_dlfree(m, v56)
				mBase = m.M
			}
		}
		v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 97, 1))))
		if v72 != int32(1) {
		} else {
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
			if v75 == int32(0) {
			} else {
				if v75 == int32(0) {
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v81 == int32(0) {
					} else {
						v85 = F_malloc_usable_size(m, v75)
						mBase = m.M
						v88 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v85))
					}
				}
				F_dlfree(m, v75)
				mBase = m.M
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
		v95 = F__ZNSt3__26localeD1Ev(m, l0+int32(4))
		mBase = m.M
		v96 = m.ExcPending
		if v96 != 0 {
			return int32(0)
		} else {
			return l0
		}
	}
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE3getEPclc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v220 int32
	_ = v220
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	v21 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v14+int32(11), l0, int32(1))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
	if v25 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if l2 <= int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v208 = l1
	goto L5
L5:
	;
	if int32(0) < l2 {
		goto L57
	} else {
		goto L58
	}
L6:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198-int32(12))), 0, 4)))
	v202 = l0 + v201
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 16, 4)))
	F__ZNSt3__28ios_base5clearEj(m, v202, v203|v190)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L1
	} else {
		goto L56
	}
L7:
	;
	v188 = l1
	v190 = int32(4)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v33 = l2 - int32(1)
	if v31 < v33 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v185 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))) = uint8(v185)
	v188 = v174
	v190 = v184
	goto L6
L11:
	;
	v36 = l0 + int32(24)
	v40 = l1
	goto L14
L12:
	;
	v160 = l1
	v163 = v31
	v165 = v5
	goto L13
L13:
	;
	if v163 != 0 {
		goto L53
	} else {
		goto L54
	}
L14:
	;
	goto L20
L15:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v160 = v153
	v163 = v158
	v165 = v156
	goto L13
L16:
	;
	goto L15
L17:
	;
	if v151 < v33 {
		v40 = v82
		goto L14
	} else {
		goto L52
	}
L18:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v151 = v150
	goto L17
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4))) = v89 + int32(1)
	v151 = v80
	goto L17
L20:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50-int32(12))), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v53)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 12, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4)))
	if v56 == v57 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v101 = int32(m.ExcTag)
	v102 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if v101 == int32(1) {
		goto L35
	} else {
		goto L36
	}
L23:
	;
	if l3&int32(255) == v68&int32(255) {
		v153 = v40
		v156 = v5
		goto L16
	} else {
		goto L29
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v40
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 36, 4)))
	v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v55)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	v68 = v67
	goto L23
L27:
	;
	if v62 != int32(-1) {
		v68 = v62
		goto L23
	} else {
		goto L28
	}
L28:
	;
	v153 = v40
	v156 = int32(2)
	goto L16
L29:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v68)
	v73 = int32(2147483647)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v74 != v73 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v78 = v74 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v78
	v80 = v78
	goto L32
L31:
	;
	v80 = v73
	goto L32
L32:
	;
	v82 = v40 + int32(1)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83-int32(12))), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v86)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 16, 4)))
	if v89 != v90 {
		goto L19
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v82
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 40, 4)))
	v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v88)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L22
	} else {
		goto L34
	}
L34:
	;
	goto L18
L35:
	;
	m.G0 = v14
	v108 = F___cxa_begin_catch(m, int32(v102))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L1
	} else {
		goto L37
	}
L36:
	;
	m.ExcPending = 1
	goto L1
L37:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v112 = v110 - int32(12)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = l0 + v113
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
	v116 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4))) = v115 | v116
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v119)), 20, 1))))
	if v121&v116 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v125 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v125)
	goto L42
L40:
	;
	goto L41
L41:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L1
	} else {
		goto L51
	}
L42:
	;
	F___cxa_rethrow(m)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v129 = int32(m.ExcTag)
	v130 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	goto L46
L45:
	;
	goto L38
L46:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	{
		m.ExcTag = uint32(v129)
		m.ExcVals[0] = uint64(v130)
		m.ExcPending = 1
	}
	goto L1
L48:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L1
	} else {
		goto L50
	}
L49:
	;
	goto L47
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L51:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v174 = v144
	v184 = int32(1)
	goto L10
L52:
	;
	v153 = v82
	v156 = v5
	goto L16
L53:
	;
	v172 = v165
	goto L55
L54:
	;
	v172 = v165 | int32(4)
	goto L55
L55:
	;
	v174 = v160
	v184 = v172
	goto L10
L56:
	;
	v208 = v188
	goto L5
L57:
	;
	v220 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v220)
	goto L59
L58:
	;
	goto L59
L59:
	;
	m.G0 = v14 + int32(16)
	return l0
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE4syncEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v13 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v8+int32(15), l0, int32(1))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(12))), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v20)), 24, 4)))
		if v22 == int32(0) {
			v96 = int32(-1)
			m.G0 = v8 + int32(16)
			return v96
		} else {
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))))
			if v26 != int32(1) {
				v96 = int32(0)
				m.G0 = v8 + int32(16)
				return v96
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
				v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, v22)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					v34 = int32(m.ExcTag)
					v35 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v34 == int32(1) {
						m.G0 = v8
						v41 = F___cxa_begin_catch(m, int32(v35))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return int32(0)
						} else {
							v43 = int32(1)
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v46 = v44 - int32(12)
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
							v48 = l0 + v47
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4))) = v49 | v43
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v53)), 20, 1))))
							if v55&v43 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									v60 = int32(m.ExcTag)
									v61 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v71 = m.ExcPending
										if v71 != 0 {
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
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									v83 = v43
									v85 = int32(0)
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86-int32(12))), 0, 4)))
									v90 = l0 + v89
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v90, v91|v83)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										return int32(0)
									} else {
										v96 = v85
										m.G0 = v8 + int32(16)
										return v96
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v77 = int32(-1)
					v80 = base.B2i32(v32 == v77)
					if v32 == v77 {
						v81 = v77
					} else {
						v81 = int32(0)
					}
					v83 = v80
					v85 = v81
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86-int32(12))), 0, 4)))
					v90 = l0 + v89
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4)))
					F__ZNSt3__28ios_base5clearEj(m, v90, v91|v83)
					mBase = m.M
					v94 = m.ExcPending
					if v94 != 0 {
						return int32(0)
					} else {
						v96 = v85
						m.G0 = v8 + int32(16)
						return v96
					}
				}
			}
		}
	}
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE5ungetEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = v10 - int32(12)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v13)), 16, 4)))
	v21 = v19 & int32(-3)
	F__ZNSt3__28ios_base5clearEj(m, l0+v16, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		v29 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v8+int32(15), l0, int32(1))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))))
			if v31 == int32(1) {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34-int32(12))), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v37)), 24, 4)))
				if v39 == int32(0) {
					v104 = v21 | int32(1)
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-int32(12))), 0, 4)))
					v110 = l0 + v109
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4)))
					F__ZNSt3__28ios_base5clearEj(m, v110, v111|v104)
					mBase = m.M
					v114 = m.ExcPending
					if v114 != 0 {
						return int32(0)
					} else {
						m.G0 = v8 + int32(16)
						return l0
					}
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
					if v42 != v43 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v42 - int32(1)
						v104 = v21
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-int32(12))), 0, 4)))
						v110 = l0 + v109
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v110, v111|v104)
						mBase = m.M
						v114 = m.ExcPending
						if v114 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
						v48 = m.T0[v47].(func(*base.Module, int32, int32) int32)(m, v39, int32(-1))
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							v50 = int32(m.ExcTag)
							v51 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v50 == int32(1) {
								m.G0 = v8
								v57 = F___cxa_begin_catch(m, int32(v51))
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v61 = v59 - int32(12)
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
									v63 = l0 + v62
									v64 = int32(1)
									v65 = v21 | v64
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4))) = v65 | v66
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
									v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v69)), 20, 1))))
									if v71&v64 != 0 {
										F___cxa_rethrow(m)
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											v76 = int32(m.ExcTag)
											v77 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											F___cxa_end_catch(m)
											mBase = m.M
											v81 = m.ExcPending
											if v81 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v87 = m.ExcPending
												if v87 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v76)
													m.ExcVals[0] = uint64(v77)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											return int32(0)
										} else {
											v104 = v65
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-int32(12))), 0, 4)))
											v110 = l0 + v109
											v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4)))
											F__ZNSt3__28ios_base5clearEj(m, v110, v111|v104)
											mBase = m.M
											v114 = m.ExcPending
											if v114 != 0 {
												return int32(0)
											} else {
												m.G0 = v8 + int32(16)
												return l0
											}
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							if v48 != int32(-1) {
								v104 = v21
							} else {
								v104 = v21 | int32(1)
							}
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-int32(12))), 0, 4)))
							v110 = l0 + v109
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4)))
							F__ZNSt3__28ios_base5clearEj(m, v110, v111|v104)
							mBase = m.M
							v114 = m.ExcPending
							if v114 != 0 {
								return int32(0)
							} else {
								m.G0 = v8 + int32(16)
								return l0
							}
						}
					}
				}
			} else {
				v104 = v21 | int32(4)
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-int32(12))), 0, 4)))
				v110 = l0 + v109
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 4)))
				F__ZNSt3__28ios_base5clearEj(m, v110, v111|v104)
				mBase = m.M
				v114 = m.ExcPending
				if v114 != 0 {
					return int32(0)
				} else {
					m.G0 = v8 + int32(16)
					return l0
				}
			}
		}
	}
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE7getlineEPclc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int64
	_ = v143
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	v20 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v13+int32(11), l0, int32(1))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 11, 1))))
	if v24 != int32(1) {
		v170 = l1
		v174 = v5
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if int32(0) < l2 {
		goto L53
	} else {
		goto L54
	}
L4:
	;
	v30 = l0 + int32(24)
	v34 = l1
	goto L5
L5:
	;
	goto L9
L7:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v163 == int32(2147483647) {
		v34 = v93
		goto L5
	} else {
		goto L52
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 12, 4))) = v100 + int32(1)
	goto L7
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43-int32(12))), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v46)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
	if v49 == v50 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v112 = int32(m.ExcTag)
	v113 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if v112 == int32(1) {
		goto L32
	} else {
		goto L33
	}
L12:
	;
	if v61&int32(255) == l3&int32(255) {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v34
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 36, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v48)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	v61 = v60
	goto L12
L16:
	;
	if v55 != int32(-1) {
		v61 = v55
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v170 = v34
	v174 = int32(2)
	goto L3
L18:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-int32(12))), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68)), 24, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if v71 == v72 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	goto L20
L20:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if l2-int32(1) <= v88 {
		goto L27
	} else {
		goto L28
	}
L21:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v82 == int32(2147483647) {
		v170 = v34
		v174 = v5
		goto L3
	} else {
		goto L26
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v34
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 40, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v70)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L11
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))) = v71 + int32(1)
	goto L21
L25:
	;
	goto L21
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v82 + int32(1)
	v170 = v34
	v174 = v5
	goto L3
L27:
	;
	v170 = v34
	v174 = int32(4)
	goto L3
L28:
	;
	goto L29
L29:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))) = uint8(v61)
	v93 = v34 + int32(1)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94-int32(12))), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v97)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 12, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
	if v100 != v101 {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v93
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 40, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32) int32)(m, v99)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L11
	} else {
		goto L31
	}
L31:
	;
	goto L7
L32:
	;
	m.G0 = v13
	v119 = F___cxa_begin_catch(m, int32(v113))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L1
	} else {
		goto L34
	}
L33:
	;
	m.ExcPending = 1
	goto L1
L34:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v123 = v121 - int32(12)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v125 = l0 + v124
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
	v127 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4))) = v126 | v127
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v130)), 20, 1))))
	if v132&v127 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	if int32(0) < l2 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L38
L38:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L1
	} else {
		goto L51
	}
L39:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v138 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))) = uint8(v138)
	goto L41
L40:
	;
	goto L41
L41:
	;
	goto L42
L42:
	;
	F___cxa_rethrow(m)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v142 = int32(m.ExcTag)
	v143 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	goto L46
L45:
	;
	goto L35
L46:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	{
		m.ExcTag = uint32(v142)
		m.ExcVals[0] = uint64(v143)
		m.ExcPending = 1
	}
	goto L1
L48:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L1
	} else {
		goto L50
	}
L49:
	;
	goto L47
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L51:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v170 = v158
	v174 = int32(1)
	goto L3
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v163 + int32(1)
	v34 = v93
	goto L5
L53:
	;
	v181 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v181)
	goto L55
L54:
	;
	goto L55
L55:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183-int32(12))), 0, 4)))
	v187 = l0 + v186
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 16, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v191 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v192 = v174
	goto L58
L57:
	;
	v192 = v174 | int32(4)
	goto L58
L58:
	;
	F__ZNSt3__28ios_base5clearEj(m, v187, v188|v192)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L1
	} else {
		goto L59
	}
L59:
	;
	m.G0 = v13 + int32(16)
	return l0
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6ignoreEli(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v4
	v18 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v11+int32(15), l0, int32(1))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	if v22 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	goto L8
L4:
	;
	goto L5
L5:
	;
	m.G0 = v11 + int32(16)
	return l0
L6:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171-int32(12))), 0, 4)))
	v175 = l0 + v174
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 16, 4)))
	F__ZNSt3__28ios_base5clearEj(m, v175, v176|v169)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L1
	} else {
		goto L55
	}
L7:
	;
	v169 = int32(2)
	goto L6
L8:
	;
	if l1 == int32(2147483647) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v112 = int32(m.ExcTag)
	v113 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if v112 == int32(1) {
		goto L38
	} else {
		goto L39
	}
L11:
	;
	goto L14
L12:
	;
	goto L13
L13:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if l1 <= v64 {
		v169 = v4
		goto L6
	} else {
		goto L26
	}
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-int32(12))), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24)+v40)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	if v43 == v44 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v169 = v4
	goto L6
L16:
	;
	if v54 == int32(-1) {
		goto L7
	} else {
		goto L21
	}
L17:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, v42)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L10
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v43 + int32(4)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v54 = v53
	goto L16
L20:
	;
	v54 = v48
	goto L16
L21:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v57 != int32(2147483647) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v57 + int32(1)
	goto L24
L23:
	;
	goto L24
L24:
	;
	if l2 != v54 {
		goto L14
	} else {
		goto L25
	}
L25:
	;
	goto L15
L26:
	;
	goto L27
L27:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76-int32(12))), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24)+v79)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16, 4)))
	if v82 == v83 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v169 = v4
	goto L6
L29:
	;
	if v93 == int32(-1) {
		goto L7
	} else {
		goto L34
	}
L30:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 40, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32) int32)(m, v81)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L10
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4))) = v82 + int32(4)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v93 = v92
	goto L29
L33:
	;
	v93 = v87
	goto L29
L34:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v96 == int32(2147483647) {
		v169 = v4
		goto L6
	} else {
		goto L35
	}
L35:
	;
	v100 = v96 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v100
	if l2 == v93 {
		v169 = v4
		goto L6
	} else {
		goto L36
	}
L36:
	;
	if v100 < l1 {
		goto L27
	} else {
		goto L37
	}
L37:
	;
	goto L28
L38:
	;
	m.G0 = v11
	v119 = F___cxa_begin_catch(m, int32(v113))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L1
	} else {
		goto L40
	}
L39:
	;
	m.ExcPending = 1
	goto L1
L40:
	;
	v121 = int32(1)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v124 = v122 - int32(12)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v126 = l0 + v125
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 4))) = v127 | v121
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v131)), 20, 1))))
	if v133&v121 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	goto L45
L43:
	;
	goto L44
L44:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L1
	} else {
		goto L54
	}
L45:
	;
	F___cxa_rethrow(m)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v138 = int32(m.ExcTag)
	v139 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	goto L49
L48:
	;
	goto L41
L49:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	{
		m.ExcTag = uint32(v138)
		m.ExcVals[0] = uint64(v139)
		m.ExcPending = 1
	}
	goto L1
L51:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L1
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	v169 = v121
	goto L6
L55:
	;
	goto L5
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEErsERi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22-int32(12))), 0, 4)))
			v29 = F__ZNSt3__26localeC1ERKS0_(m, v8, l0+v25+int32(28))
			mBase = m.M
			v31 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8, int32(27462208))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				v50 = int32(m.ExcTag)
				v51 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v54 = F__ZNSt3__26localeD1Ev(m, v8)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
				} else {
					{
						m.ExcTag = uint32(v50)
						m.ExcVals[0] = uint64(v51)
						m.ExcPending = 1
					}
				}
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v57 == int32(1) {
					m.G0 = v8
					v64 = F___cxa_begin_catch(m, int32(v58))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v67 = int32(1)
						v68 = v66 | v67
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v68
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v72 = v70 - int32(12)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
						v74 = l0 + v73
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = v75 | v68
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v78)), 20, 1))))
						if v80&v67 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								v85 = int32(m.ExcTag)
								v86 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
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
									{
										m.ExcTag = uint32(v85)
										m.ExcVals[0] = uint64(v86)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v99 = m.ExcPending
							if v99 != 0 {
								return int32(0)
							} else {
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108-int32(12))), 0, 4)))
								v112 = l0 + v111
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4)))
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v112, v113|v114)
								mBase = m.M
								v117 = m.ExcPending
								if v117 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v34 = int32(12)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33-v34)), 0, 4)))
				v37 = l0 + v36
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
				v46 = m.T0[v45].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v31, v38, int32(0), v37, v8+v34, v8+int32(4))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					v50 = int32(m.ExcTag)
					v51 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v54 = F__ZNSt3__26localeD1Ev(m, v8)
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
					} else {
						{
							m.ExcTag = uint32(v50)
							m.ExcVals[0] = uint64(v51)
							m.ExcPending = 1
						}
					}
					v57 = int32(m.ExcTag)
					v58 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v57 == int32(1) {
						m.G0 = v8
						v64 = F___cxa_begin_catch(m, int32(v58))
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v67 = int32(1)
							v68 = v66 | v67
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v68
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v72 = v70 - int32(12)
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
							v74 = l0 + v73
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = v75 | v68
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
							v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v78)), 20, 1))))
							if v80&v67 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									v85 = int32(m.ExcTag)
									v86 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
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
										{
											m.ExcTag = uint32(v85)
											m.ExcVals[0] = uint64(v86)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v99 = m.ExcPending
								if v99 != 0 {
									return int32(0)
								} else {
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108-int32(12))), 0, 4)))
									v112 = l0 + v111
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4)))
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v112, v113|v114)
									mBase = m.M
									v117 = m.ExcPending
									if v117 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v101 = F__ZNSt3__26localeD1Ev(m, v8)
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						return int32(0)
					} else {
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v103
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108-int32(12))), 0, 4)))
						v112 = l0 + v111
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4)))
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v112, v113|v114)
						mBase = m.M
						v117 = m.ExcPending
						if v117 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE3putEc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	v2 = l1
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_(m, v8+int32(8), l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		v63 = int32(m.ExcTag)
		v64 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v63 == int32(1) {
			m.G0 = v8
			v70 = F___cxa_begin_catch(m, int32(v64))
			mBase = m.M
			v73 = m.ExcPending
			if v73 != 0 {
				return int32(0)
			} else {
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74-int32(12))), 0, 4)))
				F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v77)
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					v81 = int32(m.ExcTag)
					v82 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					F___cxa_end_catch(m)
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v81)
							m.ExcVals[0] = uint64(v82)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					F___cxa_end_catch(m)
					mBase = m.M
					v95 = m.ExcPending
					if v95 != 0 {
						return int32(0)
					} else {
						m.G0 = v8 + int32(16)
						return l0
					}
				}
			}
		} else {
			m.ExcPending = 1
			return int32(0)
		}
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 1))))
		if v14 != int32(1) {
			v101 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
			mBase = m.M
			v102 = m.ExcPending
			if v102 != 0 {
				return int32(0)
			} else {
				m.G0 = v8 + int32(16)
				return l0
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17-int32(12))), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v20)), 24, 4)))
			if v22 != 0 {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4)))
				if v23 != v24 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 4))) = v23 + int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v2)
					v101 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						return int32(0)
					} else {
						m.G0 = v8 + int32(16)
						return l0
					}
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 4)))
					v34 = m.T0[v33].(func(*base.Module, int32, int32) int32)(m, v22, v2&int32(255))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						v52 = int32(m.ExcTag)
						v53 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v58 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
						} else {
							{
								m.ExcTag = uint32(v52)
								m.ExcVals[0] = uint64(v53)
								m.ExcPending = 1
							}
						}
						v63 = int32(m.ExcTag)
						v64 = int64(m.ExcVals[0])
						m.ExcPending = 0
						if v63 == int32(1) {
							m.G0 = v8
							v70 = F___cxa_begin_catch(m, int32(v64))
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74-int32(12))), 0, 4)))
								F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v77)
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
									v81 = int32(m.ExcTag)
									v82 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v81)
											m.ExcVals[0] = uint64(v82)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									F___cxa_end_catch(m)
									mBase = m.M
									v95 = m.ExcPending
									if v95 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						} else {
							m.ExcPending = 1
							return int32(0)
						}
					} else {
						if v34 != int32(-1) {
							v101 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
							mBase = m.M
							v102 = m.ExcPending
							if v102 != 0 {
								return int32(0)
							} else {
								m.G0 = v8 + int32(16)
								return l0
							}
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38-int32(12))), 0, 4)))
							v43 = v41
							v44 = v43 + l0
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
							F__ZNSt3__28ios_base5clearEj(m, v44, v45|int32(1))
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								v52 = int32(m.ExcTag)
								v53 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								v58 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
								} else {
									{
										m.ExcTag = uint32(v52)
										m.ExcVals[0] = uint64(v53)
										m.ExcPending = 1
									}
								}
								v63 = int32(m.ExcTag)
								v64 = int64(m.ExcVals[0])
								m.ExcPending = 0
								if v63 == int32(1) {
									m.G0 = v8
									v70 = F___cxa_begin_catch(m, int32(v64))
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74-int32(12))), 0, 4)))
										F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v77)
										mBase = m.M
										v80 = m.ExcPending
										if v80 != 0 {
											v81 = int32(m.ExcTag)
											v82 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											F___cxa_end_catch(m)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v92 = m.ExcPending
												if v92 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v81)
													m.ExcVals[0] = uint64(v82)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											F___cxa_end_catch(m)
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												return int32(0)
											} else {
												m.G0 = v8 + int32(16)
												return l0
											}
										}
									}
								} else {
									m.ExcPending = 1
									return int32(0)
								}
							} else {
								v101 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
								mBase = m.M
								v102 = m.ExcPending
								if v102 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				}
			} else {
				v43 = v20
				v44 = v43 + l0
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 4)))
				F__ZNSt3__28ios_base5clearEj(m, v44, v45|int32(1))
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v63 = int32(m.ExcTag)
					v64 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v63 == int32(1) {
						m.G0 = v8
						v70 = F___cxa_begin_catch(m, int32(v64))
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return int32(0)
						} else {
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74-int32(12))), 0, 4)))
							F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v77)
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								v81 = int32(m.ExcTag)
								v82 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v81)
										m.ExcVals[0] = uint64(v82)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v95 = m.ExcPending
								if v95 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v101 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						return int32(0)
					} else {
						m.G0 = v8 + int32(16)
						return l0
					}
				}
			}
		}
	}
}
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	v4 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v4)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6-int32(12))), 0, 4)))
	v10 = l1 + v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	if v11 == v4 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4)))
		if v14 != 0 {
			v15 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE5flushEv(m, v14)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				v19 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v19)
				return l0
			}
		} else {
			v19 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v19)
			return l0
		}
	} else {
		return l0
	}
}
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v68 int32
	_ = v68
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6-int32(12))), 0, 4)))
	v10 = v5 + v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if v11 == int32(0) {
		return l0
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
		if v14 != 0 {
			return l0
		} else {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 5, 1))))
			if v15&int32(32) == int32(0) {
				return l0
			} else {
				v20 = F___cxa_uncaught_exceptions(m)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if v20 != 0 {
						return l0
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25-int32(12))), 0, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v28)), 24, 4)))
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4)))
						v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v30)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							v49 = int32(m.ExcTag)
							v50 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v49 == int32(1) {
								m.G0 = v4
								v56 = F___cxa_begin_catch(m, int32(v50))
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									m.ExcPending = 0
									m.G0 = v4
									F__ZSt9terminatev(m)
									mBase = m.M
									v68 = m.ExcPending
									if v68 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									F___cxa_end_catch(m)
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										m.ExcPending = 0
										m.G0 = v4
										F__ZSt9terminatev(m)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										return l0
									}
								}
							} else {
								m.ExcPending = 1
								m.ExcPending = 0
								m.G0 = v4
								F__ZSt9terminatev(m)
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						} else {
							if v33 != int32(-1) {
								return l0
							} else {
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
								v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38-int32(12))), 0, 4)))
								v42 = v37 + v41
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v42, v43|int32(1))
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									v49 = int32(m.ExcTag)
									v50 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v49 == int32(1) {
										m.G0 = v4
										v56 = F___cxa_begin_catch(m, int32(v50))
										mBase = m.M
										v57 = m.ExcPending
										if v57 != 0 {
											m.ExcPending = 0
											m.G0 = v4
											F__ZSt9terminatev(m)
											mBase = m.M
											v68 = m.ExcPending
											if v68 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											F___cxa_end_catch(m)
											mBase = m.M
											v59 = m.ExcPending
											if v59 != 0 {
												m.ExcPending = 0
												m.G0 = v4
												F__ZSt9terminatev(m)
												mBase = m.M
												v68 = m.ExcPending
												if v68 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												return l0
											}
										}
									} else {
										m.ExcPending = 1
										m.ExcPending = 0
										m.G0 = v4
										F__ZSt9terminatev(m)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									}
								} else {
									return l0
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IbEERS3_T_(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_(m, v10+int32(4), l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		v122 = int32(m.ExcTag)
		v123 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v122 == int32(1) {
			m.G0 = v10
			v129 = F___cxa_begin_catch(m, int32(v123))
			mBase = m.M
			v132 = m.ExcPending
			if v132 != 0 {
				return int32(0)
			} else {
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
				F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					v140 = int32(m.ExcTag)
					v141 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F___cxa_end_catch(m)
					mBase = m.M
					v145 = m.ExcPending
					if v145 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v151 = m.ExcPending
						if v151 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v140)
							m.ExcVals[0] = uint64(v141)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					F___cxa_end_catch(m)
					mBase = m.M
					v154 = m.ExcPending
					if v154 != 0 {
						return int32(0)
					} else {
						m.G0 = v10 + int32(16)
						return l0
					}
				}
			}
		} else {
			m.ExcPending = 1
			return int32(0)
		}
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
		if v16 != int32(1) {
			v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
			mBase = m.M
			v163 = m.ExcPending
			if v163 != 0 {
				return int32(0)
			} else {
				m.G0 = v10 + int32(16)
				return l0
			}
		} else {
			v19 = int32(12)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-v19)), 0, 4)))
			v28 = F__ZNSt3__26localeC1ERKS0_(m, v10+v19, l0+v24+int32(28))
			mBase = m.M
			v32 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27462216))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				v34 = int32(m.ExcTag)
				v35 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v40 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
				} else {
					{
						m.ExcTag = uint32(v34)
						m.ExcVals[0] = uint64(v35)
						m.ExcPending = 1
					}
				}
				v109 = int32(m.ExcTag)
				v110 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
				mBase = m.M
				v116 = m.ExcPending
				if v116 != 0 {
				} else {
					{
						m.ExcTag = uint32(v109)
						m.ExcVals[0] = uint64(v110)
						m.ExcPending = 1
					}
				}
				v122 = int32(m.ExcTag)
				v123 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v122 == int32(1) {
					m.G0 = v10
					v129 = F___cxa_begin_catch(m, int32(v123))
					mBase = m.M
					v132 = m.ExcPending
					if v132 != 0 {
						return int32(0)
					} else {
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
						F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
						mBase = m.M
						v139 = m.ExcPending
						if v139 != 0 {
							v140 = int32(m.ExcTag)
							v141 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							F___cxa_end_catch(m)
							mBase = m.M
							v145 = m.ExcPending
							if v145 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v151 = m.ExcPending
								if v151 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v140)
									m.ExcVals[0] = uint64(v141)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v154 = m.ExcPending
							if v154 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(16)
								return l0
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v45 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					v109 = int32(m.ExcTag)
					v110 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
					} else {
						{
							m.ExcTag = uint32(v109)
							m.ExcVals[0] = uint64(v110)
							m.ExcPending = 1
						}
					}
					v122 = int32(m.ExcTag)
					v123 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v122 == int32(1) {
						m.G0 = v10
						v129 = F___cxa_begin_catch(m, int32(v123))
						mBase = m.M
						v132 = m.ExcPending
						if v132 != 0 {
							return int32(0)
						} else {
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
							F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
							mBase = m.M
							v139 = m.ExcPending
							if v139 != 0 {
								v140 = int32(m.ExcTag)
								v141 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								F___cxa_end_catch(m)
								mBase = m.M
								v145 = m.ExcPending
								if v145 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v151 = m.ExcPending
									if v151 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v140)
										m.ExcVals[0] = uint64(v141)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v154 = m.ExcPending
								if v154 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47-int32(12))), 0, 4)))
					v51 = l0 + v50
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4)))
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))))
					if v53 == int32(1) {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4)))
						v89 = v56
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4)))
						v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v32, v52, v51, base.I32_extend8_s(v89), l1)
						mBase = m.M
						v94 = m.ExcPending
						if v94 != 0 {
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
							}
							v122 = int32(m.ExcTag)
							v123 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v122 == int32(1) {
								m.G0 = v10
								v129 = F___cxa_begin_catch(m, int32(v123))
								mBase = m.M
								v132 = m.ExcPending
								if v132 != 0 {
									return int32(0)
								} else {
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										v140 = int32(m.ExcTag)
										v141 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v151 = m.ExcPending
											if v151 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v140)
												m.ExcVals[0] = uint64(v141)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v154 = m.ExcPending
										if v154 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							if v93 != 0 {
								v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v163 = m.ExcPending
								if v163 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							} else {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(12))), 0, 4)))
								v99 = l0 + v98
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v99, v100|int32(5))
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									v109 = int32(m.ExcTag)
									v110 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
									}
									v122 = int32(m.ExcTag)
									v123 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v122 == int32(1) {
										m.G0 = v10
										v129 = F___cxa_begin_catch(m, int32(v123))
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
											mBase = m.M
											v139 = m.ExcPending
											if v139 != 0 {
												v140 = int32(m.ExcTag)
												v141 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v151 = m.ExcPending
													if v151 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v140)
														m.ExcVals[0] = uint64(v141)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v154 = m.ExcPending
												if v154 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v163 = m.ExcPending
									if v163 != 0 {
										return int32(0)
									} else {
										m.G0 = v10 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						v61 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(12), v51+int32(28))
						mBase = m.M
						v65 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27462536))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							v73 = int32(m.ExcTag)
							v74 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
							}
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
							}
							v122 = int32(m.ExcTag)
							v123 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v122 == int32(1) {
								m.G0 = v10
								v129 = F___cxa_begin_catch(m, int32(v123))
								mBase = m.M
								v132 = m.ExcPending
								if v132 != 0 {
									return int32(0)
								} else {
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										v140 = int32(m.ExcTag)
										v141 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v151 = m.ExcPending
											if v151 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v140)
												m.ExcVals[0] = uint64(v141)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v154 = m.ExcPending
										if v154 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 4)))
							v70 = m.T0[v69].(func(*base.Module, int32, int32) int32)(m, v65, int32(32))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
								}
								v109 = int32(m.ExcTag)
								v110 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
								}
								v122 = int32(m.ExcTag)
								v123 = int64(m.ExcVals[0])
								m.ExcPending = 0
								if v122 == int32(1) {
									m.G0 = v10
									v129 = F___cxa_begin_catch(m, int32(v123))
									mBase = m.M
									v132 = m.ExcPending
									if v132 != 0 {
										return int32(0)
									} else {
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
										F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
											v140 = int32(m.ExcTag)
											v141 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											F___cxa_end_catch(m)
											mBase = m.M
											v145 = m.ExcPending
											if v145 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v151 = m.ExcPending
												if v151 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v140)
													m.ExcVals[0] = uint64(v141)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											F___cxa_end_catch(m)
											mBase = m.M
											v154 = m.ExcPending
											if v154 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										}
									}
								} else {
									m.ExcPending = 1
									return int32(0)
								}
							} else {
								v84 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									v109 = int32(m.ExcTag)
									v110 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
									}
									v122 = int32(m.ExcTag)
									v123 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v122 == int32(1) {
										m.G0 = v10
										v129 = F___cxa_begin_catch(m, int32(v123))
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
											mBase = m.M
											v139 = m.ExcPending
											if v139 != 0 {
												v140 = int32(m.ExcTag)
												v141 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v151 = m.ExcPending
													if v151 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v140)
														m.ExcVals[0] = uint64(v141)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v154 = m.ExcPending
												if v154 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4))) = v70
									v87 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))) = uint8(v87)
									v89 = v70
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4)))
									v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v32, v52, v51, base.I32_extend8_s(v89), l1)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										v109 = int32(m.ExcTag)
										v110 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v109)
												m.ExcVals[0] = uint64(v110)
												m.ExcPending = 1
											}
										}
										v122 = int32(m.ExcTag)
										v123 = int64(m.ExcVals[0])
										m.ExcPending = 0
										if v122 == int32(1) {
											m.G0 = v10
											v129 = F___cxa_begin_catch(m, int32(v123))
											mBase = m.M
											v132 = m.ExcPending
											if v132 != 0 {
												return int32(0)
											} else {
												v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
												F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
												mBase = m.M
												v139 = m.ExcPending
												if v139 != 0 {
													v140 = int32(m.ExcTag)
													v141 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													F___cxa_end_catch(m)
													mBase = m.M
													v145 = m.ExcPending
													if v145 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v151 = m.ExcPending
														if v151 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v140)
															m.ExcVals[0] = uint64(v141)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													F___cxa_end_catch(m)
													mBase = m.M
													v154 = m.ExcPending
													if v154 != 0 {
														return int32(0)
													} else {
														m.G0 = v10 + int32(16)
														return l0
													}
												}
											}
										} else {
											m.ExcPending = 1
											return int32(0)
										}
									} else {
										if v93 != 0 {
											v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										} else {
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(12))), 0, 4)))
											v99 = l0 + v98
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
											F__ZNSt3__28ios_base5clearEj(m, v99, v100|int32(5))
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												v109 = int32(m.ExcTag)
												v110 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
												} else {
													{
														m.ExcTag = uint32(v109)
														m.ExcVals[0] = uint64(v110)
														m.ExcPending = 1
													}
												}
												v122 = int32(m.ExcTag)
												v123 = int64(m.ExcVals[0])
												m.ExcPending = 0
												if v122 == int32(1) {
													m.G0 = v10
													v129 = F___cxa_begin_catch(m, int32(v123))
													mBase = m.M
													v132 = m.ExcPending
													if v132 != 0 {
														return int32(0)
													} else {
														v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
														F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
														mBase = m.M
														v139 = m.ExcPending
														if v139 != 0 {
															v140 = int32(m.ExcTag)
															v141 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															F___cxa_end_catch(m)
															mBase = m.M
															v145 = m.ExcPending
															if v145 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v151 = m.ExcPending
																if v151 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v140)
																	m.ExcVals[0] = uint64(v141)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															F___cxa_end_catch(m)
															mBase = m.M
															v154 = m.ExcPending
															if v154 != 0 {
																return int32(0)
															} else {
																m.G0 = v10 + int32(16)
																return l0
															}
														}
													}
												} else {
													m.ExcPending = 1
													return int32(0)
												}
											} else {
												v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v163 = m.ExcPending
												if v163 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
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
	}
}
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEElsEy(m *base.Module, l0 int32, l1 int64) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IyEERS3_T_(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEElsEPNS_15basic_streambufIwS2_EE(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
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
	var v54 int32
	_ = v54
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
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int64
	_ = v96
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int64
	_ = v112
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int64
	_ = v174
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	goto L3
L1:
	;
	m.G0 = v10 + int32(16)
	return l0
L2:
	;
	v198 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(8))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L65
	} else {
		goto L77
	}
L3:
	;
	v14 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m, v10+int32(8), l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	v155 = int32(m.ExcTag)
	v156 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if v155 == int32(1) {
		goto L63
	} else {
		goto L64
	}
L6:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 1))))
	if v16 != int32(1) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19-int32(12))), 0, 4)))
	v23 = l0 + v22
	goto L8
L8:
	;
	if l1 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L4
L10:
	;
	v139 = int32(m.ExcTag)
	v140 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	goto L59
L11:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	goto L14
L12:
	;
	goto L13
L13:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	F__ZNSt3__28ios_base5clearEj(m, v23, v127|int32(1))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L10
	} else {
		goto L58
	}
L14:
	;
	v30 = int32(0)
	goto L17
L16:
	;
	v95 = int32(m.ExcTag)
	v96 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if v95 == int32(1) {
		goto L45
	} else {
		goto L46
	}
L17:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v32 == v33 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	if v30 != 0 {
		goto L2
	} else {
		goto L43
	}
L19:
	;
	goto L18
L20:
	;
	if v40 == int32(-1) {
		goto L19
	} else {
		goto L25
	}
L21:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4)))
	v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L16
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v40 = v39
	goto L20
L24:
	;
	v40 = v37
	goto L20
L25:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v43 == v44 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v24 == int32(0) {
		goto L19
	} else {
		goto L31
	}
L27:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L16
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v51 = v50
	goto L26
L30:
	;
	v51 = v48
	goto L26
L31:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
	if v54 == v55 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	if v65 == int32(-1) {
		goto L19
	} else {
		goto L37
	}
L33:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 52, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32, int32) int32)(m, v24, v51)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L16
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v54 + int32(4)
	v65 = v51
	goto L32
L36:
	;
	v65 = v59
	goto L32
L37:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v68 == v69 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v30 = v30 + int32(1)
	goto L17
L39:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 40, 4)))
	v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L16
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v68 + int32(4)
	goto L38
L42:
	;
	goto L38
L43:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82-int32(12))), 0, 4)))
	v86 = l0 + v85
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4)))
	F__ZNSt3__28ios_base5clearEj(m, v86, v87|int32(4))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L16
	} else {
		goto L44
	}
L44:
	;
	goto L2
L45:
	;
	m.G0 = v10
	v102 = F___cxa_begin_catch(m, int32(v96))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L10
	} else {
		goto L47
	}
L46:
	;
	m.ExcPending = 1
	goto L10
L47:
	;
	goto L48
L48:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104-int32(12))), 0, 4)))
	F__ZNSt3__28ios_base34__set_failbit_and_consider_rethrowEv(m, l0+v107)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L10
	} else {
		goto L57
	}
L50:
	;
	v111 = int32(m.ExcTag)
	v112 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	goto L52
L51:
	;
	goto L49
L52:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	{
		m.ExcTag = uint32(v111)
		m.ExcVals[0] = uint64(v112)
		m.ExcPending = 1
	}
	goto L10
L54:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L10
	} else {
		goto L56
	}
L55:
	;
	goto L53
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L57:
	;
	goto L2
L58:
	;
	goto L9
L59:
	;
	v145 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(8))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	{
		m.ExcTag = uint32(v139)
		m.ExcVals[0] = uint64(v140)
		m.ExcPending = 1
	}
	goto L5
L61:
	;
	goto L5
L62:
	;
	goto L60
L63:
	;
	m.G0 = v10
	v162 = F___cxa_begin_catch(m, int32(v156))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	m.ExcPending = 1
	goto L65
L65:
	;
	return int32(0)
L66:
	;
	goto L67
L67:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166-int32(12))), 0, 4)))
	F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v169)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L65
	} else {
		goto L76
	}
L69:
	;
	v173 = int32(m.ExcTag)
	v174 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v10
	goto L71
L70:
	;
	goto L68
L71:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	{
		m.ExcTag = uint32(v173)
		m.ExcVals[0] = uint64(v174)
		m.ExcPending = 1
	}
	goto L65
L73:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L65
	} else {
		goto L75
	}
L74:
	;
	goto L72
L75:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L76:
	;
	goto L1
L77:
	;
	goto L1
}
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEElsEf(m *base.Module, l0 int32, l1 float32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IdEERS3_T_(m, l0, base.F64_promote_f32(l1))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
