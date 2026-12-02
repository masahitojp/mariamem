package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK37Func_handler_bit_neg_int_to_ulonglong16to_longlong_nullEP17Item_handled_func(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int64)(m, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v11)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v9 ^ (int64(0) - base.I64_extend_i32_u(v11^int32(-1))&int64(1))
		return
	}
}
func F__ZNK37Func_handler_date_add_interval_string18fix_length_and_decEP17Item_handled_func(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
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
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v111 int64
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int64
	_ = v122
	var v125 int64
	_ = v125
	var v130 int32
	_ = v130
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = m.G1
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 284, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v8)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32, int32, int32) int32)(m, v21, v12, v8)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					v34 = v25
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
					if v37 == int32(8) {
						if base.Ui32(int32(7)) <= base.Ui32(v34) {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
							v65 = m.G1
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(372))), 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 284, 4)))
							v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v64)
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								if v71 != 0 {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4)))
									v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v64)
									mBase = m.M
									v76 = m.ExcPending
									if v76 != 0 {
										return int32(0)
									} else {
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 260, 4)))
										v79 = m.T0[v78].(func(*base.Module, int32, int32, int32) int32)(m, v75, v68, v64)
										mBase = m.M
										v80 = m.ExcPending
										if v80 != 0 {
											return int32(0)
										} else {
											v90 = v79
											if v90 == int32(0) {
												v111 = int64(19)
											} else {
												if v90 != int32(39) {
													v95 = int32(6)
													if base.Ui32(v95) <= base.Ui32(v90) {
														v98 = v95
													} else {
														v98 = v90
													}
													v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
												} else {
													v111 = int64(167503724570)
												}
											}
											v112 = m.G1
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
											v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
											v125 = v122 * (v111 & int64(4294967295))
											if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
												v130 = int32(-1)
											} else {
												v130 = base.I32_wrap_i64(v125)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
											return int32(0)
										}
									}
								} else {
									v81 = int32(6)
									v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))))
									if base.Ui32(v81) <= base.Ui32(v82) {
										v85 = v81
									} else {
										v85 = v82
									}
									v90 = v85
									if v90 == int32(0) {
										v111 = int64(19)
									} else {
										if v90 != int32(39) {
											v95 = int32(6)
											if base.Ui32(v95) <= base.Ui32(v90) {
												v98 = v95
											} else {
												v98 = v90
											}
											v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
										} else {
											v111 = int64(167503724570)
										}
									}
									v112 = m.G1
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
									v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
									v125 = v122 * (v111 & int64(4294967295))
									if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
										v130 = int32(-1)
									} else {
										v130 = base.I32_wrap_i64(v125)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
									return int32(0)
								}
							}
						} else {
							v111 = int64(25769803802)
							v112 = m.G1
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
							v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
							v125 = v122 * (v111 & int64(4294967295))
							if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
								v130 = int32(-1)
							} else {
								v130 = base.I32_wrap_i64(v125)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
							return int32(0)
						}
					} else {
						if v37&int32(-4) == int32(16) {
							if base.Ui32(int32(7)) <= base.Ui32(v34) {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
								v65 = m.G1
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(372))), 0, 4)))
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 284, 4)))
								v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v64)
								mBase = m.M
								v72 = m.ExcPending
								if v72 != 0 {
									return int32(0)
								} else {
									if v71 != 0 {
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4)))
										v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v64)
										mBase = m.M
										v76 = m.ExcPending
										if v76 != 0 {
											return int32(0)
										} else {
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 260, 4)))
											v79 = m.T0[v78].(func(*base.Module, int32, int32, int32) int32)(m, v75, v68, v64)
											mBase = m.M
											v80 = m.ExcPending
											if v80 != 0 {
												return int32(0)
											} else {
												v90 = v79
												if v90 == int32(0) {
													v111 = int64(19)
												} else {
													if v90 != int32(39) {
														v95 = int32(6)
														if base.Ui32(v95) <= base.Ui32(v90) {
															v98 = v95
														} else {
															v98 = v90
														}
														v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
													} else {
														v111 = int64(167503724570)
													}
												}
												v112 = m.G1
												v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
												v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
												v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
												v125 = v122 * (v111 & int64(4294967295))
												if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
													v130 = int32(-1)
												} else {
													v130 = base.I32_wrap_i64(v125)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
												return int32(0)
											}
										}
									} else {
										v81 = int32(6)
										v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))))
										if base.Ui32(v81) <= base.Ui32(v82) {
											v85 = v81
										} else {
											v85 = v82
										}
										v90 = v85
										if v90 == int32(0) {
											v111 = int64(19)
										} else {
											if v90 != int32(39) {
												v95 = int32(6)
												if base.Ui32(v95) <= base.Ui32(v90) {
													v98 = v95
												} else {
													v98 = v90
												}
												v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
											} else {
												v111 = int64(167503724570)
											}
										}
										v112 = m.G1
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
										v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
										v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
										v125 = v122 * (v111 & int64(4294967295))
										if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
											v130 = int32(-1)
										} else {
											v130 = base.I32_wrap_i64(v125)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
										return int32(0)
									}
								}
							} else {
								v111 = int64(25769803802)
								v112 = m.G1
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
								v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
								v125 = v122 * (v111 & int64(4294967295))
								if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
									v130 = int32(-1)
								} else {
									v130 = base.I32_wrap_i64(v125)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
								return int32(0)
							}
						} else {
							if v37 == int32(7) {
								v46 = int32(6)
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
								v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 2))))
								if base.Ui32(v46) <= base.Ui32(v48) {
									v51 = v46
								} else {
									v51 = v48
								}
								if base.Ui32(v51) < base.Ui32(v34) {
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
									v65 = m.G1
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(372))), 0, 4)))
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 284, 4)))
									v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v64)
									mBase = m.M
									v72 = m.ExcPending
									if v72 != 0 {
										return int32(0)
									} else {
										if v71 != 0 {
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4)))
											v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v64)
											mBase = m.M
											v76 = m.ExcPending
											if v76 != 0 {
												return int32(0)
											} else {
												v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
												v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 260, 4)))
												v79 = m.T0[v78].(func(*base.Module, int32, int32, int32) int32)(m, v75, v68, v64)
												mBase = m.M
												v80 = m.ExcPending
												if v80 != 0 {
													return int32(0)
												} else {
													v90 = v79
													if v90 == int32(0) {
														v111 = int64(19)
													} else {
														if v90 != int32(39) {
															v95 = int32(6)
															if base.Ui32(v95) <= base.Ui32(v90) {
																v98 = v95
															} else {
																v98 = v90
															}
															v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
														} else {
															v111 = int64(167503724570)
														}
													}
													v112 = m.G1
													v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
													v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
													v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
													v125 = v122 * (v111 & int64(4294967295))
													if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
														v130 = int32(-1)
													} else {
														v130 = base.I32_wrap_i64(v125)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
													return int32(0)
												}
											}
										} else {
											v81 = int32(6)
											v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))))
											if base.Ui32(v81) <= base.Ui32(v82) {
												v85 = v81
											} else {
												v85 = v82
											}
											v90 = v85
											if v90 == int32(0) {
												v111 = int64(19)
											} else {
												if v90 != int32(39) {
													v95 = int32(6)
													if base.Ui32(v95) <= base.Ui32(v90) {
														v98 = v95
													} else {
														v98 = v90
													}
													v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
												} else {
													v111 = int64(167503724570)
												}
											}
											v112 = m.G1
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
											v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
											v125 = v122 * (v111 & int64(4294967295))
											if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
												v130 = int32(-1)
											} else {
												v130 = base.I32_wrap_i64(v125)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
											return int32(0)
										}
									}
								} else {
									v53 = int32(6)
									v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 2))))
									if base.Ui32(v53) <= base.Ui32(v54) {
										v57 = v53
									} else {
										v57 = v54
									}
									v90 = v57
									if v90 == int32(0) {
										v111 = int64(19)
									} else {
										if v90 != int32(39) {
											v95 = int32(6)
											if base.Ui32(v95) <= base.Ui32(v90) {
												v98 = v95
											} else {
												v98 = v90
											}
											v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
										} else {
											v111 = int64(167503724570)
										}
									}
									v112 = m.G1
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
									v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
									v125 = v122 * (v111 & int64(4294967295))
									if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
										v130 = int32(-1)
									} else {
										v130 = base.I32_wrap_i64(v125)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
									return int32(0)
								}
							} else {
								if v34 != 0 {
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
									v65 = m.G1
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(372))), 0, 4)))
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 284, 4)))
									v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v64)
									mBase = m.M
									v72 = m.ExcPending
									if v72 != 0 {
										return int32(0)
									} else {
										if v71 != 0 {
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4)))
											v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v64)
											mBase = m.M
											v76 = m.ExcPending
											if v76 != 0 {
												return int32(0)
											} else {
												v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
												v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 260, 4)))
												v79 = m.T0[v78].(func(*base.Module, int32, int32, int32) int32)(m, v75, v68, v64)
												mBase = m.M
												v80 = m.ExcPending
												if v80 != 0 {
													return int32(0)
												} else {
													v90 = v79
													if v90 == int32(0) {
														v111 = int64(19)
													} else {
														if v90 != int32(39) {
															v95 = int32(6)
															if base.Ui32(v95) <= base.Ui32(v90) {
																v98 = v95
															} else {
																v98 = v90
															}
															v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
														} else {
															v111 = int64(167503724570)
														}
													}
													v112 = m.G1
													v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
													v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
													v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
													v125 = v122 * (v111 & int64(4294967295))
													if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
														v130 = int32(-1)
													} else {
														v130 = base.I32_wrap_i64(v125)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
													return int32(0)
												}
											}
										} else {
											v81 = int32(6)
											v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))))
											if base.Ui32(v81) <= base.Ui32(v82) {
												v85 = v81
											} else {
												v85 = v82
											}
											v90 = v85
											if v90 == int32(0) {
												v111 = int64(19)
											} else {
												if v90 != int32(39) {
													v95 = int32(6)
													if base.Ui32(v95) <= base.Ui32(v90) {
														v98 = v95
													} else {
														v98 = v90
													}
													v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
												} else {
													v111 = int64(167503724570)
												}
											}
											v112 = m.G1
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
											v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
											v125 = v122 * (v111 & int64(4294967295))
											if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
												v130 = int32(-1)
											} else {
												v130 = base.I32_wrap_i64(v125)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
											return int32(0)
										}
									}
								} else {
									v111 = int64(19)
									v112 = m.G1
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
									v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
									v125 = v122 * (v111 & int64(4294967295))
									if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
										v130 = int32(-1)
									} else {
										v130 = base.I32_wrap_i64(v125)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
									return int32(0)
								}
							}
						}
					}
				}
			}
		} else {
			v27 = int32(6)
			v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 2))))
			if base.Ui32(v27) <= base.Ui32(v28) {
				v31 = v27
			} else {
				v31 = v28
			}
			v34 = v31
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
			if v37 == int32(8) {
				if base.Ui32(int32(7)) <= base.Ui32(v34) {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
					v65 = m.G1
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(372))), 0, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 284, 4)))
					v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v64)
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						return int32(0)
					} else {
						if v71 != 0 {
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4)))
							v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v64)
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								return int32(0)
							} else {
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 260, 4)))
								v79 = m.T0[v78].(func(*base.Module, int32, int32, int32) int32)(m, v75, v68, v64)
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
									return int32(0)
								} else {
									v90 = v79
									if v90 == int32(0) {
										v111 = int64(19)
									} else {
										if v90 != int32(39) {
											v95 = int32(6)
											if base.Ui32(v95) <= base.Ui32(v90) {
												v98 = v95
											} else {
												v98 = v90
											}
											v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
										} else {
											v111 = int64(167503724570)
										}
									}
									v112 = m.G1
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
									v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
									v125 = v122 * (v111 & int64(4294967295))
									if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
										v130 = int32(-1)
									} else {
										v130 = base.I32_wrap_i64(v125)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
									return int32(0)
								}
							}
						} else {
							v81 = int32(6)
							v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))))
							if base.Ui32(v81) <= base.Ui32(v82) {
								v85 = v81
							} else {
								v85 = v82
							}
							v90 = v85
							if v90 == int32(0) {
								v111 = int64(19)
							} else {
								if v90 != int32(39) {
									v95 = int32(6)
									if base.Ui32(v95) <= base.Ui32(v90) {
										v98 = v95
									} else {
										v98 = v90
									}
									v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
								} else {
									v111 = int64(167503724570)
								}
							}
							v112 = m.G1
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
							v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
							v125 = v122 * (v111 & int64(4294967295))
							if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
								v130 = int32(-1)
							} else {
								v130 = base.I32_wrap_i64(v125)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
							return int32(0)
						}
					}
				} else {
					v111 = int64(25769803802)
					v112 = m.G1
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
					v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
					v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
					v125 = v122 * (v111 & int64(4294967295))
					if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
						v130 = int32(-1)
					} else {
						v130 = base.I32_wrap_i64(v125)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
					return int32(0)
				}
			} else {
				if v37&int32(-4) == int32(16) {
					if base.Ui32(int32(7)) <= base.Ui32(v34) {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
						v65 = m.G1
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(372))), 0, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 284, 4)))
						v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v64)
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							if v71 != 0 {
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4)))
								v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v64)
								mBase = m.M
								v76 = m.ExcPending
								if v76 != 0 {
									return int32(0)
								} else {
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 260, 4)))
									v79 = m.T0[v78].(func(*base.Module, int32, int32, int32) int32)(m, v75, v68, v64)
									mBase = m.M
									v80 = m.ExcPending
									if v80 != 0 {
										return int32(0)
									} else {
										v90 = v79
										if v90 == int32(0) {
											v111 = int64(19)
										} else {
											if v90 != int32(39) {
												v95 = int32(6)
												if base.Ui32(v95) <= base.Ui32(v90) {
													v98 = v95
												} else {
													v98 = v90
												}
												v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
											} else {
												v111 = int64(167503724570)
											}
										}
										v112 = m.G1
										v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
										v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
										v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
										v125 = v122 * (v111 & int64(4294967295))
										if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
											v130 = int32(-1)
										} else {
											v130 = base.I32_wrap_i64(v125)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
										return int32(0)
									}
								}
							} else {
								v81 = int32(6)
								v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))))
								if base.Ui32(v81) <= base.Ui32(v82) {
									v85 = v81
								} else {
									v85 = v82
								}
								v90 = v85
								if v90 == int32(0) {
									v111 = int64(19)
								} else {
									if v90 != int32(39) {
										v95 = int32(6)
										if base.Ui32(v95) <= base.Ui32(v90) {
											v98 = v95
										} else {
											v98 = v90
										}
										v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
									} else {
										v111 = int64(167503724570)
									}
								}
								v112 = m.G1
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
								v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
								v125 = v122 * (v111 & int64(4294967295))
								if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
									v130 = int32(-1)
								} else {
									v130 = base.I32_wrap_i64(v125)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
								return int32(0)
							}
						}
					} else {
						v111 = int64(25769803802)
						v112 = m.G1
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
						v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
						v125 = v122 * (v111 & int64(4294967295))
						if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
							v130 = int32(-1)
						} else {
							v130 = base.I32_wrap_i64(v125)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
						return int32(0)
					}
				} else {
					if v37 == int32(7) {
						v46 = int32(6)
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
						v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 2))))
						if base.Ui32(v46) <= base.Ui32(v48) {
							v51 = v46
						} else {
							v51 = v48
						}
						if base.Ui32(v51) < base.Ui32(v34) {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
							v65 = m.G1
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(372))), 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 284, 4)))
							v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v64)
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								if v71 != 0 {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4)))
									v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v64)
									mBase = m.M
									v76 = m.ExcPending
									if v76 != 0 {
										return int32(0)
									} else {
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 260, 4)))
										v79 = m.T0[v78].(func(*base.Module, int32, int32, int32) int32)(m, v75, v68, v64)
										mBase = m.M
										v80 = m.ExcPending
										if v80 != 0 {
											return int32(0)
										} else {
											v90 = v79
											if v90 == int32(0) {
												v111 = int64(19)
											} else {
												if v90 != int32(39) {
													v95 = int32(6)
													if base.Ui32(v95) <= base.Ui32(v90) {
														v98 = v95
													} else {
														v98 = v90
													}
													v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
												} else {
													v111 = int64(167503724570)
												}
											}
											v112 = m.G1
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
											v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
											v125 = v122 * (v111 & int64(4294967295))
											if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
												v130 = int32(-1)
											} else {
												v130 = base.I32_wrap_i64(v125)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
											return int32(0)
										}
									}
								} else {
									v81 = int32(6)
									v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))))
									if base.Ui32(v81) <= base.Ui32(v82) {
										v85 = v81
									} else {
										v85 = v82
									}
									v90 = v85
									if v90 == int32(0) {
										v111 = int64(19)
									} else {
										if v90 != int32(39) {
											v95 = int32(6)
											if base.Ui32(v95) <= base.Ui32(v90) {
												v98 = v95
											} else {
												v98 = v90
											}
											v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
										} else {
											v111 = int64(167503724570)
										}
									}
									v112 = m.G1
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
									v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
									v125 = v122 * (v111 & int64(4294967295))
									if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
										v130 = int32(-1)
									} else {
										v130 = base.I32_wrap_i64(v125)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
									return int32(0)
								}
							}
						} else {
							v53 = int32(6)
							v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 2))))
							if base.Ui32(v53) <= base.Ui32(v54) {
								v57 = v53
							} else {
								v57 = v54
							}
							v90 = v57
							if v90 == int32(0) {
								v111 = int64(19)
							} else {
								if v90 != int32(39) {
									v95 = int32(6)
									if base.Ui32(v95) <= base.Ui32(v90) {
										v98 = v95
									} else {
										v98 = v90
									}
									v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
								} else {
									v111 = int64(167503724570)
								}
							}
							v112 = m.G1
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
							v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
							v125 = v122 * (v111 & int64(4294967295))
							if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
								v130 = int32(-1)
							} else {
								v130 = base.I32_wrap_i64(v125)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
							return int32(0)
						}
					} else {
						if v34 != 0 {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
							v65 = m.G1
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(372))), 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 284, 4)))
							v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v64)
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								if v71 != 0 {
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4)))
									v75 = m.T0[v74].(func(*base.Module, int32) int32)(m, v64)
									mBase = m.M
									v76 = m.ExcPending
									if v76 != 0 {
										return int32(0)
									} else {
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 260, 4)))
										v79 = m.T0[v78].(func(*base.Module, int32, int32, int32) int32)(m, v75, v68, v64)
										mBase = m.M
										v80 = m.ExcPending
										if v80 != 0 {
											return int32(0)
										} else {
											v90 = v79
											if v90 == int32(0) {
												v111 = int64(19)
											} else {
												if v90 != int32(39) {
													v95 = int32(6)
													if base.Ui32(v95) <= base.Ui32(v90) {
														v98 = v95
													} else {
														v98 = v90
													}
													v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
												} else {
													v111 = int64(167503724570)
												}
											}
											v112 = m.G1
											v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
											v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
											v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
											v125 = v122 * (v111 & int64(4294967295))
											if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
												v130 = int32(-1)
											} else {
												v130 = base.I32_wrap_i64(v125)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
											return int32(0)
										}
									}
								} else {
									v81 = int32(6)
									v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))))
									if base.Ui32(v81) <= base.Ui32(v82) {
										v85 = v81
									} else {
										v85 = v82
									}
									v90 = v85
									if v90 == int32(0) {
										v111 = int64(19)
									} else {
										if v90 != int32(39) {
											v95 = int32(6)
											if base.Ui32(v95) <= base.Ui32(v90) {
												v98 = v95
											} else {
												v98 = v90
											}
											v111 = base.I64_extend_i32_u(v98)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v98+int32(20))
										} else {
											v111 = int64(167503724570)
										}
									}
									v112 = m.G1
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
									v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
									v125 = v122 * (v111 & int64(4294967295))
									if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
										v130 = int32(-1)
									} else {
										v130 = base.I32_wrap_i64(v125)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
									return int32(0)
								}
							}
						} else {
							v111 = int64(19)
							v112 = m.G1
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+int32(372))), 0, 4)))
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 2500, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = int64(957777707014)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v116
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 8))) = v111
							v122 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 88, 4))))
							v125 = v122 * (v111 & int64(4294967295))
							if base.I32_wrap_i64(int64(base.Ui64(v125)>>(uint(int64(32))%64))) != 0 {
								v130 = int32(-1)
							} else {
								v130 = base.I32_wrap_i64(v125)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v130
							return int32(0)
						}
					}
				}
			}
		}
	}
}
