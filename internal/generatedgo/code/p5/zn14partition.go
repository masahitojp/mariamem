package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14partition_info22report_part_expr_errorEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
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
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	if l1 != 0 {
		v14 = int32(156)
	} else {
		v14 = int32(152)
	}
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v14)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return
	} else {
		if v19 != 0 {
			if l1 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8751501)
				F_my_error(m, int32(1491), int32(0), v10)
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
					return
				} else {
					m.G0 = v10 + int32(48)
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8751520)
				F_my_error(m, int32(1491), int32(0), v10+int32(16))
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return
				} else {
					m.G0 = v10 + int32(48)
					return
				}
			}
		} else {
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 1))))
			if v21 != 0 {
				if l1 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8751501)
					F_my_error(m, int32(1491), int32(0), v10)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return
					} else {
						m.G0 = v10 + int32(48)
						return
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8751520)
					F_my_error(m, int32(1491), int32(0), v10+int32(16))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return
					} else {
						m.G0 = v10 + int32(48)
						return
					}
				}
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4)))
				if v22 == int32(0) {
					if l1 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8751501)
						F_my_error(m, int32(1491), int32(0), v10)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return
						} else {
							m.G0 = v10 + int32(48)
							return
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8751520)
						F_my_error(m, int32(1491), int32(0), v10+int32(16))
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							return
						} else {
							m.G0 = v10 + int32(48)
							return
						}
					}
				} else {
					if l1 != 0 {
						v27 = int32(320)
					} else {
						v27 = int32(316)
					}
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v27)), 0, 4)))
					if l1 != 0 {
						v32 = int32(379)
					} else {
						v32 = int32(378)
					}
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v32)), 0, 1))))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 236, 4)))
					v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, v22)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 52, 4)))
						v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v37)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return
						} else {
							if v41 == int32(2) {
								if l1 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8751501)
									F_my_error(m, int32(1491), int32(0), v10)
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										return
									} else {
										m.G0 = v10 + int32(48)
										return
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8751520)
									F_my_error(m, int32(1491), int32(0), v10+int32(16))
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return
									} else {
										m.G0 = v10 + int32(48)
										return
									}
								}
							} else {
								if base.B2i32(v29 == int32(2))&v34 != 0 {
									if l1 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(8751501)
										F_my_error(m, int32(1491), int32(0), v10)
										mBase = m.M
										v65 = m.ExcPending
										if v65 != 0 {
											return
										} else {
											m.G0 = v10 + int32(48)
											return
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8751520)
										F_my_error(m, int32(1491), int32(0), v10+int32(16))
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return
										} else {
											m.G0 = v10 + int32(48)
											return
										}
									}
								} else {
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v48
									F_my_error(m, int32(1659), int32(0), v10+int32(32))
									mBase = m.M
									v55 = m.ExcPending
									if v55 != 0 {
										return
									} else {
										m.G0 = v10 + int32(48)
										return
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
