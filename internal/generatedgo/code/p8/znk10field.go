package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10Field_blob11char_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v5 = v3 - int32(1)
	if base.Ui32(v5) <= base.Ui32(int32(3)) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5<<(uint(int32(2))%32))), 16063112, 4)))
		v11 = v10
	} else {
		v11 = int32(0)
	}
	return v11
}
func F__ZNK10Field_blob13get_key_imageEPhjPKhN5Field9imagetypeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v18 int64
	_ = v18
	var v22 int64
	_ = v22
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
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
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	switch v7 - int32(1) {
	case 0:
		v13 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
		v24 = v13
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v7)), 0, 4)))
		v27 = int32(0)
		v28 = base.I32_wrap_i64(v24)
		if v28 == v27 {
			v45 = v26
			v47 = v27
			if base.Ui32(l2) <= base.Ui32(v47) {
				v58 = l2
			} else {
				v49 = l2 - v47
				if v49 == int32(0) {
					v58 = v47
				} else {
					base.MemoryFill(m, l1+v47+int32(2), int32(0), v49)
					v58 = v47
				}
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v58)
			if v58 == int32(0) {
			} else {
				if v58 == int32(0) {
				} else {
					base.MemoryCopy(m, l1+int32(2), v45, v58)
				}
			}
			return v58 + int32(2)
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4)))
			v34 = base.I32_div_u_s(l2, v33)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 104, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, v31, v26, v28+v26, v34)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				if base.Ui32(v37) < base.Ui32(v28) {
					v42 = v37
				} else {
					v42 = v28
				}
				v45 = v26
				v47 = v42
				if base.Ui32(l2) <= base.Ui32(v47) {
					v58 = l2
				} else {
					v49 = l2 - v47
					if v49 == int32(0) {
						v58 = v47
					} else {
						base.MemoryFill(m, l1+v47+int32(2), int32(0), v49)
						v58 = v47
					}
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v58)
				if v58 == int32(0) {
				} else {
					if v58 == int32(0) {
					} else {
						base.MemoryCopy(m, l1+int32(2), v45, v58)
					}
				}
				return v58 + int32(2)
			}
		}
	case 1:
		v14 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
		v24 = v14
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v7)), 0, 4)))
		v27 = int32(0)
		v28 = base.I32_wrap_i64(v24)
		if v28 == v27 {
			v45 = v26
			v47 = v27
			if base.Ui32(l2) <= base.Ui32(v47) {
				v58 = l2
			} else {
				v49 = l2 - v47
				if v49 == int32(0) {
					v58 = v47
				} else {
					base.MemoryFill(m, l1+v47+int32(2), int32(0), v49)
					v58 = v47
				}
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v58)
			if v58 == int32(0) {
			} else {
				if v58 == int32(0) {
				} else {
					base.MemoryCopy(m, l1+int32(2), v45, v58)
				}
			}
			return v58 + int32(2)
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4)))
			v34 = base.I32_div_u_s(l2, v33)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 104, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, v31, v26, v28+v26, v34)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				if base.Ui32(v37) < base.Ui32(v28) {
					v42 = v37
				} else {
					v42 = v28
				}
				v45 = v26
				v47 = v42
				if base.Ui32(l2) <= base.Ui32(v47) {
					v58 = l2
				} else {
					v49 = l2 - v47
					if v49 == int32(0) {
						v58 = v47
					} else {
						base.MemoryFill(m, l1+v47+int32(2), int32(0), v49)
						v58 = v47
					}
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v58)
				if v58 == int32(0) {
				} else {
					if v58 == int32(0) {
					} else {
						base.MemoryCopy(m, l1+int32(2), v45, v58)
					}
				}
				return v58 + int32(2)
			}
		}
	case 2:
		v15 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
		v18 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(2))), 0, 1))))
		v24 = v15 | v18<<(uint(int64(16))%64)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v7)), 0, 4)))
		v27 = int32(0)
		v28 = base.I32_wrap_i64(v24)
		if v28 == v27 {
			v45 = v26
			v47 = v27
			if base.Ui32(l2) <= base.Ui32(v47) {
				v58 = l2
			} else {
				v49 = l2 - v47
				if v49 == int32(0) {
					v58 = v47
				} else {
					base.MemoryFill(m, l1+v47+int32(2), int32(0), v49)
					v58 = v47
				}
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v58)
			if v58 == int32(0) {
			} else {
				if v58 == int32(0) {
				} else {
					base.MemoryCopy(m, l1+int32(2), v45, v58)
				}
			}
			return v58 + int32(2)
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4)))
			v34 = base.I32_div_u_s(l2, v33)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 104, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, v31, v26, v28+v26, v34)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				if base.Ui32(v37) < base.Ui32(v28) {
					v42 = v37
				} else {
					v42 = v28
				}
				v45 = v26
				v47 = v42
				if base.Ui32(l2) <= base.Ui32(v47) {
					v58 = l2
				} else {
					v49 = l2 - v47
					if v49 == int32(0) {
						v58 = v47
					} else {
						base.MemoryFill(m, l1+v47+int32(2), int32(0), v49)
						v58 = v47
					}
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v58)
				if v58 == int32(0) {
				} else {
					if v58 == int32(0) {
					} else {
						base.MemoryCopy(m, l1+int32(2), v45, v58)
					}
				}
				return v58 + int32(2)
			}
		}
	case 3:
		v22 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))))
		v24 = v22
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v7)), 0, 4)))
		v27 = int32(0)
		v28 = base.I32_wrap_i64(v24)
		if v28 == v27 {
			v45 = v26
			v47 = v27
			if base.Ui32(l2) <= base.Ui32(v47) {
				v58 = l2
			} else {
				v49 = l2 - v47
				if v49 == int32(0) {
					v58 = v47
				} else {
					base.MemoryFill(m, l1+v47+int32(2), int32(0), v49)
					v58 = v47
				}
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v58)
			if v58 == int32(0) {
			} else {
				if v58 == int32(0) {
				} else {
					base.MemoryCopy(m, l1+int32(2), v45, v58)
				}
			}
			return v58 + int32(2)
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4)))
			v34 = base.I32_div_u_s(l2, v33)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 104, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, v31, v26, v28+v26, v34)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				if base.Ui32(v37) < base.Ui32(v28) {
					v42 = v37
				} else {
					v42 = v28
				}
				v45 = v26
				v47 = v42
				if base.Ui32(l2) <= base.Ui32(v47) {
					v58 = l2
				} else {
					v49 = l2 - v47
					if v49 == int32(0) {
						v58 = v47
					} else {
						base.MemoryFill(m, l1+v47+int32(2), int32(0), v49)
						v58 = v47
					}
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v58)
				if v58 == int32(0) {
				} else {
					if v58 == int32(0) {
					} else {
						base.MemoryCopy(m, l1+int32(2), v45, v58)
					}
				}
				return v58 + int32(2)
			}
		}
	default:
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v7)), 0, 4)))
		v45 = v11
		v47 = int32(0)
		if base.Ui32(l2) <= base.Ui32(v47) {
			v58 = l2
		} else {
			v49 = l2 - v47
			if v49 == int32(0) {
				v58 = v47
			} else {
				base.MemoryFill(m, l1+v47+int32(2), int32(0), v49)
				v58 = v47
			}
		}
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v58)
		if v58 == int32(0) {
		} else {
			if v58 == int32(0) {
			} else {
				base.MemoryCopy(m, l1+int32(2), v45, v58)
			}
		}
		return v58 + int32(2)
	case 7:
		v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
		v24 = v23
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v7)), 0, 4)))
		v27 = int32(0)
		v28 = base.I32_wrap_i64(v24)
		if v28 == v27 {
			v45 = v26
			v47 = v27
			if base.Ui32(l2) <= base.Ui32(v47) {
				v58 = l2
			} else {
				v49 = l2 - v47
				if v49 == int32(0) {
					v58 = v47
				} else {
					base.MemoryFill(m, l1+v47+int32(2), int32(0), v49)
					v58 = v47
				}
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v58)
			if v58 == int32(0) {
			} else {
				if v58 == int32(0) {
				} else {
					base.MemoryCopy(m, l1+int32(2), v45, v58)
				}
			}
			return v58 + int32(2)
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4)))
			v34 = base.I32_div_u_s(l2, v33)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 104, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32) int32)(m, v31, v26, v28+v26, v34)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				if base.Ui32(v37) < base.Ui32(v28) {
					v42 = v37
				} else {
					v42 = v28
				}
				v45 = v26
				v47 = v42
				if base.Ui32(l2) <= base.Ui32(v47) {
					v58 = l2
				} else {
					v49 = l2 - v47
					if v49 == int32(0) {
						v58 = v47
					} else {
						base.MemoryFill(m, l1+v47+int32(2), int32(0), v49)
						v58 = v47
					}
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v58)
				if v58 == int32(0) {
				} else {
					if v58 == int32(0) {
					} else {
						base.MemoryCopy(m, l1+int32(2), v45, v58)
					}
				}
				return v58 + int32(2)
			}
		}
	}
}
func F__ZNK10Field_blob23type_numeric_attributesEv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	switch v5 - int32(1) {
	case 0:
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 4)))
		v21 = v9 * int32(255)
	case 1:
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4)))
		v21 = v13 * int32(65535)
	case 2:
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 4)))
		v21 = v17 * int32(16777215)
	case 3:
		v21 = int32(-1)
	default:
		v21 = int32(0)
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 304, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return
	} else {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v24)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v21
		v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 1))))
		v32 = int32(base.Ui32(v28)>>(uint(int32(5))%32)) & int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v32)
		return
	}
}
func F__ZNK10Field_blob4typeEv(m *base.Module, l0 int32) int32 {
	return int32(252)
}
func F__ZNK10Field_enum18can_optimize_rangeEPK14Item_bool_funcPK4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v23 int32
	_ = v23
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
	var v36 int32
	_ = v36
	v5 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 92, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v8)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			switch v14 {
			case 0:
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 444, 4)))
				v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return int32(0)
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 888, 4)))
					v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return int32(0)
					} else {
						if v18 == v22 {
							v36 = v5
							return v36
						} else {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 108, 4)))
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4)))
							v29 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, v18, v22)
							mBase = m.M
							v30 = m.ExcPending
							if v30 != 0 {
								return int32(0)
							} else {
								if v29 != 0 {
									v31 = int32(0)
								} else {
									v31 = int32(2)
								}
								return v31
							}
						}
					}
				}
			case 1, 2, 4:
				v36 = v5
				return v36
			default:
				v36 = int32(1)
				return v36
			}
		}
	}
}
func F__ZNK10Field_geom21memcpy_field_possibleEPK5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v29 int32
	_ = v29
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 236, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 == int32(0) {
			v40 = int32(0)
			return v40 & int32(1)
		} else {
			v14 = int32(0)
			v18 = F___dynamic_cast(m, v7, int32(16952276), int32(17002368), v14)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				if v18 == int32(0) {
					v40 = v14
					return v40 & int32(1)
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 764, 4)))
					v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v22)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						if v25 != 0 {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 764, 4)))
							v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v22)
							mBase = m.M
							v30 = m.ExcPending
							if v30 != 0 {
								return int32(0)
							} else {
								v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 764, 4)))
								v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v18)
								mBase = m.M
								v34 = m.ExcPending
								if v34 != 0 {
									return int32(0)
								} else {
									if v29 != v33 {
										v40 = v14
									} else {
										v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 504, 1))))
										v40 = v37 ^ int32(1)
									}
									return v40 & int32(1)
								}
							}
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 504, 1))))
							v40 = v37 ^ int32(1)
							return v40 & int32(1)
						}
					}
				}
			}
		}
	}
}
func F__ZNK10Field_long15type_limits_intEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v4&int32(32) != 0 {
		v7 = int32(18769788)
	} else {
		v7 = int32(18769716)
	}
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 764, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F__ZNK10Field_time30conversion_depends_on_sql_modeEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 284, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int64(0)
	} else {
		if v7 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
			v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int64(0)
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 256, 4)))
				v17 = m.T0[v16].(func(*base.Module, int32, int32, int32) int32)(m, v13, l1, l2)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int64(0)
				} else {
					v26 = v17
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 304, 4)))
					v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int64(0)
					} else {
						if base.Ui32(v31) < base.Ui32(v26) {
							v34 = int64(17179869184)
						} else {
							v34 = int64(0)
						}
						return v34
					}
				}
			}
		} else {
			v19 = int32(6)
			v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
			if base.Ui32(v19) <= base.Ui32(v20) {
				v23 = v19
			} else {
				v23 = v20
			}
			v26 = v23
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 304, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int64(0)
			} else {
				if base.Ui32(v31) < base.Ui32(v26) {
					v34 = int64(17179869184)
				} else {
					v34 = int64(0)
				}
				return v34
			}
		}
	}
}
