package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__215basic_streambufIcNS_11char_traitsIcEEE6xsgetnEPcl(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	v4 = int32(0)
	if l2 <= v4 {
		v48 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v48
L2:
	;
	v11 = l1
	v14 = v4
	goto L3
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v17) < base.Ui32(v18) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v48 = v42
	goto L1
L5:
	;
	v42 = v39 + v14
	if v42 < l2 {
		v11 = v11 + v39
		v14 = v42
		goto L3
	} else {
		goto L21
	}
L6:
	;
	v20 = l2 - v14
	v21 = v18 - v17
	if v20 < v21 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 4)))
	v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L18
	} else {
		goto L19
	}
L9:
	;
	v23 = v20
	goto L11
L10:
	;
	v23 = v21
	goto L11
L11:
	;
	if v23 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if v23 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v26 = v17
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v26 + v23
	v39 = v23
	goto L5
L15:
	;
	base.MemoryCopy(m, v11, v17, v23)
	goto L17
L16:
	;
	goto L17
L17:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v26 = v25
	goto L14
L18:
	;
	return int32(0)
L19:
	;
	if v31 == int32(-1) {
		v48 = v14
		goto L1
	} else {
		goto L20
	}
L20:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v31)
	v39 = int32(1)
	goto L5
L21:
	;
	goto L4
}
func F__ZNSt3__215basic_streambufIcNS_11char_traitsIcEEEC2ERKS3_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
	v5 = int32(4)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v5)), 0, 4))) = v9
	if v9 != int32(27462352) {
		v15 = base.AtomicRmwAdd32(m, v9, int32(4), int32(1))
	} else {
	}
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v16
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v18
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v20
	return l0
}
func F__ZNSt3__215basic_streambufIcNS_11char_traitsIcEEEC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
	v6 = F__ZNSt3__26localeC2Ev(m, l0+int32(4))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v12 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 8))) = v12
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 8))) = v12
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v12
		return l0
	}
}
func F__ZNSt3__215basic_streambufIcNS_11char_traitsIcEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	v2 = F__ZNSt3__215basic_streambufIcNS_11char_traitsIcEEED2Ev(m, l0)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if l0 == int32(0) {
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v7 == int32(0) {
			} else {
				v11 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v14 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v11))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
func F__ZNSt3__215basic_streambufIwNS_11char_traitsIwEEEC2ERKS3_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853804)
	v5 = int32(4)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v5)), 0, 4))) = v9
	if v9 != int32(27462352) {
		v15 = base.AtomicRmwAdd32(m, v9, int32(4), int32(1))
	} else {
	}
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v16
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v18
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v20
	return l0
}
func F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE7seekoffExNS_8ios_base7seekdirEj(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v79 int64
	_ = v79
	v8 = int64(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if base.Ui32(v12) < base.Ui32(v13) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v13
		v16 = v13
	} else {
		v16 = v12
	}
	v17 = int64(-1)
	v19 = l4 & int32(24)
	if v19 == int32(0) {
		v79 = v17
	} else {
		if base.B2i32(l3 == int32(1))&base.B2i32(v19 == int32(24)) != 0 {
			v79 = v17
		} else {
			if v16 != 0 {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				v30 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 43, 1))))
				if v30 < int32(0) {
					v33 = v27
				} else {
					v33 = l1 + int32(32)
				}
				v36 = base.I64_extend_i32_s(v16 - v33)
			} else {
				v36 = v8
			}
			switch l3 {
			case 0:
				v46 = v8
				v47 = l2 + v46
				if v47 < int64(0) {
					v79 = v17
				} else {
					if v36 < v47 {
						v79 = v17
					} else {
						v52 = l4 & int32(8)
						if v47 == int64(0) {
							if v52 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
							} else {
							}
							if l4&int32(16) != 0 {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
							} else {
							}
							v79 = v47
						} else {
							if v52 != 0 {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
								if v55 == int32(0) {
									v79 = v17
								} else {
									if l4&int32(16) == int32(0) {
										if v52 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
										} else {
										}
										if l4&int32(16) != 0 {
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
										} else {
										}
										v79 = v47
									} else {
										if v13 == int32(0) {
											v79 = v17
										} else {
											if v52 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
												v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
											} else {
											}
											if l4&int32(16) != 0 {
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
											} else {
											}
											v79 = v47
										}
									}
								}
							} else {
								if l4&int32(16) == int32(0) {
									if v52 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
									} else {
									}
									if l4&int32(16) != 0 {
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
									} else {
									}
									v79 = v47
								} else {
									if v13 == int32(0) {
										v79 = v17
									} else {
										if v52 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
										} else {
										}
										if l4&int32(16) != 0 {
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
										} else {
										}
										v79 = v47
									}
								}
							}
						}
					}
				}
			case 1:
				if l4&int32(8) != 0 {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					v46 = base.I64_extend_i32_s(v39 - v40)
				} else {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v46 = base.I64_extend_i32_s(v13 - v43)
				}
				v47 = l2 + v46
				if v47 < int64(0) {
					v79 = v17
				} else {
					if v36 < v47 {
						v79 = v17
					} else {
						v52 = l4 & int32(8)
						if v47 == int64(0) {
							if v52 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
							} else {
							}
							if l4&int32(16) != 0 {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
							} else {
							}
							v79 = v47
						} else {
							if v52 != 0 {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
								if v55 == int32(0) {
									v79 = v17
								} else {
									if l4&int32(16) == int32(0) {
										if v52 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
										} else {
										}
										if l4&int32(16) != 0 {
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
										} else {
										}
										v79 = v47
									} else {
										if v13 == int32(0) {
											v79 = v17
										} else {
											if v52 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
												v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
											} else {
											}
											if l4&int32(16) != 0 {
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
											} else {
											}
											v79 = v47
										}
									}
								}
							} else {
								if l4&int32(16) == int32(0) {
									if v52 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
									} else {
									}
									if l4&int32(16) != 0 {
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
									} else {
									}
									v79 = v47
								} else {
									if v13 == int32(0) {
										v79 = v17
									} else {
										if v52 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
										} else {
										}
										if l4&int32(16) != 0 {
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
										} else {
										}
										v79 = v47
									}
								}
							}
						}
					}
				}
			case 2:
				v46 = v36
				v47 = l2 + v46
				if v47 < int64(0) {
					v79 = v17
				} else {
					if v36 < v47 {
						v79 = v17
					} else {
						v52 = l4 & int32(8)
						if v47 == int64(0) {
							if v52 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
							} else {
							}
							if l4&int32(16) != 0 {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
							} else {
							}
							v79 = v47
						} else {
							if v52 != 0 {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
								if v55 == int32(0) {
									v79 = v17
								} else {
									if l4&int32(16) == int32(0) {
										if v52 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
										} else {
										}
										if l4&int32(16) != 0 {
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
										} else {
										}
										v79 = v47
									} else {
										if v13 == int32(0) {
											v79 = v17
										} else {
											if v52 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
												v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
											} else {
											}
											if l4&int32(16) != 0 {
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
											} else {
											}
											v79 = v47
										}
									}
								}
							} else {
								if l4&int32(16) == int32(0) {
									if v52 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
									} else {
									}
									if l4&int32(16) != 0 {
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
									} else {
									}
									v79 = v47
								} else {
									if v13 == int32(0) {
										v79 = v17
									} else {
										if v52 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v16
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v65 + base.I32_wrap_i64(v47)
										} else {
										}
										if l4&int32(16) != 0 {
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v71 + base.I32_wrap_i64(v47)
										} else {
										}
										v79 = v47
									}
								}
							}
						}
					}
				}
			default:
				v79 = v17
			}
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v79
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	return
}
func F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE9pbackfailEi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	v2 = l1
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(v5) < base.Ui32(v6) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v6
		v9 = v6
	} else {
		v9 = v5
	}
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v11) <= base.Ui32(v12) {
		v40 = int32(-1)
		return v40
	} else {
		if v2 == int32(-1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v9
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v11 - int32(1)
			return int32(0)
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22&int32(16) == int32(0) {
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11-int32(1))), 0, 1))))
				if v30 != v2&int32(255) {
					v40 = int32(-1)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v9
					v36 = v11 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v36
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v2)
					v40 = v2
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v9
				v36 = v11 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v36
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v2)
				v40 = v2
			}
			return v40
		}
	}
}
