package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Column_definition19fix_attributes_realEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 2))))
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	if v11 != int64(0) {
		v19 = base.B2i32(v10 == int32(39))
		if v10 == int32(39) {
			if v10 == int32(39) {
				v47 = v11
				if base.Ui64(v47) < base.Ui64(int64(256)) {
					v66 = int32(0)
					m.G0 = v8 + int32(48)
					return v66
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(255)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v51
					F_my_error(m, int32(1439), int32(0), v8)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						v66 = int32(1)
						m.G0 = v8 + int32(48)
						return v66
					}
				}
			} else {
				if base.Ui32(v10) < base.Ui32(int32(31)) {
					v47 = v11
					if base.Ui64(v47) < base.Ui64(int64(256)) {
						v66 = int32(0)
						m.G0 = v8 + int32(48)
						return v66
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(255)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v51
						F_my_error(m, int32(1439), int32(0), v8)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							v66 = int32(1)
							m.G0 = v8 + int32(48)
							return v66
						}
					}
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(30)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v36
					F_my_error(m, int32(1425), int32(0), v8+int32(16))
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						v66 = int32(1)
						m.G0 = v8 + int32(48)
						return v66
					}
				}
			}
		} else {
			if base.Ui64(base.I64_extend_i32_u(v10)&int64(65535)) <= base.Ui64(v11) {
				if v10 == int32(39) {
					v47 = v11
					if base.Ui64(v47) < base.Ui64(int64(256)) {
						v66 = int32(0)
						m.G0 = v8 + int32(48)
						return v66
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(255)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v51
						F_my_error(m, int32(1439), int32(0), v8)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							v66 = int32(1)
							m.G0 = v8 + int32(48)
							return v66
						}
					}
				} else {
					if base.Ui32(v10) < base.Ui32(int32(31)) {
						v47 = v11
						if base.Ui64(v47) < base.Ui64(int64(256)) {
							v66 = int32(0)
							m.G0 = v8 + int32(48)
							return v66
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(255)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v51
							F_my_error(m, int32(1439), int32(0), v8)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								v66 = int32(1)
								m.G0 = v8 + int32(48)
								return v66
							}
						}
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(30)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v36
						F_my_error(m, int32(1425), int32(0), v8+int32(16))
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							v66 = int32(1)
							m.G0 = v8 + int32(48)
							return v66
						}
					}
				}
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v24
				F_my_error(m, int32(1427), int32(0), v8+int32(32))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v66 = int32(1)
					m.G0 = v8 + int32(48)
					return v66
				}
			}
		}
	} else {
		if v10 != 0 {
			v19 = base.B2i32(v10 == int32(39))
			if v10 == int32(39) {
				if v10 == int32(39) {
					v47 = v11
					if base.Ui64(v47) < base.Ui64(int64(256)) {
						v66 = int32(0)
						m.G0 = v8 + int32(48)
						return v66
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(255)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v51
						F_my_error(m, int32(1439), int32(0), v8)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							return int32(0)
						} else {
							v66 = int32(1)
							m.G0 = v8 + int32(48)
							return v66
						}
					}
				} else {
					if base.Ui32(v10) < base.Ui32(int32(31)) {
						v47 = v11
						if base.Ui64(v47) < base.Ui64(int64(256)) {
							v66 = int32(0)
							m.G0 = v8 + int32(48)
							return v66
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(255)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v51
							F_my_error(m, int32(1439), int32(0), v8)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								v66 = int32(1)
								m.G0 = v8 + int32(48)
								return v66
							}
						}
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(30)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v36
						F_my_error(m, int32(1425), int32(0), v8+int32(16))
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							v66 = int32(1)
							m.G0 = v8 + int32(48)
							return v66
						}
					}
				}
			} else {
				if base.Ui64(base.I64_extend_i32_u(v10)&int64(65535)) <= base.Ui64(v11) {
					if v10 == int32(39) {
						v47 = v11
						if base.Ui64(v47) < base.Ui64(int64(256)) {
							v66 = int32(0)
							m.G0 = v8 + int32(48)
							return v66
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(255)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v51
							F_my_error(m, int32(1439), int32(0), v8)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								v66 = int32(1)
								m.G0 = v8 + int32(48)
								return v66
							}
						}
					} else {
						if base.Ui32(v10) < base.Ui32(int32(31)) {
							v47 = v11
							if base.Ui64(v47) < base.Ui64(int64(256)) {
								v66 = int32(0)
								m.G0 = v8 + int32(48)
								return v66
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(255)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v51
								F_my_error(m, int32(1439), int32(0), v8)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									v66 = int32(1)
									m.G0 = v8 + int32(48)
									return v66
								}
							}
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(30)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v36
							F_my_error(m, int32(1425), int32(0), v8+int32(16))
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return int32(0)
							} else {
								v66 = int32(1)
								m.G0 = v8 + int32(48)
								return v66
							}
						}
					}
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = v24
					F_my_error(m, int32(1427), int32(0), v8+int32(32))
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						v66 = int32(1)
						m.G0 = v8 + int32(48)
						return v66
					}
				}
			}
		} else {
			v14 = int32(39)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 2))) = uint16(v14)
			v16 = base.I64_extend_i32_u(l1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v16
			v47 = v16
			if base.Ui64(v47) < base.Ui64(int64(256)) {
				v66 = int32(0)
				m.G0 = v8 + int32(48)
				return v66
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(255)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v51
				F_my_error(m, int32(1439), int32(0), v8)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					v66 = int32(1)
					m.G0 = v8 + int32(48)
					return v66
				}
			}
		}
	}
}
func F__ZN17Column_definition19prepare_stage2_blobEP7handleryj(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = l2 & int64(512)
	if v11 != int64(0) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 440, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v16
			F_my_error(m, int32(1163), int32(0), v8)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				m.G0 = v8 + int32(16)
				return base.B2i32(v11 != int64(0))
			}
		}
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		v30 = v25 - int32(8) - int32(1)
		if base.Ui32(v30) <= base.Ui32(int32(7)) {
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16060892, 1))))
			v34 = v33
		} else {
			v34 = int32(0)
		}
		v35 = v34 | l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v35
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 1))))
		if v38&int32(16) != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v35 | int32(1)
		} else {
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(8)
		m.G0 = v8 + int32(16)
		return base.B2i32(v11 != int64(0))
	}
}
