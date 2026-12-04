package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK29Type_handler_timestamp_common11sort_lengthEP3THDPK19Type_std_attributesP15SORT_FIELD_ATTR(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	v5 = int32(6)
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	if base.Ui32(v5) <= base.Ui32(v6) {
		v9 = v5
	} else {
		v9 = v6
	}
	v10 = int32(1)
	v15 = int32(base.Ui32(v9+v10)>>(uint(v10)%32)) + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v15
	return
}
func F__ZNK29Type_handler_timestamp_common13make_cmp_itemEP3THDPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(40))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(18521900)
			v19 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 1))) = uint8(v19)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v19
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 2))) = uint16(v19)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(34359738368)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v7 + int32(30)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16242816)
		} else {
		}
		return v7
	}
}
func F__ZNK29Type_handler_timestamp_common18make_sort_key_partEPhP4ItemPK15SORT_FIELD_ATTRP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = m.G1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
	v16 = int32(6)
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
	if base.Ui32(v16) <= base.Ui32(v17) {
		v20 = v16
	} else {
		v20 = v17
	}
	v21 = int32(1)
	v26 = int32(base.Ui32(v20+v21)>>(uint(v21)%32)) + int32(4)
	v30 = F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb(m, v10+int32(20), v15, l2, int32(0))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return
	} else {
		v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 26, 1))))
		if v32 == int32(0) {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
			if v35 != 0 {
				v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
				if v45&int32(1) != 0 {
					v48 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v48)
					v52 = l1 + v48
				} else {
					v52 = l1
				}
				if v26 != v35 {
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
					v57 = v55 - int32(5)
					if base.Ui32(v57) < base.Ui32(int32(3)) {
						v65 = v57<<(uint(int32(1))%32) + int32(2)
					} else {
						v65 = int32(0)
					}
					F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m, v10, v54, v65)
					mBase = m.M
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 284, 4)))
					v69 = m.T0[v68].(func(*base.Module, int32) int32)(m, l2)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						v91 = int32(m.ExcTag)
						v92 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
						if v95 == int32(1) {
							v98 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v98)
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
							F_my_free(m, v100)
							mBase = m.M
							v102 = m.ExcPending
							if v102 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v108 = m.ExcPending
								if v108 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v91)
									m.ExcVals[0] = uint64(v92)
									m.ExcPending = 1
								}
								return
							}
						} else {
							{
								m.ExcTag = uint32(v91)
								m.ExcVals[0] = uint64(v92)
								m.ExcPending = 1
							}
							return
						}
					} else {
						if v69 != 0 {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 92, 4)))
							v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, l2)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								v91 = int32(m.ExcTag)
								v92 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
								if v95 == int32(1) {
									v98 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v98)
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									F_my_free(m, v100)
									mBase = m.M
									v102 = m.ExcPending
									if v102 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v108 = m.ExcPending
										if v108 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v91)
											m.ExcVals[0] = uint64(v92)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v91)
										m.ExcVals[0] = uint64(v92)
										m.ExcPending = 1
									}
									return
								}
							} else {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 260, 4)))
								v77 = m.T0[v76].(func(*base.Module, int32, int32, int32) int32)(m, v73, v15, l2)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									v91 = int32(m.ExcTag)
									v92 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
									if v95 == int32(1) {
										v98 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v98)
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
										F_my_free(m, v100)
										mBase = m.M
										v102 = m.ExcPending
										if v102 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v108 = m.ExcPending
											if v108 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v91)
												m.ExcVals[0] = uint64(v92)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v91)
											m.ExcVals[0] = uint64(v92)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v86 = v77
									v87 = F__ZNK9Timestamp9to_nativeEP6Nativej(m, v10, v30, v86)
									mBase = m.M
									v88 = m.ExcPending
									if v88 != 0 {
										v91 = int32(m.ExcTag)
										v92 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
										if v95 == int32(1) {
											v98 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v98)
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
											F_my_free(m, v100)
											mBase = m.M
											v102 = m.ExcPending
											if v102 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v108 = m.ExcPending
												if v108 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v91)
													m.ExcVals[0] = uint64(v92)
													m.ExcPending = 1
												}
												return
											}
										} else {
											{
												m.ExcTag = uint32(v91)
												m.ExcVals[0] = uint64(v92)
												m.ExcPending = 1
											}
											return
										}
									} else {
										if v26 == int32(0) {
										} else {
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
											base.MemoryCopy(m, v52, v114, v26)
										}
										v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
										if v119 == int32(1) {
											v122 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v122)
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
											F_my_free(m, v124)
											mBase = m.M
											v126 = m.ExcPending
											if v126 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v132 = m.ExcPending
												if v132 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v10 + int32(48)
												return
											}
										} else {
											m.G0 = v10 + int32(48)
											return
										}
									}
								}
							}
						} else {
							v79 = int32(6)
							v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
							if base.Ui32(v79) <= base.Ui32(v80) {
								v83 = v79
							} else {
								v83 = v80
							}
							v86 = v83
							v87 = F__ZNK9Timestamp9to_nativeEP6Nativej(m, v10, v30, v86)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v91 = int32(m.ExcTag)
								v92 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
								if v95 == int32(1) {
									v98 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v98)
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									F_my_free(m, v100)
									mBase = m.M
									v102 = m.ExcPending
									if v102 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v108 = m.ExcPending
										if v108 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v91)
											m.ExcVals[0] = uint64(v92)
											m.ExcPending = 1
										}
										return
									}
								} else {
									{
										m.ExcTag = uint32(v91)
										m.ExcVals[0] = uint64(v92)
										m.ExcPending = 1
									}
									return
								}
							} else {
								if v26 == int32(0) {
								} else {
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									base.MemoryCopy(m, v52, v114, v26)
								}
								v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
								if v119 == int32(1) {
									v122 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v122)
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									F_my_free(m, v124)
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v10 + int32(48)
										return
									}
								} else {
									m.G0 = v10 + int32(48)
									return
								}
							}
						}
					}
				} else {
					if v26 == int32(0) {
					} else {
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
						base.MemoryCopy(m, v52, v114, v26)
					}
					v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
					if v119 == int32(1) {
						v122 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v122)
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
						F_my_free(m, v124)
						mBase = m.M
						v126 = m.ExcPending
						if v126 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v132 = m.ExcPending
							if v132 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(48)
							return
						}
					} else {
						m.G0 = v10 + int32(48)
						return
					}
				}
			} else {
				v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
				v40 = v26 + v37&int32(1)
				if v40 == int32(0) {
				} else {
					base.MemoryFill(m, l1, int32(0), v40)
				}
				v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
				if v119 == int32(1) {
					v122 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v122)
					v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
					F_my_free(m, v124)
					mBase = m.M
					v126 = m.ExcPending
					if v126 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v132 = m.ExcPending
						if v132 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 + int32(48)
						return
					}
				} else {
					m.G0 = v10 + int32(48)
					return
				}
			}
		} else {
			v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
			v40 = v26 + v37&int32(1)
			if v40 == int32(0) {
			} else {
				base.MemoryFill(m, l1, int32(0), v40)
			}
			v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))))
			if v119 == int32(1) {
				v122 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 1))) = uint8(v122)
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
				F_my_free(m, v124)
				mBase = m.M
				v126 = m.ExcPending
				if v126 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v132 = m.ExcPending
					if v132 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v10 + int32(48)
					return
				}
			} else {
				m.G0 = v10 + int32(48)
				return
			}
		}
	}
}
func F__ZNK29Type_handler_timestamp_common25Item_func_min_max_val_strEP17Item_func_min_maxP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v14 int32
	_ = v14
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
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int64
	_ = v144
	var v149 int64
	_ = v149
	var v150 int64
	_ = v150
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v164 int64
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	v14 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v6 + int32(-46)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 2))) = uint16(v14)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 26, 1))) = uint8(v14)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 8))) = int64(34359738368)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 152, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, l1, v13, v8)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		v29 = int32(m.ExcTag)
		v30 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
		if v33 == int32(1) {
			v36 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v36)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			F_my_free(m, v38)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v29)
					m.ExcVals[0] = uint64(v30)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v29)
				m.ExcVals[0] = uint64(v30)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v27 != 0 {
			v50 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 26, 1))) = uint8(v50)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 60, 4))) = int32(-2)
			v186 = int32(0)
			v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
			if v187 == int32(1) {
				v190 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v190)
				v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
				F_my_free(m, v192)
				mBase = m.M
				v194 = m.ExcPending
				if v194 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v200 = m.ExcPending
					if v200 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v8 - int32(-64)
					return v186
				}
			} else {
				m.G0 = v8 - int32(-64)
				return v186
			}
		} else {
			v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 26, 1))))
			if v52 != int32(1) {
				F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD(m, v6+int32(-36), v8, v13)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					v163 = int32(m.ExcTag)
					v164 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
					if v167 == int32(1) {
						v170 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v170)
						v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
						F_my_free(m, v172)
						mBase = m.M
						v174 = m.ExcPending
						if v174 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v180 = m.ExcPending
							if v180 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v163)
								m.ExcVals[0] = uint64(v164)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v163)
							m.ExcVals[0] = uint64(v164)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 60, 4)))
					if v63 != int32(1) {
						v186 = int32(0)
						v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
						if v187 == int32(1) {
							v190 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v190)
							v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
							F_my_free(m, v192)
							mBase = m.M
							v194 = m.ExcPending
							if v194 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v200 = m.ExcPending
								if v200 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v8 - int32(-64)
								return v186
							}
						} else {
							m.G0 = v8 - int32(-64)
							return v186
						}
					} else {
						v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18522012)
						v70 = l2 + int32(4)
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
						if base.Ui32(v71) <= base.Ui32(int32(29)) {
							v75 = F__ZN13Binary_string10real_allocEm(m, v70, int32(30))
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								v163 = int32(m.ExcTag)
								v164 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
								if v167 == int32(1) {
									v170 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v170)
									v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
									F_my_free(m, v172)
									mBase = m.M
									v174 = m.ExcPending
									if v174 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v180 = m.ExcPending
										if v180 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v163)
											m.ExcVals[0] = uint64(v164)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v163)
										m.ExcVals[0] = uint64(v164)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v75 != 0 {
								} else {
									v78 = v6 + int32(-36)
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
									v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))))
									v83 = int32(45)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 1))) = uint8(v83)
									v85 = int32(100)
									v86 = base.I32_div_u_s(v82, v85)
									v89 = int32(1)
									v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86&int32(255)<<(uint(v89)%32))), 16019760, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 2))) = uint16(v91)
									v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v82-v86*v85)&int32(65535)<<(uint(v89)%32))), 16019760, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 2, 2))) = uint16(v100)
									v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 7, 1))) = uint8(v83)
									v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102<<(uint(v89)%32))), 16019760, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 5, 2))) = uint16(v107)
									v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 1))))
									v110 = int32(32)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 10, 1))) = uint8(v110)
									v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109<<(uint(v89)%32))), 16019760, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 2))) = uint16(v114)
									v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 1))))
									v117 = int32(58)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 13, 1))) = uint8(v117)
									v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116<<(uint(v89)%32))), 16019760, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 11, 2))) = uint16(v121)
									if v66 == int32(39) {
										v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 24, 4)))
										if v127 != 0 {
											v128 = int32(6)
										} else {
											v128 = int32(0)
										}
										v129 = v128
									} else {
										v129 = v66
									}
									v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 1))))
									v131 = int32(58)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 1))) = uint8(v131)
									v133 = int32(1)
									v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130<<(uint(v133)%32))), 16019760, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 14, 2))) = uint16(v135)
									v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 20, 1))))
									v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137<<(uint(v133)%32))), 16019760, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 17, 2))) = uint16(v140)
									if v129 != 0 {
										v142 = int32(46)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 19, 1))) = uint8(v142)
										v144 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 24, 4))))
										v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v129)<<(uint(int32(3))%32))), 18550368, 8)))
										v150 = base.I64_div_s(v144, v149)
										v154 = F_fmt_usec(m, base.I32_wrap_i64(v150), v79+int32(20), v129)
										mBase = m.M
										v157 = v154
									} else {
										v157 = v79 + int32(19)
									}
									v158 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v158)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v157 - v79
								}
								v186 = l2
								v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
								if v187 == int32(1) {
									v190 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v190)
									v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
									F_my_free(m, v192)
									mBase = m.M
									v194 = m.ExcPending
									if v194 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v200 = m.ExcPending
										if v200 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v8 - int32(-64)
										return v186
									}
								} else {
									m.G0 = v8 - int32(-64)
									return v186
								}
							}
						} else {
							v78 = v6 + int32(-36)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
							v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))))
							v83 = int32(45)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 1))) = uint8(v83)
							v85 = int32(100)
							v86 = base.I32_div_u_s(v82, v85)
							v89 = int32(1)
							v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86&int32(255)<<(uint(v89)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 2))) = uint16(v91)
							v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v82-v86*v85)&int32(65535)<<(uint(v89)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 2, 2))) = uint16(v100)
							v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 7, 1))) = uint8(v83)
							v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102<<(uint(v89)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 5, 2))) = uint16(v107)
							v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 1))))
							v110 = int32(32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 10, 1))) = uint8(v110)
							v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109<<(uint(v89)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 2))) = uint16(v114)
							v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 1))))
							v117 = int32(58)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 13, 1))) = uint8(v117)
							v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116<<(uint(v89)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 11, 2))) = uint16(v121)
							if v66 == int32(39) {
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 24, 4)))
								if v127 != 0 {
									v128 = int32(6)
								} else {
									v128 = int32(0)
								}
								v129 = v128
							} else {
								v129 = v66
							}
							v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 1))))
							v131 = int32(58)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 16, 1))) = uint8(v131)
							v133 = int32(1)
							v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130<<(uint(v133)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 14, 2))) = uint16(v135)
							v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 20, 1))))
							v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137<<(uint(v133)%32))), 16019760, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 17, 2))) = uint16(v140)
							if v129 != 0 {
								v142 = int32(46)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 19, 1))) = uint8(v142)
								v144 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 24, 4))))
								v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v129)<<(uint(int32(3))%32))), 18550368, 8)))
								v150 = base.I64_div_s(v144, v149)
								v154 = F_fmt_usec(m, base.I32_wrap_i64(v150), v79+int32(20), v129)
								mBase = m.M
								v157 = v154
							} else {
								v157 = v79 + int32(19)
							}
							v158 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v158)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v157 - v79
							v186 = l2
							v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
							if v187 == int32(1) {
								v190 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v190)
								v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
								F_my_free(m, v192)
								mBase = m.M
								v194 = m.ExcPending
								if v194 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v200 = m.ExcPending
									if v200 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v8 - int32(-64)
									return v186
								}
							} else {
								m.G0 = v8 - int32(-64)
								return v186
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 60, 4))) = int32(-2)
				v186 = int32(0)
				v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))))
				if v187 == int32(1) {
					v190 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 1))) = uint8(v190)
					v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
					F_my_free(m, v192)
					mBase = m.M
					v194 = m.ExcPending
					if v194 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v200 = m.ExcPending
						if v200 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v8 - int32(-64)
						return v186
					}
				} else {
					m.G0 = v8 - int32(-64)
					return v186
				}
			}
		}
	}
}
func F__ZNK29Type_handler_timestamp_common29Item_func_min_max_val_decimalEP17Item_func_min_maxP10my_decimal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v80 int64
	_ = v80
	var v81 int64
	_ = v81
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v92 int64
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	v5 = m.G0
	v7 = v5 + int32(-64)
	m.G0 = v7
	v9 = m.G1
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
	v13 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v5 + int32(-46)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 2))) = uint16(v13)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 26, 1))) = uint8(v13)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 8))) = int64(34359738368)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 152, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32) int32)(m, l1, v12, v7)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		v28 = int32(m.ExcTag)
		v29 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
		if v32 == int32(1) {
			v35 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v35)
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			F_my_free(m, v37)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				m.ExcPending = 0
				m.G0 = v7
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
				{
					m.ExcTag = uint32(v28)
					m.ExcVals[0] = uint64(v29)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v28)
				m.ExcVals[0] = uint64(v29)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v26 != 0 {
			v49 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 26, 1))) = uint8(v49)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 60, 4))) = int32(-2)
			v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
			v142 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4))) = v142
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v142)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
			v149 = v142
			v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
			if v150 == int32(1) {
				v153 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v153)
				v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
				F_my_free(m, v155)
				mBase = m.M
				v157 = m.ExcPending
				if v157 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v163 = m.ExcPending
					if v163 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v7 - int32(-64)
					return v149
				}
			} else {
				m.G0 = v7 - int32(-64)
				return v149
			}
		} else {
			v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 26, 1))))
			if v51 != int32(1) {
				F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD(m, v5+int32(-36), v7, v12)
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					v122 = int32(m.ExcTag)
					v123 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
					if v126 == int32(1) {
						v129 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v129)
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
						F_my_free(m, v131)
						mBase = m.M
						v133 = m.ExcPending
						if v133 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v139 = m.ExcPending
							if v139 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v122)
								m.ExcVals[0] = uint64(v123)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v122)
							m.ExcVals[0] = uint64(v123)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 60, 4)))
					if v60 != int32(1) {
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
						v142 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4))) = v142
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v142)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
						v149 = v142
					} else {
						v64 = v5 + int32(-36)
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
						v70 = int32(100)
						v76 = base.I64_extend_i32_u(v67 + (v68+v69*v70)*v70)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 32, 4)))
						if int32(0) < v77 {
							v80 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 20, 4))))
							v81 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 4))))
							v82 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))))
							v83 = int64(100)
							v92 = v80 + (v81+(v82+v76*v83)*v83)*v83
						} else {
							v92 = v76
						}
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 24, 4)))
						v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 28, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = l2 + int32(20)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(9)
						v100 = F_longlong2decimal(m, v92, l2)
						mBase = m.M
						if v93 != 0 {
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v106 = base.I32_div_s(v102-int32(1), int32(9))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v106<<(uint(int32(2))%32)+int32(4))), 0, 4))) = v93 * int32(1000)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(6)
						} else {
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(base.B2i32(v94&int32(255) != int32(0)))
						v149 = l2
					}
					v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
					if v150 == int32(1) {
						v153 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v153)
						v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
						F_my_free(m, v155)
						mBase = m.M
						v157 = m.ExcPending
						if v157 != 0 {
							m.ExcPending = 0
							m.G0 = v7
							F__ZSt9terminatev(m)
							mBase = m.M
							v163 = m.ExcPending
							if v163 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v7 - int32(-64)
							return v149
						}
					} else {
						m.G0 = v7 - int32(-64)
						return v149
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 60, 4))) = int32(-2)
				v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
				v142 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4))) = v142
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v142)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(1)
				v149 = v142
				v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
				if v150 == int32(1) {
					v153 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))) = uint8(v153)
					v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
					F_my_free(m, v155)
					mBase = m.M
					v157 = m.ExcPending
					if v157 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v163 = m.ExcPending
						if v163 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v7 - int32(-64)
						return v149
					}
				} else {
					m.G0 = v7 - int32(-64)
					return v149
				}
			}
		}
	}
}
func F__ZNK29Type_handler_timestamp_common32Column_definition_fix_attributesEP17Column_definition(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v3 | int32(32)
	v8 = F__ZN17Column_definition33fix_attributes_temporal_with_timeEj(m, l1, int32(19))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZNK29Type_handler_timestamp_common42Column_definition_implicit_upgrade_to_thisEP17Column_definition(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397891, 0, 1))))
	if v6 != 0 {
		v7 = int32(18769956)
	} else {
		v7 = int32(18769944)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v7
	return
}
func F__ZNK29Type_handler_timestamp_common9Item_sendEP4ItemP8ProtocolP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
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
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v83 int64
	_ = v83
	var v87 int64
	_ = v87
	var v95 int32
	_ = v95
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v151 int64
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int64
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v5
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 2))) = uint16(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 30, 1))) = uint8(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(34359738368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(22)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 152, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, l1, v22, v9+int32(4))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		v29 = int32(m.ExcTag)
		v30 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
		if v33 == int32(1) {
			v36 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v36)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			F_my_free(m, v38)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v29)
					m.ExcVals[0] = uint64(v30)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v29)
				m.ExcVals[0] = uint64(v30)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		if v27 != 0 {
			v50 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 30, 1))) = uint8(v50)
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 60, 4)))
			v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v58 = m.ExcPending
			if v58 != 0 {
				v167 = int32(m.ExcTag)
				v168 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
				if v171 == int32(1) {
					v174 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v174)
					v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
					F_my_free(m, v176)
					mBase = m.M
					v178 = m.ExcPending
					if v178 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v184 = m.ExcPending
						if v184 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v167)
							m.ExcVals[0] = uint64(v168)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v167)
						m.ExcVals[0] = uint64(v168)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v186 = v57
				v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
				if v190 == int32(1) {
					v193 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v193)
					v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
					F_my_free(m, v195)
					mBase = m.M
					v197 = m.ExcPending
					if v197 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v203 = m.ExcPending
						if v203 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v9 + int32(48)
						return v186
					}
				} else {
					m.G0 = v9 + int32(48)
					return v186
				}
			}
		} else {
			v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 30, 1))))
			if v52 != int32(1) {
				v60 = l3 + int32(8)
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
				if v61 != 0 {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
					v64 = v9 + int32(32)
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
					v67 = v61 - int32(5)
					if base.Ui32(v67) < base.Ui32(int32(3)) {
						v75 = v67<<(uint(int32(1))%32) + int32(2)
					} else {
						v75 = int32(0)
					}
					v76 = int32(0)
					v78 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 3, 1))))
					v79 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 2, 1))))
					v83 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 1))))
					v87 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8))) = v78 | v79<<(uint(int64(8))%64) | v83<<(uint(int64(16))%64) | v87<<(uint(int64(24))%64)
					if base.Ui32(int32(6)) < base.Ui32(v75) {
						v134 = v76
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v134
					} else {
						v95 = int32(1) << (uint(v75) % 32)
						if v95&int32(6) == int32(0) {
							if v95&int32(24) != 0 {
								v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 5, 1))))
								v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))))
								v127 = (v120 | v121<<(uint(int32(8))%32)) * int32(100)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v127
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(int32(2))%32))), 16951696, 4)))
								if base.Ui32(v127) <= base.Ui32(v131) {
								} else {
									v134 = v131
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v134
								}
							} else {
								if int32(1)<<(uint(v75)%32)&int32(96) == int32(0) {
									v134 = v76
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v134
								} else {
									v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 6, 1))))
									v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 5, 1))))
									v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))))
									v127 = v108 | v109<<(uint(int32(8))%32) | v113<<(uint(int32(16))%32)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v127
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(int32(2))%32))), 16951696, 4)))
									if base.Ui32(v127) <= base.Ui32(v131) {
									} else {
										v134 = v131
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v134
									}
								}
							}
						} else {
							v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))))
							v127 = v117 * int32(10000)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v127
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(int32(2))%32))), 16951696, 4)))
							if base.Ui32(v127) <= base.Ui32(v131) {
							} else {
								v134 = v131
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4))) = v134
							}
						}
					}
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
					if v140 != 0 {
						v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8)))
						v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
						v155 = F__ZN3THD17timestamp_to_TIMEEP13st_mysql_timelm11date_mode_t(m, v62, v60, base.I32_wrap_i64(v151), v153, int32(0))
						mBase = m.M
						v156 = m.ExcPending
						if v156 != 0 {
							v167 = int32(m.ExcTag)
							v168 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
							if v171 == int32(1) {
								v174 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v174)
								v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
								F_my_free(m, v176)
								mBase = m.M
								v178 = m.ExcPending
								if v178 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v184 = m.ExcPending
									if v184 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v167)
										m.ExcVals[0] = uint64(v168)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v167)
									m.ExcVals[0] = uint64(v168)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 96, 4)))
							v162 = m.T0[v161].(func(*base.Module, int32, int32, int32) int32)(m, l2, v60, v159)
							mBase = m.M
							v163 = m.ExcPending
							if v163 != 0 {
								v167 = int32(m.ExcTag)
								v168 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
								if v171 == int32(1) {
									v174 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v174)
									v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
									F_my_free(m, v176)
									mBase = m.M
									v178 = m.ExcPending
									if v178 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v184 = m.ExcPending
										if v184 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v167)
											m.ExcVals[0] = uint64(v168)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v167)
										m.ExcVals[0] = uint64(v168)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v186 = v162
								v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
								if v190 == int32(1) {
									v193 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v193)
									v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
									F_my_free(m, v195)
									mBase = m.M
									v197 = m.ExcPending
									if v197 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v203 = m.ExcPending
										if v203 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v9 + int32(48)
										return v186
									}
								} else {
									m.G0 = v9 + int32(48)
									return v186
								}
							}
						}
					} else {
						v144, v144__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v60, int32(16), v144, v144__h)
						base.Simd_p_v128_store(m, v60, int32(0), v144, v144__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 32, 4))) = int32(1)
						v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 96, 4)))
						v162 = m.T0[v161].(func(*base.Module, int32, int32, int32) int32)(m, l2, v60, v159)
						mBase = m.M
						v163 = m.ExcPending
						if v163 != 0 {
							v167 = int32(m.ExcTag)
							v168 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
							if v171 == int32(1) {
								v174 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v174)
								v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
								F_my_free(m, v176)
								mBase = m.M
								v178 = m.ExcPending
								if v178 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v184 = m.ExcPending
									if v184 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v167)
										m.ExcVals[0] = uint64(v168)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								{
									m.ExcTag = uint32(v167)
									m.ExcVals[0] = uint64(v168)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v186 = v162
							v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
							if v190 == int32(1) {
								v193 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v193)
								v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
								F_my_free(m, v195)
								mBase = m.M
								v197 = m.ExcPending
								if v197 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v203 = m.ExcPending
									if v203 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(48)
									return v186
								}
							} else {
								m.G0 = v9 + int32(48)
								return v186
							}
						}
					}
				} else {
					v144, v144__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v60, int32(16), v144, v144__h)
					base.Simd_p_v128_store(m, v60, int32(0), v144, v144__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 32, 4))) = int32(1)
					v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
					v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 96, 4)))
					v162 = m.T0[v161].(func(*base.Module, int32, int32, int32) int32)(m, l2, v60, v159)
					mBase = m.M
					v163 = m.ExcPending
					if v163 != 0 {
						v167 = int32(m.ExcTag)
						v168 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
						if v171 == int32(1) {
							v174 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v174)
							v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
							F_my_free(m, v176)
							mBase = m.M
							v178 = m.ExcPending
							if v178 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v184 = m.ExcPending
								if v184 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v167)
									m.ExcVals[0] = uint64(v168)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v167)
								m.ExcVals[0] = uint64(v168)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v186 = v162
						v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
						if v190 == int32(1) {
							v193 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v193)
							v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
							F_my_free(m, v195)
							mBase = m.M
							v197 = m.ExcPending
							if v197 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v203 = m.ExcPending
								if v203 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v9 + int32(48)
								return v186
							}
						} else {
							m.G0 = v9 + int32(48)
							return v186
						}
					}
				}
			} else {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 60, 4)))
				v57 = m.T0[v56].(func(*base.Module, int32) int32)(m, l2)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					v167 = int32(m.ExcTag)
					v168 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
					if v171 == int32(1) {
						v174 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v174)
						v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						F_my_free(m, v176)
						mBase = m.M
						v178 = m.ExcPending
						if v178 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v184 = m.ExcPending
							if v184 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v167)
								m.ExcVals[0] = uint64(v168)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						{
							m.ExcTag = uint32(v167)
							m.ExcVals[0] = uint64(v168)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v186 = v57
					v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))))
					if v190 == int32(1) {
						v193 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 1))) = uint8(v193)
						v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						F_my_free(m, v195)
						mBase = m.M
						v197 = m.ExcPending
						if v197 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v203 = m.ExcPending
							if v203 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v9 + int32(48)
							return v186
						}
					} else {
						m.G0 = v9 + int32(48)
						return v186
					}
				}
			}
		}
	}
}
