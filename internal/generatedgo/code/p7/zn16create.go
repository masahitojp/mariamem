package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Create_func_sign12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v48 int64
	_ = v48
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(128))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			v19 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v19)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16360184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v37 = v35 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v37)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(18519836)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16361128)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v39)
			v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16393072)
			v53 = v48 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(int64(32))%64))) != 0 {
				v58 = int32(-1)
			} else {
				v58 = base.I32_wrap_i64(v53)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v58
		} else {
		}
		return v8
	}
}
func F__ZN16Create_tmp_table13choose_engineEP3THDP5TABLEP15TMP_TABLE_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 608, 4)))
	if v8 != 0 {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4)))
		v21 = F__Z14ha_lock_engineP3THDPK10handlerton(m, int32(0), v20)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 432, 4))) = v21
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 727, 1))))
			if v29 != 0 {
				v36 = int32(1)
			} else {
				v30 = int32(0)
				if v21 == v30 {
					v36 = v30
				} else {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(36))), 0, 4)))
					v36 = v35
				}
			}
			v37 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v7, l2+int32(560), v36)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v37
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
				if v40 == int32(0) {
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
					return base.B2i32(v101 == int32(0))
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 480, 4)))
					v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v37)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						if base.Ui32(v47) <= base.Ui32(int32(32)) {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 480, 4)))
							v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v37)
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								v55 = v53
								if base.Ui32(v43) <= base.Ui32(v55) {
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 4)))
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 484, 4)))
									v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										return int32(0)
									} else {
										if base.Ui32(v62) <= base.Ui32(int32(3072)) {
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 484, 4)))
											v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v59)
											mBase = m.M
											v69 = m.ExcPending
											if v69 != 0 {
												return int32(0)
											} else {
												v70 = v68
												if base.Ui32(v57) <= base.Ui32(v70) {
												} else {
													v75 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
												}
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
												return base.B2i32(v101 == int32(0))
											}
										} else {
											v70 = int32(3072)
											if base.Ui32(v57) <= base.Ui32(v70) {
											} else {
												v75 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
											}
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											return base.B2i32(v101 == int32(0))
										}
									}
								} else {
									v75 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									return base.B2i32(v101 == int32(0))
								}
							}
						} else {
							v55 = int32(32)
							if base.Ui32(v43) <= base.Ui32(v55) {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 4)))
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 484, 4)))
								v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									return int32(0)
								} else {
									if base.Ui32(v62) <= base.Ui32(int32(3072)) {
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 484, 4)))
										v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v59)
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											return int32(0)
										} else {
											v70 = v68
											if base.Ui32(v57) <= base.Ui32(v70) {
											} else {
												v75 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
											}
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											return base.B2i32(v101 == int32(0))
										}
									} else {
										v70 = int32(3072)
										if base.Ui32(v57) <= base.Ui32(v70) {
										} else {
											v75 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
										}
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										return base.B2i32(v101 == int32(0))
									}
								}
							} else {
								v75 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								return base.B2i32(v101 == int32(0))
							}
						}
					}
				}
			}
		}
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
		if v9&int32(1) != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4)))
			v21 = F__Z14ha_lock_engineP3THDPK10handlerton(m, int32(0), v20)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 432, 4))) = v21
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 727, 1))))
				if v29 != 0 {
					v36 = int32(1)
				} else {
					v30 = int32(0)
					if v21 == v30 {
						v36 = v30
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(36))), 0, 4)))
						v36 = v35
					}
				}
				v37 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v7, l2+int32(560), v36)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v37
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
					if v40 == int32(0) {
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						return base.B2i32(v101 == int32(0))
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 480, 4)))
						v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v37)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return int32(0)
						} else {
							if base.Ui32(v47) <= base.Ui32(int32(32)) {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 480, 4)))
								v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v37)
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return int32(0)
								} else {
									v55 = v53
									if base.Ui32(v43) <= base.Ui32(v55) {
										v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 4)))
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 484, 4)))
										v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
										mBase = m.M
										v63 = m.ExcPending
										if v63 != 0 {
											return int32(0)
										} else {
											if base.Ui32(v62) <= base.Ui32(int32(3072)) {
												v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
												v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 484, 4)))
												v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v59)
												mBase = m.M
												v69 = m.ExcPending
												if v69 != 0 {
													return int32(0)
												} else {
													v70 = v68
													if base.Ui32(v57) <= base.Ui32(v70) {
													} else {
														v75 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
													}
													v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
													return base.B2i32(v101 == int32(0))
												}
											} else {
												v70 = int32(3072)
												if base.Ui32(v57) <= base.Ui32(v70) {
												} else {
													v75 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
												}
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
												return base.B2i32(v101 == int32(0))
											}
										}
									} else {
										v75 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										return base.B2i32(v101 == int32(0))
									}
								}
							} else {
								v55 = int32(32)
								if base.Ui32(v43) <= base.Ui32(v55) {
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 4)))
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 484, 4)))
									v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
									mBase = m.M
									v63 = m.ExcPending
									if v63 != 0 {
										return int32(0)
									} else {
										if base.Ui32(v62) <= base.Ui32(int32(3072)) {
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 484, 4)))
											v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v59)
											mBase = m.M
											v69 = m.ExcPending
											if v69 != 0 {
												return int32(0)
											} else {
												v70 = v68
												if base.Ui32(v57) <= base.Ui32(v70) {
												} else {
													v75 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
												}
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
												return base.B2i32(v101 == int32(0))
											}
										} else {
											v70 = int32(3072)
											if base.Ui32(v57) <= base.Ui32(v70) {
											} else {
												v75 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
											}
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											return base.B2i32(v101 == int32(0))
										}
									}
								} else {
									v75 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									return base.B2i32(v101 == int32(0))
								}
							}
						}
					}
				}
			}
		} else {
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			if v12&int32(1) != 0 {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4)))
				v21 = F__Z14ha_lock_engineP3THDPK10handlerton(m, int32(0), v20)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 432, 4))) = v21
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 727, 1))))
					if v29 != 0 {
						v36 = int32(1)
					} else {
						v30 = int32(0)
						if v21 == v30 {
							v36 = v30
						} else {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(36))), 0, 4)))
							v36 = v35
						}
					}
					v37 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v7, l2+int32(560), v36)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v37
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
						if v40 == int32(0) {
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							return base.B2i32(v101 == int32(0))
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 480, 4)))
							v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v37)
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return int32(0)
							} else {
								if base.Ui32(v47) <= base.Ui32(int32(32)) {
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 480, 4)))
									v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v37)
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										return int32(0)
									} else {
										v55 = v53
										if base.Ui32(v43) <= base.Ui32(v55) {
											v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 4)))
											v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 484, 4)))
											v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
											mBase = m.M
											v63 = m.ExcPending
											if v63 != 0 {
												return int32(0)
											} else {
												if base.Ui32(v62) <= base.Ui32(int32(3072)) {
													v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
													v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 484, 4)))
													v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v59)
													mBase = m.M
													v69 = m.ExcPending
													if v69 != 0 {
														return int32(0)
													} else {
														v70 = v68
														if base.Ui32(v57) <= base.Ui32(v70) {
														} else {
															v75 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
														}
														v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
														return base.B2i32(v101 == int32(0))
													}
												} else {
													v70 = int32(3072)
													if base.Ui32(v57) <= base.Ui32(v70) {
													} else {
														v75 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
													}
													v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
													return base.B2i32(v101 == int32(0))
												}
											}
										} else {
											v75 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											return base.B2i32(v101 == int32(0))
										}
									}
								} else {
									v55 = int32(32)
									if base.Ui32(v43) <= base.Ui32(v55) {
										v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 4)))
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 484, 4)))
										v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
										mBase = m.M
										v63 = m.ExcPending
										if v63 != 0 {
											return int32(0)
										} else {
											if base.Ui32(v62) <= base.Ui32(int32(3072)) {
												v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
												v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 484, 4)))
												v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v59)
												mBase = m.M
												v69 = m.ExcPending
												if v69 != 0 {
													return int32(0)
												} else {
													v70 = v68
													if base.Ui32(v57) <= base.Ui32(v70) {
													} else {
														v75 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
													}
													v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
													return base.B2i32(v101 == int32(0))
												}
											} else {
												v70 = int32(3072)
												if base.Ui32(v57) <= base.Ui32(v70) {
												} else {
													v75 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
												}
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
												return base.B2i32(v101 == int32(0))
											}
										}
									} else {
										v75 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										return base.B2i32(v101 == int32(0))
									}
								}
							}
						}
					}
				}
			} else {
				v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1824, 8)))
				if v15 != int64(0) {
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395716, 0, 4)))
					v80 = F__Z14ha_lock_engineP3THDPK10handlerton(m, int32(0), v79)
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 432, 4))) = v80
						v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 727, 1))))
						if v86 != 0 {
							v93 = int32(1)
						} else {
							v87 = int32(0)
							if v80 == v87 {
								v93 = v87
							} else {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(36))), 0, 4)))
								v93 = v92
							}
						}
						v94 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v7, l2+int32(560), v93)
						mBase = m.M
						v95 = m.ExcPending
						if v95 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v94
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							return base.B2i32(v101 == int32(0))
						}
					}
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4)))
					v21 = F__Z14ha_lock_engineP3THDPK10handlerton(m, int32(0), v20)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 432, 4))) = v21
						v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 727, 1))))
						if v29 != 0 {
							v36 = int32(1)
						} else {
							v30 = int32(0)
							if v21 == v30 {
								v36 = v30
							} else {
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(36))), 0, 4)))
								v36 = v35
							}
						}
						v37 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v7, l2+int32(560), v36)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v37
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
							if v40 == int32(0) {
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								return base.B2i32(v101 == int32(0))
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 480, 4)))
								v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v37)
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									return int32(0)
								} else {
									if base.Ui32(v47) <= base.Ui32(int32(32)) {
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
										v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 480, 4)))
										v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v37)
										mBase = m.M
										v54 = m.ExcPending
										if v54 != 0 {
											return int32(0)
										} else {
											v55 = v53
											if base.Ui32(v43) <= base.Ui32(v55) {
												v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 4)))
												v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
												v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
												v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 484, 4)))
												v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
												mBase = m.M
												v63 = m.ExcPending
												if v63 != 0 {
													return int32(0)
												} else {
													if base.Ui32(v62) <= base.Ui32(int32(3072)) {
														v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
														v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 484, 4)))
														v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v59)
														mBase = m.M
														v69 = m.ExcPending
														if v69 != 0 {
															return int32(0)
														} else {
															v70 = v68
															if base.Ui32(v57) <= base.Ui32(v70) {
															} else {
																v75 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
															}
															v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
															return base.B2i32(v101 == int32(0))
														}
													} else {
														v70 = int32(3072)
														if base.Ui32(v57) <= base.Ui32(v70) {
														} else {
															v75 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
														}
														v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
														return base.B2i32(v101 == int32(0))
													}
												}
											} else {
												v75 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
												return base.B2i32(v101 == int32(0))
											}
										}
									} else {
										v55 = int32(32)
										if base.Ui32(v43) <= base.Ui32(v55) {
											v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 4)))
											v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 484, 4)))
											v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, v59)
											mBase = m.M
											v63 = m.ExcPending
											if v63 != 0 {
												return int32(0)
											} else {
												if base.Ui32(v62) <= base.Ui32(int32(3072)) {
													v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
													v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 484, 4)))
													v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v59)
													mBase = m.M
													v69 = m.ExcPending
													if v69 != 0 {
														return int32(0)
													} else {
														v70 = v68
														if base.Ui32(v57) <= base.Ui32(v70) {
														} else {
															v75 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
														}
														v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
														return base.B2i32(v101 == int32(0))
													}
												} else {
													v70 = int32(3072)
													if base.Ui32(v57) <= base.Ui32(v70) {
													} else {
														v75 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
													}
													v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
													return base.B2i32(v101 == int32(0))
												}
											}
										} else {
											v75 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v75)
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
											return base.B2i32(v101 == int32(0))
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
