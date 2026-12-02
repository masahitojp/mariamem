package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN22Json_schema_annotation14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v12 == int32(18557680) {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
		if v21 == int32(3) {
			v108 = int32(0)
			m.G0 = v10 + int32(32)
			return v108
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519724)
			v52, v52__h = 0x0, 0x0
			v53 = int32(12)
			base.Simd_p_v128_store(m, v10, v53, v52, v52__h)
			v55 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v55)
			v60 = F__ZN13Binary_string10real_allocEm(m, v10+v53, v55)
			mBase = m.M
			v61 = m.ExcPending
			if v61 != 0 {
				return int32(0)
			} else {
				v65 = F__ZN6String6appendEPKcm(m, v10+int32(8), l4, l5-l4)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					v73 = int32(m.ExcTag)
					v74 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
					if v77 == int32(1) {
						v80 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						F_my_free(m, v82)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v73)
								m.ExcVals[0] = uint64(v74)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v73)
							m.ExcVals[0] = uint64(v74)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v67
					F_my_error(m, int32(4193), int32(0), v10)
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						v73 = int32(m.ExcTag)
						v74 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
						if v77 == int32(1) {
							v80 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							F_my_free(m, v82)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v73)
								m.ExcVals[0] = uint64(v74)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v92 = int32(1)
						v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
						if v93 != v92 {
							v108 = v92
							m.G0 = v10 + int32(32)
							return v108
						} else {
							v96 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v96)
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							F_my_free(m, v98)
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v108 = v92
								m.G0 = v10 + int32(32)
								return v108
							}
						}
					}
				}
			}
		}
	} else {
		if v12 == int32(18557696) {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
			if v21 == int32(3) {
				v108 = int32(0)
				m.G0 = v10 + int32(32)
				return v108
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519724)
				v52, v52__h = 0x0, 0x0
				v53 = int32(12)
				base.Simd_p_v128_store(m, v10, v53, v52, v52__h)
				v55 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v55)
				v60 = F__ZN13Binary_string10real_allocEm(m, v10+v53, v55)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					return int32(0)
				} else {
					v65 = F__ZN6String6appendEPKcm(m, v10+int32(8), l4, l5-l4)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						v73 = int32(m.ExcTag)
						v74 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
						if v77 == int32(1) {
							v80 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							F_my_free(m, v82)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v73)
								m.ExcVals[0] = uint64(v74)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v67
						F_my_error(m, int32(4193), int32(0), v10)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							v73 = int32(m.ExcTag)
							v74 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v77 == int32(1) {
								v80 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v82)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v92 = int32(1)
							v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v93 != v92 {
								v108 = v92
								m.G0 = v10 + int32(32)
								return v108
							} else {
								v96 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v96)
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v98)
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v108 = v92
									m.G0 = v10 + int32(32)
									return v108
								}
							}
						}
					}
				}
			}
		} else {
			if v12 == int32(18557712) {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
				if v21 == int32(3) {
					v108 = int32(0)
					m.G0 = v10 + int32(32)
					return v108
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519724)
					v52, v52__h = 0x0, 0x0
					v53 = int32(12)
					base.Simd_p_v128_store(m, v10, v53, v52, v52__h)
					v55 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v55)
					v60 = F__ZN13Binary_string10real_allocEm(m, v10+v53, v55)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						v65 = F__ZN6String6appendEPKcm(m, v10+int32(8), l4, l5-l4)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							v73 = int32(m.ExcTag)
							v74 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
							if v77 == int32(1) {
								v80 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								F_my_free(m, v82)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v67
							F_my_error(m, int32(4193), int32(0), v10)
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
								if v77 == int32(1) {
									v80 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									F_my_free(m, v82)
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v73)
											m.ExcVals[0] = uint64(v74)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v92 = int32(1)
								v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
								if v93 != v92 {
									v108 = v92
									m.G0 = v10 + int32(32)
									return v108
								} else {
									v96 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v96)
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									F_my_free(m, v98)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v106 = m.ExcPending
										if v106 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v108 = v92
										m.G0 = v10 + int32(32)
										return v108
									}
								}
							}
						}
					}
				}
			} else {
				if v12 != int32(18557728) {
					if v12 == int32(18557744) {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
						if base.Ui32(int32(2)) <= base.Ui32(v30-int32(5)) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519724)
							v52, v52__h = 0x0, 0x0
							v53 = int32(12)
							base.Simd_p_v128_store(m, v10, v53, v52, v52__h)
							v55 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v55)
							v60 = F__ZN13Binary_string10real_allocEm(m, v10+v53, v55)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								v65 = F__ZN6String6appendEPKcm(m, v10+int32(8), l4, l5-l4)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									v73 = int32(m.ExcTag)
									v74 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
									if v77 == int32(1) {
										v80 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
										F_my_free(m, v82)
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v73)
												m.ExcVals[0] = uint64(v74)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v73)
											m.ExcVals[0] = uint64(v74)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v67
									F_my_error(m, int32(4193), int32(0), v10)
									mBase = m.M
									v72 = m.ExcPending
									if v72 != 0 {
										v73 = int32(m.ExcTag)
										v74 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
										if v77 == int32(1) {
											v80 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
											F_my_free(m, v82)
											mBase = m.M
											v84 = m.ExcPending
											if v84 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v90 = m.ExcPending
												if v90 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v73)
													m.ExcVals[0] = uint64(v74)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v73)
												m.ExcVals[0] = uint64(v74)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										v92 = int32(1)
										v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
										if v93 != v92 {
											v108 = v92
											m.G0 = v10 + int32(32)
											return v108
										} else {
											v96 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v96)
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
											F_my_free(m, v98)
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v106 = m.ExcPending
												if v106 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v108 = v92
												m.G0 = v10 + int32(32)
												return v108
											}
										}
									}
								}
							}
						} else {
							v108 = int32(0)
							m.G0 = v10 + int32(32)
							return v108
						}
					} else {
						if v12 == int32(18557760) {
							v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
							if base.Ui32(int32(2)) <= base.Ui32(v30-int32(5)) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519724)
								v52, v52__h = 0x0, 0x0
								v53 = int32(12)
								base.Simd_p_v128_store(m, v10, v53, v52, v52__h)
								v55 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v55)
								v60 = F__ZN13Binary_string10real_allocEm(m, v10+v53, v55)
								mBase = m.M
								v61 = m.ExcPending
								if v61 != 0 {
									return int32(0)
								} else {
									v65 = F__ZN6String6appendEPKcm(m, v10+int32(8), l4, l5-l4)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										v73 = int32(m.ExcTag)
										v74 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
										if v77 == int32(1) {
											v80 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
											F_my_free(m, v82)
											mBase = m.M
											v84 = m.ExcPending
											if v84 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v90 = m.ExcPending
												if v90 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v73)
													m.ExcVals[0] = uint64(v74)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v73)
												m.ExcVals[0] = uint64(v74)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v67
										F_my_error(m, int32(4193), int32(0), v10)
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											v73 = int32(m.ExcTag)
											v74 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
											if v77 == int32(1) {
												v80 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
												F_my_free(m, v82)
												mBase = m.M
												v84 = m.ExcPending
												if v84 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v90 = m.ExcPending
													if v90 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v73)
														m.ExcVals[0] = uint64(v74)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												{
													m.ExcTag = uint32(v73)
													m.ExcVals[0] = uint64(v74)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											v92 = int32(1)
											v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
											if v93 != v92 {
												v108 = v92
												m.G0 = v10 + int32(32)
												return v108
											} else {
												v96 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v96)
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
												F_my_free(m, v98)
												mBase = m.M
												v100 = m.ExcPending
												if v100 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v106 = m.ExcPending
													if v106 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v108 = v92
													m.G0 = v10 + int32(32)
													return v108
												}
											}
										}
									}
								}
							} else {
								v108 = int32(0)
								m.G0 = v10 + int32(32)
								return v108
							}
						} else {
							if v12 != int32(18557776) {
								if v12 != int32(18557792) {
									v108 = int32(0)
									m.G0 = v10 + int32(32)
									return v108
								} else {
									v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 96, 4)))
									v39 = F_json_skip_to_level(m, l3, v38)
									mBase = m.M
									v42 = m.ExcPending
									if v42 != 0 {
										return int32(0)
									} else {
										v44 = base.B2i32(v39 != int32(0))
										if v39 != 0 {
											v108 = v44
											m.G0 = v10 + int32(32)
											return v108
										} else {
											if v37 == int32(2) {
												v108 = v44
												m.G0 = v10 + int32(32)
												return v108
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519724)
												v52, v52__h = 0x0, 0x0
												v53 = int32(12)
												base.Simd_p_v128_store(m, v10, v53, v52, v52__h)
												v55 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v55)
												v60 = F__ZN13Binary_string10real_allocEm(m, v10+v53, v55)
												mBase = m.M
												v61 = m.ExcPending
												if v61 != 0 {
													return int32(0)
												} else {
													v65 = F__ZN6String6appendEPKcm(m, v10+int32(8), l4, l5-l4)
													mBase = m.M
													v66 = m.ExcPending
													if v66 != 0 {
														v73 = int32(m.ExcTag)
														v74 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
														if v77 == int32(1) {
															v80 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
															v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
															F_my_free(m, v82)
															mBase = m.M
															v84 = m.ExcPending
															if v84 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v90 = m.ExcPending
																if v90 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v73)
																	m.ExcVals[0] = uint64(v74)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															{
																m.ExcTag = uint32(v73)
																m.ExcVals[0] = uint64(v74)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v67
														F_my_error(m, int32(4193), int32(0), v10)
														mBase = m.M
														v72 = m.ExcPending
														if v72 != 0 {
															v73 = int32(m.ExcTag)
															v74 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
															if v77 == int32(1) {
																v80 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
																v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
																F_my_free(m, v82)
																mBase = m.M
																v84 = m.ExcPending
																if v84 != 0 {
																	m.ExcPending = 0
																	m.G0 = v10
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v90 = m.ExcPending
																	if v90 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v73)
																		m.ExcVals[0] = uint64(v74)
																		m.ExcPending = 1
																	}
																	return int32(0)
																}
															} else {
																{
																	m.ExcTag = uint32(v73)
																	m.ExcVals[0] = uint64(v74)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															v92 = int32(1)
															v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
															if v93 != v92 {
																v108 = v92
																m.G0 = v10 + int32(32)
																return v108
															} else {
																v96 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v96)
																v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
																F_my_free(m, v98)
																mBase = m.M
																v100 = m.ExcPending
																if v100 != 0 {
																	m.ExcPending = 0
																	m.G0 = v10
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v106 = m.ExcPending
																	if v106 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v108 = v92
																	m.G0 = v10 + int32(32)
																	return v108
																}
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
								if base.Ui32(int32(2)) <= base.Ui32(v30-int32(5)) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519724)
									v52, v52__h = 0x0, 0x0
									v53 = int32(12)
									base.Simd_p_v128_store(m, v10, v53, v52, v52__h)
									v55 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v55)
									v60 = F__ZN13Binary_string10real_allocEm(m, v10+v53, v55)
									mBase = m.M
									v61 = m.ExcPending
									if v61 != 0 {
										return int32(0)
									} else {
										v65 = F__ZN6String6appendEPKcm(m, v10+int32(8), l4, l5-l4)
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											v73 = int32(m.ExcTag)
											v74 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
											if v77 == int32(1) {
												v80 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
												F_my_free(m, v82)
												mBase = m.M
												v84 = m.ExcPending
												if v84 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v90 = m.ExcPending
													if v90 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v73)
														m.ExcVals[0] = uint64(v74)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												{
													m.ExcTag = uint32(v73)
													m.ExcVals[0] = uint64(v74)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v67
											F_my_error(m, int32(4193), int32(0), v10)
											mBase = m.M
											v72 = m.ExcPending
											if v72 != 0 {
												v73 = int32(m.ExcTag)
												v74 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
												if v77 == int32(1) {
													v80 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
													v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
													F_my_free(m, v82)
													mBase = m.M
													v84 = m.ExcPending
													if v84 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v90 = m.ExcPending
														if v90 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v73)
															m.ExcVals[0] = uint64(v74)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													{
														m.ExcTag = uint32(v73)
														m.ExcVals[0] = uint64(v74)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												v92 = int32(1)
												v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
												if v93 != v92 {
													v108 = v92
													m.G0 = v10 + int32(32)
													return v108
												} else {
													v96 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v96)
													v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
													F_my_free(m, v98)
													mBase = m.M
													v100 = m.ExcPending
													if v100 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v106 = m.ExcPending
														if v106 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v108 = v92
														m.G0 = v10 + int32(32)
														return v108
													}
												}
											}
										}
									}
								} else {
									v108 = int32(0)
									m.G0 = v10 + int32(32)
									return v108
								}
							}
						}
					}
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
					if v21 == int32(3) {
						v108 = int32(0)
						m.G0 = v10 + int32(32)
						return v108
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(18519724)
						v52, v52__h = 0x0, 0x0
						v53 = int32(12)
						base.Simd_p_v128_store(m, v10, v53, v52, v52__h)
						v55 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 2))) = uint16(v55)
						v60 = F__ZN13Binary_string10real_allocEm(m, v10+v53, v55)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							return int32(0)
						} else {
							v65 = F__ZN6String6appendEPKcm(m, v10+int32(8), l4, l5-l4)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
								if v77 == int32(1) {
									v80 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									F_my_free(m, v82)
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v90 = m.ExcPending
										if v90 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v73)
											m.ExcVals[0] = uint64(v74)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v67
								F_my_error(m, int32(4193), int32(0), v10)
								mBase = m.M
								v72 = m.ExcPending
								if v72 != 0 {
									v73 = int32(m.ExcTag)
									v74 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
									if v77 == int32(1) {
										v80 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v80)
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
										F_my_free(m, v82)
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v90 = m.ExcPending
											if v90 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v73)
												m.ExcVals[0] = uint64(v74)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										{
											m.ExcTag = uint32(v73)
											m.ExcVals[0] = uint64(v74)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									v92 = int32(1)
									v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))))
									if v93 != v92 {
										v108 = v92
										m.G0 = v10 + int32(32)
										return v108
									} else {
										v96 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v96)
										v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
										F_my_free(m, v98)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v106 = m.ExcPending
											if v106 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v108 = v92
											m.G0 = v10 + int32(32)
											return v108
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
func F__ZN22Json_schema_ex_maximum8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 float64
	_ = v25
	var v28 int32
	_ = v28
	var v29 float64
	_ = v29
	var v33 int32
	_ = v33
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v13 == int32(4) {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v16, v17, v18, v8+int32(8), v8+int32(12))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			v33 = base.B2i32(base.F64_lt(v25, v29) == int32(0))
			m.G0 = v8 + int32(16)
			return v33
		}
	} else {
		v33 = v10
		m.G0 = v8 + int32(16)
		return v33
	}
}
func F__ZN22Json_schema_properties21validate_as_alternateEPK16st_json_engine_tPKhS4_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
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
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	v9 = m.G0
	v11 = v9 - int32(112)
	m.G0 = v11
	base.MemoryCopy(m, v11+int32(8), l1, int32(104))
	v20 = F_my_hash_search(m, l0+int32(32), l2, l3-l2)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		if v20 != 0 {
			v24 = int32(1)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
			v30 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v11+int32(8), l4, v27)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				if v30 != 0 {
					v54 = v24
					m.G0 = v11 + int32(112)
					return v54
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
					if int32(2) < v32 {
						v54 = int32(0)
						m.G0 = v11 + int32(112)
						return v54
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4)))
						v38 = F_json_skip_to_level(m, v11+int32(8), v37)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							if v38 == int32(0) {
								v54 = int32(0)
							} else {
								v54 = v24
							}
							m.G0 = v11 + int32(112)
							return v54
						}
					}
				}
			}
		} else {
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v42 == int32(0) {
				v54 = int32(0)
				m.G0 = v11 + int32(112)
				return v54
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v42, l1, l2, l3, l4)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return int32(0)
				} else {
					if v48 != 0 {
						v54 = int32(1)
					} else {
						v54 = int32(0)
					}
					m.G0 = v11 + int32(112)
					return v54
				}
			}
		}
	}
}
